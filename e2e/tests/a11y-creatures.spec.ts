import { expect, type Browser, type Locator, type Page } from '@playwright/test';
import { test } from './diagnostics';
import { endOpenSessionRPC, openSessionPage, showMapTool } from './live-session-support';
import { createPointRPC, tableForMaps } from './maps-support';
import { combatRPC, getEncounterRPC, startEncounterRPC, endTurnOf, passTurnsTo, passTurnsToAndWait, tableForCombat } from './combat-support';
import { sessionRoute } from './fog-support';
import { waitForEncounterRevision } from './revision-support';
import { beginCreatureCombat, hitAndApply, tableForCreatureCombat } from './creatures-combat-support';
import { authStatePath, callRPC, createCharacterRPC, newSignedInContext, openActionTab, viaTargetList } from './support';
import { tableForCaster, tableForCreatures } from './creatures-support';
import { beginLegendaryFight, legendaryScreens, shotScale } from './legendary-support';
import { summonCannon } from './cannon-support';
import { createEntryRPC, creatureBody } from './content-support';
import { openOrderRow, openTurn } from './combat-layout';
import { WIDTHS, beginVrockFight, pagesFor, shoot, useCreatureActionRPC, viewportOf } from './recharge-support';
import { expectScreenPasses } from './a11y-support';
import { keepTwoKinds, scanStartKindStates } from './start-kinds-support';

// Etapa 9, MR-037: the character's creatures. The sheet's "Criaturas" panel (empty, outside a
// session, with a creature), the cast sheet, the questions in place, the stat block, and the
// master's list with "Dar uma criatura" (a computer's dialog: not on a phone).
async function scanCreatureScreens(browser: Browser, colorScheme: 'light' | 'dark', width: number): Promise<void> {
  const height = width < 768 ? (width < 360 ? 568 : 844) : width === 1024 ? 768 : 800;
  const options = { colorScheme, viewport: { width, height } };
  const master = await newSignedInContext(browser, 'Mestre Teste', options);
  const player = await newSignedInContext(browser, 'Jogador Teste', options);
  const m = await master.newPage();
  const p = await player.newPage();
  const where = `(${colorScheme}, ${width}px)`;
  let campaignId = '';
  try {
    await m.goto('/');
    await p.goto('/');
    const closed = await tableForCreatures(m, p, `Criaturas fechada ${Date.now()}`, false);
    await p.goto(`/campaigns/${closed.campaignId}/characters/${closed.characterId}`);
    await expect(p.locator('app-creatures-panel').getByRole('heading', { name: 'Criaturas' })).toBeVisible();
    await expectScreenPasses(p, `Criaturas, fora de uma sessão ${where}`);

    const table = await tableForCreatures(m, p, `Criaturas ${Date.now()}`);
    campaignId = table.campaignId;
    const panel = p.locator('app-creatures-panel');
    await p.goto(`/campaigns/${campaignId}/characters/${table.characterId}`);
    await expect(panel.getByRole('heading', { name: 'Criaturas' })).toBeVisible();
    await expectScreenPasses(p, `Criaturas, vazio ${where}`);

    await panel.getByRole('button', { name: 'Convocar Familiar' }).click();
    const sheet = p.getByRole('dialog', { name: 'Convocar Familiar' }).or(p.locator('mat-bottom-sheet-container'));
    await expect(sheet.getByText('Escolha a forma e dê um nome ao familiar.')).toBeVisible();
    await expectScreenPasses(p, `Convocar Familiar, faltando o nome ${where}`);
    await sheet.getByLabel('Nome do familiar').fill('Nanquim');
    await sheet.locator('label', { hasText: /Corvo/ }).click();
    await expect(sheet.getByText('Conjurar como ritual · 1 hora · sem gastar espaço')).toBeVisible();
    await expectScreenPasses(p, `Convocar Familiar, pronto ${where}`);
    await sheet.getByRole('button', { name: 'Convocar o familiar' }).click();
    await expect(panel.getByText('Nanquim chegou.')).toBeVisible();
    await expect(panel.locator('app-creature-card')).toContainText('magia de toque pelo familiar');
    await expectScreenPasses(p, `Criaturas, com o Nanquim e o aviso ${where}`);

    await panel.getByRole('button', { name: 'Renomear' }).click();
    await expect(panel.getByLabel('Nome da criatura')).toBeFocused();
    await expectScreenPasses(p, `Criaturas, renomear ${where}`);
    await panel.getByRole('button', { name: 'Cancelar' }).click();
    await panel.getByRole('button', { name: 'Dispensar' }).click();
    await expect(panel.getByRole('button', { name: 'Voltar' })).toBeFocused();
    await expectScreenPasses(p, `Criaturas, dispensar pergunta ${where}`);
    await panel.getByRole('button', { name: 'Voltar' }).click();

    await panel.getByRole('link', { name: 'Ver a ficha de Nanquim' }).click();
    await expect(p.getByRole('heading', { name: 'Nanquim', level: 1 })).toBeVisible();
    await expectScreenPasses(p, `A ficha da criatura ${where}`);
    await p.getByRole('button', { name: 'Dispensar' }).click();
    await expect(p.getByRole('alertdialog', { name: 'Dispensar Nanquim?' })).toBeVisible();
    await expectScreenPasses(p, `A ficha da criatura, dispensar pergunta ${where}`);

    await m.goto(`/campaigns/${campaignId}`);
    const row = m.locator('app-character-creatures');
    await expect(row.locator('.item__name', { hasText: 'Nanquim' })).toBeVisible();
    await expectScreenPasses(m, `O mestre, a lista de personagens com a criatura ${where}`);
    if (width >= 768) {
      // "Dar uma criatura a Pensantus" is an item of the character's "⋮" menu.
      await m.getByRole('button', { name: 'Mais ações de Pensantus' }).click();
      await expectScreenPasses(m, `O mestre, o menu do personagem ${where}`);
      await m.getByRole('menuitem', { name: 'Dar uma criatura a Pensantus' }).click();
      const dialog = m.getByRole('dialog', { name: 'Dar uma criatura a Pensantus' });
      await expect(dialog.getByText(/de 334 · em ordem de nome/)).toBeVisible();
      await expectScreenPasses(m, `Dar uma criatura, aberta ${where}`);
      await dialog.getByLabel('Nome, em português ou inglês').fill('ma');
      await dialog.getByLabel('Tipo').selectOption('beast');
      await dialog.getByLabel('Nível de desafio').selectOption('1/8');
      await expect(dialog.getByText('2 de 334 · em ordem de nome')).toBeVisible();
      await dialog.locator('label', { hasText: /Mastim/ }).click();
      await expect(dialog.getByText(/com os PV do livro \(5\)/)).toBeVisible();
      await expectScreenPasses(m, `Dar uma criatura, o Mastim escolhido ${where}`);
      await dialog.getByRole('button', { name: 'Dar Mastim a Pensantus' }).click();
      await expect(m.getByText('Mastim dado a Pensantus.')).toBeVisible();
      await expectScreenPasses(m, `O mestre, depois de dar ${where}`);
    }
    await row.getByRole('button', { name: 'Dispensar Nanquim' }).click();
    await expect(row.getByRole('alertdialog')).toBeVisible();
    await expectScreenPasses(m, `O mestre, dispensar pergunta ${where}`);
    await row.getByRole('button', { name: 'Voltar' }).click();

    await m.goto(`/campaigns/${campaignId}/characters/${table.characterId}`);
    const mc = m.locator('app-creatures-panel app-creature-card').first();
    await mc.getByRole('button', { name: 'Corrigir PV' }).click();
    await expect(mc.getByLabel(/PV de /)).toBeFocused();
    await expectScreenPasses(m, `O mestre, corrigir os PV da criatura ${where}`);

    // A creature that is not there (or that the viewer may not read): the page's not-found state.
    await p.goto(`/campaigns/${campaignId}/characters/${table.characterId}/creatures/6f1c7a52-3b5e-4c55-9d0b-2a51f0c1e001`);
    await expect(p.getByRole('heading', { name: 'Criatura não encontrada', level: 1 })).toBeVisible();
    await expectScreenPasses(p, `A ficha da criatura, não encontrada ${where}`);

    // A druid: the slot picker, "Quantas criaturas", the list with "−" and "+", the warning of what a new
    // concentration ends, and a refusal of the server inside the sheet.
    const druid = await tableForCaster(m, p, `Criaturas druida ${Date.now()}`, 'druid');
    const druidCampaign = druid.campaignId;
    try {
      await p.goto(`/campaigns/${druidCampaign}/characters/${druid.characterId}`);
      const dpanel = p.locator('app-creatures-panel');
      // A feature of the table that summons a table creature (#578): the list with "Da mesa" and the note on its numbers, then the
      // creature's page with the tag and the note.
      const wolf = await createEntryRPC(m, druidCampaign, 'tableCreature', creatureBody());
      await createEntryRPC(m, druidCampaign, 'tableClassFeature', {
        namePt: 'Companheiro do Vale',
        descPt: ['Um lobo do vale atende ao seu chamado.'],
        classKey: 'class:druid',
        level: 1,
        effects: [{ type: 'resource', resource: 'chamados', max: '2', recharge: 'long_rest' }],
        summon: { creatureKeys: [wolf, 'monster:wolf'], count: '1', maxLive: 2, resourceKey: 'chamados', turnMode: 'TABLE_SUMMON_TURN_MODE_OWN_INITIATIVE', replaces: 'TABLE_SUMMON_REPLACES_NONE' },
      });
      await p.reload();
      await dpanel.getByRole('button', { name: 'Companheiro do Vale' }).click();
      const feature = p.getByRole('dialog', { name: 'Companheiro do Vale' }).or(p.locator('mat-bottom-sheet-container'));
      const tableRow = feature.locator('app-creature-choice-list label.row', { hasText: 'Lobo do Vale' });
      await expect(tableRow.locator('app-table-mark')).toHaveText(/Da mesa/);
      await expect(tableRow).toContainText('Os números vêm da sua ficha quando ele chega.');
      await expectScreenPasses(p, `A característica que invoca, a lista com a criatura da mesa ${where}`);
      await tableRow.click();
      await feature.getByRole('button', { name: 'Conjurar Companheiro do Vale', exact: true }).click();
      await expect(dpanel.getByRole('status')).toContainText('A criatura chegou.');
      await dpanel.getByRole('link', { name: /^Ver a ficha de / }).click();
      await expect(p.locator('.table-note')).toHaveText('Os números vêm da ficha de Sálvia quando ele chegou');
      // The page is compact (the numbers worked out for the owner, the creature's own attacks and traits), so the note that ends it is on the first screen.
      await expect(p.locator('.tiles')).toContainText(/CA\s*\d+/);
      await expect(p.locator('.attacks')).toContainText('Mordida Sombria');
      await expect(p.locator('.block').last()).toContainText('Faro do Vale');
      await expect(p.locator('.abilities')).toHaveCount(0);
      await expect(p.locator('.table-note')).toBeVisible();
      await expectScreenPasses(p, `A ficha da criatura da mesa ${where}`);
      await p.goBack();
      await expect(dpanel.getByRole('button', { name: 'Conjurar Animais' })).toBeVisible();
      await dpanel.getByRole('button', { name: 'Conjurar Animais' }).click();
      const cast = p.getByRole('dialog', { name: 'Conjurar Animais' }).or(p.locator('mat-bottom-sheet-container'));
      await expect(cast.getByText('Quantas criaturas')).toBeVisible();
      await expectScreenPasses(p, `Conjurar Animais, as opções e o espaço ${where}`);
      await cast.locator('label', { hasText: /2\s+feras\s+de\s+ND\s+1\s/ }).click();
      // A row not chosen yet has only "Escolher"; once chosen it has "Menos" and "Mais".
      await cast.getByRole('button', { name: 'Escolher Lobo', exact: true }).click();
      await cast.getByRole('button', { name: 'Mais Lobo', exact: true }).click();
      await expect(cast.locator('.line')).toContainText('2 criaturas · 1 ação · gasta um espaço de 3º nível');
      await expectScreenPasses(p, `Conjurar Animais, a mistura pronta ${where}`);
      await cast.getByRole('button', { name: 'Conjurar Animais', exact: true }).click();
      await expect(dpanel.getByText('2 criaturas chegaram.')).toBeVisible();

      await dpanel.getByRole('button', { name: 'Conjurar Animais' }).click();
      await expect(cast.getByText('Isso encerra Conjurar Animais e dispensa 2 criaturas')).toBeVisible();
      await expectScreenPasses(p, `Conjurar Animais, o aviso do que a concentração encerra ${where}`);
      // The session ends while the sheet is open: the server refuses, and the sheet says so, still open.
      await cast.locator('label', { hasText: /1\s+fera\s+de\s+ND\s+2\s/ }).click();
      await cast.locator('app-creature-choice-list label.row').first().click();
      await endOpenSessionRPC(m, druidCampaign);
      await cast.getByRole('button', { name: 'Conjurar Animais', exact: true }).click();
      await expect(cast.getByRole('alert')).toContainText('A sessão acabou');
      await expectScreenPasses(p, `Conjurar Animais, a recusa do servidor na folha ${where}`);
    } finally {
      await endOpenSessionRPC(m, druidCampaign);
    }
  } finally {
    if (campaignId) {
      await endOpenSessionRPC(m, campaignId);
    }
    await master.close();
    await player.close();
  }
}

