import { create } from '@bufbuild/protobuf';
import { TestBed } from '@angular/core/testing';
import { MAT_DIALOG_DATA, MatDialogRef } from '@angular/material/dialog';

import { DiceMode, DicePreference } from '../../../../../gen/meurpg/campaigns/v1/campaigns_pb';
import {
  AttackOutcome,
  AttackRollSchema,
  CombatantKind,
  CombatantSide,
  DiceRollSchema,
  EncounterMode,
  TargetInReachSchema,
} from '../../../../../gen/meurpg/play/v1/combat_pb';
import { RollMode } from '../../../../../gen/meurpg/play/v1/combat_rolls_pb';
import type { Attack } from '../../../../../gen/meurpg/rules/v1/rules_pb';
import { attackSpellLines } from '../../../../core/combat/attack-spell-lines';
import { CombatClient } from '../../../../core/combat/combat-client';
import { fakeCombatClient } from '../../../../core/combat/combat-client-testing';
import { CombatState } from '../../../../core/combat/combat-state';
import { combatant, encounter } from '../../../../core/combat/combat-testing';
import { AttackSheet, type AttackSheetData } from './attack-sheet';

const plain = (t: string | null | undefined) => (t ?? '').replace(/\s+/g, ' ').trim();

const chillTouch = {
  key: 'spell:chill-touch',
  name: 'Chill Touch',
  namePt: 'Toque Arrepiante',
  attackBonus: 5,
  saveDc: 0,
  rangeFt: 120,
  longRangeFt: 0,
  damage: '1d8',
  damageTypePt: 'necrótico',
  kind: 0,
} as unknown as Attack;

describe('AttackSheet: the lines of a spell attack', () => {
  const rollAttack = vi.fn();

  it('says them before the roll and after it, hit or miss', async () => {
    const toren = combatant({
      id: 't',
      label: 'Toren',
      kind: CombatantKind.PLAYER,
      side: CombatantSide.PARTY,
      mine: true,
    });
    const state = new CombatState();
    state.apply(
      encounter({
        mode: EncounterMode.THEATRE,
        currentCombatantId: 't',
        combatants: [toren, combatant({ id: 'cap', label: 'Capitão Goblin' })],
      }),
    );
    const data: AttackSheetData = {
      campaignId: 'c',
      encounterId: 'enc',
      attackerId: 't',
      round: 1,
      attack: chillTouch,
      diceMode: DiceMode.APP,
      preference: DicePreference.APP,
      state,
      target: 'cap',
      targets: [
        create(TargetInReachSchema, {
          combatantId: 'cap',
          label: 'Capitão Goblin',
          rollMode: RollMode.NORMAL,
          sources: [],
        }),
      ],
    };
    TestBed.resetTestingModule();
    TestBed.configureTestingModule({
      providers: [
        { provide: MAT_DIALOG_DATA, useValue: data },
        { provide: MatDialogRef, useValue: { close: () => undefined } },
        { provide: CombatClient, useValue: fakeCombatClient({ rollAttack }) },
      ],
    });
    const fixture = TestBed.createComponent(AttackSheet);
    fixture.detectChanges();
    const el = fixture.nativeElement as HTMLElement;
    const shown = () =>
      Array.from(el.querySelectorAll('.sheet__spell span')).map((n) => plain(n.textContent));
    expect(shown()).toEqual(attackSpellLines('spell:chill-touch'));

    rollAttack.mockResolvedValue({
      encounter: state.encounter()!,
      roll: create(AttackRollSchema, {
        attackKey: chillTouch.key,
        outcome: AttackOutcome.MISS,
        d20: create(DiceRollSchema, {
          diceCount: 1,
          diceSides: 20,
          faces: [3],
          modifier: 5,
          total: 8,
        }),
      }),
      pending: undefined,
    });
    Array.from(el.querySelectorAll('button'))
      .find((b) => plain(b.textContent).includes('Rolar no app'))!
      .click();
    for (let i = 0; i < 3; i++) {
      await fixture.whenStable();
      fixture.detectChanges();
    }
    expect(el.querySelector('app-attack-result')).not.toBeNull();
    expect(shown()).toEqual(attackSpellLines('spell:chill-touch'));
  });
});
