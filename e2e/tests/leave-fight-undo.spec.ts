import { expect } from '@playwright/test';
import { test } from './diagnostics';

import { masterLog, openOrderRow, openTurn } from './combat-layout';
import { closeFight } from './initiative-fix-support';
import { askToRemove, leaveFight, LOG_LINE } from './leave-fight-support';
import { openSessionPage } from './live-session-support';
import { newSignedInContext, openCombatLog } from './support';

// "Desfazer" takes back "Remover do combate" of a player's character in a running fight (#2087, MR-013, RN-22): the
// order is as it was, creatures and all, and the line leaves the log of the master and of the player.

const UNDO_QUESTION = 'Desfazer a saída do Pensantus, com os 2 Lobos Cinzentos?';
const UNDO_STAYS = 'Voltam como estavam, no mesmo lugar da ordem.';

test(
  'o mestre tira Pensantus e os lobos do combate e desfaz; a ordem volta como estava e a linha sai do registro',
  { tag: ['@MR-013', '@RN-22'] },
  async ({ browser }) => {
    test.setTimeout(240_000);
    const phone = { viewport: { width: 390, height: 844 } };
    const master = await newSignedInContext(browser, 'Mestre Teste', phone);
    const player = await newSignedInContext(browser, 'Jogador Teste', phone);
    const m = await master.newPage();
    const p = await player.newPage();
    let campaignId = '';
    try {
      await m.goto('/');
      await p.goto('/');
      const fight = await leaveFight(m, p, `Desfazer a saída ${Date.now()}`);
      campaignId = fight.table.campaignId;
      await openSessionPage(m, campaignId);
      await openSessionPage(p, campaignId);

      await openOrderRow(m, 'Pensantus');
      const names = m.locator('app-order-list .row__label');
      await expect(names).toHaveCount(fight.encounter.combatants.length);
      const before = await names.allTextContents();

      const { question, remove } = await askToRemove(m);
      await remove.click();
      await expect(question).toHaveCount(0);
      await expect(names).toHaveCount(before.length - 3); // Pensantus and the two wolves
      await openTurn(m); // on a phone the log is under "Turno"
      const masterLine = (await masterLog(m)).getByText(LOG_LINE);
      await expect(masterLine).toBeVisible();
      const playerLine = (await openCombatLog(p)).getByText(LOG_LINE);
      await expect(playerLine).toBeVisible();

      await m.getByRole('button', { name: 'Desfazer última ação' }).first().click();
      const ask = m.getByRole('alertdialog', { name: 'Desfazer a última ação' });
      await expect(ask.getByText(UNDO_QUESTION, { exact: true })).toBeVisible();
      await expect(ask.getByText(UNDO_STAYS, { exact: true })).toBeVisible();
      await ask.getByRole('button', { name: 'Desfazer', exact: true }).click();
      await expect(ask).toHaveCount(0);

      await expect(masterLine).toHaveCount(0);
      await expect(playerLine).toHaveCount(0);
      await openOrderRow(m, 'Pensantus');
      await expect(names).toHaveText(before);
    } finally {
      await closeFight(m, campaignId, [master, player]);
    }
  },
);
