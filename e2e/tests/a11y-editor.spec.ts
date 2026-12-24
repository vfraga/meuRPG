import { expect, type Browser, type Page, type Locator } from '@playwright/test';
import { test } from './diagnostics';
import { endOpenSessionRPC, openLive } from './live-session-support';
import { tableForMaps } from './maps-support';
import { optionRowsTable } from './option-rows-support';
import { passClassStep, tableForLevelUp } from './levelup-support';
import { pickRadio } from './move-support';
import { authStatePath, callRPC, characterRpcBody, newSignedInContext, showAllPicks } from './support';
import { campaignWithEmptyPlayer, masterCampaign } from './table-rules-support';
import { createInkBladeRPC, tableForSpells } from './spells-support';
import { bardSpells, bardWithoutInstruments, takeOutInstrumentsRPC } from './choices-support';
import { createPrerequisiteFeatsRPC } from './feat-prerequisites-support';
import { createFeatsRPC, createNightRaceRPC, createSnowSubraceRPC, tor } from './editor-races-support';
import { createFeatOptionsRPC, expectInViewport, featShotScale, featViewport, openSelect, shootFeat, type FeatOptionsTable } from './feat-options-support';
import { createEntryRPC, entryRoute, raceBody, spellBody } from './content-support';
import { classBody, createClassRPC, createSubclassRPC, halfCasterBody, listEntries } from './classes-support';
import { setSwitchesRPC } from './content-options-support';
import {
  changeGuardianSkillsRPC,
  createGuardianRPC,
  createInkBladeSubclassRPC,
  createOwlRaceRPC,
  createPlainSubclassRPC,
  createSheetRPC,
  emptyTable,
  icaroSheetBody,
  lockAndMilestone,
  masterSetsAbilityPartsRPC,
} from './table-sheet-support';
import { expectScreenPasses, open, sizeOf } from './a11y-support';
import { leaveAnyway } from './leave-support';

/**
 * "Magias" (MR-045, E10-11): the list with the filters on, a spell open (a table spell and an SRD one), a search with no
 * result, the phone's "Filtros" sheet, the failed list and a basic sheet with "Só as que posso aprender".
 */
async function scanSpellsScreens(browser: Browser, colorScheme: 'light' | 'dark', width: number, height = 900): Promise<void> {
  const masterContext = await browser.newContext({ storageState: authStatePath('Mestre Teste'), colorScheme, viewport: { width, height } });
  const context = await browser.newContext({ storageState: authStatePath('Jogador Teste'), colorScheme, viewport: { width, height } });
  const master = await masterContext.newPage();
  const page = await context.newPage();
  const where = `(${colorScheme}, ${width}px)`;
  // Under 1100 px the filters live in a sheet (a bottom sheet on a phone, a dialog from a tablet).
  const phone = width < 1100;
  try {
    await master.goto('/');
    await page.goto('/');
    const table = await tableForSpells(master, page, `Acessibilidade magias ${Date.now()}`);
    await createInkBladeRPC(master, table.campaignId);
    const url = `/campaigns/${table.campaignId}/spells`;
    const rows = page.locator('button.row');

    // Loading: the answer is held until the scan is done.
    let release!: () => void;
    const held = new Promise<void>((resolve) => (release = resolve));
    await page.route('**/meurpg.rules.v1.ContentService/ListSpells', async (route) => {
      await held;
      await route.continue();
    });
    await page.goto(url);
    await expect(page.getByText('Buscando as magias…')).toBeAttached();
    await expectScreenPasses(page, `Magias, carregando ${where}`);
    release();
    await expect(rows.first()).toBeVisible();
    await page.unroute('**/meurpg.rules.v1.ContentService/ListSpells');
    await expectScreenPasses(page, `Magias, a lista ${where}`);

    // The filters on: the class and "Só as que posso aprender" (the panel at 1280 px, the sheet on a phone).
    await page.goto(`${url}?class=class:wizard&mine=1`);
    await expect(rows.first()).toBeVisible();
    await expectScreenPasses(page, `Magias, filtros ligados ${where}`);
    if (phone) {
      await page.getByRole('button', { name: /Filtros/ }).click();
      const sheet = page.getByRole('dialog', { name: 'Filtros' });
      await expect(sheet.getByRole('button', { name: /^Ver \d+ magias$/ })).toBeVisible();
      await expectScreenPasses(page, `Magias, a folha de filtros ${where}`);
      await sheet.getByRole('button', { name: 'Fechar' }).click();
      await expect(sheet).toBeHidden();
    }

    // A spell open: the table's own, then the SRD's.
    await page.goto(`${url}?q=nanquim`);
    await rows.first().click();
    await expect(page.locator('#spell-card-title')).toHaveText('Lâmina de Nanquim');
    await expectScreenPasses(page, `Magias, uma magia da mesa ${where}`);
    await page.goto(`${url}?q=maos`);
    await rows.first().click();
    await expect(page.locator('#spell-card-title')).toHaveText('Mãos Flamejantes');
    await expectScreenPasses(page, `Magias, uma magia do SRD ${where}`);

    // No result.
    await page.goto(`${url}?q=zzz`);
    await expect(page.getByText('Nenhuma magia com “zzz”.')).toBeVisible();
    await expectScreenPasses(page, `Magias, busca sem resultado ${where}`);

    // A basic sheet with the filter on.
    await page.route('**/meurpg.rules.v1.ContentService/ListSpells', (route) =>
      (route.request().postData() ?? '').includes('characterId')
        ? route.fulfill({ status: 400, contentType: 'application/json', body: JSON.stringify({ code: 'failed_precondition', message: 'x' }) })
        : route.continue(),
    );
    await page.goto(`${url}?mine=1`);
    await expect(page.getByText('Essa ficha é básica e não tem classes que conjuram', { exact: false })).toBeVisible();
    await expectScreenPasses(page, `Magias, ficha básica ${where}`);
    await page.unroute('**/meurpg.rules.v1.ContentService/ListSpells');

    // Failing: the server does not answer.
    await page.route('**/meurpg.rules.v1.ContentService/ListSpells', (route) =>
      route.fulfill({ status: 503, contentType: 'application/json', body: JSON.stringify({ code: 'unavailable', message: 'down' }) }),
    );
    await page.goto(url);
    await expect(page.getByRole('alert')).toContainText('o servidor não respondeu');
    await expectScreenPasses(page, `Magias, erro ${where}`);
    await page.unroute('**/meurpg.rules.v1.ContentService/ListSpells');
    await page.getByRole('button', { name: 'Tentar de novo' }).click();
    await expect(rows.first()).toBeVisible();

    // The campaign page with its "Magias" panel.
    await page.goto(`/campaigns/${table.campaignId}/setup`);
    const open = page.getByRole('link', { name: 'Abrir as magias' });
    await open.scrollIntoViewIfNeeded();
    await expect(open).toBeVisible();
    await expectScreenPasses(page, `Campanha com o painel Magias ${where}`);
  } finally {
    await masterContext.close();
    await context.close();
  }
}

test('as Magias passam no axe e nas conferências de layout no tema claro, no desktop', { tag: ['@a11y', '@MR-045'] }, async ({ browser }) => {
  test.setTimeout(180_000);
  await scanSpellsScreens(browser, 'light', 1280);
});

test('as Magias passam no axe e nas conferências de layout no tema escuro, no desktop', { tag: ['@a11y', '@MR-045'] }, async ({ browser }) => {
  test.setTimeout(180_000);
  await scanSpellsScreens(browser, 'dark', 1280);
});

test('as Magias passam no axe e nas conferências de layout no tema escuro, no celular', { tag: ['@a11y', '@MR-045'] }, async ({ browser }) => {
  test.setTimeout(180_000);
  await scanSpellsScreens(browser, 'dark', 390);
});

test('as Magias passam no axe e nas conferências de layout no tema claro, no celular de 320', { tag: ['@a11y', '@MR-045'] }, async ({ browser }) => {
  test.setTimeout(180_000);
  await scanSpellsScreens(browser, 'light', 320, 568);
});

test('as Magias passam no axe e nas conferências de layout no tema claro, no tablet de 1024 (o diálogo de filtros)', { tag: ['@a11y', '@MR-045'] }, async ({ browser }) => {
  test.setTimeout(180_000);
  await scanSpellsScreens(browser, 'light', 1024, 768);
});

/**
 * The class and subclass editors (MR-025, RN-23; E10-02 states 1 to 4): the class page with its sections, the 20-level grid, a
 * feature open, the question before the table is replaced, a refused cell, the subclass of a third caster and the always-prepared
 * spells; on a phone the master only reads (the table as a list of levels). The entries come through the API.
 */
async function scanTableClasses(browser: Browser, colorScheme: 'light' | 'dark', width: number): Promise<void> {
  test.setTimeout(240_000);
  const mContext = await browser.newContext({ storageState: authStatePath('Mestre Teste'), colorScheme, viewport: { width, height: 900 } });
  const pContext = await browser.newContext({ storageState: authStatePath('Jogador Teste'), colorScheme, viewport: { width, height: 900 } });
  try {
    const m = await mContext.newPage();
    const p = await pContext.newPage();
    await Promise.all([m.goto('/'), p.goto('/')]);
    const campaignId = await campaignWithEmptyPlayer(m, p, `Acessibilidade classes ${Date.now()}`);
    const where = `(${colorScheme}, ${width}px)`;
    const half = halfCasterBody();
    (half.levels as Record<string, unknown>[])[0].features = [
      { namePt: 'Vigília', descPt: ['Você marca um lugar e o vigia.'], effects: [{ type: 'resource', resource: 'vigilia', max: '3', recharge: 'long_rest' }] },
    ];
    const guardiao = await createClassRPC(m, campaignId, half);
    await createClassRPC(m, campaignId, classBody('Bardo das Cinzas'));
    const tinta = await createSubclassRPC(m, campaignId, {
      namePt: 'Tradição da Tinta',
      classKey: 'class:fighter',
      casting: { kind: 'third', ability: 'ABILITY_INTELLIGENCE', preparation: 'known', listFrom: 'class:wizard', startLevel: 3 },
      levels: Array.from({ length: 18 }, (_, i) => ({ level: i + 3, cantripsKnown: 2, spellsKnown: 3, slots: [i < 4 ? 2 : 3, 0, 0, 0, 0, 0, 0, 0, 0] })),
      alwaysPrepared: [{ classLevel: 3, spellKey: 'spell:detect-magic' }],
    });

    if (width >= 1024) {
      await open(m, entryRoute(campaignId, guardiao));
      await expect(m.getByLabel('Nome', { exact: true })).toHaveValue('Guardião do Vale');
      await expectScreenPasses(m, `Editor de classe ${where}`);
      await m.getByRole('button', { name: 'Vigília' }).first().click();
      await expect(m.getByLabel('Nome da característica')).toHaveValue('Vigília');
      await expectScreenPasses(m, `Editor de classe, uma característica aberta ${where}`);
      await m.getByRole('button', { name: 'Mostrar os 9 níveis de magia' }).click();
      await expectScreenPasses(m, `Editor de classe, os 9 níveis de magia ${where}`);
      // A refused cell: a half caster has no cantrips at level 1.
      await m.getByLabel('Nível 1, truques').fill('5');
      await m.getByRole('button', { name: 'Salvar classe' }).click();
      await expect(m.getByLabel('Nível 1, truques')).toHaveAttribute('aria-invalid', 'true');
      await expectScreenPasses(m, `Editor de classe, a célula recusada ${where}`);
      await m.getByLabel('Nível 1, truques').fill('');
      // The question before an edited table is replaced.
      await m.getByLabel('Nível 5, espaços de magia de 1º nível').fill('9');
      await m.locator('label', { hasText: 'Completa' }).first().click();
      await expect(m.getByRole('alertdialog', { name: 'Refazer a tabela dos 20 níveis?' })).toBeVisible();
      await expectScreenPasses(m, `Editor de classe, a pergunta antes de refazer a tabela ${where}`);
      await m.getByRole('button', { name: 'Manter a minha tabela' }).click();
      await open(m, `/campaigns/${campaignId}/content/new/class`);
      await expectScreenPasses(m, `Editor de classe, uma classe nova ${where}`);
      await open(m, entryRoute(campaignId, tinta));
      await expect(m.getByLabel('Nome', { exact: true })).toHaveValue('Tradição da Tinta');
      await expectScreenPasses(m, `Editor de subclasse de um terço ${where}`);
      await open(m, `/campaigns/${campaignId}/content/new/subclass`);
      await expectScreenPasses(m, `Editor de subclasse, uma nova ${where}`);
    } else {
      await open(m, entryRoute(campaignId, guardiao));
      await expect(m.getByText('Para criar ou editar, abra o conteúdo da mesa no notebook.')).toBeVisible();
      await expectScreenPasses(m, `Classe lida pelo mestre no celular ${where}`);
      await open(m, entryRoute(campaignId, tinta));
      await expectScreenPasses(m, `Subclasse lida pelo mestre no celular ${where}`);
    }

    await open(p, `/campaigns/${campaignId}/content?kind=classes`);
    await expectScreenPasses(p, `Classes, vistas por um jogador ${where}`);
    await open(p, entryRoute(campaignId, guardiao));
    await expect(p.getByText('Testes de resistência', { exact: true })).toBeVisible();
    await expectScreenPasses(p, `Classe, vista por um jogador ${where}`);
  } finally {
    await Promise.all([mContext.close(), pContext.close()]);
  }
}