test('as criaturas passam no axe e nas conferências de layout no tema claro, no desktop', { tag: ['@a11y', '@MR-037'] }, async ({ browser }) => {
  test.setTimeout(420_000);
  await scanCreatureScreens(browser, 'light', 1280);
});

test('as criaturas passam no axe e nas conferências de layout no tema escuro, no celular', { tag: ['@a11y', '@MR-037'] }, async ({ browser }) => {
  test.setTimeout(420_000);
  await scanCreatureScreens(browser, 'dark', 390);
});

test('as criaturas passam no axe e nas conferências de layout no tema escuro, no desktop de 1024', { tag: ['@a11y', '@MR-037'] }, async ({ browser }) => {
  test.setTimeout(420_000);
  await scanCreatureScreens(browser, 'dark', 1024);
});

test('as criaturas passam no axe e nas conferências de layout no tema claro, no celular de 320', { tag: ['@a11y', '@MR-037'] }, async ({ browser }) => {
  test.setTimeout(420_000);
  await scanCreatureScreens(browser, 'light', 320);
});

// ---- the creatures in combat and Wild Shape (MR-037, E9-11, E9-12) ----

/** Taps a button of the page on a phone, where the pinned turn bar can cover half the screen: it is brought up under the app bar first. */
async function tapAboveBar(button: import('@playwright/test').Locator): Promise<void> {
  await button.evaluate((el) => {
    el.scrollIntoView({ block: 'start' });
    window.scrollBy(0, -140);
  });
  await button.click();
}

