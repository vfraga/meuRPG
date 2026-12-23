import { TestBed } from '@angular/core/testing';

import { ChoiceCards } from './choice-cards';

const card = (id: string) => ({ id, title: id, detail: '', enabled: true, reason: '' });

describe('ChoiceCards: past the number of the slot', () => {
  it('ties the group to the line the sheet draws at its foot, and draws none of its own', () => {
    const fixture = TestBed.createComponent(ChoiceCards);
    fixture.componentRef.setInput('rows', [card('a'), card('b')]);
    fixture.componentRef.setInput('mode', 'check');
    fixture.detectChanges();
    const el = fixture.nativeElement as HTMLElement;
    const group = el.querySelector('.rows') as HTMLElement;
    expect(group.getAttribute('aria-describedby')).toBeNull();

    fixture.componentRef.setInput('overLine', 'foot-line');
    fixture.detectChanges();
    expect(group.getAttribute('aria-describedby')).toBe('foot-line');
    expect(el.querySelector('app-over-limit')).toBeNull();
  });
});
