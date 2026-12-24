import { expect, type Browser, type Locator, type Page } from '@playwright/test';

import {
  beginAttackCombatRPC,
  getEncounterRPC,
  tableForCombat,
  type Combatant,
  type CombatTable,
} from './combat-support';
import { salvia, salviaSheet } from './creatures-combat-support';
import { endOpenSessionRPC, openSessionPage } from './live-session-support';
import { movingTable, paintRPC, type MoveTable } from './move-support';
import { boxOf, callRPC, newSignedInContext } from './support';

// Setup for the specs of big creatures on the grid (RN-21, MR-034, #973): a
// combat on a 20 x 14 map with an ogre (a space of 2 x 2) on turn, and the
// gestures the master makes on his map.

/** A square of the map, as [column, row] from the top left. */
export type Cell = [number, number];

export interface SpaceTable {
  m: Page;
  p: Page;
  campaignId: string;
  table: CombatTable;
  done: () => Promise<void>;
}

/** Where the creatures stand: the ogre's square is its top left one. */
export const spaceSquares: Record<string, Cell> = {
  Ogro: [6, 2],
  'Capitão Goblin': [16, 8],
  'Goblin 1': [3, 11],
  'Goblin 2': [17, 11],
};

/** A corridor one square wide on column 13, from the top of the map to row 5. */
export const corridor: Cell[] = [0, 1, 2, 3, 4, 5].flatMap((row): Cell[] => [
  [12, row],
  [14, row],
]);

export interface SpaceTableOptions {
  walls?: Cell[];
  hidden?: string[];
  at?: Record<string, Cell>;
  viewport?: { width: number; height: number };
  colorScheme?: 'light' | 'dark';
}

/**
 * A running combat with an ogre on turn, so the master's arrows move it. Both
 * pages are signed in and neither is on the session yet.
 */
export async function spaceTable(
  browser: Browser,
  name: string,
  options: SpaceTableOptions = {},
): Promise<SpaceTable> {
  const context = {
    viewport: options.viewport ?? { width: 1280, height: 900 },
    colorScheme: options.colorScheme,
  };
  const master = await newSignedInContext(browser, 'Mestre Teste', context);
  const player = await newSignedInContext(browser, 'Jogador Teste', context);
  const m = await master.newPage();
  const p = await player.newPage();
  await m.goto('/');
  await p.goto('/');
  const table = await tableForCombat(m, p, `${name} ${Date.now()}`, true, true);
  if (options.walls) {
    await paintRPC(m, table, 'MAP_LAYER_WALL', 1, options.walls);
  }
  const faces = { Ogro: 20, 'Capitão Goblin': 12, 'Goblin 1': 8, 'Goblin 2': 5, Pensantus: 2 };
  await beginAttackCombatRPC(m, table, faces, { ...spaceSquares, ...options.at }, options.hidden, [
    'monster:ogre',
  ]);
  return {
    m,
    p,
    table,
    campaignId: table.campaignId,
    done: async () => {
      await endOpenSessionRPC(m, table.campaignId);
      await master.close();
      await player.close();
    },
  };
}

/** The combatant called `label`, as the server holds it now. */
export async function combatant(
  page: Page,
  campaignId: string,
  label: string,
): Promise<Combatant & { squeezed?: boolean }> {
  const encounter = await getEncounterRPC(page, campaignId);
  return encounter.combatants.find((c) => c.label === label)!;
}

export const battleMap = (page: Page): Locator =>
  page.getByRole('group', { name: /Mapa de batalha/ });
export const token = (page: Page, id: string): Locator =>
  page.locator(`.cm__surface [data-id="${id}"]`);
export const outline = (page: Page): Locator => page.locator('app-space-outline.space');
export const plate = (page: Page): Locator => page.locator('app-space-outline.plate');
export const badge = (page: Page): Locator => page.locator('app-space-layer .badge');
export const ghost = (page: Page): Locator => page.locator('app-space-layer .ghost');
/** What the master's map says of a space, in its status region. */
export const spaceStatus = (page: Page): Locator =>
  page.locator('app-map-lines .mr-live[role="status"] [data-space-line] p');
