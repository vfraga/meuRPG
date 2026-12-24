import { TestBed } from '@angular/core/testing';

import { combatant } from '../../../../core/combat/combat-testing';
import { SqueezedMark } from './squeezed-mark';

const squeezed = [{ effectId: 'squeezed', textPt: 'Espremido' }] as never;

function setup(id: string) {
  const fixture = TestBed.createComponent(SqueezedMark);
  fixture.componentRef.setInput('combatants', [
    combatant({ id: 'o', label: 'Ogro', effectLabels: squeezed }),
    combatant({
      id: 'h',
      label: 'Hulda',
      effectLabels: [{ effectId: 'x', textPt: 'Espremido' }] as never,
    }),
  ]);
  fixture.componentRef.setInput('who', id);
  fixture.detectChanges();
  return fixture.nativeElement as HTMLElement;
}

describe('SqueezedMark', () => {
  it('says "Espremido" with the arrows for the creature that carries the label', () => {
    const el = setup('o');
    expect(el.querySelector('mat-icon')?.textContent).toBe('compress');
    expect(el.querySelector('mat-icon')?.getAttribute('aria-hidden')).toBe('true');
    expect(el.textContent).toContain('Espremido');
  });

  it('decides by the id of the label, not by its text, and draws nothing for anyone else', () => {
    expect(setup('h').textContent?.trim()).toBe('');
    TestBed.resetTestingModule();
    expect(setup('nobody').textContent?.trim()).toBe('');
  });
});
