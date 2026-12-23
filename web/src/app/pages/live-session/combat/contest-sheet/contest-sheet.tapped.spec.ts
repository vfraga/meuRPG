import { TestBed } from '@angular/core/testing';
import { MAT_DIALOG_DATA, MatDialogRef } from '@angular/material/dialog';
import { create } from '@bufbuild/protobuf';

import { DiceMode, DicePreference } from '../../../../../gen/meurpg/campaigns/v1/campaigns_pb';
import {
  CheckOptionSchema,
  ContestAttackOptionKind,
  ContestAttackOptionSchema,
  ContestPurpose,
  ContestTargetReason,
  ContestTargetSchema,
  RollModeKind,
} from '../../../../../gen/meurpg/play/v1/contest_types_pb';
import { CombatState } from '../../../../core/combat/combat-state';
import { combatant, encounter } from '../../../../core/combat/combat-testing';
import { ContestClient } from '../../../../core/combat/contest-client';
import { ContestState } from '../../../../core/combat/contest-state';
import { FakeContestClient } from '../../../../core/combat/contest-testing';
import { ContestSheet, type ContestSheetData } from './contest-sheet';

const target = (id: string, reason = ContestTargetReason.UNSPECIFIED) =>
  create(ContestTargetSchema, {
    combatantId: id,
    distanceFt: 5,
    eligible: reason === ContestTargetReason.UNSPECIFIED,
    reason,
  });

const option = create(ContestAttackOptionSchema, {
  kind: ContestAttackOptionKind.GRAPPLE,
  enabled: true,
  targets: [
    target('x', ContestTargetReason.TOO_BIG),
    target('f', ContestTargetReason.OUT_OF_REACH),
    target('h'),
  ],
  rollOption: create(CheckOptionSchema, { modifier: 5, known: true, mode: RollModeKind.NORMAL }),
});

function chosen(tapped?: string): string | null {
  TestBed.resetTestingModule();
  Element.prototype.scrollTo = vi.fn() as never;
  const enc = encounter({
    combatants: ['t', 'x', 'f', 'h'].map((id) => combatant({ id, label: id })),
  });
  const state = new CombatState();
  state.encounter.set(enc);
  const data: ContestSheetData = {
    campaignId: 'c',
    encounterId: 'enc',
    initiatorId: 't',
    purpose: ContestPurpose.GRAPPLE,
    attack: option,
    master: true,
    target: tapped,
    diceMode: DiceMode.PLAYERS_CHOOSE,
    preference: DicePreference.APP,
    state,
    contests: new ContestState(),
  };
  TestBed.configureTestingModule({
    providers: [
      { provide: ContestClient, useValue: new FakeContestClient() },
      { provide: MAT_DIALOG_DATA, useValue: data },
      { provide: MatDialogRef, useValue: { close: vi.fn() } },
    ],
  });
  const fixture = TestBed.createComponent(ContestSheet);
  fixture.detectChanges();
  const radio = (fixture.nativeElement as HTMLElement).querySelector<HTMLInputElement>(
    'input[name="contest-target"]:checked',
  );
  return radio?.value ?? null;
}

describe('ContestSheet: a creature tapped on the map', () => {
  it('opens with the tapped creature chosen, warned or not', () => {
    expect(chosen('x')).toBe('x');
    expect(chosen('f')).toBe('f');
    expect(chosen('h')).toBe('h');
  });

  it('skips a warned row only when nothing was tapped', () => {
    expect(chosen()).toBe('h');
  });
});
