import { expect, type Locator, type Page } from '@playwright/test';
import { test } from './diagnostics';

import { passTurnsToAndWait } from './combat-support';
import { bardTable } from './cutting-words-support';
import { viewportOf } from './recharge-support';

// The geometry of the bard's row and its settings panel (#1524, board cw-01, cw-03, cw-09): the sentence of the row sits on a line beside
// the tune button, and from 768 px the panel opens under the whole row, with the row and the whole panel in the viewport. jsdom has no
// layout, so this is the check of both.

interface Box {
  x: number;
  y: number;
  width: number;
  height: number;
}

async function boxOf(locator: Locator): Promise<Box> {
  const box = await locator.boundingBox();
  expect(box, 'the element has a box').not.toBeNull();
  return box!;
}

/** The visible row of the bard's Palavras de Interrupção (three copies exist, one shows). */
function rowOf(page: Page): Locator {
  return page.locator('app-cutting-words-row:has(app-action-row)');
}

async function showRow(page: Page, width: number, height?: number): Promise<Locator> {
  await page.setViewportSize(height ? { width, height } : viewportOf(width));
  await expect(page.getByText('Sua reação: Disponível.').first()).toBeVisible();
  return rowOf(page);
}

for (const width of [390, 768, 1280]) {
  test(`a frase da linha fica ao lado do botão de ajustes, em ${width}`, { tag: ['@PM-04'] }, async ({ browser }) => {
    test.setTimeout(240_000);
    const t = await bardTable(browser);
    try {
      const row = await showRow(t.p, width);
      const sentence = row.getByTestId('row-sentence').locator('span');
      await expect(sentence).toHaveText('Pergunta só em ataques');
      await sentence.scrollIntoViewIfNeeded();
      const line = await boxOf(sentence);
      const gear = await boxOf(row.getByRole('button', { name: 'Ajustes de Palavras de Interrupção' }));
      const centre = line.y + line.height / 2;
      expect(centre, 'the sentence line is not above the button').toBeGreaterThanOrEqual(gear.y);
      expect(centre, 'the sentence line is not below the button').toBeLessThanOrEqual(gear.y + gear.height);
    } finally {
      await t.done();
    }
  });
}

for (const width of [768, 1280]) {
  test(`o painel de ajustes abre sob a linha toda, com a linha e o painel inteiros na tela, em ${width}`, { tag: ['@PM-04'] }, async ({ browser }) => {
    test.setTimeout(240_000);
    const t = await bardTable(browser);
    try {
      const row = await showRow(t.p, width);
      await t.p.getByRole('button', { name: 'Ajustes de Palavras de Interrupção' }).click();
      const panel = t.p.getByRole('dialog', { name: 'Palavras de Interrupção' });
      await expect(panel).toBeVisible();
      const view = viewportOf(width);
      const rowBox = await boxOf(row);
      const panelBox = await boxOf(panel);
      expect(panelBox.y, 'the panel starts at or under the row bottom').toBeGreaterThanOrEqual(rowBox.y + rowBox.height);
      expect(rowBox.y, 'the row is in view').toBeGreaterThanOrEqual(0);
      expect(Math.abs(panelBox.x - rowBox.x), "the panel's left edge is the row's").toBeLessThanOrEqual(1);
      expect(
        Math.abs(panelBox.x + panelBox.width - (rowBox.x + rowBox.width)),
        "the panel's right edge is the row's",
      ).toBeLessThanOrEqual(1);
      // Every option of the list is whole inside the panel and the viewport, with no inner scroll at this size.
      const options = panel.getByRole('radio');
      await expect(options).toHaveCount(3);
      for (let i = 0; i < 3; i++) {
        const label = options.nth(i).locator('xpath=ancestor::label');
        const box = await boxOf(label);
        expect(box.y, `option ${i + 1} starts inside the panel`).toBeGreaterThanOrEqual(panelBox.y);
        expect(box.y + box.height, `option ${i + 1} ends inside the panel`).toBeLessThanOrEqual(panelBox.y + panelBox.height);
        expect(box.y + box.height, `option ${i + 1} ends inside the viewport`).toBeLessThanOrEqual(view.height);
        await expect(label, `option ${i + 1} is whole in view`).toBeInViewport({ ratio: 1 });
      }
      const list = panel.getByRole('radiogroup');
      expect(await list.evaluate((el) => el.scrollHeight - el.clientHeight), 'the list has no inner scroll').toBeLessThanOrEqual(0);
      expect(panelBox.y + panelBox.height, 'the whole panel is in view').toBeLessThanOrEqual(view.height);
      expect(panelBox.x + panelBox.width, 'the panel is within the width').toBeLessThanOrEqual(view.width);
      // The note and the status are never behind an inner scroll: the panel does not scroll as a whole.
      const clipped = await panel.evaluate((el) => el.scrollHeight - el.clientHeight);
      expect(clipped, 'the panel has nothing behind a scroll').toBeLessThanOrEqual(0);
      await expect(panel.getByText('Vale só para este combate.')).toBeInViewport({ ratio: 1 });
      await expect(panel.getByRole('status')).toBeAttached();
    } finally {
      await t.done();
    }
  });
}

