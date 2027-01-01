import { create } from '@bufbuild/protobuf';

import {
  CombatantKind,
  CombatantSide,
  TargetInReachSchema,
} from '../../../gen/meurpg/play/v1/combat_pb';
import { combatant } from './combat-testing';
import { mapAim, sided, targetSide } from './target-side';

const PARTY = CombatantSide.PARTY;
const hero = (id: string, label: string) =>
  combatant({ id, label, kind: CombatantKind.PLAYER, side: PARTY });
const ALL = [
  hero('p', 'Pensantus'),
  hero('b', 'Brisa'),
  combatant({ id: 'g1', label: 'Goblin 1' }),
  combatant({ id: 'a', label: 'Aranha' }),
];
const rows = (...ids: string[]) => ids.map((id) => ({ id }));

describe('the side of who attacks', () => {
  it('puts the other side first, and says whose the rest is', () => {
    const side = targetSide(ALL, 'p', ['g1', 'p', 'b'], false);
    expect(sided(rows('p', 'g1', 'b'), side)).toEqual([
      { id: 'g1' },
      { id: 'p', ofSide: 'do seu lado', head: 'Do seu lado' },
      { id: 'b', ofSide: 'do seu lado' },
    ]);
  });

  it("is the attacker's, with the article of a creature's name only", () => {
    const head = (who: string) => targetSide(ALL, who, ['b', 'a'], true, true)?.heading;
    expect([head('g1'), head('a'), head('b')]).toEqual([
      'Do lado do Goblin 1',
      'Do lado da Aranha',
      'Do lado de Brisa',
    ]);
    expect([...targetSide(ALL, 'g1', ['b', 'a'], true, true)!.own]).toEqual(['a']);
  });

  it('is nothing for what helps, which the order of the list says', () => {
    expect(targetSide(ALL, 'p', ['p', 'g1'], false)).toBeNull();
    expect(sided(rows('p', 'g1'), null)).toEqual(rows('p', 'g1'));
  });

  it('reads the same in two worlds that differ in a creature not offered', () => {
    const other = [
      ...ALL,
      combatant({ id: 'z', label: 'Zumbi', hidden: true }),
      hero('t', 'Toren'),
    ];
    expect(targetSide(other, 'p', ['g1', 'b'], false)).toEqual(
      targetSide(ALL, 'p', ['g1', 'b'], false),
    );
  });
});

describe("the marks of the master's map", () => {
  const list = [
    create(TargetInReachSchema, { combatantId: 'b' }),
    create(TargetInReachSchema, { combatantId: 'p', tooFar: true }),
    create(TargetInReachSchema, { combatantId: 'a' }),
  ];

  it('rings the other side in reach and dims the rest while "Alvo" is open', () => {
    const aim = mapAim(ALL, 'g1', list, 'b', true)!;
    expect([[...aim.ring], [...aim.dim], aim.legend]).toEqual([
      ['b'],
      ['p'],
      'Alvo ao alcance do Goblin 1',
    ]);
  });

  it('rings the target in force alone once it is closed', () => {
    const aim = mapAim(ALL, 'g1', list, 'b', false)!;
    expect([[...aim.ring], [...aim.dim], aim.legend]).toEqual([['b'], [], 'Alvo do Goblin 1']);
    expect(mapAim(ALL, 'g1', list, '', false)).toBeNull();
  });
});
