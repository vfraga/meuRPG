import { create } from '@bufbuild/protobuf';

import {
  CombatantKind,
  type GetTurnOptionsResponse,
  GetTurnOptionsResponseSchema,
  type PendingDamage,
  PendingDamageSchema,
  PendingDamageStatus,
} from '../../../gen/meurpg/play/v1/combat_pb';
import { combatant, encounter, spellZone } from './combat-testing';
import { owedDamages, sheetDamages } from './owed-damage';

const pen = combatant({ id: 'p', label: 'Pensantus', kind: CombatantKind.PLAYER, mine: true });
const toren = combatant({ id: 't', label: 'Toren', kind: CombatantKind.PLAYER });
const goblin = combatant({ id: 'g', label: 'Goblin 1' });
const second = combatant({ id: 'h', label: 'Goblin 2' });
const wolf = combatant({
  id: 'w',
  label: 'Lobo 1',
  kind: CombatantKind.CREATURE,
  controlledByMe: true,
});

function pending(over: Partial<PendingDamage> & { id: string }): PendingDamage {
  const base = create(PendingDamageSchema, {
    attackerId: 'p',
    targetId: 'h',
    attackKey: 'attack:longbow',
    status: PendingDamageStatus.AWAITING_ROLL,
    diceCount: 1,
    diceSides: 8,
  });
  return Object.assign(base, over);
}

function options(pendings: PendingDamage[]): GetTurnOptionsResponse {
  return create(GetTurnOptionsResponseSchema, {
    options: {
      attacks: [{ attack: { key: 'attack:longbow', name: 'Longbow', namePt: 'Arco longo' } }],
      spells: [{ spell: { key: 'spell:spike-growth', namePt: 'Crescer Espinhos' } }],
    },
    pendingDamages: pendings,
  });
}

const enc = encounter({ combatants: [pen, toren, goblin, second, wolf] });

const owed = (
  mine: PendingDamage[],
  creatures: ReadonlyMap<string, GetTurnOptionsResponse> = new Map(),
  e = enc,
) => owedDamages(e, options(mine), creatures);

// A zone's damage comes with no cast_id (`catchWithoutSave`); only a cast's does.
const spike = (id: string, targetId: string, diceCount: number, castId?: string) =>
  pending({ id, targetId, attackKey: 'spell:spike-growth', castId, diceCount, diceSides: 4 });