async function scanCreatureCombatScreens(browser: Browser, colorScheme: 'light' | 'dark', width: number): Promise<void> {
  const viewport = { width, height: width < 700 ? 800 : 900 };
  const contexts = await Promise.all(
    (['Mestre Teste', 'Jogador Teste', 'E-mail Não Verificado'] as const).map((user) =>
      browser.newContext({ storageState: authStatePath(user), colorScheme, viewport }),
    ),
  );
  const [m, p, t] = await Promise.all(contexts.map((c) => c.newPage()));
  const where = `(${colorScheme}, ${width}px)`;
  let campaignId = '';
  try {
    await Promise.all([m.goto('/'), p.goto('/'), t.goto('/')]);
    const table = await tableForCreatureCombat(m, p, t, `Acessibilidade criaturas ${Date.now()}`);
    campaignId = table.campaignId;
    await beginCreatureCombat(m, table, { Sálvia: p, Toren: t }, { Toren: 20, Sálvia: 13, 'Capitão Goblin': 5, 'Goblin 1': 4, 'Goblin 2': 4 }, { 'Capitão Goblin': [21, 3], 'Goblin 1': [6, 6], 'Goblin 2': [20, 7] });
    await passTurnsTo(m, campaignId, 'Sálvia');
    await p.goto(sessionRoute(campaignId));
    await expect(p.getByRole('heading', { name: 'Sua vez, Sálvia' })).toBeVisible();
    await expectScreenPasses(p, `A vez da Sálvia, com Forma Selvagem ${where}`);

    // Wild Shape: the list of beasts, with one chosen.
    await openActionTab(p, 'Druida');
    await tapAboveBar(p.getByRole('button', { name: 'Transformar: Forma Selvagem' }));
    const wild = p.getByRole('dialog', { name: 'Forma Selvagem' });
    await expect(wild.getByText('Escolha uma fera.')).toBeVisible();
    await expectScreenPasses(p, `Forma Selvagem, a lista ${where}`);
    await wild.getByLabel('Buscar fera').fill('lobo');
    await wild.locator('label', { hasText: '(Wolf)' }).click();
    await expect(wild.locator('.row__sub').first()).toContainText('CA 13');
    await expectScreenPasses(p, `Forma Selvagem, a fera escolhida ${where}`);
    await wild.getByRole('button', { name: 'Virar Lobo' }).click();
    await expect(p.getByText('Na forma de Lobo').first()).toBeVisible();
    await expectScreenPasses(p, `A vez como Lobo ${where}`);

    // The turn band of the form (584-01, 584-02): the chip with the time, the economy row above the tabs, and "Permanecer na forma".
    await expect(p.getByRole('list', { name: 'O que resta da vez' })).toBeVisible();
    await expect(p.locator('.econ').getByRole('button', { name: 'Mover' })).toBeVisible();
    await expectScreenPasses(p, `A faixa da vez na forma, com o tempo e a linha da vez ${where}`);
    // As a beast the tabs are Ataques (the beast's bite), Druida (the way back and the stay) and Outras; there is no Magias tab.
    await expect(p.getByRole('tab', { name: /^Magias/ })).toHaveCount(0);
    await expect(p.getByText('Sem magias na forma de fera. Volte à forma normal para conjurar.')).toBeVisible();
    await openActionTab(p, 'Ataques');
    await expect(p.getByRole('list', { name: 'O que resta da vez' })).toBeVisible();
    await expectScreenPasses(p, `A aba Ataques na forma ${where}`);
    await openActionTab(p, 'Outras');
    await expectScreenPasses(p, `A aba Outras na forma ${where}`);
    await openActionTab(p, 'Druida');
    await expect(p.getByRole('list', { name: 'O que resta da vez' })).toBeVisible();
    await expect(p.getByText('Permanecer na forma').first()).toBeVisible();
    await expectScreenPasses(p, `A aba Druida na forma, com Permanecer na forma ${where}`);
    await tapAboveBar(p.getByRole('button', { name: 'Permanecer na forma' }));
    // The answer is in when its outcome is on the screen: the use is spent, so the row of "Permanecer" says there is none left (the
    // vitals arrive after the call returns, and the options reload with the revision). Then the buttons that waited for it are on
    // again; the scan reads the settled screen, never a frame in between.
    await expect(p.locator('app-action-row', { hasText: 'Permanecer na forma' })).toContainText('Sem usos de Forma Selvagem');
    await expect(p.getByRole('button', { name: 'Voltar à forma normal' })).not.toHaveAttribute('aria-disabled', 'true');
    await expect(p.locator('.econ').getByRole('button', { name: 'Mover' })).not.toHaveAttribute('aria-disabled', 'true');
    await expect(p.getByText('Na forma de Lobo').first()).toBeVisible();
    await expectScreenPasses(p, `Depois de permanecer na forma ${where}`);
    // Another player reads the name of the beast, never the time (RN-20).
    await t.goto(sessionRoute(campaignId));
    await expect(t.getByText('Na forma de Lobo').first()).toBeVisible();
    await expectScreenPasses(t, `A forma da Sálvia, vista por outro jogador ${where}`);

    // The beast falls: the notice that stays.
    await hitAndApply(m, campaignId, 'Goblin 1', 'Sálvia', 30);
    await expect(p.getByTestId('form-ended')).toBeVisible();
    await expectScreenPasses(p, `O aviso da fera que caiu ${where}`);
    await p.getByTestId('form-ended').getByRole('button', { name: 'Entendi' }).click();
    // Next round: her action is free again.
    await endTurnOf(p, m, campaignId, 'Sálvia');
    await passTurnsToAndWait(m, campaignId, 'Sálvia', p);
    await expect(p.getByRole('heading', { name: 'Sua vez, Sálvia' })).toBeVisible();

    // Conjurar Animais: the sheet, then the result.
    await openActionTab(p, 'Magias');
    await tapAboveBar(p.getByRole('button', { name: 'Conjurar Conjurar Animais' }));
    // The dialog's name is its title, which changes to "Lobos atrozes conjurados" with the result.
    const sheet = p.getByRole('dialog');
    await sheet.getByText('2 feras de ND 1 ou menos').click();
    await sheet.getByRole('button', { name: 'Escolher Lobo atroz' }).click();
    await sheet.getByRole('button', { name: 'Mais Lobo atroz' }).click();
    await expectScreenPasses(p, `Conjurar Animais em combate ${where}`);
    await sheet.getByRole('button', { name: 'Digitar o d20 de um dado físico' }).click();
    await sheet.getByLabel('Role 1d20 para a iniciativa das criaturas').fill('8');
    await expectScreenPasses(p, `Conjurar Animais, o d20 digitado ${where}`);
    await sheet.getByRole('button', { name: 'Conjurar Animais', exact: true }).click();
    await expect(sheet.getByRole('heading', { name: 'Lobos atrozes conjurados' })).toBeVisible();
    await expectScreenPasses(p, `Os Lobos atrozes conjurados ${where}`);
    await sheet.getByRole('button', { name: 'Fechar' }).last().click();
    await expect(p.getByRole('tablist', { name: 'O que você joga' })).toBeVisible();
    await expectScreenPasses(p, `As abas, a vez da Sálvia ${where}`);

    // The wolves' turn, and what Toren sees.
    await endTurnOf(p, m, campaignId, 'Sálvia');
    await expect(p.getByRole('heading', { name: 'Vez dos seus Lobos atrozes' })).toBeVisible();
    await expectScreenPasses(p, `A vez dos Lobos atrozes ${where}`);
    await p.getByRole('button', { name: 'Encerrar a parte dos Lobos' }).click();
    await expect(p.getByRole('alertdialog')).toBeVisible();
    await expectScreenPasses(p, `Encerrar a parte dos Lobos, a pergunta ${where}`);
    await p.getByRole('alertdialog').getByRole('button', { name: 'Voltar' }).click();
    await t.goto(sessionRoute(campaignId));
    await expect(t.getByRole('heading', { name: 'Vez dos Lobos atrozes da Sálvia' })).toBeVisible();
    await expectScreenPasses(t, `A vez dos Lobos atrozes, vista por outro jogador ${where}`);

    // The master: the order with the group box, the legend and the concentration question.
    await m.goto(sessionRoute(campaignId));
    const order = m.getByRole('region', { name: 'Ordem de iniciativa' });
    await openOrderRow(m, 'Sálvia');
    await expect(order.getByText('Concentração: Conjurar Animaisvisibility · 2 Lobos atrozes')).toBeVisible();
    await expectScreenPasses(m, `A ordem do mestre com as criaturas ${where}`);
    await order.getByRole('button', { name: 'Perdeu a concentração' }).click();
    await expect(order.getByRole('alertdialog')).toBeVisible();
    await expectScreenPasses(m, `Perdeu a concentração, a pergunta ${where}`);
    await order.getByRole('alertdialog').getByRole('button', { name: 'Dispensar os Lobos' }).click();
    await expect(p.getByTestId('concentration-lost')).toBeVisible();
    await expectScreenPasses(p, `O aviso da concentração perdida ${where}`);
  } finally {
    if (campaignId) {
      await endOpenSessionRPC(m, campaignId);
    }
    await Promise.all(contexts.map((c) => c.close()));
  }
}

test('as criaturas no combate e a Forma Selvagem passam no axe e nas conferências de layout no tema claro, no desktop', { tag: ['@a11y', '@MR-037'] }, async ({ browser }) => {
  test.setTimeout(360_000);
  await scanCreatureCombatScreens(browser, 'light', 1280);
});

test('as criaturas no combate e a Forma Selvagem passam no axe e nas conferências de layout no tema escuro, no celular', { tag: ['@a11y', '@MR-037'] }, async ({ browser }) => {
  test.setTimeout(360_000);
  await scanCreatureCombatScreens(browser, 'dark', 390);
});

test('as criaturas no combate e a Forma Selvagem passam no axe e nas conferências de layout no tema escuro, no desktop de 1024', { tag: ['@a11y', '@MR-037'] }, async ({ browser }) => {
  test.setTimeout(360_000);
  await scanCreatureCombatScreens(browser, 'dark', 1024);
});

test('as criaturas no combate e a Forma Selvagem passam no axe e nas conferências de layout no tema claro, no celular de 320', { tag: ['@a11y', '@MR-037'] }, async ({ browser }) => {
  test.setTimeout(360_000);
  await scanCreatureCombatScreens(browser, 'light', 320);
});

// The attack of the familiar of the Pact of the Chain (#963): its "Reação" row on its warlock's turn, the attack sheet's
// target list and done step, and the row off with its reason on its own turn, at a phone, a tablet and a computer.
async function scanChainFamiliarScreens(browser: Browser, colorScheme: 'light' | 'dark'): Promise<void> {
  const contexts = await Promise.all(
    (['Mestre Teste', 'Jogador Teste', 'E-mail Não Verificado'] as const).map((user) =>
      browser.newContext({ storageState: authStatePath(user), colorScheme, viewport: { width: 390, height: 844 } }),
    ),
  );
  const [m, p, t] = await Promise.all(contexts.map((c) => c.newPage()));
  let campaignId = '';
  try {
    await Promise.all([m.goto('/'), p.goto('/'), t.goto('/')]);
    const table = await tableForCreatureCombat(m, p, t, `Acessibilidade familiar ${Date.now()}`, { hero: 'selene', diabrete: true });
    campaignId = table.campaignId;
    // Goblin 1 stands beside the Diabrete, so that the sheet has a target within its reach.
    await beginCreatureCombat(m, table, { Selene: p, Toren: t }, { Selene: 20, Toren: 12, Diabrete: 8, 'Capitão Goblin': 5, 'Goblin 1': 4, 'Goblin 2': 3 }, {
      'Capitão Goblin': [21, 3],
      'Goblin 1': [4, 8],
      'Goblin 2': [20, 7],
    });
    await passTurnsTo(m, campaignId, 'Selene');
    await p.goto(sessionRoute(campaignId));
    await expect(p.getByRole('heading', { name: 'Sua vez, Selene' })).toBeVisible();
    await p.getByRole('tablist', { name: 'O que você joga' }).getByRole('tab', { name: /Diabrete/ }).click();
    const attack = p.getByRole('button', { name: /^Atacar com .+ como reação: Diabrete$/ }).first();
    await expect(p.getByText('Na vez de Selene, o familiar só ataca, com a reação.')).toBeVisible();
    await expect(attack).not.toHaveAttribute('aria-disabled', 'true');
    const scanWidths = async (screen: string, shown: Locator = attack) => {
      for (const width of [390, 768, 1280]) {
        await p.setViewportSize({ width, height: width < 768 ? 844 : 800 });
        await expect(shown).toBeVisible();
        await expectScreenPasses(p, `${screen} (${colorScheme}, ${width}px)`);
      }
      await p.setViewportSize({ width: 390, height: 844 });
    };
    await scanWidths('O familiar na vez da bruxa, a linha Reação acesa');
    await attack.click();
    const sheet = p.getByRole('dialog', { name: /como reação: Diabrete$/ });
    await viaTargetList(p, sheet);
    const goblin = sheet.locator('label', { hasText: 'Goblin 1' });
    await scanWidths('O ataque do familiar, a lista de alvos', goblin);
    await goblin.click();
    // A natural 1 always misses: the sheet goes straight to its done step.
    await sheet.getByRole('button', { name: 'Digitar o resultado' }).click();
    await sheet.getByLabel(/Role 1d20/).fill('1');
    await sheet.getByRole('button', { name: 'Confirmar 1' }).click();
    const done = sheet.getByText('Um ataque seu e a reação do familiar foram usados.');
    await scanWidths('O ataque do familiar, feito', done);
    await sheet.getByRole('button', { name: 'Voltar à sua vez' }).click();
    await expect(sheet).toBeHidden();
    await expect(attack).toHaveAttribute('aria-disabled', 'true');
    await scanWidths('O familiar na vez da bruxa, a reação já usada', p.getByText('Reação já usada').first());
    await passTurnsToAndWait(m, campaignId, 'Diabrete', p);
    await expect(p.getByText('Só na vez de Selene').first()).toBeVisible();
    await expect(attack).toHaveAttribute('aria-disabled', 'true');
    await scanWidths('O familiar na própria vez, a linha Reação apagada');

    // The next round: the familiar has its reaction back, and Selene's action goes on an attack of her own.
    const enc = await passTurnsToAndWait(m, campaignId, 'Selene', p);
    const id = (label: string) => enc.combatants.find((c) => c.label === label)!.id;
    const options = await callRPC(p, 'meurpg.play.v1.CombatService/GetTurnOptions', { campaignId, encounterId: enc.id, combatantId: id('Selene') });
    expect(options.ok(), await options.text()).toBeTruthy();
    const dagger = ((await options.json()) as { options: { attacks: { attack: { key: string } }[] } }).options.attacks[0].attack.key;
    await waitForEncounterRevision(
      p,
      await combatRPC(p, 'RollAttack', { campaignId, encounterId: enc.id, attackerId: id('Selene'), attackKey: dagger, targetId: id('Goblin 1'), idempotencyKey: crypto.randomUUID(), d20Face: 1 }),
    );
    await p.getByRole('tablist', { name: 'O que você joga' }).getByRole('tab', { name: /Diabrete/ }).click();
    await expect(attack).toHaveAttribute('aria-disabled', 'true');
    await scanWidths('O familiar sem ataque da bruxa nesta ação', p.getByText('Selene não tem mais ataques nesta ação').first());
  } finally {
    if (campaignId) {
      await endOpenSessionRPC(m, campaignId);
    }
    await Promise.all(contexts.map((c) => c.close()));
  }
}

