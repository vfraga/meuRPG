import { mkdirSync } from 'node:fs';
import { join } from 'node:path';
import type { Locator, Page } from '@playwright/test';

import { type CharacterBuild } from './support';
import { nael, naelSheet } from './rests-support';
import { shotScale, viewportOf, WIDTHS } from './sunlight-support';

// What casting-targets-screens.spec.ts shares: the screenshots of the screens of who a spell may name and roll for (#1210, #1103,
// #1475), the switch that lets the same spec run against the stack before the change, and the sorcerer with Distant Spell.

/** The folder the screenshots go to when `E2E_SHOTS_DIR` names one; otherwise nothing is written. */
const shotsDir = process.env.E2E_SHOTS_DIR;

/** True when the spec runs against the stack from before the change: the assertions on the new elements are skipped, the shots are not. */
export const BEFORE = process.env.E2E_BEFORE === '1';

/** The device scale of a context that takes screenshots. */
export const targetsShotScale = shotScale;

/** The widths a screen is driven at: the three of the shots when they are asked for, else one phone. */
export const targetsWidths: readonly number[] = shotsDir ? WIDTHS : [390];

/** The schemes a screen is driven in: both for the shots, else light only. */
export const targetsSchemes: readonly ('light' | 'dark')[] = shotsDir ? ['light', 'dark'] : ['light'];

/** Runs `check` (assertions on what the change adds) unless the run is against the stack from before it. */
export async function whenNew(check: () => Promise<void>): Promise<void> {
  if (!BEFORE) {
    await check();
  }
}

/** Sizes the page to `width` (a phone, a tablet, a laptop) before a screen is driven there. */
export async function sizeTo(page: Page, width: number): Promise<void> {
  await page.setViewportSize(viewportOf(width));
}

/** The first of the places that is on the page: the new element when there is one, else the part of the old sheet it replaces. */
async function firstThere(ats: Locator[]): Promise<Locator | null> {
  for (const at of ats) {
    if ((await at.count()) > 0) {
      return at.first();
    }
  }
  return null;
}

/**
 * Saves the viewport as `<issue>-<state>-<width>-<claro|escuro>.png` when `E2E_SHOTS_DIR` is set, scrolled to the first of `ats` that is there (the part of
 * the sheet that changed). The page is already at `width`: the sheet is opened there, so its container is the one of that width.
 */
export async function shootTargets(page: Page, issue: number, state: string, width: number, scheme: 'light' | 'dark', ...ats: Locator[]): Promise<void> {
  if (!shotsDir) {
    return;
  }
  mkdirSync(shotsDir, { recursive: true });
  const at = await firstThere(ats);
  if (at) {
    await at.evaluate((el) => {
      el.scrollIntoView({ block: el.getBoundingClientRect().height < innerHeight * 0.8 ? 'center' : 'start' });
    });
  }
  await page.evaluate(() => document.fonts.ready);
  await page.screenshot({ animations: 'disabled', path: join(shotsDir, `${issue}-${state}-${width}-${scheme === 'light' ? 'claro' : 'escuro'}.png`) });
}

/** Nael, a human Sorcerer 3 who knows Hold Person (a ranged spell with no attack roll, 60 ft) and Distant Spell: three points of sorcery. */
export const distantNael: CharacterBuild = nael;
export const distantNaelSheet = {
  ...naelSheet,
  knownSpellKeys: ['spell:burning-hands', 'spell:guiding-bolt', 'spell:magic-missile', 'spell:hold-person'],
  preparedSpellKeys: ['spell:burning-hands', 'spell:guiding-bolt', 'spell:magic-missile', 'spell:hold-person'],
  featureChoiceKeys: ['feature:dragon-ancestor-red---fire-damage', 'feature:metamagic-careful-spell', 'feature:metamagic-distant-spell'],
};

/** Nael as a Sorcerer 17, who has a 9th-level slot, and knows Gate (Portal): a spell that asks no creature (#1360). */
export const gateNael: CharacterBuild = { ...nael, level: 17 };
export const gateNaelSheet = {
  ...naelSheet,
  knownSpellKeys: ['spell:gate', 'spell:demiplane', ...naelSheet.knownSpellKeys],
  preparedSpellKeys: ['spell:gate', 'spell:demiplane', ...naelSheet.preparedSpellKeys],
};

/** Nael with Careful and Twinned Spell (his own choices) who knows Hold Person: a ranged spell with no attack roll, for the second target (#1475). */
export const twinnedNael: CharacterBuild = nael;
export const twinnedNaelSheet = {
  ...naelSheet,
  knownSpellKeys: [...naelSheet.knownSpellKeys, 'spell:hold-person'],
  preparedSpellKeys: [...naelSheet.preparedSpellKeys, 'spell:hold-person'],
};
