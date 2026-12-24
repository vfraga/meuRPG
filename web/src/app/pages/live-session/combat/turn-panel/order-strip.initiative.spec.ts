// The chips of a combatant that has no initiative in a running fight.
import { TestBed } from '@angular/core/testing';

import { CombatantKind, CombatantState } from '../../../../../gen/meurpg/play/v1/combat_pb';
import { combatant, encounter } from '../../../../core/combat/combat-testing';
import { OrderStrip } from './order-strip';

const plain = (t: string | null | undefined) => (t ?? '').replace(/\s+/g, ' ').trim();

function chips(combatants: ReturnType<typeof combatant>[]) {
  const fixture = TestBed.createComponent(OrderStrip);
  fixture.componentRef.setInput('encounter', encounter({ currentCombatantId: 'g', combatants }));
  fixture.detectChanges();
  return [...(fixture.nativeElement as HTMLElement).querySelectorAll('.chip')].map((c) => ({
    top: plain(c.querySelector('.chip__word')?.textContent),
    name: plain(c.querySelector('.chip__name')?.textContent),
    sub: plain(c.querySelector('.chip__sub')?.textContent),
  }));
}

const goblin = combatant({ id: 'g', label: 'Goblin 2', initiative: 19 });

describe('OrderStrip, without initiative', () => {
  it('says the party member is awaited, and tells the joiner so as "Você"', () => {
    const list = chips([
      goblin,
      combatant({ id: 'a', label: 'Brisa', kind: CombatantKind.PLAYER }),
      combatant({ id: 'm', label: 'Brom', kind: CombatantKind.PLAYER, mine: true }),
    ]);
    expect(list[1].sub).toBe('Esperando a iniciativa');
    expect(list[2]).toEqual({ top: 'Você', name: 'Brom', sub: 'Falta a iniciativa' });
  });

  it('says nothing different for an NPC with no number, which is only masked', () => {
    const list = chips([combatant({ id: 'g', label: 'Goblin 2', state: CombatantState.UNHURT })]);
    expect(list[0].sub).toBe('Ileso');
  });
});
