// A cast the app does not apply shows the spell's own text in its result, folded (#1568).
import { signal } from '@angular/core';
import { TestBed } from '@angular/core/testing';
import { MAT_DIALOG_DATA, MatDialogRef } from '@angular/material/dialog';
import { create } from '@bufbuild/protobuf';

import { DiceMode, DicePreference } from '../../../../../gen/meurpg/campaigns/v1/campaigns_pb';
import {
  CombatantKind,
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
const TEXT = 'You create a sound or an image.';

async function cast(npc: boolean, result: object, failFirstRead = false, spell: object = {}) {
  const details = create(SpellDetailsSchema, { description: [TEXT], ...spell } as never);
  // The sheet reads the spell when it opens; the fold asks again when it is opened.
  const read = vi.fn().mockResolvedValue(details);
  const combatants = [
    combatant({ id: 'p', label: 'Pensantus', kind: CombatantKind.PLAYER }),
    combatant({ id: 'g', label: 'Goblin' }),
  ];
  const data = {
    campaignId: 'c',
    encounterId: 'enc',
    casterId: 'p',
    npcName: npc ? 'Mago' : undefined,
    master: npc,
    round: 1,
    spellKey: 'spell:minor-illusion',
    name: 'Ilusão Menor',
    level: 0,
    concentration: false,
    cantripDice: '',
    economy: ActionEconomy.ACTION,
    slots: [],
    usage: [],
    pact: null,
    targets: create(SpellTargetsSchema, {
      spellKey: 'spell:minor-illusion',
      maxTargets: 1,
      targets: [create(TargetInReachSchema, { combatantId: 'g', label: 'Goblin' })],
    }),
    shieldFree: null,
    shieldName: '',
    attackBonus: 0,
    diceMode: DiceMode.APP,
    preference: DicePreference.APP,
    state: {
      encounter: signal(encounter({ combatants, currentCombatantId: 'p' })),
      apply: vi.fn(),
    },
  } as unknown as CastSheetData;
  const castSpell = vi.fn().mockResolvedValue({
    encounter: encounter({ combatants, currentCombatantId: 'p' }),
    cast: create(SpellCastSchema, { spellKey: 'spell:minor-illusion', ...result } as never),
  });
  TestBed.configureTestingModule({
    providers: [
      { provide: CombatClient, useValue: fakeCombatClient({ castSpell }) },
      { provide: SpellCatalog, useValue: { details: read } },
      { provide: MAT_DIALOG_DATA, useValue: data },
      { provide: MatDialogRef, useValue: { close: vi.fn() } },
    ],
  });
  const fixture = TestBed.createComponent(CastSheet);
  await settle(fixture);
  const el = fixture.nativeElement as HTMLElement;
  const button = (words: string) =>
    Array.from(el.querySelectorAll('button')).find((b) => plain(b.textContent).includes(words));
  const press = async (words: string) => {
    button(words)!.click();
    await nextTurn();
    await settle(fixture);
  };
  el.querySelector<HTMLInputElement>('app-cast-targets input')?.click();
  await settle(fixture);
  await press('Conjurar Ilusão Menor');
  if (failFirstRead) {
    read.mockResolvedValueOnce(null);
  }
  return { el, button, press, read, text: () => plain(el.textContent) };
}

describe('CastSheet: the text of a spell the app does not apply', () => {
  it.each([
    ['a player', false],
    ['the master', true],
  ])('folds it in the result for %s, read when opened', async (_, npc) => {
    const s = await cast(npc, { targets: [{ combatantId: 'g' }] });
    const fold = s.button('Texto do SRD')!;
    expect(fold.getAttribute('aria-expanded')).toBe('false');
    expect(s.text()).not.toContain(TEXT);
    const before = s.read.mock.calls.length;
    await s.press('Texto do SRD');
    expect(fold.getAttribute('aria-expanded')).toBe('true');
    expect(s.read.mock.calls.length).toBe(before + 1);
    expect(s.text()).toContain(TEXT);
  });

  it('shows it for a target the spell did nothing to', async () => {
    const s = await cast(false, {
      targets: [{ combatantId: 'g', lastingEffect: LastingEffectOutcome.NO_EFFECT }],
    });
    expect(s.button('Texto do SRD')).toBeDefined();
  });

  it('keeps the fold out of the region that is read aloud with the result', async () => {
    const s = await cast(false, { targets: [{ combatantId: 'g' }] });
    const fold = s.el.querySelector('app-spell-text')!;
    expect(fold).not.toBeNull();
    expect(fold.closest('[aria-live]')).toBeNull();
    expect(s.el.querySelector('app-cast-result [role="status"]')).not.toBeNull();
  });

  it('shows it for a cast with no target at all (Portal)', async () => {
    const s = await cast(false, { targets: [] });
    expect(s.button('Texto do SRD')).toBeDefined();
  });

  it('shows it for a saving-throw spell whose target the app did nothing to', async () => {
    const s = await cast(false, { targets: [{ combatantId: 'g' }] }, false, {
      save: { ability: 1 },
    });
    expect(s.button('Texto do SRD')).toBeDefined();
  });

  it('says a read that failed, and reads again on "Tentar de novo"', async () => {
    const s = await cast(false, { targets: [{ combatantId: 'g' }] }, true);
    await s.press('Texto do SRD');
    expect(s.text()).toContain('Não deu para carregar a descrição.');
    await s.press('Tentar de novo');
    expect(s.text()).toContain(TEXT);
  });

  it.each([
    ['a lasting effect taking hold', { lastingEffect: LastingEffectOutcome.APPLIED }],
    ['a damage', { pendingDamageId: 'd1' }],
    ['a saving throw', { save: { dc: 13 } }],
  ])('has no fold for a cast with %s', async (_, over) => {
    const s = await cast(false, { targets: [{ combatantId: 'g', ...over }] });
    expect(s.button('Texto do SRD')).toBeUndefined();
  });

  it.each([
    ['failed', { failed: true, targets: [] }],
    ['laid a zone', { zoneLaid: true, targets: [] }],
  ])('has no fold for a cast that %s', async (_, result) => {
    const s = await cast(false, result);
    expect(s.button('Texto do SRD')).toBeUndefined();
  });
});
