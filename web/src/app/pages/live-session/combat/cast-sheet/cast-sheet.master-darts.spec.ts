import { signal } from '@angular/core';
import { TestBed } from '@angular/core/testing';
import { MAT_DIALOG_DATA, MatDialogRef } from '@angular/material/dialog';
import { create } from '@bufbuild/protobuf';

import { DiceMode, DicePreference } from '../../../../../gen/meurpg/campaigns/v1/campaigns_pb';
import { SpellTargetsSchema } from '../../../../../gen/meurpg/play/v1/combat_pb';
import {
  ActionEconomy,
  SpellAttackType,
  type SpellDetails,
  SpellDetailsSchema,
} from '../../../../../gen/meurpg/rules/v1/rules_pb';
import { CombatClient } from '../../../../core/combat/combat-client';
import { encounter } from '../../../../core/combat/combat-testing';
import { SpellCatalog } from '../../../../core/combat/spell-catalog';
import { CastSheet, type CastSheetData } from './cast-sheet';

const target = (combatantId: string, tooFar = false) => ({
  combatantId,
  label: combatantId,
  tooFar,
});

function mount(
  targets: ReturnType<typeof target>[],
  over: Record<string, unknown> = {},
  details: SpellDetails | null = null,
) {
  TestBed.resetTestingModule();
  const data = {
    campaignId: 'c',
    encounterId: 'enc',
    casterId: 's',
    round: 1,
    spellKey: 'spell:magic-missile',
    name: 'Mísseis Mágicos',
    level: 1,
    concentration: false,
    economy: ActionEconomy.ACTION,
    slots: [],
    usage: [],
    pact: null,
    targets: create(SpellTargetsSchema, {
      spellKey: 'spell:magic-missile',
      maxTargets: 3,
      darts: [{ slotLevel: 1, darts: 3 }],
      targets,
    }),
    shieldFree: null,
    shieldName: '',
    attackBonus: 0,
    master: true,
    diceMode: DiceMode.PLAYERS_CHOOSE,
    preference: DicePreference.APP,
    state: { encounter: signal(encounter({ combatants: [] })) },
    ...over,
  } as unknown as CastSheetData;
  TestBed.configureTestingModule({
    providers: [
      { provide: CombatClient, useValue: {} },
      { provide: SpellCatalog, useValue: { details: () => Promise.resolve(details) } },
      { provide: MAT_DIALOG_DATA, useValue: data },
      { provide: MatDialogRef, useValue: { close: vi.fn() } },
    ],
  });
  const fixture = TestBed.createComponent(CastSheet);
  fixture.detectChanges();
  TestBed.tick();
  fixture.detectChanges();
  return fixture;
}

function open(targets: ReturnType<typeof target>[], over: Record<string, unknown> = {}) {
  const el = mount(targets, over).nativeElement as HTMLElement;
  return [...el.querySelectorAll('.step__n')].map((n) => n.textContent?.trim());
}

describe("CastSheet: the darts the master's sheet opens with", () => {
  it('gives them all to the only creature within the rules', () => {
    expect(open([target('perto'), target('longe', true)])).toEqual(['3', '0']);
  });

  it('places nothing when every row is warned', () => {
    expect(open([target('longe', true)])).toEqual(['0']);
    expect(open([target('longe', true), target('mais', true)])).toEqual(['0', '0']);
  });

  it('keeps the darts placed on the map, on a warned creature too', () => {
    expect(
      open([target('perto'), target('longe', true)], {
        preset: { chosen: [], dealt: new Map([['longe', 3]]) },
      }),
    ).toEqual(['0', '3']);
  });
});

describe("CastSheet: the master's rays past the slot", () => {
  it('says the count of an attack spell at the foot, once, and ties the list to it', async () => {
    const fixture = mount(
      [target('a'), target('b')],
      {
        spellKey: 'spell:scorching-ray',
        name: 'Raio Ardente',
        level: 2,
        targets: create(SpellTargetsSchema, {
          spellKey: 'spell:scorching-ray',
          maxTargets: 3,
          darts: [{ slotLevel: 2, darts: 3 }],
          targets: [target('a'), target('b')],
        }),
      },
      create(SpellDetailsSchema, { attackType: SpellAttackType.RANGED }),
    );
    const el = fixture.nativeElement as HTMLElement;
    const settle = async () => {
      await fixture.whenStable();
      fixture.detectChanges();
    };
    await settle();
    const more = el.querySelector<HTMLButtonElement>('.step button:last-of-type')!;
    for (let i = 0; i < 3; i++) {
      more.click();
      await settle();
    }
    expect(el.querySelector('app-over-limit [role="status"]')).toBeNull();
    more.click();
    await settle();
    const lines = [...el.querySelectorAll('app-over-limit')];
    expect(lines).toHaveLength(1);
    expect(lines[0].textContent).toContain('no máximo 3');
    expect(lines[0].closest('.frame__foot')).not.toBeNull();
    expect(el.querySelector('app-cast-targets .darts')?.getAttribute('aria-describedby')).toContain(
      lines[0].id,
    );
  });
});
