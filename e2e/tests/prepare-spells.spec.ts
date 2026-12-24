import { expect, type Page } from '@playwright/test';
import { test } from './diagnostics';

import { startEncounterRPC, tableForCombat } from './combat-support';
import { tableForLevelUp } from './levelup-support';
import { endOpenSessionRPC, openSessionPage, openSheetTab } from './live-session-support';
import {
  folhaverde,
  folhaverdeSheet,
  preparedOfRPC,
  setPreparedRPC,
  spellRow,
  takeLongRestRPC,
  toggleSpell,
} from './prepare-support';
import { expectCharacterBlocked, newSignedInContext } from './support';
import { createPlainSubclassRPC } from './table-sheet-support';

// "Preparar magias" on screen (#1125): the long rest tells the player's open page, the player changes the list once, the
// master changes it at any time, and in a combat the player cannot. The tables come through the API.

const sheetRoute = (campaignId: string, characterId: string) => `/campaigns/${campaignId}/characters/${characterId}`;
const magic = (page: Page) => page.getByRole('region', { name: /^Magias de druida/ });

test(
  'o jogador, no celular, lê que o descanso longo foi feito sem recarregar, troca uma magia, salva e o aviso sai',
  { tag: ['@1125'] },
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
      const table = await tableForLevelUp(m, p, `Preparar magias ${Date.now()}`, { build: folhaverde, sheet: folhaverdeSheet, milestone: false });
      campaignId = table.campaignId;

      // Two pages of the player, open before the rest and never reloaded: the session and the whole sheet.
      const sheetPage = await player.newPage();
      await sheetPage.goto(sheetRoute(campaignId, table.characterId));
      await expect(magic(sheetPage).getByText('2 de 6 preparadas', { exact: true })).toBeVisible();
      await expect(magic(sheetPage).getByText('Muda num descanso longo')).toBeVisible();
      await openSessionPage(p, campaignId);
      const ficha = await openSheetTab(p);
      await expect(ficha.getByRole('button', { name: 'Preparar magias' })).toHaveCount(0);

      // The character is at full health: the rest changes no number, and the notice comes all the same.
      await openSessionPage(m, campaignId, 'grupo');
      const card = m.getByRole('region', { name: 'Descanso' });
      await card.getByRole('button', { name: 'Descanso longo' }).click();
      await card.getByRole('alertdialog', { name: 'Começar o descanso longo?' }).getByRole('button', { name: 'Descansar' }).click();
      await expect(card.getByText('Descanso longo feito.').first()).toBeVisible();

      const notice = ficha.getByRole('status').filter({ hasText: 'Descanso longo feito.' });
      await expect(notice).toContainText('Você pode trocar as magias preparadas.');
      await expect(magic(sheetPage).getByRole('button', { name: 'Mudar as magias preparadas' })).toBeVisible();

      await ficha.getByRole('button', { name: 'Preparar magias' }).click();
      const sheet = p.getByRole('dialog', { name: 'Preparar magias' });
      await expect(sheet).toContainText('Folhaverde · Druida 3 · depois do descanso longo');
      await expect(sheet).toContainText('2 de 6 preparadas. Faltam 4.');
      await toggleSpell(sheet, 'Bom Fruto');
      await toggleSpell(sheet, 'Curar Ferimentos');
      await expect(sheet).toContainText('2 de 6 preparadas. Faltam 4.');
      await sheet.getByRole('button', { name: 'Salvar magias' }).click();

      await expect(sheet).toHaveCount(0);
      await expect(ficha.getByText('Magias preparadas salvas.')).toBeVisible();
      await expect(ficha.getByRole('button', { name: 'Preparar magias' })).toHaveCount(0);
      await expect(ficha.getByText('Descanso longo feito.')).toHaveCount(0);

      // The other page followed the stream: the new list and the closed window, with no reload.
      await expect(magic(sheetPage).getByText('Muda num descanso longo')).toBeVisible();
      await expect(magic(sheetPage).getByRole('button', { name: /^Curar Ferimentos.*Preparada/ })).toBeVisible();
      expect((await preparedOfRPC(p, campaignId, table.characterId)).keys.sort()).toEqual(['spell:cure-wounds', 'spell:entangle']);
    } finally {
      await endOpenSessionRPC(m, campaignId);
      await master.close();
      await player.close();
    }
  },
);

