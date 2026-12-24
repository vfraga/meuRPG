import { create } from '@bufbuild/protobuf';

import { DiceMode, DicePreference } from '../../../../../gen/meurpg/campaigns/v1/campaigns_pb';
import type {
  GetTurnOptionsResponse,
  HeldRollOffer,
  PendingDamage,
  TargetInReach,
} from '../../../../../gen/meurpg/play/v1/combat_pb';
import {
  AttackKind,
  AttackSchema,
  BonusAttackRule,
  TurnOptionsSchema,
} from '../../../../../gen/meurpg/rules/v1/rules_pb';
import {
  CombatantKind,
  CreatureAttack,
  ManeuverDieOptionSchema,
} from '../../../../../gen/meurpg/play/v1/combat_pb';
import { CombatState } from '../../../../core/combat/combat-state';
import { combatant, encounter, reactionWindow } from '../../../../core/combat/combat-testing';
import {
  THROW_BACK_KEY,
  type AttackSheetRequest,
  attackAriaLabel,
  attackSheetData,
  throwBackAttack,
} from './attack-sheet-data';

const sword = create(AttackSchema, {
  key: 'attack:sword',
  name: 'Sword',
  namePt: 'Espada',
  kind: AttackKind.WEAPON,
});
const toren = combatant({ id: 't', label: 'Toren' });
const goblin = combatant({ id: 'g', label: 'Goblin' });
const enc = encounter({ round: 3, combatants: [toren, goblin] });
const inReach = (id: string) => ({ combatantId: id, label: id }) as unknown as TargetInReach;

function turn(over: Partial<GetTurnOptionsResponse> = {}, attacks = [{ attack: sword }]) {
  return {
    options: create(TurnOptionsSchema, { attacks }),
    attackTargets: [{ attackKey: 'attack:sword', targets: [inReach('g')] }],
    spellTargets: [],
    pendingDamages: [],
    ...over,
  } as unknown as GetTurnOptionsResponse;
}

function request(over: Partial<AttackSheetRequest> = {}): AttackSheetRequest {
  return {
    key: 'attack:sword',
    campaignId: 'c',
    encounter: enc,
    attacker: toren,
    options: turn(),
    diceMode: DiceMode.PLAYERS_CHOOSE,
    preference: DicePreference.APP,
    state: new CombatState(),
    master: false,
    asReaction: false,
    useExtraAction: false,
    catchWindowId: '',
    onHeld: () => undefined,
    ...over,
  };
}

const strike = create(ManeuverDieOptionSchema, {
  die: { key: 'golpe', namePt: 'Golpe Certeiro', sides: 8, applies: 'attack' },
  resourceNamePt: 'Reserva de Golpes',
  usesLeft: 2,
});

describe('attackSheetData: the table dice of a weapon attack', () => {
  const withDice = turn({ maneuverDice: [strike] });
  const pc = combatant({ id: 't', label: 'Toren', kind: CombatantKind.PLAYER });

  it("hands over the dice of the character's own weapon attack", () => {
    const data = attackSheetData(request({ attacker: pc, options: withDice }));
    expect(data?.maneuverDice).toEqual([strike]);
  });

  it('hands over none for a spell attack, an NPC, the master and the throw back', () => {
    const spell = create(AttackSchema, { ...sword, key: 'attack:sword', kind: AttackKind.SPELL });
    const spellOptions = turn({ maneuverDice: [strike] }, [{ attack: spell }]);
    expect(attackSheetData(request({ attacker: pc, options: spellOptions }))?.maneuverDice).toEqual(
      [],
    );
    expect(attackSheetData(request({ options: withDice }))?.maneuverDice).toEqual([]);
    expect(
      attackSheetData(request({ attacker: pc, options: withDice, master: true }))?.maneuverDice,
    ).toEqual([]);
    expect(attackSheetData(request({ attacker: pc, options: turn() }))?.maneuverDice).toEqual([]);
  });
});

