import { mkdirSync } from 'node:fs';
import { join } from 'node:path';
import type { Locator, Page } from '@playwright/test';

import { WIDTHS, viewportOf } from './recharge-support';

// The screenshots of the bard's control of Palavras de Interrupção (#1524), before (the stack of main) and after (the branch).
// Nothing is written unless `E2E_SHOTS_DIR` names a folder; the driver (cutting-words-shots.spec.ts) is registered only when
// `E2E_SHOTS_PHASE` is also `antes` or `depois`, so a CI run never sees it.

export const shotsDir = process.env.E2E_SHOTS_DIR;
const phaseEnv = process.env.E2E_SHOTS_PHASE;
export const shotsPhase: 'antes' | 'depois' | undefined = phaseEnv === 'antes' || phaseEnv === 'depois' ? phaseEnv : undefined;

/** Whether the shots are asked for: a folder and a phase. */
export const shotsAsked = !!shotsDir && !!shotsPhase;

export { WIDTHS as SHOT_WIDTHS, viewportOf as shotViewport };

/** Saves the viewport as `1524-<screen>-<antes|depois>-<width>-<claro|escuro>.png`, scrolled to `at` first (or the top). */
export async function shootCutting(page: Page, screen: string, width: number, scheme: 'light' | 'dark', at?: Locator): Promise<void> {
  if (!shotsDir || !shotsPhase) {
    return;
  }
  mkdirSync(shotsDir, { recursive: true });
  if (at) {
    await at.evaluate((el) => {
      el.style.scrollMarginTop = '140px';
      el.scrollIntoView({ block: el.getBoundingClientRect().height < innerHeight * 0.8 ? 'center' : 'start' });
    });
  } else {
    await page.evaluate(() => window.scrollTo(0, 0));
  }
  await page.screenshot({ path: join(shotsDir, `1524-${screen}-${shotsPhase}-${width}-${scheme === 'light' ? 'claro' : 'escuro'}.png`) });
}

/** Saves the viewport as it is (no scrolling): what the person sees the moment a panel has opened. */
export async function shootCuttingAsIs(page: Page, screen: string, width: number | string, scheme: 'light' | 'dark'): Promise<void> {
  if (!shotsDir || !shotsPhase) {
    return;
  }
  mkdirSync(shotsDir, { recursive: true });
  await page.screenshot({ path: join(shotsDir, `1524-${screen}-${shotsPhase}-${width}-${scheme === 'light' ? 'claro' : 'escuro'}.png`) });
}
