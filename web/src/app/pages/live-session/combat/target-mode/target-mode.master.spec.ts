import { TestBed } from '@angular/core/testing';
import { vi } from 'vitest';

import type { TargetRule } from '../../../../core/combat/cast-flow';
import type { PickRow } from '../../../../core/combat/target-pick';
import { TargetBar } from './target-bar';
import { TargetMode } from './target-mode';

const rows: PickRow[] = [
  { id: 'g1', label: 'Goblin 1', reason: '', note: '' },
  { id: 'g2', label: 'Goblin 2', reason: '', note: '' },
  { id: 'f', label: 'Ogro', reason: '', warn: 'fora de alcance', note: '' },
];
const BANE: TargetRule = { kind: 'multi', max: 1, min: 1, cap: 10 };

function start() {
  const mode = new TargetMode((run) => run());
  mode.begin({
    key: 'spell:bane',
    name: 'Perdição',
    rows,
    rule: BANE,
    detail: '',
    foe: true,
    origin: null,
    open: vi.fn(),
  });
  return mode;
}

describe('TargetMode for the master', () => {
  it('keeps the chip of a warned target while it is picked, whatever is tapped after', () => {
    const mode = start();
    mode.tap('f');
    mode.tap('g1');
    expect(mode.note()).toEqual({ id: 'f', text: 'Ogro: fora de alcance', warn: true });
    mode.tap('g1');
    expect(mode.note()?.id).toBe('f');
    mode.tap('f');
    expect(mode.note()).toBeNull();
  });

  it('keeps the chip after an undo that leaves the warned target picked', () => {
    const mode = start();
    mode.tap('f');
    mode.tap('g1');
    mode.undo();
    expect(mode.note()?.id).toBe('f');
    mode.undo();
    expect(mode.note()).toBeNull();
  });

  it('says on the bar that the targets pass the number, tied to the bar', () => {
    const mode = start();
    const fixture = TestBed.createComponent(TargetBar);
    fixture.componentRef.setInput('mode', mode);
    const el = fixture.nativeElement as HTMLElement;
    mode.tap('g1');
    fixture.detectChanges();
    expect(el.querySelector('app-over-limit [role="status"]')).toBeNull();
    expect(el.querySelector('section')?.getAttribute('aria-describedby')).toBeNull();
    mode.tap('g2');
    fixture.detectChanges();
    const line = el.querySelector('app-over-limit') as HTMLElement;
    expect(line.querySelector('[role="status"]')?.textContent).toContain('no máximo 1');
    expect(el.querySelector('section')?.getAttribute('aria-describedby')).toBe(line.id);
  });
});