describe('attackSheetData', () => {
  it('hands the sheet the attack, its targets and the plain defaults of a combatant with no economy', () => {
    const data = attackSheetData(request());
    expect(data).toMatchObject({
      campaignId: 'c',
      encounterId: 'enc',
      attackerId: 't',
      round: 3,
      attack: sword,
      asReaction: false,
      master: false,
      attacksLeft: 0,
      attacksPerAction: 1,
    });
    expect(data?.targets.map((t) => t.combatantId)).toEqual(['g']);
    expect(data).not.toHaveProperty('catchWindowId');
    expect(data).not.toHaveProperty('useExtraAction');
    expect(data?.resume).toBeUndefined();
    expect(data?.held).toBeUndefined();
  });

  it('is null when the attack is not among the options', () => {
    expect(attackSheetData(request({ key: 'attack:axe' }))).toBeNull();
    expect(attackSheetData(request({ options: null }))).toBeNull();
    expect(attackSheetData(request({ options: undefined }))).toBeNull();
  });

  it('has no targets when the options list none for the attack', () => {
    expect(attackSheetData(request({ options: turn({ attackTargets: [] }) }))?.targets).toEqual([]);
  });

  it('takes the Extra Attack numbers from the economy and the bonus rule and beams from the option', () => {
    const options = turn({}, [
      {
        attack: sword,
        bonusRule: BonusAttackRule.OFF_HAND,
        bonusAttacksLeft: 2,
        beamsLeft: 3,
      } as never,
    ]);
    options.options!.economy = { attacksLeft: 1, attacksPerAction: 2 } as never;
    expect(attackSheetData(request({ options }))).toMatchObject({
      bonusRule: BonusAttackRule.OFF_HAND,
      bonusAttacksLeft: 2,
      beamsLeft: 3,
      attacksLeft: 1,
      attacksPerAction: 2,
    });
  });

  it("falls back to the attack's own beams when the option has none left", () => {
    const eldritch = create(AttackSchema, { key: 'attack:eldritch', beams: 4 });
    const options = turn({}, [{ attack: eldritch }]);
    expect(attackSheetData(request({ key: 'attack:eldritch', options }))?.beamsLeft).toBe(4);
  });

  it('carries the flags only when they are on', () => {
    const data = attackSheetData(
      request({ asReaction: true, master: true, useExtraAction: true, catchWindowId: 'w1' }),
    );
    expect(data).toMatchObject({
      asReaction: true,
      master: true,
      useExtraAction: true,
      catchWindowId: 'w1',
    });
  });

  it("names the target of a hit whose damage waits, even if it left the combat (then the name is '')", () => {
    const pending = { id: 'p1', targetId: 'g' } as unknown as PendingDamage;
    expect(attackSheetData(request({ resume: pending }))?.resume).toEqual({
      pending,
      targetLabel: 'Goblin',
    });
    const gone = { id: 'p2', targetId: 'ghost' } as unknown as PendingDamage;
    expect(attackSheetData(request({ resume: gone }))?.resume?.targetLabel).toBe('');
  });

  it('reopens at the held roll with the name of its target, which may have left the combat', () => {
    const offer = { holdId: 'h1', targetId: 'g' } as unknown as HeldRollOffer;
    const gone = { holdId: 'h2', targetId: 'ghost' } as unknown as HeldRollOffer;
    expect(attackSheetData(request({ held: offer }))?.held).toEqual({
      offer,
      targetLabel: 'Goblin',
    });
    expect(attackSheetData(request({ held: gone }))?.held).toEqual({
      offer: gone,
      targetLabel: '',
    });
  });

  it('tells the page about a hold through onHeld', () => {
    const held: string[] = [];
    attackSheetData(request({ onHeld: (id) => held.push(id) }))?.onHeld?.('h9');
    expect(held).toEqual(['h9']);
  });

  it('uses the thrown attack and its own targets, which are not in the options', () => {
    const thrown = {
      attack: create(AttackSchema, { key: THROW_BACK_KEY }),
      targets: [inReach('g')],
    };
    const data = attackSheetData(
      request({ key: THROW_BACK_KEY, options: turn({}, []), thrown, catchWindowId: 'w2' }),
    );
    expect(data?.attack).toBe(thrown.attack);
    expect(data?.targets).toBe(thrown.targets);
    expect(data?.bonusRule).toBeUndefined();
  });
});

describe('attackSheetData of a familiar of the chain', () => {
  const familiar = { ...toren, creatureAttack: CreatureAttack.REACTION };

  it('says the attack is given up by the warlock, at the roll and at the damage', () => {
    expect(attackSheetData(request({ attacker: familiar, asReaction: true }))).toMatchObject({
      givenUpAttack: true,
    });
    expect(attackSheetData(request({ attacker: familiar }))).toMatchObject({
      givenUpAttack: true,
    });
  });

  it('says nothing of the sort for another attacker', () => {
    expect(attackSheetData(request({ asReaction: true }))).not.toHaveProperty('givenUpAttack');
  });
});

describe('attackAriaLabel', () => {
  it('names the weapon in Portuguese, falling back to the English name', () => {
    expect(attackAriaLabel(sword, false)).toBe('Atacar com Espada');
    expect(attackAriaLabel(create(AttackSchema, { name: 'Club' }), false)).toBe('Atacar com Club');
  });

  it("says whose creature attacks, and that an opportunity attack is one (the creature's name is not added)", () => {
    expect(attackAriaLabel(sword, false, goblin)).toBe('Atacar com Espada: Goblin');
    expect(attackAriaLabel(sword, true, goblin)).toBe('Ataque de oportunidade com Espada');
  });
});

