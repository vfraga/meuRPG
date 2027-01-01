import { expect } from '@playwright/test';
import { test } from './diagnostics';

import { masterLog, openOrderRow } from './combat-layout';
import { combatRPC } from './combat-support';
import { closeFight } from './initiative-fix-support';
import {
  applyDamage,
  askToRemove,
  CARD_TEXT,
  CARD_TITLE,
  goblinHits,
  leaveFight,
  LOG_LINE,
  rollDamage,
  TABLE_LINE,
  WAITS_ROLL,
} from './leave-fight-support';
import { openSessionPage } from './live-session-support';
import { waitForEncounterRevision } from './revision-support';
import { newSignedInContext, openCombatLog } from './support';
import { tvRoute } from './table-screen-support';

// "Remover do combate" of a player's character in a running fight (#1662, MR-013, RN-22): it takes the creatures along,
// not while a damage names them; the log and the table screen say who left; and whoever left still earns XP.

test(
  'o mestre tira Pensantus e os lobos do combate depois de aplicar o dano; o registro, a Tela da mesa e o jogador dizem quem saiu',
  { tag: ['@MR-013', '@RN-22'] },
  async ({ browser }) => {
    test.setTimeout(240_000);
    const master = await newSignedInContext(browser, 'Mestre Teste', { viewport: { width: 1280, height: 900 } });
    const player = await newSignedInContext(browser, 'Jogador Teste', { viewport: { width: 390, height: 844 } });
    const m = await master.newPage();
    const p = await player.newPage();
    let campaignId = '';
    try {
      await m.goto('/');
      await p.goto('/');
      const fight = await leaveFight(m, p, `Sair do combate ${Date.now()}`);
      campaignId = fight.table.campaignId;
      const damage = await goblinHits(m, fight);
      await openSessionPage(m, campaignId);
      await openSessionPage(p, campaignId);

      // A creature leaves with its character: its own row menu does not offer to remove it.
      await openOrderRow(m, 'Lobo Cinzento 1');
      await m.getByRole('button', { name: 'Mais ações para Lobo Cinzento 1' }).click();
      await expect(m.getByRole('menuitem', { name: 'Mudar condições' })).toBeVisible();
      await expect(m.getByRole('menuitem', { name: 'Remover do combate' })).toBeHidden();
      await m.keyboard.press('Escape');
      const { question, remove } = await askToRemove(m);
      await expect(question.getByRole('status')).toHaveText(WAITS_ROLL);
      await expect(remove).toBeDisabled();
      const waitsApply = await rollDamage(m, fight, damage);
      await expect(question.getByRole('status')).toHaveText(waitsApply);
      await expect(remove).toBeDisabled();
      // The same question, still open: applying the damage is what turns "Remover" on.
      const applied = await applyDamage(m, fight, damage);
      await waitForEncounterRevision([m, p], applied);
      await expect(remove).toBeEnabled();
      await expect(question.getByText('Pensantus leva os PV e os efeitos.', { exact: true })).toBeVisible();
      await expect(question.getByText('Para voltar como estava: “Desfazer”. Mais tarde: “Adicionar combatentes”, com nova iniciativa.', { exact: true })).toBeVisible();
      await remove.click();

      await expect(question).toHaveCount(0);
      await expect(await masterLog(m)).toContainText(LOG_LINE);
      await expect(await openCombatLog(p)).toContainText(LOG_LINE);
      await p.keyboard.press('Escape');

      const card = p.getByRole('region', { name: 'Vez no combate' });
      await expect(card.getByRole('heading', { name: CARD_TITLE })).toBeVisible();
      await expect(card.getByText(CARD_TEXT, { exact: true })).toBeVisible();
      await p.reload();
      await expect(card.getByRole('heading', { name: CARD_TITLE })).toBeVisible();
      await expect(card.getByText(CARD_TEXT, { exact: true })).toBeVisible();

      const table = await master.newPage();
      await table.goto(tvRoute(campaignId));
      await expect(table.getByRole('region', { name: 'Último no combate' }).getByText(TABLE_LINE, { exact: true })).toBeVisible();
      await table.close();

      const ended = await combatRPC(m, 'EndEncounter', { campaignId, encounterId: fight.encounter.id });
      await waitForEncounterRevision(m, ended);
      const xp = m.getByRole('region', { name: 'Experiência do combate' });
      await expect(xp.getByRole('checkbox', { name: 'Marcar Pensantus' })).toBeChecked();
    } finally {
      await closeFight(m, campaignId, [master, player]);
    }
  },
);