describe('owedDamages', () => {
  it('names a weapon and its target, with no dice', () => {
    expect(owed([pending({ id: 'a' })]).map((n) => [n.kind, n.lines])).toEqual([
      ['roll', ['Arco longo em Goblin 2']],
    ]);
  });

  it('says the dice a spell has gathered', () => {
    expect(owed([spike('a', 'h', 6)])[0].lines).toEqual(['Crescer Espinhos em Goblin 2: 6d4']);
  });

  it('counts the extra dice and the number added', () => {
    const p = pending({
      id: 'a',
      attackKey: 'spell:spike-growth',
      diceCount: 2,
      diceSides: 4,
      extraDiceCount: 1,
      bonus: 3,
      criticalMax: 8,
    });
    expect(owed([p])[0].lines).toEqual(['Crescer Espinhos em Goblin 2: 8 + 3d4 + 3']);
  });

  it('says the parts of a spell that has them, as the sheet rolls them', () => {
    const p = pending({
      id: 'a',
      attackKey: 'spell:spike-growth',
      parts: [
        { key: 'base', diceCount: 1, diceSides: 8, flat: 2, available: true },
        { key: 'extra', diceCount: 2, diceSides: 6, flat: 0, available: true },
      ] as PendingDamage['parts'],
    });
    expect(owed([p])[0].lines).toEqual(['Crescer Espinhos em Goblin 2: 1d8 + 2d6 + 2']);
  });

  it('puts one cast with two targets in one notice, a line for each', () => {
    const notices = owed([spike('a', 'h', 6), spike('b', 'g', 2)]);
    expect(notices.map((n) => n.lines)).toEqual([
      ['Crescer Espinhos em Goblin 2: 6d4', 'Crescer Espinhos em Goblin 1: 2d4'],
    ]);
    expect(notices[0].damage.id).toBe('a');
  });

  it('keeps two attacks apart, the oldest first', () => {
    const notices = owed([pending({ id: 'a' }), pending({ id: 'b', targetId: 'g' })]);
    expect(notices.map((n) => n.damage.id)).toEqual(['a', 'b']);
  });

  it("names a creature's notice with the creature and the action", () => {
    const bite = pending({
      id: 'c',
      attackerId: 'w',
      attackKey: 'attack:bite#1',
      actionNamePt: 'Mordida',
    });
    const notices = owed([], new Map([['w', options([bite])]]));
    expect(notices.map((n) => [n.lines, n.creature])).toEqual([
      [['Lobo 1: Mordida em Goblin 2'], 'Lobo 1'],
    ]);
  });

  it('says only the target when nothing names the attack', () => {
    const p = pending({ id: 'a', attackKey: 'attack:unknown' });
    expect(owed([p])[0].lines).toEqual(['Em Goblin 2']);
  });

  it("takes a zone's spell name when the options do not list the spell", () => {
    const e = encounter({
      combatants: [pen, second],
      zones: [spellZone({ id: 'z', spellKey: 'spell:moonbeam', spellNamePt: 'Raio Lunar' })],
    });
    const p = pending({ id: 'a', attackKey: 'spell:moonbeam', diceCount: 2, diceSides: 10 });
    expect(owed([p], new Map(), e)[0].lines).toEqual(['Raio Lunar em Goblin 2: 2d10']);
  });

  it('asks for the sum again, with what the master did', () => {
    const p = pending({ id: 'a', status: PendingDamageStatus.AWAITING_GROUP_SUM });
    expect(owed([p]).map((n) => [n.kind, n.lines])).toEqual([
      ['sum', ['Arco longo em Goblin 2. O mestre tirou uma parte.']],
    ]);
  });

  it("waits for the master on a rolled damage of a player's character, and on no other", () => {
    const rolled = (id: string, targetId: string) =>
      pending({ id, targetId, status: PendingDamageStatus.ROLLED, amount: 12 });
    expect(
      owed([rolled('a', 't'), rolled('b', 'g')]).map((n) => [n.kind, n.amount, n.lines]),
    ).toEqual([['wait', 12, ['Arco longo em Toren']]]);
  });

  it('draws nothing for a target the page does not have', () => {
    expect(owed([pending({ id: 'a', targetId: 'nobody' })])).toEqual([]);
  });

  it('keeps the known targets of a cast and drops the unknown one', () => {
    expect(owed([spike('a', 'nobody', 6), spike('b', 'g', 2)])[0].lines).toEqual([
      'Crescer Espinhos em Goblin 1: 2d4',
    ]);
  });

  it('leaves out what waits for nobody and what is somebody else’s', () => {
    expect(
      owed([
        pending({ id: 'a', status: PendingDamageStatus.AWAITING_REACTION }),
        pending({ id: 'b', status: PendingDamageStatus.APPLIED }),
        pending({ id: 'c', status: PendingDamageStatus.DISCARDED }),
        pending({ id: 'd', attackerId: 'g' }),
        pending({ id: 'e', attackerId: '' }),
      ]),
    ).toEqual([]);
  });

  it('has nothing without the options or the player', () => {
    expect(owedDamages(enc, null, new Map())).toEqual([]);
    expect(
      owedDamages(encounter({ combatants: [toren] }), options([pending({ id: 'a' })]), new Map()),
    ).toEqual([]);
  });

  it("puts a real cast's targets in one notice, and keeps two casts of a spell apart", () => {
    const notices = owed([
      spike('a', 'h', 6, 'k'),
      spike('b', 'g', 6, 'k'),
      spike('c', 't', 6, 'other'),
    ]);
    expect(notices.map((n) => n.lines.length)).toEqual([2, 1]);
  });

  it('keeps one line for each target when the dice come in two damages', () => {
    const fire = (id: string, targetId: string) =>
      pending({
        id,
        targetId,
        attackKey: 'spell:spike-growth',
        castId: 'k',
        diceCount: 4,
        diceSides: 6,
      });
    expect(owed([fire('a', 'h'), fire('b', 'h'), fire('c', 'g')])[0].lines).toEqual([
      'Crescer Espinhos em Goblin 2: 4d6 + 4d6',
      'Crescer Espinhos em Goblin 1: 4d6',
    ]);
    expect(owed([spike('a', 'h', 6), spike('b', 'h', 2)]).map((n) => n.lines)).toEqual([
      ['Crescer Espinhos em Goblin 2: 6d4 + 2d4'],
    ]);
  });

  it('never puts a healing and a damage in one notice', () => {
    const heal = pending({
      id: 'b',
      targetId: 't',
      attackKey: 'spell:spike-growth',
      healing: true,
      bonus: 3,
    });
    const notices = owed([spike('a', 'h', 6), heal]);
    expect(notices.map((n) => [n.damage.healing, n.lines])).toEqual([
      [false, ['Crescer Espinhos em Goblin 2: 6d4']],
      [true, ['Crescer Espinhos em Toren: 1d8 + 3']],
    ]);
  });

  it("shows a creature's damage to a player whose character is not in the fight", () => {
    const e = encounter({ combatants: [wolf, second] });
    const bite = pending({ id: 'c', attackerId: 'w', actionNamePt: 'Mordida' });
    expect(owedDamages(e, null, new Map([['w', options([bite])]])).map((n) => n.lines)).toEqual([
      ['Lobo 1: Mordida em Goblin 2'],
    ]);
  });

  it('leaves out the damages already said elsewhere', () => {
    const bites = ['c', 'd'].map((id) => pending({ id, attackerId: 'w', actionNamePt: 'Mordida' }));
    const map = new Map([['w', options(bites)]]);
    expect(owedDamages(enc, null, map, new Set(['c'])).map((n) => n.damage.id)).toEqual(['d']);
  });
});