for (const [colorScheme, theme] of [['light', 'claro'], ['dark', 'escuro']] as const) {
  test(`o ataque do familiar do Pacto da Corrente passa no axe e nas conferências de layout no tema ${theme}`, { tag: ['@a11y', '@MR-037'] }, async ({ browser }) => {
    test.setTimeout(360_000);
    await scanChainFamiliarScreens(browser, colorScheme);
  });
}

// The sheet of a druid in a Wild Shape form with no session open (584-06 card 9): the form with its pool and no time, both buttons off
// and the line that says why. The form is taken in a combat; the session ends, and the sheet reads it from its own small read.
async function scanWildShapeSheetWithoutSession(browser: Browser, colorScheme: 'light' | 'dark', width: number): Promise<void> {
  const viewport = { width, height: width >= 768 ? 900 : 844 };
  const where = `(${colorScheme === 'dark' ? 'dark' : 'light'}, ${width}px)`;
  const contexts = await Promise.all(
    (['Mestre Teste', 'Jogador Teste', 'E-mail Não Verificado'] as const).map((user) => browser.newContext({ storageState: authStatePath(user), colorScheme, viewport })),
  );
  const [m, p, t] = await Promise.all(contexts.map((c) => c.newPage()));
  let campaignId = '';
  try {
    await Promise.all([m.goto('/'), p.goto('/'), t.goto('/')]);
    const table = await tableForCreatureCombat(m, p, t, `Acessibilidade forma sem sessão ${Date.now()}`);
    campaignId = table.campaignId;
    await beginCreatureCombat(m, table, { Sálvia: p, Toren: t }, { Toren: 20, Sálvia: 13, 'Capitão Goblin': 5, 'Goblin 1': 4, 'Goblin 2': 4 });
    await passTurnsTo(m, campaignId, 'Sálvia');
    await p.goto(sessionRoute(campaignId));
    await openActionTab(p, 'Druida');
    await tapAboveBar(p.getByRole('button', { name: 'Transformar: Forma Selvagem' }));
    const wild = p.getByRole('dialog', { name: 'Forma Selvagem' });
    await wild.getByLabel('Buscar fera').fill('lobo');
    await wild.locator('label', { hasText: '(Wolf)' }).click();
    await wild.getByRole('button', { name: 'Virar Lobo' }).click();
    await expect(p.getByText('Na forma de Lobo').first()).toBeVisible();
    await endOpenSessionRPC(m, campaignId);
    await p.goto(`/campaigns/${campaignId}/characters/${table.heroId}`);
    const block = p.locator('app-creatures-panel .form');
    await expect(block).toContainText('Na forma de Lobo');
    await expect(block).toContainText('Só durante um combate ou uma sessão.');
    await expect(block).not.toContainText(/restantes|rodadas?/);
    await expectScreenPasses(p, `A ficha da forma sem sessão aberta ${where}`);
  } finally {
    if (campaignId) {
      await endOpenSessionRPC(m, campaignId).catch(() => undefined);
    }
    await Promise.all(contexts.map((c) => c.close()));
  }
}

test('a ficha da Forma Selvagem sem sessão aberta passa no axe e nas conferências de layout no tema claro, no desktop', { tag: ['@a11y', '@MR-037'] }, async ({ browser }) => {
  test.setTimeout(240_000);
  await scanWildShapeSheetWithoutSession(browser, 'light', 1280);
});

test('a ficha da Forma Selvagem sem sessão aberta passa no axe e nas conferências de layout no tema escuro, no celular', { tag: ['@a11y', '@MR-037'] }, async ({ browser }) => {
  test.setTimeout(240_000);
  await scanWildShapeSheetWithoutSession(browser, 'dark', 390);
});

/**
 * The bestiary (MR-042, E10-08): the list, loading and failing, a search with results, one with none, a
 * filter set, the Ogre's stat block, the "Criar NPC" dialog (a sheet on a phone), its empty-name error, the
 * confirmation after the NPC is made, the player's notice and the campaign page with its "Bestiário" panel.
 */
async function scanBestiaryScreens(browser: Browser, colorScheme: 'light' | 'dark', width: number): Promise<void> {
  const context = await browser.newContext({
    storageState: authStatePath('Mestre Teste'),
    colorScheme,
    viewport: { width, height: 900 },
  });
  const playerContext = await browser.newContext({
    storageState: authStatePath('Jogador Teste'),
    colorScheme,
    viewport: { width, height: 900 },
  });
  const page = await context.newPage();
  const player = await playerContext.newPage();
  const where = `(${colorScheme}, ${width}px)`;
  const listed = (p: Page, count: string) => expect(p.locator('.list__n')).toHaveText(count);
  try {
    await page.goto('/');
    await player.goto('/');
    const { campaignId } = await tableForMaps(page, player, `Acessibilidade bestiário ${Date.now()}`);

    // Loading: the answer is held until the scan is done.
    let release!: () => void;
    const held = new Promise<void>((resolve) => (release = resolve));
    await page.route('**/meurpg.rules.v1.ContentService/ListCreatures', async (route) => {
      await held;
      await route.continue();
    });
    await page.goto(`/campaigns/${campaignId}/bestiary`);
    await expect(page.getByText('Buscando as criaturas...')).toBeVisible();
    await expectScreenPasses(page, `Bestiário, carregando ${where}`);
    release();
    await listed(page, '334 de 334 criaturas');
    await page.unroute('**/meurpg.rules.v1.ContentService/ListCreatures');
    await expectScreenPasses(page, `Bestiário, a lista ${where}`);

    // Failing: the server does not answer.
    await page.route('**/meurpg.rules.v1.ContentService/ListCreatures', (route) =>
      route.fulfill({ status: 503, contentType: 'application/json', body: JSON.stringify({ code: 'unavailable', message: 'down' }) }),
    );
    await page.getByRole('searchbox', { name: 'Nome' }).fill('lobo');
    await expect(page.getByRole('alert')).toContainText('o servidor não respondeu');
    await expectScreenPasses(page, `Bestiário, erro ${where}`);
    await page.unroute('**/meurpg.rules.v1.ContentService/ListCreatures');
    await page.getByRole('button', { name: 'Tentar de novo' }).click();
    await listed(page, '5 de 334 criaturas');
    await expectScreenPasses(page, `Bestiário, busca "lobo" ${where}`);

    await page.getByRole('searchbox', { name: 'Nome' }).fill('xyzzy');
    await expect(page.getByText('Nenhuma criatura com “xyzzy”.')).toBeVisible();
    await expectScreenPasses(page, `Bestiário, busca sem resultado ${where}`);

    await page.getByRole('button', { name: 'Limpar a busca' }).click();
    await page.locator('select[name=type]').selectOption('dragon');
    await page.locator('select[name=size]').selectOption('huge');
    await page.locator('select[name=cr]').selectOption('11-30');
    await expect(page.getByRole('button', { name: 'Limpar filtros' }).first()).toBeVisible();
    await expectScreenPasses(page, `Bestiário, filtros ligados ${where}`);

    await page.goto(`/campaigns/${campaignId}/bestiary/ogre`);
    await expect(page.getByText('Os textos abaixo são do livro de regras (SRD 5.1), em inglês.')).toBeVisible();
    await expectScreenPasses(page, `Bestiário, a ficha do Ogro ${where}`);

    await page.getByRole('button', { name: 'Criar NPC' }).click();
    const dialog = page.getByRole('dialog', { name: 'Criar NPC' });
    await expect(dialog.getByLabel('Nome do NPC')).toBeFocused();
    await expectScreenPasses(page, `Criar NPC ${where}`);

    await dialog.getByLabel('Nome do NPC').fill('');
    await dialog.getByRole('button', { name: 'Criar NPC' }).click();
    await expect(dialog.getByText('Dê um nome ao NPC.')).toBeVisible();
    await expect(dialog.getByLabel('Nome do NPC')).toBeFocused();
    await expectScreenPasses(page, `Criar NPC, nome vazio ${where}`);

    await dialog.getByLabel('Nome do NPC').fill('Capitão bandido');
    await dialog.getByRole('button', { name: 'Criar NPC' }).click();
    await expect(page.locator('.made')).toContainText('NPC criado: Capitão bandido.');
    await expectScreenPasses(page, `Criar NPC, a confirmação ${where}`);

    await page.goto(`/campaigns/${campaignId}/prep`);
    const panel = page.getByRole('link', { name: /^Bestiário/ });
    await panel.scrollIntoViewIfNeeded();
    await expect(panel).toBeVisible();
    await expectScreenPasses(page, `Campanha com o painel Bestiário ${where}`);

    // A player: no panel on the campaign page, and a calm notice on the page itself.
    await player.goto(`/campaigns/${campaignId}/bestiary`);
    await expect(player.getByText('Só o mestre usa o bestiário da campanha.')).toBeVisible();
    await expectScreenPasses(player, `Bestiário, o aviso do jogador ${where}`);
  } finally {
    await context.close();
    await playerContext.close();
  }
}

