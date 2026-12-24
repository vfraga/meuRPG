import { create } from '@bufbuild/protobuf';
import { TestBed } from '@angular/core/testing';

import { CharacterCreatureSchema } from '../../../gen/meurpg/characters/v1/characters_pb';
import { CreaturesClient } from '../../core/creatures/creatures-client';
import { UnsavedForms } from '../leave-question/unsaved-forms';
import { CreatureEdit } from './creature-edit';

describe('CreatureEdit, typed and not saved (#1641)', () => {
  async function open(mode: 'rename' | 'hp') {
    TestBed.configureTestingModule({
      providers: [UnsavedForms, { provide: CreaturesClient, useValue: {} }],
    });
    const fixture = TestBed.createComponent(CreatureEdit);
    fixture.componentRef.setInput('campaignId', 'camp-1');
    fixture.componentRef.setInput(
      'creature',
      create(CharacterCreatureSchema, {
        id: 'c1',
        name: 'Nanquim',
        hitPointsCurrent: 5,
        hitPointsMax: 9,
      }),
    );
    fixture.componentRef.setInput('mode', mode);
    fixture.detectChanges();
    await fixture.whenStable();
    fixture.detectChanges();
    await fixture.whenStable();
    const field = (fixture.nativeElement as HTMLElement).querySelector('input')!;
    const type = (value: string) => {
      field.value = value;
      field.dispatchEvent(new Event('input'));
    };
    return { type, forms: TestBed.inject(UnsavedForms) };
  }

  it('says a new name is typed, not the name it opened with', async () => {
    const { type, forms } = await open('rename');
    expect(forms.where()).toBeNull();
    type('   ');
    expect(forms.where()).toBeNull();
    type('Fuligem');
    expect(forms.where()).toBe('no nome da criatura');
  });

  it('says typed hit points are not saved', async () => {
    const { type, forms } = await open('hp');
    expect(forms.where()).toBeNull();
    type('3');
    expect(forms.where()).toBe('nos PV de Nanquim');
  });
});