test(
  'o mestre troca a lista de um jogador sem descanso, e a ficha aberta do jogador a mostra sem recarregar',
  { tag: ['@1125'] },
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
      const table = await tableForLevelUp(m, p, `Preparar pelo mestre ${Date.now()}`, { build: folhaverde, sheet: folhaverdeSheet, milestone: false });
      campaignId = table.campaignId;
      await p.goto(sheetRoute(campaignId, table.characterId));
      await expect(magic(p).getByText('2 de 6 preparadas', { exact: true })).toBeVisible();

      await m.goto(sheetRoute(campaignId, table.characterId));
      await magic(m).getByRole('button', { name: 'Mudar as magias preparadas' }).click();
      const sheet = m.getByRole('dialog', { name: 'Preparar magias · Folhaverde' });
      await expect(sheet).toContainText('Druida 3 · o mestre troca a qualquer momento');
      await expect(sheet).toContainText('Não gasta a troca de Folhaverde depois do descanso longo.');
      await toggleSpell(sheet, 'Curar Ferimentos');
      await sheet.getByRole('button', { name: 'Salvar magias' }).click();

      await expect(sheet).toHaveCount(0);
      await expect(magic(m).getByText('Magias preparadas salvas.')).toBeVisible();
      await expect(magic(m).getByText('3 de 6 preparadas', { exact: true })).toBeVisible();
      await expect(magic(m).getByRole('button', { name: 'Mudar as magias preparadas' })).toBeVisible();

      await expect(magic(p).getByText('3 de 6 preparadas', { exact: true })).toBeVisible();
      await expect(magic(p).getByText('Muda num descanso longo')).toBeVisible();
    } finally {
      await endOpenSessionRPC(m, campaignId);
      await master.close();
      await player.close();
    }
  },
);

test(
  'a lista de uma subclasse da mesa que amplia a da classe entra em "Preparar magias", e a magia dela é salva',
  { tag: ['@1125'] },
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
      // "Círculo do Brejo" adds Mísseis Mágicos, a spell the druid's list does not have.
      const table = await tableForLevelUp(m, p, `Preparar da subclasse ${Date.now()}`, {
        build: { ...folhaverde, subclassKey: undefined, subclass: undefined },
        sheet: { preparedSpellKeys: ['spell:entangle'] },
        milestone: false,
        prepare: async (id) => {
          const subclassKey = await createPlainSubclassRPC(m, id, 'class:druid', 'Círculo do Brejo', 2, [{ classLevel: 2, spellKey: 'spell:magic-missile' }], true);
          return { classes: [{ classKey: 'class:druid', level: 3, subclassKey }] };
        },
      });
      campaignId = table.campaignId;

      await m.goto(sheetRoute(campaignId, table.characterId));
      await magic(m).getByRole('button', { name: 'Mudar as magias preparadas' }).click();
      const sheet = m.getByRole('dialog', { name: 'Preparar magias · Folhaverde' });
      await toggleSpell(sheet, 'Mísseis Mágicos');
      await sheet.getByRole('button', { name: 'Salvar magias' }).click();

      await expect(sheet).toHaveCount(0);
      expect((await preparedOfRPC(m, campaignId, table.characterId)).keys.sort()).toEqual(['spell:entangle', 'spell:magic-missile']);
    } finally {
      await endOpenSessionRPC(m, campaignId);
      await master.close();
      await player.close();
    }
  },
);

test(
  'num combate o botão do jogador fica tracejado com "Só fora do combate", e o servidor recusa',
  { tag: ['@1125'] },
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
      const table = await tableForCombat(m, p, `Preparar em combate ${Date.now()}`, true, false, { build: folhaverde, sheet: folhaverdeSheet });
      campaignId = table.campaignId;
      await takeLongRestRPC(m, campaignId);
      await openSessionPage(p, campaignId);
      const ficha = await openSheetTab(p);
      const button = ficha.getByRole('button', { name: 'Preparar magias' });
      await expect(button).not.toHaveAttribute('aria-disabled', 'true');

      await startEncounterRPC(m, table, [{ characterId: table.goblinId, count: 1 }]);
      await openSheetTab(p);
      await expect(button).toHaveAttribute('aria-disabled', 'true');
      await expect(ficha.getByText('Só fora do combate')).toBeVisible();

      const { revision, keys } = await preparedOfRPC(p, campaignId, table.characterId);
      const refused = await setPreparedRPC(p, campaignId, table.characterId, revision, keys);
      await expectCharacterBlocked(refused, 'CHARACTER_BLOCKED_REASON_PREPARE_IN_COMBAT');
    } finally {
      await endOpenSessionRPC(m, campaignId);
      await master.close();
      await player.close();
    }
  },
);

test(
  'a folha do jogador diz a recusa quando o mestre mudou a ficha, e quando a troca já foi usada',
  { tag: ['@1125'] },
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
      const table = await tableForLevelUp(m, p, `Preparar recusado ${Date.now()}`, { build: folhaverde, sheet: folhaverdeSheet, milestone: false });
      campaignId = table.campaignId;
      await takeLongRestRPC(m, campaignId);
      await openSessionPage(p, campaignId);
      const ficha = await openSheetTab(p);
      await ficha.getByRole('button', { name: 'Preparar magias' }).click();
      const sheet = p.getByRole('dialog', { name: 'Preparar magias' });
      await toggleSpell(sheet, 'Curar Ferimentos');

      // The master writes first: the revision the player's sheet read is old.
      const before = await preparedOfRPC(m, campaignId, table.characterId);
      const changed = await setPreparedRPC(m, campaignId, table.characterId, before.revision, ['spell:entangle']);
      expect(changed.ok(), await changed.text()).toBeTruthy();
      await sheet.getByRole('button', { name: 'Salvar magias' }).click();
      await expect(sheet.getByRole('alert')).toHaveText(/A ficha mudou enquanto você escolhia\. Nada foi salvo/);
      await expect(spellRow(sheet, 'Curar Ferimentos').getByRole('checkbox')).toBeChecked();

      // The player's own window spent elsewhere, with the list as it is: the revision holds, the window does not.
      const now = await preparedOfRPC(p, campaignId, table.characterId);
      const spent = await setPreparedRPC(p, campaignId, table.characterId, now.revision, now.keys);
      expect(spent.ok(), await spent.text()).toBeTruthy();
      await sheet.getByRole('button', { name: 'Salvar magias' }).click();
      await expect(sheet.getByRole('alert')).toHaveText(/Você já trocou as magias depois deste descanso longo\. Nada foi salvo\./);
    } finally {
      await endOpenSessionRPC(m, campaignId);
      await master.close();
      await player.close();
    }
  },
);