test('o bestiário passa no axe e nas conferências de layout no tema claro, no desktop', { tag: ['@a11y', '@MR-042'] }, async ({ browser }) => {
  test.setTimeout(300_000);
  await scanBestiaryScreens(browser, 'light', 1280);
});

test('o bestiário passa no axe e nas conferências de layout no tema escuro, no celular', { tag: ['@a11y', '@MR-042'] }, async ({ browser }) => {
  test.setTimeout(300_000);
  await scanBestiaryScreens(browser, 'dark', 390);
});

test('o bestiário passa no axe e nas conferências de layout no tema escuro, no desktop de 1024', { tag: ['@a11y', '@MR-042'] }, async ({ browser }) => {
  test.setTimeout(300_000);
  await scanBestiaryScreens(browser, 'dark', 1024);
});

test('o bestiário passa no axe e nas conferências de layout no tema claro, no celular de 320', { tag: ['@a11y', '@MR-042'] }, async ({ browser }) => {
  test.setTimeout(300_000);
  await scanBestiaryScreens(browser, 'light', 320);
});

/**
 * Monsters in the combat and the encounter builder (MR-042, MR-043, RN-29; E10-08 states 4 to 9, E10-09): the bestiary rows with
 * "Pôr no combate" and its sheet (with a combat in preparation, one to start, and the error), the master's order with the
 * monsters, what a player sees, the end-of-combat XP by each ND; the builder (empty, filled, above high, an NPC in the party, a
 * failed measure), "Pôr um NPC no grupo", "Gerar encontro" with "Trocar", "Guardar no ponto de batalha" (and the question in place),
 * and "Começar este combate" on the session with "Iniciar combate" filled. The sheets are drawn at 320 x 568 on the narrowest phone.
 */
async function scanMonsterScreens(browser: Browser, colorScheme: 'light' | 'dark', width: number): Promise<void> {
  const height = width === 320 ? 568 : 900;
  const context = await browser.newContext({ storageState: authStatePath('Mestre Teste'), colorScheme, viewport: { width, height } });
  const playerContext = await browser.newContext({ storageState: authStatePath('Jogador Teste'), colorScheme, viewport: { width, height } });
  const m = await context.newPage();
  const p = await playerContext.newPage();
  const where = `(${colorScheme}, ${width}px)`;
  try {
    await m.goto('/');
    await p.goto('/');
    const table = await tableForCombat(m, p, `Acessibilidade monstros ${Date.now()}`);
    const campaignId = table.campaignId;
    const battle = await createPointRPC(m, campaignId, table.mapId, { kind: 'BATTLE', name: 'Emboscada na ponte', xBp: 3000, yBp: 3000, revealed: true });
    const ruins = await createPointRPC(m, campaignId, table.mapId, { kind: 'BATTLE', name: 'Ruínas do forte', xBp: 7000, yBp: 3000, revealed: true });
    const orin = await createCharacterRPC(m, campaignId, {
      kind: 'CHARACTER_KIND_STORY',
      name: 'Orin, o guia',
      sheet: { basic: { hitPointsMax: 9, armorClass: 10, speedFt: 25, attackBonus: 0, damage: '1d4', description: '' } },
    });
    expect(orin.ok(), await orin.text()).toBeTruthy();

    // "Pôr no combate" from the list, with no combat open: the sheet starts one.
    await m.goto(`/campaigns/${campaignId}/bestiary`);
    await m.getByRole('searchbox', { name: 'Nome' }).fill('bandit');
    await expect(m.locator('.list__n')).toContainText('de 334 criaturas');
    await expectScreenPasses(m, `Bestiário com "Pôr no combate" ${where}`);
    await m.getByRole('button', { name: 'Pôr no combate: Bandido' }).click();
    const sheet = m.getByRole('dialog', { name: 'Pôr no combate' });
    await expect(sheet.locator('.readonly')).toHaveText('Nenhum combate aberto');
    await expectScreenPasses(m, `Pôr no combate, sem combate aberto ${where}`);
    await sheet.getByRole('button', { name: 'Mais um Bandido' }).click();
    await sheet.locator('.seg__item', { hasText: 'Rolar' }).click();
    await expectScreenPasses(m, `Pôr no combate, três e rolar ${where}`);
    await sheet.getByRole('button', { name: 'Cancelar' }).click();

    // A combat in preparation: the sheet reads it.
    // eslint-disable-next-line meurpg/rpc-revision-wait -- the master is on the bestiary, which has no combat view to show a revision: the sheet reads the combat when it opens.
    let enc = await startEncounterRPC(m, table, [{ characterId: table.goblinId, count: 1, hidden: false }]);
    await m.getByRole('button', { name: 'Pôr no combate: Bandido' }).click();
    await expect(sheet.locator('.readonly')).toHaveText('Emboscada na estrada · em preparação');
    await sheet.getByRole('button', { name: 'Mais um Bandido' }).click();
    await sheet.getByRole('button', { name: 'Mais um Bandido' }).click();
    await expectScreenPasses(m, `Pôr no combate, em preparação ${where}`);
    // A refusal says it in words.
    await m.route('**/meurpg.play.v1.CombatService/AddMonsters', (route) =>
      route.fulfill({ status: 400, contentType: 'application/json', body: JSON.stringify({ code: 'invalid_argument', message: 'a combat has at most 40 combatants' }) }),
    );
    await sheet.getByRole('button', { name: 'Pôr 3 no combate' }).click();
    await expect(sheet.getByRole('alert')).toContainText('40 combatentes');
    await expectScreenPasses(m, `Pôr no combate, recusado ${where}`);
    await m.unroute('**/meurpg.play.v1.CombatService/AddMonsters');
    await sheet.getByRole('button', { name: 'Pôr 3 no combate' }).click();
    await expect(m.locator('.put-done')).toContainText('Entraram no combate');
    await expectScreenPasses(m, `Bestiário, o aviso dos monstros ${where}`);

    // The combat under way: the master's order with the monsters, the player's with the word of the state.
    for (const c of (await getEncounterRPC(m, campaignId)).combatants) {
      enc = await combatRPC(m, 'SubmitInitiative', { campaignId, encounterId: enc.id, combatantId: c.id, d20Face: 10 });
    }
    enc = await combatRPC(m, 'BeginCombat', { campaignId, encounterId: enc.id });
    const second = enc.combatants.find((c) => c.label === 'Bandido 2')!;
    await combatRPC(m, 'SetCombatantHidden', { campaignId, encounterId: enc.id, combatantId: second.id, hidden: false });
    await openSessionPage(m, campaignId);
    await openOrderRow(m, 'Bandido 3');
    await m.getByRole('button', { name: 'Mais ações para Bandido 3' }).click();
    await expect(m.getByRole('menuitem', { name: /ND 1\/8/ })).toBeVisible();
    await m.keyboard.press('Escape');
    await expectScreenPasses(m, `Combate com monstros, a ordem do mestre ${where}`);
    await openSessionPage(p, campaignId);
    await expect(p.getByText('Bandido', { exact: true }).first()).toBeVisible(); // shown alone, "Bandido 2" is plain "Bandido"
    await expectScreenPasses(p, `Combate com monstros, o jogador ${where}`);

    // They fall and the combat ends: the XP by each ND.
    const now = await getEncounterRPC(m, campaignId);
    for (const c of now.combatants.filter((x) => x.kind !== 'COMBATANT_KIND_PLAYER')) {
      await combatRPC(m, 'AdjustCombatantHitPoints', { campaignId, encounterId: enc.id, combatantId: c.id, damage: 999 });
    }
    await combatRPC(m, 'EndEncounter', { campaignId, encounterId: enc.id });
    await m.goto(`/campaigns/${campaignId}/session`);
    await expect(m.getByRole('region', { name: 'Experiência do combate' }).locator('.kind').first()).toContainText('ND 1/8');
    await expectScreenPasses(m, `Fim do combate, o XP por ND ${where}`);

    // The builder: empty, then filled, above high, with an NPC, and a failed measure.
    await m.goto(`/campaigns/${campaignId}/encounters`);
    await expect(m.locator('.head-xp')).toContainText('Baixa · 0 de');
    await expectScreenPasses(m, `Encontros, vazio ${where}`);
    const add = async (search: string, namePt: string) => {
      await m.getByRole('combobox', { name: 'Adicionar criatura' }).fill(search);
      await expect(m.getByRole('option').first()).toBeVisible();
      await expectScreenPasses(m, `Encontros, a busca de "${search}" ${where}`);
      await m.getByRole('option').filter({ has: m.locator('.pick__pt', { hasText: new RegExp(`^${namePt}$`) }) }).first().click();
    };
    await add('goblin', 'Goblin');
    await add('ogre', 'Ogro');
    await m.getByRole('button', { name: 'Mais um Ogro' }).click();
    await expect(m.locator('.total__n')).toContainText('950 XP');
    await expectScreenPasses(m, `Encontros, montado ${where}`);
    for (let i = 0; i < 4; i++) {
      await m.getByRole('button', { name: 'Mais um Ogro' }).click();
    }
    await expect(m.locator('.head-xp')).toContainText('Acima de alta');
    await expectScreenPasses(m, `Encontros, ${await m.locator('.head-xp').innerText()} ${where}`);

    await m.getByRole('button', { name: 'Pôr um NPC no grupo' }).click();
    const npc = m.getByRole('dialog', { name: 'Pôr um NPC no grupo' });
    await expect(npc.locator('.budget__n')).toContainText('Baixa');
    await expectScreenPasses(m, `Pôr um NPC no grupo ${where}`);
    await npc.getByRole('radio', { name: 'Só um nome' }).check({ force: true });
    await npc.getByRole('button', { name: 'Pôr no grupo' }).click();
    await expect(npc.getByText('Dê um nome ao NPC do grupo.')).toBeVisible();
    await expectScreenPasses(m, `Pôr um NPC no grupo, sem nome ${where}`);
    await npc.getByRole('radio', { name: /Orin, o guia/ }).check({ force: true });
    await npc.getByRole('button', { name: 'Pôr no grupo' }).click();
    await expect(m.locator('.chip', { hasText: 'Orin, o guia' })).toBeVisible();
    await expectScreenPasses(m, `Encontros, com um NPC no grupo ${where}`);

    await m.getByRole('button', { name: 'Gerar encontro' }).click();
    const gen = m.getByRole('dialog', { name: 'Gerar encontro' });
    await expect(gen.locator('.res__seed')).toContainText('Semente');
    await expectScreenPasses(m, `Gerar encontro ${where}`);
    await gen.locator('.line').first().getByRole('button', { name: /^Trocar criatura/ }).click();
    await expect(gen.locator('.swap__opt').first()).toBeVisible();
    await gen.locator('.swap__opt').first().click();
    await expectScreenPasses(m, `Trocar criatura ${where}`);
    await m.getByRole('button', { name: /^Trocar por/ }).click();
    await gen.getByRole('button', { name: 'Usar este encontro' }).click();

    // "Guardar no ponto de batalha": free, the question in place, and the empty point list of another map.
    await m.getByRole('button', { name: 'Guardar no ponto de batalha' }).click();
    const save = m.getByRole('dialog', { name: 'Guardar no ponto de batalha' });
    await expect(save.locator('.pt').first()).toBeVisible();
    await expectScreenPasses(m, `Guardar no ponto de batalha ${where}`);
    await save.locator('.pt', { hasText: 'Emboscada na ponte' }).click();
    await save.getByRole('button', { name: 'Guardar no ponto de batalha' }).click();
    await expect(m.locator('.mr-notice--success')).toContainText('Encontro guardado em “Emboscada na ponte”.');
    await expectScreenPasses(m, `Encontros, guardado ${where}`);
    await m.getByRole('button', { name: 'Guardar no ponto de batalha' }).click();
    await save.locator('.pt', { hasText: 'Emboscada na ponte' }).click();
    await save.getByRole('button', { name: 'Guardar no ponto de batalha' }).click();
    await expect(save.getByText('Trocar o encontro guardado?')).toBeVisible();
    await expectScreenPasses(m, `Guardar, a pergunta no lugar ${where}`);
    await save.getByRole('button', { name: 'Voltar' }).click();
    await save.getByRole('button', { name: 'Cancelar' }).click();

    // A failed measure.
    await m.route('**/meurpg.play.v1.EncounterService/EvaluateEncounter', (route) =>
      route.fulfill({ status: 503, contentType: 'application/json', body: JSON.stringify({ code: 'unavailable', message: 'down' }) }),
    );
    await m.locator('app-count-stepper button[aria-label^="Mais um"]').first().click();
    await expect(m.getByRole('alert').first()).toContainText('o servidor não respondeu');
    await expectScreenPasses(m, `Encontros, medição que falhou ${where}`);
    await m.unroute('**/meurpg.play.v1.EncounterService/EvaluateEncounter');

    // The session: the card of the point and "Iniciar combate" filled from it.
    await keepTwoKinds(m, campaignId, ruins);
    await openSessionPage(m, campaignId, 'mapa');
    // The ended combat is still on the page: back to the session, where the launch and the saved encounter are.
    await m.getByRole('button', { name: 'Voltar à sessão' }).click();
    await showMapTool(m, 'Encontros');
    const card = m.locator('.enc', { hasText: 'Emboscada na ponte' });
    await expect(card).toBeVisible();
    await expectScreenPasses(m, `Sessão, o encontro guardado ${where}`);
    await card.getByRole('button', { name: 'Começar este combate' }).click();
    const start = m.getByRole('dialog', { name: 'Iniciar combate' });
    await expect(start.getByTestId('monster-kind').first()).toBeVisible();
    await expect(start.getByRole('button', { name: 'Iniciar combate' })).toBeEnabled();
    await expectScreenPasses(m, `Começar este combate, o Iniciar combate preenchido ${where}`);
    await start.getByRole('button', { name: 'Cancelar' }).click();
    await scanStartKindStates(m, 'Ruínas do forte', where);
    expect(battle).not.toBe('');

    // A player: the builder is the master's.
    await p.goto(`/campaigns/${campaignId}/encounters`);
    await expect(p.getByText('Só o mestre monta encontros.')).toBeVisible();
    await expectScreenPasses(p, `Encontros, o aviso do jogador ${where}`);
  } finally {
    await context.close();
    await playerContext.close();
  }
}

