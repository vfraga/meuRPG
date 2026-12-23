import { signal } from '@angular/core';
import { TestBed } from '@angular/core/testing';
import { MAT_DIALOG_DATA, MatDialogRef } from '@angular/material/dialog';
import { create } from '@bufbuild/protobuf';

import { DiceMode, DicePreference } from '../../../../../gen/meurpg/campaigns/v1/campaigns_pb';
import { SpellTargetsSchema } from '../../../../../gen/meurpg/play/v1/combat_pb';
import { ActionEconomy, MetamagicOptionSchema } from '../../../../../gen/meurpg/rules/v1/rules_pb';
import { CombatClient } from '../../../../core/combat/combat-client';
import { encounter } from '../../../../core/combat/combat-testing';
import { SpellCatalog } from '../../../../core/combat/spell-catalog';
import { CastSheet, type CastSheetData } from './cast-sheet';

describe('CastSheet: Twinned Spell on a spell whose number grows with the slot', () => {
  it('turned on with two ticked, keeps the first and stays a choice of one', async () => {
    const data = {
      campaignId: 'c',
      encounterId: 'enc',
      casterId: 's',
      round: 1,
      spellKey: 'spell:hold-person',
      name: 'Imobilizar Pessoa',
      level: 2,
      concentration: false,
      economy: ActionEconomy.ACTION,
      slots: [],
      usage: [],
      pact: null,
      targets: create(SpellTargetsSchema, {
        spellKey: 'spell:hold-person',
        maxTargets: 1,
        targetsPerLevel: 1,
        targets: [
          { combatantId: 'a', label: 'Alfa' },
          { combatantId: 'b', label: 'Beta' },
        ],
      }),
      shieldFree: null,
      shieldName: '',
      attackBonus: 0,
      master: true,
      diceMode: DiceMode.PLAYERS_CHOOSE,
      preference: DicePreference.APP,
      state: { encounter: signal(encounter({ combatants: [] })) },
      metamagic: [
        create(MetamagicOptionSchema, {
          key: 'feature:metamagic-twinned-spell',
          namePt: 'Magia Duplicada',
          cost: 1,
          allowed: true,
        }),
      ],
      sorceryPoints: { left: 5, total: 5 },
    } as unknown as CastSheetData;
    TestBed.configureTestingModule({
      providers: [
        { provide: CombatClient, useValue: {} },
        { provide: SpellCatalog, useValue: { details: () => Promise.resolve(null) } },
        { provide: MAT_DIALOG_DATA, useValue: data },
        { provide: MatDialogRef, useValue: { close: vi.fn() } },
      ],
    });
    const fixture = TestBed.createComponent(CastSheet);
    const el = fixture.nativeElement as HTMLElement;
    const settle = async () => {
      fixture.detectChanges();
      await fixture.whenStable();
      fixture.detectChanges();
    };
    const boxes = () => [...el.querySelectorAll<HTMLInputElement>('app-cast-targets input')];
    const change = (box: HTMLInputElement) => {
      box.checked = !box.checked;
      box.dispatchEvent(new Event('change'));
    };
    await settle();
    change(boxes()[0]);
    await settle();
    change(boxes()[1]);
    await settle();
    expect(boxes().map((b) => b.checked)).toEqual([true, true]);
    // The count is said at the foot, over the buttons, once, and the list points to it.
    const lines = [...el.querySelectorAll('app-over-limit')];
    expect(lines).toHaveLength(1);
    expect(lines[0].closest('[foot]')).not.toBeNull();
    expect(lines[0].querySelector('[role="status"]')?.textContent).toContain('no máximo 1');
    expect(
      el.querySelector('app-cast-targets .targets')?.getAttribute('aria-describedby'),
    ).toContain(lines[0].id);

    change(el.querySelector('app-metamagic-picker input[type=checkbox]') as HTMLInputElement);
    await settle();
    expect(boxes().map((b) => [b.type, b.checked])).toEqual([
      ['radio', true],
      ['radio', false],
    ]);
    expect(el.querySelector('app-over-limit [role="status"]')).toBeNull();
  });
});