test('as classes da mesa passam no axe e nas conferências de layout no tema claro, no desktop', { tag: ['@a11y', '@MR-025', '@RN-23'] }, async ({ browser }) => {
  await scanTableClasses(browser, 'light', 1280);
});

test('as classes da mesa passam no axe e nas conferências de layout no tema escuro, no desktop de 1024', { tag: ['@a11y', '@MR-025'] }, async ({ browser }) => {
  await scanTableClasses(browser, 'dark', 1024);
});

test('as classes da mesa passam no axe e nas conferências de layout no tema escuro, no celular', { tag: ['@a11y', '@MR-025', '@RN-23'] }, async ({ browser }) => {
  await scanTableClasses(browser, 'dark', 390);
});

test('as classes da mesa passam no axe e nas conferências de layout no tema claro, no celular de 320', { tag: ['@a11y', '@MR-025'] }, async ({ browser }) => {
  await scanTableClasses(browser, 'light', 320);
});

// MR-025, RN-23, MR-040 (slice 10.12b): the character editor with the table's content (the "Da mesa" tags, the
// "Outro" background, a sheet of several classes and its spell step per class), the level-up with a table class
// and "A classe mudou" on the sheet, with its sheet "O que mudou".
async function scanTableSheetScreens(browser: Browser, colorScheme: 'light' | 'dark', width: number, height = 900): Promise<void> {
  const masterContext = await newSignedInContext(browser, 'Mestre Teste');
  const context = await browser.newContext({ storageState: authStatePath('Jogador Teste'), colorScheme, viewport: { width, height } });
  const m = await masterContext.newPage();
  const page = await context.newPage();
  // A click on something that is not there fails in 20 s with its name, not at the end of the test.
  page.setDefaultTimeout(20_000);
  const where = `(${colorScheme}, ${width}px)`;
  let campaignId = '';
  try {
    await m.goto('/');
    await page.goto('/');
    const table = await emptyTable(m, page, `Acessibilidade da mesa ${Date.now()}`);
    campaignId = table.campaignId;
    const guardian = await createGuardianRPC(m, campaignId);
    await createOwlRaceRPC(m, campaignId);
    await createPlainSubclassRPC(m, campaignId, 'class:wizard', 'Tradição da Tinta', 2);
    await createPlainSubclassRPC(m, campaignId, 'class:cleric', 'Domínio do Caminho', 1);
    const characterId = await createSheetRPC(page, campaignId, icaroSheetBody(guardian));

    // The editor: a table class, race and the "Outro" background.
    const pick = async (label: string, option: string | RegExp) => {
      const control = page.getByRole('combobox', { name: label, exact: true });
      await control.focus();
      await control.press('Enter');
      await page.getByRole('option', { name: option }).click();
    };
    await open(page, `/campaigns/${campaignId}/characters/new`);
    await page.getByLabel('Nome do personagem', { exact: true }).fill('Davi');
    await pick('Raça', /^Corujeiro/);
    await pick('Classe', /^Guardião do Vale/);
    await expect(page.getByText('O Guardião do Vale escolhe a subclasse no nível 3.')).toBeVisible();
    await expectScreenPasses(page, `Editor com a classe e a raça da mesa ${where}`);
    // The open list, with the tag on the table's entries.
    const classSelect = page.getByRole('combobox', { name: 'Classe', exact: true });
    await classSelect.focus();
    await classSelect.press('Enter');
    await expect(page.getByRole('option', { name: /^Guardião do Vale/ })).toContainText('Da mesa');
    await expectScreenPasses(page, `Editor, a lista de classes aberta ${where}`);
    await page.keyboard.press('Escape');
    await pick('Antecedente', 'Outro (personalizado)');
    await expect(page.getByRole('heading', { name: 'Personalizar um antecedente' })).toBeVisible();
    await expectScreenPasses(page, `Editor, o antecedente Outro ${where}`);

    // Perícias: the class's count from the server's entry.
    await page.getByRole('tab', { name: 'Perícias' }).click();
    await expect(page.getByText('O Guardião do Vale escolhe 2 perícias')).toBeVisible();
    await expectScreenPasses(page, `Editor, a perícias da classe ${where}`);

    // Several classes.
    await leaveAnyway(page, () => open(page, `/campaigns/${campaignId}/characters/new`));
    await page.getByLabel('Nome do personagem', { exact: true }).fill('Corvina');
    await pick('Classe', 'Mago');
    await page.getByLabel('Nível', { exact: true }).fill('3');
    await page.getByRole('button', { name: 'Adicionar classe' }).click();
    const second = page.locator('app-class-block').nth(1);
    const secondClass = second.getByRole('combobox', { name: 'Classe', exact: true });
    await secondClass.focus();
    await secondClass.press('Enter');
    await page.getByRole('option', { name: 'Clérigo' }).click();
    await second.getByLabel('Nível', { exact: true }).fill('1');
    await expect(page.locator('app-class-block')).toHaveCount(2);
    await expectScreenPasses(page, `Editor, dois blocos de classe ${where}`);
    const secondSub = second.getByRole('combobox', { name: 'Subclasse', exact: true });
    await secondSub.focus();
    await secondSub.press('Enter');
    await expect(page.getByRole('option', { name: /^Domínio do Caminho/ })).toContainText('Da mesa');
    await expectScreenPasses(page, `Editor, a subclasse da mesa aberta ${where}`);
    await page.keyboard.press('Escape');
    await page.getByRole('tab', { name: 'Magias' }).click();
    await expect(page.getByRole('heading', { name: 'Clérigo · até o 1º nível de magia' })).toBeVisible();
    await page.locator('.spell-section').nth(1).getByPlaceholder('Buscar magia').fill('amizade');
    await expect(page.locator('.picker__out')).toBeVisible();
    await expectScreenPasses(page, `Editor, as magias de cada classe e uma fora da lista ${where}`);

    // The level-up with the table class: the session locks the sheet. An open session keeps a stream going, so
    // the screens from here on are loaded by their heading, not by a quiet network.
    await lockAndMilestone(m, campaignId, characterId);
    await openLive(page, `/campaigns/${campaignId}/characters/${characterId}/level-up`);
    await passClassStep(page);
    await expect(page.getByText(/Passo 2 de \d · Vida/)).toBeVisible();
    await expectScreenPasses(page, `Subir de nível, a vida ${where}`);
    await page.getByRole('button', { name: 'Próximo' }).click();
    await expect(page.getByText(/Escolhas/).first()).toBeVisible();
    await page.locator('#pick-feature-0').getByRole('radio').first().click();
    await expectScreenPasses(page, `Subir de nível, as escolhas ${where}`);
    await page.getByRole('button', { name: 'Próximo' }).click();
    const prepare = page.locator('#pick-prepared');
    await expect(prepare).toBeVisible();
    await showAllPicks(prepare);
    // How many to prepare: the list's own "0 de 2", drawn with its rows (the footer's sentence follows it a repaint later).
    await expect(prepare.locator('.list__count')).toContainText(/\d+ de \d+/);
    const [had, of] = ((await prepare.locator('.list__count').textContent()) ?? '').match(/\d+/g)!.map(Number);
    for (const name of ['Amizade Animal', 'Bom Fruto', 'Criar ou Destruir Água', 'Curar Ferimentos'].slice(0, of - had)) {
      await prepare.getByRole('checkbox', { name: new RegExp(`^${name}`) }).check();
    }
    await expectScreenPasses(page, `Subir de nível, as magias ${where}`);
    await page.getByRole('button', { name: 'Próximo' }).click();
    const slots = page.getByRole('region', { name: 'O que muda', exact: true }).locator('li').filter({ hasText: 'Espaços de 1º nível' });
    await expect(slots).toContainText('Da mesa');
    await expectScreenPasses(page, `Subir de nível, o resumo com "Da mesa" ${where}`);

    // The third caster's Magias step at level 3 (the master's subclass casts from the wizard's list).
    const campaignD = (await emptyTable(m, page, `Acessibilidade do conjurador ${Date.now()}`)).campaignId;
    await createInkBladeSubclassRPC(m, campaignD);
    const fighter = icaroSheetBody('class:fighter');
    fighter.name = 'Rúnico';
    (fighter.sheet as any).full.classes = [{ classKey: 'class:fighter', level: 2 }];
    (fighter.sheet as any).full.experiencePoints = 900;
    (fighter.sheet as any).full.skillProficiencyKeys = ['skill:athletics', 'skill:perception'];
    const runico = await createSheetRPC(page, campaignD, fighter);
    await lockAndMilestone(m, campaignD, runico);
    await openLive(page, `/campaigns/${campaignD}/characters/${runico}/level-up`);
    await passClassStep(page);
    await page.getByRole('button', { name: 'Próximo' }).click();
    await page.locator('#pick-subclass').getByRole('radio', { name: /Lâmina de Tinta/ }).click();
    await page.getByRole('button', { name: 'Próximo' }).click();
    await expect(page.getByText(/truques de Mago/)).toBeVisible();
    await expectScreenPasses(page, `Subir de nível, as magias do conjurador de um terço ${where}`);

    // The edit of a sheet whose domain always prepares a spell: "Sempre preparadas", in the class's section.
    const campaignB = (await emptyTable(m, page, `Acessibilidade das sempre preparadas ${Date.now()}`)).campaignId;
    const domain = await createPlainSubclassRPC(m, campaignB, 'class:cleric', 'Domínio do Caminho', 1, [{ classLevel: 1, spellKey: 'spell:detect-magic' }]);
    const cleric = await createSheetRPC(page, campaignB, {
      kind: 'CHARACTER_KIND_PLAYER',
      name: 'Clara',
      sheet: { full: {
        baseScores: { strength: 10, dexterity: 12, constitution: 14, intelligence: 10, wisdom: 15, charisma: 8 },
        raceKey: 'race:gnome',
        classes: [{ classKey: 'class:cleric', level: 3, subclassKey: domain }],
        backgroundKey: 'background:acolyte',
        hitPoints: { method: 'HIT_POINTS_METHOD_AVERAGE' },
        preparedSpellKeys: ['spell:bless'],
      } },
    });
    await openLive(page, `/campaigns/${campaignB}/characters/${cleric}/edit`);
    await page.getByRole('tab', { name: 'Magias' }).click();
    await expect(page.locator('.granted')).toContainText('Sempre preparada');
    await expect(page.getByText(/Preparadas \d+ de \d+/)).toBeVisible();
    await expectScreenPasses(page, `Editar, as magias sempre preparadas ${where}`);

    // "A classe mudou" on the sheet, and its sheet.
    await changeGuardianSkillsRPC(m, campaignId, guardian, 1);
    await openLive(page, `/campaigns/${campaignId}/characters/${characterId}`);
    await expect(page.getByText('A classe mudou.')).toBeVisible();
    await expectScreenPasses(page, `Ficha com "A classe mudou" ${where}`);
    await page.getByRole('button', { name: 'Ver o que mudou' }).click();
    await expect(page.getByRole('heading', { name: 'O que mudou: Guardião do Vale' })).toBeVisible();
    await expectScreenPasses(page, `"O que mudou", a folha ${where}`);
  } finally {
    if (campaignId) await endOpenSessionRPC(m, campaignId);
    await masterContext.close();
    await context.close();
  }
}