test('os monstros e os encontros passam no axe e nas conferências de layout no tema claro, no desktop', { tag: ['@a11y', '@MR-042', '@MR-043'] }, async ({ browser }) => {
  test.setTimeout(600_000);
  await scanMonsterScreens(browser, 'light', 1280);
});

test('os monstros e os encontros passam no axe e nas conferências de layout no tema escuro, no celular', { tag: ['@a11y', '@MR-042', '@MR-043'] }, async ({ browser }) => {
  test.setTimeout(600_000);
  await scanMonsterScreens(browser, 'dark', 390);
});

test('os monstros e os encontros passam no axe e nas conferências de layout no tema escuro, no desktop de 1024', { tag: ['@a11y', '@MR-042', '@MR-043'] }, async ({ browser }) => {
  test.setTimeout(600_000);
  await scanMonsterScreens(browser, 'dark', 1024);
});

test('os monstros e os encontros passam no axe e nas conferências de layout no tema claro, no celular de 320', { tag: ['@a11y', '@MR-042', '@MR-043'] }, async ({ browser }) => {
  test.setTimeout(600_000);
  await scanMonsterScreens(browser, 'light', 320);
});

test('os monstros e os encontros passam no axe e nas conferências de layout no tema escuro, no celular de 320', { tag: ['@a11y', '@MR-042', '@MR-043'] }, async ({ browser }) => {
  test.setTimeout(600_000);
  await scanMonsterScreens(browser, 'dark', 320);
});

/** The master's legendary offers and the Parry switch: the Legendary Resistance window of a stunned dragon, its legendary-actions
 * card (open, folded, spent), the master-only log line, the "Aparar" menu entry and window, and the player's neutral "Esperando o mestre".
 * Each screen is judged at 390, 768 and 1280 px; E2E_SHOTS_DIR, when set, also saves the screenshots (legendary-support.ts). */
async function scanLegendaryScreens(browser: Browser, colorScheme: 'light' | 'dark'): Promise<void> {
  const viewport = { width: 1280, height: 1100 };
  const master = await browser.newContext({ storageState: authStatePath('Mestre Teste'), colorScheme, viewport, ...shotScale });
  const player = await browser.newContext({ storageState: authStatePath('Jogador Teste'), colorScheme, viewport, ...shotScale });
  const m = await master.newPage();
  const p = await player.newPage();
  let campaignId = '';
  try {
    await m.goto('/');
    await p.goto('/');
    const fight = await beginLegendaryFight(m, p, `Acessibilidade lendárias ${Date.now()}`);
    campaignId = fight.campaignId;
    await openSessionPage(m, campaignId);
    await openSessionPage(p, campaignId);
    await legendaryScreens(m, p, colorScheme, expectScreenPasses, fight);
  } finally {
    if (campaignId) {
      await endOpenSessionRPC(m, campaignId);
    }
    await master.close();
    await player.close();
  }
}

test('as ofertas lendárias e o Aparar passam no axe e nas conferências de layout no tema claro, em 390, 768 e 1280', { tag: ['@a11y', '@PM-04', '@RN-10'] }, async ({ browser }) => {
  test.setTimeout(400_000);
  await scanLegendaryScreens(browser, 'light');
});

test('as ofertas lendárias e o Aparar passam no axe e nas conferências de layout no tema escuro, em 390, 768 e 1280', { tag: ['@a11y', '@PM-04', '@RN-10'] }, async ({ browser }) => {
  test.setTimeout(400_000);
  await scanLegendaryScreens(browser, 'dark');
});