describe('throwBackAttack', () => {
  const window = (prompt: unknown) => reactionWindow({ id: 'w', prompt: prompt as never });

  it('builds the thrown missile from the prompt and lists each target once', () => {
    const w = window({
      case: 'deflectThrow',
      value: { missileNamePt: 'Arco curto', attackBonus: 7, normalRangeFt: 20, longRangeFt: 60 },
    });
    const options = turn({
      attackTargets: [
        { attackKey: 'a', targets: [inReach('g'), inReach('t')] },
        { attackKey: 'b', targets: [inReach('g')] },
      ] as never,
    });
    const thrown = throwBackAttack(w, options);
    expect(thrown?.attack).toMatchObject({
      key: THROW_BACK_KEY,
      name: 'Arco curto',
      namePt: 'Arco curto',
      attackBonus: 7,
      kind: AttackKind.WEAPON,
      rangeFt: 20,
      longRangeFt: 60,
    });
    expect(thrown?.targets.map((t) => t.combatantId)).toEqual(['g', 't']);
  });

  it('leaves out the targets of a spell attack: its caster is listed there, a weapon never aims at itself', () => {
    const w = window({ case: 'deflectThrow', value: { missileNamePt: 'Arco curto' } });
    const options = turn(
      {
        attackTargets: [
          { attackKey: 'spell:fire-bolt', targets: [inReach('monk'), inReach('g')] },
          { attackKey: 'a', targets: [inReach('g')] },
        ] as never,
      },
      [
        { attack: { key: 'spell:fire-bolt', kind: AttackKind.SPELL } },
        { attack: { key: 'a', kind: AttackKind.WEAPON } },
      ] as never,
    );
    expect(throwBackAttack(w, options)?.targets.map((t) => t.combatantId)).toEqual(['g']);
  });

  it('calls a missile with no name a "Projétil" and has no targets without options', () => {
    const w = window({ case: 'deflectThrow', value: { missileNamePt: '' } });
    const thrown = throwBackAttack(w, null);
    expect(thrown?.attack.namePt).toBe('Projétil');
    expect(thrown?.targets).toEqual([]);
  });

  it('is null for another prompt, and for no window', () => {
    expect(throwBackAttack(window({ case: 'shield', value: {} }), turn())).toBeNull();
    expect(throwBackAttack(undefined, turn())).toBeNull();
  });
});

describe('attackSheetData: the magic bonus', () => {
  const withBonus = (magicBonus: number) =>
    turn({}, [{ attack: sword, magicBonus } as { attack: typeof sword }]);

  it("carries the option's counting bonus", () => {
    expect(attackSheetData(request({ options: withBonus(2) }))?.bonus).toBe(2);
  });

  it('carries none when the option says none', () => {
    expect(attackSheetData(request({ options: withBonus(0) }))?.bonus).toBeUndefined();
    expect(attackSheetData(request())?.bonus).toBeUndefined();
  });

  it("carries none for the master's roll", () => {
    expect(
      attackSheetData(request({ options: withBonus(2), master: true }))?.bonus,
    ).toBeUndefined();
  });

  it('carries none for a thrown-back missile, even when its key has an option with a bonus', () => {
    const thrown = { attack: sword, targets: [] };
    expect(attackSheetData(request({ options: withBonus(2), thrown }))?.bonus).toBeUndefined();
  });
});

describe('attackSheetData: the damage of a creature that left the fight', () => {
  const wolf = combatant({ id: 'gone', label: '' });
  const bite = {
    id: 'p1',
    attackerId: 'gone',
    targetId: 'g',
    attackKey: 'attack:bite',
    actionNamePt: 'Mordida',
  } as unknown as PendingDamage;
  const open = (pending: PendingDamage) =>
    attackSheetData(
      request({ key: 'attack:bite', attacker: wolf, options: null, resume: pending }),
    );

  it('builds the attack from the damage, under that attacker', () => {
    const data = open(bite);
    expect([data?.attackerId, data?.attack.key, data?.attack.namePt]).toEqual([
      'gone',
      'attack:bite',
      'Mordida',
    ]);
  });

  it('calls it "Ataque" when the damage names no action', () => {
    expect(open({ ...bite, actionNamePt: '' })?.attack.namePt).toBe('Ataque');
  });

  it('opens nothing for an attack missing from the options of one who is in the fight', () => {
    expect(attackSheetData(request({ key: 'attack:bite', resume: bite }))).toBeNull();
  });

  it('names no creature in the accessible name when there is none', () => {
    expect(attackAriaLabel(sword, false, wolf)).toBe('Atacar com Espada');
  });
});
