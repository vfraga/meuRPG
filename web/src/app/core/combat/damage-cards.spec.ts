import { create } from '@bufbuild/protobuf';

import {
  CombatantKind,
  PendingDamageSchema,
  PendingDamageStatus,
} from '../../../gen/meurpg/play/v1/combat_pb';
import { combatant } from './combat-testing';
import {
  applyLabel,
  castTitle,
  damageCards,
  type DamageCard,
  type Done,
  hitLines,
  settledLine,
} from './damage-cards';

const ROLLED = PendingDamageStatus.ROLLED;
const AWAITING = PendingDamageStatus.AWAITING_ROLL;

const damage = (id: string, targetId: string, over: object = {}) =>
  create(PendingDamageSchema, {
    id,
    targetId,
    attackerId: 'ogro',
    castId: 'cone',
    damageTypeKey: 'damage-type:cold',
    status: ROLLED,
    amount: 39,
    ...over,
  } as never);

const order = ['brisa', 'folha', 'toren'];
const none = new Map<string, Done>();
const shape = (cards: readonly DamageCard[]) =>
  cards.map((c) => [c.key, c.group, c.members.map((m) => [m.p.id, m.done])]);

describe('damageCards: one card for one roll', () => {
  it('gives one card to the damages of one cast and type, in the order of the fight', () => {
    const cards = damageCards(
      [damage('t', 'toren'), damage('b', 'brisa'), damage('f', 'folha', { half: true })],
      [],
      none,
      order,
    );
    expect(shape(cards)).toEqual([
      [
        'cone:damage-type:cold:false',
        true,
        [
          ['b', undefined],
          ['f', undefined],
          ['t', undefined],
        ],
      ],
    ]);
  });

  it('gives two cards to the two damage types of one cast', () => {
    const ice = (id: string, target: string, type: string) =>
      damage(id, target, { castId: 'storm', damageTypeKey: type, status: AWAITING });
    const cards = damageCards(
      [
        ice('b1', 'brisa', 'damage-type:bludgeoning'),
        ice('b2', 'brisa', 'damage-type:cold'),
        ice('f1', 'folha', 'damage-type:bludgeoning'),
        ice('f2', 'folha', 'damage-type:cold'),
      ],
      [],
      none,
      order,
    );
    expect(cards.map((c) => [c.key, c.members.map((m) => m.p.id)])).toEqual([
      ['storm:damage-type:bludgeoning:false', ['b1', 'f1']],
      ['storm:damage-type:cold:false', ['b2', 'f2']],
    ]);
  });

  it('keeps apart a healing from a damage', () => {
    const cards = damageCards(
      [damage('b', 'brisa'), damage('f', 'folha', { healing: true })],
      [],
      none,
      order,
    );
    expect(cards.map((c) => c.group)).toEqual([false, false]);
  });

  it('keeps apart damages with no cast, a reaction in the way and a roll still to make', () => {
    const cards = damageCards(
      [
        damage('m1', 'brisa', { castId: '' }),
        damage('m2', 'folha', { castId: '' }),
        damage('r', 'toren', { status: PendingDamageStatus.AWAITING_REACTION }),
        damage('b', 'brisa'),
        damage('w', 'folha', { status: AWAITING }),
      ],
      [],
      none,
      order,
    );
    expect(cards.map((c) => [c.key, c.group])).toEqual([
      ['m1', false],
      ['m2', false],
      ['r', false],
      ['b', false],
      ['w', false],
    ]);
  });

  it('keeps its key and its done rows while the damages are applied one by one', () => {
    const all = [damage('b', 'brisa'), damage('f', 'folha'), damage('t', 'toren')];
    const first = damageCards(all, [], none, order);
    const done = new Map<string, Done>([['b', 39]]);
    const second = damageCards(all.slice(1), first, done, order);
    done.set('f', 'skipped');
    const third = damageCards(all.slice(2), second, done, order);
    expect(shape(third)).toEqual([
      [
        'cone:damage-type:cold:false',
        true,
        [
          ['b', 39],
          ['f', 'skipped'],
          ['t', undefined],
        ],
      ],
    ]);
    done.set('t', 9);
    expect(damageCards([], third, done, order)).toEqual([]);
  });

  it('shows the row of a damage that left the list before its number was known, once it is', () => {
    const all = [damage('b', 'brisa'), damage('f', 'folha'), damage('t', 'toren')];
    const first = damageCards(all, [], none, order);
    const second = damageCards(all.slice(1), first, none, order);
    expect(second[0].members.map((m) => [m.p.id, m.away])).toEqual([
      ['b', true],
      ['f', undefined],
      ['t', undefined],
    ]);
    const third = damageCards(all.slice(1), second, new Map([['b', 39]]), order);
    expect(third[0].members[0]).toMatchObject({ done: 39 });
  });

  it('makes a member wait again when an undo brings it back', () => {
    const all = [damage('b', 'brisa'), damage('f', 'folha')];
    const first = damageCards(all, [], none, order);
    const done = new Map<string, Done>([['b', 39]]);
    const second = damageCards([all[1]], first, done, order);
    expect(damageCards(all, second, done, order)[0].members.map((m) => m.done)).toEqual([
      undefined,
      undefined,
    ]);
  });

  it('shows one that waits alone as today when nothing is remembered', () => {
    expect(damageCards([damage('b', 'brisa')], [], none, order)[0].group).toBe(false);
  });
});

