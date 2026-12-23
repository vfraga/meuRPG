import { create } from '@bufbuild/protobuf';

import {
  CoverDegree,
  CoverSource,
  SpellTargetsSchema,
  TargetInReachSchema,
} from '../../../gen/meurpg/play/v1/combat_pb';
import { targetRows } from './attack-flow';
import { canPick, castTargetRows, overLimitText, targetRule } from './cast-flow';
import { readiedTargetRows } from './reaction-readied';
import { attackPickRows } from './target-pick';

const target = (over: Record<string, unknown> = {}) =>
  create(TargetInReachSchema, { combatantId: 'g1', label: 'Goblin 1', ...over });
const far = target({ tooFar: true });
const covered = target({
  combatantId: 'g2',
  untargetable: true,
  cover: CoverDegree.TOTAL,
  coverSource: CoverSource.MAP,
});
const unseen = target({ combatantId: 'g3', untargetable: true, notSeen: true });
const ATTACK = { rangeFt: 30, longRangeFt: 0 };

describe("the master's target lists", () => {
  const lists = {
    'the spell': (t: ReturnType<typeof target>[], master: boolean) =>
      castTargetRows(t, 'me', 30, false, master),
    'the attack': (t: ReturnType<typeof target>[], master: boolean) =>
      targetRows(t, 30, 'me', master),
    'the readied attack': (t: ReturnType<typeof target>[], master: boolean) =>
      readiedTargetRows(t, '', 30, master),
  };

  for (const [name, rows] of Object.entries(lists)) {
    it(`leaves ${name} list of a legal target as the player's`, () => {
      expect(rows([target()], true)).toEqual(rows([target()], false));
    });

    it(`keeps a far and a covered target of ${name} list pickable for the master, marked`, () => {
      const marked = rows([far, covered], true);
      expect(marked.map((r) => r.blocked)).toEqual(['', '']);
      expect(marked[0].warn).toContain('alcance');
      expect(marked[1].warn).toContain('Cobertura total');
      expect(rows([far], false)[0].blocked).toContain('alcance');
      expect(rows([far], false)[0].warn).toBeUndefined();
    });
  }

  it('does not mark a creature the character does not see as one to go past', () => {
    expect(castTargetRows([unseen], 'me', 30, false, true)).toEqual([]);
    expect(targetRows([unseen], 30, 'me', true)).toEqual([]);
  });

  it('lets the map tap a token out of the rules for the master alone', () => {
    const [master] = attackPickRows([far], ATTACK, 'me', true);
    expect([master.reason, master.warn]).toEqual(['', 'fora de alcance']);
    const [player] = attackPickRows([far], ATTACK, 'me');
    expect([player.reason, player.warn]).toEqual(['fora de alcance', undefined]);
  });
});

describe('the count past the slot', () => {
  const spell = create(SpellTargetsSchema, {
    spellKey: 'spell:bane',
    maxTargets: 3,
    targets: [target()],
  });

  it('keeps the rows on for the master and says it only past the number', () => {
    const rule = targetRule(spell, 'me', 1, 1, true);
    expect(canPick(rule, ['a', 'b', 'c'], 'd')).toBe(true);
    expect(overLimitText(rule, 3)).toBe('');
    expect(overLimitText(rule, 4)).toBe('Alvos demais para este espaço: no máximo 3');
  });

  it("holds a player to the slot's number", () => {
    const rule = targetRule(spell, 'me', 1, 1);
    expect(canPick(rule, ['a', 'b', 'c'], 'd')).toBe(false);
    expect(overLimitText(rule, 4)).toBe('');
  });
});
