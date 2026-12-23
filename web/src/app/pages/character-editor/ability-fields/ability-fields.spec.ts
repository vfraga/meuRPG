import { TestBed } from '@angular/core/testing';
import { FormControl, FormGroup } from '@angular/forms';

import { ABILITY_KEYS } from '../../../core/characters/characters.types';
import { AbilityFields, type OptionalAbilityFormGroup } from './ability-fields';

describe('AbilityFields', () => {
  it('keeps the label of an empty field floating, so it never reads as a value', () => {
    const group = new FormGroup(
      Object.fromEntries(ABILITY_KEYS.map((k) => [k, new FormControl<number | null>(null)])),
    ) as unknown as OptionalAbilityFormGroup;
    const fixture = TestBed.createComponent(AbilityFields);
    fixture.componentRef.setInput('group', group);
    fixture.componentRef.setInput('min', 1);
    fixture.componentRef.setInput('max', 30);
    fixture.componentRef.setInput('rangeError', 'De 1 a 30.');
    fixture.detectChanges();
    const labels = (fixture.nativeElement as HTMLElement).querySelectorAll('.mdc-floating-label');
    expect(labels).toHaveLength(6);
    labels.forEach((l) => expect(l.classList).toContain('mdc-floating-label--float-above'));
  });
});
