import { expect } from '@playwright/test';
import { test } from './diagnostics';

import { expectScreenPasses } from './a11y-support';
import { beginAttackCombatRPC, pensantusCasting, tableForCombat } from './combat-support';
import { addEffectRPC } from './effects-support';
import { endOpenSessionRPC, openSessionPage, openSheetTab } from './live-session-support';
import { authStatePath } from './support';

// The player's "Ficha" while a fight runs (#1921): the concentration of the fight, with neither "Conjurar fora
// do combate" nor "Gastar dados de vida". Only a phone has "Ficha" then: on a wider screen the combat takes the page.

for (const [colorScheme, theme] of [['light', 'claro'], ['dark', 'escuro']] as const) {
  test(`a "Ficha" do jogador num combate passa no axe e nas conferências de layout no tema ${theme}, no celular`, { tag: ['@a11y', '@MR-014', '@RN-22'] }, async ({ browser }) => {
    test.setTimeout(180_000);
    const master = await browser.newContext({ storageState: authStatePath('Mestre Teste'), colorScheme });
    const player = await browser.newContext({ storageState: authStatePath('Jogador Teste'), colorScheme, viewport: { width: 390, height: 844 } });
    const m = await master.newPage();
    const p = await player.newPage();
    await m.goto('/');
    await p.goto('/');
    const table = await tableForCombat(m, p, `Acessibilidade ficha no combate ${Date.now()}`, true, true, { sheet: pensantusCasting });
    const campaignId = table.campaignId;
    try {
      const fight = await beginAttackCombatRPC(m, table, { Pensantus: 20, 'Capitão Goblin': 15, 'Goblin 1': 5, 'Goblin 2': 4 });
      const idOf = (label: string) => fight.combatants.find((c) => c.label === label)!.id;
      // The effect of a creature is its owner's to read, so the line names the spell alone (RN-10).
      await addEffectRPC(m, campaignId, fight.id, 'spell:web', [idOf('Goblin 1')], { casterId: idOf('Pensantus'), playerVisible: true });
      await openSessionPage(p, campaignId);
      for (const width of [390, 320]) {
        await p.setViewportSize({ width, height: 844 });
        const panel = await openSheetTab(p);
        await expect(panel.getByText('Concentração: Teia.', { exact: true })).toBeVisible();
        await expect(panel.getByRole('button', { name: 'Conjurar fora do combate' })).toHaveCount(0);
        await expect(panel.getByRole('button', { name: 'Gastar dados de vida' })).toHaveCount(0);
        await expectScreenPasses(p, `Ficha do jogador num combate, tema ${theme}, ${width}px`);
      }
    } finally {
      await endOpenSessionRPC(m, campaignId);
      await master.close();
      await player.close();
    }
  });
}
