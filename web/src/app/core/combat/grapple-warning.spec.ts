import { create } from '@bufbuild/protobuf';
import { describe, expect, it } from 'vitest';

import {
  type GetTurnOptionsResponse,
  TargetInReachSchema,
} from '../../../gen/meurpg/play/v1/combat_pb';
import { MasterRule } from '../../../gen/meurpg/play/v1/rule_warning_pb';
import { ruleLineOf } from '../../pages/live-session/combat/npc-card/npc-card-view';
import { warningError } from '../../shared/rule-warning/rule-warning-testing';
import { combatant, encounter } from './combat-testing';
import { combatSubject, ruleRows, ruleWarningOf } from './rule-warning';

// The two warnings of a creature's grapple (#1476): too big at "Aplicar", a second creature at the attack roll.

const fight = encounter({
  combatants: [
    combatant({ id: 'croc', label: 'Crocodilo' }),
    combatant({ id: 'ogre', label: 'Ogro' }),
    combatant({ id: 'vex', label: 'Vex' }),
    combatant({ id: 'brisa', label: 'Brisa' }),
  ],
});

const rows = (...args: Parameters<typeof warningError>) =>
  ruleRows(ruleWarningOf(warningError(...args))!, combatSubject(fight, 'croc', 'Mordida'));

describe('the warning of an attack that grapples', () => {
  it('says who is too big and the biggest size the attack takes', () => {
    const [row] = rows(
      [MasterRule.ATTACK_GRAPPLE_SIZE],
      [{ rule: MasterRule.ATTACK_GRAPPLE_SIZE, targetId: 'ogre', maxSize: 'Medium' }],
    );
    expect(row.text).toBe('Grande demais para este ataque');
    expect(row.lines).toEqual([{ left: 'Ogro', right: 'só até Médio' }]);
  });

  it.each([
    [['vex'], 'Vex'],
    [['vex', 'brisa'], 'Vex e Brisa'],
  ])('says who the attack already holds (%s)', (heldIds, names) => {
    const [row] = rows(
      [MasterRule.ATTACK_ALREADY_HOLDS],
      [{ rule: MasterRule.ATTACK_ALREADY_HOLDS, targetId: 'ogre', heldIds }],
    );
    expect(row.text).toBe('Já segura outra criatura com este ataque');
    expect(row.lines).toEqual([{ left: names, right: '' }]);
  });

  it('is one warning with both rules, in the server order', () => {
    const both = rows(
      [MasterRule.ATTACK_GRAPPLE_SIZE, MasterRule.ATTACK_ALREADY_HOLDS],
      [
        { rule: MasterRule.ATTACK_GRAPPLE_SIZE, targetId: 'ogre', maxSize: 'Large' },
        { rule: MasterRule.ATTACK_ALREADY_HOLDS, targetId: 'ogre', heldIds: ['vex'] },
      ],
    );
    expect(both.map((r) => r.lines)).toEqual([
      [{ left: 'Ogro', right: 'só até Grande' }],
      [{ left: 'Vex', right: '' }],
    ]);
  });
});

describe('the line under "Alvo" of an attack that holds', () => {
  const options = (heldIds: string[]) =>
    ({
      options: { attacks: [] },
      attackTargets: [{ attackKey: 'bite', targets: [], heldIds }],
    }) as unknown as GetTurnOptionsResponse;
  const target = (combatantId: string, tooFar = false) =>
    create(TargetInReachSchema, { combatantId, tooFar });
  const line = (heldIds: string[], id: string, tooFar = false) =>
    ruleLineOf(options(heldIds), 'bite', target(id, tooFar), fight);

  it('names who is held, one or two, before the roll', () => {
    expect(line(['vex'], 'ogre')).toBe(
      'Já segura Vex com este ataque. O app avisa antes de rolar.',
    );
    expect(line(['vex', 'brisa'], 'ogre')).toBe(
      'Já segura Vex e Brisa com este ataque. O app avisa antes de rolar.',
    );
  });

  it('joins the other rules the roll breaks', () => {
    expect(line(['vex'], 'ogre', true)).toBe(
      'Fora do alcance · Já segura Vex com este ataque. O app avisa antes de rolar.',
    );
  });

  it('says nothing for a creature already held, or when the attack takes more', () => {
    expect(line(['vex'], 'vex')).toBe('');
    expect(line([], 'ogre')).toBe('');
    expect(ruleLineOf(options(['vex']), 'claw', target('ogre'), fight)).toBe('');
  });
});