test('o editor com a mesa, a subida de nível e "A classe mudou" passam no axe e nas conferências de layout no tema claro, no desktop', { tag: ['@a11y', '@MR-025', '@MR-040'] }, async ({ browser }) => {
  test.setTimeout(360_000);
  await scanTableSheetScreens(browser, 'light', 1280);
});

test('o editor com a mesa, a subida de nível e "A classe mudou" passam no axe e nas conferências de layout no tema escuro, no celular', { tag: ['@a11y', '@MR-025', '@MR-040'] }, async ({ browser }) => {
  test.setTimeout(360_000);
  await scanTableSheetScreens(browser, 'dark', 390);
});

test('o editor com a mesa, a subida de nível e "A classe mudou" passam no axe e nas conferências de layout no tema claro, no celular de 320', { tag: ['@a11y', '@MR-025', '@MR-040'] }, async ({ browser }) => {
  test.setTimeout(360_000);
  await scanTableSheetScreens(browser, 'light', 320, 568);
});

test('o editor com a mesa, a subida de nível e "A classe mudou" passam no axe e nas conferências de layout no tema escuro, no celular de 320', { tag: ['@a11y', '@MR-025', '@MR-040'] }, async ({ browser }) => {
  test.setTimeout(300_000);
  await scanTableSheetScreens(browser, 'dark', 320, 568);
});

test('o editor com a mesa, a subida de nível e "A classe mudou" passam no axe e nas conferências de layout no tema escuro, no desktop de 1024', { tag: ['@a11y', '@MR-025', '@MR-040'] }, async ({ browser }) => {
  test.setTimeout(360_000);
  await scanTableSheetScreens(browser, 'dark', 1024, 768);
});

/**
 * "Opções para os jogadores" (MR-025, RN-23; E10-01 state 3): the master's switches by kind (the races with one off and one
 * used by a sheet, the subclasses of an off class, the search with nothing found, the bulk buttons), the entry's own switch in
 * the spell editor, and what a player reads when the master turned something off (the race list on a phone).
 */
async function scanOptions(browser: Browser, colorScheme: 'light' | 'dark', width: number): Promise<void> {
  test.setTimeout(180_000);
  const mContext = await browser.newContext({ storageState: authStatePath('Mestre Teste'), colorScheme, viewport: { width, height: 900 } });
  const pContext = await browser.newContext({ storageState: authStatePath('Jogador Teste'), colorScheme, viewport: { width, height: 900 } });
  try {
    const m = await mContext.newPage();
    const p = await pContext.newPage();
    await Promise.all([m.goto('/'), p.goto('/')]);
    const { campaignId } = await tableForMaps(m, p, `Acessibilidade opções ${Date.now()}`);
    const where = `(${colorScheme}, ${width}px)`;
    const spell = await createEntryRPC(m, campaignId, 'tableSpell', spellBody('Lâmina de Nanquim'));
    const race = await createEntryRPC(m, campaignId, 'tableRace', raceBody());
    await setSwitchesRPC(m, campaignId, [
      { key: 'race:tiefling', off: true },
      { key: 'class:cleric', off: true },
      { key: spell, off: true },
      { key: race, off: false },
    ]);

    await open(m, `/campaigns/${campaignId}/content/options?kind=races`);
    await expect(m.getByRole('switch', { name: 'Tiefling' })).toHaveAttribute('aria-checked', 'false');
    await expectScreenPasses(m, `Opções para os jogadores, as raças ${where}`);
    await m.getByRole('switch', { name: 'Gnomo', exact: true }).click();
    await expect(m.getByText('Tudo salvo')).toBeVisible();
    await expectScreenPasses(m, `Opções para os jogadores, uma ficha usa a raça desligada ${where}`);
    await open(m, `/campaigns/${campaignId}/content/options?kind=subclasses`);
    await expect(m.getByText('Some para os jogadores: a classe Clérigo está desligada.').first()).toBeVisible();
    await expectScreenPasses(m, `Opções para os jogadores, as subclasses de uma classe desligada ${where}`);
    await open(m, `/campaigns/${campaignId}/content/options?kind=spells`);
    if (colorScheme === 'light' && width === 1280) {
      // Once, the whole list: the 320 spells of the SRD and the table's own, as the master reads it.
      await expect(m.locator('.orow')).toHaveCount(320);
      await expectScreenPasses(m, `Opções para os jogadores, a lista inteira das magias ${where}`);
    }
    await m.getByLabel('Buscar pelo nome').fill('zzzz');
    await expect(m.getByText('Nenhuma opção com esta busca.')).toBeVisible();
    await expectScreenPasses(m, `Opções para os jogadores, a busca sem resultado ${where}`);
    await open(m, `/campaigns/${campaignId}/content`);
    await expectScreenPasses(m, `Conteúdo da mesa, com o caminho para as opções ${where}`);
    if (width >= 768) {
      await open(m, entryRoute(campaignId, spell));
      await expect(m.getByRole('switch', { name: 'Disponível para os jogadores' })).toHaveAttribute('aria-checked', 'false');
      await expectScreenPasses(m, `Editor de magia, "Disponível para os jogadores" desligado ${where}`);
    }

    // What a player reads: the race list without the Tiefling, on the screen where the master's phone is small.
    await open(p, `/campaigns/${campaignId}/content`);
    await expectScreenPasses(p, `Conteúdo da mesa do jogador, com opções desligadas ${where}`);
    await open(p, `/campaigns/${campaignId}/spells?q=nanquim`);
    await expect(p.getByText('Nenhuma magia com “nanquim”.')).toBeVisible();
    await expectScreenPasses(p, `Magias do jogador, a magia desligada não aparece ${where}`);
    await open(p, `/campaigns/${campaignId}/content/options`);
    await expect(p.getByText('Só o mestre escolhe o que os jogadores veem.')).toBeVisible();
    await expectScreenPasses(p, `Opções para os jogadores, o que um jogador vê ${where}`);
  } finally {
    await Promise.all([mContext.close(), pContext.close()]);
  }
}

test('as opções para os jogadores passam no axe e nas conferências de layout no tema claro, no desktop', { tag: ['@a11y', '@MR-025', '@RN-23'] }, async ({ browser }) => {
  await scanOptions(browser, 'light', 1280);
});

test('as opções para os jogadores passam no axe e nas conferências de layout no tema escuro, no desktop de 1024', { tag: ['@a11y', '@MR-025', '@RN-23'] }, async ({ browser }) => {
  await scanOptions(browser, 'dark', 1024);
});

test('as opções para os jogadores passam no axe e nas conferências de layout no tema escuro, no celular', { tag: ['@a11y', '@MR-025', '@RN-23'] }, async ({ browser }) => {
  await scanOptions(browser, 'dark', 390);
});

test('as opções para os jogadores passam no axe e nas conferências de layout no tema claro, no celular de 320', { tag: ['@a11y', '@MR-025', '@RN-23'] }, async ({ browser }) => {
  await scanOptions(browser, 'light', 320);
});

// The editor screens of the race, subrace and feat (MR-025, RN-23; #571 and #716), and what a player and the master read of them.
// A race whose trait asks the player to pick one of two options, a subrace that replaces a trait and the bonuses of its race, and
// feats that ask for races, a size and a feature the character must not have, all through the API.

/** The trait "Sentidos da noite" of the race, with its two options and the empty list of another trait. */
async function scanTraitOptions(browser: Browser, colorScheme: 'light' | 'dark', width: number): Promise<void> {
  const context = await browser.newContext({ storageState: authStatePath('Mestre Teste'), colorScheme, viewport: sizeOf(width) });
  const m = await context.newPage();
  const where = `(${colorScheme}, ${width}px)`;
  try {
    await m.goto('/');
    const campaignId = await masterCampaign(m, `Acessibilidade traço ${Date.now()}`);
    const night = await createNightRaceRPC(m, campaignId);
    await open(m, entryRoute(campaignId, night.race));
    const options = m.getByRole('region', { name: 'Opções para escolher de Sentidos da noite' });
    // The options are closed rows, one open at a time: the second opens to show its name.
    const optionRows = options.getByRole('group', { name: /^Opção \d/ });
    await expect(optionRows).toHaveCount(2);
    await expect(optionRows.nth(1)).toContainText('Passo de pena');
    await optionRows.nth(1).getByRole('button', { expanded: false }).first().click();
    await expect(options.getByLabel('Nome da opção')).toHaveValue('Passo de pena');
    await expectScreenPasses(m, `Editor de raça, o traço com opções para escolher ${where}`);
    // A trait with no options says so, and a new option with no name says it is not saved.
    const planar = m.getByRole('region', { name: 'Opções para escolher de Planar' });
    await expect(planar.getByText('Nenhuma opção.')).toBeVisible();
    await planar.getByRole('button', { name: 'Adicionar uma opção' }).click();
    await planar.getByLabel('Texto da opção').fill('Uma opção que ainda não tem nome.');
    await expect(planar.getByText('Sem nome, esta opção não é salva.')).toBeVisible();
    await expectScreenPasses(m, `Editor de raça, uma opção nova sem nome ${where}`);
  } finally {
    await context.close();
  }
}

test('o traço com opções para escolher passa no axe e nas conferências de layout no tema claro, no desktop', { tag: ['@a11y', '@MR-025', '@RN-23'] }, async ({ browser }) => {
  test.setTimeout(180_000);
  await scanTraitOptions(browser, 'light', 1280);
});

test('o traço com opções para escolher passa no axe e nas conferências de layout no tema escuro, no tablet', { tag: ['@a11y', '@MR-025', '@RN-23'] }, async ({ browser }) => {
  test.setTimeout(180_000);
  await scanTraitOptions(browser, 'dark', 768);
});

/** The subrace "Corujeiro das Neves": the bonuses it replaces, the checklist of the race's traits with one marked, and a second mark. */
async function scanSubraceReplaces(browser: Browser, colorScheme: 'light' | 'dark', width: number): Promise<void> {
  const context = await browser.newContext({ storageState: authStatePath('Mestre Teste'), colorScheme, viewport: sizeOf(width) });
  const m = await context.newPage();
  const where = `(${colorScheme}, ${width}px)`;
  try {
    await m.goto('/');
    const campaignId = await masterCampaign(m, `Acessibilidade sub-raça ${Date.now()}`);
    const night = await createNightRaceRPC(m, campaignId);
    const subrace = await createSnowSubraceRPC(m, campaignId, night);
    await open(m, entryRoute(campaignId, subrace));
    await expect(m.locator('#replaced-t')).toHaveText('Traços de Corujeiro');
    await expect(m.getByRole('switch', { name: 'Substituiu os bônus de Corujeiro' })).toHaveAttribute('aria-checked', 'true');
    await expect(m.getByRole('checkbox', { name: /Olhos de caçador/ })).toBeChecked();
    await expect(m.getByText('Substituído')).toHaveCount(1);
    await expectScreenPasses(m, `Editor de sub-raça, o traço da raça marcado como substituído ${where}`);
    await pickRadio(m.locator('app-replaced-traits'), /Sentidos da noite/);
    await expect(m.getByRole('checkbox', { name: /Sentidos da noite/ })).toBeChecked();
    await expect(m.getByText('Substituído')).toHaveCount(2);
    await expectScreenPasses(m, `Editor de sub-raça, dois traços substituídos ${where}`);
  } finally {
    await context.close();
  }
}

test('a sub-raça que substitui traços passa no axe e nas conferências de layout no tema claro, no desktop', { tag: ['@a11y', '@MR-025', '@RN-23'] }, async ({ browser }) => {
  test.setTimeout(180_000);
  await scanSubraceReplaces(browser, 'light', 1280);
});

test('a sub-raça que substitui traços passa no axe e nas conferências de layout no tema escuro, no tablet', { tag: ['@a11y', '@MR-025', '@RN-23'] }, async ({ browser }) => {
  test.setTimeout(180_000);
  await scanSubraceReplaces(browser, 'dark', 768);
});

