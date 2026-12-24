import { expect, type Browser, type Locator, type Page } from '@playwright/test';

import { sizeOf } from './a11y-support';
import { beginAttackCombatRPC, brisa, combatRPC, passTurnsToAndWait, tableForCombat, type Encounter } from './combat-support';
import { addEffectRPC } from './effects-support';
import { endOpenSessionRPC } from './live-session-support';
import { placeTokenRPC } from './maps-support';
import { sq20, thirdPlayer, type ThirdPlayer } from './trap-support';
import { newSignedInContext, openActionTab, pensantus, viaTargetList } from './support';

// The table of the screens of Reflexos (Mirror Image) and Arma Mágica (#971): Pensantus, the Capitão Goblin (a wizard's
// sheet) and two Goblins, begun through the API, with the duplicates put on by AddLastingEffect.

/** What Pensantus carries: a dagger, a quarterstaff the sheet marks as magical (so Arma Mágica refuses it) and the spells. */
export const spellSheet = {
  weaponKeys: ['equipment:dagger', 'equipment:quarterstaff'],
  weaponMarks: [{ weaponKey: 'equipment:quarterstaff', magical: true }],
  cantripKeys: ['spell:fire-bolt'],
  knownSpellKeys: ['spell:magic-weapon', 'spell:scorching-ray', 'spell:acid-arrow'],
  preparedSpellKeys: ['spell:magic-weapon', 'spell:scorching-ray', 'spell:acid-arrow'],
};

export interface SpellsLook {
  colorScheme: 'light' | 'dark';
  width: number;
  deviceScaleFactor?: number;
}

export interface SpellsTableOptions {
  /** The faces of the initiative, by label: the highest acts first. */
  faces: Record<string, number>;
  /** The squares, by label. */
  at: Record<string, [number, number]>;
  /** Brisa, a second player's character with no weapon. */
  brisa?: boolean;
  /** Who gets the duplicates of Reflexos, by label. */
  mirrored?: string;
}

export interface SpellsTable {
  m: Page;
  p: Page;
  campaignId: string;
  encounter: Encounter;
  /** The id of the combatant with this label. */
  id: (label: string) => string;
  done: () => Promise<void>;
}

/** Goblins out of the way, for the specs that only need the Capitão. */
export const goblinsAway: Record<string, [number, number]> = { 'Goblin 1': [16, 3], 'Goblin 2': [17, 3] };

export async function spellsTable(browser: Browser, name: string, look: SpellsLook, options: SpellsTableOptions): Promise<SpellsTable> {
  const context = { viewport: sizeOf(look.width), colorScheme: look.colorScheme, deviceScaleFactor: look.deviceScaleFactor };
  const master = await newSignedInContext(browser, 'Mestre Teste', context);
  const player = await newSignedInContext(browser, 'Jogador Teste', context);
  const m = await master.newPage();
  const p = await player.newPage();
  await m.goto('/');
  await p.goto('/');
  const table = await tableForCombat(m, p, `${name} ${Date.now()}`, true, true, { build: { ...pensantus, level: 9 }, sheet: spellSheet });
  let ally: ThirdPlayer | undefined;
  if (options.brisa) {
    ally = await thirdPlayer(
      browser,
      { m, p, table, campaignId: table.campaignId, done: async () => undefined },
      { ...brisa, level: 5 },
      { weaponKeys: [] },
      { colorScheme: look.colorScheme, width: look.width },
    );
    const spot = sq20(...options.at['Brisa']);
    await placeTokenRPC(m, table.campaignId, table.mapId, ally.characterId, spot.xBp, spot.yBp);
  }
  const encounter = await beginAttackCombatRPC(m, table, options.faces, options.at);
  const id = (label: string) => encounter.combatants.find((c) => c.label === label)!.id;
  if (options.mirrored) {
    await addEffectRPC(m, table.campaignId, encounter.id, 'spell:mirror-image', [id(options.mirrored)], {
      casterId: id(options.mirrored),
      duration: { kind: 'EFFECT_DURATION_KIND_ROUNDS', rounds: 10 },
      playerVisible: true,
    });
  }
  return {
    m,
    p,
    campaignId: table.campaignId,
    encounter,
    id,
    done: async () => {
      await endOpenSessionRPC(m, table.campaignId);
      await ally?.close();
      await master.close();
      await player.close();
    },
  };
}

/** Ends Pensantus's turn and passes the others', until it is his again on his screen. */
export async function nextTurnOfPensantus(t: SpellsTable): Promise<void> {
  await combatRPC(t.m, 'EndTurn', {
    campaignId: t.campaignId,
    encounterId: t.encounter.id,
    expectedCombatantId: t.id('Pensantus'),
    discardPendingDamage: true,
  });
  await passTurnsToAndWait(t.m, t.campaignId, 'Pensantus', t.p);
  await expect(t.p.getByRole('heading', { name: 'Sua vez, Pensantus' })).toBeVisible();
}

/** Opens the attack sheet of the dagger on its list of targets. */
export async function openDaggerSheet(p: Page): Promise<Locator> {
  await p.getByRole('button', { name: /^Atacar com Adaga/ }).first().click();
  const sheet = p.locator('app-attack-sheet');
  await viaTargetList(p, sheet);
  await expect(sheet.locator('label.target', { hasText: 'Capitão Goblin' })).toBeVisible();
  return sheet;
}

/** Opens the cast sheet of a spell from the "Magias" tab. */
export async function openCombatCast(p: Page, spell: string): Promise<Locator> {
  await openActionTab(p, 'Magias');
  await p.getByRole('button', { name: `Conjurar ${spell}` }).click();
  const sheet = p.locator('app-cast-sheet');
  await viaTargetList(p, sheet);
  await expect(sheet).toBeVisible();
  return sheet;
}

/** The field of the duplicates' d20 of an open screen. */
export function duplicateField(screen: Locator): Locator {
  return screen.getByRole('textbox', { name: 'd20 dos reflexos' });
}
