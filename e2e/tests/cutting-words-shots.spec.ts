import { expect } from '@playwright/test';
import { test } from './diagnostics';

import { adjustVitalsRPC, combatRPC, passTurnsToAndWait } from './combat-support';
import { openOrderRow } from './combat-layout';
import { bardTable, cuttingBardDies, passWindow, setCuttingWords, type BardTable } from './cutting-words-support';
import { SHOT_WIDTHS, shootCutting, shootCuttingAsIs, shotViewport, shotsAsked, shotsPhase } from './cutting-words-shots-support';
import { openSessionPage } from './live-session-support';
import { openActionTab } from './support';

// The screenshots of #1524 (a screenshot driver, not a test of the app): the bard's row, the settings sheet, the master's "Mais" menu,
// the window of Cutting Words and the editor's subsection, at 390, 768 and 1280 in both themes. `E2E_SHOTS_PHASE=antes` runs on the
// stack of main, through steps that exist there (no settings button, no master group, the window of an enemy's roll); `depois` runs on
// the branch (the sheet, the group, the window of an ally's roll). Registered only with `E2E_SHOTS_DIR` and `E2E_SHOTS_PHASE`.

type Scheme = 'light' | 'dark';

/** The settings sheet from the row (only where the control exists). */
async function shootSheet(t: BardTable, width: number, scheme: Scheme): Promise<void> {
  await t.p.getByRole('button', { name: 'Ajustes de Palavras de Interrupção' }).click();
  const sheet = t.p.getByRole('dialog', { name: 'Palavras de Interrupção' });
  await expect(sheet).toBeVisible();
  await shootCuttingAsIs(t.p, 'ajustes-aberto', width, scheme);
  await shootCutting(t.p, 'ajustes', width, scheme, sheet);
  await sheet.getByRole('button', { name: 'Fechar' }).first().click();
  await expect(sheet).toHaveCount(0);
}

/** The settings panel on a short desktop screen (1280x560), under the row with its body scrolling; the viewport goes back after. */
async function shootShortSheet(t: BardTable, width: number, scheme: Scheme): Promise<void> {
  await t.p.setViewportSize({ width, height: 560 });
  await t.p.getByRole('button', { name: 'Ajustes de Palavras de Interrupção' }).click();
  const sheet = t.p.getByRole('dialog', { name: 'Palavras de Interrupção' });
  await expect(sheet).toBeVisible();
  await shootCuttingAsIs(t.p, 'ajustes-aberto', `${width}x560`, scheme);
  await sheet.getByRole('button', { name: 'Fechar' }).first().click();
  await expect(sheet).toHaveCount(0);
  await t.p.setViewportSize(shotViewport(width));
}

/** The master's row of Brisa with its "Mais" menu open. */
async function shootMasterMenu(t: BardTable, width: number, scheme: Scheme): Promise<void> {
  await openSessionPage(t.m, t.campaignId);
  await openOrderRow(t.m, 'Brisa');
  await t.m.getByRole('button', { name: 'Mais ações para Brisa' }).click();
  await expect(t.m.getByRole('menu')).toBeVisible();
  await shootCutting(t.m, 'menu-do-mestre', width, scheme);
  await t.m.keyboard.press('Escape');
}

/** The window of Cutting Words: an ally's roll on the branch (the switch on), an enemy's on main (which opens none for an ally). */
async function shootWindow(t: BardTable, width: number, scheme: Scheme): Promise<void> {
  if (shotsPhase === 'depois') {
    await setCuttingWords(t, { allies: true });
    await t.attack();
    await shootAndRelease(t, 'janela', width, scheme);
    await t.attack('Goblin 2', 'Brisa');
    await shootAndRelease(t, 'janela-inimigo', width, scheme);
  } else {
    await t.attack('Goblin 2', 'Brisa');
    await shootAndRelease(t, 'janela', width, scheme);
  }
}

/** Shoots the open window of Cutting Words and lets the roll pass. */
async function shootAndRelease(t: BardTable, screen: string, width: number, scheme: Scheme): Promise<void> {
  const window = t.p.getByRole('alertdialog');
  await expect(window).toBeVisible();
  await shootCutting(t.p, screen, width, scheme);
  await passWindow(t.p, window);
}

