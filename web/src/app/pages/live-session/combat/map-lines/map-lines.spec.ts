import { TestBed } from '@angular/core/testing';
import { describe, expect, it } from 'vitest';

import { combatant } from '../../../../core/combat/combat-testing';
import type { SpaceHeld } from '../../../../shared/combat-map/combat-map';
import type { RefusedDrop } from '../move-space';
import { MapLines } from './map-lines';

const plain = (t: string | null | undefined) => (t ?? '').replace(/\s+/g, ' ').trim();

const troll = combatant({ id: 't', label: 'Troll', spaceSquares: 2 });
const held: SpaceHeld = {
  id: 't',
  name: 'Troll',
  state: 'free',
  at: { col: 1, row: 1 },
  side: 2,
  held: [],
  blocked: [],
  who: [],
};
const refused: RefusedDrop = {
  id: 't',
  at: { col: 1, row: 1 },
  state: 'taken',
  who: ['Lia', 'Toren'],
};

function mount(inputs: Record<string, unknown>) {
  const fixture = TestBed.createComponent(MapLines);
  const set = (more: Record<string, unknown>) => {
    for (const [k, v] of Object.entries(more)) {
      fixture.componentRef.setInput(k, v);
    }
    fixture.detectChanges();
  };
  set({ combatants: [troll], ...inputs });
  const el = fixture.nativeElement as HTMLElement;
  const status = () => plain(el.querySelector('.mr-live[role="status"] p')?.textContent);
  const alert = () => plain(el.querySelector('[role="alert"] p')?.textContent);
  return { el, set, status, alert };
}

describe('MapLines', () => {
  it('has the status region before any words, and says what the held space would take', () => {
    const l = mount({});
    expect(l.el.querySelector('.mr-live[role="status"]')).not.toBeNull();
    expect(l.status()).toBe('');
    l.set({ held });
    expect(l.status()).toBe('Troll ocupa 3 m por 3 m. Solte para colocar aqui.');
    l.set({ held: { ...held, state: 'squeezed' } });
    expect(l.el.querySelector('.mr-notice--warning mat-icon')?.textContent).toBe('compress');
  });

  it('says the server’s refusal as an alert, naming who is there, until it is cleared', () => {
    const l = mount({ refused });
    expect(l.alert()).toBe(
      'Não cabe aqui: Lia e Toren estão nesse espaço. Troll ocupa 3 m por 3 m.',
    );
    l.set({ held });
    expect(l.alert()).toBe('');
    l.set({ held: null, refused: null });
    expect(l.alert()).toBe('');
  });

  it('says the drop left it squeezed', () => {
    const l = mount({ squeezed: 'Troll' });
    expect(l.status()).toContain('Troll: Espremido. Move-se pelo dobro');
  });

  it('shows one thing at a time: the space before the over-ask question and the forced note', () => {
    const l = mount({
      forcedSwitch: true,
      overAsk: { label: 'Lia', missing: '3 m' },
      forcedNote: 'Lia foi movida.',
    });
    expect(l.el.querySelector('[data-over-ask]')).not.toBeNull();
    expect(l.el.textContent).toContain('Lia foi movida.');
    l.set({ held });
    expect(l.el.querySelector('[data-over-ask]')).toBeNull();
    expect(l.el.textContent).not.toContain('Lia foi movida.');
    expect(l.el.querySelector('button')).toBeNull();
  });
});
