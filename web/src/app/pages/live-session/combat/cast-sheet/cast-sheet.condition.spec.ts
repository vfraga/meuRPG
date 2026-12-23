import { signal } from '@angular/core';
import { TestBed } from '@angular/core/testing';
import { MAT_DIALOG_DATA, MatDialogRef } from '@angular/material/dialog';

import { DiceMode, DicePreference } from '../../../../../gen/meurpg/campaigns/v1/campaigns_pb';
import { ActionEconomy } from '../../../../../gen/meurpg/rules/v1/rules_pb';
import { CombatClient } from '../../../../core/combat/combat-client';
import { encounter } from '../../../../core/combat/combat-testing';
import { SpellCatalog } from '../../../../core/combat/spell-catalog';
import { CastSheet, type CastSheetData } from './cast-sheet';
import { fakeCombatClient } from '../../../../core/combat/combat-client-testing';

describe('CastSheet: Cego or Surdo for Cegueira/Surdez', () => {
  async function open(spellKey: string, name: string) {
    TestBed.resetTestingModule();
    const castSpell = vi.fn().mockRejectedValue(new Error('stop'));
    const details = { spell: { level: 2 }, damage: [], healBySlotLevel: {}, higherLevel: [] };
    const data = {
      campaignId: 'c',
      encounterId: 'enc',
      casterId: 's',
      round: 1,
      spellKey,
      name,
      level: 2,
      concentration: true,
      cantripDice: '',
      economy: ActionEconomy.ACTION,
      slots: [{ level: 2, free: 1, pact: false }],
      usage: [{ level: 2, total: 1, used: 0 }],
      pact: null,
      targets: undefined,
      shieldFree: null,
      shieldName: '',
      attackBonus: 0,
      diceMode: DiceMode.PLAYERS_CHOOSE,
      preference: DicePreference.APP,
      state: { encounter: signal(encounter({ combatants: [] })), apply: vi.fn() },
    } as unknown as CastSheetData;
    TestBed.configureTestingModule({
      providers: [
        { provide: CombatClient, useValue: fakeCombatClient({ castSpell }) },
        { provide: SpellCatalog, useValue: { details: () => Promise.resolve(details) } },
        { provide: MAT_DIALOG_DATA, useValue: data },
        { provide: MatDialogRef, useValue: { close: vi.fn() } },
      ],
    });
    const fixture = TestBed.createComponent(CastSheet);
    fixture.detectChanges();
    await fixture.whenStable();
    fixture.detectChanges();
    const el = fixture.nativeElement as HTMLElement;
    const button = () =>
      Array.from(el.querySelectorAll('button')).find((b) =>
        b.textContent?.includes(`Conjurar ${name}`),
      ) as HTMLButtonElement;
    const pickSlot = () => {
      el.querySelector<HTMLInputElement>('app-slot-picker input')?.click();
      fixture.detectChanges();
    };
    return { fixture, castSpell, el, button, pickSlot };
  }

  const radios = (el: HTMLElement) =>
    Array.from(el.querySelectorAll<HTMLInputElement>('app-choice-cards input[type="radio"]'));

  it('holds the cast back until Cego or Surdo is picked, then sends it', async () => {
    const { fixture, castSpell, el, button, pickSlot } = await open(
      'spell:blindness-deafness',
      'Cegueira/Surdez',
    );
    pickSlot();
    const cards = el.querySelector('app-choice-cards')?.textContent ?? '';
    expect(cards).toContain('Cego');
    expect(cards).toContain('Surdo');
    expect(cards).toContain('Não ouve');
    expect(el.querySelector('.missing')?.textContent).toContain('Escolha Cego ou Surdo.');
    button().click();
    await fixture.whenStable();
    expect(castSpell).not.toHaveBeenCalled();

    radios(el)[1].click();
    fixture.detectChanges();
    expect(el.querySelector('.missing')?.textContent ?? '').not.toContain('Escolha Cego');
    button().click();
    await fixture.whenStable();
    expect(castSpell).toHaveBeenCalledTimes(1);
    expect(castSpell.mock.calls[0][12]).toMatchObject({ conditionKey: 'condition:deafened' });
  });

  it('asks nothing and sends no condition for another spell', async () => {
    const { el, fixture, castSpell, button, pickSlot } = await open('spell:bless', 'Bênção');
    pickSlot();
    expect(el.querySelector('app-choice-cards')).toBeNull();
    button().click();
    await fixture.whenStable();
    expect(castSpell.mock.calls[0][12].conditionKey).toBeUndefined();
  });
});
