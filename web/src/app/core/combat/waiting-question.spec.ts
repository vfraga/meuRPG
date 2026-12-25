import { create } from '@bufbuild/protobuf';

import {
  EncounterStatus,
  OpportunityOfferSchema,
  ReactionKind,
  ReactionWindowSchema,
  ReadiedActionSchema,
  ReadiedKind,
  ReadiedStatus,
} from '../../../gen/meurpg/play/v1/combat_pb';
import {
  EffectPhase,
  EffectSavePromptSchema,
} from '../../../gen/meurpg/play/v1/lasting_effects_pb';
import { FeatureTriggerKind } from '../../../gen/meurpg/rules/v1/rules_pb';
import { combatant, encounter, reactionWindow, spellZone } from './combat-testing';
import { ContestPurpose, ContestStatus } from '../../../gen/meurpg/play/v1/contest_types_pb';
import { contestView } from './contest-testing';
import { sheetWindow } from './reactions';
import { contestQuestion, waitingContestId, waitingQuestion } from './waiting-question';

const plain = (s: string) => s.replace(/\u00a0/g, ' ');

const lyra = combatant({ id: 'me', label: 'Lyra', mine: true });

const win = (case_: string, value: object, over: object = {}) =>
  reactionWindow({
    id: `w-${case_}`,
    reactorId: 'me',
    prompt: { case: case_, value } as never,
    ...over,
  } as never);

const waiting = (over: object) => {
  const got = waitingQuestion(encounter({ combatants: [lyra], ...over } as never));
  return got && { ...got, line: plain(got.line) };
};
const one = (w: ReturnType<typeof reactionWindow>, over: object = {}) =>
  waiting({ reactionWindows: [w], ...over });

const offer = create(OpportunityOfferSchema, {
  id: 'o1',
  moverId: 'g2',
  moverLabel: 'Goblin 2',
  reactorId: 'me',
  reactorLabel: 'Lyra',
  forYou: true,
});

const save = (over: object = {}) =>
  create(EffectSavePromptSchema, {
    effectId: 'z1',
    zoneId: 'z1',
    zoneReason: 'zone_start',
    sourceNamePt: 'Raio Lunar',
    ability: 'con',
    abilityNamePt: 'Constituição',
    phase: EffectPhase.UNSPECIFIED,
    dc: 14,
    ...over,
  });

