// "Gastar movimento" on a commanded creature (#874): the master and its owner's player read its name.
import { TestBed } from '@angular/core/testing';
import { MAT_DIALOG_DATA, MatDialogRef } from '@angular/material/dialog';
import { create } from '@bufbuild/protobuf';

import { EncounterMode } from '../../../../../gen/meurpg/play/v1/combat_pb';
import { JumpLimitsSchema } from '../../../../../gen/meurpg/rules/v1/rules_pb';
import { canhao, nadia, fight } from '../../../../core/combat/commanded-testing';
import { CombatClient } from '../../../../core/combat/combat-client';
import { CombatState } from '../../../../core/combat/combat-state';
import { FIRST_PICK, spendView } from '../../../../core/combat/theatre-jump';
import { flat } from '../../../../core/creatures/creatures-testing';
import { SpendSheet, type SpendSheetData } from './spend-sheet';

function sheet(master: boolean, over = {}): string {
  const state = new CombatState();
  const walker = canhao({ speedDft: 150, movementLeftDft: 150, ...over });
  state.apply(fight([nadia(), walker], { mode: EncounterMode.THEATRE }));
  const data: SpendSheetData = {
    campaignId: 'camp',
    encounterId: 'enc',
    combatantId: 'c',
    master,
    state,
  };
  TestBed.configureTestingModule({
    providers: [
      { provide: MAT_DIALOG_DATA, useValue: data },
      { provide: MatDialogRef, useValue: { close: () => undefined } },
      { provide: CombatClient, useValue: {} },
    ],
  });
  const fixture = TestBed.createComponent(SpendSheet);
  fixture.detectChanges();
  return flat(fixture.nativeElement as HTMLElement) ?? '';
}

describe('"Gastar movimento" on a commanded creature', () => {
  it('names the creature to the master, and says "você" nowhere', () => {
    const words = sheet(true);
    expect(words).toContain('O Canhão tem 4,5 m neste turno');
    expect(words).toContain('O app não confere o caminho nem o alcance.');
    expect(words).not.toMatch(/você/i);
  });

  it("names the creature to its owner's player, whose movement is another", () => {
    const words = sheet(false);
    expect(words).toContain('O Canhão tem 4,5 m neste turno');
    expect(words).toContain('Combine com o mestre onde o Canhão ficou.');
    expect(words).not.toMatch(/você/i);
  });

  it('says the creature, not the player, spent all of a crawl', () => {
    const words = sheet(false, { movementLeftDft: 5, movementLeftFt: 0, crawling: true });
    expect(words).toContain('O Canhão já gastou todo o movimento deste turno.');
  });

  it("says how far the creature's jump goes, not the player's", () => {
    const jumps = create(JumpLimitsSchema, { longStandingDft: 50, longRunningDft: 100 });
    const pick = { ...FIRST_PICK, mode: 'jump' as const };
    const walker = canhao({ movementLeftDft: 150 });
    expect(spendView(walker, jumps, pick).stopLine).toBe(
      'O salto do Canhão vai até 1,5\u00a0m parado.',
    );
    expect(spendView(nadia({ movementLeftDft: 150 }), jumps, pick).stopLine).toContain(
      'Seu salto vai até',
    );
  });
});