const SIZES = [
  { width: 1280, height: 800 },
  { width: 1024, height: 768 },
];

for (const { width, height } of SIZES) {
  test(`fora da vez, a coluna de ações cola sob a barra do app, sem vão acima das abas, em ${width}`, { tag: ['@PM-04'] }, async ({ browser }) => {
    test.setTimeout(240_000);
    const t = await bardTable(browser);
    try {
      await showRow(t.p, width, height);
      // Off turn no bar sticks above the rail: scrolled down, it sticks under the app bar, with no empty room above its tabs.
      await t.p.evaluate(() => window.scrollTo(0, document.documentElement.scrollHeight));
      const rail = await boxOf(t.p.getByRole('complementary', { name: 'Ações' }));
      expect(rail.y, 'the rail starts under the app bar, not far below it').toBeLessThanOrEqual(96);
    } finally {
      await t.done();
    }
  });
}

test('na vez dela, a coluna de ações fica sob a barra da vez, sem se sobrepor a ela, em 1280', { tag: ['@PM-04'] }, async ({ browser }) => {
  test.setTimeout(240_000);
  const t = await bardTable(browser);
  try {
    await showRow(t.p, 1280);
    await passTurnsToAndWait(t.m, t.campaignId, 'Brisa', t.p);
    const bar = t.p.locator('app-turn-panel .banner');
    await expect(bar).toBeVisible();
    await t.p.evaluate(() => window.scrollTo(0, 300));
    const barBox = await boxOf(bar);
    const rail = await boxOf(t.p.getByRole('complementary', { name: 'Ações' }));
    expect(rail.y, 'the rail starts under the sticky turn bar, with no overlap').toBeGreaterThanOrEqual(barBox.y + barBox.height - 1);
  } finally {
    await t.done();
  }
});

test('em tela baixa, o painel de ajustes abre sob a linha, sem cobri-la, com o cabeçalho fixo e o resto rolando dentro, em 1280x560', { tag: ['@PM-04'] }, async ({ browser }) => {
  test.setTimeout(240_000);
  const t = await bardTable(browser);
  try {
    const row = await showRow(t.p, 1280, 560);
    await t.p.getByRole('button', { name: 'Ajustes de Palavras de Interrupção' }).click();
    const panel = t.p.getByRole('dialog', { name: 'Palavras de Interrupção' });
    await expect(panel).toBeVisible();
    const rowBox = await boxOf(row);
    const panelBox = await boxOf(panel);
    expect(panelBox.y, 'the panel starts at or under the row bottom, not over its sentence').toBeGreaterThanOrEqual(rowBox.y + rowBox.height);
    expect(rowBox.y, 'the row starts inside the viewport').toBeGreaterThanOrEqual(0);
    expect(rowBox.y + rowBox.height, 'the row ends inside the viewport').toBeLessThanOrEqual(560);
    expect(panelBox.y + panelBox.height, 'the panel ends inside the viewport').toBeLessThanOrEqual(560);
    await expect(row).toBeInViewport({ ratio: 1 });
    await expect(panel.getByRole('button', { name: 'Fechar' })).toBeInViewport({ ratio: 1 });
    // The header stays where it is while the body scrolls: the selected option and the status are reachable inside the panel.
    const titleBefore = await boxOf(panel.getByRole('heading', { name: 'Palavras de Interrupção' }));
    for (const target of [panel.getByRole('radio', { checked: true }).locator('xpath=ancestor::label'), panel.getByRole('status')]) {
      await target.evaluate((el) => el.scrollIntoView({ block: 'nearest' }));
      const box = await boxOf(target);
      const inner = await boxOf(panel);
      expect(box.y, 'the target starts inside the panel').toBeGreaterThanOrEqual(inner.y);
      expect(box.y + box.height, 'the target ends inside the panel and the viewport').toBeLessThanOrEqual(Math.min(inner.y + inner.height, 560));
    }
    const titleAfter = await boxOf(panel.getByRole('heading', { name: 'Palavras de Interrupção' }));
    expect(titleAfter.y, 'the title does not scroll away').toBe(titleBefore.y);
  } finally {
    await t.done();
  }
});
