// A hit with no damage (a Net, a spider's web, #1034) is a hit on the card of whoever rolled it, never a miss.
import { create } from '@bufbuild/protobuf';
import { TestBed } from '@angular/core/testing';
import { MAT_DIALOG_DATA, MatDialogRef } from '@angular/material/dialog';

import { DiceMode, DicePreference } from '../../../../../gen/meurpg/campaigns/v1/campaigns_pb';
import {
  AttackOutcome,
  AttackRollSchema,
  CombatantKind,
  PendingDamageSchema,
  PendingDamageStatus,
} from '../../../../../gen/meurpg/play/v1/combat_pb';
import { AttackSchema } from '../../../../../gen/meurpg/rules/v1/rules_pb';
import { CombatClient } from '../../../../core/combat/combat-client';
import { fakeCombatClient } from '../../../../core/combat/combat-client-testing';
import { CombatState } from '../../../../core/combat/combat-state';
import { combatant, creaturesProvider, encounter } from '../../../../core/combat/combat-testing';
import { AttackSheet, type AttackSheetData } from './attack-sheet';

const net = create(AttackSchema, { key: 'equipment:net', namePt: 'Rede', attackBonus: 4 });
const extra = {
  key: 'giant',
  labelPt: 'Golpe de Gigante',
  diceCount: 1,
  diceSides: 6,
  damageTypeKey: 'damage-type:fire',
  damageTypePt: 'fogo',
  choosable: true,
  available: true,
};
const waiting = create(PendingDamageSchema, {
  id: 'p1',
  attackerId: 'a',
  targetId: 't',
  attackKey: net.key,
  status: PendingDamageStatus.AWAITING_ROLL,
  parts: [{ key: net.key, labelPt: 'Rede' }, extra],
} as never);
const zero = create(PendingDamageSchema, { id: 'p1', status: PendingDamageStatus.ROLLED });

const words = (el: HTMLElement) => (el.textContent ?? '').replace(/\s+/g, ' ');

describe('AttackSheet: a hit with no damage', () => {
  afterEach(() => TestBed.resetTestingModule());

  async function attacked(
    outcome: AttackOutcome,
    over: Partial<AttackSheetData> = {},
    pending?: unknown,
  ) {
    const state = new CombatState();
    state.apply(
      encounter({
        currentCombatantId: 'a',
        combatants: [
          combatant({ id: 'a', label: 'Ana', kind: CombatantKind.PLAYER, mine: true }),
          combatant({ id: 't', label: 'Vex' }),
        ],
      }),
    );
    const roll = create(AttackRollSchema, { d20: { total: 18, faces: [14] }, outcome } as never);
    const rollAttack = vi.fn().mockResolvedValue({ encounter: state.encounter(), roll, pending });
    const rollDamage = vi.fn().mockResolvedValue({ encounter: state.encounter(), pending: zero });
    TestBed.configureTestingModule({
      providers: [
        {
          provide: MAT_DIALOG_DATA,
          useValue: {
            campaignId: 'c',
            encounterId: 'enc',
            attackerId: 'a',
            round: 1,
            attack: net,
            targets: [],
            diceMode: DiceMode.PLAYERS_CHOOSE,
            preference: DicePreference.APP,
            state,
            ...over,
          },
        },
        { provide: MatDialogRef, useValue: { close: () => undefined } },
        { provide: CombatClient, useValue: fakeCombatClient({ rollAttack, rollDamage }) },
        creaturesProvider(),
      ],
    });
    const fixture = TestBed.createComponent(AttackSheet);
    const sheet = fixture.componentInstance as unknown as {
      s: { targetId: { set(id: string): void }; stage: { set(v: string): void } };
      rollAttack(die: object): Promise<void>;
    };
    sheet.s.targetId.set('t');
    sheet.s.stage.set('roll');
    await sheet.rollAttack({ inApp: true });
    fixture.detectChanges();
    const el = fixture.nativeElement as HTMLElement;
    const press = async (label: string) => {
      const b = [...el.querySelectorAll('button')].find((x) => words(x).includes(label));
      expect(b, `the button "${label}" in: ${words(el)}`).toBeDefined();
      b!.click();
      await fixture.whenStable();
      fixture.detectChanges();
    };
    return { el, press, rollDamage };
  }

  for (const [who, master] of [
    ['a player', false],
    ['the master', true],
  ] as const) {
    it(`says to ${who} that it hit, and nothing of a damage`, async () => {
      const { el } = await attacked(AttackOutcome.HIT, { master });
      expect(words(el)).toContain('Acertou');
      expect(words(el)).not.toContain('errou');
      expect(words(el)).not.toContain('Sem dano');
    });
  }

  it('keeps the sentence of a miss', async () => {
    const { el } = await attacked(AttackOutcome.MISS);
    expect(words(el)).toContain('Errou');
    expect(words(el)).toContain('Sem dano: o ataque errou.');
  });

  it('settles with no die to type the hit whose extra was left out, and says its 0', async () => {
    const { el, press, rollDamage } = await attacked(
      AttackOutcome.HIT,
      { diceMode: DiceMode.PHYSICAL },
      waiting,
    );
    await press('Aplicar 0 de dano');
    expect(rollDamage.mock.calls[0][3]).toEqual({ sum: 0 });
    expect(rollDamage.mock.calls[0][5]).toEqual({ extras: [] });
    expect(words(el)).not.toContain('errou');
  });

  it('names no roll in the app when no die is marked', async () => {
    const { press, rollDamage } = await attacked(AttackOutcome.HIT, {}, waiting);
    await press('Calcular o dano');
    expect(rollDamage.mock.calls[0][3]).toEqual({ inApp: true });
  });
});