/** The server's refusal of a drop, under the master's map. */
export const spaceAlert = (page: Page): Locator =>
  page.locator('app-map-lines [data-space-line][role="alert"] p');
/** The legend's entry of a squeezed creature. */
export const squeezedLegend = (page: Page): Locator =>
  page.locator('app-map-layers-legend li').filter({ hasText: 'Espremido' });

/**
 * The master's session page with his map in reach: below 1024px, the tab "Mapa". On a phone the map there is a cropped
 * preview that takes no drag, and its "Ver mapa" is a read-only page.
 */
export async function openMasterMap(page: Page, campaignId: string, width = 1280): Promise<void> {
  await openSessionPage(page, campaignId);
  if (width < 1024) {
    await page.getByRole('tab', { name: /^Mapa/ }).click();
  }
  await expect(battleMap(page)).toBeVisible();
}

/** The middle of a square of the map, on the screen. */
async function pointOf(page: Page, [col, row]: Cell): Promise<{ x: number; y: number }> {
  const box = await boxOf(battleMap(page));
  return { x: box.x + ((col + 0.5) * box.width) / 20, y: box.y + ((row + 0.5) * box.height) / 14 };
}

/** Takes a token by its top left square and holds it over `to`, which is then where its top left square goes. */
export async function holdOver(page: Page, from: Cell, to: Cell): Promise<void> {
  await battleMap(page).scrollIntoViewIfNeeded();
  const start = await pointOf(page, from);
  await page.mouse.move(start.x, start.y);
  await page.mouse.down();
  const end = await pointOf(page, to);
  await page.mouse.move(end.x, end.y, { steps: 8 });
}

/** The outline covers the block of `side` squares whose top left one is `at`. */
export async function expectOutlineAt(page: Page, at: Cell, side: number): Promise<void> {
  await expect
    .poll(async () => {
      const map = await boxOf(battleMap(page));
      const drawn = await boxOf(outline(page).locator('path.line.solid, path.line.dashed').first());
      const squares = (px: number, span: number, count: number) => Math.round((px / span) * count);
      return [
        squares(drawn.x - map.x, map.width, 20),
        squares(drawn.y - map.y, map.height, 14),
        squares(drawn.width, map.width, 20),
        squares(drawn.height, map.height, 14),
      ];
    })
    .toEqual([...at, side, side]);
}

/** A corridor one square wide on row 7, from column 8 to 12. */
export const passage: Cell[] = [8, 9, 10, 11, 12].flatMap((col): Cell[] => [
  [col, 6],
  [col, 8],
]);

/** Sálvia as a war horse (a space of 2 x 2) on turn, on the open "Mover" page. */
export async function moverAsHorse(
  browser: Browser,
  name: string,
  options: {
    hidden?: string[];
    walls?: Cell[];
    viewport?: { width: number; height: number };
    colorScheme?: 'light' | 'dark';
  } = {},
): Promise<MoveTable> {
  const t = await movingTable(
    browser,
    name,
    { Sálvia: 20, 'Capitão Goblin': 10, 'Goblin 1': 8, 'Goblin 2': 4 },
    {
      at: { 'Capitão Goblin': [16, 2], 'Goblin 1': [6, 11], 'Goblin 2': [16, 11] },
      hidden: options.hidden,
      viewport: options.viewport,
      colorScheme: options.colorScheme,
      character: { build: salvia, sheet: salviaSheet },
      paint: async (m, table) => {
        if (options.walls) {
          await paintRPC(m, table, 'MAP_LAYER_WALL', 1, options.walls);
        }
        const res = await callRPC(m, 'meurpg.play.v1.PlayService/AssumeWildShape', {
          campaignId: table.campaignId,
          characterId: table.characterId,
          beastKey: 'monster:warhorse',
          idempotencyKey: crypto.randomUUID(),
        });
        expect(res.ok(), await res.text()).toBeTruthy();
      },
    },
  );
  await openSessionPage(t.p, t.campaignId);
  await t.p.getByRole('button', { name: 'Mover', exact: true }).click();
  await expect(t.p.getByRole('heading', { name: 'Mover Sálvia' })).toBeVisible();
  return t;
}
