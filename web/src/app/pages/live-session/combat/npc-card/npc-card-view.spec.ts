import { AttackOutcome, CombatantState } from '../../../../../gen/meurpg/play/v1/combat_pb';
import { DisabledReasonCode } from '../../../../../gen/meurpg/rules/v1/rules_pb';
import { combatant, encounter } from '../../../../core/combat/combat-testing';
import {
  attackShow,
  coverNoteOf,
  distanceText,
  pairHintOf,
  resultOf,
  rollLabelOf,
  rollWhyOf,
  rollableAttacks,
  statsOf,
} from './npc-card-view';

describe('npc card view', () => {
  const attack = { key: 'a', namePt: 'Espada', attackBonus: 4, saveDc: 0 };
  const options = (extra: object = {}) =>
    ({
      options: {
        attacks: [{ attack }, { attack: { ...attack, key: 'b', saveDc: 12 } }, {}],
        spells: [],
      },
      spellTargets: [],
      ...extra,
    }) as never;
  const nbsp = (t: string) => t.replace(/ /g, ' ');

  it('gives the armor class under a floor and with the shield', () => {
    const ac = (over: object) =>
      statsOf(combatant({ id: 'n', label: 'N', armorClass: 10, ...over }), false).ac;
    expect(ac({ armorClassMin: 16, armorClassBonus: 5 })).toBe(16);
    expect(ac({ armorClassBonus: 5 })).toBe(15);
    expect(ac({ armorClass: undefined, armorClassMin: 16 })).toBeUndefined();
  });

  it('lists the attacks that roll to hit only', () => {
    expect(rollableAttacks(null)).toEqual([]);
    expect(rollableAttacks(options()).map((a) => a.key)).toEqual(['a']);
  });

  it('holds the roll for damage owed and for a combatant that cannot act', () => {
    expect(rollWhyOf(options(), [{ healing: false }])).toContain('Role ou aplique o dano');
    expect(rollWhyOf(options(), [])).toBe('');
    const off = options({
      options: {
        attacks: [{ enabled: false, reason: { code: DisabledReasonCode.INCAPACITATED } }],
      },
    });
    expect(rollWhyOf(off, [])).toBe('Você não pode agir.');
  });

  it('says a creature with no square cannot attack, after the damage owed and the lost action', () => {
    const why = 'Sem quadrado no mapa. Coloque a criatura num quadrado para ela atacar.';
    const off = options({
      options: {
        attacks: [{ enabled: false, reason: { code: DisabledReasonCode.INCAPACITATED } }],
      },
    });
    const card = (placed: boolean, theatre = false, defeated = false) => ({
      theatre: () => theatre,
      subject: () => ({ placed, defeated, state: CombatantState.UNSPECIFIED }),
    });
    expect(rollWhyOf(options(), [], card(false))).toBe(why);
    expect(rollWhyOf(options(), [], card(true))).toBe('');
    // A defeated creature is asked onto no square.
    expect(rollWhyOf(options(), [], card(false, false, true))).toBe('');
    expect(rollWhyOf(options(), [], card(false, true))).toBe('');
    expect(rollWhyOf(off, [], card(false))).toBe('Você não pode agir.');
    expect(rollWhyOf(options(), [{ healing: false }], card(false))).toContain(
      'Role ou aplique o dano',
    );
  });

  it('holds the roll of a surprised creature, after the damage owed (#2089)', () => {
    const surprised = options({ contestState: { surprised: true } });
    expect(rollWhyOf(surprised, [])).toBe(
      'Surpreso: não se move, não age e não reage até o fim do turno.',
    );
    expect(rollWhyOf(surprised, [{ healing: false }])).toContain('Role ou aplique o dano');
  });

  it('builds the stats of a map and of a theatre', () => {
    const c = combatant({
      speedDft: 300,
      speedFt: 30,
      movementLeftDft: 0,
      movementLeftFt: 0,
      armorClass: 12,
      hitPointsMax: 9,
    } as never);
    expect(statsOf(c, false).hp).toEqual({ now: 0, max: 9 });
    expect(nbsp(statsOf(c, false).speed.squares)).toContain('quadrados');
    expect(statsOf(c, true).speed.squares).toBe('');
    expect(statsOf(c, true).movement).toBe('Sem movimento');
    expect(statsOf(combatant({} as never), false).hp).toBeNull();
  });

  const speeds = (over: object, theatre = false) => {
    const s = statsOf(combatant({ speedFt: 30, speedDft: 300, ...over } as never), theatre, {
      hover: true,
    });
    return nbsp(`${s.speed.meters}|${s.speed.squares}|${s.speed.others}`).replace(/\s+/g, ' ');
  };

  it('lists no other speed while a condition holds the creature, flier or not', () => {
    expect(speeds({ speedDft: 0, speedFlyFt: 60, speedSwimFt: 30 })).toBe('0,0 m|0 quadrados|');
  });

  it('lists the other speeds in a theatre, without squares', () => {
    expect(speeds({ speedDft: 600, speedFlyFt: 60 }, true)).toBe('9,0 m||, voo 18,0 m (paira)');
  });

  it('lists climbing and swimming for one that does not fly', () => {
    expect(speeds({ speedClimbFt: 20, speedSwimFt: 30 })).toBe(
      '9,0 m|6 quadrados|, escala 6,0 m, nada 9,0 m',
    );
  });

  it('keeps the floor speed of a creature whose fly speed is the slower one', () => {
    expect(speeds({ speedDft: 300, speedFlyFt: 10 })).toBe('9,0 m|6 quadrados|, voo 3,0 m (paira)');
  });

  it('builds the result box from the last roll', () => {
    const e = encounter({ combatants: [combatant({ id: 't', label: 'Brisa' })] });
    const last = (roll: object) =>
      ({
        roll: { targetId: 't', outcome: AttackOutcome.HIT, heldForReaction: false, ...roll },
        pending: null,
        subject: 'n',
      }) as never;
    expect(resultOf(null, e, false, 'Escudo')).toBeNull();
    // The head of the block names the attack and the target ("Cimitarra em Brisa"); without the attack in the options it is empty.
    const scimitar = { key: 'attack:scimitar', name: 'Scimitar', namePt: 'Cimitarra' } as never;
    expect(
      resultOf(last({ attackKey: 'attack:scimitar' }), e, false, 'Escudo', [scimitar])!.head,
    ).toBe('Cimitarra em Brisa');
    expect(resultOf(last({ attackKey: 'attack:scimitar' }), e, false, 'Escudo')!.head).toBe('');
    const hit = resultOf(last({ targetArmorClass: 13 }), e, false, 'Escudo')!;
    expect(hit).toMatchObject({
      word: 'Acertou',
      hit: true,
      against: 'contra CA 13 da Brisa',
      total: 0,
      formula: '',
    });
    expect(resultOf(last({}), e, true, 'Escudo Arcano')).toMatchObject({
      word: 'Errou: o Escudo Arcano segurou',
      hit: false,
    });
    // A Parry raised no class: the server's 15 is under the total of 16, so no class is said.
    const parried = last({ targetArmorClass: 15, d20: { total: 16, dice: [], faces: [] } });
    expect(resultOf(parried, e, true, 'Escudo Arcano')!.against).toBe('');
    expect(resultOf(parried, e, 15, 'Escudo Arcano')!.against).toBe('');
    // A natural 1 that no reaction touched keeps the class it was read against.
    const one = last({
      targetArmorClass: 15,
      d20: { total: 16, dice: [], faces: [] },
      outcome: AttackOutcome.MISS,
    });
    expect(resultOf(one, e, false, 'Escudo')!.against).toBe('contra CA 15 da Brisa');
    // The class the shield raised, as the log's entry has it, and not the one the d20 was first read against.
    const shielded = last({ targetArmorClass: 13, d20: { total: 16, dice: [], faces: [] } });
    expect(resultOf(shielded, e, 18, 'Escudo Arcano')).toMatchObject({
      word: 'Errou: o Escudo Arcano segurou',
      against: 'contra CA 18 da Brisa',
    });
    expect(resultOf(last({ heldForReaction: true }), e, false, 'Escudo')).toMatchObject({
      word: 'Esperando a reação',
      held: true,
      hit: false,
    });
  });

  it('words the hint, the label, the cover and the distance', () => {
    expect(pairHintOf('lower')).toContain('menor');
    expect(pairHintOf('higher')).toContain('maior');
    expect(rollLabelOf(null)).toBe('');
    expect(rollLabelOf(attack as never)).toBe('Role 1d20 para Espada (+4)');
    expect(rollLabelOf({ ...attack, attackBonus: -2 } as never)).toBe('Role 1d20 para Espada (−2)');
    expect(coverNoteOf({ cover: 0, coverSource: 0 } as never)).toBe('');
    expect(distanceText(undefined, false)).toBe('');
    expect(distanceText(undefined, true)).toBe('fora do alcance');
  });

  it('plays the d20 with the outcome unless a reaction holds it', () => {
    const roll = (over: object) =>
      ({
        outcome: AttackOutcome.CRITICAL_HIT,
        heldForReaction: false,
        d20: { diceCount: 1, diceSides: 20, faces: [20], modifier: 0, total: 20, countedIndex: 0 },
        ...over,
      }) as never;
    expect(attackShow(attack as never, roll({}))).toMatchObject({
      label: 'Ataque com Espada',
      critical: true,
      outcome: { word: 'Crítico', good: true },
    });
    expect(attackShow(attack as never, roll({ heldForReaction: true }))?.outcome).toBeUndefined();
    expect(attackShow(attack as never, roll({ d20: undefined }))).toBeNull();
  });
});
