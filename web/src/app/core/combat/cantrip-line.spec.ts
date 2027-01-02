import { create } from '@bufbuild/protobuf';

import { AttackKind, AttackOptionSchema } from '../../../gen/meurpg/rules/v1/rules_pb';
import { attackTagsOf } from './cantrip-line';
import { takesWholeAction } from './combat-options';

const option = (key: string, over: object = {}) =>
  create(AttackOptionSchema, { attack: { key, kind: AttackKind.SPELL, ...over } });

describe('the "Truque" tag of an attack row (#1814)', () => {
  it("is a spell's cantrip's and a weapon cantrip's, not a stat block's spell attack", () => {
    expect(attackTagsOf(option('spell:fire-bolt'))).toEqual(['Truque']);
    const weapon = { kind: AttackKind.WEAPON, castSpellKey: 'spell:booming-blade' };
    expect(attackTagsOf(option('spell:booming-blade@weapon:club', weapon))).toEqual(['Truque']);
    expect(attackTagsOf(option('monster:lamia#intoxicating-touch'))).toEqual([]);
    expect(attackTagsOf(option('creature:lamia@mesa#intoxicating-touch'))).toEqual([]);
  });

  it('leaves what the attack costs as it is', () => {
    expect(takesWholeAction(option('monster:lamia#intoxicating-touch').attack!)).toBe(true);
    expect(takesWholeAction(option('creature:lamia@mesa#intoxicating-touch').attack!)).toBe(true);
  });
});
