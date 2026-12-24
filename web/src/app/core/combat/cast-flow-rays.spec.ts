import { create } from '@bufbuild/protobuf';

import {
  AttackOutcome,
  CombatantState,
  DiceRollSchema,
  SpellCastSchema,
} from '../../../gen/meurpg/play/v1/combat_pb';
import { castRows } from './cast-flow-rows';

const ray = (face: number) => ({
  combatantId: 'm',
  outcome: AttackOutcome.MISS,
  attackRoll: create(DiceRollSchema, {
    diceSides: 20,
    diceCount: 1,
    faces: [face],
    modifier: 7,
    total: face + 7,
  }),
  duplicateRoll: { face: 3, left: 2 },
});

describe('the rows of rays against duplicates', () => {
  it("keeps the target's state and the natural 1 mark", () => {
    const cast = create(SpellCastSchema, {
      spellKey: 'spell:scorching-ray',
      targets: [ray(1), ray(5)],
    });
    const labels = new Map([['m', { label: 'Arquimago', state: CombatantState.DEFEATED }]]);
    const [row] = castRows(cast, new Map(), labels);
    expect(row.state).toBe('Derrotado');
    expect(row.rays!.map((r) => r.result)).toEqual([
      '1 + 7 = 8 · errou · 1 natural',
      '5 + 7 = 12 · errou',
    ]);
  });
});