/** The editor's subsection "Palavras de Interrupção", opened by the master (the sheet is locked once the campaign plays). */
async function shootEditor(t: BardTable, width: number, scheme: Scheme): Promise<void> {
  await t.m.goto(`/campaigns/${t.campaignId}/characters/${t.table.characterId}/edit`);
  const subsection = t.m.getByRole('heading', { level: 3, name: 'Palavras de Interrupção' });
  await expect(subsection).toBeVisible();
  await shootCutting(t.m, 'editor', width, scheme, subsection);
}

/** The bard's row in each state that says no window opens now (0 PV, reaction used, no uses, dead), shot in place of the row. */
async function shootUnavailable(t: BardTable, width: number, scheme: Scheme): Promise<void> {
  const row = t.p.locator('app-cutting-words-row:has(app-action-row)');
  await adjustVitalsRPC(t.m, t.campaignId, t.table.characterId, { hitPointsCurrent: 0 });
  await expect(row).toContainText('está a 0 PV: nenhuma janela abre agora.');
  await shootCutting(t.p, 'linha-0-pv', width, scheme, row);
  await adjustVitalsRPC(t.m, t.campaignId, t.table.characterId, { hitPointsCurrent: 20 });
  await expect(row).not.toContainText('está a 0 PV');
  // The reaction is spent on a window (an enemy's roll against her), "Usar" rolls the die and the window says it was used.
  await t.attack('Goblin 2', 'Brisa');
  const window = t.p.getByRole('alertdialog');
  await expect(window).toBeVisible();
  await window.locator('.pair__btn').first().click();
  await expect(window).toContainText('Reação usada');
  await window.getByRole('button', { name: 'Fechar' }).click();
  await expect(window).toHaveCount(0);
  // The roll of the die shows in its own dialog: it closes before the row is shot.
  const dice = t.p.locator('app-roll-overlay');
  await dice.getByRole('button', { name: 'Fechar' }).click();
  await expect(dice.locator('.result')).toBeHidden();
  await expect(row).toContainText('Reação usada: nenhuma janela abre até a sua próxima vez.');
  await shootCutting(t.p, 'linha-reacao-usada', width, scheme, row);
  await adjustVitalsRPC(t.m, t.campaignId, t.table.characterId, { resourcesUsed: [{ key: 'bardic_inspiration', used: 3 }] });
  await expect(row).toContainText('Sem usos de Inspiração de Bardo: nenhuma janela abre até um descanso.');
  await shootCutting(t.p, 'linha-sem-usos', width, scheme, row);
  await cuttingBardDies(t);
  await expect(row).toContainText('Brisa morreu: os ajustes não mudam.');
  await shootCutting(t.p, 'linha-morto', width, scheme, row);
}

async function shoots(t: BardTable, width: number, scheme: Scheme): Promise<void> {
  const view = shotViewport(width);
  await t.m.setViewportSize(view);
  await t.p.setViewportSize(view);
  await expect(t.p.getByText('Sua reação: Disponível.').first()).toBeVisible();
  await shootCutting(t.p, 'linha-fora-da-vez', width, scheme);
  if (shotsPhase === 'depois') {
    await shootSheet(t, width, scheme);
    if (width === 1280) {
      await shootShortSheet(t, width, scheme);
    }
  }
  await shootMasterMenu(t, width, scheme);
  await shootWindow(t, width, scheme);
  await shootEditor(t, width, scheme);
  await passTurnsToAndWait(t.m, t.campaignId, 'Brisa', t.p);
  const tab = await openActionTab(t.p, 'Bardo');
  await shootCutting(t.p, 'linha-na-vez', width, scheme, tab);
  await combatRPC(t.m, 'EndTurn', { campaignId: t.campaignId, encounterId: t.encounterId, expectedCombatantId: t.id('Brisa'), discardPendingDamage: true });
  if (shotsPhase === 'depois' && width !== 768) {
    await shootUnavailable(t, width, scheme);
  }
}

if (shotsAsked) {
  for (const [scheme, theme] of [
    ['light', 'claro'],
    ['dark', 'escuro'],
  ] as const) {
    for (const width of SHOT_WIDTHS) {
      test(`telas de Palavras de Interrupção (${shotsPhase}), tema ${theme}, em ${width}`, { tag: ['@shots'] }, async ({ browser }) => {
        test.setTimeout(300_000);
        const t = await bardTable(browser, { colorScheme: scheme, masterWidth: width, playerWidth: width, deviceScaleFactor: 2 }, shotsPhase === 'depois');
        try {
          await shoots(t, width, scheme);
        } finally {
          await t.done();
        }
      });
    }
  }
}