for (const viewport of [
  { width: 390, height: 844 },
  { width: 320, height: 568 },
]) {
  test(
    `no celular de ${viewport.width}px o título e "Salvar magias" ficam na tela, a busca não muda a altura e a linha tocada não se move`,
    { tag: ['@1125'] },
    async ({ browser }) => {
      test.setTimeout(240_000);
      const master = await newSignedInContext(browser, 'Mestre Teste', { viewport: { width: 1280, height: 900 } });
      const player = await newSignedInContext(browser, 'Jogador Teste', { viewport });
      const m = await master.newPage();
      const p = await player.newPage();
      let campaignId = '';
      try {
        await m.goto('/');
        await p.goto('/');
        const table = await tableForLevelUp(m, p, `Preparar no celular ${viewport.width} ${Date.now()}`, { build: folhaverde, sheet: folhaverdeSheet, milestone: false });
        campaignId = table.campaignId;
        // A full list, so the sheet opens with no spare rows.
        const full = ['spell:entangle', 'spell:goodberry', 'spell:cure-wounds', 'spell:faerie-fire', 'spell:thunderwave', 'spell:moonbeam'];
        const { revision } = await preparedOfRPC(m, campaignId, table.characterId);
        const filled = await setPreparedRPC(m, campaignId, table.characterId, revision, full);
        expect(filled.ok(), await filled.text()).toBeTruthy();
        await takeLongRestRPC(m, campaignId);
        await openSessionPage(p, campaignId);
        const ficha = await openSheetTab(p);
        await ficha.getByRole('button', { name: 'Preparar magias' }).click();

        const sheet = p.getByRole('dialog', { name: 'Preparar magias' });
        const title = sheet.getByRole('heading', { name: 'Preparar magias' });
        const save = sheet.getByRole('button', { name: 'Salvar magias' });
        const footerInView = async () => {
          await expect(title).toBeInViewport({ ratio: 1 });
          await expect(save).toBeInViewport({ ratio: 1 });
          await expect(sheet.getByRole('button', { name: 'Cancelar' })).toBeInViewport({ ratio: 1 });
        };
        await expect(sheet).toContainText('6 de 6 preparadas.');
        await footerInView();
        // "Salvar magias" stays on one line, at 320 px too: its text has one line box.
        const lines = await save.locator('.mdc-button__label').evaluate((label) => {
          const range = document.createRange();
          range.selectNodeContents(label);
          return new Set([...range.getClientRects()].map((r) => Math.round(r.top))).size;
        });
        expect(lines).toBe(1);

        const frame = sheet.locator('.frame');
        const height = (await frame.boundingBox())!.height;
        await sheet.getByLabel('Buscar magia').fill('raio lunar');
        await expect(spellRow(sheet, 'Raio Lunar')).toBeVisible();
        expect((await frame.boundingBox())!.height).toBeCloseTo(height, 0);
        await sheet.getByLabel('Buscar magia').fill('');
        // The rows of the results leave a moment after the search is cleared: the row tapped below is the list's own.
        await expect(sheet.getByRole('heading', { name: 'Resultados da busca' })).toHaveCount(0);

        // Unmarking brings rows in above the tapped one.
        const tapped = spellRow(sheet, 'Raio Lunar');
        await tapped.scrollIntoViewIfNeeded();
        const before = (await tapped.boundingBox())!.y;
        await tapped.click();
        await expect(sheet).toContainText('5 de 6 preparadas. Falta 1.');
        await expect.poll(async () => Math.abs((await tapped.boundingBox())!.y - before)).toBeLessThan(2);
        await tapped.click();
        await expect(sheet).toContainText('6 de 6 preparadas.');
        await footerInView();

        // The master writes first: the refusal comes, and the footer stays.
        const now = await preparedOfRPC(m, campaignId, table.characterId);
        const changed = await setPreparedRPC(m, campaignId, table.characterId, now.revision, ['spell:entangle']);
        expect(changed.ok(), await changed.text()).toBeTruthy();
        await save.click();
        await expect(sheet.getByRole('alert')).toContainText('Nada foi salvo');
        await footerInView();
      } finally {
        await endOpenSessionRPC(m, campaignId);
        await master.close();
        await player.close();
      }
    },
  );
}