describe('the question that waits', () => {
  it('asks a reaction by the title of its sheet and the name of the reaction', () => {
    expect(one(win('shield', { spellNamePt: 'Escudo Arcano', slots: [] }))).toEqual({
      icon: 'shield',
      title: 'Você foi atingido',
      line: 'Usar Escudo Arcano?',
    });
  });

  it('says no damage and no DC', () => {
    const got = one(win('hellishRebuke', { aggressorLabel: 'Goblin', saveDc: 13, options: [] }));
    expect(got).toMatchObject({ title: 'Você sofreu dano', line: 'Usar Repreensão Infernal?' });
  });

  it('names who is casting for a counterspell', () => {
    expect(one(win('counterspell', { casterLabel: 'Mago Goblin', slotOptions: [] }))).toMatchObject(
      { title: 'Mago Goblin está conjurando', line: 'Usar Contramágica?' },
    );
  });

  it('words a concentration save', () => {
    expect(one(win('concentrationSave', { spellNamePt: 'Teia', damageTaken: 24, dc: 12 }))).toEqual(
      {
        icon: 'hourglass_empty',
        title: 'Concentração em risco',
        line: 'Teste de concentração',
      },
    );
  });

  it("titles a zone's save with the zone and its caster, and never says the DC", () => {
    expect(
      one(win('effectSave', save()), {
        zones: [spellZone({ id: 'z1', ownerLabel: 'Bram' } as never)],
      }),
    ).toEqual({
      icon: 'wb_twilight',
      title: 'Raio Lunar de Bram',
      line: 'Teste de resistência de Constituição',
    });
  });

  it("words a save that is no zone's", () => {
    expect(one(win('effectSave', save({ zoneId: '', sourceNamePt: 'Cegueira' })))).toMatchObject({
      title: 'Teste de resistência',
      line: 'Teste de resistência de Constituição',
    });
  });

  it('asks the second step of Deflect Missiles with the title and the question of its sheet, without numbers', () => {
    const throwBack = win('deflectThrow', { kiLeft: 2, normalRangeFt: 20, longRangeFt: 60 });
    expect(one(throwBack, { opportunityOffers: [offer] })).toEqual({
      icon: 'swap_calls',
      title: 'Defletir Projéteis',
      line: 'Devolver o ataque?',
    });
  });

  it('has words for every window whose sheet the session opens', () => {
    const cases = ReactionWindowSchema.oneofs.find((o) => o.localName === 'prompt')!.fields;
    const noSheet: string[] = [];
    for (const field of cases) {
      const value = field.fieldKind === 'message' ? create(field.message) : {};
      const e = encounter({
        combatants: [lyra],
        // A contest's window has its own kind, and the sheets of the windows never see it.
        reactionWindows: [
          win(field.localName, value, {
            kind: field.localName === 'contest' ? ReactionKind.CONTEST : ReactionKind.UNSPECIFIED,
          }),
        ],
      } as never);
      if (!sheetWindow(e)) {
        noSheet.push(field.localName);
        continue;
      }
      const got = waitingQuestion(e);
      expect(got?.title, field.localName).toBeTruthy();
      expect(got?.line, field.localName).toBeTruthy();
    }
    // The master's cards, and the contest (read apart): a new kind of prompt has to be worded or listed here.
    expect(noSheet.sort()).toEqual([
      'contest',
      'hellishRebukeSave',
      'legendaryResistance',
      'masterCheck',
      'parry',
    ]);
  });

  it.each([
    [EffectPhase.START, 'Começo do seu turno'],
    [EffectPhase.END, 'Fim do seu turno'],
  ])("titles a save that is no zone's as its sheet does, at a turn (%s)", (phase, title) => {
    expect(one(win('effectSave', save({ zoneId: '', phase })))).toMatchObject({
      title,
      line: 'Teste de resistência de Constituição',
    });
  });

  it('asks a readied action with the title and the question of its sheet, without the metres of a move', () => {
    const readier = (kind: ReadiedKind, over: object = {}) =>
      combatant({
        id: 'me',
        label: 'Lyra',
        mine: true,
        readied: create(ReadiedActionSchema, {
          id: 'r1',
          kind,
          actionNamePt: 'Espada longa',
          status: ReadiedStatus.WAITING,
          ...over,
        }),
      });
    const w = reactionWindow({ id: 'r', kind: ReactionKind.READIED, reactorId: 'me' });
    expect(one(w, { combatants: [readier(ReadiedKind.ATTACK)] })).toEqual({
      icon: 'alarm',
      title: 'Ação preparada',
      line: 'Atacar com a Espada longa agora?',
    });
    expect(one(w, { combatants: [readier(ReadiedKind.MOVE, { moveFt: 30 })] })).toMatchObject({
      line: 'Mover agora?',
    });
  });

  it('says nothing of a readied spell the player already released and that waits for an answer', () => {
    const readied = create(ReadiedActionSchema, {
      id: 'r1',
      kind: ReadiedKind.SPELL,
      actionNamePt: 'Raio de Bruxa',
      status: ReadiedStatus.WAITING,
    });
    const me = combatant({ id: 'me', label: 'Lyra', mine: true, readied });
    const w = reactionWindow({ id: 'r', kind: ReactionKind.READIED, reactorId: 'me' });
    const reactionWait = {
      titlePt: 'Esperando o mestre',
      detailPt: 'A sua conjuração se resolve quando ele responder.',
    };
    expect(one(w, { combatants: [me] })).not.toBeNull();
    expect(one(w, { combatants: [me], reactionWait } as never)).toBeNull();
  });

  it('asks a reaction feature with the title and the question of its sheet', () => {
    const w = reactionWindow({
      id: 'f',
      kind: ReactionKind.FEATURE,
      reactorId: 'me',
      trigger: {
        actorLabel: 'Zumbi 1',
        actionNamePt: 'Halo de esporos',
        distanceFt: 5,
        featureTrigger: FeatureTriggerKind.ENEMY_STARTS_TURN_WITHIN,
      },
    } as never);
    expect(one(w)).toEqual({
      icon: 'auto_awesome',
      title: 'Halo de esporos',
      line: 'Usar o Halo de esporos?',
    });
  });

  it('asks a maneuver without its dice', () => {
    const got = one(
      win('maneuverReduce', {
        attackerLabel: 'Goblin',
        damage: 7,
        options: [{ dieSides: 8, flatBonus: 3 }],
      }),
    );
    expect(got).toMatchObject({
      title: 'Você foi atingido corpo a corpo',
      line: 'Usar uma manobra?',
    });
  });

  it('asks for an opportunity attack when no window waits', () => {
    expect(waiting({ opportunityOffers: [offer] })).toEqual({
      icon: 'swords',
      title: 'Ataque de oportunidade',
      line: 'O Goblin 2 está saindo do seu alcance.',
    });
  });

  it("names the creature whose reach is left when it is not the player's own", () => {
    const wolf = create(OpportunityOfferSchema, {
      ...offer,
      reactorId: 'wolf',
      reactorLabel: 'Lobo 1',
    });
    expect(waiting({ opportunityOffers: [wolf] })?.line).toBe(
      'O Goblin 2 está saindo do alcance do Lobo 1.',
    );
  });

  it('puts the window before the opportunity offer, and shows one only', () => {
    expect(one(win('shield', { slots: [] }), { opportunityOffers: [offer] })?.title).toBe(
      'Você foi atingido',
    );
  });

  it("reads nothing of another's window or offer, the same as when nothing waits", () => {
    const theirs = win('shield', { slots: [] }, { forYou: false });
    const notMine = create(OpportunityOfferSchema, { ...offer, forYou: false });
    expect(
      waiting({
        reactionWindows: [theirs],
        opportunityOffers: [notMine],
        reactionWait: { titlePt: 'Esperando a reação de Bram', detailPt: '' },
      }),
    ).toBeNull();
    expect(waiting({})).toBeNull();
  });

  it('is nothing without a running fight', () => {
    expect(waitingQuestion(null)).toBeNull();
    expect(one(win('shield', { slots: [] }), { status: EncounterStatus.ENDED })).toBeNull();
  });
});