describe('the words of a card for one roll', () => {
  const ogro = combatant({ id: 'ogro', label: 'Ogro' });
  const pc = combatant({ id: 'folha', label: 'Folha', kind: CombatantKind.PLAYER });

  it('names the action and whose it is, with an article for a creature alone', () => {
    const p = damage('b', 'brisa', { actionNamePt: 'Cone de Frio' });
    expect(castTitle(p, ogro, ['Brisa', 'Folha'])).toBe('Cone de Frio do Ogro');
    expect(castTitle(p, pc, ['Brisa', 'Toren'])).toBe('Cone de Frio de Folha');
    expect(castTitle(p, ogro, ['Brisa'])).toBe('Cone de Frio do Ogro em Brisa');
    expect(castTitle(damage('b', 'brisa'), ogro, ['A', 'B', 'C', 'D'])).toBe('Dano do Ogro em 4');
    expect(castTitle(damage('b', 'brisa', { healing: true }), pc, ['A', 'B'])).toBe(
      'Cura de Folha em 2',
    );
  });

  it('says who takes it all and who takes half, or who is healed', () => {
    const rows = [
      { label: 'Goblin 1', half: false },
      { label: 'Goblin 2', half: true },
      { label: 'Ogro', half: false },
    ];
    expect(hitLines(rows, false)).toEqual([
      { label: 'Dano inteiro', names: 'Goblin 1 e Ogro' },
      { label: 'Metade', names: 'Goblin 2' },
    ]);
    expect(hitLines([rows[0]], false)).toEqual([{ label: 'Dano inteiro', names: 'Goblin 1' }]);
    expect(hitLines([rows[0]], true)).toEqual([{ label: 'Cura', names: 'Goblin 1' }]);
  });

  it('says how many the button applies, and how many are left', () => {
    expect(applyLabel(['A', 'B', 'C', 'D'], 0)).toBe('Aplicar nos 4');
    expect(applyLabel(['B', 'C', 'D'], 1)).toBe('Aplicar nos outros 3');
    expect(applyLabel(['Toren'], 3)).toBe('Aplicar em Toren');
  });

  it('ends in one line that names who was applied', () => {
    expect(settledLine(['Goblin 1', 'Goblin 2', 'Ogro'], false)).toBe(
      'Dano aplicado em Goblin 1, Goblin 2 e Ogro.',
    );
    expect(settledLine(['Brisa'], true)).toBe('Cura aplicada em Brisa.');
    expect(settledLine([], false)).toBe('Dano não aplicado.');
  });
});
