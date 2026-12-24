// The sheet at the damage of a creature that left the fight: no combatant of the page is the attacker.
import { TestBed } from '@angular/core/testing';
import { MAT_DIALOG_DATA, MatDialogRef } from '@angular/material/dialog';
import { create } from '@bufbuild/protobuf';

import { DiceMode, DicePreference } from '../../../../../gen/meurpg/campaigns/v1/campaigns_pb';
import {
  PendingDamageSchema,
  PendingDamageStatus,
} from '../../../../../gen/meurpg/play/v1/combat_pb';
import { CombatClient } from '../../../../core/combat/combat-client';
import { fakeCombatClient } from '../../../../core/combat/combat-client-testing';
import { CombatState } from '../../../../core/combat/combat-state';
import { combatant, encounter } from '../../../../core/combat/combat-testing';
import { settle } from '../../../../../test-settle';
import { AttackSheet } from './attack-sheet';
import { attackSheetData } from './attack-sheet-data';

const plain = (t: string | null | undefined) => (t ?? '').replace(/\s+/g, ' ').trim();

function open(diceMode: DiceMode) {
  const enc = encounter({
    combatants: [combatant({ id: 't', label: 'Toren' }), combatant({ id: 'g', label: 'Goblin' })],
  });
  const state = new CombatState();
  state.apply(enc);
  const pending = create(PendingDamageSchema, {
    id: 'p1',
    attackerId: 'gone',
    targetId: 'g',
    attackKey: 'attack:bite',
    actionNamePt: 'Mordida',
    status: PendingDamageStatus.AWAITING_ROLL,
    diceCount: 1,
    diceSides: 6,
  });
  const data = attackSheetData({
    key: pending.attackKey,
    campaignId: 'c',
    encounter: enc,
    attacker: combatant({ id: 'gone', label: '' }),
    options: null,
    diceMode,
    preference: DicePreference.APP,
    state,
    master: false,
    asReaction: false,
    useExtraAction: false,
    catchWindowId: '',
    resume: pending,
    onHeld: () => undefined,
  })!;
  const rolls: unknown[][] = [];
  const asked: unknown[][] = [];
  const api = fakeCombatClient({
    rollDamage: async (...args: unknown[]) => {
      rolls.push(args);
      return { encounter: enc, pending: { ...pending, status: PendingDamageStatus.APPLIED } };
    },
    turnOptions: async (...args: unknown[]) => {
      asked.push(args);
      return {};
    },
  } as never);
  TestBed.configureTestingModule({
    providers: [
      { provide: MAT_DIALOG_DATA, useValue: data },
      { provide: MatDialogRef, useValue: { close: () => undefined } },
      { provide: CombatClient, useValue: api },
    ],
  });
  const fixture = TestBed.createComponent(AttackSheet);
  fixture.detectChanges();
  const el = fixture.nativeElement as HTMLElement;
  const press = (words: string) =>
    [...el.querySelectorAll('button')].find((b) => plain(b.textContent).includes(words))!.click();
  return { fixture, el, press, rolls, asked };
}

function clean(el: HTMLElement) {
  expect(plain(el.textContent)).not.toContain('undefined');
  expect(plain(el.querySelector('.sheet__sub')?.textContent)).toBe('Em Goblin');
  expect(plain(el.textContent)).not.toContain('para acertar');
  expect(plain(el.textContent)).not.toContain('Sua ação foi usada');
}

describe('AttackSheet, the damage of a creature that left the fight', () => {
  it('rolls in the app, with no read of that creature’s options', async () => {
    const { fixture, el, press, rolls, asked } = open(DiceMode.PLAYERS_CHOOSE);
    clean(el);
    press('Rolar 1d6 no app');
    await settle(fixture);
    expect(rolls).toHaveLength(1);
    expect(asked).toEqual([]);
    clean(el);
  });

  it('takes the typed sum', async () => {
    const { fixture, el, press, rolls, asked } = open(DiceMode.PHYSICAL);
    const field = el.querySelector('input')!;
    field.value = '4';
    field.dispatchEvent(new Event('input'));
    fixture.detectChanges();
    press('Confirmar');
    await settle(fixture);
    expect(rolls).toHaveLength(1);
    expect(asked).toEqual([]);
    clean(el);
  });
});
