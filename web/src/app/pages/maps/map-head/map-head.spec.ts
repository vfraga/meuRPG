import { create } from '@bufbuild/protobuf';
import { TestBed } from '@angular/core/testing';
import { provideRouter } from '@angular/router';

import { MapSchema } from '../../../../gen/meurpg/maps/v1/maps_pb';
import { UnsavedForms } from '../../../shared/leave-question/unsaved-forms';
import { MapHead } from './map-head';

describe('MapHead, "Renomear" (#1641)', () => {
  it('says the name is typed only once it differs', async () => {
    TestBed.configureTestingModule({ providers: [provideRouter([]), UnsavedForms] });
    const fixture = TestBed.createComponent(MapHead);
    fixture.componentRef.setInput('campaignId', 'camp-1');
    fixture.componentRef.setInput('map', create(MapSchema, { id: 'm1', name: 'Cripta' }));
    fixture.componentRef.setInput('showImage', false);
    fixture.componentRef.setInput('saveName', () => Promise.resolve());
    fixture.componentRef.setInput('deleteMap', () => Promise.resolve());
    fixture.detectChanges();
    const el = fixture.nativeElement as HTMLElement;
    const forms = TestBed.inject(UnsavedForms);
    el.querySelector<HTMLButtonElement>('.title__rename')!.click();
    fixture.detectChanges();
    expect(forms.where()).toBeNull();
    const field = el.querySelector('input')!;
    const type = (value: string) => {
      field.value = value;
      field.dispatchEvent(new Event('input'));
    };
    type('  ');
    expect(forms.where()).toBeNull();
    type('Cripta funda');
    expect(forms.where()).toBe('no nome do mapa');
  });
});
