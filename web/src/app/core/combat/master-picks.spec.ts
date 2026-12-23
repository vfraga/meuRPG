import { create } from '@bufbuild/protobuf';

import { CastingSpellSchema } from '../../../gen/meurpg/play/v1/casting_pb';
import { SpellTargetsSchema, TargetInReachSchema } from '../../../gen/meurpg/play/v1/combat_pb';
import { DisabledReasonCode, DisabledReasonSchema } from '../../../gen/meurpg/rules/v1/rules_pb';
import { overTargetsText, targetHeading, targetRows, targetRuleOf } from '../casting/cast-out-flow';
import { targetRule } from './cast-flow';
import { MasterRows, warnsOnEconomy } from './master-warns';
import { enough, pickWords, tapped } from './target-pick';

const spent = (code: DisabledReasonCode) => create(DisabledReasonSchema, { code });
const goblin = create(TargetInReachSchema, { combatantId: 'g1', label: 'Goblin 1' });
const held = (over: Record<string, unknown>) =>
  create(SpellTargetsSchema, { spellKey: 'spell:x', maxTargets: 1, targets: [goblin], ...over });

describe("the master's economy rows", () => {
  it('keeps the weapon row on once the Attack action made all its attacks, for the master alone', () => {
    const row = { enabled: false, reason: spent(DisabledReasonCode.ATTACKS_USED) };
    expect(warnsOnEconomy(row.reason)).toBe(true);
    expect(
      new MasterRows(
        () => true,
        () => '',
      ).attack(row as never),
    ).toBe(true);
    expect(
      new MasterRows(
        () => false,
        () => '',
      ).attack(row as never),
    ).toBe(false);
  });
});

describe('a spell whose number of targets grows with the slot', () => {
  for (const [name, over] of [
    ['targetsPerLevel', { targetsPerLevel: 1 }],
    ['extraTargetPerLevel', { extraTargetPerLevel: true }],
  ] as const) {
    it(`is a multi choice with the cap for the master, by ${name}`, () => {
      expect(targetRule(held(over), 'me', 2, 2, true)).toEqual({
        kind: 'multi',
        max: 1,
        min: 1,
        cap: 10,
      });
      expect(targetRule(held(over), 'me', 2, 2).kind).toBe('single');
    });
  }

  it('leaves a spell of one target at every level a choice of one', () => {
    expect(targetRule(held({}), 'me', 1, 3, true)).toEqual({ kind: 'single', max: 1, min: 1 });
  });

  it('is so outside a combat too, with the heading still saying one creature', () => {
    const spell = (targetsPerLevel: number) =>
      create(CastingSpellSchema, {
        spell: { key: 'spell:hold-person', level: 2 },
        maxTargets: 1,
        targetsPerLevel,
      });
    const master = targetRuleOf(spell(1), 2, true);
    expect(master.kind).toBe('many');
    expect(master.max).toBe(10);
    expect(targetHeading(spell(1), master)).toContain('uma criatura');
    expect(overTargetsText(spell(1), 2, true, 2)).toBe(
      'Alvos demais para este espaço: no máximo 1',
    );
    expect(targetRuleOf(spell(1), 2, false).kind).toBe('one');
    expect(targetRuleOf(spell(0), 2, true).kind).toBe('one');
  });
});

describe('the map past the number', () => {
  const rule = { kind: 'multi', max: 2, min: 1, cap: 10 } as const;
  const rays = { kind: 'darts', max: 3, min: 1, cap: 10, rays: true } as const;

  it('lets the master tap past the number, up to the cap', () => {
    expect(tapped(rule, ['a', 'b'], 'c')).toEqual(['a', 'b', 'c']);
    expect(tapped(rays, ['a', 'a', 'a'], 'b')).toEqual(['a', 'a', 'a', 'b']);
    expect(enough(rays, ['a', 'a', 'a', 'b'])).toBe(true);
    expect(enough(rays, ['a', 'a'])).toBe(false);
  });

  it('words a choice of one that can grow as a choice of one until a second is tapped', () => {
    const words = (picks: readonly string[]) =>
      pickWords({
        name: 'Imobilizar Pessoa',
        rule: { kind: 'multi', max: 1, min: 1, cap: 10 },
        picks,
        labels: new Map([['a', 'Goblin 1']]),
        detail: '',
        foe: true,
      });
    expect(words([]).title).toBe('Escolha o alvo · Imobilizar Pessoa');
    expect(words(['a']).title).toBe('Imobilizar Pessoa em Goblin 1');
    expect(words(['a']).hint).toBe('toque de novo para tirar');
    expect(words(['a', 'b']).title).toBe('Imobilizar Pessoa · 2 de 1 alvo');
  });

  it('says how many the slot takes, without "até", once the taps pass it', () => {
    const words = (picks: readonly string[]) =>
      pickWords({
        name: 'Perdição',
        rule: { ...rule, max: 3 },
        picks,
        labels: new Map(),
        detail: '',
        foe: true,
      });
    expect(words(['a', 'b', 'c']).title).toBe('Perdição · 3 de até 3 alvos');
    expect(words(['a', 'b', 'c', 'd']).title).toBe('Perdição · 4 de 3 alvos');
  });
});

describe('a refusal and a warning outside a combat', () => {
  const row = (reasonPt: string, distanceFt: number) =>
    targetRows(
      create(CastingSpellSchema, {
        spell: { key: 'spell:mage-armor', level: 1 },
        maxTargets: 1,
        reach: [{ characterId: 't', inRange: false, reasonPt }],
      }),
      [{ characterId: 't', name: 'Toren', distanceFt, distanceKnown: true } as never],
      'me',
      true,
    )[0];

  it('keeps a target behind total cover on, warned, even next to the caster', () => {
    const behind = row('Atrás de cobertura total.', 5);
    expect([behind.enabled, behind.warn]).toEqual([true, 'Atrás de cobertura total.']);
  });

  it("keeps an armoured target off when the server's reason is the armour", () => {
    const armoured = row('Está de armadura: a Armadura Arcana não funciona.', 30);
    expect([armoured.enabled, armoured.warn]).toEqual([false, undefined]);
  });
});
