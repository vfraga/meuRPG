import { signal } from '@angular/core';
import { TestBed } from '@angular/core/testing';
import { MAT_DIALOG_DATA, MatDialogRef } from '@angular/material/dialog';
import { create } from '@bufbuild/protobuf';

import { DiceMode, DicePreference } from '../../../../../gen/meurpg/campaigns/v1/campaigns_pb';
import {
  SpellCastSchema,
  SpellTargetsSchema,
  TargetInReachSchema,
} from '../../../../../gen/meurpg/play/v1/combat_pb';
import { MasterRule } from '../../../../../gen/meurpg/play/v1/rule_warning_pb';
import { ActionEconomy } from '../../../../../gen/meurpg/rules/v1/rules_pb';
import { CombatClient } from '../../../../core/combat/combat-client';
import { fakeCombatClient } from '../../../../core/combat/combat-client-testing';
import { combatant, encounter } from '../../../../core/combat/combat-testing';
import { SpellCatalog } from '../../../../core/combat/spell-catalog';
import { answerWarnings, warningError } from '../../../../shared/rule-warning/rule-warning-testing';
import { nextTurn, settle } from '../../../../../test-settle';
import { CastSheet, type CastSheetData } from './cast-sheet';

/** The master casts for a character at a target out of the spell's range: the server warns first. */
describe("CastSheet: the master's warning", () => {
  it('"Cancelar" casts nothing and keeps the choices, a yes sends the same cast with the listed rules', async () => {
    TestBed.resetTestingModule();
    const warned = warningError([MasterRule.SPELL_RANGE]);
    const castSpell = vi
      .fn()
      .mockRejectedValueOnce(warned)
      .mockRejectedValueOnce(warned)
      .mockResolvedValue({ encounter: encounter(), cast: create(SpellCastSchema, {}) });
    const data = {
      campaignId: 'c',
      encounterId: 'enc',
      casterId: 's',
      round: 1,
      spellKey: 'spell:bane',
      name: 'Perdição',
      level: 1,
      concentration: false,
      cantripDice: '',
      economy: ActionEconomy.ACTION,
      slots: [{ level: 1, free: 1, pact: false }],
      usage: [{ level: 1, total: 1, used: 0 }],
      pact: null,
      targets: create(SpellTargetsSchema, {
        spellKey: 'spell:bane',
        maxTargets: 3,
        rangeFt: 30,
        targets: [create(TargetInReachSchema, { combatantId: 'w', label: 'Wight', tooFar: true })],
      }),
      shieldFree: null,
      shieldName: '',
      attackBonus: 0,
      master: true,
      diceMode: DiceMode.PLAYERS_CHOOSE,
      preference: DicePreference.APP,
      state: {
        encounter: signal(encounter({ combatants: [combatant({ id: 's', label: 'Brisa' })] })),
        apply: vi.fn(),
      },
    } as unknown as CastSheetData;
    const details = { spell: { level: 1 }, damage: [], healBySlotLevel: {}, higherLevel: [] };
    TestBed.configureTestingModule({
      providers: [
        { provide: CombatClient, useValue: fakeCombatClient({ castSpell }) },
        { provide: SpellCatalog, useValue: { details: () => Promise.resolve(details) } },
        { provide: MAT_DIALOG_DATA, useValue: data },
        { provide: MatDialogRef, useValue: { close: vi.fn() } },
      ],
    });
    const fixture = TestBed.createComponent(CastSheet);
    await settle(fixture);
    const el = fixture.nativeElement as HTMLElement;
    answerWarnings(false, true);
    el.querySelector<HTMLInputElement>('app-slot-picker input')?.click();
    await settle(fixture);
    const wight = () => el.querySelector<HTMLInputElement>('app-cast-targets input')!;
    wight().click();
    await settle(fixture);
    const cast = () =>
      Array.from(el.querySelectorAll('button')).find((b) =>
        b.textContent?.includes('Conjurar Perdição'),
      )!;

    cast().click();
    await nextTurn();
    await settle(fixture);
    expect(castSpell).toHaveBeenCalledTimes(1);
    expect(el.querySelector('[role="alert"]')).toBeNull();
    expect(wight().checked).toBe(true);
    expect(cast()).toBeTruthy();

    cast().click();
    await nextTurn();
    await settle(fixture);
    expect(castSpell).toHaveBeenCalledTimes(3);
    const [asked, sent] = [castSpell.mock.calls[1], castSpell.mock.calls[2]];
    expect(sent.slice(0, 7)).toEqual(asked.slice(0, 7));
    expect(sent.slice(8, 12)).toEqual(asked.slice(8, 12));
    expect(sent[12]).toEqual({ ...asked[12], confirmedRules: [MasterRule.SPELL_RANGE] });
  });
});