describe('sheetDamages', () => {
  const ids = (mine: PendingDamage[], only: PendingDamage) =>
    sheetDamages(options(mine), 'p', only.attackKey, only).map((p) => p.id);

  it("takes every one of a zone's damages, and only its cast's when there is a cast", () => {
    const zone = [spike('a', 'h', 6), spike('b', 'g', 2)];
    const cast = spike('c', 't', 3, 'k');
    expect(ids([...zone, cast], zone[0])).toEqual(['a', 'b']);
    expect(ids([...zone, cast], cast)).toEqual(['c']);
  });

  it('keeps a healing and a damage apart', () => {
    const heal = pending({ id: 'b', attackKey: 'spell:spike-growth', healing: true });
    const harm = spike('a', 'h', 6);
    expect(ids([harm, heal], harm)).toEqual(['a']);
    expect(ids([harm, heal], heal)).toEqual(['b']);
  });
});

describe('owedDamages: a creature of the character that left the fight', () => {
  // Its attacker is no combatant of the page: the character's own options list it.
  const bite = pending({ id: 'x', attackerId: 'gone', targetId: 'g', actionNamePt: 'Mordida' });

  it('is said after the character’s own, with no creature’s name', () => {
    const notices = owed([bite, pending({ id: 'a' })]);
    expect(notices.map((n) => [n.damage.id, n.kind, n.creature, n.lines])).toEqual([
      ['a', 'roll', '', ['Arco longo em Goblin 2']],
      ['x', 'roll', '', ['Mordida em Goblin 1']],
    ]);
  });

  it('waits for the master once rolled on a player’s character', () => {
    const rolled = pending({ ...bite, targetId: 't', status: PendingDamageStatus.ROLLED });
    expect(owed([rolled]).map((n) => n.kind)).toEqual(['wait']);
  });

  it('leaves out a damage with no attacker at all', () => {
    expect(owed([pending({ id: 'z', attackerId: '' })])).toEqual([]);
  });

  it('takes nothing on a page with no character of the reader’s, as the master’s acting for one', () => {
    const theirs = encounter({ combatants: [toren, goblin, second] });
    expect(owed([bite], new Map(), theirs)).toEqual([]);
  });
});