/** The master on a phone reads the subrace: what it replaces, and the traits of its race that it keeps. */
async function scanSubraceOnPhone(browser: Browser, colorScheme: 'light' | 'dark'): Promise<void> {
  const context = await browser.newContext({ storageState: authStatePath('Mestre Teste'), colorScheme, viewport: sizeOf(390) });
  const m = await context.newPage();
  try {
    await m.goto('/');
    const campaignId = await masterCampaign(m, `Acessibilidade sub-raça celular ${Date.now()}`);
    const night = await createNightRaceRPC(m, campaignId);
    const subrace = await createSnowSubraceRPC(m, campaignId, night);
    await open(m, entryRoute(campaignId, subrace));
    await expect(m.getByText('Pele de geada')).toBeVisible();
    await expect(m.getByText('Sentidos da noite')).toBeVisible();
    await expectScreenPasses(m, `Sub-raça lida pelo mestre no celular (${colorScheme}, 390px)`);
  } finally {
    await context.close();
  }
}

test('a sub-raça lida pelo mestre no celular passa no axe e nas conferências de layout no tema claro', { tag: ['@a11y', '@MR-025', '@RN-23'] }, async ({ browser }) => {
  test.setTimeout(120_000);
  await scanSubraceOnPhone(browser, 'light');
});

test('a sub-raça lida pelo mestre no celular passa no axe e nas conferências de layout no tema escuro', { tag: ['@a11y', '@MR-025', '@RN-23'] }, async ({ browser }) => {
  test.setTimeout(120_000);
  await scanSubraceOnPhone(browser, 'dark');
});

/** The feat "Pequeno e Escorregadio": races, size and "Não pode ter" chosen, then the open search of each. */
async function scanFeatAsks(browser: Browser, colorScheme: 'light' | 'dark', width: number): Promise<void> {
  const context = await browser.newContext({ storageState: authStatePath('Mestre Teste'), colorScheme, viewport: sizeOf(width) });
  const m = await context.newPage();
  const where = `(${colorScheme}, ${width}px)`;
  try {
    await m.goto('/');
    const campaignId = await masterCampaign(m, `Acessibilidade talento ${Date.now()}`);
    const feats = await createFeatsRPC(m, campaignId);
    await open(m, entryRoute(campaignId, feats.smallAndSlippery));
    await expect(m.getByLabel('Nome do talento')).toHaveValue('Pequeno e Escorregadio');
    // The older fields are in a block that is folded until the master opens it (board 580-01).
    await m.getByText('Habilidades, proficiência, nível, raças, tamanho e o que não pode ter').click();
    const races = m.getByRole('list', { name: 'Escolhidas' }).first();
    await expect(races.getByRole('listitem')).toHaveCount(3);
    await expect(races).toContainText('Desligada');
    await expect(m.getByRole('list', { name: 'Escolhidas' }).nth(1)).toContainText('Agarrador');
    await expectScreenPasses(m, `Editor de talento, raças, tamanho e "Não pode ter" escolhidos ${where}`);
    const raceSearch = m.getByRole('combobox', { name: 'Raças (basta uma)' });
    await raceSearch.fill('co');
    await expect(m.getByRole('listbox', { name: 'Raças (basta uma)' })).toBeVisible();
    await expectScreenPasses(m, `Editor de talento, a busca de raça aberta ${where}`);
    await raceSearch.press('Escape');
    const lacks = m.getByRole('combobox', { name: 'Não pode ter' });
    await lacks.fill('o');
    await expect(m.getByRole('listbox', { name: 'Não pode ter' })).toBeVisible();
    await expectScreenPasses(m, `Editor de talento, a busca de "Não pode ter" aberta ${where}`);
  } finally {
    await context.close();
  }
}

test('o talento que pede raças, tamanho e o que não pode ter passa no axe e nas conferências de layout no tema claro, no desktop', { tag: ['@a11y', '@MR-025', '@RN-23'] }, async ({ browser }) => {
  test.setTimeout(180_000);
  await scanFeatAsks(browser, 'light', 1280);
});

test('o talento que pede raças, tamanho e o que não pode ter passa no axe e nas conferências de layout no tema escuro, no tablet', { tag: ['@a11y', '@MR-025', '@RN-23'] }, async ({ browser }) => {
  test.setTimeout(180_000);
  await scanFeatAsks(browser, 'dark', 768);
});

/** The player makes a character of the table's race: the step "Escolhas" with the trait's choice open, then picked. */
async function scanTraitChoice(browser: Browser, colorScheme: 'light' | 'dark', width: number): Promise<void> {
  const master = await browser.newContext({ storageState: authStatePath('Mestre Teste'), colorScheme, viewport: sizeOf(width) });
  const player = await browser.newContext({ storageState: authStatePath('Jogador Teste'), colorScheme, viewport: sizeOf(width) });
  const m = await master.newPage();
  const p = await player.newPage();
  const where = `(${colorScheme}, ${width}px)`;
  try {
    await Promise.all([m.goto('/'), p.goto('/')]);
    const campaignId = (await emptyTable(m, p, `Acessibilidade escolha do traço ${Date.now()}`)).campaignId;
    await createNightRaceRPC(m, campaignId);
    const pick = async (label: string, option: string | RegExp) => {
      const control = p.getByRole('combobox', { name: label, exact: true });
      await control.focus();
      await control.press('Enter');
      await p.getByRole('option', { name: option }).click();
    };
    await open(p, `/campaigns/${campaignId}/characters/new`);
    await p.getByLabel('Nome do personagem', { exact: true }).fill('Brisa');
    await pick('Raça', /^Corujeiro/);
    await pick('Classe', 'Bardo');
    await p.getByRole('tab', { name: /^Escolhas/ }).click();
    const card = p.getByRole('region', { name: 'Sentidos da noite' });
    await expect(card).toContainText('Falta escolher');
    await expectScreenPasses(p, `Escolhas, o traço que pede uma opção ${where}`);
    await card.getByRole('radio', { name: /Olhos de coruja/ }).click();
    await expect(card).not.toContainText('Falta escolher');
    await expectScreenPasses(p, `Escolhas, a opção do traço escolhida ${where}`);
  } finally {
    await Promise.all([master.close(), player.close()]);
  }
}

test('a escolha do traço na criação do personagem passa no axe e nas conferências de layout no tema claro, no celular', { tag: ['@a11y', '@MR-025', '@RN-23'] }, async ({ browser }) => {
  test.setTimeout(180_000);
  await scanTraitChoice(browser, 'light', 390);
});

test('a escolha do traço na criação do personagem passa no axe e nas conferências de layout no tema escuro, no desktop', { tag: ['@a11y', '@MR-025', '@RN-23'] }, async ({ browser }) => {
  test.setTimeout(180_000);
  await scanTraitChoice(browser, 'dark', 1280);
});

/** Tor goes from Guerreiro 3 to 4 and takes a feat: the list with what he does not meet, one condition the table hides. */
async function scanFeatList(browser: Browser, colorScheme: 'light' | 'dark', width: number): Promise<void> {
  const master = await browser.newContext({ storageState: authStatePath('Mestre Teste'), colorScheme, viewport: sizeOf(width) });
  const player = await browser.newContext({ storageState: authStatePath('Jogador Teste'), colorScheme, viewport: sizeOf(width) });
  const m = await master.newPage();
  const p = await player.newPage();
  const where = `(${colorScheme}, ${width}px)`;
  try {
    await Promise.all([m.goto('/'), p.goto('/')]);
    const table = await tableForLevelUp(m, p, `Acessibilidade talentos ${Date.now()}`, { build: tor, session: false });
    await createFeatsRPC(m, table.campaignId);
    await open(p, `/campaigns/${table.campaignId}/characters/${table.characterId}/level-up`);
    await passClassStep(p);
    await pickRadio(p, 'Um talento');
    await expect(p.getByRole('heading', { name: 'Ainda não disponíveis' })).toBeVisible();
    await expect(p.getByText('Só para Gnomo ou Halfling.')).toBeVisible();
    await expect(p.getByText('uma condição que a mesa não mostra')).toBeVisible();
    await expectScreenPasses(p, `Subir de nível, os talentos que o personagem ainda não cumpre ${where}`);
  } finally {
    await Promise.all([master.close(), player.close()]);
  }
}

test('a lista de talentos do subir de nível com o que não cumpre passa no axe e nas conferências de layout no tema claro, no desktop', { tag: ['@a11y', '@MR-025', '@MR-040'] }, async ({ browser }) => {
  test.setTimeout(180_000);
  await scanFeatList(browser, 'light', 1280);
});

test('a lista de talentos do subir de nível com o que não cumpre passa no axe e nas conferências de layout no tema escuro, no celular', { tag: ['@a11y', '@MR-025', '@MR-040'] }, async ({ browser }) => {
  test.setTimeout(180_000);
  await scanFeatList(browser, 'dark', 390);
});

/** Pensantus goes from Mago 3 to 4 and takes a feat: the class level, the pact, the spell and the options joined into one "Exige" line (#580, board 580-04). */
async function scanFeatAsksLine(browser: Browser, colorScheme: 'light' | 'dark', width: number): Promise<void> {
  const master = await browser.newContext({ storageState: authStatePath('Mestre Teste'), colorScheme, viewport: sizeOf(width) });
  const player = await browser.newContext({ storageState: authStatePath('Jogador Teste'), colorScheme, viewport: sizeOf(width) });
  const m = await master.newPage();
  const p = await player.newPage();
  const where = `(${colorScheme}, ${width}px)`;
  try {
    await Promise.all([m.goto('/'), p.goto('/')]);
    const table = await tableForLevelUp(m, p, `Acessibilidade exige ${Date.now()}`, { session: false });
    await createPrerequisiteFeatsRPC(m, table.campaignId);
    await open(p, `/campaigns/${table.campaignId}/characters/${table.characterId}/level-up`);
    await passClassStep(p);
    await pickRadio(p, 'Um talento');
    await expect(p.getByText('Exige Bruxo 5, Pacto da Lâmina, Rajada Mística, Olhar de Brasa e Lâmina Sedenta.')).toBeVisible();
    await expect(p.getByText('Exige a magia Identificação, que você ainda não conhece.')).toBeVisible();
    await expect(p.getByText('Pede uma condição que a mesa não mostra.').first()).toBeVisible();
    await expectScreenPasses(p, `Subir de nível, o talento que exige classe, pacto, magia e opções ${where}`);
  } finally {
    await Promise.all([master.close(), player.close()]);
  }
}

test('o talento que exige classe, pacto, magia e opções no subir de nível passa no axe e nas conferências de layout no tema claro, no celular', { tag: ['@a11y', '@MR-025', '@MR-040'] }, async ({ browser }) => {
  test.setTimeout(180_000);
  await scanFeatAsksLine(browser, 'light', 390);
});

test('o talento que exige classe, pacto, magia e opções no subir de nível passa no axe e nas conferências de layout no tema escuro, no desktop', { tag: ['@a11y', '@MR-025', '@MR-040'] }, async ({ browser }) => {
  test.setTimeout(180_000);
  await scanFeatAsksLine(browser, 'dark', 1280);
});

// The feat editor's options and named choices (MR-025, RN-23): the list of options, the most it takes, a whole set offered, a named ability choice
// with its group open, a named damage type choice, the refusals and the choice that was removed, and the formula that reads a choice.
// Each row is judged in the light and the dark theme at 390 (the master reads: the editor is read-only below 768), 768 and 1280 px;
// E2E_SHOTS_DIR, when set, also saves the viewport screenshots (feat-options-support.ts).

type FeatOptionsScreen = 'options' | 'limit' | 'set' | 'choice' | 'damage' | 'refusals' | 'formula';