/** The master's Recharge and uses-per-day screens (#556): one test per screen and theme, each on its own Vrock fight (Esporos, Recharge 6;
 * Guincho atordoante, 1/day), the state reached through the API, then checked (axe and layout) and saved at 390, 768 and 1280 px
 * (E2E_SHOTS_DIR). */
async function rechargeScreen(browser: Browser, colorScheme: 'light' | 'dark', screen: (s: RechargeScreen) => Promise<void>): Promise<void> {
  const { m, p, close } = await pagesFor(browser, colorScheme, 1280);
  try {
    const fight = await beginVrockFight(m, p, 'Acessibilidade recarga');
    const acts = fight.card.locator('app-creature-actions');
    const everyWidth = async (page: Page, name: string, what: string, at?: () => Locator, where: 'turn' | 'order' | 'stay' = 'turn') => {
      for (const width of WIDTHS) {
        await page.setViewportSize(viewportOf(width));
        // The order is its own tab on a phone: its screen opens the row there, every other screen is the turn's.
        if (where === 'order') {
          await openOrderRow(page, fight.label);
        } else if (where === 'turn') {
          await openTurn(page);
        }
        await expectScreenPasses(page, `${what} (${colorScheme}, ${width}px)`);
        await shoot(page, name, width, colorScheme, at?.());
      }
    };
    await screen({ m, p, fight, acts, everyWidth });
  } finally {
    await close();
  }
}

type RechargeScreen = {
  m: Page;
  p: Page;
  fight: Awaited<ReturnType<typeof beginVrockFight>>;
  acts: Locator;
  everyWidth: (page: Page, name: string, what: string, at?: () => Locator, where?: 'turn' | 'order' | 'stay') => Promise<void>;
};

/** Where the d6 notice of the turn's start stands, in a fight without a map (the chips are the NPC's "O que ele já usou neste turno").
 * From 1280 px the chips are at the top of the rail's "Turno" and the notice is in the card, above "Outras ações", on the screen with
 * them; below, both are in the card: chips, notice, "Outras ações". The viewport is at 1280 px when it is called. */
async function expectRollNoticePlace(m: Page, fight: RechargeScreen['fight'], acts: Locator): Promise<void> {
  const name = { name: 'O que ele já usou neste turno' };
  const rail = m.getByRole('group', { name: `O ${fight.label} neste turno` });
  const rolled = fight.card.getByTestId('recharge-rolled');
  const chips = rail.getByRole('list', name);
  await expect(m.getByRole('list', name)).toHaveCount(1);
  await expect(chips).toHaveCount(1);
  await expect(fight.card.getByRole('list', name)).toHaveCount(0);
  await expect(rolled).toHaveCount(1);
  // One scroll, from the top of the page, that brings the notice to the middle.
  await m.evaluate(() => window.scrollTo(0, 0));
  await rolled.evaluate((el) => el.scrollIntoView({ block: 'center' }));
  const at = () => m.evaluate(() => {
    const el = document.querySelector('[data-testid="recharge-rolled"]');
    return `t=${Math.round(performance.now())} y=${Math.round(window.scrollY)} h=${document.documentElement.scrollHeight} notice=${Math.round(el?.getBoundingClientRect().y ?? -1)}`;
  });
  const first = await at();
  await m.waitForTimeout(3000);
  const seen = await m.evaluate(() => (window as unknown as { __seen: string[] }).__seen);
  console.log(`PLACE first ${first} || later ${await at()} || ${seen.slice(-40).join(' ;; ')}`);
  await expect(chips).toBeInViewport({ ratio: 1 });
  await expect(rolled).toBeInViewport({ ratio: 1 });
  const [bar, used, notice, others] = await Promise.all([m.locator('app-combat-bar').boundingBox(), chips.boundingBox(), rolled.boundingBox(), acts.boundingBox()]);
  for (const box of [used!, notice!]) {
    expect(box.y).toBeGreaterThanOrEqual(bar!.y + bar!.height); // not under the sticky bar of the fight
    expect(Math.round(box.y + box.height)).toBeLessThanOrEqual(viewportOf(1280).height);
  }
  expect(notice!.y).toBeLessThan(others!.y);
  for (const width of [390, 768] as const) {
    await m.setViewportSize(viewportOf(width));
    await openTurn(m);
    await expect(rail).toHaveCount(0);
    const inCard = fight.card.getByRole('list', name);
    await expect(inCard).toHaveCount(1);
    const boxes = await Promise.all([inCard.boundingBox(), rolled.boundingBox(), acts.boundingBox()]);
    expect(boxes[1]!.y).toBeGreaterThan(boxes[0]!.y);
    expect(boxes[1]!.y).toBeLessThan(boxes[2]!.y);
  }
}

