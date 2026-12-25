import { expect, type Page } from '@playwright/test';

import { test } from './diagnostics';
import { closeSheet } from './contests-support';
import { ELOWEN, sheetQuestionTable, shoveSheetTable } from './sheet-question-support';

// A question that waits for a player shows over their open character sheet (RN-31): a player who reads a spell in the middle of a
// fight learns that everybody waits for them, and "Responder" takes them to it.

/** Opens the sheet, and waits until it has read the fight and drawn it: only then does "no strip" say something. */
async function openSheetWithTheFight(p: Page, sheet: string): Promise<void> {
  // The page before it first goes: its own last read of the fight would be taken for the sheet's.
  await p.goto('about:blank');
  const fight = p.waitForResponse((r) => r.url().endsWith('/meurpg.play.v1.CombatService/GetEncounter') && r.ok());
  await p.goto(sheet);
  await (await fight).finished();
  await p.evaluate(() => new Promise((drawn) => requestAnimationFrame(() => requestAnimationFrame(drawn))));
}

test(
  'quem lê a própria ficha no celular é atingido, lê a pergunta sobre a ficha e responde na sessão',
  { tag: ['@RN-31', '@MR-004'] },
  async ({ browser }) => {
    test.setTimeout(240_000);
    const t = await sheetQuestionTable(browser, 'Pergunta sobre a ficha', { width: 390, height: 844 });
    const { p } = t;
    try {
      await p.goto(t.sheet);
      await expect(p.getByRole('heading', { level: 1, name: ELOWEN })).toBeVisible();
      const strip = p.getByRole('status').filter({ hasText: 'Você foi atingido' });
      await expect(strip).toHaveCount(0);

      // The player reads the spells, far down the page.
      const spells = p.getByRole('heading', { name: 'Magias de mago' });
      await spells.evaluate((el) => el.scrollIntoView({ block: 'center' }));
      const before = (await spells.boundingBox())!.y;
      await t.hit();

      // The strip shows without a scroll, and the line they were reading stays where it was.
      await expect(strip).toBeInViewport();
      await expect(strip).toContainText('Usar Escudo Arcano?');
      expect(Math.abs((await spells.boundingBox())!.y - before)).toBeLessThan(2);

      await strip.getByRole('link', { name: 'Responder' }).click();
      const shield = p.getByRole('alertdialog', { name: 'Você foi atingido: usar Escudo Arcano?' });
      await expect(shield).toBeVisible();
      await shield.getByRole('button', { name: 'Deixar passar' }).click();
      await expect(shield).toHaveCount(0);

      // Nothing waits any more: the sheet says nothing.
      await openSheetWithTheFight(p, t.sheet);
      await expect(p.getByRole('heading', { level: 1, name: ELOWEN })).toBeVisible();
      await expect(p.getByRole('link', { name: 'Responder' })).toHaveCount(0);
    } finally {
      await t.done();
    }
  },
);

test('a pergunta de um jogador não aparece na ficha aberta pelo mestre', { tag: ['@RN-31', '@RN-10'] }, async ({ browser }) => {
  test.setTimeout(240_000);
  const t = await sheetQuestionTable(browser, 'Ficha do mestre', { width: 390, height: 844 });
  try {
    // The master's sheet page never reads the fight for a question: there is nothing it could show late.
    const reads: string[] = [];
    t.m.on('request', (r) => {
      if (r.url().endsWith('/GetEncounter')) {
        reads.push(r.url());
      }
    });
    await t.m.goto(t.sheet);
    await t.p.goto(t.sheet);
    await expect(t.m.getByRole('heading', { level: 1, name: ELOWEN })).toBeVisible();
    await t.hit();
    // The player's page is the clock: once it has the strip, the event went out to both.
    await expect(t.p.getByRole('link', { name: 'Responder' })).toBeVisible();
    await expect(t.m.getByRole('link', { name: 'Responder' })).toHaveCount(0);
    expect(reads).toEqual([]);
  } finally {
    await t.done();
  }
});

test('o empurrão vencido enquanto o jogador lê a ficha aparece sobre ela, e "Responder" abre a escolha', { tag: ['@RN-31', '@RN-34'] }, async ({ browser }) => {
  test.setTimeout(240_000);
  const t = await shoveSheetTable(browser, 'Empurrão sobre a ficha', 390);
  const { p } = t;
  try {
    await p.goto(t.sheet);
    await expect(p.getByRole('heading', { level: 1, name: 'Grog' })).toBeVisible();
    await expect(p.getByRole('link', { name: 'Responder' })).toHaveCount(0);
    await t.win();

    const strip = p.getByRole('status').filter({ hasText: 'Você venceu a disputa.' });
    await expect(strip).toContainText('Empurrar o Goblin 1');
    await expect(strip).toContainText('Escolha o que fazer com o Goblin 1.');
    await strip.getByRole('link', { name: 'Responder' }).click();
    const choice = p.getByRole('dialog');
    await expect(choice).toContainText('Você venceu a disputa.');
    await choice.locator('label', { hasText: 'Derrubar' }).click();
    await choice.getByRole('button', { name: 'Confirmar' }).click();
    await expect(choice.getByRole('button', { name: 'Confirmar' })).toBeHidden();
    await closeSheet(choice);

    // Nothing waits any more: the sheet says nothing.
    await openSheetWithTheFight(p, t.sheet);
    await expect(p.getByRole('heading', { level: 1, name: 'Grog' })).toBeVisible();
    await expect(p.getByRole('link', { name: 'Responder' })).toHaveCount(0);
  } finally {
    await t.done();
  }
});
