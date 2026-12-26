// The result of a cast lists the parts of a damage the app rolled, so the dice written add up to the total.
import { signal } from '@angular/core';
import { TestBed } from '@angular/core/testing';
import { create } from '@bufbuild/protobuf';
import { MAT_DIALOG_DATA, MatDialogRef } from '@angular/material/dialog';

import { DiceMode, DicePreference } from '../../../../../gen/meurpg/campaigns/v1/campaigns_pb';
import {
  CombatantState,
  type PendingDamage,
  PendingDamageSchema,
  PendingDamageStatus,
  SpellCastSchema,
} from '../../../../../gen/meurpg/play/v1/combat_pb';
import { ActionEconomy } from '../../../../../gen/meurpg/rules/v1/rules_pb';
import { castRows } from '../../../../core/combat/cast-flow';
import { CombatClient } from '../../../../core/combat/combat-client';
import { fakeCombatClient } from '../../../../core/combat/combat-client-testing';
import { NO_DAMAGE_ROLLS } from '../../../../core/combat/no-damage-testing';
import { combatant, encounter } from '../../../../core/combat/combat-testing';
import { SpellCatalog } from '../../../../core/combat/spell-catalog';
import { CastSheet, type CastSheetData } from './cast-sheet';

const part = (over: Record<string, unknown>) => ({
  counted: true,
  damageTypeKey: 'damage-type:fire',
  ...over,
});
const spellPart = part({
  partKey: 'weapon',
  labelPt: 'Raio Ardente',
  diceCount: 2,
  diceSides: 6,
  faces: [5, 4],
  sum: 9,
});
const tableDie = (labelPt = 'Foco Ardente') =>
  part({ partKey: 'cast-die:x', labelPt, diceCount: 1, diceSides: 8, faces: [7], sum: 7 });

function rolled(
  id: string,
  partRolls: unknown[],
  over: Record<string, unknown> = {},
): PendingDamage {
  return create(PendingDamageSchema, {
    id,
    targetId: 't',
    status: PendingDamageStatus.APPLIED,
    amount: 16,
    damageTypeKey: 'damage-type:fire',
    damageTypePt: 'fogo',
    roll: { diceCount: 2, diceSides: 6, faces: [5, 4], total: 16 },
    partRolls,
    ...over,
  } as never);
}

const rowsOf = (...pendings: PendingDamage[]) =>
  castRows(
    create(SpellCastSchema, {
      spellKey: 'spell:scorching-ray',
      targets: pendings.map((p) => ({ combatantId: 't', pendingDamageId: p.id })),
    }),
    new Map(pendings.map((p) => [p.id, p])),
    new Map([['t', { label: 'Goblin', state: CombatantState.UNSPECIFIED }]]),
  );
const linesOf = (...pendings: PendingDamage[]) => rowsOf(...pendings).map((r) => r.lines);
const summariesOf = (...pendings: PendingDamage[]) => rowsOf(...pendings).map((r) => r.summary);

