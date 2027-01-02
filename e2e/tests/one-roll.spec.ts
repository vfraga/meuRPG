import { expect } from '@playwright/test';

import { combatRPC, getEncounterRPC } from './combat-support';
import { test } from './diagnostics';
import { castOnTwo } from './one-roll-support';
import { waitForEncounterRevision } from './revision-support';

// The damage of one roll for several targets, applied one at a time with the keyboard alone.

for (const width of [390, 1280]) {
  test(`o mestre aplica um a um, pelo teclado, o dano de uma magia que pegou dois (${width}px)`, { tag: ['@MR-014', '@RN-02'] }, async ({ browser }) => {
    test.setTimeout(240_000);
    const { m, campaignId, card, done } = await castOnTwo(browser, { viewport: { width, height: 900 } });
    try {
      // Asmodea cannot react: no question of hers opens to hold the focus, which is the closing line's.
      const enc = await getEncounterRPC(m, campaignId);
      const combatantId = enc.combatants.find((c) => c.label === 'Asmodea')!.id;
      const held = await combatRPC(m, 'SetCombatantConditions', { campaignId, encounterId: enc.id, combatantId, conditions: { keys: ['condition:incapacitated'] } });
      await waitForEncounterRevision(m, held);
      await expect(card).toContainText('uma rolagem só, para os 2');
      await card.getByRole('button', { name: 'Rolar dano' }).press('Enter');
      await expect(card.getByRole('button', { name: 'Aplicar nos 2' })).toBeVisible();
      await expect(card).toContainText(/Resistência a fogo/);
      // One per target: a row's own steps are a list inside it.
      const rows = card.getByRole('list', { name: 'Quem foi pego' }).locator('> li');
      await expect(rows).toHaveCount(2);
      const names = (await card.getByRole('button', { name: /^Mais ações para / }).evaluateAll((all) => all.map((b) => b.getAttribute('aria-label')!))).map((label) =>
        label.replace('Mais ações para ', ''),
      );
      const menuOf = (name: string) => card.getByRole('button', { name: `Mais ações para ${name}` });

      await menuOf(names[0]).focus();
      /** "Aplicar só em X" from the row's menu, which the focus is already on: the keyboard needs no search. */
      const apply = async (name: string) => {
        await expect(menuOf(name)).toBeFocused();
        await m.keyboard.press('Enter');
        await expect(m.getByRole('menuitem', { name: `Aplicar só em ${name}` })).toBeFocused();
        await m.keyboard.press('Enter');
      };
      for (const [at, name] of names.slice(0, -1).entries()) {
        await apply(name);
        await expect(rows.nth(at)).toContainText('aplicado');
        await expect(rows).toHaveCount(2);
        await expect(menuOf(names[1])).toBeVisible();
      }
      await apply(names[1]);

      // The last one closes the card: its line takes the focus and names the two.
      await expect(card).toHaveCount(0);
      const line = m.locator('app-pending-damages p:focus');
      await expect(line).toContainText('Dano aplicado em');
      for (const name of names) {
        await expect(line).toContainText(name);
      }
    } finally {
      await done();
    }
  });
}
