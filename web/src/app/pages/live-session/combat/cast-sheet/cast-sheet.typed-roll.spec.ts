// A rejected typed damage keeps the form open, with the typed number, so it can be corrected.
import { signal } from '@angular/core';
import { TestBed } from '@angular/core/testing';
import { create } from '@bufbuild/protobuf';
import { MAT_DIALOG_DATA, MatDialogRef } from '@angular/material/dialog';

import { DiceMode, DicePreference } from '../../../../../gen/meurpg/campaigns/v1/campaigns_pb';
import {
  PendingDamageSchema,
  PendingDamageStatus,
} from '../../../../../gen/meurpg/play/v1/combat_pb';
import { ActionEconomy } from '../../../../../gen/meurpg/rules/v1/rules_pb';
import { CombatClient } from '../../../../core/combat/combat-client';
import { combatant, encounter } from '../../../../core/combat/combat-testing';
import { SpellCatalog } from '../../../../core/combat/spell-catalog';
import { CastSheet, type CastSheetData } from './cast-sheet';
import { fakeCombatClient } from '../../../../core/combat/combat-client-testing';

describe('a failed typed damage keeps the typed form open', () => {
  it('keeps typing() true when the roll is rejected', async () => {
    TestBed.resetTestingModule();
    const rollDamage = vi.fn().mockRejectedValue(new Error('lost'));
    const data = {
      campaignId: 'c',
      encounterId: 'enc',
      casterId: 's',
      round: 1,
      spellKey: 'spell:fire-bolt',
      name: 'Raio de Fogo',
      level: 0,
      concentration: false,
      cantripDice: '',
      economy: ActionEconomy.ACTION,
      slots: [],
      usage: [],
      pact: null,
      targets: undefined,
      shieldFree: null,
      shieldName: '',
      attackBonus: 0,
      diceMode: DiceMode.PLAYERS_CHOOSE,
      preference: DicePreference.APP,
      state: {
        encounter: signal(encounter({ combatants: [combatant({ id: 't', label: 'Goblin' })] })),
        apply: vi.fn(),
      },
      resume: [
        {
          id: 'p1',
          targetId: 't',
          status: PendingDamageStatus.AWAITING_ROLL,
          diceCount: 1,
          diceSides: 10,
          bonus: 0,
          criticalMax: 0,
        },
      ],
    } as unknown as CastSheetData;
    TestBed.configureTestingModule({
      providers: [
        { provide: CombatClient, useValue: fakeCombatClient({ rollDamage }) },
        { provide: SpellCatalog, useValue: { details: () => Promise.resolve(null) } },
        { provide: MAT_DIALOG_DATA, useValue: data },
        { provide: MatDialogRef, useValue: { close: vi.fn() } },
      ],
    });
    const fixture = TestBed.createComponent(CastSheet);
    fixture.detectChanges();
    await fixture.whenStable();
    const sheet = fixture.componentInstance as unknown as {
      typing: { set(v: boolean): void; (): boolean };
      error(): string;
      rollTyped(sum: number): Promise<void>;
    };
    sheet.typing.set(true);
    await sheet.rollTyped(7);
    expect(rollDamage).toHaveBeenCalledTimes(1);
    expect(sheet.error()).not.toBe('');
    expect(sheet.typing()).toBe(true);
  });
});