/** What the master reads on a phone, by the feat: the row of what the player picks, and one line of what it lists. */
const featRead: Record<FeatOptionsScreen, { key: keyof FeatOptionsTable; name: string; picks: string; sees: string }> = {
  options: { key: 'veteran', name: 'Estilo do Veterano', picks: '1 de 4 opções', sees: 'Classe de Armadura +1' },
  limit: { key: 'limit', name: 'Livro de Estilos', picks: '1 de 60 opções', sees: 'Um livro de estilos de luta' },
  set: { key: 'school', name: 'Escola de Armas', picks: '1 estilo de luta', sees: 'Escolha um estilo de luta ao pegar o talento.' },
  choice: { key: 'resilient', name: 'Resiliente', picks: '1 habilidade', sees: 'Escolha uma habilidade' },
  damage: { key: 'affinity', name: 'Afinidade Elemental', picks: '1 tipo de dano', sees: 'Escolha um elemento.' },
  refusals: { key: 'veteran', name: 'Estilo do Veterano', picks: '1 de 4 opções', sees: 'Dano de arma corpo a corpo +1' },
  formula: { key: 'command', name: 'Voz de Comando', picks: '1 habilidade', sees: 'Sua voz faz o grupo se firmar.' },
};

/** The screen as the master reads it on a phone: the heading, what the player picks, and what the feat says. */
async function expectFeatRead(m: Page, screen: FeatOptionsScreen): Promise<void> {
  const read = featRead[screen];
  await expect(m.getByRole('heading', { level: 1, name: read.name })).toBeVisible();
  await expect(m.getByLabel('Nome do talento')).toHaveCount(0);
  await expect(m.getByRole('definition').filter({ hasText: read.picks })).toBeVisible();
  await expect(m.getByText(read.sees).first()).toBeVisible();
}

/** The states of a screen from a tablet up, each judged and saved: opens the route, brings the state up and returns its name. */
async function featStates(m: Page, screen: FeatOptionsScreen, table: FeatOptionsTable, campaignId: string, width: number, scheme: 'light' | 'dark'): Promise<void> {
  const where = `(${scheme}, ${width}px)`;
  const judge = async (state: string, name: string, fullPage = false) => {
    await expectScreenPasses(m, `Editor de talento, ${state} ${where}`);
    await shootFeat(m, name, width, scheme, fullPage);
  };
  const route = (key: string) => open(m, entryRoute(campaignId, key));
  const panel = m.getByRole('region', { name: 'Opções do talento' });
  switch (screen) {
    case 'options': {
      await route(table.veteran);
      await expect(m.getByLabel('Nome do talento').first()).toHaveValue('Estilo do Veterano');
      await expect(panel).toContainText('4 de 60 opções');
      await m.getByRole('button', { name: /Opção 2 · Mão Firme/ }).click();
      await expect(panel.getByLabel('Nome da opção').nth(1)).toBeVisible();
      await judge('a lista de opções com uma aberta', 'opcoes');
      break;
    }
    case 'limit': {
      await route(table.limit);
      await expect(panel).toContainText('60 de 60 opções');
      const add = panel.getByRole('button', { name: 'Adicionar uma opção' });
      await expect(add).toHaveAttribute('aria-disabled', 'true');
      await expect(panel.getByText('No máximo 60 opções. Remova uma para pôr outra.')).toBeVisible();
      await add.scrollIntoViewIfNeeded();
      await judge('a lista no limite de 60 opções', 'limite');
      break;
    }
    case 'set': {
      await route(table.school);
      await expect(panel).toContainText('Este talento oferece o conjunto Estilo de luta.');
      const set = m.getByRole('combobox', { name: 'Conjunto' });
      await expect(set).toHaveValue('fighting_style');
      await judge('o conjunto inteiro oferecido', 'conjunto');
      await openSelect(set);
      await judge('o conjunto aberto', 'conjunto-aberto');
      await set.press('Escape');
      break;
    }
    case 'choice': {
      await route(table.resilient);
      const side = m.getByRole('region', { name: 'Escolhas deste talento' });
      await expect(side).toContainText('Habilidade · efeito 1');
      await expect(side).toContainText('usada em 2 efeitos');
      await judge('a escolha nomeada e o cartão "Escolhas deste talento"', 'resiliente');
      const proficiency = m.locator('[data-field="table_feat.effects[2].proficiency"]');
      await expect(proficiency).toHaveValue('save.@habilidade');
      await openSelect(proficiency);
      await expect(proficiency.locator('optgroup legend').first()).toContainText('A escolha do talento');
      await expectInViewport(m, proficiency.locator('option.footer'));
      await judge('o grupo "A escolha do talento" aberto', 'resiliente-grupo-aberto');
      await proficiency.press('Escape');
      break;
    }
    case 'damage': {
      await route(table.affinity);
      const type = m.locator('[data-field="table_feat.effects[1].damage_type"]');
      await expect(type).toHaveValue('damage-type:@tipo_de_dano');
      await judge('a escolha de um tipo de dano', 'afinidade');
      await openSelect(type);
      await judge('o tipo de dano aberto', 'afinidade-aberto');
      await type.press('Escape');
      break;
    }
    case 'refusals': {
      await route(table.veteran);
      await pickRadio(m, /Um conjunto inteiro/);
      await m.getByRole('button', { name: 'Salvar talento' }).click();
      await expect(m.getByRole('alert').filter({ hasText: 'Não foi possível salvar o talento.' })).toBeVisible();
      await expect(m.getByText('Este talento tem opções próprias: a escolha oferece elas ou um conjunto, não os dois.')).toBeVisible();
      await judge('a recusa do servidor no campo', 'recusas');
      // The choice that was removed: the feat's first effect becomes text only, and what pointed at it has nothing to point at.
      await route(table.resilient);
      await m.locator('[data-field="table_feat.effects[0].type"]').selectOption({ label: 'Só texto' });
      const proficiency = m.locator('[data-field="table_feat.effects[1].proficiency"]');
      await expect(m.getByText('A escolha “habilidade” que este campo usava foi removida. Escolha outro valor.').first()).toBeVisible();
      await expect(proficiency.locator('option:checked')).toHaveText('Escolha…');
      const save = m.getByRole('button', { name: 'Salvar talento' });
      await expect(save).toHaveAttribute('aria-disabled', 'true');
      await expect(m.locator('#bar-reason')).toContainText('Escolha outro valor.');
      await judge('a escolha removida, com o salvar travado', 'escolha-removida');
      break;
    }
    case 'formula': {
      await route(table.command);
      const formula = m.locator('[data-field="table_feat.effects[1].value"]');
      await expect(formula).toHaveValue('8 + prof() + mod("@habilidade")');
      await expect(m.getByText('Lê-se:').first()).toBeVisible();
      await judge('a fórmula com os botões da escolha', 'formula');
      await formula.focus();
      await m.getByRole('button', { name: 'Valor · Habilidade' }).click();
      await expect(formula).toHaveValue('8 + prof() + mod("@habilidade") + score("@habilidade")');
      await expect(m.locator('.reading', { hasText: 'Lê-se: 8' })).toContainText('modificador da escolha Habilidade + valor da escolha Habilidade');
      await judge('a fórmula depois de pôr a escolha', 'formula-inserida');
      break;
    }
  }
}

async function scanFeatOptionsScreen(browser: Browser, screen: FeatOptionsScreen): Promise<void> {
  const context = await browser.newContext({ storageState: authStatePath('Mestre Teste'), viewport: featViewport(1280), ...featShotScale });
  const m = await context.newPage();
  try {
    await m.goto('/');
    const campaignId = await masterCampaign(m, `Acessibilidade opções do talento ${Date.now()}`);
    const table = await createFeatOptionsRPC(m, campaignId);
    for (const scheme of ['light', 'dark'] as const) {
      await m.emulateMedia({ colorScheme: scheme });
      for (const width of [390, 768, 1280]) {
        await m.setViewportSize(featViewport(width));
        if (width === 390) {
          await open(m, entryRoute(campaignId, table[featRead[screen].key]));
          await expectFeatRead(m, screen);
          await expectScreenPasses(m, `Talento lido pelo mestre no celular, ${featRead[screen].name} (${scheme}, 390px)`);
          await shootFeat(m, `leitura-${screen}`, width, scheme);
        } else {
          await featStates(m, screen, table, campaignId, width, scheme);
        }
      }
    }
  } finally {
    await context.close();
  }
}

const featRows: [FeatOptionsScreen, string][] = [
  ['options', 'a lista de opções do talento'],
  ['limit', 'a lista no limite de 60 opções'],
  ['set', 'o conjunto inteiro oferecido pela escolha'],
  ['choice', 'a escolha nomeada de uma habilidade com o grupo aberto'],
  ['damage', 'a escolha nomeada de um tipo de dano'],
  ['refusals', 'as recusas do servidor e a escolha removida'],
  ['formula', 'a fórmula com os botões da escolha'],
];

for (const [screen, name] of featRows) {
  test(`${name} do editor de talento passa no axe e nas conferências de layout nos dois temas, em 390, 768 e 1280`, { tag: ['@a11y', '@MR-025', '@RN-23'] }, async ({ browser }) => {
    test.setTimeout(300_000);
    await scanFeatOptionsScreen(browser, screen);
  });
}

// The kinds strip of "Conteúdo da mesa" on a tablet (#580, board 580-12): the open kind is in sight when the page opens and when the kind
// changes, the fade is 40 px wide, and it follows the strip when the window is resized.
async function scanKindsStrip(browser: Browser, colorScheme: 'light' | 'dark', width: number): Promise<void> {
  const master = await browser.newContext({ storageState: authStatePath('Mestre Teste'), colorScheme, viewport: { width, height: 900 } });
  const player = await browser.newContext({ storageState: authStatePath('Jogador Teste'), colorScheme, viewport: { width, height: 900 } });
  const m = await master.newPage();
  const p = await player.newPage();
  const where = `(${colorScheme}, ${width}px)`;
  const strip = m.locator('.menu__list');
  const state = () =>
    strip.evaluate((el) => {
      const on = el.querySelector('[aria-current="page"]')!.getBoundingClientRect();
      const box = el.getBoundingClientRect();
      return {
        name: el.querySelector('[aria-current="page"] span')!.textContent,
        inside: on.left >= box.left - 1 && on.right <= box.right + 1,
        start: el.classList.contains('menu__list--fade-start'),
        end: el.classList.contains('menu__list--fade-end'),
        moreBefore: el.scrollLeft > 1,
        moreAfter: el.scrollLeft + el.clientWidth < el.scrollWidth - 1,
        mask: getComputedStyle(el).maskImage,
        overflow: document.documentElement.scrollWidth - window.innerWidth,
      };
    });
  try {
    await Promise.all([m.goto('/'), p.goto('/')]);
    const campaignId = await campaignWithEmptyPlayer(m, p, `Acessibilidade faixa ${Date.now()}`);
    await open(m, `/campaigns/${campaignId}/content?kind=weapons`);
    await expect.poll(async () => (await state()).inside, { message: `Armas à vista ao abrir a página ${where}` }).toBe(true);
    const weapons = await state();
    expect(weapons.name, `o tipo aberto ${where}`).toBe('Armas');
    expect(weapons.start, `a borda esquerda esmaece, há tipos antes ${where}`).toBe(true);
    expect(weapons.end, `a borda direita não esmaece, Armas é o último ${where}`).toBe(false);
    expect(weapons.mask, `o esmaecimento de 40 px ${where}`).toContain('40px');
    expect(weapons.overflow, `a página sem rolagem lateral ${where}`).toBeLessThanOrEqual(0);

    await strip.getByRole('link', { name: /^Magias/ }).click();
    await expect(strip.locator('[aria-current="page"]')).toContainText('Magias');
    await expect.poll(async () => (await state()).inside, { message: `Magias à vista depois de trocar o tipo ${where}` }).toBe(true);
    const spells = await state();
    expect(spells.start && spells.end, `os dois lados esmaecem com um tipo do meio ${where}`).toBe(true);
    await expectScreenPasses(m, `Conteúdo da mesa, a faixa de tipos com um tipo do meio aberto ${where}`);

    await open(m, `/campaigns/${campaignId}/content`);
    const first = await state();
    expect(first.name).toBe('Classes');
    expect(first.start, `sem esmaecimento à esquerda no primeiro tipo ${where}`).toBe(false);
    expect(first.end, `esmaecimento à direita no primeiro tipo ${where}`).toBe(true);

    // The window is resized: the fade is measured again and follows what the strip really has beyond each edge.
    await m.setViewportSize({ width: 1090, height: 900 });
    await expect.poll(async () => {
      const s = await state();
      return s.start === s.moreBefore && s.end === s.moreAfter;
    }, { message: `o esmaecimento acompanha a faixa depois de redimensionar ${where}` }).toBe(true);
    await m.setViewportSize({ width, height: 900 });
    await expect.poll(async () => {
      const s = await state();
      return s.start === s.moreBefore && s.end === s.moreAfter && s.end;
    }, { message: `o esmaecimento volta ao tamanho da página ${where}` }).toBe(true);
  } finally {
    await Promise.all([master.close(), player.close()]);
  }
}

