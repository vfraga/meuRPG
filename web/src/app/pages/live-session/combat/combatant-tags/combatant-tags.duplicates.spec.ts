import { TestBed } from '@angular/core/testing';

import { CombatantTags } from './combatant-tags';

describe('CombatantTags: the duplicates of Reflexos', () => {
  it('draws the two heads beside the count, and no icon on any other label', () => {
    const fixture = TestBed.createComponent(CombatantTags);
    fixture.componentRef.setInput('names', ['2 reflexos', 'Caído']);
    fixture.detectChanges();
    const tags = [...(fixture.nativeElement as HTMLElement).querySelectorAll('li')];
    expect(tags[0].querySelector('mat-icon')?.textContent).toBe('group');
    expect(tags[0].textContent).toContain('2 reflexos');
    expect(tags[1].querySelector('mat-icon')).toBeNull();
  });
});
