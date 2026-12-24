import { create } from '@bufbuild/protobuf';
import { TestBed } from '@angular/core/testing';

import {
  PendingDamageSchema,
  PendingDamageStatus,
} from '../../../../../gen/meurpg/play/v1/combat_pb';
import {
  AttackSchema,
  DamageFigureKind,
  DamageFigureSchema,
} from '../../../../../gen/meurpg/rules/v1/rules_pb';
import { CombatClient } from '../../../../core/combat/combat-client';
import { fakeCombatClient } from '../../../../core/combat/combat-client-testing';
import { CombatState } from '../../../../core/combat/combat-state';
import { combatant, encounter } from '../../../../core/combat/combat-testing';
import { settle } from '../../../../../test-settle';
import { PendingDamages } from './pending-damages';

const first = create(DamageFigureSchema, { damage: '1d8+2' });
const two = create(DamageFigureSchema, { kind: DamageFigureKind.TWO_HANDS, damage: '1d10+2' });
const sword = create(AttackSchema, {
  key: 'sword',
  namePt: 'Espada longa',
  figures: [first, two],
});

function render(pending: Record<string, unknown>, attacks = [sword]) {
  TestBed.resetTestingModule();
  const e = encounter({
    combatants: [combatant({ id: 'npc', label: 'Wight' }), combatant({ id: 't', label: 'Vex' })],
  });
  const rollDamage = vi.fn(async (..._: unknown[]) => ({
    encounter: e,
    pending: { diceCount: 0 },
    cast: [],
  }));
  TestBed.configureTestingModule({
    providers: [{ provide: CombatClient, useValue: fakeCombatClient({ rollDamage }) }],
  });
  const fixture = TestBed.createComponent(PendingDamages);
  const p = create(PendingDamageSchema, {
    id: 'p1',
    attackerId: 'npc',
    targetId: 't',
    attackKey: 'sword',
    damageTypePt: 'cortante',
    status: PendingDamageStatus.AWAITING_ROLL,
    ...pending,
  });
  const state = new CombatState();
  state.apply(e);
  fixture.componentRef.setInput('pendings', [p]);
  fixture.componentRef.setInput('encounter', e);
  fixture.componentRef.setInput('campaignId', 'c');
  fixture.componentRef.setInput('state', state);
  fixture.componentRef.setInput('figureAttacks', { attackerId: 'npc', attacks });
  fixture.detectChanges();
  const el = fixture.nativeElement as HTMLElement;
  const line = () =>
    (el.querySelector('.dmg__figure')?.textContent ?? '').replace(/\u00a0/g, ' ').trim();
  return { fixture, el, line, rollDamage };
}

describe('PendingDamages: the figure and a flat damage', () => {
  afterEach(() => TestBed.resetTestingModule());

  it('names the figure above the sum, only for an attack with more than one', () => {
    const dice = { diceCount: 1, diceSides: 10, bonus: 2 };
    expect(render({ ...dice, figure: DamageFigureKind.TWO_HANDS }).line()).toBe(
      'Espada longa · 1d10 + 2, duas mãos',
    );
    expect(render({ diceCount: 1, diceSides: 8, bonus: 2 }).line()).toBe(
      'Espada longa · 1d8 + 2, uma mão',
    );
    const plain = create(AttackSchema, { key: 'sword', namePt: 'Espada longa' });
    expect(render(dice, [plain]).line()).toBe('');
  });

  it('says the figure of a damage that waits, and of one not on turn only the one the server names', () => {
    const dice = { diceCount: 1, diceSides: 10, bonus: 2 };
    const held = render({
      ...dice,
      figure: DamageFigureKind.TWO_HANDS,
      status: PendingDamageStatus.AWAITING_REACTION,
    });
    expect(held.line()).toBe('Espada longa · 1d10 + 2, duas mãos');
    const other = render({ ...dice, attackerId: 'x', figure: DamageFigureKind.TWO_HANDS });
    expect(other.line()).toBe('1d10 + 2, duas mãos');
    expect(render({ ...dice, attackerId: 'x' }).line()).toBe('');
  });

  it('keeps the parts form of a flat damage with parts', () => {
    const t = render({
      diceCount: 0,
      bonus: 4,
      parts: [
        { key: 'weapon', flat: 4 },
        { key: 'rage', flat: 2, auto: true },
      ],
    });
    expect(t.el.querySelector('app-flat-damage')).toBeNull();
    expect(t.el.querySelector('app-roll-picker')).not.toBeNull();
  });

  it('asks no die of a flat damage', async () => {
    const t = render({ diceCount: 0, diceSides: 0, bonus: 1, damageTypePt: 'perfurante' });
    expect(t.el.querySelector('app-roll-picker')).toBeNull();
    expect(t.el.textContent).toContain('Dano fixo de 1: não há dado para rolar.');
    const button = Array.from(t.el.querySelectorAll('button')).find((b) =>
      b.textContent?.includes('Calcular o dano'),
    )!;
    button.click();
    await settle(t.fixture);
    expect(t.rollDamage.mock.calls[0][3]).toEqual({ inApp: true });
  });
});