describe('a typed damage with a die of its own beside the dice of the spell', () => {
  const parts = [
    {
      key: 'weapon',
      labelPt: 'Raio Ardente',
      diceCount: 2,
      diceSides: 6,
      flat: 1,
      damageTypeKey: 'damage-type:fire',
      damageTypePt: 'fogo',
      slotOptions: [],
    },
    {
      key: 'cast-die:x',
      labelPt: 'Foco Ardente',
      diceCount: 1,
      diceSides: 8,
      flat: 0,
      damageTypeKey: 'damage-type:fire',
      damageTypePt: 'fogo',
      slotOptions: [],
    },
  ];

  const ray = (id: string, over: Record<string, unknown> = {}) => ({
    id,
    targetId: 't',
    status: PendingDamageStatus.AWAITING_ROLL,
    diceCount: 2,
    diceSides: 6,
    bonus: 1,
    criticalMax: 0,
    parts,
    ...over,
  });

  /** A sheet with two rays to roll from physical dice; the first answers with the parts it rolled. */
  async function twoRays(rolledKeys: readonly string[]) {
    TestBed.resetTestingModule();
    const rollDamage = vi.fn().mockResolvedValue({
      encounter: encounter({}),
      pending: create(PendingDamageSchema, {
        ...ray('p1', { status: PendingDamageStatus.ROLLED }),
        partRolls: rolledKeys.map((partKey) => ({ partKey })),
      } as never),
      cast: [],
    });
    const data = {
      campaignId: 'c',
      encounterId: 'enc',
      casterId: 's',
      round: 1,
      spellKey: 'spell:scorching-ray',
      name: 'Raio Ardente',
      level: 2,
      concentration: false,
      cantripDice: '',
      economy: ActionEconomy.ACTION,
      slots: [],
      usage: [],
      pact: null,
      targets: undefined,
      shieldFree: null,
      shieldName: '',
      attackBonus: 0,
      diceMode: DiceMode.PLAYERS_CHOOSE,
      preference: DicePreference.PHYSICAL,
      state: {
        encounter: signal(encounter({ combatants: [combatant({ id: 't', label: 'Goblin' })] })),
        apply: vi.fn(),
      },
      resume: [ray('p1'), ray('p2')],
    } as unknown as CastSheetData;
    TestBed.configureTestingModule({
      providers: [
        { provide: CombatClient, useValue: fakeCombatClient({ rollDamage }) },
        { provide: SpellCatalog, useValue: { details: () => Promise.resolve(null) } },
        { provide: MAT_DIALOG_DATA, useValue: data },
        { provide: MatDialogRef, useValue: { close: vi.fn() } },
      ],
    });
    const fixture = TestBed.createComponent(CastSheet);
    const settle = async () => {
      fixture.detectChanges();
      await fixture.whenStable();
      fixture.detectChanges();
    };
    await settle();
    (fixture.componentInstance as unknown as { typing: { set(v: boolean): void } }).typing.set(
      true,
    );
    await settle();
    const step = () =>
      (fixture.nativeElement as HTMLElement).querySelector('app-cast-damage-roll')!;
    const inputs = () => [...step().querySelectorAll('input')];
    inputs().forEach((input, i) => {
      input.value = i === 0 ? '7' : '5';
      input.dispatchEvent(new Event('input'));
    });
    await settle();
    step().querySelector('form')!.dispatchEvent(new Event('submit'));
    await settle();
    return { step, inputs };
  }

  it('asks the next ray for no die once a ray took it, in an empty field', async () => {
    const { step, inputs } = await twoRays(['weapon', 'cast-die:x']);
    expect(step().textContent).not.toContain('Foco Ardente');
    expect(inputs().map((i) => i.value)).toEqual(['']);
  });

  it('starts the fields of the next ray empty while the die is still to be taken', async () => {
    const { step, inputs } = await twoRays(['weapon']);
    expect(step().textContent).toContain('Foco Ardente');
    expect(inputs().map((i) => i.value)).toEqual(['', '']);
  });

  it('draws one field for each part and sends the sums as typed_parts', async () => {
    TestBed.resetTestingModule();
    const rollDamage = vi.fn().mockRejectedValue(new Error('lost'));
    const data = {
      campaignId: 'c',
      encounterId: 'enc',
      casterId: 's',
      round: 1,
      spellKey: 'spell:scorching-ray',
      name: 'Raio Ardente',
      level: 2,
      concentration: false,
      cantripDice: '',
      economy: ActionEconomy.ACTION,
      slots: [],
      usage: [],
      pact: null,
      targets: undefined,
      shieldFree: null,
      shieldName: '',
      attackBonus: 0,
      diceMode: DiceMode.PLAYERS_CHOOSE,
      preference: DicePreference.PHYSICAL,
      state: {
        encounter: signal(encounter({ combatants: [combatant({ id: 't', label: 'Goblin' })] })),
        apply: vi.fn(),
      },
      resume: [
        {
          id: 'p1',
          targetId: 't',
          status: PendingDamageStatus.AWAITING_ROLL,
          diceCount: 2,
          diceSides: 6,
          bonus: 1,
          criticalMax: 0,
          parts,
        },
      ],
    } as unknown as CastSheetData;
    TestBed.configureTestingModule({
      providers: [
        { provide: CombatClient, useValue: fakeCombatClient({ rollDamage }) },
        { provide: SpellCatalog, useValue: { details: () => Promise.resolve(null) } },
        { provide: MAT_DIALOG_DATA, useValue: data },
        { provide: MatDialogRef, useValue: { close: vi.fn() } },
      ],
    });
    const fixture = TestBed.createComponent(CastSheet);
    fixture.detectChanges();
    await fixture.whenStable();
    fixture.detectChanges();
    const el = fixture.nativeElement as HTMLElement;
    (fixture.componentInstance as unknown as { typing: { set(v: boolean): void } }).typing.set(
      true,
    );
    fixture.detectChanges();
    const fields = el.querySelectorAll<HTMLInputElement>('app-multi-roll input');
    expect(fields).toHaveLength(2);
    expect(el.textContent).toContain('Foco Ardente');
    fields[0].value = '7';
    fields[0].dispatchEvent(new Event('input'));
    fields[1].value = '5';
    fields[1].dispatchEvent(new Event('input'));
    fixture.detectChanges();
    el.querySelector('app-multi-roll form')!.dispatchEvent(new Event('submit'));
    await fixture.whenStable();
    expect(rollDamage).toHaveBeenCalledWith('c', 'enc', 'p1', { parts: true }, expect.any(String), {
      typedParts: [
        { damageType: 'damage-type:fire', sum: 7 },
        { partKey: 'cast-die:x', sum: 5 },
      ],
    });
  });
});