for (const [colorScheme, theme] of [['light', 'claro'], ['dark', 'escuro']] as const) {
  const tags = { tag: ['@a11y', '@MR-012', '@RN-20', '@RN-29'] };
  test(`a recarga e os usos por dia passam no axe e nas conferências de layout no tema ${theme}: as ações prontas, a 390, 768 e 1280 px`, tags, async ({ browser }) => {
    test.setTimeout(240_000);
    await rechargeScreen(browser, colorScheme, async ({ m, fight, acts, everyWidth }) => {
      await expect(acts.getByText('Pronta')).toBeVisible();
      await expect(acts.getByText('1 de 1')).toBeVisible();
      await everyWidth(m, 'recarga-pronta', 'Recarga: as ações prontas', () => acts);
      expect(fight.label).toBeTruthy();
    });
  });
  test(`a recarga e os usos por dia passam no axe e nas conferências de layout no tema ${theme}: Esporos gasta no turno, com o "Usar" tracejado e o motivo, a 390, 768 e 1280 px`, tags, async ({ browser }) => {
    test.setTimeout(240_000);
    await rechargeScreen(browser, colorScheme, async ({ m, fight, acts, everyWidth }) => {
      await useCreatureActionRPC(m, fight, 'spores');
      await m.reload();
      await openSessionPage(m, fight.campaignId);
      const spores = acts.locator('li.act').filter({ hasText: 'Esporos' });
      await expect(spores.getByText('Gasta')).toBeVisible();
      // The recharge keeps it off, so its reason is the one told; the spent action alone would leave "Usar" on.
      await expect(spores.getByText(/Volta com 6 no d6 que o app rola no começo de cada turno do/)).toBeVisible();
      await expect(spores.getByRole('button', { name: /^Usar Esporos/ })).toHaveAttribute('aria-disabled', 'true');
      await everyWidth(m, 'recarga-gasta', 'Recarga: Esporos gasta no turno', () => spores);
    });
  });
  test(`a recarga e os usos por dia passam no axe e nas conferências de layout no tema ${theme}: a rolagem do d6 no começo do turno, a 390, 768 e 1280 px`, tags, async ({ browser }) => {
    test.setTimeout(240_000);
    await rechargeScreen(browser, colorScheme, async ({ m, fight, acts, everyWidth }) => {
      await useCreatureActionRPC(m, fight, 'spores');
      await m.addInitScript(() => {
        const w = window as unknown as { __seen: string[] };
        w.__seen = [];
        const say = (what: string) => w.__seen.push(`${Math.round(performance.now())} ${what}`);
        const name = (n: Node | null) => {
          const el = n instanceof Element ? n : (n?.parentElement ?? null);
          return el ? `${el.tagName.toLowerCase()}${el.id ? '#' + el.id : ''}.${String(el.getAttribute('class') ?? '').split(' ').slice(0, 2).join('.')}` : '?';
        };
        new PerformanceObserver((list) => {
          for (const e of list.getEntries() as unknown as { startTime: number; sources: { node: Node | null; previousRect: DOMRect; currentRect: DOMRect }[] }[]) {
            say(`shift@${Math.round(e.startTime)} ${e.sources.map((x) => `${name(x.node)} ${Math.round(x.previousRect.y)}>${Math.round(x.currentRect.y)}`).join(' | ')}`);
          }
        }).observe({ type: 'layout-shift', buffered: true });
        document.addEventListener('focusin', (e) => say(`focus ${name(e.target as Node)} y=${Math.round(window.scrollY)}`));
        document.addEventListener('scroll', () => say(`scroll y=${Math.round(window.scrollY)} h=${document.documentElement.scrollHeight}`), { passive: true });
      });
      const cdp = await m.context().newCDPSession(m);
      await cdp.send('Emulation.setCPUThrottlingRate', { rate: 4 });
      await fight.nextTurn();
      const rolled = m.getByTestId('recharge-rolled');
      await expect(rolled).toContainText(/rolou \d no d6\./);
      const spores = acts.locator('li.act').filter({ hasText: 'Esporos' });
      // The d6 is the server's and random: whichever face came, the whole state is asserted, the same lines for both results.
      const recharged = !/não recarregou/.test((await rolled.textContent()) ?? '');
      await expect(rolled).toHaveClass(recharged ? /mr-notice--success/ : /mr-notice--neutral/);
      await expect(rolled).toContainText(recharged ? /Esporos recarregou\./ : /Esporos não recarregou \(precisa de 6\)\./);
      await expect(spores.getByText(recharged ? 'Pronta' : 'Gasta')).toBeVisible();
      await expect(spores.getByText(recharged ? 'Gasta' : 'Pronta')).toHaveCount(0);
      await expect(spores.getByText(/Volta com 6 no d6 que o app rola no começo de cada turno do/)).toHaveCount(recharged ? 0 : 1);
      expect((await spores.getByRole('button', { name: /^Usar Esporos/ }).getAttribute('aria-disabled')) === 'true').toBe(!recharged);
      await expectRollNoticePlace(m, fight, acts);
      await everyWidth(m, 'recarga-comeco-do-turno', 'Recarga: a rolagem no começo do turno', () => rolled);
    });
  });
  test(`a recarga e os usos por dia passam no axe e nas conferências de layout no tema ${theme}: Guincho atordoante sem usos hoje, a 390, 768 e 1280 px`, tags, async ({ browser }) => {
    test.setTimeout(240_000);
    await rechargeScreen(browser, colorScheme, async ({ m, fight, acts, everyWidth }) => {
      await useCreatureActionRPC(m, fight, 'stunning-screech');
      await fight.nextTurn();
      const screech = acts.locator('li.act').filter({ hasText: 'Guincho atordoante' });
      await expect(screech.getByText('0 de 1')).toBeVisible();
      await expect(screech.getByText(`Sem usos hoje. O ${fight.label} tem de novo no próximo combate.`)).toBeVisible();
      // Scrolled to the state it is named for: the list from the card's first header to the whole row, its uses and its reason.
      await everyWidth(m, 'usos-por-dia-sem-usos', 'Usos por dia: sem usos hoje', () => acts.locator('.acts__list'));
    });
  });
  test(`a recarga e os usos por dia passam no axe e nas conferências de layout no tema ${theme}: os limites na linha da ordem e a jogadora que não os lê, a 390, 768 e 1280 px`, tags, async ({ browser }) => {
    test.setTimeout(240_000);
    await rechargeScreen(browser, colorScheme, async ({ m, p, fight, everyWidth }) => {
      await useCreatureActionRPC(m, fight, 'spores');
      await fight.nextTurn();
      await useCreatureActionRPC(m, fight, 'stunning-screech');
      await openOrderRow(m, fight.label);
      const lines = m.getByTestId('order-limit');
      await expect(lines).toHaveCount(2);
      await expect(lines.filter({ hasText: /Esporos · Recarga 6 · (pronta|gasta)/ })).toHaveCount(1);
      await expect(lines.filter({ hasText: 'Guincho atordoante · 1/dia · 0 de 1' })).toHaveCount(1);
      await everyWidth(m, 'ordem-limites', 'Recarga: os limites na linha da ordem', () => lines.first(), 'order');
      // A player reads nothing of it: no state, no uses, no roll, no "Outras ações".
      await p.reload();
      await openSessionPage(p, fight.campaignId);
      // Searched where the master's card writes them, never in the whole page: its session bar reads "desde 14:03" (a "de 1" in the
      // afternoon) and the player's own hit points read "24 de 24". The Vrock's row of the order and the combat view are the
      // places; the uses are the master's "N de M" (the same shape) in the Vrock's row and the elements that carry them.
      const area = p.locator('app-combat-view');
      const vrockRow = p.locator('li.row').filter({ hasText: fight.label });
      await expect(vrockRow).toBeVisible();
      await expect(area).toContainText(fight.label); // the area is the combat the player reads, so its silence on the limits means something
      for (const word of ['Outras ações', 'Pronta', 'Gasta', 'no d6', 'Recarga', 'Esporos', 'Guincho']) {
        await expect(area).not.toContainText(word);
      }
      await expect(vrockRow).not.toContainText(/\d+ de \d+/);
      for (const mine of ['app-creature-actions', '[data-testid="order-limit"]', '[data-testid="recharge-rolled"]', '.act__uses']) {
        await expect(p.locator(mine)).toHaveCount(0);
      }
      await everyWidth(p, 'jogador-sem-limites', 'Recarga: a jogadora não lê os limites', undefined, 'stay');
    });
  });
  test(`a recarga e os usos por dia passam no axe e nas conferências de layout no tema ${theme}: a ficha da criatura lenta e a que não pôde ser lida, a 390, 768 e 1280 px`, tags, async ({ browser }) => {
    test.setTimeout(240_000);
    await rechargeScreen(browser, colorScheme, async ({ m, fight, everyWidth }) => {
      let release: () => void = () => undefined;
      const held = new Promise<void>((resolve) => (release = resolve));
      await m.route('**/meurpg.rules.v1.ContentService/GetCreature', async (route) => {
        await held;
        await route.abort();
      });
      await m.reload();
      await openSessionPage(m, fight.campaignId);
      const acts = () => fight.card.locator('app-creature-actions');
      await expect(fight.card.getByText('Lendo a ficha da criatura…')).toBeVisible();
      await everyWidth(m, 'ficha-lendo', 'Recarga: lendo a ficha da criatura', acts);
      release();
      await expect(fight.card.locator('.acts__live')).toContainText('Não deu para ler as outras ações da criatura.');
      await everyWidth(m, 'ficha-erro', 'Recarga: a ficha não pôde ser lida', acts);
      await m.unroute('**/meurpg.rules.v1.ContentService/GetCreature');
      const retry = fight.card.getByRole('button', { name: 'Tentar de novo' });
      await retry.focus();
      await retry.click();
      // The focus stays in the section (its heading) while the card reads again, never on the page's body.
      await expect(fight.card.getByRole('button', { name: /^Usar Esporos/ })).toBeVisible();
      await expect(m.locator('body')).not.toBeFocused();
    });
  });
  test(`a recarga e os usos por dia passam no axe e nas conferências de layout no tema ${theme}: o descanso longo devolve os usos dos NPCs, a 390, 768 e 1280 px`, tags, async ({ browser }) => {
    test.setTimeout(240_000);
    await rechargeScreen(browser, colorScheme, async ({ m, fight, everyWidth }) => {
      // The table has no NPC of its own that kept any use, so the preview's answer is the server's with one name added: what the
      // server sends is held by the leak rows (leaktest).
      await m.route('**/meurpg.play.v1.ResourceService/GetRestPreview', async (route) => {
        const res = await route.fetch();
        const body = (await res.json()) as Record<string, unknown>;
        await route.fulfill({ response: res, json: { ...body, npcsBack: [{ characterId: 'bartolo', name: 'Bartolo' }] } });
      });
      await combatRPC(m, 'EndEncounter', { campaignId: fight.campaignId, encounterId: (await getEncounterRPC(m, fight.campaignId)).id });
      await openSessionPage(m, fight.campaignId, 'grupo');
      await m.getByRole('button', { name: 'Voltar à sessão' }).click();
      const rest = m.getByRole('region', { name: 'Descanso' });
      await rest.getByRole('button', { name: 'Descanso longo' }).click();
      const question = rest.getByRole('alertdialog', { name: 'Começar o descanso longo?' });
      await expect(question).toContainText('NPCs da campanha recuperam os usos: Bartolo.');
      await everyWidth(m, 'descanso-longo-npcs', 'Recarga: o descanso longo devolve os usos dos NPCs', () => question, 'stay');
      await m.unroute('**/meurpg.play.v1.ResourceService/GetRestPreview');
    });
  });
}

// The character's page with a creature commanded by its owner's bonus action (#874): its card says how long it stays, and
// with no use of the feature left the summon sheet offers the circle of the spell slot that pays, at a phone, a tablet and
// a computer.
async function scanSlotPaidSummonScreens(browser: Browser, colorScheme: 'light' | 'dark'): Promise<void> {
  const master = await newSignedInContext(browser, 'Mestre Teste', { colorScheme, viewport: { width: 390, height: 844 } });
  const player = await newSignedInContext(browser, 'Jogador Teste', { colorScheme, viewport: { width: 390, height: 844 } });
  const m = await master.newPage();
  const p = await player.newPage();
  let campaignId = '';
  try {
    await Promise.all([m.goto('/'), p.goto('/')]);
    const table = await tableForCaster(m, p, `Criaturas espaço que paga ${Date.now()}`, 'druid');
    campaignId = table.campaignId;
    await summonCannon(m, p, campaignId, table.characterId, { uses: '1', summon: { slotMinLevel: 2, maxLive: 2 } });
    const panel = p.locator('app-creatures-panel');
    const scanWidths = async (screen: string, shown: Locator) => {
      for (const width of [390, 768, 1280]) {
        await p.setViewportSize({ width, height: width < 768 ? 844 : 800 });
        await expect(shown).toBeVisible();
        await expectScreenPasses(p, `${screen} (${colorScheme}, ${width}px)`);
      }
      await p.setViewportSize({ width: 390, height: 844 });
    };
    await scanWidths('Criaturas, o canhão e quanto tempo ele fica', panel.locator('app-creature-card .stays'));
    await panel.getByRole('button', { name: 'Canhão de Guarda' }).click();
    const sheet = p.getByRole('dialog', { name: 'Canhão de Guarda' }).or(p.locator('mat-bottom-sheet-container'));
    await expect(sheet.locator('app-slot-picker')).toBeVisible();
    await scanWidths('Invocar sem usos, o círculo do espaço que paga', sheet.getByText('Um espaço de magia pode pagar.'));
  } finally {
    if (campaignId) {
      await endOpenSessionRPC(m, campaignId);
    }
    await Promise.all([master.close(), player.close()]);
  }
}

for (const [colorScheme, theme] of [['light', 'claro'], ['dark', 'escuro']] as const) {
  test(`o cartão da criatura e a invocação paga por um espaço passam no axe e nas conferências de layout no tema ${theme}`, { tag: ['@a11y', '@MR-037'] }, async ({ browser }) => {
    test.setTimeout(240_000);
    await scanSlotPaidSummonScreens(browser, colorScheme);
  });
}
