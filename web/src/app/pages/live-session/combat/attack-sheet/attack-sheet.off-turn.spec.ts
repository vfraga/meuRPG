// How both ends of a roll read when the turn is somebody else's (#1772): the button and what was spent.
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
import { damageIn, fakeLog, logEntry } from '../../../../core/combat/undone-testing';
import { settle } from '../../../../../test-settle';
import { AttackSheet } from './attack-sheet';
import { attackSheetData } from './attack-sheet-data';
import { spentOf } from './attack-spent';

const plain = (t: string | null | undefined) => (t ?? '').replace(/\s+/g, ' ').trim();

/** A line of the log for Toren's longsword on the Goblin that still waits for its damage roll. */
const hit = (id: string, over: object = {}) =>
  logEntry(id, { damage: damageIn('AWAITING_ROLL'), ...over });

/** The sheet at the damage of Toren's hit, on Toren's turn or on the Goblin's; `lines` is the page's log, read before it
 * opens (`null`: not read). */
async function open(
  turn: string,
  asReaction: boolean,
  lines: ReturnType<typeof hit>[] | null = [],
) {
  const enc = encounter({
    currentCombatantId: turn,
    combatants: [combatant({ id: 't', label: 'Toren' }), combatant({ id: 'g', label: 'Goblin' })],
  });
  const state = new CombatState();
  state.apply(enc);
  const pending = create(PendingDamageSchema, {
    id: 'p1',
    attackerId: 't',
    targetId: 'g',
    attackKey: 'attack:longsword',
    status: PendingDamageStatus.AWAITING_ROLL,
    diceCount: 1,
    diceSides: 8,
  });
  const { log, tell } = fakeLog();
  if (lines) {
    tell(...lines);
  }
  const data = attackSheetData({
    key: pending.attackKey,
    campaignId: 'c',
    encounter: enc,
    attacker: enc.combatants[0],
    options: {
      options: {
        attacks: [
          { attack: { key: pending.attackKey, namePt: 'Espada longa', damage: '1d8', name: '' } },
        ],
      },
      attackTargets: [],
      maneuverDice: [],
    } as never,
    diceMode: DiceMode.APP,
    preference: DicePreference.APP,
    state,
    master: false,
    asReaction,
    useExtraAction: false,
    catchWindowId: '',
    undo: { log, turnLeft: state.turnLeft },
    resume: pending,
    onHeld: () => undefined,
  })!;
  TestBed.configureTestingModule({
    providers: [
      { provide: MAT_DIALOG_DATA, useValue: data },
      { provide: MatDialogRef, useValue: { close: () => undefined } },
      {
        provide: CombatClient,
        useValue: fakeCombatClient({
          rollDamage: async () => {
            // The line no longer waits once the roll is in.
            tell();
            return {
              encounter: enc,
              pending: { ...pending, status: PendingDamageStatus.APPLIED },
            };
          },
        } as never),
      },
    ],
  });
  const fixture = TestBed.createComponent(AttackSheet);
  fixture.detectChanges();
  const el = fixture.nativeElement as HTMLElement;
  [...el.querySelectorAll('button')]
    .find((b) => plain(b.textContent).includes('Rolar 1d8 no app'))!
    .click();
  await settle(fixture);
  const done = () => plain(el.querySelector('.sheet__foot button')?.textContent);
  return { text: () => plain(el.textContent), done };
}

describe('AttackSheet: the end of a damage off turn', () => {
  it('says the reaction was used and offers "Fechar"', async () => {
    const s = await open('g', true);
    expect(s.text()).toContain('Sua reação foi usada.');
    expect(s.done()).toBe('Fechar');
  });

  it('says nothing was spent for a damage reopened from a past turn', async () => {
    const s = await open('g', false);
    expect(s.text()).not.toContain('foi usada');
    expect(s.done()).toBe('Fechar');
  });

  it('says the reaction was used for a reopened damage whose hit the log tells was a reaction', async () => {
    const s = await open('g', false, [hit('a', { asReaction: true })]);
    expect(s.text()).toContain('Sua reação foi usada.');
  });

  it.each([
    [
      'one waiting line is a reaction and another is not',
      [hit('a', { asReaction: true }), hit('b')],
    ],
    ['no line of that hit waits', [hit('a', { asReaction: true, key: 'attack:bow' })]],
    ['the log was not read', null],
  ])('says nothing was spent when %s', async (_case, lines) => {
    const s = await open('g', false, lines);
    expect(s.text()).not.toContain('foi usada');
  });

  it('says the reaction for a held d20 opened again off turn, never the action', () => {
    const data = { held: { offer: {}, targetLabel: 'Goblin' } } as never;
    expect(spentOf(data, 'Espada longa', false, true)).toBe('Sua reação foi usada.');
    expect(spentOf(data, 'Espada longa', false, false)).toBe('Sua ação foi usada.');
  });

  it('reads as ever on the turn', async () => {
    const s = await open('t', false);
    expect(s.text()).toContain('Sua ação foi usada.');
    expect(s.done()).toBe('Voltar à sua vez');
  });
});