test('a faixa de tipos do conteúdo da mesa mostra o tipo aberto e o esmaecimento no tema claro, no tablet', { tag: ['@a11y', '@MR-025'] }, async ({ browser }) => {
  test.setTimeout(180_000);
  await scanKindsStrip(browser, 'light', 768);
});

test('a faixa de tipos do conteúdo da mesa mostra o tipo aberto e o esmaecimento no tema escuro, no tablet', { tag: ['@a11y', '@MR-025'] }, async ({ browser }) => {
  test.setTimeout(180_000);
  await scanKindsStrip(browser, 'dark', 768);
});

// The option rows of a subclass feature ask (#580, board 580-03): "Nível mínimo" is 140 px, "Adicionar pré-requisito" is a text action with a
// caret, "Remover opção" is in the "⋮" menu of the row, the hint says it is never the option itself, and the open feature's accent frame has
// no second outline of the option card a few pixels inside it.
async function scanOptionAsks(browser: Browser, colorScheme: 'light' | 'dark', width: number): Promise<void> {
  const master = await browser.newContext({ storageState: authStatePath('Mestre Teste'), colorScheme, viewport: { width, height: 900 } });
  const player = await browser.newContext({ storageState: authStatePath('Jogador Teste'), colorScheme, viewport: { width, height: 900 } });
  const m = await master.newPage();
  const p = await player.newPage();
  const where = `(${colorScheme}, ${width}px)`;
  try {
    await Promise.all([m.goto('/'), p.goto('/')]);
    const campaignId = await campaignWithEmptyPlayer(m, p, `Acessibilidade opções que pedem ${Date.now()}`);
    const brasa = await createEntryRPC(m, campaignId, 'tableOption', { namePt: 'Olhar de Brasa', descPt: ['Você enxerga no escuro.'], set: 'invocation' });
    const subclass = await createSubclassRPC(m, campaignId, {
      namePt: 'Guarda do Corvo',
      classKey: 'class:fighter',
      descPt: ['Quem aprendeu a lâmina com os corvos.'],
      levels: [{ level: 3, features: [{
        namePt: 'Truques de lâmina',
        descPt: ['Escolha entre as opções da lista.'],
        effects: [{ type: 'choice', choice: 'feature', count: 1 }],
        options: ['Golpe do Corvo', 'Asa Partida'].map((n) => ({ namePt: n, descPt: [`${n}: um truque da lista.`] })),
      }] }],
    });
    const entry = (await listEntries(m, campaignId)).find((e) => e.key === subclass)!;
    const feature = entry.tableSubclass.levels[0].features[0];
    const asking = { ...feature.options[1], prerequisite: { classLevel: { classKey: 'class:fighter', level: 7 }, requiresOptionKeys: [brasa] } };
    const updated = await callRPC(m, 'meurpg.rules.v1.TableContentService/UpdateTableEntry', {
      campaignId,
      key: subclass,
      expectedRevision: entry.revision,
      tableSubclass: { ...entry.tableSubclass, levels: [{ ...entry.tableSubclass.levels[0], features: [{ ...feature, options: [feature.options[0], asking] }] }] },
    });
    expect(updated.ok(), await updated.text()).toBeTruthy();

    await open(m, entryRoute(campaignId, subclass));
    await m.getByRole('button', { name: /Truques de lâmina/ }).first().click();
    const option = m.getByRole('group', { name: 'Opção 2' });
    await option.getByRole('button', { name: /Opção 2 · Asa Partida/ }).click();
    await expect(option.getByLabel('Nome da opção')).toHaveValue('Asa Partida');
    const add = option.getByRole('button', { name: 'Adicionar pré-requisito' });
    await add.scrollIntoViewIfNeeded();
    await expect(option).toContainText('Nunca a própria opção.');
    const level = await option.locator('app-ask-rows app-text-field').first().boundingBox();
    expect(level?.width, `"Nível mínimo" com 140 px ${where}`).toBeCloseTo(140, 0);
    await expect(add, `"Adicionar pré-requisito" é uma ação de texto ${where}`).not.toHaveClass(/mat-mdc-outlined-button/);
    expect(await add.evaluate((el) => getComputedStyle(el).borderTopWidth), `sem contorno em "Adicionar pré-requisito" ${where}`).toBe('0px');
    await expect(option.getByRole('button', { name: 'Remover opção' }), `"Remover opção" só no menu ${where}`).toHaveCount(0);
    // The accent frame is the open option's head alone; its fields (the nested editor) keep no outline of their own.
    expect(await option.evaluate((el) => getComputedStyle(el.querySelector('app-feature-editor .feature') ?? el).borderRightWidth), `os campos da opção sem contorno ${where}`).toBe('0px');
    await m.evaluate(() => (document.activeElement as HTMLElement | null)?.blur());
    await expectScreenPasses(m, `Editor de subclasse, a opção que pede nível e opção ${where}`);

    await option.getByRole('button', { name: /^Mais ações da opção/ }).click();
    await expect(m.getByRole('menuitem', { name: 'Remover opção' })).toBeVisible();
    await expectScreenPasses(m, `Editor de subclasse, o menu da opção ${where}`);
    await m.keyboard.press('Escape');
    await add.click();
    await expect(m.getByRole('menuitem', { name: /Magia que conhece/ })).toBeVisible();
    await expectScreenPasses(m, `Editor de subclasse, "Adicionar pré-requisito" aberto ${where}`);
  } finally {
    await Promise.all([master.close(), player.close()]);
  }
}

test('a opção de uma característica que pede nível e opção passa no axe e nas conferências de layout no tema escuro, no tablet', { tag: ['@a11y', '@MR-025', '@RN-23'] }, async ({ browser }) => {
  test.setTimeout(240_000);
  await scanOptionAsks(browser, 'dark', 768);
});

test('a opção de uma característica que pede nível e opção passa no axe e nas conferências de layout no tema claro, no desktop', { tag: ['@a11y', '@MR-025', '@RN-23'] }, async ({ browser }) => {
  test.setTimeout(240_000);
  await scanOptionAsks(browser, 'light', 1280);
});

