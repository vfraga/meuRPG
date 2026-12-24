import { expect } from '@playwright/test';
import { test } from './diagnostics';

import { pickChoice } from './casting-support';
import { openOrderRow } from './combat-layout';
import { spellsTellTable } from './spells-tell-support';
import { openActionTab, viaTargetList } from './support';

// MR-014: the caster picks the condition of Cegueira/Surdez, and the master reads the one picked on the target.

test(
  'Pensantus conjura Cegueira/Surdez escolhendo Surdo e o mestre lê Surdo no alvo',
  { tag: ['@MR-014'] },
  async ({ browser }) => {
    test.setTimeout(300_000);
    const t = await spellsTellTable(browser, 'Cegueira ou Surdez');
    try {
      await openActionTab(t.p, 'Magias');
      await t.p.getByRole('button', { name: 'Conjurar Cegueira/Surdez' }).click();
      const sheet = t.p.getByRole('dialog', { name: 'Conjurar Cegueira/Surdez' });
      await viaTargetList(t.p, sheet);
      await pickChoice(sheet, 'Sentinela Frágil');
      const go = sheet.getByRole('button', { name: 'Conjurar Cegueira/Surdez' });
      await expect(sheet).toContainText('Escolha Cego ou Surdo.');
      await pickChoice(sheet, 'Surdo');
      await go.click();
      await expect(t.p.getByRole('heading', { name: 'Você conjurou Cegueira/Surdez' })).toBeVisible();

      await openOrderRow(t.m, 'Sentinela Frágil');
      await expect(t.m.locator('app-order-list .row', { hasText: 'Sentinela Frágil' })).toContainText('Surdo');
    } finally {
      await t.done();
    }
  },
);
