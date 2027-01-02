import { create } from '@bufbuild/protobuf';
import { TestBed } from '@angular/core/testing';
import { Code, ConnectError } from '@connectrpc/connect';

import {
  AttackDistance,
  AreaPlacement,
  AttackOutcome,
  AttackTargetsSchema,
  CombatantKind,
  EncounterBlockedReason,
  EncounterBlockedSchema,
  EncounterStatus,
  GetTurnOptionsResponseSchema,
  HeldRollOfferSchema,
  PendingDamageSchema,
  PendingDamageStatus,
  ReactionBusy,
  ReactionKind,
  ReactionWaitSchema,
  ReadiedActionSchema,
  ReadiedKind,
  ReadiedStatus,
  SpellTargetsSchema,
  TargetInReachSchema,
  CombatantState,
  SaveOutcome,
  SpellCastSchema,
} from '../../../../../gen/meurpg/play/v1/combat_pb';
import { LastingEffectOutcome } from '../../../../../gen/meurpg/play/v1/lasting_effects_pb';
import { RollMode } from '../../../../../gen/meurpg/play/v1/combat_rolls_pb';
import {
  AttackKind,
  AttackOptionSchema,
  SpellDetailsSchema,
  SpellHitPointEffectKind,
  TurnOptionsSchema,
} from '../../../../../gen/meurpg/rules/v1/rules_pb';
import { RULE_CANCELLED } from '../../../../core/combat/rule-warning';
import { MasterWarning } from '../../../../shared/rule-warning/master-warning';
import { SpellCatalog } from '../../../../core/combat/spell-catalog';
import { CombatClient } from '../../../../core/combat/combat-client';
import { fakeCombatClient } from '../../../../core/combat/combat-client-testing';
import { CombatState } from '../../../../core/combat/combat-state';
import { combatant, encounter, reactionWindow } from '../../../../core/combat/combat-testing';
import { EffectsClient } from '../../../../core/effects/effects-client';
import { ReactionQueue } from './reaction-queue';
import { MasterReleases } from './master-releases';
import { MasterAnswering } from '../../../../core/combat/master-answering';

const plain = (text: string | null | undefined) =>
  (text ?? '').replace(/ /g, ' ').replace(/\s+/g, ' ').trim();

const held = (over: Record<string, unknown> = {}) =>
  create(ReadiedActionSchema, {
    id: 'r1',
    triggerText: 'Quando o zumbi passar pela porta',
    kind: ReadiedKind.ATTACK,
    actionKey: 'equipment:longsword',
    actionNamePt: 'Espada longa',
    targetCombatantId: 'z1',
    status: ReadiedStatus.WAITING,
    ...over,
  } as never);