// The option rows of a subclass feature (#580, board 580-03): closed rows with a summary line and two arrows, one open at a time with the
// accent frame on its head alone (the feature has the grey frame), its fields 36 px in, "Outras opções" offering the saved siblings
// with their "Opção N", the hint that a new option waits for the save, and a refusal of the server on the field of the pick.
async function scanOptionRows(browser: Browser, colorScheme: 'light' | 'dark', width: number): Promise<void> {
  const master = await browser.newContext({ storageState: authStatePath('Mestre Teste'), colorScheme, viewport: { width, height: 900 } });
  const player = await browser.newContext({ storageState: authStatePath('Jogador Teste'), colorScheme, viewport: { width, height: 900 } });
  const m = await master.newPage();
  const p = await player.newPage();
  const where = `(${colorScheme}, ${width}px)`;
  try {
    await Promise.all([m.goto('/'), p.goto('/')]);
    const table = await optionRowsTable(m, p, `Acessibilidade linhas de opção ${Date.now()}`);
    await open(m, entryRoute(table.campaignId, table.subclass));
    await m.getByRole('button', { name: /Truques de lâmina/ }).first().click();
    const rows = m.locator('section.options > [role="group"]');
    await expect(rows).toHaveCount(5);
    const toggle = (n: number) => rows.nth(n - 1).getByRole('button', { expanded: false }).or(rows.nth(n - 1).getByRole('button', { expanded: true })).first();
    const colour = (css: string) => m.evaluate((c) => { const e = document.createElement('i'); e.style.color = c; document.body.append(e); const v = getComputedStyle(e).color; e.remove(); return v; }, css);
    const accent = await colour('var(--mr-accent)');
    const line = await colour('var(--mr-line)');

    // Closed: one row each, a summary line, the arrows disabled at the ends, 12 px between rows.
    for (let n = 1; n <= 5; n++) {
      await expect(toggle(n), `a linha ${n} começa fechada ${where}`).toHaveAttribute('aria-expanded', 'false');
    }
    await expect(rows.nth(0)).toContainText('Opção 1 · Golpe do Corvo');
    await expect(rows.nth(0)).toContainText('Soma o dado de manobra ao dano · não pede nada');
    await expect(rows.nth(1)).toContainText('Soma o dado ao ataque · pede Guerreiro 7 e Golpe do Corvo');
    await expect(rows.nth(2)).toContainText('pede Guerreiro 10');
    await expect(m.getByRole('button', { name: 'Subir a opção Golpe do Corvo' })).toBeDisabled();
    await expect(m.getByRole('button', { name: 'Descer a opção Grito do Bando' })).toBeDisabled();
    await expect(m.getByRole('button', { name: 'Subir a opção Asa Partida' })).toBeEnabled();
    await expect(m.getByRole('button', { name: 'Descer a opção Asa Partida' })).toBeEnabled();
    const closed = await m.evaluate(() => {
      const heads = [...document.querySelectorAll('section.options > [role="group"] .opt__head')].map((h) => h.getBoundingClientRect());
      const arrow = document.querySelector('button[aria-label="Subir a opção Asa Partida"]')!.getBoundingClientRect();
      const box = document.querySelector('app-class-features .item--open')!;
      const style = getComputedStyle(box);
      return { heights: heads.map((h) => h.height), gaps: heads.slice(1).map((h, i) => h.top - heads[i].bottom), arrow: [arrow.width, arrow.height], frame: style.borderTopColor, frameWidth: style.borderTopWidth, bg: style.backgroundColor, head: getComputedStyle(document.querySelector('.opt__head')!).backgroundColor };
    });
    for (const h of closed.heights) expect(h, `cada linha fechada tem de 56 a 60 px ${where}`).toBeGreaterThanOrEqual(56);
    for (const h of closed.heights) expect(h).toBeLessThanOrEqual(60);
    for (const g of closed.gaps) expect(g, `12 px entre as linhas ${where}`).toBeCloseTo(12, 0);
    expect(closed.arrow[0], `as setas são os botões de ícone do sistema, de 40 px no mínimo ${where}`).toBeGreaterThanOrEqual(40);
    expect(closed.arrow[1]).toBeGreaterThanOrEqual(40);
    expect(closed.frame, `a característica aberta tem a moldura cinza, não a de destaque ${where}`).toBe(line);
    expect(closed.frame).not.toBe(accent);
    expect(closed.frameWidth).toBe('1px');
    expect(closed.head, `a linha usa a cor da superfície, a característica a do fundo ${where}`).not.toBe(closed.bg);
    await m.evaluate(() => (document.activeElement as HTMLElement | null)?.blur());
    await expectScreenPasses(m, `Editor de subclasse, as opções fechadas ${where}`);

    // One open: the accent frame on its head alone, the fields 36 px in, the others closed.
    await toggle(2).click();
    await expect(toggle(2)).toHaveAttribute('aria-expanded', 'true');
    await toggle(3).click();
    await expect(toggle(2), `uma linha aberta por vez ${where}`).toHaveAttribute('aria-expanded', 'false');
    await expect(toggle(3)).toHaveAttribute('aria-expanded', 'true');
    await expect(toggle(3), 'o foco fica no botão da linha').toBeFocused();
    const open3 = await m.evaluate(() => {
      const box = document.querySelector('app-class-features .item--open')!;
      const accentBorders = [...box.querySelectorAll('*')].filter((e) => { const s = getComputedStyle(e); return s.borderTopWidth !== '0px' && s.borderTopStyle !== 'none' && s.borderTopColor === getComputedStyle(document.querySelector('.opt--open .opt__head')!).borderTopColor; });
      const head = document.querySelector('.opt--open .opt__head')!;
      const body = document.querySelector('.opt--open .opt__body app-text-field')!;
      const hs = getComputedStyle(head);
      return { frame: [hs.borderTopColor, hs.borderTopWidth, hs.boxShadow], count: accentBorders.length, indent: body.getBoundingClientRect().left - head.getBoundingClientRect().left, bodyOutside: !head.contains(body) };
    });
    expect(open3.frame[0], `a linha aberta tem o contorno de destaque ${where}`).toBe(accent);
    expect(open3.frame[2], 'com a segunda linha de 1 px por dentro (2 px no total)').toContain('inset');
    expect(open3.count, `só a linha aberta tem o contorno de destaque ${where}`).toBe(1);
    expect(open3.indent, `os campos entram 36 px, fora da moldura ${where}`).toBeCloseTo(36, 0);
    expect(open3.bodyOutside).toBe(true);

    // "Outras opções" offers the saved siblings with their place, never the option itself, and says a new option waits for the save.
    const row3 = rows.nth(2);
    await row3.getByRole('button', { name: 'Adicionar pré-requisito' }).click();
    await m.getByRole('menuitem', { name: /Outras opções/ }).click();
    // The add control is the board's "Adicionar opção" button; it opens the system's menu panel, each choice with its origin.
    await row3.getByRole('button', { name: 'Adicionar opção' }).click();
    const choices = m.getByRole('menuitem');
    await expect(choices.filter({ hasText: 'Golpe do Corvo' }).filter({ hasText: 'Opção 1' })).toHaveCount(1);
    await expect(choices.filter({ hasText: 'Asa Partida' }).filter({ hasText: 'Opção 2' })).toHaveCount(1);
    await expect(choices.filter({ hasText: /^Bico de Ferro/ }), `nunca a própria opção ${where}`).toHaveCount(0);
    await expect(m.locator('.pick-menu .mat-mdc-menu-item:not(:has(.mr-tag))'), `toda escolha leva a sua origem ${where}`).toHaveCount(0);
    await expect(row3).toContainText('Nunca a própria opção.');
    await expect(row3).not.toContainText('depois de salvar a característica');
    await choices.filter({ hasText: 'Golpe do Corvo' }).click();
    await expect(row3.locator('.pick__count'), `a contagem fica no fim da linha ${where}`).toHaveText('1 de 10');
    await expect(row3.locator('app-pick-list .chip', { hasText: 'Golpe do Corvo' }).locator('.mr-tag')).toHaveText('Opção 1');
    const chipGap = await row3.locator('app-pick-list .chip', { hasText: 'Golpe do Corvo' }).evaluate((chip) => {
      const tag = chip.querySelector('.mr-tag')!;
      const name = document.createRange();
      name.selectNodeContents([...chip.childNodes].find((n) => n.nodeType === 3 && n.textContent!.includes('Golpe do Corvo'))!);
      return tag.getBoundingClientRect().left - name.getBoundingClientRect().right;
    });
    expect(chipGap, `a etiqueta "Opção 1" não encosta no nome, 8 px de intervalo ${where}`).toBeGreaterThanOrEqual(7.5);
    await m.getByRole('button', { name: 'Adicionar uma opção' }).click();
    await expect(rows).toHaveCount(6);
    await expect(toggle(6), 'a opção nova abre').toHaveAttribute('aria-expanded', 'true');
    await expect(rows.nth(5).getByLabel('Nome da opção'), 'e leva o foco no nome').toBeFocused();
    await toggle(3).click();
    await expect(row3).toContainText('Uma opção nova só pode ser pedida depois de salvar a característica.');
    await expect(row3).toContainText('Nunca a própria opção.');
    await m.evaluate(() => (document.activeElement as HTMLElement | null)?.blur());
    await expectScreenPasses(m, `Editor de subclasse, "Outras opções" com a opção irmã ${where}`);

    // "Como os jogadores veem": the open feature, with the muted "Pede" line of each option.
    const side = m.getByRole('complementary', { name: 'Como os jogadores veem' });
    await expect(side).toContainText('Truques de lâmina');
    await expect(side).toContainText('3 de 5 opções');
    await expect(side.getByText('Pede Guerreiro 7 e Golpe do Corvo.')).toBeVisible();
    await expect(side.getByText('Pede Guerreiro 10 e Golpe do Corvo.'), 'o preview segue o que se digita').toBeVisible();
    const asks = await side.locator('.asks').first().evaluate((el) => ({ color: getComputedStyle(el).color, text: getComputedStyle(el.parentElement!).color }));
    expect(asks.color, `a linha "Pede" é apagada ${where}`).not.toBe(asks.text);

    // The arrows move an option with its key, and the focus stays on the arrow.
    await m.getByRole('button', { name: 'Descer a opção Golpe do Corvo' }).click();
    await expect(rows.nth(0)).toContainText('Opção 1 · Asa Partida');
    await expect(m.getByRole('button', { name: 'Descer a opção Golpe do Corvo' }), `o foco fica na seta ${where}`).toBeFocused();
    await m.getByRole('button', { name: 'Subir a opção Golpe do Corvo' }).click();
    await expect(rows.nth(0)).toContainText('Opção 1 · Golpe do Corvo');

    // The server's refusal (two options waiting for each other) lands at the field of the pick, in an open row marked in its summary.
    await toggle(6).click();
    await m.getByRole('button', { name: 'Mais ações da opção 6' }).click();
    await m.getByRole('menuitem', { name: 'Remover opção' }).click();
    await expect(rows).toHaveCount(5);
    await toggle(1).click();
    await rows.nth(0).getByRole('button', { name: 'Adicionar pré-requisito' }).click();
    await m.getByRole('menuitem', { name: /Outras opções/ }).click();
    await rows.nth(0).getByRole('button', { name: 'Adicionar opção' }).click();
    await m.getByRole('menuitem').filter({ hasText: 'Asa Partida' }).click();
    await m.getByRole('button', { name: 'Salvar subclasse' }).click();
    // The two options that wait for each other are marked, and no other: option 1 (asked Asa Partida) and option 2 (asks Golpe do Corvo).
    const waiting = 'Esta opção e a que ela pede esperam uma pela outra: nenhuma das duas poderia ser escolhida. Tire um dos pedidos.';
    await expect(rows.locator('.opt__bad'), `só as duas opções que esperam uma pela outra são marcadas ${where}`).toHaveCount(2);
    await expect(rows.nth(0).locator('.opt__bad'), `a opção 1 é marcada ${where}`).toBeVisible();
    await expect(rows.nth(1).locator('.opt__bad'), `a opção 2 é marcada ${where}`).toBeVisible();
    for (const n of [3, 4, 5]) {
      await expect(rows.nth(n - 1).locator('.opt__bad'), `a opção ${n} não é marcada ${where}`).toHaveCount(0);
    }
    // Layout of a refused row: the arrows and the "⋮" keep the width of the rows below, and the tag is a no-wrap item after the name on the
    // title line, outside the summary, with no dot; the refused row has the danger border and tint.
    const refusedLayout = await m.evaluate(() => {
      const rowsEl = [...document.querySelectorAll('section.options > [role="group"]')];
      const widths = rowsEl.map((r) => [...r.querySelectorAll('.opt__head > button.act')].map((b) => Math.round(b.getBoundingClientRect().width)));
      const line = rowsEl[0].querySelector('.opt__line')!;
      const name = line.querySelector('.opt__title')!.getBoundingClientRect();
      const tag = line.querySelector('.opt__bad')!;
      const t = tag.getBoundingClientRect();
      return {
        widths,
        inSummary: !!rowsEl[0].querySelector('.opt__sub .opt__bad'),
        dot: !!rowsEl[0].querySelector('.opt__dot'),
        sameLine: Math.abs(t.top + t.height / 2 - (name.top + name.height / 2)) < 12,
        gap: t.left - name.right,
        noWrap: getComputedStyle(tag).whiteSpace,
        border: getComputedStyle(rowsEl[0].querySelector('.opt__head')!).borderTopColor,
        plain: getComputedStyle(rowsEl[2].querySelector('.opt__head')!).borderTopColor,
      };
    });
    for (const w of refusedLayout.widths) expect(w, `as setas e o "⋮" têm o mesmo tamanho em todas as linhas ${where}`).toEqual(refusedLayout.widths[2]);
    expect(refusedLayout.inSummary, `a marca fica fora do resumo ${where}`).toBe(false);
    expect(refusedLayout.dot, `sem ponto ${where}`).toBe(false);
    expect(refusedLayout.sameLine, `a marca fica na linha do nome ${where}`).toBe(true);
    expect(refusedLayout.gap, `a marca não encosta no nome ${where}`).toBeGreaterThanOrEqual(7.5);
    expect(refusedLayout.noWrap, `a marca não quebra ${where}`).toBe('nowrap');
    expect(refusedLayout.border, `a linha recusada tem a borda de perigo ${where}`).not.toBe(refusedLayout.plain);
    await expect(rows.nth(0), `a linha recusada leva a classe de recusa ${where}`).toHaveClass(/opt--bad/);
    // The chip the refusal names (Asa Partida, which asks for this option in turn) is drawn flagged, and the sentence stands under the chips.
    const flagged = rows.nth(0).locator('app-pick-list .chip[data-flagged]');
    await expect(flagged, `o chip da recusa é marcado ${where}`).toHaveCount(1);
    await expect(flagged).toContainText('Asa Partida');
    await expect(flagged.locator('.mr-visually-hidden')).toHaveText(', com problema');
    // The first row opens and says why at the field of the pick, in words; the generic sentence is gone.
    await expect(toggle(1)).toHaveAttribute('aria-expanded', 'true');
    const note = rows.nth(0).locator('app-ask-rows app-field-note').filter({ hasText: waiting });
    await expect(note, `a recusa diz por quê, no campo de "Outras opções" ${where}`).toHaveCount(1);
    await expect(rows.nth(0)).not.toContainText('Este valor não é aceito.');
    // The arrows keep a refusal on the option it was about: Asa Partida (marked) goes down past the third option (not marked), the mark goes with it.
    await expect(rows.nth(1)).toContainText('Opção 2 · Asa Partida');
    await m.getByRole('button', { name: 'Descer a opção Asa Partida' }).click();
    await expect(rows.nth(2), `a marca anda com a opção ${where}`).toContainText('Opção 3 · Asa Partida');
    await expect(rows.nth(2).locator('.opt__bad')).toBeVisible();
    await expect(rows.nth(1), `a opção que subiu não herda a marca ${where}`).not.toContainText('Precisa de ajuste');
    await expect(rows.nth(0).locator('.opt__bad')).toBeVisible();
    await expect(rows.locator('.opt__bad')).toHaveCount(2);
    await m.evaluate(() => (document.activeElement as HTMLElement | null)?.blur());
    await expectScreenPasses(m, `Editor de subclasse, a recusa no campo de "Outras opções" ${where}`);
  } finally {
    await Promise.all([master.close(), player.close()]);
  }
}

test('as opções de uma característica são linhas fechadas, uma aberta por vez, com irmãs em "Outras opções", no tema claro, no desktop', { tag: ['@a11y', '@MR-025', '@RN-23'] }, async ({ browser }) => {
  test.setTimeout(300_000);
  await scanOptionRows(browser, 'light', 1280);
});

test('as opções de uma característica são linhas fechadas, uma aberta por vez, com irmãs em "Outras opções", no tema escuro, no tablet', { tag: ['@a11y', '@MR-025', '@RN-23'] }, async ({ browser }) => {
  test.setTimeout(300_000);
  await scanOptionRows(browser, 'dark', 768);
});

