// A failed save in the cast result names the condition it gave (#1934).
import { signal } from '@angular/core';
import { TestBed } from '@angular/core/testing';
import { MAT_DIALOG_DATA, MatDialogRef } from '@angular/material/dialog';
import { create } from '@bufbuild/protobuf';

import { DiceMode, DicePreference } from '../../../../../gen/meurpg/campaigns/v1/campaigns_pb';
import {
  CombatantKind,
  SaveOutcome,
  SpellCastSchema,
  SpellTargetsSchema,
  TargetInReachSchema,
} from '../../../../../gen/meurpg/play/v1/combat_pb';
import { LastingEffectOutcome } from '../../../../../gen/meurpg/play/v1/lasting_effects_pb';
import { ActionEconomy, SpellDetailsSchema } from '../../../../../gen/meurpg/rules/v1/rules_pb';
import { CombatClient } from '../../../../core/combat/combat-client';
import { fakeCombatClient } from '../../../../core/combat/combat-client-testing';
import { combatant, encounter } from '../../../../core/combat/combat-testing';
import { SpellCatalog } from '../../../../core/combat/spell-catalog';
import { nextTurn, settle } from '../../../../../test-settle';
import { CastSheet, type CastSheetData } from './cast-sheet';

const plain = (t: string | null | undefined) => (t ?? '').replace(/\s+/g, ' ').trim();
const SPELL = 'spell:hold-person';

interface Target {
  readonly before?: readonly string[];
  readonly after?: readonly string[];
  readonly effects?: readonly object[];
}

const failed = {
  save: { outcome: SaveOutcome.FAILED, dc: 13 },
  lastingEffect: LastingEffectOutcome.APPLIED,
};

/** The lines of the result of Imobilizar Pessoa on the goblin, cast by the master's NPC or by the player. */
async function cast(master: boolean, target: Target, result: object = failed) {
  const goblin = (conditionNamesPt: readonly string[], effects: readonly object[] = []) => [
    combatant({ id: 'p', label: 'Pensantus', kind: CombatantKind.PLAYER }),
    combatant({ id: 'g', label: 'Goblin', conditionNamesPt, effects } as never),
  ];
  const fight = (c: ReturnType<typeof goblin>) =>
    encounter({ combatants: c, currentCombatantId: 'p' });
  const data = {
    campaignId: 'c',
    encounterId: 'enc',
    casterId: 'p',
    npcName: master ? 'Mago' : undefined,
    master,
    round: 1,
    spellKey: SPELL,
    name: 'Imobilizar Pessoa',
    level: 0,
    concentration: false,
    cantripDice: '',
    economy: ActionEconomy.ACTION,
    slots: [],
    usage: [],
    pact: null,
    targets: create(SpellTargetsSchema, {
      spellKey: SPELL,
      maxTargets: 1,
      targets: [create(TargetInReachSchema, { combatantId: 'g', label: 'Goblin' })],
    }),
    shieldFree: null,
    shieldName: '',
    attackBonus: 0,
    diceMode: DiceMode.APP,
    preference: DicePreference.APP,
    state: { encounter: signal(fight(goblin(target.before ?? []))), apply: vi.fn() },
  } as unknown as CastSheetData;
  const castSpell = vi.fn().mockResolvedValue({
    encounter: fight(goblin(target.after ?? [], target.effects)),
    cast: create(SpellCastSchema, {
      spellKey: SPELL,
      targets: [{ combatantId: 'g', ...result }],
    } as never),
  });
  TestBed.configureTestingModule({
    providers: [
      { provide: CombatClient, useValue: fakeCombatClient({ castSpell }) },
      {
        provide: SpellCatalog,
        useValue: { details: vi.fn().mockResolvedValue(create(SpellDetailsSchema, {})) },
      },
      { provide: MAT_DIALOG_DATA, useValue: data },
      { provide: MatDialogRef, useValue: { close: vi.fn() } },
    ],
  });
  const fixture = TestBed.createComponent(CastSheet);
  await settle(fixture);
  const el = fixture.nativeElement as HTMLElement;
  el.querySelector<HTMLInputElement>('app-cast-targets input')?.click();
  await settle(fixture);
  Array.from(el.querySelectorAll('button'))
    .find((b) => plain(b.textContent).includes('Conjurar Imobilizar Pessoa'))!
    .click();
  await nextTurn();
  await settle(fixture);
  return Array.from(el.querySelectorAll('.tg__line'))
    .map((l) => plain(l.textContent))
    .filter((l) => l.startsWith('Condi'));
}

const effect = (sourceKey: string, casterId: string, name: string) => ({
  sourceKey,
  casterId,
  conditionNamesPt: [name],
});

describe('CastSheet: the condition a failed save gave (#1934)', () => {
  it('names to the master what the effect of this spell and caster gives', async () => {
    const lines = await cast(true, {
      after: ['Caído', 'Paralisado'],
      effects: [effect('effect:prone', '', 'Caído'), effect(SPELL, 'p', 'Paralisado')],
    });
    expect(lines).toEqual(['Condição Paralisado.']);
  });

  it('names to the player who casts only what the target did not have before', async () => {
    const lines = await cast(false, { before: ['Caído'], after: ['Caído', 'Paralisado'] });
    expect(lines).toEqual(['Condição Paralisado.']);
  });

  it('names none for a failure with no condition', async () => {
    expect(await cast(true, { effects: [] })).toEqual([]);
  });

  it('names none the player cannot read', async () => {
    expect(await cast(false, { before: ['Caído'], after: ['Caído'] })).toEqual([]);
  });

  it('names none for a save that passed', async () => {
    const lines = await cast(
      false,
      { after: ['Paralisado'] },
      { save: { outcome: SaveOutcome.SAVED, dc: 13 } },
    );
    expect(lines).toEqual([]);
  });
});