describe('the answer to a grapple or a shove', () => {
  const goblin = combatant({ id: 'g1', label: 'Goblin 1' });
  const window = (over: object = {}) =>
    reactionWindow({
      id: 'wc',
      kind: ReactionKind.CONTEST,
      prompt: { case: 'contest', value: { contestId: 'ct1' } } as never,
      ...over,
    } as never);
  const fight = (over: object = {}) =>
    encounter({ combatants: [lyra, goblin], reactionWindows: [window()], ...over } as never);
  const mine = (over: object = {}) =>
    contestView({ initiatorId: 'g1', defenderId: 'me', youAnswer: true, ...over } as never);

  it('asks for the contests only for a window of the player when nothing else waits', () => {
    expect(waitingContestId(fight())).toBe('ct1');
    expect(waitingContestId(fight({ reactionWindows: [window({ forYou: false })] }))).toBe('');
    expect(waitingContestId(fight({ opportunityOffers: [offer] }))).toBe('');
    expect(
      waitingContestId(fight({ reactionWindows: [window(), win('shield', { slots: [] })] })),
    ).toBe('');
    expect(waitingContestId(fight({ status: EncounterStatus.ENDED }))).toBe('');
    expect(waitingContestId(null)).toBe('');
  });

  it("says a grapple with the sheet's title and question, without the rule it cites", () => {
    const got = contestQuestion(fight(), [mine()]);
    expect(got && { ...got, line: plain(got.line) }).toEqual({
      icon: 'sports_kabaddi',
      title: 'Goblin 1 tenta agarrar você',
      line: 'Você escolhe Força (Atletismo) ou Destreza (Acrobacia) contra o teste dele.',
    });
  });

  it('says a shove', () => {
    expect(contestQuestion(fight(), [mine({ purpose: ContestPurpose.SHOVE })])?.title).toBe(
      'Goblin 1 tenta empurrar você',
    );
  });

  it("says nothing of a contest that is not the player's to answer", () => {
    expect(contestQuestion(fight(), [mine({ youAnswer: false })])).toBeNull();
    expect(contestQuestion(fight(), [mine({ status: ContestStatus.AWAITING_OUTCOME })])).toBeNull();
    expect(contestQuestion(fight(), [])).toBeNull();
  });

  it("says the choice of a won shove with the sheet's title and first line", () => {
    const won = contestView({
      purpose: ContestPurpose.SHOVE,
      status: ContestStatus.AWAITING_OUTCOME,
      initiatorId: 'me',
      defenderId: 'g1',
      youChoose: true,
    } as never);
    const got = contestQuestion(fight(), [won]);
    expect(got && { ...got, line: plain(got.line) }).toEqual({
      icon: 'sports_kabaddi',
      title: 'Empurrar o Goblin 1',
      line: 'Você venceu a disputa. Escolha o que fazer com o Goblin 1.',
    });
  });
});
