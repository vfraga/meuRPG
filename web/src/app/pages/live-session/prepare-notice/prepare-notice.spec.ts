import { MatBottomSheet } from '@angular/material/bottom-sheet';
import { MatDialog } from '@angular/material/dialog';
import { TestBed } from '@angular/core/testing';
import { of } from 'rxjs';

import { PreparedSpellsClient } from '../../../core/characters/prepared-spells';
import { nextTurn } from '../../../../test-settle';
import { PrepareNotice } from './prepare-notice';

async function setup(open: boolean, may = true, result: 'saved' | undefined = 'saved') {
  const client = { may, mayPrepare: () => Promise.resolve(client.may) };
  const opened: unknown[] = [];
  const opener = {
    open: (_c: unknown, config: { data: unknown }) => {
      opened.push(config.data);
      return { afterClosed: () => of(result), afterDismissed: () => of(result) };
    },
  };
  TestBed.configureTestingModule({
    providers: [
      { provide: PreparedSpellsClient, useValue: client },
      { provide: MatDialog, useValue: opener },
      { provide: MatBottomSheet, useValue: opener },
    ],
  });
  const fixture = TestBed.createComponent(PrepareNotice);
  const set = async (name: string, value: unknown) => {
    fixture.componentRef.setInput(name, value);
    fixture.detectChanges();
    await nextTurn();
    fixture.detectChanges();
  };
  fixture.componentRef.setInput('campaignId', 'camp');
  fixture.componentRef.setInput('characterId', 'c1');
  fixture.componentRef.setInput('characterName', 'Bruna');
  await set('open', open);
  const el = fixture.nativeElement as HTMLElement;
  const text = () => el.textContent!.replace(/\s+/g, ' ').trim();
  const button = () => el.querySelector('button');
  return {
    client,
    opened,
    set,
    el,
    text,
    button,
    status: () => el.querySelector('[role=status]')!,
  };
}

describe('PrepareNotice', () => {
  it('says nothing, in a live region already there, without an open window', async () => {
    const t = await setup(false);
    expect(t.text()).toBe('');
    expect(t.status()).toBeTruthy();
  });

  it('tells the long rest with the button, and opens the sheet as the player', async () => {
    const t = await setup(true);
    expect(t.status().textContent).toContain(
      'Descanso longo feito. Você pode trocar as magias preparadas.',
    );
    t.button()!.click();
    expect(t.opened).toEqual([
      { campaignId: 'camp', characterId: 'c1', characterName: 'Bruna', isMaster: false },
    ]);
  });

  it('dashes the button with the reason in a combat, and reads it again when the combat changes', async () => {
    const t = await setup(true, false);
    expect(t.button()!.getAttribute('aria-disabled')).toBe('true');
    expect(t.text()).toContain('Só fora do combate');
    t.button()!.click();
    expect(t.opened).toEqual([]);
    t.client.may = true;
    await t.set('combatStatus', 3);
    expect(t.button()!.getAttribute('aria-disabled')).toBeNull();
    expect(t.text()).not.toContain('Só fora do combate');
  });

  it('reads the button again when the character enters or leaves a running combat', async () => {
    const t = await setup(true, true);
    t.client.may = false;
    await t.set('fighting', true);
    expect(t.button()!.getAttribute('aria-disabled')).toBe('true');
    t.client.may = true;
    await t.set('fighting', false);
    expect(t.button()!.getAttribute('aria-disabled')).toBeNull();
  });

  it('gives way to "Magias preparadas salvas." once saved', async () => {
    const t = await setup(true);
    t.button()!.click();
    await t.set('open', false);
    expect(t.text()).toContain('Magias preparadas salvas.');
    expect(t.text()).not.toContain('Descanso longo feito');
    expect(t.button()).toBeNull();
  });

  it('says nothing when the sheet closed without saving', async () => {
    const t = await setup(true, true, undefined);
    t.button()!.click();
    expect(t.text()).toContain('Descanso longo feito');
    expect(t.text()).not.toContain('salvas');
  });
});