/** The editor's "Habilidades" step of a sheet saved before the item had its own place: "Bônus manuais" and "Valor com item" (#1120). */
async function scanItemScores(browser: Browser, colorScheme: 'light' | 'dark', width: number): Promise<void> {
  const master = await browser.newContext({ storageState: authStatePath('Mestre Teste'), colorScheme, viewport: sizeOf(width) });
  const player = await browser.newContext({ storageState: authStatePath('Jogador Teste'), colorScheme, viewport: sizeOf(width) });
  const m = await master.newPage();
  const p = await player.newPage();
  const where = `(${colorScheme}, ${width}px)`;
  try {
    await Promise.all([m.goto('/'), p.goto('/')]);
    const { campaignId } = await emptyTable(m, p, `Acessibilidade valor com item ${Date.now()}`);
    const characterId = await createSheetRPC(p, campaignId, icaroSheetBody('class:fighter'));
    await masterSetsAbilityPartsRPC(m, campaignId, characterId, { extraAbilityBonuses: { strength: 6 } });
    await open(m, `/campaigns/${campaignId}/characters/${characterId}/edit`);
    await m.getByRole('tab', { name: 'Habilidades' }).click();
    const bonuses = m.locator('details.bonuses').filter({ hasText: 'Bônus manuais' });
    const items = m.locator('details.bonuses').filter({ has: m.locator('.bonuses__title', { hasText: 'Valor com item' }) });
    await expect(bonuses.locator('.bonuses__state')).toHaveText('Em uso: Força +6.');
    await expect(items.locator('.bonuses__state')).toHaveText('Nenhum em uso.');
    await expectScreenPasses(m, `Habilidades, os dois lugares fechados ${where}`);
    await bonuses.locator('summary').click();
    await expect(bonuses.locator('.bonuses__note')).toBeVisible();
    await expectScreenPasses(m, `Habilidades, "Bônus manuais" aberto com a linha calma ${where}`);
    await items.locator('summary').click();
    await m.getByLabel('Força (valor com item)').fill('19');
    await expect(items.locator('.bonuses__state')).toHaveText('Em uso: Força 19.');
    await expect(bonuses.locator('.bonuses__note')).toBeHidden();
    await expectScreenPasses(m, `Habilidades, os dois lugares abertos com o valor do item ${where}`);
    await m.getByLabel('Força (valor com item)').fill('31');
    await items.locator('summary').click();
    await m.getByRole('button', { name: 'Salvar ficha' }).click();
    await expect(items.getByText('De 1 a 30.')).toBeVisible();
    await expectScreenPasses(m, `Habilidades, o valor do item fora do intervalo ${where}`);
  } finally {
    await Promise.all([master.close(), player.close()]);
  }
}

test('o editor com "Valor com item" passa no axe e nas conferências de layout no tema claro, no desktop', { tag: ['@a11y', '@MR-004'] }, async ({ browser }) => {
  test.setTimeout(180_000);
  await scanItemScores(browser, 'light', 1280);
});

test('o editor com "Valor com item" passa no axe e nas conferências de layout no tema escuro, no celular', { tag: ['@a11y', '@MR-004'] }, async ({ browser }) => {
  test.setTimeout(180_000);
  await scanItemScores(browser, 'dark', 390);
});

/** A bard with no instrument on the sheet: the editor's step "Escolhas" with the three instruments open, then picked and saved. */
async function scanBardInstruments(browser: Browser, colorScheme: 'light' | 'dark', width: number): Promise<void> {
  const master = await browser.newContext({ storageState: authStatePath('Mestre Teste'), colorScheme, viewport: sizeOf(width) });
  const player = await browser.newContext({ storageState: authStatePath('Jogador Teste'), colorScheme, viewport: sizeOf(width) });
  const m = await master.newPage();
  const p = await player.newPage();
  const where = `(${colorScheme}, ${width}px)`;
  try {
    await Promise.all([m.goto('/'), p.goto('/')]);
    const { campaignId } = await emptyTable(m, p, `Acessibilidade instrumentos do bardo ${Date.now()}`);
    const body = characterRpcBody('PLAYER', bardWithoutInstruments) as { sheet: { full: object } };
    body.sheet.full = { ...body.sheet.full, ...bardSpells };
    const characterId = await createSheetRPC(p, campaignId, body);
    await takeOutInstrumentsRPC(m, campaignId, characterId);
    await open(p, `/campaigns/${campaignId}/characters/${characterId}/edit`);
    await p.getByRole('tab', { name: /^Escolhas/ }).click();
    const tools = p.getByRole('region', { name: /Ferramentas/ });
    await expect(tools).toContainText('Falta escolher');
    await expect(tools).toContainText('0 de 3');
    await expect(tools).toContainText('3 proficiências com ferramentas à escolha.');
    await expectScreenPasses(p, `Escolhas, os três instrumentos do bardo em aberto ${where}`);
    for (const name of ['Alaúde', 'Flauta', 'Tambor']) {
      await tools.getByRole('checkbox', { name, exact: true }).click();
    }
    await expect(tools).toContainText('Feito');
    await expect(tools).toContainText('Já escolheu 3');
    await expectScreenPasses(p, `Escolhas, os três instrumentos do bardo escolhidos ${where}`);
    await p.getByRole('button', { name: 'Salvar ficha' }).click();
    await expect(p).toHaveURL(new RegExp(`/characters/${characterId}$`));
    const got = await callRPC(p, 'meurpg.characters.v1.CharacterService/GetCharacter', { campaignId, characterId });
    expect(got.ok(), await got.text()).toBeTruthy();
    expect((await got.json()).character.sheet.full.featureChoiceKeys).toEqual(
      expect.arrayContaining(['class:bard#tool=proficiency:lute', 'class:bard#tool=proficiency:flute', 'class:bard#tool=proficiency:drum']),
    );
  } finally {
    await Promise.all([master.close(), player.close()]);
  }
}

for (const [scheme, width] of [['light', 1280], ['dark', 390]] as const) {
  test(`os três instrumentos do bardo no editor passam no axe e nas conferências de layout no tema ${scheme === 'light' ? 'claro' : 'escuro'}, a ${width} px`, { tag: ['@a11y', '@MR-025', '@RN-33'] }, async ({ browser }) => {
    test.setTimeout(180_000);
    await scanBardInstruments(browser, scheme, width);
  });
}

/**
 * What "Bônus manuais" leaves of an increase (one point, or nothing), and a second class with its own. The page is on
 * "Habilidades" of the Guerreiro 6, with the manual bonuses open.
 */
async function scanAbilityIncreaseLeft(p: Page, block: (level: number) => Locator, where: string): Promise<void> {
  const wisdom = p.getByLabel('Sabedoria (bônus manual)');
  await p.getByLabel('Constituição (bônus manual)').fill('0');
  await wisdom.fill('1');
  await expect(block(4).getByText('+1 em uma habilidade', { exact: true })).toBeVisible();
  await expectScreenPasses(p, `Habilidades, um ponto de incremento por escolher ${where}`);
  await wisdom.fill('2');
  await expect(block(4)).toContainText('Já feito em “Bônus manuais”: Sabedoria +2.');
  await expectScreenPasses(p, `Habilidades, um incremento já feito em "Bônus manuais" ${where}`);
  await wisdom.fill('0');

  await p.getByRole('tab', { name: /^Básico/ }).click();
  await p.getByRole('button', { name: 'Adicionar classe' }).click();
  const second = p.locator('app-class-block').nth(1);
  const secondClass = second.getByRole('combobox', { name: 'Classe', exact: true });
  await secondClass.focus();
  await secondClass.press('Enter');
  await p.getByRole('option', { name: 'Clérigo', exact: true }).click();
  await second.getByLabel('Nível', { exact: true }).fill('4');
  await p.getByRole('tab', { name: /^Habilidades/ }).click();
  const cleric = p.getByRole('region', { name: 'Incremento no Valor de Habilidade, Clérigo · nível 4' });
  await expect(cleric).toContainText('Falta escolher');
  await expect(block(4)).toContainText('Falta escolher');
  await expectScreenPasses(p, `Habilidades, duas classes, cada uma com o seu incremento ${where}`);
}

/**
 * The Ability Score Improvement of a new character (#1704): the blocks open and missing with the button waiting, two
 * ticks of "+1 em duas", a made block folded after the step is left, and the master's note under a button that waits
 * for nothing.
 */
async function scanAbilityIncrease(browser: Browser, colorScheme: 'light' | 'dark', width: number): Promise<void> {
  const master = await browser.newContext({ storageState: authStatePath('Mestre Teste'), colorScheme, viewport: sizeOf(width) });
  const player = await browser.newContext({ storageState: authStatePath('Jogador Teste'), colorScheme, viewport: sizeOf(width) });
  const m = await master.newPage();
  const p = await player.newPage();
  const where = `(${colorScheme}, ${width}px)`;
  try {
    await Promise.all([m.goto('/'), p.goto('/')]);
    const campaignId = await campaignWithEmptyPlayer(m, p, `Acessibilidade incremento ${Date.now()}`);
    const fill = async (page: Page, route: 'characters/new' | 'reserved/new') => {
      const pick = async (label: string, option: string) => {
        const control = page.getByRole('combobox', { name: label, exact: true });
        await control.focus();
        await control.press('Enter');
        await page.getByRole('option', { name: option, exact: true }).click();
      };
      await open(page, `/campaigns/${campaignId}/${route}`);
      await page.getByLabel('Nome do personagem', { exact: true }).fill('Bruna');
      await pick('Raça', 'Humano');
      await pick('Classe', 'Guerreiro');
      await page.getByLabel('Nível', { exact: true }).fill('6');
      await pick('Subclasse', 'Campeão');
      await pick('Antecedente', 'Acólito');
      await page.getByRole('tab', { name: /^Habilidades/ }).click();
    };
    const block = (page: Page, level: number) => page.getByRole('region', { name: `Incremento no Valor de Habilidade, Guerreiro · nível ${level}` });

    await fill(p, 'characters/new');
    await expect(block(p, 4)).toContainText('Preencha os seis valores primeiro.');
    await expectScreenPasses(p, `Habilidades, sem os seis valores ${where}`);
    await p.locator('.seg__item').filter({ hasText: 'Digitar' }).click();
    await expect(block(p, 4)).toContainText('Falta escolher');
    await expect(p.locator('#choices-missing')).toContainText('faltam os incrementos dos níveis 4 e 6.');
    await expectScreenPasses(p, `Habilidades, os incrementos por escolher ${where}`);

    await block(p, 4).getByRole('radio', { name: '+1 em duas' }).check();
    await block(p, 4).getByRole('checkbox', { name: 'Força (incremento)' }).check();
    await expectScreenPasses(p, `Habilidades, uma de duas marcada ${where}`);
    await block(p, 4).getByRole('checkbox', { name: 'Destreza (incremento)' }).check();
    await expect(block(p, 4)).toContainText('Feito');
    await p.getByRole('tab', { name: /^Perícias/ }).click();
    await p.getByRole('tab', { name: /^Habilidades/ }).click();
    await expect(block(p, 4).getByRole('button', { name: 'Mudar o incremento de Guerreiro · nível 4' })).toBeVisible();
    await expectScreenPasses(p, `Habilidades, um incremento feito e dobrado ${where}`);

    // The longest reason and the shortest, under their names: a negative manual bonus and a score at 20.
    await p.getByLabel('Força', { exact: true }).fill('18');
    await p.locator('details.bonuses > summary').filter({ hasText: 'Bônus manuais' }).click();
    await p.getByLabel('Constituição (bônus manual)').fill('-1');
    await expect(block(p, 6).getByText('Tem bônus manual negativo. Tire-o antes de aumentar.')).toBeVisible();
    await expect(block(p, 6).getByText('Já está em 20.')).toBeVisible();
    await expectScreenPasses(p, `Habilidades, as linhas apagadas com o motivo ${where}`);
    await scanAbilityIncreaseLeft(p, (level) => block(p, level), where);

    // The master does not make a player's sheet at characters/new: theirs is the reserved one.
    await fill(m, 'reserved/new');
    await expect(m.locator('.editor__open-increase')).toContainText('ficaram sem escolha');
    await expectScreenPasses(m, `O mestre, o incremento que fica em aberto ${where}`);
  } finally {
    await Promise.all([master.close(), player.close()]);
  }
}

for (const [colorScheme, width] of [['light', 390], ['dark', 320], ['dark', 1280]] as const) {
  test(`o incremento de habilidade na criação passa no axe e nas conferências de layout no tema ${colorScheme === 'light' ? 'claro' : 'escuro'}, a ${width} px`, { tag: ['@a11y', '@RN-33'] }, async ({ browser }) => {
    test.setTimeout(180_000);
    await scanAbilityIncrease(browser, colorScheme, width);
  });
}