describe('the dice of a cast result', () => {
  it('lists each part of a damage with a die of its own', () => {
    expect(linesOf(rolled('p1', [spellPart, tableDie()]))).toEqual([
      ['Raio Ardente 2d6 (5, 4) = 9', 'Foco Ardente 1d8 (7) = 7'],
    ]);
  });

  it('lists the parts of the hit that has them, and the formula of the other', () => {
    const plain = rolled('p2', [spellPart], {
      amount: 9,
      roll: { diceCount: 2, diceSides: 6, faces: [5, 4], total: 9 },
    });
    expect(linesOf(rolled('p1', [spellPart, tableDie()]), plain)).toEqual([
      ['Raio Ardente 2d6 (5, 4) = 9', 'Foco Ardente 1d8 (7) = 7'],
      ['2d6 (5, 4) = 9'],
    ]);
  });

  describe('a save spell on two targets, one roll for both', () => {
    const faces = { diceCount: 3, diceSides: 6, faces: [2, 2, 2] };
    const roll = { ...faces, total: 11 };
    const parts = [
      part({ partKey: 'weapon', labelPt: 'Mãos Flamejantes', ...faces, sum: 6 }),
      part({ ...tableDie(), faces: [5], sum: 5 }),
    ];
    const shared = { roll, castId: 'cast', damageTypeKey: 'damage-type:fire', amount: 11 };
    const listed = ['Mãos Flamejantes 3d6 (2, 2, 2) = 6', 'Foco Ardente 1d8 (5) = 5'];
    const sibling = (over: Record<string, unknown> = {}) =>
      rolled('p2', [], { ...shared, ...over });

    it('lists the parts on both', () => {
      expect(linesOf(rolled('p1', parts, shared), sibling())).toEqual([listed, listed]);
    });

    it('lists the roll, not the half, on the one that passed its save', () => {
      const half = sibling({ half: true, amount: 5 });
      expect(linesOf(rolled('p1', parts, shared), half)).toEqual([listed, listed]);
    });

    it.each([
      ['whose parts add up to another number', { roll: { ...faces, total: 12 } }],
      ['of another cast', { castId: 'other' }],
      ['with no cast, as a ray', { castId: '' }],
      ['of another damage type', { damageTypeKey: 'damage-type:cold' }],
    ])('keeps the formula of a damage %s', (_, over) => {
      expect(linesOf(rolled('p1', parts, shared), sibling(over))[1]).toHaveLength(1);
    });
  });

  it('keeps the formula of a damage with no other part', () => {
    const one = rolled('p1', [spellPart], {
      roll: { diceCount: 2, diceSides: 6, faces: [5, 4], total: 9 },
    });
    expect(linesOf(one)).toEqual([['2d6 (5, 4) = 9']]);
  });

  it('keeps the line of a typed roll', () => {
    const typed = rolled('p1', [spellPart, tableDie()], {
      roll: { diceCount: 2, diceSides: 6, total: 16, physical: true },
    });
    expect(linesOf(typed)[0]).toHaveLength(1);
    expect(linesOf(typed)[0][0]).not.toContain('Foco Ardente');
  });

  it('keeps the name the reader was given for a part', () => {
    expect(linesOf(rolled('p1', [spellPart, tableDie('Outra fonte')]))[0]).toContain(
      'Outra fonte 1d8 (7) = 7',
    );
  });

  describe('the big line of a sum', () => {
    const necrotic = (over: Record<string, unknown> = {}) =>
      part({ ...tableDie(), damageTypeKey: 'damage-type:necrotic', ...over });

    it('names no type when the parts that count have two', () => {
      expect(summariesOf(rolled('p1', [spellPart, necrotic()]))).toEqual(['16 de dano']);
    });

    it('keeps the type when every part has it', () => {
      expect(summariesOf(rolled('p1', [spellPart, tableDie()]))).toEqual(['16 de fogo']);
    });

    it('ignores a part of another type that does not count', () => {
      const out = necrotic({ counted: false });
      expect(summariesOf(rolled('p1', [spellPart, out]))).toEqual(['16 de fogo']);
    });

    it('names no type for a typed roll with two, and still says it waits for the master', () => {
      const typed = rolled('p1', [spellPart, necrotic()], {
        status: PendingDamageStatus.ROLLED,
        roll: { diceCount: 2, diceSides: 6, total: 16, physical: true },
      });
      expect(summariesOf(typed)).toEqual(['16 de dano. Esperando o mestre aplicar']);
    });

    it('holds for the other targets of an area spell', () => {
      const roll = { diceCount: 2, diceSides: 6, faces: [5, 4], total: 16 };
      const shared = { castId: 'cast', damageTypeKey: 'damage-type:fire', roll };
      const parts = [spellPart, necrotic()];
      expect(summariesOf(rolled('p1', parts, shared), rolled('p2', [], shared))).toEqual([
        '16 de dano',
        '16 de dano',
      ]);
    });
  });

  it('lists no line for the empty part of a spell with no damage, and names the one type', () => {
    const marked = rolled('p1', NO_DAMAGE_ROLLS, {
      amount: 3,
      damageTypeKey: '',
      damageTypePt: '',
      roll: { total: 3 },
    });
    expect(linesOf(marked)).toEqual([['Marca de Nanquim 1d8 (3) = 3']]);
    expect(summariesOf(marked)).toEqual(['3 de necrótico']);
  });

  it('draws the parts on the sheet after the roll', async () => {
    TestBed.resetTestingModule();
    const owed = {
      id: 'p1',
      targetId: 't',
      status: PendingDamageStatus.AWAITING_ROLL,
      diceCount: 2,
      diceSides: 6,
      bonus: 0,
      criticalMax: 0,
    };
    const rollDamage = vi.fn().mockResolvedValue({
      encounter: encounter({}),
      pending: rolled('p1', [spellPart, tableDie()]),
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
      preference: DicePreference.APP,
      state: {
        encounter: signal(encounter({ combatants: [combatant({ id: 't', label: 'Goblin' })] })),
        apply: vi.fn(),
      },
      resume: [owed],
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
    const el = fixture.nativeElement as HTMLElement;
    [...el.querySelectorAll('button')].find((b) => b.textContent!.includes('no app'))!.click();
    await settle();
    const text = el.querySelector('app-cast-result')!.textContent!;
    expect(text).toContain('Raio Ardente 2d6 (5, 4) = 9');
    expect(text).toContain('Foco Ardente 1d8 (7) = 7');
  });
});