describe("ReactionQueue, a readied action's window (#582, board 582-05)", () => {
  const turnOptions = vi.fn();
  const rollDamage = vi.fn();
  const log = vi.fn();
  const api = {
    answerReaction: vi.fn(),
    markReactionRolling: vi.fn(),
    turnOptions,
    rollDamage,
    log,
  };
  /** Makes the next reads of the held spell's details fail. */
  let spellFails = false;
  /** Without a map: the options say how far the creature is, beyond the range alone. */
  let far = false;

  function setup(
    row: Record<string, unknown> = {},
    window: Record<string, unknown> = {},
    wait = false,
    spellTargets: Record<string, unknown>[] = [],
    extra: {
      rollMode?: RollMode;
      images?: object;
      warns?: boolean | 'cancel';
      optionsFail?: boolean;
    } = {},
  ) {
    turnOptions.mockReset().mockResolvedValue(
      create(GetTurnOptionsResponseSchema, {
        options: create(TurnOptionsSchema, {
          attacks: [
            create(AttackOptionSchema, {
              enabled: true,
              attack: {
                key: 'equipment:longsword',
                kind: AttackKind.WEAPON,
                melee: true,
                rangeFt: 5,
                attackBonus: 6,
              },
            } as never),
          ],
        }),
        spellTargets: spellTargets.map((t) => create(SpellTargetsSchema, t as never)),
        attackTargets: [
          create(AttackTargetsSchema, {
            attackKey: 'equipment:longsword',
            targets: [
              create(TargetInReachSchema, {
                combatantId: 'z1',
                label: 'Zumbi 1',
                distanceFt: 5,
                atDistance: far ? [{ distance: AttackDistance.BEYOND }] : [],
                rollMode: extra.rollMode,
                ...extra.images,
              }),
            ],
            distances: far ? [{ distance: AttackDistance.BEYOND, fromFt: 10, toFt: 0 }] : [],
          }),
        ],
      }),
    );
    if (extra.optionsFail) {
      turnOptions.mockRejectedValueOnce(new Error('offline'));
    }
    rollDamage.mockReset();
    log.mockReset().mockResolvedValue({ rounds: [] });
    api.answerReaction.mockReset().mockImplementation(async () => ({
      encounter: encounter({ revision: 9 } as never),
      result: undefined,
    }));
    TestBed.resetTestingModule();
    TestBed.configureTestingModule({
      providers: [
        MasterReleases,
        { provide: CombatClient, useValue: fakeCombatClient(api) },
        { provide: EffectsClient, useValue: { rollEffectSave: vi.fn() } },
        {
          provide: SpellCatalog,
          useValue: {
            details: async (_c: string, key: string) =>
              spellFails
                ? Promise.reject(new Error('offline'))
                : key === 'spell:sleep'
                  ? create(SpellDetailsSchema, {
                      spell: { key, level: 1 },
                      hitPointEffect: {
                        kind: SpellHitPointEffectKind.POOL,
                        poolDiceCount: 5,
                        poolDiceSides: 8,
                        poolDicePerLevel: 2,
                      },
                    } as never)
                  : create(SpellDetailsSchema, { spell: { key, level: 1 } } as never),
          },
        },
        ...(extra.warns
          ? [
              {
                // The master-warning confirmation: the server refuses the first send, and what the master confirms is sent once
                // again with the rules he confirmed. "Cancelar" sends nothing more.
                provide: MasterWarning,
                useValue: {
                  send: async (
                    _subject: unknown,
                    key: string,
                    call: (rules: string[] | undefined, key: string) => Promise<unknown>,
                  ) => {
                    await call(undefined, key).catch(() => undefined);
                    return extra.warns === 'cancel' ? RULE_CANCELLED : call(['RULE_X'], key);
                  },
                },
              },
            ]
          : []),
      ],
    });
    const fixture = TestBed.createComponent(ReactionQueue);
    const state = new CombatState();
    const first = encounter({
      combatants: [
        combatant({ id: 'tor', label: 'Tor', kind: CombatantKind.PLAYER, readied: held(row) }),
        combatant({ id: 'z1', label: 'Zumbi 1' }),
      ],
      reactionWindows: [
        reactionWindow({
          id: 'w1',
          kind: ReactionKind.READIED,
          groupId: 'fire-1',
          reactorId: 'tor',
          reactorLabel: 'Tor',
          reactorIsPlayer: true,
          answerNow: true,
          ...window,
        } as never),
      ],
      reactionWait: wait
        ? create(ReactionWaitSchema, {
            titlePt: 'Esperando o mestre',
            detailPt: 'Um ataque preparado espera outras reações',
          })
        : undefined,
    } as never);
    state.apply(first);
    api.markReactionRolling.mockReset().mockImplementation(async () => state.encounter()!);
    fixture.componentRef.setInput('encounter', first);
    fixture.componentRef.setInput('campaignId', 'camp');
    fixture.componentRef.setInput('state', state);
    fixture.detectChanges();
    return { fixture, state, el: fixture.nativeElement as HTMLElement };
  }
  /** The combat as a later read has it: the screen's state takes it, and the queue is handed it. */
  function push(s: ReturnType<typeof setup>, next: Record<string, unknown>): void {
    const e = encounter(next as never);
    s.state.apply(e);
    s.fixture.componentRef.setInput('encounter', e);
  }
  const buttons = (el: HTMLElement) =>
    Array.from(el.querySelectorAll<HTMLButtonElement>('.btns button'));
  async function settle(fixture: { whenStable(): Promise<unknown>; detectChanges(): void }) {
    await fixture.whenStable();
    fixture.detectChanges();
    await fixture.whenStable();
    fixture.detectChanges();
  }
  const step = (el: HTMLElement) => el.querySelector('[data-testid=master-step]') as HTMLElement;
  const stepButton = (el: HTMLElement, text: string) =>
    Array.from(el.querySelectorAll<HTMLButtonElement>('[data-testid=master-step] button')).find(
      (b) => plain(b.textContent).endsWith(text),
    )!;
  function typeInto(el: HTMLElement, index: number, value: string) {
    const field = step(el).querySelectorAll('input')[index];
    field.value = value;
    field.dispatchEvent(new Event('input'));
  }

  it('reads what it holds and the trigger, who it waits for, and "Deixar passar" first', async () => {
    const { fixture, el } = setup();
    await fixture.whenStable();
    fixture.detectChanges();
    const row = el.querySelector('.row') as HTMLElement;
    expect(plain(row.querySelector('.row__desc')?.textContent)).toBe(
      'Ação preparada: Espada longa no Zumbi 1 · “Quando o zumbi passar pela porta”',
    );
    expect(plain(row.querySelector('.row__status')?.textContent)).toMatch(
      /^hourglass_top Esperando Tor/,
    );
    expect(buttons(el).map((b) => plain(b.textContent))).toEqual([
      'Deixar passar',
      'Atacar por Tor',
    ]);
    expect(buttons(el).every((b) => !b.classList.contains('btn--off'))).toBe(true);
  });

  it('answers a readied attack with the dice of the app, and the pass with nothing', async () => {
    const { fixture, el } = setup();
    await fixture.whenStable();
    fixture.detectChanges();
    buttons(el)[1].click();
    await settle(fixture);
    stepButton(el, 'Rolar no app').click();
    await fixture.whenStable();
    expect(api.answerReaction).toHaveBeenCalledWith(
      'camp',
      'enc',
      'w1',
      { use: true, creatureIds: ['z1'], die: { inApp: true } },
      expect.any(String),
    );
    api.answerReaction.mockClear();
    await settle(fixture);
    buttons(el)[0].click();
    await fixture.whenStable();
    expect(api.answerReaction).toHaveBeenCalledWith(
      'camp',
      'enc',
      'w1',
      { use: false },
      expect.any(String),
    );
  });

  it('says the wait the server writes while another window holds the roll, with both buttons off', () => {
    const { el } = setup({}, { answerNow: false }, true);
    expect(plain(el.querySelector('.row')?.textContent)).toContain(
      'Esperando o mestre · Um ataque preparado espera outras reações',
    );
    expect(buttons(el).every((b) => b.classList.contains('btn--off'))).toBe(true);
  });

  it('asks the master who a readied attack is aimed at when the trigger named no one, and keeps it off until he picks', async () => {
    const { fixture, el } = setup({ targetCombatantId: '' });
    await fixture.whenStable();
    fixture.detectChanges();
    expect(plain(el.querySelector('legend')?.textContent)).toBe('Em quem · 1 criatura ao alcance');
    expect(buttons(el)[1].classList.contains('btn--off')).toBe(true);
    buttons(el)[1].click();
    await fixture.whenStable();
    expect(api.answerReaction).not.toHaveBeenCalled();
    (el.querySelector('input[type=radio]') as HTMLInputElement).click();
    fixture.detectChanges();
    expect(buttons(el)[1].classList.contains('btn--off')).toBe(false);
    buttons(el)[1].click();
    await settle(fixture);
    stepButton(el, 'Rolar no app').click();
    await fixture.whenStable();
    expect(api.answerReaction).toHaveBeenCalledWith(
      'camp',
      'enc',
      'w1',
      { use: true, creatureIds: ['z1'], die: { inApp: true } },
      expect.any(String),
    );
  });

  it('releases a readied spell for the player from the queue, with the creature the master picks', async () => {
    const { fixture, el } = setup({
      kind: ReadiedKind.SPELL,
      actionKey: 'spell:magic-missile',
      actionNamePt: 'Mísseis Mágicos',
      targetCombatantId: '',
    });
    await fixture.whenStable();
    fixture.detectChanges();
    expect(buttons(el).map((b) => plain(b.textContent))).toEqual([
      'Deixar passar',
      'Soltar por Tor',
    ]);
    expect(el.querySelector('.row__status[id$="-off"]')).toBeNull();
    expect(buttons(el)[1].classList.contains('btn--off')).toBe(false);
    (el.querySelector('input[type=radio]') as HTMLInputElement).click();
    fixture.detectChanges();
    buttons(el)[1].click();
    await fixture.whenStable();
    expect(api.answerReaction).toHaveBeenCalledWith(
      'camp',
      'enc',
      'w1',
      { use: true, creatureIds: ['tor'], die: { inApp: true } },
      expect.any(String),
    );
  });

  it('opens the map for a held move with "Mover por Tor", and answers nothing', async () => {
    const { fixture, el } = setup({ kind: ReadiedKind.MOVE, moveFt: 25, actionNamePt: '' });
    const asked = vi.fn();
    fixture.componentInstance.release.subscribe(asked);
    await fixture.whenStable();
    fixture.detectChanges();
    expect(buttons(el).map((b) => plain(b.textContent))).toEqual([
      'Deixar passar',
      'Mover por Tor',
    ]);
    expect(plain(el.querySelector('.row')?.textContent)).not.toContain('Mover é pelo mapa');
    expect(buttons(el)[1].classList.contains('btn--off')).toBe(false);
    buttons(el)[1].click();
    await fixture.whenStable();
    expect(asked).toHaveBeenCalledWith(expect.objectContaining({ plan: null }));
    expect(asked.mock.calls[0][0].window.id).toBe('w1');
    expect(api.answerReaction).not.toHaveBeenCalled();
  });

  it('opens the map for a held spell that needs it with "Soltar por Tor", handing the plan', async () => {
    const { fixture, el } = setup(
      {
        kind: ReadiedKind.SPELL,
        actionKey: 'spell:fireball',
        actionNamePt: 'Bola de Fogo',
        targetCombatantId: '',
      },
      {},
      false,
      [{ spellKey: 'spell:fireball', placement: AreaPlacement.POINT }],
    );
    const asked = vi.fn();
    fixture.componentInstance.release.subscribe(asked);
    await fixture.whenStable();
    fixture.detectChanges();
    expect(buttons(el).map((b) => plain(b.textContent))).toEqual([
      'Deixar passar',
      'Soltar por Tor',
    ]);
    buttons(el)[1].click();
    await fixture.whenStable();
    expect(asked).toHaveBeenCalledWith(
      expect.objectContaining({ plan: expect.objectContaining({ onMap: true }) }),
    );
    expect(api.answerReaction).not.toHaveBeenCalled();
  });

  it('says only "Esperando Tor" when the mark is a player choosing targets, not a map release', () => {
    const { fixture, el } = setup({}, { rolling: true });
    fixture.componentRef.setInput('autoLeft', { w1: 108 });
    fixture.detectChanges();
    expect(plain(el.querySelector('[data-testid=readied-wait]')?.textContent)).toBe(
      'hourglass_top Esperando Tor · passa sozinho em 1 min 48 s',
    );
  });

  it('says "No mapa · passa sozinho em ..." while the player is on the map, and "Esperando Tor" when back (857-08)', async () => {
    const left = { w1: 108 };
    const move = { kind: ReadiedKind.MOVE, moveFt: 25, actionNamePt: '' };
    const { fixture, el } = setup(move, { rolling: true });
    fixture.componentRef.setInput('autoLeft', left);
    fixture.detectChanges();
    expect(plain(el.querySelector('[data-testid=readied-wait]')?.textContent)).toContain(
      'location_on No mapa · passa sozinho em 1 min 48 s',
    );
    fixture.componentRef.setInput('autoLeft', { w1: 72 });
    const back = setup(move, { rolling: false });
    back.fixture.componentRef.setInput('autoLeft', { w1: 72 });
    back.fixture.detectChanges();
    expect(plain(back.el.querySelector('[data-testid=readied-wait]')?.textContent)).toBe(
      'hourglass_top Esperando Tor · passa sozinho em 1 min 12 s',
    );
    expect(back.el.querySelector('[data-testid=readied-wait]')?.classList).toContain(
      'row__status--wait',
    );
  });

  it('without a map ties the use button to the line of a creature beyond the range', async () => {
    far = true;
    const { fixture, el } = setup();
    await fixture.whenStable();
    fixture.detectChanges();
    await fixture.whenStable();
    fixture.detectChanges();
    const line = el.querySelector('app-distance-row [role="status"]')!;
    expect(line.id).toContain('r1-');
    expect(buttons(el)[1].getAttribute('aria-describedby')!.split(' ')).toContain(line.id);
    far = false;
  });

  describe('the step where the master rolls for the player (#938, boards 938-05 and 938-06)', () => {
    // A test here that takes the clock gives it back even when it fails.
    afterEach(() => vi.useRealTimers());

    const RESOLVED = 'A ação preparada de Tor foi usada. O resultado está no registro do combate.';
    async function open(
      row: Record<string, unknown> = {},
      spellTargets: Record<string, unknown>[] = [],
      extra: {
        rollMode?: RollMode;
        images?: object;
        warns?: boolean | 'cancel';
        optionsFail?: boolean;
      } = {},
      label = 'Atacar por Tor',
    ) {
      const s = setup(row, {}, false, spellTargets, extra);
      // Two turns: a read of the held spell that fails settles a turn after one that works.
      await settle(s.fixture);
      await settle(s.fixture);
      buttons(s.el)
        .find((b) => plain(b.textContent) === label)!
        .click();
      await settle(s.fixture);
      return s;
    }
    const sent = () => api.answerReaction.mock.calls[0]?.[3];
    async function typeD20(s: Awaited<ReturnType<typeof open>>, face: string) {
      stepButton(s.el, 'Digitar por Tor').click();
      await settle(s.fixture);
      typeInto(s.el, 0, face);
      await settle(s.fixture);
    }

    it('opens in the row with the two ways and "Voltar", no filled button, and answers nothing', async () => {
      const { el } = await open();
      expect(plain(step(el).textContent)).toContain('Role 1d20 para Espada longa (+6)');
      expect(
        Array.from(step(el).querySelectorAll('button')).map((b) => plain(b.textContent)),
      ).toEqual(['casinoRolar no app', 'Digitar por Tor', 'arrow_backVoltar']);
      expect(
        el.querySelectorAll('[data-testid=master-step] .mat-mdc-unelevated-button'),
      ).toHaveLength(0);
      expect(plain(el.textContent)).toContain('Você responde por Tor');
      expect(plain(el.textContent)).not.toContain('o relógio espera');
      expect(plain(el.textContent)).toContain(
        'Tor ainda pode responder no próprio aparelho: vale a primeira resposta.',
      );
      expect(api.answerReaction).not.toHaveBeenCalled();
    });

    const said = (el: HTMLElement) =>
      plain(el.querySelector('.mr-visually-hidden[aria-live=polite]')?.textContent);

    for (const kind of ['reactions', 'question'] as const) {
      it(`gives the step back, with the typed number, when the server dropped the roll it held (${kind})`, async () => {
        const { s } = await sendHeld(kind);
        // Still waiting: the window takes no answer.
        push(s, stillOpen(5, false));
        await settle(s.fixture);
        await settle(s.fixture);
        expect(step(s.el).querySelector('input')).toBeNull();
        expect(TestBed.inject(MasterAnswering).ids().has('w1')).toBe(false);
        push(s, stillOpen(6, true));
        await settle(s.fixture);
        await settle(s.fixture);
        expect(plain(step(s.el).textContent)).toContain(
          'A jogada de Tor não aconteceu. Dá para enviar de novo.',
        );
        expect(step(s.el).querySelector('input')?.value).toBe('14');
        expect(stepButton(s.el, 'Confirmar 14')).toBeDefined();
        expect(TestBed.inject(MasterAnswering).ids().has('w1')).toBe(true);
      });
    }

    it('reads the pass again after the step was given back', async () => {
      const { s } = await sendHeld('reactions');
      push(s, stillOpen(5, true));
      await settle(s.fixture);
      await settle(s.fixture);
      log.mockResolvedValue(passLine(ReadiedStatus.IGNORED));
      push(s, { revision: 6, combatants: [tor()], reactionWindows: [] });
      await settle(s.fixture);
      await settle(s.fixture);
      expect(plain(step(s.el).textContent)).toContain(
        'A ação preparada de Tor foi deixada passar.',
      );
    });

    it('draws the title of a weapon’s damage of several types compact', async () => {
      const s = await open();
      api.answerReaction.mockImplementation(async () => ({
        encounter: encounter({ revision: 5, reactionWindows: [], combatants: [] } as never),
        result: { used: true },
        attackRoll: { outcome: AttackOutcome.HIT, d20: { total: 20, faces: [14], modifier: 6 } },
        pendingDamage: create(PendingDamageSchema, { ...hit, parts: twoTypes } as never),
      }));
      await typeD20(s, '14');
      stepButton(s.el, 'Confirmar 14').click();
      await settle(s.fixture);
      stepButton(s.el, 'Digitar o resultado').click();
      await settle(s.fixture);
      expect(step(s.el).querySelector('app-multi-roll .type--compact')).not.toBeNull();
    });

    it('says the readier fell, not that the play resolved, when the window left with no roll', async () => {
      const { s } = await sendHeld('reactions');
      push(s, {
        revision: 5,
        combatants: [
          tor({ state: CombatantState.DOWN }),
          combatant({ id: 'z1', label: 'Zumbi 1' }),
        ],
        reactionWindows: [],
      });
      await settle(s.fixture);
      await settle(s.fixture);
      expect(plain(step(s.el).textContent)).toContain('Condição Caído.');
      expect(plain(step(s.el).textContent)).not.toContain('já se resolveu');
      expect(stepButton(s.el, 'Fechar')).toBeDefined();
    });

    const passLine = (status: ReadiedStatus) => ({
      rounds: [{ entries: [{ readiedFired: { readiedId: 'r1', status } }] }],
    });

    it('says the action was let pass, not by whom, when the log has the pass', async () => {
      const s = await open();
      log.mockResolvedValue(passLine(ReadiedStatus.IGNORED));
      push(s, { revision: 2, combatants: [tor()], reactionWindows: [] });
      await settle(s.fixture);
      await settle(s.fixture);
      expect(plain(step(s.el).textContent)).toContain(
        'A ação preparada de Tor foi deixada passar.',
      );
      expect(plain(step(s.el).textContent)).not.toContain('A janela fechou');
    });

    it('keeps "A janela fechou." when the log says nothing of a pass', async () => {
      const s = await open();
      push(s, { revision: 2, combatants: [tor()], reactionWindows: [] });
      await settle(s.fixture);
      await settle(s.fixture);
      expect(plain(step(s.el).textContent)).toContain('A janela fechou.');
      expect(plain(step(s.el).textContent)).not.toContain('deixada passar');
    });

    it('never shows the failure again after a retry that worked, in the step or in the row', async () => {
      spellFails = true;
      const s = await open(
        { kind: ReadiedKind.SPELL, actionKey: 'spell:sleep', actionNamePt: 'Sono', slotLevel: 1 },
        [{ spellKey: 'spell:sleep', maxTargets: 0, targets: [] }],
        { optionsFail: true },
        'Soltar por Tor',
      );
      // The options load now, the details still do not.
      stepButton(s.el, 'Tentar de novo').click();
      await settle(s.fixture);
      expect(plain(step(s.el).textContent)).toContain('Não deu para ler a magia.');
      spellFails = false;
      stepButton(s.el, 'Tentar de novo').click();
      await settle(s.fixture);
      await settle(s.fixture);
      expect(step(s.el)).not.toBeNull();
      expect(stepButton(s.el, 'Digitar por Tor')).toBeDefined();
      stepButton(s.el, 'Voltar').click();
      await settle(s.fixture);
      expect(plain(s.el.textContent)).not.toContain('Não deu para ler');
      buttons(s.el)[1].click();
      await settle(s.fixture);
      expect(plain(step(s.el).textContent)).not.toContain('Não deu para ler');
      expect(stepButton(s.el, 'Digitar por Tor')).toBeDefined();
    });

    for (const kind of ['reactions', 'question'] as const) {
      it(`says in the live region what waits, not that the reaction was used (${kind})`, async () => {
        const { s } = await sendHeld(kind);
        expect(said(s.el)).not.toContain('Reação usada.');
        expect(said(s.el)).toContain('A jogada de Tor espera');
      });
    }

    for (const reads of ['the read before the use', 'the read after the answer'] as const) {
      it(`takes no older damage for this release with the options not loaded (${reads})`, async () => {
        const s = await open({}, [], { optionsFail: true });
        if (reads === 'the read after the answer') {
          turnOptions.mockRejectedValueOnce(new Error('offline'));
        }
        turnOptions.mockResolvedValue(owing());
        api.answerReaction.mockImplementation(async () => ({
          encounter: encounter(stillOpen(1, false) as never),
          result: { used: false },
        }));
        stepButton(s.el, 'Rolar no app').click();
        await settle(s.fixture);
        push(s, gone(5));
        await settle(s.fixture);
        await settle(s.fixture);
        expect(plain(step(s.el).textContent)).not.toContain('Acertou: role o dano.');
        expect(plain(step(s.el).textContent)).toContain(RESOLVED);
      });
    }

    const ray = (id: string, status: PendingDamageStatus) =>
      create(PendingDamageSchema, {
        id,
        attackerId: 'tor',
        targetId: 'z1',
        status,
        diceCount: 2,
        diceSides: 6,
      } as never);

    it('opens the damage field of the next ray empty, and compact as the d20’s title', async () => {
      const s = await open();
      api.answerReaction.mockImplementation(async () => ({
        encounter: encounter({ revision: 5, reactionWindows: [], combatants: [] } as never),
        result: { used: true },
        cast: create(SpellCastSchema, {
          spellKey: 'spell:scorching-ray',
          targets: [{ combatantId: 'z1', outcome: AttackOutcome.HIT, pendingDamageId: 'p1' }],
          pendingDamages: [
            ray('p1', PendingDamageStatus.AWAITING_ROLL),
            ray('p2', PendingDamageStatus.AWAITING_ROLL),
          ],
        } as never),
      }));
      rollDamage.mockImplementation(async () => ({
        encounter: encounter({ revision: 6 } as never),
        pending: ray('p1', PendingDamageStatus.APPLIED),
        cast: [],
      }));
      await typeD20(s, '14');
      // The second ray is still owed when the step reads the combat again.
      turnOptions.mockResolvedValue(
        create(GetTurnOptionsResponseSchema, {
          pendingDamages: [ray('p2', PendingDamageStatus.AWAITING_ROLL)],
        }),
      );
      stepButton(s.el, 'Confirmar 14').click();
      await settle(s.fixture);
      stepButton(s.el, 'Digitar por Tor').click();
      await settle(s.fixture);
      expect(step(s.el).querySelector('app-roll-picker .type--compact')).not.toBeNull();
      typeInto(s.el, 0, '7');
      await settle(s.fixture);
      stepButton(s.el, 'Confirmar 7').click();
      await settle(s.fixture);
      await settle(s.fixture);
      stepButton(s.el, 'Digitar por Tor').click();
      await settle(s.fixture);
      expect(step(s.el).querySelector('input')?.value).toBe('');
    });

    it('names the condition a released held spell gave, as the master reads it (#1934)', async () => {
      const s = await open();
      api.answerReaction.mockImplementation(async () => ({
        encounter: encounter({
          revision: 5,
          reactionWindows: [],
          combatants: [
            combatant({
              id: 'z1',
              label: 'Zumbi 1',
              effects: [
                {
                  sourceKey: 'spell:hold-person',
                  casterId: 'tor',
                  conditionNamesPt: ['Paralisado'],
                },
              ],
            } as never),
          ],
        } as never),
        result: { used: true },
        cast: create(SpellCastSchema, {
          spellKey: 'spell:hold-person',
          targets: [
            {
              combatantId: 'z1',
              save: { outcome: SaveOutcome.FAILED },
              lastingEffect: LastingEffectOutcome.APPLIED,
            },
          ],
        } as never),
      }));
      await typeD20(s, '14');
      stepButton(s.el, 'Confirmar 14').click();
      await settle(s.fixture);
      expect(plain(s.el.querySelector('app-cast-result')?.textContent)).toContain(
        'Condição Paralisado.',
      );
    });

    it('draws the title of a weapon’s damage compact, as the d20’s', async () => {
      const s = await open();
      api.answerReaction.mockImplementation(async () => ({
        encounter: encounter({ revision: 5, reactionWindows: [], combatants: [] } as never),
        result: { used: true },
        attackRoll: { outcome: AttackOutcome.HIT, d20: { total: 20, faces: [14], modifier: 6 } },
        pendingDamage: hit,
      }));
      await typeD20(s, '14');
      stepButton(s.el, 'Confirmar 14').click();
      await settle(s.fixture);
      stepButton(s.el, 'Digitar por Tor').click();
      await settle(s.fixture);
      expect(step(s.el).querySelector('app-attack-damage-step .type--compact')).not.toBeNull();
    });

    it('closes with "Voltar", back to the two answers, and answers nothing', async () => {
      const s = await open();
      stepButton(s.el, 'Voltar').click();
      await settle(s.fixture);
      expect(step(s.el)).toBeNull();
      expect(plain(s.el.textContent)).not.toContain('Você responde por');
      expect(api.answerReaction).not.toHaveBeenCalled();
    });

    describe('what the open step tells the server, so it does not pass the window', () => {
      const MARK = ['camp', 'enc', 'w1', false];
      const marks = () => api.markReactionRolling.mock.calls;
      const wait = (ms: number) => vi.advanceTimersByTimeAsync(ms);

      beforeEach(() => vi.useFakeTimers({ toFake: ['setInterval', 'clearInterval'] }));
      afterEach(() => vi.useRealTimers());

      it('calls when it opens, again at 10 s and at 20 s, and not in between', async () => {
        await open();
        expect(marks()).toEqual([MARK]);
        await wait(9999);
        expect(marks()).toHaveLength(1);
        await wait(1);
        expect(marks()).toEqual([MARK, MARK]);
        await wait(10_000);
        expect(marks()).toEqual([MARK, MARK, MARK]);
      });

      it('calls once more on "Voltar", and no more', async () => {
        const s = await open();
        stepButton(s.el, 'Voltar').click();
        await settle(s.fixture);
        expect(marks()).toEqual([MARK, MARK]);
        await wait(30_000);
        expect(marks()).toHaveLength(2);
      });

      it('calls no more once the step is answered, nor on "Fechar"', async () => {
        const s = await open();
        api.answerReaction.mockImplementation(async () => ({
          encounter: encounter(gone(5) as never),
          result: { used: true },
          attackRoll: { outcome: AttackOutcome.MISS, d20: { total: 8, faces: [2], modifier: 6 } },
        }));
        stepButton(s.el, 'Rolar no app').click();
        await settle(s.fixture);
        await wait(30_000);
        expect(marks()).toEqual([MARK]);
        stepButton(s.el, 'Fechar').click();
        await settle(s.fixture);
        expect(marks()).toEqual([MARK]);
      });

      it('calls no more once the view is gone', async () => {
        await open();
        TestBed.resetTestingModule();
        await wait(30_000);
        expect(marks()).toEqual([MARK]);
      });

      it('calls no more once the combat ended', async () => {
        const s = await open();
        push(s, { ...stillOpen(5, true), status: EncounterStatus.ENDED });
        await settle(s.fixture);
        await wait(30_000);
        expect(marks()).toEqual([MARK]);
      });

      it('says nothing of a creature’s window', async () => {
        const s = setup({}, { reactorIsPlayer: false });
        await settle(s.fixture);
        buttons(s.el)[1].click();
        await settle(s.fixture);
        expect(step(s.el)).not.toBeNull();
        await wait(20_000);
        stepButton(s.el, 'Voltar').click();
        await settle(s.fixture);
        expect(marks()).toEqual([]);
      });

      it('applies the reply of the opening call only, not of a repeat nor of "Voltar"', async () => {
        const s = await open();
        const before = s.state.encounter();
        api.markReactionRolling.mockImplementation(async () =>
          encounter(stillOpen(99, true) as never),
        );
        await wait(10_000);
        await settle(s.fixture);
        expect(marks()).toHaveLength(2);
        expect(s.state.encounter()).toBe(before);
        stepButton(s.el, 'Voltar').click();
        await settle(s.fixture);
        expect(marks()).toHaveLength(3);
        expect(s.state.encounter()).toBe(before);
      });

      it('applies the reply of the opening call', async () => {
        const s = setup();
        await settle(s.fixture);
        api.markReactionRolling.mockImplementation(async () =>
          encounter(stillOpen(99, true) as never),
        );
        buttons(s.el)[1].click();
        await settle(s.fixture);
        expect(s.state.encounter()?.revision).toBe(99);
      });

      it('goes on calling while a call hangs', async () => {
        const s = setup();
        await settle(s.fixture);
        api.markReactionRolling.mockImplementation(() => new Promise(() => undefined));
        buttons(s.el)[1].click();
        await settle(s.fixture);
        await wait(30_000);
        expect(marks()).toHaveLength(4);
      });

      for (const kind of ['reactions', 'question'] as const) {
        it(`calls at once when the roll the server held is given back (${kind})`, async () => {
          const { s } = await sendHeld(kind);
          push(s, stillOpen(5, false));
          await settle(s.fixture);
          await settle(s.fixture);
          await wait(30_000);
          expect(marks()).toEqual([MARK]);
          push(s, stillOpen(6, true));
          await settle(s.fixture);
          await settle(s.fixture);
          expect(marks()).toEqual([MARK, MARK]);
        });
      }

      it('keeps calling, and writes no error, after a refusal', async () => {
        const s = setup();
        await settle(s.fixture);
        api.markReactionRolling.mockRejectedValue(new ConnectError('x', Code.Unavailable));
        buttons(s.el)[1].click();
        await settle(s.fixture);
        await wait(10_000);
        expect(marks()).toHaveLength(2);
        expect(step(s.el).querySelector('[role=alert]')).toBeNull();
      });
    });

    // A tapped button does not take the focus on iOS: the press itself says the master left the field.
    it('forgets the typed field on a press on another control, and keeps it on any other press', async () => {
      const s = await open();
      await typeD20(s, '14');
      const release = TestBed.inject(MasterReleases).of('w1')!;
      const field = step(s.el).querySelector('input')!;
      const enter = () => {
        field.blur();
        field.focus();
        expect(release.beingTyped()).toBe(true);
      };
      const press = (target: Element) =>
        target.dispatchEvent(new MouseEvent('pointerdown', { bubbles: true }));
      const outside = document.createElement('div');
      outside.innerHTML =
        '<p>texto</p><button type="button"><span>a</span></button><a href="#x">b</a>' +
        '<input type="radio" id="other-radio" /><label for="other-radio">c</label>';
      document.body.append(outside);
      try {
        enter();
        press(outside.querySelector('p')!);
        press(field);
        expect(release.beingTyped()).toBe(true);
        for (const selector of ['button span', 'a', 'input', 'label']) {
          enter();
          press(outside.querySelector(selector)!);
          expect(release.beingTyped(), selector).toBe(false);
        }
        enter();
        press(stepButton(s.el, 'Voltar'));
        expect(release.beingTyped()).toBe(false);
      } finally {
        outside.remove();
      }
    });

    it('takes the d20 the master types, with no total box, and sends it', async () => {
      const s = await open();
      await typeD20(s, '14');
      expect(plain(step(s.el).textContent)).toContain(
        'Digite o número que saiu no d20 de Tor (1 a 20).',
      );
      expect(plain(step(s.el).textContent)).toContain('+ 6 de bônus');
      stepButton(s.el, 'Confirmar 14').click();
      await settle(s.fixture);
      expect(sent()).toEqual({ use: true, creatureIds: ['z1'], die: { typed: 14 } });
    });

    it('sends the typed number once more with the master-warning confirmation, after the refusal', async () => {
      const s = await open({}, [], { warns: true });
      await typeD20(s, '14');
      api.answerReaction.mockRejectedValueOnce(new Error('warned'));
      stepButton(s.el, 'Confirmar 14').click();
      await settle(s.fixture);
      const answer = { use: true, creatureIds: ['z1'], die: { typed: 14 } };
      expect(api.answerReaction.mock.calls.map((c) => c[3])).toEqual([
        answer,
        { ...answer, confirmedRules: ['RULE_X'] },
      ]);
    });

    it('keeps the typed number and sends nothing more when the warning is cancelled', async () => {
      const s = await open({}, [], { warns: 'cancel' });
      await typeD20(s, '14');
      api.answerReaction.mockRejectedValueOnce(new Error('warned'));
      stepButton(s.el, 'Confirmar 14').click();
      await settle(s.fixture);
      expect(api.answerReaction).toHaveBeenCalledTimes(1);
      expect(step(s.el).querySelector('input')!.value).toBe('14');
    });

    it('draws neither of the row’s two answers while the step is open', async () => {
      const s = await open();
      expect(buttons(s.el)).toHaveLength(0);
      stepButton(s.el, 'Voltar').click();
      await settle(s.fixture);
      expect(buttons(s.el).map((b) => plain(b.textContent))).toEqual([
        'Deixar passar',
        'Atacar por Tor',
      ]);
    });

    const stepTexts = (el: HTMLElement) =>
      Array.from(step(el).querySelectorAll('button')).map((b) => plain(b.textContent));

    for (const unread of [
      {
        name: 'the turn options',
        row: {},
        extra: { optionsFail: true },
        label: 'Atacar por Tor',
        reason: 'Não deu para ler quem está ao alcance.',
      },
      {
        name: "the held spell's details",
        row: {
          kind: ReadiedKind.SPELL,
          actionKey: 'spell:sleep',
          actionNamePt: 'Sono',
          slotLevel: 1,
        },
        extra: {},
        label: 'Soltar por Tor',
        reason: 'Não deu para ler a magia.',
      },
    ]) {
      it(`rolls nothing by itself when ${unread.name} did not load: the reason, a retry and the app`, async () => {
        spellFails = unread.row.kind === ReadiedKind.SPELL;
        const s = await open(
          unread.row,
          [{ spellKey: 'spell:sleep', maxTargets: 0, targets: [] }],
          unread.extra,
          unread.label,
        );
        spellFails = false;
        expect(api.answerReaction).not.toHaveBeenCalled();
        expect(plain(step(s.el).textContent)).toContain(unread.reason);
        expect(stepTexts(s.el)).toEqual([
          'Tentar de novo',
          'casinoRolar no app',
          'arrow_backVoltar',
        ]);
        stepButton(s.el, 'Tentar de novo').click();
        await settle(s.fixture);
        expect(stepTexts(s.el)).toContain('Digitar por Tor');
        expect(api.answerReaction).not.toHaveBeenCalled();
      });
    }

    it('rolls in the app for what did not load only when the master says so', async () => {
      const s = await open({}, [], { optionsFail: true });
      stepButton(s.el, 'Rolar no app').click();
      await settle(s.fixture);
      // Nothing was picked without the list: the server releases at the creature named when the action was readied.
      expect(sent()).toEqual({ use: true, die: { inApp: true } });
    });

    const hit = create(PendingDamageSchema, {
      id: 'p1',
      attackerId: 'tor',
      targetId: 'z1',
      attackKey: 'equipment:longsword',
      status: PendingDamageStatus.AWAITING_ROLL,
      diceCount: 1,
      diceSides: 8,
      bonus: 3,
    } as never);
    const twoTypes = [
      {
        key: 'sword',
        labelPt: 'Espada longa',
        diceCount: 1,
        diceSides: 8,
        flat: 3,
        damageTypeKey: 'damage-type:slashing',
        damageTypePt: 'cortante',
      },
      {
        key: 'frost',
        labelPt: 'Geada no Punho',
        diceCount: 1,
        diceSides: 6,
        flat: 0,
        damageTypeKey: 'damage-type:cold',
        damageTypePt: 'frio',
      },
    ];
    const tor = (over: Record<string, unknown> = {}) =>
      combatant({ id: 'tor', label: 'Tor', kind: CombatantKind.PLAYER, ...over } as never);
    const gone = (revision: number) => ({
      revision,
      combatants: [tor({ reactionUsed: true }), combatant({ id: 'z1', label: 'Zumbi 1' })],
      reactionWindows: [],
    });
    const owing = () =>
      create(GetTurnOptionsResponseSchema, {
        options: create(TurnOptionsSchema, {}),
        pendingDamages: [hit],
      });

    const stillOpen = (revision: number, answerNow: boolean) => ({
      revision,
      combatants: [tor({ readied: held() }), combatant({ id: 'z1', label: 'Zumbi 1' })],
      reactionWindows: [
        reactionWindow({
          id: 'w1',
          kind: ReactionKind.READIED,
          reactorId: 'tor',
          reactorLabel: 'Tor',
          reactorIsPlayer: true,
          answerNow,
        } as never),
      ],
    });
    /** The use is sent with a 14 and the server holds the roll: for others' reactions, or for the roller's own question. */
    async function sendHeld(kind: 'reactions' | 'question') {
      const s = await open();
      // As the server does it: the window stays listed, taking no answer, while the roll waits.
      api.answerReaction.mockImplementation(async () => ({
        encounter: encounter(stillOpen(1, false) as never),
        ...(kind === 'reactions'
          ? { result: { used: false } }
          : {
              result: undefined,
              held: create(HeldRollOfferSchema, {
                holdId: 'h1',
                rollerLabel: 'Tor',
                attackKey: 'equipment:longsword',
              } as never),
            }),
      }));
      await typeD20(s, '14');
      stepButton(s.el, 'Confirmar 14').click();
      await settle(s.fixture);
      return { s };
    }

    for (const [kind, sentence] of [
      [
        'reactions',
        'A jogada de Tor espera as reações de outros. Assim que responderem, ela acontece.',
      ],
      ['question', 'A jogada de Tor espera a resposta à pergunta'],
    ] as const) {
      it(`stays while the roll waits (${kind}) and asks the damage it left`, async () => {
        const { s } = await sendHeld(kind);
        expect(plain(step(s.el)?.textContent)).toContain(sentence);
        expect(stepButton(s.el, 'Fechar')).toBeUndefined();
        turnOptions.mockResolvedValue(owing());
        push(s, gone(5));
        await settle(s.fixture);
        await settle(s.fixture);
        expect(plain(step(s.el).textContent)).toContain('Acertou: role o dano.');
        // Owed to this step: there is no way to close it until the damage is in, whoever rolls it.
        expect(stepButton(s.el, 'Fechar')).toBeUndefined();
        turnOptions.mockResolvedValue(create(GetTurnOptionsResponseSchema, {}));
        push(s, gone(6));
        await settle(s.fixture);
        await settle(s.fixture);
        expect(stepButton(s.el, 'Fechar')).toBeDefined();
      });

      it(`says the play is resolved when the roll that waited (${kind}) left nothing to read`, async () => {
        const { s } = await sendHeld(kind);
        push(s, gone(5));
        await settle(s.fixture);
        await settle(s.fixture);
        expect(plain(step(s.el).textContent)).toContain(RESOLVED);
        expect(stepButton(s.el, 'Fechar')).toBeDefined();
      });
    }

    it('reads no more for a result that waits once the view is gone', async () => {
      const { s } = await sendHeld('reactions');
      turnOptions.mockResolvedValue(owing());
      push(s, gone(5));
      await settle(s.fixture);
      await settle(s.fixture);
      expect(plain(step(s.el).textContent)).toContain('Acertou: role o dano.');
      turnOptions.mockReset().mockRejectedValue(new Error('offline'));
      vi.useFakeTimers({ toFake: ['setTimeout', 'clearTimeout'] });
      push(s, gone(6));
      await vi.advanceTimersByTimeAsync(0);
      expect(turnOptions).toHaveBeenCalled();
      TestBed.resetTestingModule();
      const calls = turnOptions.mock.calls.length;
      await vi.advanceTimersByTimeAsync(60_000);
      expect(turnOptions).toHaveBeenCalledTimes(calls);
    });

    it('reads the reply’s own combat on a retry answered late: it does not say it waits', async () => {
      const s = await open();
      api.answerReaction.mockImplementation(async () => ({
        encounter: encounter(gone(5) as never),
        result: { used: false },
      }));
      await typeD20(s, '14');
      stepButton(s.el, 'Confirmar 14').click();
      await settle(s.fixture);
      await settle(s.fixture);
      expect(plain(step(s.el).textContent)).not.toContain('espera as reações de outros');
      expect(plain(step(s.el).textContent)).toContain(RESOLVED);
    });

    it('does not announce a wait that the reply’s own combat already ended', async () => {
      const s = await open();
      api.answerReaction.mockImplementation(async () => ({
        encounter: encounter(gone(5) as never),
        result: { used: false },
      }));
      await typeD20(s, '14');
      stepButton(s.el, 'Confirmar 14').click();
      await settle(s.fixture);
      await settle(s.fixture);
      expect(said(s.el)).not.toContain('espera');
    });

    it('does not announce a wait the server dropped, and leaves the focus on the step given back', async () => {
      const s = await open();
      api.answerReaction.mockImplementation(async () => ({
        encounter: encounter(stillOpen(5, true) as never),
        result: { used: false },
      }));
      await typeD20(s, '14');
      stepButton(s.el, 'Confirmar 14').click();
      await settle(s.fixture);
      await settle(s.fixture);
      expect(plain(step(s.el).textContent)).toContain('A jogada de Tor não aconteceu.');
      expect(said(s.el)).not.toContain('espera');
      expect(document.activeElement).toBe(step(s.el).querySelector('button'));
    });

    it('keeps the focus on the answer: the heading, then "Fechar", then the queue’s heading', async () => {
      const s = await open();
      api.answerReaction.mockImplementation(async () => {
        const next = encounter(gone(5) as never);
        // As on the screen: the queue's combat is the state's, so the window leaves the queue with the answer.
        s.fixture.componentRef.setInput('encounter', next);
        return {
          encounter: next,
          result: { used: true },
          attackRoll: { outcome: AttackOutcome.HIT, d20: { total: 20, faces: [14], modifier: 6 } },
          pendingDamage: hit,
        };
      });
      rollDamage.mockImplementation(async () => ({
        encounter: encounter(gone(6) as never),
        pending: create(PendingDamageSchema, { ...hit, status: PendingDamageStatus.ROLLED }),
      }));
      await typeD20(s, '14');
      stepButton(s.el, 'Confirmar 14').click();
      await settle(s.fixture);
      expect(document.activeElement?.tagName).toBe('H2');
      stepButton(s.el, 'Rolar 1d8 no app').click();
      await settle(s.fixture);
      await settle(s.fixture);
      expect(plain(document.activeElement?.textContent)).toBe('Fechar');
      (document.activeElement as HTMLButtonElement).click();
      await settle(s.fixture);
      expect(step(s.el)).toBeNull();
      expect(document.activeElement?.tagName).toBe('H2');
      expect(s.el.contains(document.activeElement)).toBe(true);
    });

    it('takes the two d20 of disadvantage', async () => {
      const s = await open({}, [], { rollMode: RollMode.DISADVANTAGE });
      expect(plain(step(s.el).textContent)).toContain('Role 2d20 para Espada longa (+6)');
      stepButton(s.el, 'Digitar por Tor').click();
      await settle(s.fixture);
      typeInto(s.el, 0, '19');
      typeInto(s.el, 1, '8');
      await settle(s.fixture);
      stepButton(s.el, 'Confirmar').click();
      await settle(s.fixture);
      expect(sent()).toEqual({ use: true, creatureIds: ['z1'], die: { d20Faces: [19, 8] } });
    });

    it('types the d20 of the duplicates (Reflexos) for the player before the attack’s', async () => {
      const s = await open({}, [], { images: { duplicates: 2, duplicateFrom: 8 } });
      expect(plain(step(s.el).textContent)).toContain('Zumbi 1 tem 2 reflexos.');
      stepButton(s.el, 'Digitar por Tor').click();
      await settle(s.fixture);
      expect(document.activeElement).toBe(step(s.el).querySelector('[data-duplicate] input'));
      typeInto(s.el, 0, '9');
      typeInto(s.el, 1, '14');
      await settle(s.fixture);
      stepButton(s.el, 'Confirmar 14').click();
      await settle(s.fixture);
      expect(sent()).toEqual({
        use: true,
        creatureIds: ['z1'],
        duplicateD20Face: 9,
        die: { typed: 14 },
      });
    });

    it('brings the field of the duplicates after a refusal, and keeps the d20 in its own place', async () => {
      const s = await open({}, [], {});
      await typeD20(s, '14');
      const { attackTargets, options } = await turnOptions();
      turnOptions.mockResolvedValue({
        spellTargets: [],
        pendingDamages: [],
        options,
        attackTargets: [
          {
            ...attackTargets[0],
            targets: [{ ...attackTargets[0].targets[0], duplicates: 1, duplicateFrom: 11 }],
          },
        ],
      });
      api.answerReaction.mockRejectedValueOnce(
        new ConnectError('dup', Code.FailedPrecondition, undefined, [
          {
            desc: EncounterBlockedSchema,
            value: { reason: EncounterBlockedReason.DUPLICATE_ROLL_NEEDED },
          },
        ]),
      );
      stepButton(s.el, 'Confirmar 14').click();
      await settle(s.fixture);
      await settle(s.fixture);
      const values = () => [...step(s.el).querySelectorAll('input')].map((f) => f.value);
      expect(plain(step(s.el).textContent)).toContain('digite também o d20 dos reflexos');
      expect(values()).toEqual(['', '14']);
      expect(TestBed.inject(MasterReleases).of('w1')!.drafts.get('roll')).toEqual(['', '14']);
      expect(document.activeElement).toBe(step(s.el).querySelector('[data-duplicate] input'));
    });

    it('takes the sum of a held Sono', async () => {
      const s = await open(
        {
          kind: ReadiedKind.SPELL,
          actionKey: 'spell:sleep',
          actionNamePt: 'Sono',
          slotLevel: 1,
          targetCombatantId: '',
        },
        [{ spellKey: 'spell:sleep', maxTargets: 0, targets: [] }],
        {},
        'Soltar por Tor',
      );
      stepButton(s.el, 'Digitar por Tor').click();
      await settle(s.fixture);
      expect(plain(step(s.el).textContent)).toContain('Role 5d8 para Sono: some os dados');
      typeInto(s.el, 0, '23');
      await settle(s.fixture);
      stepButton(s.el, 'Confirmar 23').click();
      await settle(s.fixture);
      expect(sent().die).toEqual({ poolSum: 23 });
    });

    it('takes a d20 for each ray of a held Raio Ardente', async () => {
      const s = setup(
        {
          kind: ReadiedKind.SPELL,
          actionKey: 'spell:scorching-ray',
          actionNamePt: 'Raio Ardente',
          slotLevel: 2,
        },
        {},
        false,
        [
          {
            spellKey: 'spell:scorching-ray',
            maxTargets: 3,
            darts: [{ slotLevel: 2, darts: 3 }],
            targets: [{ combatantId: 'z1', label: 'Zumbi 1' }],
          },
        ],
      );
      await settle(s.fixture);
      for (let i = 0; i < 3; i++) {
        (s.el.querySelector('button[aria-label^="Pôr um raio"]') as HTMLButtonElement).click();
        await settle(s.fixture);
      }
      buttons(s.el)[1].click();
      await settle(s.fixture);
      stepButton(s.el, 'Digitar por Tor').click();
      await settle(s.fixture);
      for (const [i, face] of ['15', '4', '18'].entries()) {
        typeInto(s.el, i, face);
      }
      await settle(s.fixture);
      stepButton(s.el, 'Confirmar os 3 raios').click();
      await settle(s.fixture);
      expect(sent().die).toEqual({ rays: [[15], [4], [18]] });
    });

    it('closes with the sentence of the window when the player answers it first', async () => {
      const s = await open();
      await typeD20(s, '14');
      push(s, {
        revision: 2,
        combatants: [
          combatant({ id: 'tor', label: 'Tor', kind: CombatantKind.PLAYER, reactionUsed: true }),
        ],
        reactionWindows: [],
      });
      await settle(s.fixture);
      expect(step(s.el).querySelectorAll('input')).toHaveLength(0);
      expect(plain(s.el.textContent)).toContain(RESOLVED);
      expect(api.answerReaction).not.toHaveBeenCalled();
      stepButton(s.el, 'Fechar').click();
      await settle(s.fixture);
      expect(step(s.el)).toBeNull();
    });

    it('asks the damage of a hit in the same row, once the window is gone', async () => {
      const s = await open();
      api.answerReaction.mockImplementation(async () => ({
        encounter: encounter({ revision: 5, reactionWindows: [], combatants: [] } as never),
        result: { used: true },
        attackRoll: { outcome: AttackOutcome.HIT, d20: { total: 20, faces: [14], modifier: 6 } },
        pendingDamage: create(PendingDamageSchema, {
          id: 'p1',
          attackerId: 'tor',
          targetId: 'z1',
          attackKey: 'equipment:longsword',
          status: PendingDamageStatus.AWAITING_ROLL,
        } as never),
      }));
      await typeD20(s, '14');
      stepButton(s.el, 'Confirmar 14').click();
      await settle(s.fixture);
      expect(plain(step(s.el).textContent)).toContain('Acertou: role o dano.');
      expect(
        s.el.querySelectorAll('.mat-mdc-unelevated-button:not(.pick__main--quiet)'),
      ).toHaveLength(0);
    });

    it('says who rolls while the player types, in the place of "No mapa"', async () => {
      const { fixture, el } = setup({}, { rolling: true, busy: ReactionBusy.DICE });
      await settle(fixture);
      fixture.componentRef.setInput('autoLeft', { w1: 91 });
      fixture.detectChanges();
      expect(plain(el.querySelector('[data-testid=readied-wait]')?.textContent)).toBe(
        'casino Tor rola o dado · passa sozinho em 1 min 31 s',
      );
      expect(buttons(el).every((b) => !b.classList.contains('btn--off'))).toBe(true);
    });
  });
});
