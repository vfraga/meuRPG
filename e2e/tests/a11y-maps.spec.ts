import { expect, type Browser, type Locator, type Page } from '@playwright/test';
import { test } from './diagnostics';
import { expectLoaded } from './loaded';
import { followMapLink, openPlayerMap, endOpenSessionRPC, openSessionPage, showMapTool, showMasterTab, startSessionRPC } from './live-session-support';
import { canvasPng, createMapRPC, createPointRPC, placeTokenRPC, revealMapRPC, setCurrentMapRPC, tableForMaps, uploadImageRPC } from './maps-support';
import { beginAttackCombatRPC, setGridRPC, pensantusCasting, tableForCombat, toren, torenSheet } from './combat-support';
import { openSceneRPC, tableForScenes } from './scene-support';
import { printRoute, tableForPrinting } from './print-support';
import { movingTable, paintRPC, pickRadio, rightwards, tapSquare } from './move-support';
import { beginFogCombat, moveTo, sessionRoute, setCarriedLightRPC, tableForFog } from './fog-support';
import { authStatePath, callRPC, newSignedInContext, openActionTab, pensantus } from './support';
import { movePensantus, pensantusFirst, trapRPC, trapStopOutside, treasureRPC } from './trap-support';
import { cavePoints, clickSquare, dragSquares, editorRoute, mapToPaint } from './editor-support';
import { factor, masterCampaign, setTableRulesRPC, wallSquares } from './table-rules-support';
import { featShotScale, shootFeat } from './feat-options-support';
import { generateSceneRPC, mapRoute, tableForImages } from './images-support';
import { openCombatPanel, openMap, openTurn } from './combat-layout';
import { waitForEncounterRevision } from './revision-support';
import { LIT, WIDTHS as SUN_WIDTHS, sunSpot as sunBar, mapCard as sunMapCard, paintStatus as sunPaintStatus, setSunlightRPC, shoot as shootSun, sunSwitch, sunlightTable, viewportOf as sunViewport } from './sunlight-support';
import { expectScreenPasses, open, sizeOf } from './a11y-support';
import { showImageRPC } from './table-screen-support';
import { scanLight } from './light-walks';

/**
 * The maps' screens (Etapa 5, MR-008, MR-009, MR-012, MR-028): "Novo mapa",
 * the editor with a point selected, the player's map with a point's sheet
 * open, the picker dialog, and the session page with the current map and
 * with an image on show, for the master and for the player.
 */
async function scanMapScreens(browser: Browser, colorScheme: 'light' | 'dark', width: number): Promise<void> {
  test.setTimeout(120_000);
  const options = { colorScheme, viewport: { width, height: 900 } };
  const master = await browser.newContext({ ...options, storageState: authStatePath('Mestre Teste') });
  const player = await browser.newContext({ ...options, storageState: authStatePath('Jogador Teste') });
  const masterPage = await master.newPage();
  const playerPage = await player.newPage();
  const suffix = `(${colorScheme}, ${width}px)`;
  let campaignId = '';
  try {
    await masterPage.goto('/');
    await playerPage.goto('/');
    const table = await tableForMaps(masterPage, playerPage, `Acessibilidade mapas ${Date.now()}`, true);
    campaignId = table.campaignId;
    const worldImage = await uploadImageRPC(masterPage, campaignId, 'Mapa de Mirathel', await canvasPng(masterPage, 1200, 800, 'Mirathel'));
    const towerImage = await uploadImageRPC(masterPage, campaignId, 'Planta da torre', await canvasPng(masterPage, 800, 800, 'Torre', '#5b4834'));
    await uploadImageRPC(masterPage, campaignId, 'Capitão Goblin', await canvasPng(masterPage, 400, 500, 'Capitão Goblin', '#3a3a2a'));
    const tower = await createMapRPC(masterPage, campaignId, 'Torre de Mirathel', towerImage);
    const world = await createMapRPC(masterPage, campaignId, 'Mirathel e arredores', worldImage);
    await revealMapRPC(masterPage, campaignId, tower);
    await revealMapRPC(masterPage, campaignId, world);
    await createPointRPC(masterPage, campaignId, world, { kind: 'BATTLE', name: 'Emboscada na estrada', xBp: 3800, yBp: 6200, revealed: true });
    await createPointRPC(masterPage, campaignId, world, { kind: 'SUBMAP', name: 'Torre de Mirathel', description: 'Uma torre antiga na colina.', xBp: 7100, yBp: 2800, targetMapId: tower, revealed: true });
    await createPointRPC(masterPage, campaignId, world, { kind: 'SCENE', name: 'Ruínas élficas', xBp: 8300, yBp: 7600 });
    await placeTokenRPC(masterPage, campaignId, world, table.characterId, 5200, 5400);
    await placeTokenRPC(masterPage, campaignId, world, table.npcId!, 3700, 6000);

    await open(masterPage, `/campaigns/${campaignId}/maps/new`);
    await expectScreenPasses(masterPage, `Novo mapa ${suffix}`);
    await masterPage.getByRole('button', { name: 'Criar mapa' }).click();
    await expect(masterPage.getByText('Dê um nome ao mapa.')).toBeVisible();
    await masterPage.waitForFunction(() => document.getAnimations().every((a) => a.playState !== 'running'));
    await expectScreenPasses(masterPage, `Novo mapa com erros ${suffix}`);

    await open(masterPage, `/campaigns/${campaignId}/maps/${world}`);
    await expectScreenPasses(masterPage, `Mapa, mestre ${suffix}`);
    // E6-27: the header renaming, and asking before deleting.
    await masterPage.getByRole('button', { name: 'Renomear' }).click();
    await expect(masterPage.getByLabel('Nome do mapa')).toBeFocused();
    await expectScreenPasses(masterPage, `Mapa, renomear ${suffix}`);
    await masterPage.getByRole('button', { name: 'Cancelar' }).click();
    await masterPage.getByRole('button', { name: 'Apagar mapa' }).click();
    await expect(masterPage.getByRole('group', { name: /^Apagar / }).getByRole('button', { name: 'Cancelar' })).toBeFocused();
    await expectScreenPasses(masterPage, `Mapa, apagar ${suffix}`);
    await masterPage.getByRole('group', { name: /^Apagar / }).getByRole('button', { name: 'Cancelar' }).click();
    if (width >= 768) {
      await masterPage.getByRole('button', { name: 'Ruínas élficas, Cena de RP, escondido' }).click();
      await expect(masterPage.getByRole('heading', { name: 'Ruínas élficas' })).toBeVisible();
      await expectScreenPasses(masterPage, `Editor com um ponto escolhido ${suffix}`);
      // A Submapa with a destination ("Abrir <mapa>"), then "Criar mapa novo…" open in the panel.
      await masterPage.getByRole('button', { name: 'Torre de Mirathel, Submapa' }).first().click();
      await expect(masterPage.getByRole('link', { name: /^Abrir / })).toBeVisible();
      await expectScreenPasses(masterPage, `Editor, submapa com "Abrir" ${suffix}`);
      await masterPage.getByLabel('Leva para').selectOption({ label: 'Criar mapa novo…' });
      await expect(masterPage.getByRole('button', { name: 'Criar mapa e usar' })).toBeVisible();
      await masterPage.waitForFunction(() => document.getAnimations().every((a) => a.playState !== 'running'));
      await expectScreenPasses(masterPage, `Editor, "Criar mapa novo…" ${suffix}`);
    }

    await open(playerPage, `/campaigns/${campaignId}/maps/${world}`);
    await expectScreenPasses(playerPage, `Mapa, jogador ${suffix}`);
    await playerPage.getByRole('button', { name: 'Torre de Mirathel, Submapa' }).first().click();
    await expect(playerPage.getByRole('button', { name: 'Abrir Torre de Mirathel' })).toBeVisible();
    await expectScreenPasses(playerPage, `Mapa, jogador, com a ficha de um ponto ${suffix}`);

    await startSessionRPC(masterPage, campaignId);
    await setCurrentMapRPC(masterPage, campaignId, world);
    await openSessionPage(masterPage, campaignId, 'mapa');
    await showMapTool(masterPage, 'Pontos');
    await expect(masterPage.getByRole('heading', { name: 'Pontos do mapa' })).toBeVisible();
    await expectScreenPasses(masterPage, `Sessão com mapa, mestre ${suffix}`);
    // The map's tools, then "Grupo" and "Cena": every tab of the master's board is scanned.
    for (const tool of ['Pontos', 'Tokens', 'Armadilhas', 'Tesouro', 'Encontros'] as const) {
      await showMapTool(masterPage, tool);
      await expectScreenPasses(masterPage, `Mapa, ${tool}, mestre ${suffix}`);
    }
    await showMasterTab(masterPage, 'grupo');
    await expectScreenPasses(masterPage, `Grupo, mestre ${suffix}`);
    await openSessionPage(playerPage, campaignId);
    if (width < 768) {
      // A phone's map is one row: the name and "Ver mapa" (C5-01).
      await expect(playerPage.getByRole('link', { name: 'Ver mapa' })).toBeVisible();
      await expect(playerPage.getByRole('heading', { name: 'Mapa · Mirathel e arredores' })).toBeVisible();
    } else {
      await expect(playerPage.getByRole('img', { name: 'Prévia do mapa Mirathel e arredores' })).toBeVisible();
    }
    await expectScreenPasses(playerPage, `Sessão com mapa, jogador ${suffix}`);

    await showMasterTab(masterPage, 'cena');
    // The picker, then an image on show.
    await masterPage.getByRole('button', { name: 'Mostrar imagem' }).click();
    const dialog = masterPage.getByRole('dialog', { name: 'Mostrar uma imagem aos jogadores' });
    await dialog.getByRole('radio', { name: /Capitão Goblin/ }).click();
    await masterPage.waitForFunction(() => document.getAnimations().every((a) => a.playState !== 'running'));
    await expectScreenPasses(masterPage, `Mostrar imagem, seletor ${suffix}`);
    await dialog.getByRole('button', { name: 'Mostrar aos jogadores' }).click();
    await expect(masterPage.getByRole('button', { name: 'Parar de mostrar' })).toBeVisible();
    await expectScreenPasses(masterPage, `Sessão com imagem à mostra, mestre ${suffix}`);
    await expect(playerPage.getByRole('region', { name: 'O mestre está mostrando' })).toBeVisible();
    await playerPage.waitForFunction(() => document.getAnimations().every((a) => a.playState !== 'running'));
    await expectScreenPasses(playerPage, `Sessão com imagem à mostra, jogador ${suffix}`);

    // "Deixar com os jogadores" on, then the image left with the players.
    const keep = masterPage.getByRole('switch', { name: 'Deixar com os jogadores' });
    await keep.click();
    await expect(keep).toHaveAttribute('aria-checked', 'true');
    await expectScreenPasses(masterPage, `Sessão com "Deixar com os jogadores" ligado, mestre ${suffix}`);
    await masterPage.getByRole('button', { name: 'Parar de mostrar' }).click();
    await expect(masterPage.getByRole('button', { name: 'Tirar Capitão Goblin dos jogadores' })).toBeVisible();
    await expectScreenPasses(masterPage, `Sessão com uma imagem deixada, mestre ${suffix}`);
    const left = playerPage.getByRole('region', { name: 'Imagens que o mestre deixou' });
    await expect(left).toBeVisible();
    await playerPage.waitForFunction(() => document.getAnimations().every((a) => a.playState !== 'running'));
    await expectScreenPasses(playerPage, `Sessão com uma imagem deixada, jogador ${suffix}`);
    if (width < 768) {
      // A phone folds it to one row; opened, the thumbnails are buttons.
      await left.getByRole('button', { name: /^Imagens que o mestre deixou/ }).click();
      await expect(left.getByRole('button', { name: 'Ver Capitão Goblin em tela cheia' })).toBeVisible();
      await expectScreenPasses(playerPage, `Sessão com uma imagem deixada, a dobra aberta, jogador ${suffix}`);
    }
  } finally {
    await endOpenSessionRPC(masterPage, campaignId);
    await master.close();
    await player.close();
  }
}

test('as telas de mapa e da imagem mostrada passam no axe no tema claro, no desktop', { tag: ['@a11y', '@MR-008', '@MR-028'] }, async ({ browser }) => {
  await scanMapScreens(browser, 'light', 1280);
});

test('as telas de mapa e da imagem mostrada passam no axe no tema escuro, no celular', { tag: ['@a11y', '@MR-009', '@MR-028'] }, async ({ browser }) => {
  await scanMapScreens(browser, 'dark', 390);
});

/** Printing a map to scale (MR-033, E8-12): the map page's entry with and
 * without a grid, and the print view in its states: the defaults, a size and
 * a paper that need 3 sheets, one that needs 36 (the amber notice, the labels
 * shrunk), 136 (the labels gone), an invalid size, and a map without a grid.
 * On a phone the setup stacks above the preview. */
async function scanPrintScreens(browser: Browser, colorScheme: 'light' | 'dark', width: number): Promise<void> {
  test.setTimeout(180_000);
  const options = { colorScheme, viewport: { width, height: 900 } };
  const master = await browser.newContext({ ...options, storageState: authStatePath('Mestre Teste') });
  const player = await browser.newContext({ ...options, storageState: authStatePath('Jogador Teste') });
  const masterPage = await master.newPage();
  const playerPage = await player.newPage();
  const suffix = `(${colorScheme}, ${width}px)`;
  try {
    await masterPage.goto('/');
    const table = await tableForPrinting(masterPage, playerPage, `Acessibilidade impressão ${Date.now()}`);

    await open(masterPage, `/campaigns/${table.campaignId}/maps/${table.gridMapId}`);
    await expectScreenPasses(masterPage, `Mapa com grade, entrada de impressão ${suffix}`);
    await open(masterPage, `/campaigns/${table.campaignId}/maps/${table.plainMapId}`);
    await expect(masterPage.getByText('Defina a grade do mapa para imprimir em escala')).toBeVisible();
    await expectScreenPasses(masterPage, `Mapa sem grade, entrada de impressão ${suffix}`);

    await open(masterPage, printRoute(table.campaignId, table.gridMapId));
    await expect(masterPage.getByLabel('Tamanho do quadrado')).toHaveValue('2,54');
    await expectScreenPasses(masterPage, `Imprimir o mapa, A4 e 2,54 cm ${suffix}`);

    const square = masterPage.getByLabel('Tamanho do quadrado');
    await square.fill('2');
    await masterPage.getByRole('radio', { name: /A3/ }).check();
    await expect(masterPage.getByRole('button', { name: 'Voltar a 2,54 cm' })).toBeVisible();
    await expectScreenPasses(masterPage, `Imprimir o mapa, 2 cm em A3 ${suffix}`);

    await masterPage.getByRole('radio', { name: /A4/ }).check();
    await square.fill('5');
    await expect(masterPage.getByText('São 36 folhas.')).toBeVisible();
    await expectScreenPasses(masterPage, `Imprimir o mapa, 36 folhas e o aviso ${suffix}`);

    await square.fill('10');
    await expect(masterPage.getByText('São 136 folhas.')).toBeVisible();
    await expectScreenPasses(masterPage, `Imprimir o mapa, 136 folhas sem rótulos ${suffix}`);

    await square.fill('0,5');
    await expect(masterPage.getByRole('alert').filter({ hasText: 'Use um tamanho de 1 a 10 cm.' })).toBeVisible();
    await expectScreenPasses(masterPage, `Imprimir o mapa, tamanho inválido ${suffix}`);

    await open(masterPage, printRoute(table.campaignId, table.plainMapId));
    await expect(masterPage.getByText('Este mapa ainda não tem grade.')).toBeVisible();
    await expectScreenPasses(masterPage, `Imprimir o mapa, sem grade ${suffix}`);

    await open(playerPage, printRoute(table.campaignId, table.gridMapId));
    await expectScreenPasses(playerPage, `Imprimir o mapa, jogador ${suffix}`);
  } finally {
    await master.close();
    await player.close();
  }
}

test('a impressão do mapa passa no axe e nas conferências de layout no tema claro, no desktop', { tag: ['@a11y', '@MR-033'] }, async ({ browser }) => {
  await scanPrintScreens(browser, 'light', 1280);
});

test('a impressão do mapa passa no axe e nas conferências de layout no tema escuro, no celular', { tag: ['@a11y', '@MR-033'] }, async ({ browser }) => {
  await scanPrintScreens(browser, 'dark', 390);
});

test('a impressão do mapa passa no axe e nas conferências de layout no tema escuro, no desktop de 1024', { tag: ['@a11y', '@MR-033'] }, async ({ browser }) => {
  await scanPrintScreens(browser, 'dark', 1024);
});

test('a impressão do mapa passa no axe e nas conferências de layout no tema claro, no celular de 320', { tag: ['@a11y', '@MR-033'] }, async ({ browser }) => {
  await scanPrintScreens(browser, 'light', 320);
});

// MR-012, RN-10 (B2): the master's moving of tokens outside combat, in the "Tokens" tab under the map: the switch, "Pôr o grupo no mapa" with its
// dialog (a sheet on a phone), "Mover Pensantus" with the pad, the amber notice of a move that stopped before a marked square, the group.
async function scanTokenMoveScreens(browser: Browser, colorScheme: 'light' | 'dark', width: number): Promise<void> {
  const viewport = { width, height: width >= 768 ? 1000 : 844 };
  const master = await browser.newContext({ storageState: authStatePath('Mestre Teste'), colorScheme, viewport, ...featShotScale });
  const pensantus = await browser.newContext({ storageState: authStatePath('Jogador Teste'), colorScheme, viewport });
  const toren = await browser.newContext({ storageState: authStatePath('E-mail Não Verificado'), colorScheme, viewport });
  const [m, a, b] = await Promise.all([master.newPage(), pensantus.newPage(), toren.newPage()]);
  const where = `(${colorScheme}, ${width}px)`;
  let campaignId = '';
  try {
    await Promise.all([m.goto('/'), a.goto('/'), b.goto('/')]);
    const table = await tableForFog(m, a, b, `Acessibilidade mover ${Date.now()}`, { noFog: true, pensantusAt: { col: 2, row: 7 }, torenAt: { col: 3, row: 9 } });
    campaignId = table.campaignId;
    const marked = await callRPC(m, 'meurpg.maps.v1.MapService/PaintMapCells', { campaignId, mapId: table.mapId, layer: 'MAP_LAYER_NO_PASS', value: 1, squares: [{ col: 9, row: 7 }] });
    expect(marked.ok(), await marked.text()).toBeTruthy();
    await m.goto(sessionRoute(campaignId));
    await showMapTool(m, 'Tokens');
    await expect(m.getByRole('switch', { name: 'Os jogadores movem os próprios personagens' })).toBeVisible();
    await expectScreenPasses(m, `Tokens, nada escolhido ${where}`);

    await m.getByRole('checkbox', { name: 'Escolher Pensantus para mover' }).check();
    await expect(m.getByRole('heading', { name: 'Mover Pensantus' })).toBeVisible();
    await expectScreenPasses(m, `Mover Pensantus, sem destino ${where}`);
    await m.getByRole('button', { name: 'Ir para a direita' }).click();
    for (let i = 0; i < 9; i++) {
      await m.getByRole('button', { name: 'Mais um quadrado' }).click();
    }
    await expect(m.getByText('Pensantus vai 10 quadrados para a direita')).toBeVisible();
    await expectScreenPasses(m, `Mover Pensantus, com destino ${where}`);
    await m.getByRole('button', { name: 'Mover Pensantus', exact: true }).click();
    await expect(m.locator('.mr-notice').getByText('O movimento parou antes.', { exact: true })).toBeVisible();
    await expectScreenPasses(m, `Mover Pensantus, parou antes ${where}`);

    await m.getByRole('checkbox', { name: 'Escolher Toren para mover' }).check();
    await expect(m.getByRole('heading', { name: '2 selecionados' })).toBeVisible();
    await expectScreenPasses(m, `Dois selecionados ${where}`);

    await m.getByRole('button', { name: 'Pôr o grupo no mapa' }).click();
    const dialog = m.getByRole('dialog', { name: 'Pôr o grupo no mapa' });
    await expect(dialog).toBeVisible();
    await m.waitForFunction(() => document.getAnimations().every((x) => x.playState !== 'running'));
    await expectScreenPasses(m, `Pôr o grupo no mapa ${where}`);
  } finally {
    await endOpenSessionRPC(m, campaignId);
    await Promise.all([master.close(), pensantus.close(), toren.close()]);
  }
}

test('o mover de tokens passa no axe e nas conferências de layout no tema claro, no desktop', { tag: ['@a11y', '@MR-012', '@RN-10'] }, async ({ browser }) => {
  test.setTimeout(480_000);
  await scanTokenMoveScreens(browser, 'light', 1280);
});

test('o mover de tokens passa no axe e nas conferências de layout no tema escuro, no celular', { tag: ['@a11y', '@MR-012', '@RN-10'] }, async ({ browser }) => {
  test.setTimeout(480_000);
  await scanTokenMoveScreens(browser, 'dark', 390);
});

test('o mover de tokens passa no axe e nas conferências de layout no tema escuro, no tablet de 768', { tag: ['@a11y', '@MR-012', '@RN-10'] }, async ({ browser }) => {
  test.setTimeout(480_000);
  await scanTokenMoveScreens(browser, 'dark', 768);
});

test('o mover de tokens passa no axe e nas conferências de layout no tema claro, no celular de 320', { tag: ['@a11y', '@MR-012', '@RN-10'] }, async ({ browser }) => {
  test.setTimeout(480_000);
  await scanTokenMoveScreens(browser, 'light', 320);
});

// MR-012, RN-10 (B2, C9-01 to C9-03): the player's side of moving tokens outside combat, under the map of the scene's card: the line
// "O mestre move os tokens agora.", the notice when the master frees it, "Mover Pensantus" and its panel (on a phone, a view with the map), the amber notice of a
// move that stopped before a marked square, and the notice when the master locks it again.
async function scanPlayerMoveScreens(browser: Browser, colorScheme: 'light' | 'dark', width: number): Promise<void> {
  const viewport = { width, height: width >= 768 ? 1000 : 844 };
  const master = await browser.newContext({ storageState: authStatePath('Mestre Teste'), colorScheme, viewport, ...featShotScale });
  const player = await browser.newContext({ storageState: authStatePath('Jogador Teste'), colorScheme, viewport });
  const m = await master.newPage();
  const p = await player.newPage();
  const where = `(${colorScheme}, ${width}px)`;
  let campaignId = '';
  try {
    await Promise.all([m.goto('/'), p.goto('/')]);
    const table = await tableForScenes(m, p, `Acessibilidade jogador move ${Date.now()}`);
    campaignId = table.campaignId;
    await setGridRPC(m, campaignId, table.mapId, 24);
    const marked = await callRPC(m, 'meurpg.maps.v1.MapService/PaintMapCells', { campaignId, mapId: table.mapId, layer: 'MAP_LAYER_NO_PASS', value: 1, squares: [{ col: 8, row: 11 }] });
    expect(marked.ok(), await marked.text()).toBeTruthy();
    await openSceneRPC(m, campaignId, table.cartId);
    const switchTo = async (enabled: boolean) => {
      const res = await callRPC(m, 'meurpg.maps.v1.MapService/SetMapPlayersMove', { campaignId, mapId: table.mapId, enabled });
      expect(res.ok(), await res.text()).toBeTruthy();
    };
    await p.goto(`/campaigns/${campaignId}/session`);
    if (width < 768) {
      await p.getByRole('tab', { name: /^Mapa/ }).click();
    }
    await expect(p.getByText('O mestre move os tokens agora.')).toBeVisible();
    await expectScreenPasses(p, `Jogador, o mestre move os tokens ${where}`);

    await switchTo(true);
    await expect(p.getByText('O mestre liberou: agora você move Pensantus.').first()).toBeVisible();
    await expectScreenPasses(p, `Jogador, o mestre liberou ${where}`);
    await p.getByRole('button', { name: 'Mover Pensantus', exact: true }).click();
    // On a phone it is a view with the map, whose arrows take one square at a time; from 768 px the card's panel.
    const right = rightwards(p, 'player');
    await expect(right.first).toBeVisible();
    await p.waitForFunction(() => document.getAnimations().every((x) => x.playState !== 'running'));
    await expectScreenPasses(p, `Jogador, Mover Pensantus, sem plano ${where}`);
    await right.press(10);
    await expectScreenPasses(p, `Jogador, Mover Pensantus, com plano ${where}`);
    await p.getByRole('button', { name: 'Mover Pensantus', exact: true }).click();
    await expect(p.locator('.mr-notice').getByText('O movimento parou antes.', { exact: true })).toBeVisible();
    await expectScreenPasses(p, `Jogador, o movimento parou antes ${where}`);

    await switchTo(false);
    await expect(p.getByText('O mestre voltou a mover os tokens.').first()).toBeVisible();
    await expectScreenPasses(p, `Jogador, o mestre voltou a mover os tokens ${where}`);
  } finally {
    await endOpenSessionRPC(m, campaignId);
    await master.close();
    await player.close();
  }
}

test('o lado do jogador do mover de tokens passa no axe e nas conferências de layout no tema claro, no desktop', { tag: ['@a11y', '@MR-012', '@RN-10'] }, async ({ browser }) => {
  test.setTimeout(480_000);
  await scanPlayerMoveScreens(browser, 'light', 1280);
});

test('o lado do jogador do mover de tokens passa no axe e nas conferências de layout no tema escuro, no celular', { tag: ['@a11y', '@MR-012', '@RN-10'] }, async ({ browser }) => {
  test.setTimeout(480_000);
  await scanPlayerMoveScreens(browser, 'dark', 390);
});

/**
 * The area spell the table asks about (PM-02c 9 and 9c, PM-02b 5): the master's question with the area of the last spell
 * over his map and its legend, the question when no hidden creature was in the area ("Sem escondidas"), the line "Combate
 * atualizado agora." after a reload, and the picker's zoom on a map of 40 columns. The desktop scan hides a goblin in the
 * area; the phone scan has none in it. The table asks (`Perguntar a cada vez`), so the cast holds the turn either way.
 */
async function scanHiddenAreaScreens(browser: Browser, colorScheme: 'light' | 'dark', width: number, hiddenInArea: boolean): Promise<void> {
  const viewport = { width, height: 900 };
  const master = await browser.newContext({ storageState: authStatePath('Mestre Teste'), colorScheme, viewport, ...featShotScale });
  const player = await browser.newContext({ storageState: authStatePath('Jogador Teste'), colorScheme, viewport });
  const m = await master.newPage();
  const p = await player.newPage();
  const where = `(${colorScheme}, ${width}px)`;
  let campaignId = '';
  try {
    await m.goto('/');
    await p.goto('/');
    const table = await tableForCombat(m, p, `Acessibilidade escondidas ${Date.now()}`, true, true);
    campaignId = table.campaignId;
    await setTableRulesRPC(m, campaignId, { hiddenAreaHits: 'HIDDEN_AREA_HIT_RULE_ASK' });
    if (!hiddenInArea) {
      await setGridRPC(m, campaignId, table.mapId, 40);
    }
    // Sono's area is 4 squares around the point: Goblin 2 is in it, or far from it.
    const at: Record<string, [number, number]> = { 'Capitão Goblin': [9, 10], 'Goblin 1': [9, 9], 'Goblin 2': hiddenInArea ? [10, 9] : [20, 3] };
    await beginAttackCombatRPC(m, table, { Pensantus: 20, 'Capitão Goblin': 15, 'Goblin 1': 5, 'Goblin 2': 4 }, at, ['Goblin 2']);
    await openSessionPage(m, campaignId);
    await openSessionPage(p, campaignId);

    await openActionTab(p, 'Magias');
    await p.getByRole('button', { name: 'Conjurar Sono' }).click();
    const sheet = p.getByRole('dialog', { name: 'Conjurar Sono' });
    const map = sheet.getByRole('application', { name: 'Mapa: escolha o ponto da Sono' });
    await expect(map).toBeFocused();
    if (!hiddenInArea) {
      await expect(sheet.getByRole('group', { name: 'Zoom do mapa' })).toBeVisible();
      await sheet.getByRole('button', { name: 'Aproximar o mapa' }).click();
      await expectScreenPasses(p, `Conjurar Sono, o mapa de 40 colunas aproximado ${where}`);
      await sheet.getByRole('button', { name: 'Afastar o mapa' }).click();
    }
    await map.press('c');
    await sheet.getByRole('listbox', { name: 'Centrar em…' }).getByRole('option', { name: /Goblin 1/ }).click();
    // The focus comes back to the map once the picked point is drawn: only then does Enter confirm it.
    await expect(map).toBeFocused();
    await map.press('Enter');
    await expect(sheet.getByRole('heading', { name: 'Quem está na área' })).toBeFocused();
    await sheet.getByRole('button', { name: 'Digitar o resultado' }).click();
    await p.getByLabel(/Role 5d8/).fill('20');
    await p.getByRole('button', { name: 'Confirmar 20' }).click();
    await p.getByRole('button', { name: 'Voltar à sua vez' }).click();
    await expect(p.getByText('Esperando o mestre').first()).toBeVisible();
    await expectScreenPasses(p, `Esperando o mestre, a vez parada ${where}`);

    const card = m.getByRole('group', { name: hiddenInArea ? /atingiu 1 criatura escondida/ : /nenhuma criatura escondida na área/ });
    await expect(card).toBeVisible({ timeout: 20_000 });
    // On a phone the map is its own tab: the area is drawn there, the question waits in "Turno".
    await openMap(m);
    await expect(m.locator('app-area-overlay')).toBeVisible();
    await openTurn(m);
    await expectScreenPasses(m, `A pergunta ao mestre, com a área da última magia ${where}`);
    await m.reload();
    await expect(m.getByRole('status').filter({ hasText: 'Combate atualizado agora.' })).toBeVisible();
    await expect(card).toBeVisible();
    await expectScreenPasses(m, `A pergunta depois de recarregar ${where}`);
    await m.getByRole('button', { name: hiddenInArea ? 'Revelar' : 'Sem escondidas', exact: true }).click();
    await expect(card).toHaveCount(0);
    await expectScreenPasses(p, `A vez volta ao jogador ${where}`);
  } finally {
    if (campaignId) {
      await endOpenSessionRPC(m, campaignId);
    }
    await master.close();
    await player.close();
  }
}

test('a pergunta das escondidas e a área da última magia passam no axe e nas conferências de layout no tema claro, no desktop', { tag: ['@a11y', '@MR-014', '@RN-10'] }, async ({ browser }) => {
  test.setTimeout(420_000);
  await scanHiddenAreaScreens(browser, 'light', 1280, true);
});

test('a pergunta sem escondidas e o zoom do mapa grande passam no axe e nas conferências de layout no tema escuro, no celular', { tag: ['@a11y', '@MR-014', '@RN-10'] }, async ({ browser }) => {
  test.setTimeout(420_000);
  await scanHiddenAreaScreens(browser, 'dark', 390, false);
});

// The fog of war (Etapa 9, MR-036, E9-03 and E9-04): the player's map with its legend and caption, the tiles on their way,
// what was seen before, the character who is not on the map, the carried light (the row, the sheet, the toast), the
// master's "Ver como" and "Luz dos personagens", and the familiar's eyes (the band, in and out of a combat).
async function scanFogScreens(browser: Browser, colorScheme: 'light' | 'dark', width: number): Promise<void> {
  const viewport = { width, height: width < 700 ? 800 : 900 };
  const contexts = await Promise.all(
    (['Mestre Teste', 'Jogador Teste', 'E-mail Não Verificado'] as const).map((user) =>
      browser.newContext({ storageState: authStatePath(user), colorScheme, viewport }),
    ),
  );
  const [m, p, t] = await Promise.all(contexts.map((c) => c.newPage()));
  const where = `(${colorScheme}, ${width}px)`;
  let campaignId = '';
  const loaded = async (page: Page) => {
    await expect(page.locator('app-fog-base')).toBeVisible();
    await expect(page.getByTestId('fog-loading')).toHaveCount(0);
  };
  try {
    await Promise.all([m.goto('/'), p.goto('/'), t.goto('/')]);
    const table = await tableForFog(m, p, t, `Acessibilidade névoa ${Date.now()}`, { familiar: { col: 15, row: 8 }, torenOffMap: true });
    campaignId = table.campaignId;

    // The player: the map, the legend, the caption, the row of the light; the party's chips on a phone.
    // (On a phone the session page has the map as one row: the whole map, with the fog and its legend, is the page "Ver mapa" opens.)
    await openPlayerMap(p, sessionRoute(campaignId));
    await loaded(p);
    await expectScreenPasses(p, `A névoa, a vista do jogador ${where}`);

    // The tiles on their way: still stripes with the dashed border, and the notice.
    await p.route('**/tiles/**', async (route) => {
      await new Promise((r) => setTimeout(r, 4000));
      await route.continue().catch(() => undefined);
    });
    await p.reload();
    await expect(p.getByTestId('fog-loading')).toBeVisible();
    await expectScreenPasses(p, `A névoa, carregando o mapa ${where}`);
    await p.unrouteAll({ behavior: 'ignoreErrors' });
    await loaded(p);

    // What was seen stays, darkened.
    await moveTo(m, table, table.pensantusId, 10, 13);
    await expect(p.locator('.mr-legend').getByText('Já visto', { exact: true })).toBeVisible();
    await expectScreenPasses(p, `A névoa, o que já foi visto ${where}`);

    // A character who is not on the map (Toren): the fixed notice with its icon.
    await openPlayerMap(t, sessionRoute(campaignId));
    await expect(t.getByTestId('fog-off-map')).toBeVisible();
    await expectScreenPasses(t, `A névoa, o personagem fora do mapa ${where}`);

    // The carried light: the row on the session page (the map's row on a phone), the sheet, then the toast.
    await p.goto(sessionRoute(campaignId));
    await expect(p.getByRole('button', { name: /Luz que você carrega/ })).toBeVisible();
    await expectScreenPasses(p, `A névoa, a linha da luz na sessão ${where}`);
    await p.getByRole('button', { name: /Luz que você carrega/ }).click();
    const sheet = p.getByRole('dialog', { name: 'Luz que você carrega' });
    await expect(sheet).toBeVisible();
    await expectScreenPasses(p, `Luz que você carrega, a folha ${where}`);
    await sheet.getByText('Tocha', { exact: true }).click();
    await expect(sheet.getByRole('radio', { name: /Tocha/ })).toBeChecked();
    await sheet.getByRole('button', { name: 'Pronto' }).click();
    await expect(p.getByRole('status').filter({ hasText: 'Você acendeu a tocha' })).toBeVisible();
    await expectScreenPasses(p, `Luz que você carrega, a tocha acesa ${where}`);

    // The master: "Ver como" and "Luz dos personagens", then the map as Pensantus sees it.
    await m.goto(sessionRoute(campaignId));
    await showMapTool(m, 'Névoa e luz');
    const list = m.getByRole('radiogroup', { name: 'Ver como' });
    await expect(list.getByRole('radio', { name: /Pensantus/ })).toContainText(/\d+\s+quadrados vistos/);
    await expectScreenPasses(m, `Ver como, a lista e a luz dos personagens ${where}`);
    // Nothing sticks out of the page, whatever its width (the "Ver como" and light cards at 320 px did).
    expect(await m.evaluate(() => document.documentElement.scrollWidth - window.innerWidth), `rolagem lateral do mestre ${where}`).toBeLessThanOrEqual(0);
    expect(await p.evaluate(() => document.documentElement.scrollWidth - window.innerWidth), `rolagem lateral do jogador ${where}`).toBeLessThanOrEqual(0);
    await list.getByRole('radio', { name: /Pensantus/ }).click();
    await expect(m.getByText('Você está vendo o mapa como Pensantus.', { exact: false })).toBeVisible();
    await loaded(m);
    await expectScreenPasses(m, `Ver como, o mapa de Pensantus ${where}`);

    // The familiar's eyes, out of a combat: the row under the legend, the question, then the band with the one filled button.
    const familiar = p.getByRole('region', { name: 'Seu familiar Nanquim' });
    await expect(familiar).toBeVisible();
    await expectScreenPasses(p, `Pelos olhos do Nanquim, a linha do familiar ${where}`);
    await familiar.getByRole('button', { name: 'Ver pelos olhos' }).click();
    const question = p.getByRole('dialog', { name: 'Ver pelos olhos do Nanquim?' });
    await expect(question).toBeVisible();
    await expectScreenPasses(p, `Pelos olhos do Nanquim, a pergunta ${where}`);
    await question.getByRole('button', { name: 'Ver pelos olhos' }).click();
    await expect(p.getByTestId('familiar-band')).toBeVisible();
    await expectScreenPasses(p, `Pelos olhos do Nanquim, a faixa ${where}`);
    await p.getByRole('button', { name: 'Voltar aos seus olhos' }).click();
    await expect(p.getByTestId('familiar-band')).toHaveCount(0);
  } finally {
    if (campaignId) {
      await endOpenSessionRPC(m, campaignId);
    }
    await Promise.all(contexts.map((c) => c.close()));
  }
}

test('a névoa de guerra passa no axe e nas conferências de layout no tema claro, no desktop', { tag: ['@a11y', '@MR-036'] }, async ({ browser }) => {
  test.setTimeout(300_000);
  await scanFogScreens(browser, 'light', 1280);
});

test('a névoa de guerra passa no axe e nas conferências de layout no tema escuro, no celular', { tag: ['@a11y', '@MR-036'] }, async ({ browser }) => {
  test.setTimeout(300_000);
  await scanFogScreens(browser, 'dark', 390);
});

test('a névoa de guerra passa no axe e nas conferências de layout no tema escuro, no desktop de 1024', { tag: ['@a11y', '@MR-036'] }, async ({ browser }) => {
  test.setTimeout(300_000);
  await scanFogScreens(browser, 'dark', 1024);
});

test('a névoa de guerra passa no axe e nas conferências de layout no tema claro, no celular de 320', { tag: ['@a11y', '@MR-036'] }, async ({ browser }) => {
  test.setTimeout(300_000);
  await scanFogScreens(browser, 'light', 320);
});


// The fog in a combat (Etapa 9, MR-036): the combat's map with the same fog and legend, the action "Ver pelos olhos do Nanquim", the band
// "Até o começo da sua próxima vez" with the "Cego" line, and the master's "Ver como" and "Luz dos personagens" under the combat.
async function scanFogCombatScreens(browser: Browser, colorScheme: 'light' | 'dark', width: number): Promise<void> {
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
    const table = await tableForFog(m, p, t, `Acessibilidade névoa no combate ${Date.now()}`, { familiar: { col: 15, row: 8 } });
    campaignId = table.campaignId;
    await beginFogCombat(m, table);

    await p.goto(sessionRoute(campaignId));
    await expect(p.getByRole('heading', { name: /Sua vez, Pensantus/ })).toBeVisible();
    await expect(p.locator('app-fog-base')).toBeVisible();
    await expect(p.getByTestId('fog-loading')).toHaveCount(0);
    await expectScreenPasses(p, `Combate na névoa, o mapa e a luz ${where}`);

    await openActionTab(p, 'Outras');
    const action = p.locator('app-action-row', { hasText: 'Ver pelos olhos do Nanquim' });
    await expect(action).toBeVisible();
    await expectScreenPasses(p, `Combate na névoa, a ação "Ver pelos olhos do Nanquim" ${where}`);
    await action.getByRole('button', { name: 'Ver pelos olhos do Nanquim' }).click();
    const question = p.getByRole('dialog', { name: 'Ver pelos olhos do Nanquim?' });
    await expect(question).toBeVisible();
    await expectScreenPasses(p, `Combate na névoa, a pergunta com o custo da ação ${where}`);
    await question.getByRole('button', { name: 'Ver pelos olhos' }).click();
    await expect(p.getByTestId('familiar-band')).toBeVisible();
    await expect(p.getByTestId('familiar-blind')).toBeVisible();
    await expectScreenPasses(p, `Combate na névoa, a faixa e a linha "Cego" ${where}`);

    await m.goto(sessionRoute(campaignId));
    // In the combat the fog tools are a row of "Mais do combate".
    await openCombatPanel(m, 'Névoa e luz');
    await expect(m.getByRole('radiogroup', { name: 'Ver como' })).toBeVisible();
    await m.getByRole('radio', { name: /Toren/ }).click();
    await expect(m.locator('app-view-as-map')).toBeVisible();
    await expect(m.getByTestId('fog-loading')).toHaveCount(0);
    await expectScreenPasses(m, `Combate na névoa, o mestre vendo como Toren ${where}`);
  } finally {
    if (campaignId) {
      await endOpenSessionRPC(m, campaignId);
    }
    await Promise.all(contexts.map((c) => c.close()));
  }
}

test('a névoa no combate passa no axe e nas conferências de layout no tema claro, no desktop', { tag: ['@a11y', '@MR-036'] }, async ({ browser }) => {
  test.setTimeout(300_000);
  await scanFogCombatScreens(browser, 'light', 1280);
});

test('a névoa no combate passa no axe e nas conferências de layout no tema escuro, no celular', { tag: ['@a11y', '@MR-036'] }, async ({ browser }) => {
  test.setTimeout(300_000);
  await scanFogCombatScreens(browser, 'dark', 390);
});

// Traps and treasure in the session (slice 9.14, MR-035, MR-041, E9-08, E9-09): the master's cards and
// their dialogs, the damage that waits, the player's search sheet in each step, the toast and the treasure's
// sheet. Every state goes through axe and the alignment checks.
async function scanTrapScreens(browser: Browser, colorScheme: 'light' | 'dark', width: number): Promise<void> {
  const viewport = { width, height: width >= 768 ? 900 : width <= 320 ? 568 : 844 };
  const master = await browser.newContext({ storageState: authStatePath('Mestre Teste'), colorScheme, viewport, ...featShotScale });
  const player = await browser.newContext({ storageState: authStatePath('Jogador Teste'), colorScheme, viewport });
  const m = await master.newPage();
  const p = await player.newPage();
  const where = `(${colorScheme}, ${width}px)`;
  let campaignId = '';
  try {
    await m.goto('/');
    await p.goto('/');
    const table = await tableForCombat(m, p, `Acessibilidade armadilhas ${Date.now()}`, true, true);
    campaignId = table.campaignId;
    await trapRPC(m, table, 'Fosso escondido', 6, 7, { noticeDc: 30, damage: '60' });
    await trapRPC(m, table, 'Agulha envenenada', 15, 10, { manual: true, noticeDc: 0, findDc: 20 });
    await trapRPC(m, table, 'Fosso fundo', 8, 7, { noticeDc: 30, damage: '60' });
    await treasureRPC(m, table, 'Baú de moedas', 12, 7);
    await openSessionPage(m, campaignId);
    await openSessionPage(p, campaignId);

    // The master's cards, the reveal and the fire dialogs (the "Armadilhas" tool under the map).
    await showMapTool(m, 'Armadilhas');
    const panel = m.getByRole('region', { name: 'Armadilhas do mapa' });
    const card = panel.getByRole('article', { name: 'Fosso escondido' });
    await expect(card).toContainText('Quem notaria');
    await expectScreenPasses(m, `Armadilhas do mapa, o cartão aberto ${where}`);
    await card.getByRole('button', { name: 'Revelar para…' }).click();
    await expect(m.getByRole('dialog', { name: 'Revelar armadilha' })).toBeVisible();
    await expectScreenPasses(m, `Revelar armadilha ${where}`);
    await m.getByRole('dialog', { name: 'Revelar armadilha' }).getByRole('button', { name: 'Cancelar' }).click();
    await card.getByRole('button', { name: 'Disparar…' }).click();
    await expect(m.getByRole('dialog', { name: /Disparar/ })).toBeVisible();
    await expectScreenPasses(m, `Disparar a armadilha ${where}`);
    await m.getByRole('dialog', { name: /Disparar/ }).getByRole('button', { name: 'Disparar para quem está na área' }).click();
    await expect(card).toContainText('Disparada');
    await expectScreenPasses(m, `Armadilha disparada e o registro ${where}`);

    // The treasure: hidden, the form in place, found, the question in place (the "Tesouro" tool).
    await showMapTool(m, 'Tesouro');
    const chest = m.getByRole('region', { name: 'Tesouros do mapa' }).getByRole('article', { name: 'Baú de moedas' });
    await expectScreenPasses(m, `Tesouros do mapa, escondido ${where}`);
    await chest.getByRole('button', { name: 'Marcar como encontrado: Baú de moedas' }).click();
    await expectScreenPasses(m, `Marcar como encontrado no lugar ${where}`);
    await chest.locator('label', { hasText: 'Pensantus' }).click();
    await chest.getByRole('button', { name: 'Marcar como encontrado' }).click();
    await expect(chest).toContainText('Encontrado por Pensantus');
    // The toast goes away on its own: scan the player's screen before the master's.
    await expect(p.getByRole('status').filter({ hasText: 'Pensantus encontrou: Baú de moedas' })).toBeVisible();
    await expectScreenPasses(p, `Aviso do tesouro achado, jogador ${where}`);
    await expectScreenPasses(m, `Tesouro achado ${where}`);
    await chest.getByRole('button', { name: 'Desmarcar' }).click();
    await expectScreenPasses(m, `Desmarcar no lugar ${where}`);
    await chest.getByRole('alertdialog').getByRole('button', { name: 'Voltar' }).click();

    // The player: the toast, the row and sheet of the treasure, and the search in each step.
    await p.getByRole('button', { name: /^Baú de moedas\s+Tesouro/ }).click();
    await expect(p.getByRole('dialog', { name: 'Baú de moedas' })).toBeVisible();
    await expectScreenPasses(p, `Folha do tesouro, jogador ${where}`);
    await p.getByRole('dialog', { name: 'Baú de moedas' }).getByRole('button', { name: 'Fechar', exact: true }).last().click();
    await p.getByRole('button', { name: 'Procurar armadilhas' }).click();
    const sheet = p.getByRole('dialog', { name: 'Procurar armadilhas' });
    await expectScreenPasses(p, `Procurar armadilhas, como ${where}`);
    await sheet.getByRole('button', { name: 'Digitar o resultado' }).click();
    await sheet.getByLabel(/Role 1d20 para/).fill('2');
    await expectScreenPasses(p, `Procurar armadilhas, o dado ${where}`);
    await sheet.getByRole('button', { name: /Confirmar 2/ }).click();
    await expect(sheet).toContainText(/Você (achou|não encontrou)/);
    await expectScreenPasses(p, `Procurar armadilhas, o resultado ${where}`);
    await sheet.getByRole('button', { name: 'Fechar', exact: true }).last().click();

    // "Outra perícia…": the list of the other skills, then one picked.
    await p.getByRole('button', { name: 'Procurar armadilhas' }).click();
    await sheet.locator('label', { hasText: 'Outra perícia…' }).click();
    await expect(sheet.getByRole('listbox', { name: 'Perícia' })).toBeVisible();
    await expectScreenPasses(p, `Procurar armadilhas, Outra perícia ${where}`);
    await sheet.getByRole('listbox', { name: 'Perícia' }).getByRole('option', { name: /^Arcanismo/ }).click();
    await expect(sheet.getByText('Escolha uma perícia')).toHaveCount(0);
    await expectScreenPasses(p, `Procurar armadilhas, a perícia escolhida ${where}`);
    await p.keyboard.press('Escape');
    await expect(sheet).toBeHidden();

    // In a combat: the damage that waits for the master, and the player's note.
    await pensantusFirst(m, table);
    await openSessionPage(m, campaignId);
    await movePensantus(p, table, 9, 7);
    await expect(m.getByRole('status').filter({ hasText: /Morte instantânea:/ }).first()).toBeVisible();
    await expectScreenPasses(m, `Combate com o dano de armadilha esperando, com a marca de morte instantânea ${where}`);
    await expectScreenPasses(p, `Combate, a nota da queda, jogador ${where}`);
  } finally {
    if (campaignId) {
      await endOpenSessionRPC(m, campaignId);
    }
    await master.close();
    await player.close();
  }
}

test('as armadilhas e os tesouros na sessão passam no axe e nas conferências de layout no tema claro, no desktop', { tag: ['@a11y', '@MR-035', '@MR-041'] }, async ({ browser }) => {
  test.setTimeout(420_000);
  await scanTrapScreens(browser, 'light', 1280);
});

test('as armadilhas e os tesouros na sessão passam no axe e nas conferências de layout no tema escuro, no celular', { tag: ['@a11y', '@MR-035', '@MR-041'] }, async ({ browser }) => {
  test.setTimeout(420_000);
  await scanTrapScreens(browser, 'dark', 390);
});

test('as armadilhas e os tesouros na sessão passam no axe e nas conferências de layout no tema escuro, no desktop de 1024', { tag: ['@a11y', '@MR-035', '@MR-041'] }, async ({ browser }) => {
  test.setTimeout(420_000);
  await scanTrapScreens(browser, 'dark', 1024);
});

test('as armadilhas e os tesouros na sessão passam no axe e nas conferências de layout no tema claro, no celular de 320', { tag: ['@a11y', '@MR-035', '@MR-041'] }, async ({ browser }) => {
  test.setTimeout(420_000);
  await scanTrapScreens(browser, 'light', 320);
});

// A form of the point's panel half filled: the question in place, and "Sair sem salvar?" with the screen turned to a phone's.
async function scanHalfFilledForm(m: Page, table: { campaignId: string; mapId: string }, viewport: { width: number; height: number }, where: string): Promise<void> {
  await createPointRPC(m, table.campaignId, table.mapId, { kind: 'SCENE', name: 'Salão do eco', xBp: 2000, yBp: 2000 });
  const arca = await callRPC(m, 'meurpg.maps.v1.MapService/CreateMapPoint', { campaignId: table.campaignId, mapId: table.mapId, kind: 'MAP_POINT_KIND_TREASURE', name: 'Arca velha', xBp: 8000, yBp: 8000, treasureValuePo: 80 });
  expect(arca.ok()).toBeTruthy();
  await m.goto(editorRoute(table.campaignId, table.mapId));
  await m.getByRole('region', { name: 'Pontos do mapa' }).getByRole('button', { name: /Salão do eco/ }).click();
  await m.getByRole('button', { name: 'Adicionar pista' }).click();
  await m.locator('app-clue-form textarea').fill('Uma moeda de prata');
  await m.getByRole('radio', { name: 'Pintar' }).click();
  await expect(m.getByRole('heading', { name: 'Descartar o que você escreveu?' })).toBeFocused();
  await expectScreenPasses(m, `Descartar o que você escreveu? ${where}`);
  await m.getByRole('button', { name: 'Continuar editando' }).click();
  await m.getByRole('link', { name: 'Voltar para a campanha' }).click();
  const ask = m.getByRole('dialog', { name: 'Sair sem salvar?' });
  await expect(ask).toBeVisible();
  await m.setViewportSize({ width: 390, height: 844 });
  await expect(ask).toBeVisible();
  await expectScreenPasses(m, `Sair sem salvar?, a tela virada para o celular ${where}`);
  await ask.getByRole('button', { name: 'Continuar editando' }).click();
  await expect(m.getByText('Pintar só no computador')).toBeVisible();
  await expectScreenPasses(m, `Mapa no celular, com o editor guardado ${where}`);
  // Another treasure's "Marcar como encontrado" with people chosen asks in the list.
  await m.getByRole('button', { name: 'Marcar como encontrado: Baú de moedas' }).click();
  await m.getByRole('group', { name: /Quem encontrou/ }).locator('label', { hasText: 'Pensantus' }).click();
  await m.getByRole('button', { name: 'Marcar como encontrado: Arca velha' }).click();
  await expect(m.getByRole('heading', { name: 'Descartar o que você escreveu?' })).toBeFocused();
  await expectScreenPasses(m, `Descartar o que você escreveu?, na lista de pontos ${where}`);
  await m.getByRole('button', { name: 'Descartar mudanças' }).click();
  await m.getByRole('group', { name: /Quem encontrou Arca velha/ }).getByRole('button', { name: 'Voltar' }).click();
  await m.setViewportSize(viewport);
  await expect(m.locator('app-clue-form textarea')).toHaveValue('Uma moeda de prata');
}

// The map editor (slice 9.12, MR-034, MR-035, MR-036, MR-041, E9-01 and E9-02): painting with each tool, the in-place questions, the
// fog's settings, the Luz, Armadilha and Tesouro panels in each state, the map with no grid, with a combat on it, "Ver como", and,
// on a phone, the manage view with its fixed notice. Every state goes through axe and the alignment checks.
async function scanMapEditorScreens(browser: Browser, colorScheme: 'light' | 'dark', width: number): Promise<void> {
  const viewport = { width, height: width >= 768 ? 900 : width <= 320 ? 568 : 844 };
  const master = await browser.newContext({ storageState: authStatePath('Mestre Teste'), colorScheme, viewport, ...featShotScale });
  const pensantus = await newSignedInContext(browser, 'Jogador Teste');
  const toren = await newSignedInContext(browser, 'E-mail Não Verificado');
  const [m, ap, bp] = [await master.newPage(), await pensantus.newPage(), await toren.newPage()];
  const where = `(${colorScheme}, ${width}px)`;
  const phone = width < 768;
  let campaignId = '';
  try {
    await Promise.all([m.goto('/'), ap.goto('/'), bp.goto('/')]);
    const table = await tableForFog(m, ap, bp, `Acessibilidade editor ${Date.now()}`, {});
    campaignId = table.campaignId;
    await cavePoints(m, table);
    const image = await uploadImageRPC(m, campaignId, 'Sem grade', await canvasPng(m, 960, 640, 'Sem grade'));
    const noGrid = await createMapRPC(m, campaignId, 'Mapa sem grade', image);
    const map = { columns: 24, rows: 16 };
    const route = editorRoute(campaignId, table.mapId);
    // Back to the list with nothing chosen: the editor asks before it leaves a point with unsaved changes, so these scans start again.
    const reopen = async () => {
      await m.goto(route);
      await expect(m.getByRole('radio', { name: 'Pontos' })).toBeVisible();
    };
    const list = m.getByRole('region', { name: 'Pontos do mapa' });
    const tools = m.getByRole('group', { name: 'Ferramenta de pintura' });

    if (phone) {
      await m.goto(editorRoute(campaignId, table.mapId));
      await expect(m.getByText('Pintar só no computador')).toBeVisible();
      await expectLoaded(m);
      await expectScreenPasses(m, `Mapa no celular, sem pintura ${where}`);
      // Camadas, read-only, with the surface the master painted on a computer (#589).
      const surface = await callRPC(m, 'meurpg.maps.v1.MapService/PaintMapCells', { campaignId, mapId: table.mapId, layer: 'MAP_LAYER_SURFACE', value: 1, squares: [{ col: 6, row: 9 }, { col: 7, row: 9 }] });
      expect(surface.ok(), await surface.text()).toBeTruthy();
      await m.goto(editorRoute(campaignId, table.mapId));
      await expect(m.getByRole('heading', { name: 'Camadas' })).toBeVisible();
      await expect(m.locator('app-map-layers-list')).toContainText('2 quadrados de água · custam o dobro');
      await expectLoaded(m);
      await expectScreenPasses(m, `Mapa no celular, Camadas com a superfície ${where}`);
      await shootFeat(m, '589-phone-camadas', width, colorScheme, true);
      await m.getByRole('button', { name: 'Esquecer o que foi visto' }).click();
      await expect(m.getByRole('heading', { name: 'Esquecer o que foi visto?' })).toBeVisible();
      await expectScreenPasses(m, `Esquecer o que foi visto, no celular ${where}`);
      await m.goto(editorRoute(campaignId, noGrid));
      await expect(m.getByText('Pintar só no computador')).toBeVisible();
      await expectLoaded(m);
      await expectScreenPasses(m, `Mapa sem grade no celular ${where}`);
      // The question about the name typed on the phone stays when the screen is turned to a computer's.
      await m.getByRole('button', { name: 'Renomear' }).click();
      await m.getByRole('textbox', { name: 'Nome do mapa' }).fill('Mapa sem grade, o porão');
      await m.getByRole('link', { name: 'Voltar para a campanha' }).click();
      const ask = m.getByRole('dialog', { name: 'Sair sem salvar?' });
      await expect(ask).toBeVisible();
      await expectScreenPasses(m, `Sair sem salvar?, o nome do mapa no celular ${where}`);
      await m.setViewportSize({ width: 1024, height: 900 });
      await expect(ask).toBeVisible();
      await expectScreenPasses(m, `Sair sem salvar?, a tela virada para o computador ${where}`);
      await ask.getByRole('button', { name: 'Continuar editando' }).click();
      await m.setViewportSize(viewport);
      return;
    }

    // Pontos: the list, and each kind's panel.
    await m.goto(editorRoute(campaignId, table.mapId));
    await expect(m.getByRole('radio', { name: 'Pontos' })).toBeVisible();
    await expectLoaded(m);
    await expectScreenPasses(m, `Editor, Pontos, a lista ${where}`);
    await list.getByRole('button', { name: /Fosso escondido/ }).click();
    await expect(m.getByRole('heading', { name: 'Predefinições do SRD' })).toBeVisible();
    await expect(m.getByText('Percepção passiva contra a CD 15')).toBeVisible();
    await expectScreenPasses(m, `Armadilha, o formulário e Quem notaria ${where}`);
    await m.getByRole('button', { name: 'Acrescentar perícia' }).click();
    await expect(m.getByRole('listbox', { name: 'Também acham com' })).toBeVisible();
    await expectScreenPasses(m, `Armadilha, Também acham com, a lista ${where}`);
    await m.getByRole('listbox', { name: 'Também acham com' }).getByRole('option', { name: 'Arcanismo' }).click();
    await m.keyboard.press('Escape');
    await expect(m.locator('.tp__chip', { hasText: 'Arcanismo' })).toBeVisible();
    await expectScreenPasses(m, `Armadilha, Também acham com, a etiqueta ${where}`);
    await m.getByLabel('CD para achar (Investigação)').fill('40');
    await m.getByRole('button', { name: 'Salvar ponto' }).click();
    await expect(m.getByText('Use uma CD de 1 a 30.')).toBeVisible();
    await expectScreenPasses(m, `Armadilha, um campo com erro ${where}`);
    await m.getByRole('radio', { name: /Agulha envenenada/ }).click();
    await expect(m.getByRole('heading', { name: 'Teste de resistência' })).toBeVisible();
    await expectScreenPasses(m, `Armadilha, a Agulha envenenada em partes ${where}`);
    // The form has unsaved changes (the preset): going to "Pintar" asks in place.
    await m.getByRole('radio', { name: 'Pintar' }).click();
    await expect(m.getByRole('heading', { name: /Salvar as mudanças em/ })).toBeFocused();
    await expectScreenPasses(m, `Salvar as mudanças? ${where}`);
    await m.getByRole('button', { name: 'Continuar editando' }).click();
    await scanHalfFilledForm(m, table, viewport, where);
    await reopen();
    await list.getByRole('button', { name: /Brasa do altar/ }).click();
    await expect(m.getByRole('radiogroup', { name: 'Tipo de luz' })).toBeVisible();
    await expectScreenPasses(m, `Luz personalizada ${where}`);
    await m.getByRole('radio', { name: /Tocha/ }).click();
    await expectScreenPasses(m, `Luz, uma predefinição ${where}`);
    await reopen();
    // The list is drawn a moment after the page: pick the row again until the panel is there.
    await expect(async () => {
      await list.getByRole('button', { name: /Baú de moedas/ }).click();
      await expect(m.getByRole('heading', { name: 'Baú de moedas', level: 2 })).toBeVisible({ timeout: 2_000 });
    }).toPass();
    await expect(m.locator('app-treasure-point-panel').getByText('Não encontrado')).toBeVisible();
    await expectScreenPasses(m, `Tesouro escondido ${where}`);
    await m.getByRole('button', { name: 'Marcar como encontrado' }).click();
    await expect(m.getByRole('group', { name: /Quem encontrou/ })).toBeVisible();
    await expectScreenPasses(m, `Tesouro, quem encontrou ${where}`);
    await m.getByRole('group', { name: /Quem encontrou/ }).locator('label', { hasText: 'Pensantus' }).click();
    await m.getByRole('button', { name: 'Marcar como encontrado' }).last().click();
    await expect(m.getByText(/Encontrado por Pensantus/)).toBeVisible();
    await expectScreenPasses(m, `Tesouro encontrado ${where}`);
    await m.getByRole('button', { name: 'Desmarcar' }).click();
    await expect(m.getByRole('group', { name: /^Desmarcar / })).toBeVisible();
    await expectScreenPasses(m, `Tesouro, desmarcar no lugar ${where}`);
    await m.getByRole('group', { name: /^Desmarcar / }).getByRole('button', { name: 'Desmarcar' }).click();
    await reopen();

    // Ver como
    await expect(m.getByRole('heading', { name: 'Ver como' })).toBeVisible();
    await m.getByRole('radio', { name: /Toren/ }).click();
    await expect(m.getByText('Você está vendo o mapa como Toren')).toBeVisible();
    await expectLoaded(m);
    await expectScreenPasses(m, `Ver como Toren, no editor ${where}`);
    await m.getByRole('button', { name: 'Voltar à sua vista' }).click();

    // Pintar: every tool, the brush, the layers.
    await reopen();
    await m.getByRole('radio', { name: 'Pintar' }).click();
    await expect(tools).toBeVisible();
    await tools.getByRole('button', { name: 'Terreno difícil' }).click();
    await dragSquares(m, map, [4, 9], [5, 10]);
    await expect(m.locator('app-layers-panel').getByText('Tudo salvo').first()).toBeVisible();
    await expectScreenPasses(m, `Pintar, Terreno difícil ${where}`);
    await tools.getByRole('button', { name: 'Cobertura' }).click();
    await m.getByRole('radio', { name: 'Três quartos' }).click();
    await clickSquare(m, map, 20, 4);
    await expectScreenPasses(m, `Pintar, Cobertura e o grau ${where}`);
    await tools.getByRole('button', { name: 'Luz' }).click();
    await m.getByRole('radio', { name: 'Claro' }).first().click();
    await m.getByRole('radio', { name: '3×3' }).click();
    await clickSquare(m, map, 8, 13);
    await expect(m.locator('app-layers-panel').getByText('Tudo salvo').first()).toBeVisible();
    await expectScreenPasses(m, `Pintar, Luz com os glifos ${where}`);
    await tools.getByRole('button', { name: 'Apagar' }).click();
    await expectScreenPasses(m, `Pintar, Apagar ${where}`);
    // Superfície (#589): two brushes in the second row, painted into one layer; "Apagar" with it takes both off and says so in the bar.
    await tools.getByRole('button', { name: 'Superfície' }).click();
    await expect(m.getByText('Arraste para apagar a superfície')).toBeVisible();
    await expectScreenPasses(m, `Pintar, Superfície, Apagar ${where}`);
    await shootFeat(m, '589-editor-superficie-apagar', width, colorScheme);
    await m.getByRole('radio', { name: 'Água' }).click();
    await m.getByRole('radio', { name: '1×1' }).click();
    await dragSquares(m, map, [12, 9], [14, 9]);
    await expect(m.locator('app-layers-panel').getByText('Tudo salvo').first()).toBeVisible();
    await expect(m.getByText('Arraste para pintar · Shift apaga')).toBeVisible();
    await expectScreenPasses(m, `Pintar, Superfície, Água ${where}`);
    await shootFeat(m, '589-editor-superficie-agua', width, colorScheme);
    await m.getByRole('radio', { name: 'Escalável' }).click();
    await clickSquare(m, map, 18, 12);
    await expect(m.locator('app-layers-panel').getByText('Tudo salvo').first()).toBeVisible();
    await expect(m.locator('app-layers-panel')).toContainText('3 quadrados de água e 1 escalável · custam o dobro');
    await expectScreenPasses(m, `Pintar, Superfície, Escalável ${where}`);
    await shootFeat(m, '589-editor-superficie-escalavel', width, colorScheme);

    // The questions in place.
    await m.getByRole('button', { name: 'Mudar a grade' }).click();
    await expect(m.getByRole('heading', { name: 'Mudar a grade?' })).toBeFocused();
    await expectScreenPasses(m, `Mudar a grade? ${where}`);
    await m.getByRole('button', { name: 'Voltar' }).click();
    await m.getByRole('button', { name: 'Esquecer o que foi visto' }).click();
    await expect(m.getByRole('heading', { name: 'Esquecer o que foi visto?' })).toBeFocused();
    await expectScreenPasses(m, `Esquecer o que foi visto? ${where}`);
    await m.getByRole('button', { name: 'Voltar' }).click();
    await m.evaluate(() => window.scrollTo(0, 0));
    await m.getByRole('button', { name: 'Trocar imagem' }).click();
    await expect(m.getByRole('heading', { name: 'Trocar a imagem?' })).toBeFocused();
    await expectScreenPasses(m, `Trocar a imagem? ${where}`);
    await m.getByRole('button', { name: 'Voltar' }).first().click();

    // No grid, and a combat on the map.
    await m.goto(editorRoute(campaignId, noGrid));
    await m.getByRole('radio', { name: 'Pintar' }).click();
    await expect(m.getByText('Defina a grade para pintar e ligar a névoa.')).toBeVisible();
    await expectLoaded(m);
    await expectScreenPasses(m, `Mapa sem grade, Pintar ${where}`);
    await beginFogCombat(m, table);
    await m.goto(editorRoute(campaignId, table.mapId));
    await m.getByRole('radio', { name: 'Pintar' }).click();
    await expect(m.getByText('Combate em andamento')).toBeVisible();
    await expectLoaded(m);
    await expectScreenPasses(m, `Combate no mapa, Pintar ${where}`);
  } finally {
    if (campaignId) {
      await endOpenSessionRPC(m, campaignId);
    }
    await Promise.all([master.close(), pensantus.close(), toren.close()]);
  }
}

test('o editor do mapa passa no axe e nas conferências de layout no tema claro, no desktop', { tag: ['@a11y', '@MR-034', '@MR-035', '@MR-036', '@MR-041'] }, async ({ browser }) => {
  test.setTimeout(600_000);
  await scanMapEditorScreens(browser, 'light', 1280);
});

test('o editor do mapa passa no axe e nas conferências de layout no tema escuro, no celular', { tag: ['@a11y', '@MR-034', '@MR-036'] }, async ({ browser }) => {
  test.setTimeout(300_000);
  await scanMapEditorScreens(browser, 'dark', 390);
});

test('o editor do mapa passa no axe e nas conferências de layout no tema escuro, no desktop de 1024', { tag: ['@a11y', '@MR-034', '@MR-035', '@MR-036', '@MR-041'] }, async ({ browser }) => {
  test.setTimeout(600_000);
  await scanMapEditorScreens(browser, 'dark', 1024);
});

test('o editor do mapa passa no axe e nas conferências de layout no tema claro, no celular de 320', { tag: ['@a11y', '@MR-034', '@MR-036'] }, async ({ browser }) => {
  test.setTimeout(300_000);
  await scanMapEditorScreens(browser, 'light', 320);
});

// "Mover" over water and a climbable wall (#589, MR-034, RN-21): the legend names Água and Escalável and keeps the zoom beside it, and the cost line says what
// swimming and climbing add, each with its word. Every state goes through axe and the alignment checks.
async function scanSwimScreens(browser: Browser, colorScheme: 'light' | 'dark', width: number): Promise<void> {
  const where = `(${colorScheme}, ${width}px)`;
  const viewport = { width, height: width >= 768 ? 900 : 844 };
  const { p, campaignId, done } = await movingTable(browser, `Acessibilidade nadar ${Date.now()}`, { Toren: 20, 'Capitão Goblin': 15, 'Goblin 1': 5, 'Goblin 2': 4 }, {
    character: { build: toren, sheet: torenSheet },
    viewport,
    colorScheme,
    paint: async (master, t) => {
      await paintRPC(master, t, 'MAP_LAYER_SURFACE', 1, [[6, 7], [7, 7]]);
      await paintRPC(master, t, 'MAP_LAYER_SURFACE', 2, [[5, 6]]);
    },
  });
  try {
    await openSessionPage(p, campaignId);
    await expect(p.getByRole('heading', { name: 'Sua vez, Toren' })).toBeVisible();
    await p.getByRole('button', { name: 'Mover', exact: true }).click();
    await expect(p.getByRole('heading', { name: 'Mover Toren' })).toBeVisible();
    const legend = p.getByRole('list', { name: 'Legenda do mapa' });
    await expect(legend.getByText('Água')).toBeVisible();
    await expect(legend.getByText('Escalável')).toBeVisible();
    await expectScreenPasses(p, `Mover, Água e Escalável na legenda ${where}`);
    await shootFeat(p, '589-mover-legenda', width, colorScheme);
    await tapSquare(p, 7, 7);
    await expect(p.getByText('+3,0 m nadando: cada metro na água conta dobrado.')).toBeVisible();
    await expectScreenPasses(p, `Mover, nadando ${where}`);
    await shootFeat(p, '589-mover-nadando', width, colorScheme);
    await tapSquare(p, 5, 6);
    await expect(p.getByText('+1,5 m escalando: cada metro escalado conta dobrado.')).toBeVisible();
    await expectScreenPasses(p, `Mover, escalando ${where}`);
    await shootFeat(p, '589-mover-escalando', width, colorScheme);
    await tapSquare(p, 19, 7);
    await expect(p.getByRole('alert').filter({ hasText: 'Longe demais' })).toBeVisible();
    await expectScreenPasses(p, `Mover, longe demais com água no mapa ${where}`);
    await shootFeat(p, '589-mover-longe', width, colorScheme);
  } finally {
    await done();
  }
}

test('o Mover com água e escalada passa no axe e nas conferências de layout no tema claro, no desktop', { tag: ['@a11y', '@MR-034', '@RN-21'] }, async ({ browser }) => {
  test.setTimeout(300_000);
  await scanSwimScreens(browser, 'light', 1280);
});

test('o Mover com água e escalada passa no axe e nas conferências de layout no tema escuro, no celular', { tag: ['@a11y', '@MR-034', '@RN-21'] }, async ({ browser }) => {
  test.setTimeout(300_000);
  await scanSwimScreens(browser, 'dark', 390);
});

// The doors (slice 10.14a, MR-010, RN-26, RN-10; E10-05 7 to 11): the "Porta" tool in "Pintar" with its panel, its refusal and its
// question; the master's door sheet in the session (a door, a secret door and the question before revealing it); what a player's
// map says (only "Porta fechada"); and the "Mover" page after a locked door stopped the move. Every state goes through axe and the
// alignment checks. On a phone the editor is "Pintar só no computador" (the existing scans), so only the session's states run there.
async function scanDoorScreens(browser: Browser, colorScheme: 'light' | 'dark', width: number): Promise<void> {
  const viewport = { width, height: width >= 768 ? 900 : width <= 320 ? 568 : 844 };
  const master = await browser.newContext({ storageState: authStatePath('Mestre Teste'), colorScheme, viewport, ...featShotScale });
  const pensantus = await browser.newContext({ storageState: authStatePath('Jogador Teste'), colorScheme, viewport });
  const toren = await newSignedInContext(browser, 'E-mail Não Verificado');
  const [m, ap, bp] = [await master.newPage(), await pensantus.newPage(), await toren.newPage()];
  const where = `(${colorScheme}, ${width}px)`;
  const phone = width < 768;
  let campaignId = '';
  const door = (state: string, col: number, row: number) => m.getByRole('button', { name: new RegExp(`^${state}, coluna ${col}, linha ${row}`) });
  // Opens a door's sheet by keyboard: a phone's map is zoomed on the party, so the door may be off the screen.
  const openDoor = async (state: string, col: number, row: number) => {
    await door(state, col, row).focus();
    await m.keyboard.press('Enter');
  };
  try {
    await Promise.all([m.goto('/'), ap.goto('/'), bp.goto('/')]);
    const table = await tableForFog(m, ap, bp, `Acessibilidade portas ${Date.now()}`, {});
    campaignId = table.campaignId;
    const target = { campaignId, mapId: table.mapId };
    const paint = async (layer: string, value: number, squares: [number, number][]) => {
      const res = await callRPC(m, 'meurpg.maps.v1.MapService/PaintMapCells', { ...target, layer, value, squares: squares.map(([col, row]) => ({ col, row })) });
      expect(res.ok(), await res.text()).toBeTruthy();
    };
    // The wall at (7, 9) and (7, 10) has floor on both sides: a closed and a locked door; a grade, an open door and a secret one stand on the floor.
    await paint('MAP_LAYER_WALL', 0, [[7, 9], [7, 10]]);
    await paint('MAP_LAYER_DOORS', 2, [[7, 9]]);
    await paint('MAP_LAYER_DOORS', 3, [[7, 10]]);
    await paint('MAP_LAYER_DOORS', 4, [[3, 7]]);
    await paint('MAP_LAYER_DOORS', 1, [[2, 7]]);
    await paint('MAP_LAYER_DOORS', 5, [[1, 7]]);

    if (!phone) {
      // The "Porta" tool: its panel, the kinds, a refused tap and the question before a door goes where someone stands.
      await m.goto(editorRoute(campaignId, table.mapId));
      await expect(m.getByRole('radio', { name: 'Pontos' })).toBeVisible();
      await m.getByRole('radio', { name: 'Pintar' }).click();
      const tools = m.getByRole('group', { name: 'Ferramenta de pintura' });
      await tools.getByRole('button', { name: 'Porta' }).click();
      await expect(m.getByText('Toque num quadrado para pôr a porta do tipo escolhido.')).toBeVisible();
      await expect(m.locator('app-layers-panel').getByText('Tudo salvo').first()).toBeVisible();
      await expectScreenPasses(m, `Editor, Pintar, a ferramenta Porta ${where}`);
      await m.getByRole('group', { name: 'Tipo de porta' }).getByRole('button', { name: 'Trancada' }).click();
      await expectScreenPasses(m, `Editor, Porta trancada escolhida ${where}`);
      const map = { columns: 24, rows: 16 };
      await clickSquare(m, map, 12, 12);
      await expect(m.getByRole('alert').filter({ hasText: 'uma porta precisa de chão dos dois lados' })).toBeVisible();
      await expectScreenPasses(m, `Editor, Porta: um toque que não serve ${where}`);
      // Toren stands on a wall square that has floor on both sides: a closed door there asks first.
      await moveTo(m, table, table.torenId, 7, 11);
      await paint('MAP_LAYER_WALL', 1, [[7, 11]]);
      await m.goto(editorRoute(campaignId, table.mapId));
      await m.getByRole('radio', { name: 'Pintar' }).click();
      await m.getByRole('group', { name: 'Ferramenta de pintura' }).getByRole('button', { name: 'Porta' }).click();
      await m.getByRole('group', { name: 'Tipo de porta' }).getByRole('button', { name: 'Fechada' }).click();
      await clickSquare(m, map, 7, 11);
      await expect(m.getByText('Pôr a porta onde há alguém?')).toBeVisible();
      await expectScreenPasses(m, `Editor, Porta: a pergunta de quem está no quadrado ${where}`);
      await m.getByRole('button', { name: 'Voltar' }).click();
    }

    // The session: the master's map names every door and each door has its sheet; the player's names only "Porta fechada".
    await Promise.all([m.goto(sessionRoute(campaignId)), ap.goto(sessionRoute(campaignId))]);
    await followMapLink(ap);
    await showMasterTab(m, 'mapa');
    await expect(m.getByRole('list', { name: 'Legenda do mapa' }).getByText('Porta secreta (só você vê)')).toBeVisible();
    await expect(m.getByRole('group', { name: /^Mapa A caverna/ })).toBeVisible();
    await expectScreenPasses(m, `Sessão, o mestre, o mapa com as portas e a legenda ${where}`);
    await expect(ap.getByRole('list', { name: 'Legenda do mapa' }).getByText('Porta fechada')).toBeVisible();
    await expect(ap.locator('app-fog-base').first()).toBeVisible();
    await expectScreenPasses(ap, `Sessão, o jogador, o mapa com "Porta fechada" ${where}`);
    await openDoor('Porta fechada', 8, 10);
    await expect(m.getByRole('dialog', { name: 'Porta' }).getByRole('radio', { name: /Fechada/ })).toHaveAttribute('aria-checked', 'true');
    await expectScreenPasses(m, `Sessão, a folha da porta fechada ${where}`);
    await m.keyboard.press('Escape');
    await expect(m.getByRole('dialog', { name: 'Porta' })).toHaveCount(0);
    await openDoor('Grade', 4, 8);
    await expect(m.getByRole('dialog', { name: 'Porta' }).getByRole('radio')).toHaveCount(2);
    await expectScreenPasses(m, `Sessão, a folha de uma grade ${where}`);
    await m.keyboard.press('Escape');
    await expect(m.getByRole('dialog', { name: 'Porta' })).toHaveCount(0);
    await openDoor('Porta secreta', 2, 8);
    const sheet = m.getByRole('dialog', { name: 'Porta' });
    await expect(sheet.getByRole('heading', { name: 'Porta secreta' })).toBeVisible();
    await expectScreenPasses(m, `Sessão, a folha da porta secreta ${where}`);
    await sheet.getByRole('button', { name: 'Revelar a porta secreta' }).click();
    await expect(sheet.getByText('Os jogadores vão ver a porta. Revelar?')).toBeVisible();
    await expectScreenPasses(m, `Sessão, a pergunta antes de revelar a porta secreta ${where}`);
    await sheet.getByRole('button', { name: 'Voltar' }).click();
    await m.keyboard.press('Escape');
    await expect(m.getByRole('dialog', { name: 'Porta' })).toHaveCount(0);
  } finally {
    if (campaignId) {
      await endOpenSessionRPC(m, campaignId);
    }
    await Promise.all([master.close(), pensantus.close(), toren.close()]);
  }

  // The "Mover" page after a locked door stopped the move: the notice with the lock, and the map still "Porta fechada".
  const mover = await browser.newContext({ storageState: authStatePath('Mestre Teste'), colorScheme, viewport });
  const moverPlayer = await browser.newContext({ storageState: authStatePath('Jogador Teste'), colorScheme, viewport });
  const [mm, pp] = [await mover.newPage(), await moverPlayer.newPage()];
  let moveCampaign = '';
  try {
    await Promise.all([mm.goto('/'), pp.goto('/')]);
    const table = await tableForCombat(mm, pp, `Acessibilidade porta trancada ${Date.now()}`, true, true, { sheet: pensantusCasting });
    moveCampaign = table.campaignId;
    await paintRPC(mm, table, 'MAP_LAYER_WALL', 1, [[3, 5], [4, 5], [6, 5], [7, 5]]);
    const res = await callRPC(mm, 'meurpg.maps.v1.MapService/PaintMapCells', { campaignId: table.campaignId, mapId: table.mapId, layer: 'MAP_LAYER_DOORS', value: 3, squares: [{ col: 5, row: 5 }] });
    expect(res.ok(), await res.text()).toBeTruthy();
    await beginAttackCombatRPC(mm, table, { Pensantus: 20, 'Goblin 1': 15, 'Capitão Goblin': 10, 'Goblin 2': 4 }, { 'Capitão Goblin': [11, 9], 'Goblin 1': [14, 7], 'Goblin 2': [15, 11] });
    await openSessionPage(pp, moveCampaign);
    await expect(pp.getByRole('heading', { name: 'Sua vez, Pensantus' })).toBeVisible();
    await pp.getByRole('button', { name: 'Mover', exact: true }).click();
    await expect(pp.getByRole('heading', { name: 'Mover Pensantus' })).toBeVisible();
    await tapSquare(pp, 5, 4);
    await pp.getByRole('button', { name: 'Mover para cá' }).click();
    await expect(pp.getByRole('status').filter({ hasText: 'A porta está trancada.' })).toBeVisible();
    await expectScreenPasses(pp, `Mover, uma porta trancada parou o movimento ${where}`);
  } finally {
    if (moveCampaign) {
      await endOpenSessionRPC(mm, moveCampaign);
    }
    await Promise.all([mover.close(), moverPlayer.close()]);
  }
}

test('as portas passam no axe e nas conferências de layout no tema claro, no desktop', { tag: ['@a11y', '@MR-010', '@RN-26'] }, async ({ browser }) => {
  test.setTimeout(600_000);
  await scanDoorScreens(browser, 'light', 1280);
});

test('as portas passam no axe e nas conferências de layout no tema escuro, no celular', { tag: ['@a11y', '@MR-010', '@RN-26'] }, async ({ browser }) => {
  test.setTimeout(600_000);
  await scanDoorScreens(browser, 'dark', 390);
});

test('as portas passam no axe e nas conferências de layout no tema escuro, no desktop de 1024', { tag: ['@a11y', '@MR-010', '@RN-26'] }, async ({ browser }) => {
  test.setTimeout(600_000);
  await scanDoorScreens(browser, 'dark', 1024);
});

test('as portas passam no axe e nas conferências de layout no tema claro, no celular de 320', { tag: ['@a11y', '@MR-010', '@RN-26'] }, async ({ browser }) => {
  test.setTimeout(600_000);
  await scanDoorScreens(browser, 'light', 320);
});

/** The grid calibration (E10-03 state 5): the panel of a calibrated map, the question with "Outro", and "Mudar a grade?". */
async function scanCalibration(browser: Browser, colorScheme: 'light' | 'dark', width: number): Promise<void> {
  test.setTimeout(180_000);
  const context = await browser.newContext({ storageState: authStatePath('Mestre Teste'), colorScheme, viewport: { width, height: 900 } });
  try {
    const page = await context.newPage();
    await page.goto('/');
    const campaignId = await masterCampaign(page, `Acessibilidade calibração ${Date.now()}`);
    const map = await mapToPaint(page, campaignId, 'A torre em ruínas', 12);
    const painted = await callRPC(page, 'meurpg.maps.v1.MapService/PaintMapCells', { campaignId, mapId: map.mapId, layer: 'MAP_LAYER_WALL', value: 1, squares: wallSquares() });
    expect(painted.ok()).toBeTruthy();
    const where = `(${colorScheme}, ${width}px)`;
    await page.goto(editorRoute(campaignId, map.mapId));
    await expect(page.getByRole('radio', { name: 'Pintar' })).toBeVisible();
    await page.getByRole('radio', { name: 'Pintar' }).click();
    const grid = page.getByRole('region', { name: 'Grade' });
    await grid.getByRole('button', { name: 'Calibrar o quadrado' }).click();
    await expect(page.getByRole('heading', { name: 'Cada quadrado deste desenho vale' })).toBeFocused();
    await expectScreenPasses(page, `Calibração da grade, a pergunta ${where}`);
    await pickRadio(page.locator('app-calibrate-ask'), /Outro/);
    await page.getByLabel('Quanto vale o quadrado', { exact: true }).fill('4,5');
    await expect(page.getByText('o mapa terá 36 × 24 quadrados.')).toBeVisible();
    await expectScreenPasses(page, `Calibração da grade, Outro ${where}`);
    await factor(page, '3 m');
    await page.getByRole('button', { name: 'Salvar a grade' }).click();
    await expect(grid.getByText('cada um vale 3 m')).toBeVisible();
    await expectScreenPasses(page, `Calibração da grade, o mapa calibrado ${where}`);
    await grid.getByRole('button', { name: 'Calibrar o quadrado' }).click();
    await factor(page, '4,5 m');
    await page.getByRole('button', { name: 'Salvar a grade' }).click();
    await expect(page.getByRole('heading', { name: 'Mudar a grade?' })).toBeVisible();
    await expectScreenPasses(page, `Calibração da grade, Mudar a grade? ${where}`);
  } finally {
    await context.close();
  }
}

test('a calibração da grade passa no axe e nas conferências de layout no tema claro, no desktop', { tag: ['@a11y', '@RN-25'] }, async ({ browser }) => {
  await scanCalibration(browser, 'light', 1280);
});

test('a calibração da grade passa no axe e nas conferências de layout no tema escuro, no desktop de 1024', { tag: ['@a11y', '@RN-25'] }, async ({ browser }) => {
  await scanCalibration(browser, 'dark', 1024);
});

test('a calibração da grade passa no axe e nas conferências de layout no tema claro, no tablet de 768', { tag: ['@a11y', '@RN-25'] }, async ({ browser }) => {
  await scanCalibration(browser, 'light', 768);
});

test('a página Créditos, com a atribuição do SRD 5.2.1, passa no axe nos dois temas', { tag: ['@a11y', '@licenca'] }, async ({ browser }) => {
  for (const [scheme, width] of [['light', 1280], ['dark', 390]] as const) {
    const context = await browser.newContext({ colorScheme: scheme, viewport: { width, height: 900 } });
    try {
      const page = await context.newPage();
      await open(page, '/credits');
      await expect(page.getByText('System Reference Document 5.2.1', { exact: false }).first()).toBeVisible();
      await expectScreenPasses(page, `Créditos (${scheme}, ${width}px)`);
    } finally {
      await context.close();
    }
  }
});

// The dungeon generator (slice 10.14b, MR-010, RN-26, RN-10; E10-05 1 to 6): the "Gerar masmorra" page (the options and the server's preview,
// a refused size, the preview loading and failing, a map being created), the generated map with its rooms list (and a room chosen),
// "Redesenhar" asked in place, and the "Imagem" panel in "Pintar". On a phone the page only says it is for a computer, and the master reads
// the rooms list under the map. Every state goes through axe and the alignment checks.
async function scanDungeonScreens(browser: Browser, colorScheme: 'light' | 'dark', width: number): Promise<void> {
  const viewport = { width, height: width >= 768 ? 900 : width <= 320 ? 568 : 844 };
  const context = await browser.newContext({ storageState: authStatePath('Mestre Teste'), colorScheme, viewport });
  const m = await context.newPage();
  const where = `(${colorScheme}, ${width}px)`;
  const phone = width < 768;
  try {
    await m.goto('/');
    const created = await callRPC(m, 'meurpg.campaigns.v1.CampaignService/CreateCampaign', { name: `Acessibilidade masmorra ${Date.now()}`, xpMode: 'XP_MODE_ENEMIES' });
    expect(created.ok()).toBeTruthy();
    const campaignId = (await created.json()).campaign.id as string;
    const made = await callRPC(m, 'meurpg.maps.v1.DungeonService/CreateDungeonMap', { campaignId, name: 'A masmorra do teste', seed: '48213', options: { width: 31, height: 21, roomSideMin: 3, roomSideMax: 9 } });
    expect(made.ok(), await made.text()).toBeTruthy();
    const mapId = (await made.json()).map.id as string;
    const route = `/campaigns/${campaignId}/maps/dungeon`;
    const preview = m.getByRole('img', { name: /^Prévia da masmorra/ });

    await open(m, `/campaigns/${campaignId}/prep`);
    await expect(m.getByRole('link', { name: 'Gerar masmorra' })).toBeVisible();
    await expectScreenPasses(m, `Campanha, "Gerar masmorra" ao lado de "Novo mapa" ${where}`);

    if (phone) {
      await open(m, route);
      await expect(m.getByText('Gerar masmorra é no notebook.')).toBeVisible();
      await expectScreenPasses(m, `Gerar masmorra no celular ${where}`);
    } else {
      await open(m, route);
      await expect(preview).toBeVisible();
      await expectScreenPasses(m, `Gerar masmorra, as opções e a prévia ${where}`);
      await m.getByRole('radio', { name: 'Outro' }).click();
      await m.getByRole('textbox', { name: 'Quadrados no lado maior' }).fill('130');
      await expect(m.getByText('Corrija o tamanho para ver a masmorra.')).toBeVisible();
      await expectScreenPasses(m, `Gerar masmorra, um tamanho recusado ${where}`);

      // The preview loading, and failing.
      await m.route('**/*DungeonService/PreviewDungeon', (r) => r.fulfill({ status: 503, contentType: 'application/json', body: '{"code":"unavailable","message":"x"}' }));
      await m.goto(route);
      await expect(m.getByRole('button', { name: 'Tentar de novo' })).toBeVisible();
      await expectScreenPasses(m, `Gerar masmorra, a prévia com falha ${where}`);
      await m.unroute('**/*DungeonService/PreviewDungeon');
      await m.route('**/*DungeonService/PreviewDungeon', () => new Promise(() => undefined));
      await m.goto(route);
      await expect(m.getByRole('status').filter({ hasText: 'Carregando a prévia...' })).toBeVisible();
      await expectScreenPasses(m, `Gerar masmorra, carregando a prévia ${where}`);
      await m.unroute('**/*DungeonService/PreviewDungeon');

      // Creating: the server does not answer, so the steps stay on screen.
      await m.route('**/*DungeonService/CreateDungeonMap', () => new Promise(() => undefined));
      await m.goto(route);
      await expect(preview).toBeVisible();
      await m.getByRole('button', { name: 'Criar o mapa' }).click();
      await expect(m.getByText('Criando o mapa. Costuma levar poucos segundos.')).toBeVisible();
      await expectScreenPasses(m, `Gerar masmorra, criando o mapa ${where}`);
      await m.unroute('**/*DungeonService/CreateDungeonMap');
    }

    // The generated map: on a computer the editor with the rooms list; on a phone the list under the map.
    await open(m, `/campaigns/${campaignId}/maps/${mapId}`);
    await expect(m.getByRole('heading', { name: 'Salas', exact: true })).toBeVisible();
    await expectScreenPasses(m, `Mapa gerado, a lista das salas ${where}`);
    await m.locator('app-dungeon-rooms .room__head').nth(1).click();
    await expect(m.locator('app-dungeon-rooms .room--on')).toHaveCount(1);
    await expectScreenPasses(m, `Mapa gerado, uma sala escolhida ${where}`);
    if (!phone) {
      await m.getByRole('region', { name: 'Imagem' }).getByRole('button', { name: 'Redesenhar' }).click();
      await expect(m.getByRole('heading', { name: 'Redesenhar a imagem?' })).toBeVisible();
      await expectScreenPasses(m, `Mapa gerado, "Redesenhar" perguntado ${where}`);
      await m.getByRole('button', { name: 'Voltar' }).click();
      await m.getByRole('radio', { name: 'Pintar' }).click();
      await expect(m.getByRole('region', { name: 'Imagem' })).toBeVisible();
      await expect(m.locator('app-layers-panel').getByText('Tudo salvo').first()).toBeVisible();
      await expectScreenPasses(m, `Mapa gerado, "Pintar" com o painel Imagem ${where}`);
    }
  } finally {
    await context.close();
  }
}

for (const [scheme, width, label] of [
  ['light', 1280, 'tema claro, no desktop'],
  ['dark', 390, 'tema escuro, no celular'],
  ['dark', 1024, 'tema escuro, no desktop de 1024'],
  ['light', 320, 'tema claro, no celular de 320'],
] as const) {
  test(`o gerador de masmorras passa no axe e nas conferências de layout no ${label}`, { tag: ['@a11y', '@MR-010'] }, async ({ browser }) => {
    test.setTimeout(600_000);
    await scanDungeonScreens(browser, scheme, width);
  });
}

// Generated images (slice 10.16, MR-039, RN-28, RN-10; E10-07): the "Gerar imagem" dialog from a map (the top and the end of its body, the
// textured map, the wait, the result with its adjustment, "Usar como imagem do mapa" asked in place, a refusal in words) and from the gallery
// (with the chain of an adjustment), and on a phone the same as a sheet with a fixed footer. The fake generator makes the pictures.
async function scanImageScreens(browser: Browser, colorScheme: 'light' | 'dark', width: number): Promise<void> {
  const viewport = { width, height: width >= 768 ? 900 : width <= 320 ? 568 : 844 };
  const players = [await newSignedInContext(browser, 'Jogador Teste'), await newSignedInContext(browser, 'E-mail Não Verificado')];
  const context = await browser.newContext({ storageState: authStatePath('Mestre Teste'), colorScheme, viewport });
  const m = await context.newPage();
  const where = `(${colorScheme}, ${width}px)`;
  const d = m.getByRole('dialog');
  const body = () => m.locator('.frame__body');
  try {
    await m.goto('/');
    const [ap, bp] = await Promise.all(players.map((c) => c.newPage()));
    await Promise.all([ap.goto('/'), bp.goto('/')]);
    const table = await tableForImages(m, ap, bp, `Acessibilidade imagens ${Date.now()}`, false);
    await generateSceneRPC(m, table.campaignId, 'Uma taverna à noite');

    // From the map: the top, the end, the textured map.
    await open(m, mapRoute(table));
    await m.getByRole('button', { name: 'Gerar imagem com IA' }).click();
    await expect(d.getByText('Quem aparece na imagem')).toBeVisible();
    await d.getByRole('checkbox', { name: /Capitão Goblin/ }).click();
    await body().evaluate((el) => (el.scrollTop = 0));
    await expectScreenPasses(m, `Gerar imagem, o topo ${where}`);
    await body().evaluate((el) => (el.scrollTop = el.scrollHeight));
    await expectScreenPasses(m, `Gerar imagem, o fim ${where}`);
    await body().evaluate((el) => (el.scrollTop = 0));
    await d.getByRole('radio', { name: /Textura|O mapa com textura/ }).click();
    await expectScreenPasses(m, `Gerar imagem, o mapa com textura ${where}`);
    await d.getByRole('radio', { name: /Cena|Arte da cena/ }).click();

    // Waiting, and the question on closing.
    // The long poll is held by the test, not by the fake's own delay: the screens are scanned for as long as it takes.
    let openGate!: () => void;
    const gate = new Promise<void>((resolve) => (openGate = resolve));
    await m.route('**/meurpg.maps.v1.ImageGenerationService/GetImageGeneration', async (route) => {
      await gate;
      await route.continue();
    });
    await d.getByRole('textbox', { name: 'Descreva o lugar' }).fill('Uma sala de guarda com tochas');
    await d.getByRole('button', { name: 'Gerar imagem' }).click();
    await expect(d.getByText('Gerando a imagem…')).toBeVisible({ timeout: 20_000 });
    await expectScreenPasses(m, `Gerar imagem, gerando ${where}`);
    await d.getByRole('button', { name: 'Fechar' }).click();
    await expect(d.getByText('Parar de esperar a imagem?')).toBeVisible();
    await expectScreenPasses(m, `Gerar imagem, parar de esperar perguntado ${where}`);
    // Let the picture through: the wait ends in the picture whether or not the master answered the question.
    openGate();

    // The result, with an adjustment typed.
    await expect(d.getByText('Guardada na galeria')).toBeVisible({ timeout: 60_000 });
    await expectScreenPasses(m, `Gerar imagem, o resultado ${where}`);
    await d.getByRole('textbox', { name: 'Pedir um ajuste' }).fill('mais escura');
    await body().evaluate((el) => (el.scrollTop = el.scrollHeight));
    await expectScreenPasses(m, `Gerar imagem, o ajuste escrito ${where}`);
    await d.getByRole('button', { name: 'Pedir o ajuste' }).click();
    await expect(d.getByText('A cadeia de ajustes')).toBeVisible({ timeout: 60_000 });
    await expectScreenPasses(m, `Gerar imagem, o resultado com a cadeia ${where}`);
    await d.getByRole('button', { name: 'Fechar' }).click();

    // The textured map: "Usar como imagem do mapa" asked in place.
    await m.getByRole('button', { name: 'Gerar imagem com IA' }).click();
    await d.getByRole('radio', { name: /Textura|O mapa com textura/ }).click();
    await d.getByRole('textbox', { name: 'Descreva o lugar' }).fill('Uma caverna de pedra clara');
    await d.getByRole('button', { name: 'Gerar imagem' }).click();
    await expect(d.getByRole('button', { name: 'Usar como imagem do mapa' })).toBeVisible({ timeout: 60_000 });
    await expectScreenPasses(m, `Gerar imagem, o mapa com textura pronto ${where}`);
    await d.getByRole('button', { name: 'Usar como imagem do mapa' }).click();
    await expect(d.getByText('Usar como imagem do mapa?')).toBeVisible();
    await expectScreenPasses(m, `Gerar imagem, "Usar como imagem do mapa" perguntado ${where}`);
    await d.getByRole('button', { name: 'Voltar' }).click();
    await d.getByRole('button', { name: 'Fechar' }).click();

    // The gallery: the tags, the chain, a refusal in words.
    await open(m, `/campaigns/${table.campaignId}/gallery`);
    await expectScreenPasses(m, `Galeria com imagens geradas ${where}`);
    await m.getByRole('button', { name: 'Gerar imagem com IA' }).click();
    await expect(d.getByRole('heading', { level: 2, name: 'Gerar imagem' })).toBeVisible();
    await expectScreenPasses(m, `Gerar imagem, da galeria ${where}`);
    await d.getByRole('textbox', { name: 'Descreva a cena' }).fill('[recusa] Uma taverna');
    await d.getByRole('button', { name: 'Gerar imagem' }).click();
    await expect(d.getByRole('alert')).toContainText('O serviço recusou', { timeout: 30_000 });
    await expectScreenPasses(m, `Gerar imagem, o serviço recusou ${where}`);
    await d.getByRole('button', { name: 'Fechar' }).click();

    // Generation off: the button stays, dashed, with the reason.
    await m.route('**/meurpg.maps.v1.ImageGenerationService/GetImageGenerationStatus', (r) =>
      r.fulfill({ contentType: 'application/json', body: JSON.stringify({ status: { enabled: false, monthlyLimit: 20, remaining: 20, month: '2026-10' } }) }),
    );
    await open(m, `/campaigns/${table.campaignId}/gallery`);
    await expect(m.getByText('A geração de imagens não está ligada neste servidor.')).toBeVisible();
    await expectScreenPasses(m, `Galeria, geração desligada ${where}`);
    await endOpenSessionRPC(m, table.campaignId).catch(() => undefined);
  } finally {
    await context.close();
    await Promise.all(players.map((c) => c.close()));
  }
}

for (const [scheme, width, label] of [
  ['light', 1280, 'tema claro, no desktop'],
  ['dark', 1024, 'tema escuro, no desktop de 1024'],
  ['dark', 390, 'tema escuro, no celular'],
  ['light', 390, 'tema claro, no celular'],
  ['dark', 320, 'tema escuro, no celular de 320'],
  ['light', 320, 'tema claro, no celular de 320'],
] as const) {
  test(`as imagens geradas passam no axe e nas conferências de layout no ${label}`, { tag: ['@a11y', '@MR-039'] }, async ({ browser }) => {
    test.setTimeout(600_000);
    await scanImageScreens(browser, scheme, width);
  });
}

// The master's light warning (B3): on a dark map Toren (a human, no darkvision) has no light, so the session map card shows
// "No escuro: Toren ...", the badge sits beside his name in "Grupo", "Ver no mapa" marks him on the map, "Acender luz" opens the
// carried-light sheet and, once he carries a torch, the notice leaves and the status message says so. The player's own screen
// never gets any of it (RN-10). On a computer the map page shows the same warning, as one line in "Pintar".
async function scanDarkWarningScreens(browser: Browser, colorScheme: 'light' | 'dark', width: number): Promise<void> {
  test.setTimeout(300_000);
  const viewport = { width, height: width < 700 ? 800 : 900 };
  const contexts = await Promise.all(
    (['Mestre Teste', 'Jogador Teste', 'E-mail Não Verificado'] as const).map((user) =>
      browser.newContext({ storageState: authStatePath(user), colorScheme, viewport }),
    ),
  );
  const [m, p, t] = await Promise.all(contexts.map((c) => c.newPage()));
  const where = `(${colorScheme}, ${width}px)`;
  try {
    await Promise.all([m.goto('/'), p.goto('/'), t.goto('/')]);
    const table = await tableForFog(m, p, t, `Acessibilidade no escuro ${Date.now()}`, {});

    // The notice, the badge and the ring: Toren is the only one in the dark (Pensantus has darkvision).
    await m.goto(sessionRoute(table.campaignId));
    // The map: a tab of the board, a fold of the scene's page on a phone.
    await showMasterTab(m, 'mapa');
    const notice = m.locator('app-session-dark .dark');
    await expect(notice).toContainText('No escuro: Toren não enxerga onde está (sem luz e sem visão no escuro).');
    await expect(m.locator('.js-dark')).toContainText('No escuro');
    await expectScreenPasses(m, `No escuro, o aviso do mestre ${where}`);

    // "Ver no mapa": the map centers and only Toren is labelled.
    await notice.getByRole('button', { name: 'Ver no mapa, Toren' }).click();
    await expect(m.locator('app-dark-marks .label')).toHaveText('Toren · no escuro');
    await expectScreenPasses(m, `No escuro, Ver no mapa ${where}`);

    // The player's screen never changes (RN-10).
    await openPlayerMap(t, sessionRoute(table.campaignId));
    await expect(t.locator('app-fog-base')).toBeVisible();
    await expect(t.locator('app-session-dark, app-dark-marks, .js-dark')).toHaveCount(0);

    // "Acender luz": the existing carried-light sheet, then the notice leaves and the status message says why.
    await notice.getByRole('button', { name: 'Acender luz de Toren' }).click();
    // A dialog named by its title on a computer, a bottom sheet named "Luz que você carrega" on a phone.
    const sheet = m.getByRole('dialog', { name: /Acender luz: Toren|Luz que você carrega/ });
    await expect(sheet.getByRole('heading', { name: 'Acender luz: Toren' })).toBeVisible();
    await expectScreenPasses(m, `No escuro, Acender luz ${where}`);
    await sheet.getByText('Tocha', { exact: true }).click();
    await expect(sheet.getByRole('radio', { name: /Tocha/ })).toBeChecked();
    await sheet.getByRole('button', { name: 'Pronto' }).click();
    await expect(m.getByRole('status').filter({ hasText: 'Toren acendeu a tocha. Não está mais no escuro.' })).toBeVisible();
    await expect(m.locator('app-session-dark .dark')).toHaveCount(0);
    await expectScreenPasses(m, `No escuro, a luz acesa ${where}`);

    // The torch goes out: the notice returns at once, with the message about the light.
    await setCarriedLightRPC(m, table.campaignId, table.mapId, table.torenId, '');
    await expect(m.getByRole('status').filter({ hasText: 'A tocha de Toren apagou. A luz de Toren ficou “Nenhuma”.' })).toBeVisible();
    await expect(notice).toBeVisible();
    await expectScreenPasses(m, `No escuro, a luz apagou ${where}`);

    // The map page (a computer): the notice over the map, one line in "Pintar".
    if (width >= 768) {
      await m.goto(`/campaigns/${table.campaignId}/maps/${table.mapId}`);
      await expect(m.locator('app-editor-dark .dark')).toContainText('No escuro: Toren não enxerga onde está');
      await expectScreenPasses(m, `No escuro, a página do mapa ${where}`);
      await m.getByRole('radio', { name: 'Pintar' }).click();
      await expect(m.locator('app-editor-dark .dark--line')).toContainText('No escuro: Toren.');
      await expectScreenPasses(m, `No escuro, a página do mapa pintando ${where}`);
    }
  } finally {
    await Promise.all(contexts.map((c) => c.close()));
  }
}

test('o aviso de luz do mestre passa no axe e nas conferências de layout no tema claro, no desktop', { tag: ['@a11y', '@B3'] }, async ({ browser }) => {
  await scanDarkWarningScreens(browser, 'light', 1280);
});

test('o aviso de luz do mestre passa no axe e nas conferências de layout no tema claro, no celular', { tag: ['@a11y', '@B3'] }, async ({ browser }) => {
  await scanDarkWarningScreens(browser, 'light', 390);
});

test('o aviso de luz do mestre passa no axe e nas conferências de layout no tema escuro, no desktop', { tag: ['@a11y', '@B3'] }, async ({ browser }) => {
  await scanDarkWarningScreens(browser, 'dark', 1280);
});

test('o aviso de luz do mestre passa no axe e nas conferências de layout no tema escuro, no celular', { tag: ['@a11y', '@B3'] }, async ({ browser }) => {
  await scanDarkWarningScreens(browser, 'dark', 390);
});

/** The sunlight of a combat (#704, RN-20, RN-29), as the master reads it: the switch on the setup bar, the switch on the combat bar with the
 * sun on, the Drow's notice in the sun and out of it, the map card with "Todo o mapa | Onde eu pintar" and "Pintar", and paint mode. Each
 * screen is judged at 390, 768 and 1280 px; E2E_SHOTS_DIR, when set, also saves the screenshots (sunlight-support.ts). */
async function scanSunlightScreens(browser: Browser, colorScheme: 'light' | 'dark'): Promise<void> {
  const t = await sunlightTable(browser, 'Acessibilidade luz do sol', 1280, colorScheme);
  const { m, campaignId } = t;
  const everyWidth = async (name: string, what: string, at: () => Locator, tab: 'Turno' | 'Ordem' | 'Mapa' | null = 'Turno', layout?: (width: number) => Promise<void>) => {
    for (const width of SUN_WIDTHS) {
      await m.setViewportSize(sunViewport(width));
      // The running combat's turn and map are tabs below 1024 px (a phone, a tablet; the setup has none: `null`); a computer shows them side by side.
      if (tab && width < 1024) {
        await m.getByRole('tab', { name: new RegExp(`^${tab}`) }).click();
      }
      await expectScreenPasses(m, `${what} (${colorScheme}, ${width}px)`);
      await layout?.(width);
      await shootSun(m, name, width, colorScheme, at());
    }
  };
  try {
    await openSessionPage(m, campaignId);

    // Setup: the switch off, then on, beside "Começar o combate".
    await expect(sunSwitch(m, 'Luz do sol: desligada')).toHaveAttribute('aria-checked', 'false');
    await everyWidth('preparacao-barra', 'A barra da preparação, com a luz do sol desligada', () => sunBar(m), null);
    await sunSwitch(m).click();
    await expect(sunSwitch(m, 'Luz do sol: todo o mapa')).toHaveAttribute('aria-checked', 'true');
    await everyWidth('preparacao-barra-ligada', 'A barra da preparação, com a luz do sol em todo o mapa', () => sunBar(m), null);

    // The combat runs: the Drow is first, in the sun of the whole map.
    await m.getByRole('button', { name: 'Começar o combate' }).click();
    await expect(m.getByRole('button', { name: 'Próximo turno' })).toBeVisible();
    await expect(sunSwitch(m, 'Luz do sol: todo o mapa')).toHaveAttribute('aria-checked', 'true');
    // One switch in the page at every width: in the combat header on a phone (aligned right), in the bar from 768 px.
    await everyWidth('barra-ligada', 'A barra do combate, com a luz do sol ligada', () => sunBar(m), 'Turno', async (width) => {
      await expect(sunSwitch(m)).toHaveCount(1);
      await expect(m.locator('.phone__line').getByRole('switch')).toHaveCount(width < 768 ? 1 : 0);
      if (width < 768) {
        const line = (await m.locator('.phone__line').boundingBox())!;
        const box = (await sunSwitch(m).boundingBox())!;
        expect(box.x + box.width, 'the switch is at the right of the header').toBeGreaterThan(line.x + line.width - 4);
        expect(box.y, 'the switch is in the first screen').toBeLessThan(300);
      }
    });
    const notice = m.getByTestId('sunlight-notice');
    await expect(notice).toContainText(`${t.drow} está na luz do sol.`);
    await everyWidth('aviso-no-sol', 'O cartão do NPC, o aviso de uma criatura na luz do sol', () => notice);
    // The order list says it at the end of the Drow's subline, muted, not as a chip (only a creature with the trait, in the light).
    const orderSun = m.getByTestId('order-sun');
    await expect(orderSun).toHaveCount(1);
    await expect(orderSun).toContainText('Na luz do sol');
    await everyWidth('ordem-na-luz', 'A lista da ordem, com "Na luz do sol" ao fim da linha do Drow', () => orderSun.locator('xpath=ancestor::li[1]'), 'Ordem', async () => {
      // One line: the subline is no taller than a row's text line, and "Na luz do sol" is whole at its end.
      const sub = (await orderSun.locator('xpath=ancestor::*[contains(@class,"row__sub")][1]').boundingBox())!;
      const sun = (await orderSun.boundingBox())!;
      expect(sub.height, 'the subline is one line').toBeLessThan(26);
      expect(sun.height, '"Na luz do sol" is one line').toBeLessThan(26);
      expect(sun.x + sun.width, '"Na luz do sol" ends inside the subline').toBeLessThanOrEqual(sub.x + sub.width + 1);
    });

    // "Onde eu pintar" with no square lit: the Drow is out of the sun, and the map card has its scope controls.
    await openMap(m);
    await m.getByRole('radio', { name: 'Onde eu pintar' }).click();
    await expect(sunSwitch(m, 'Luz do sol: onde eu pintar')).toBeVisible();
    await openTurn(m);
    await expect(notice).toContainText(`${t.drow} está fora da luz do sol. Rola normal.`);
    await everyWidth('aviso-fora-do-sol', 'O cartão do NPC, o aviso de uma criatura fora da luz do sol', () => notice);

    // Some squares lit (the SetSunlight call): the scope controls and the "Pintar" button on the map card.
    const lit = await setSunlightRPC(m, { campaignId, encounterId: t.enc.id }, { scope: 'SUNLIGHT_SCOPE_SQUARES', addSquares: LIT });
    await waitForEncounterRevision(m, lit, 'the sunlit squares');
    await expect(notice).toContainText(`${t.drow} está na luz do sol.`);
    await openMap(m);
    await expect(m.getByRole('radio', { name: 'Onde eu pintar' })).toHaveAttribute('aria-checked', 'true');
    await expect(m.getByRole('button', { name: 'Pintar luz do sol no mapa' })).toBeVisible();
    await everyWidth('mapa-escopo', 'O cartão do mapa, com o escopo e o botão Pintar', () => sunMapCard(m), 'Mapa', async (width) => {
      // Neither label wraps, the tick sits beside the text, and from 768 px "Pintar" is on the row of the two parts.
      for (const name of ['Todo o mapa', 'Onde eu pintar']) {
        const part = (await m.getByRole('radio', { name }).boundingBox())!;
        expect(part.height, `"${name}" is one line`).toBeLessThan(50);
      }
      const on = (await m.getByRole('radio', { name: 'Onde eu pintar' }).boundingBox())!;
      const whole = (await m.getByRole('radio', { name: 'Todo o mapa' }).boundingBox())!;
      expect(Math.abs(whole.width - on.width), 'the two parts of the scope are one width').toBeLessThanOrEqual(1);
      const paint = (await m.getByRole('button', { name: 'Pintar luz do sol no mapa' }).boundingBox())!;
      if (width >= 768) {
        expect(Math.abs(paint.y - on.y), `"Pintar" beside the scope at ${width}: on ${JSON.stringify(on)}, paint ${JSON.stringify(paint)}`).toBeLessThan(8);
      }
    });

    // Paint mode: the tools, "Pronto" and the count; "Próximo turno" waits.
    await m.getByRole('button', { name: 'Pintar luz do sol no mapa' }).click();
    await expect(sunPaintStatus(m)).toHaveText(`Pintando luz do sol · ${LIT.length} quadrados`);
    await everyWidth('mapa-pintando', 'O cartão do mapa em modo de pintura', () => sunMapCard(m), 'Mapa');
    await m.getByRole('button', { name: 'Pronto: sair da pintura da luz do sol' }).click();
    await expect(m.getByRole('button', { name: 'Pintar luz do sol no mapa' })).toBeVisible();
  } finally {
    await t.done();
  }
}

for (const [colorScheme, theme] of [['light', 'claro'], ['dark', 'escuro']] as const) {
  test(`a luz do sol no combate passa no axe e nas conferências de layout no tema ${theme}: o interruptor, o aviso do NPC, o escopo e a pintura, em 390, 768 e 1280`, { tag: ['@a11y', '@RN-20', '@RN-29'] }, async ({ browser }) => {
    test.setTimeout(400_000);
    await scanSunlightScreens(browser, colorScheme);
  });
}

/** The move outside a combat that a trap stops (#1628). */
async function scanTrapStopScreen(browser: Browser, who: 'player' | 'master', colorScheme: 'light' | 'dark', width: number): Promise<void> {
  await trapStopOutside(browser, who, colorScheme, width, (page, what) => expectScreenPasses(page, `${what} (${colorScheme}, ${width}px)`));
}

test('o movimento do jogador que uma armadilha para fora do combate passa no axe e nas conferências de layout no tema escuro, no celular', { tag: ['@a11y', '@MR-035', '@RN-10'] }, async ({ browser }) => {
  await scanTrapStopScreen(browser, 'player', 'dark', 390);
});

test('o movimento do mestre que uma armadilha para fora do combate passa no axe e nas conferências de layout no tema claro, no desktop', { tag: ['@a11y', '@MR-035', '@RN-10'] }, async ({ browser }) => {
  await scanTrapStopScreen(browser, 'master', 'light', 1280);
});

/** "Sair sem salvar?" over the map editor (#1641, a computer only: a phone has no editor), and "Mudar a grade?" on the
 * grid page of a painted map (#1639), at 390 and 1280. */
async function scanLossQuestions(browser: Browser, colorScheme: 'light' | 'dark'): Promise<void> {
  const masterContext = await newSignedInContext(browser, 'Mestre Teste', { colorScheme, viewport: sizeOf(1280), ...featShotScale });
  const playerContext = await newSignedInContext(browser, 'Jogador Teste');
  try {
    const m = await masterContext.newPage();
    await m.goto('/');
    const table = await tableForMaps(m, await playerContext.newPage(), `Acessibilidade perdas ${Date.now()}`);
    const image = await uploadImageRPC(m, table.campaignId, 'Mapa', await canvasPng(m, 1200, 800, 'Mapa'));
    const mapId = await createMapRPC(m, table.campaignId, 'Vale Seco', image);
    await createPointRPC(m, table.campaignId, mapId, { kind: 'BATTLE', name: 'Fosso escondido', xBp: 4000, yBp: 6000 });
    await setGridRPC(m, table.campaignId, mapId, 20);
    const painted = await callRPC(m, 'meurpg.maps.v1.MapService/PaintMapCells', {
      campaignId: table.campaignId,
      mapId,
      layer: 'MAP_LAYER_WALL',
      value: 1,
      squares: [{ col: 2, row: 2 }],
    });
    expect(painted.ok(), await painted.text()).toBeTruthy();

    await open(m, editorRoute(table.campaignId, mapId));
    await m.getByRole('button', { name: /^Fosso escondido, Batalha/ }).click();
    await m.getByRole('textbox', { name: 'Nome', exact: true }).fill('Fosso escondido na trilha');
    await m.getByRole('link', { name: 'Voltar para a campanha' }).click();
    const ask = m.getByRole('dialog', { name: 'Sair sem salvar?' });
    await expect(ask.getByRole('button', { name: 'Sair e descartar' })).toBeEnabled();
    await expectScreenPasses(m, `Sair sem salvar? no editor do mapa (${colorScheme}, 1280px)`);
    await shootFeat(m, '1641-editor-do-mapa', 1280, colorScheme);
    await ask.getByRole('button', { name: 'Sair e descartar' }).click();
    await expect(ask).toBeHidden();

    for (const width of [390, 1280]) {
      await m.setViewportSize(sizeOf(width));
      await open(m, `/campaigns/${table.campaignId}/maps/${mapId}/grid`);
      await m.getByLabel('Quadrados de 1,5 m na largura').fill('21');
      await m.getByRole('button', { name: 'Salvar grade' }).click();
      await expect(m.getByRole('heading', { name: 'Mudar a grade?' })).toBeFocused();
      await expect(m.getByRole('button', { name: 'Apagar e mudar a grade' })).toBeEnabled();
      await expectScreenPasses(m, `Grade do mapa, Mudar a grade? (${colorScheme}, ${width}px)`);
      await shootFeat(m, '1639-grade-pergunta', width, colorScheme);
    }
  } finally {
    await masterContext.close();
    await playerContext.close();
  }
}

for (const [colorScheme, theme] of [['light', 'claro'], ['dark', 'escuro']] as const) {
  test(`as perguntas antes de perder o que foi digitado ou pintado passam no axe e nas conferências de layout no tema ${theme}`, { tag: ['@a11y', '@MR-008', '@RN-25'] }, async ({ browser }) => {
    test.setTimeout(180_000);
    await scanLossQuestions(browser, colorScheme);
  });
}

// The two halves of the phone's map card (#1645): one height and one width in one row, "Mover" at the left; the same surface, border and
// label colour; the label and the icon at least 8px inside the border. The boxes of the two are returned.
async function expectEqualHalves(move: Locator, search: Locator) {
  const [go, find] = [(await move.boundingBox())!, (await search.boundingBox())!];
  expect(Math.abs(go.height - find.height), 'one height').toBeLessThanOrEqual(0.5);
  expect(go.height, '"Mover" is at least 48 px high').toBeGreaterThanOrEqual(48);
  expect(Math.abs(go.width - find.width), 'two equal halves').toBeLessThanOrEqual(1);
  expect(Math.abs(go.y - find.y), 'one row').toBeLessThanOrEqual(1);
  expect(go.x + go.width, '"Mover" is at the left').toBeLessThan(find.x);
  const look = (button: Locator) =>
    button.evaluate((el) => {
      const style = getComputedStyle(el);
      return { surface: style.backgroundColor, border: style.borderTopColor, width: style.borderTopWidth, label: style.color };
    });
  expect(await look(search), 'the two halves look the same').toEqual(await look(move));
  for (const [button, label] of [[move, '.pm__label'], [search, '.mdc-button__label']] as const) {
    const box = (await button.boundingBox())!;
    for (const part of [button.locator(label), button.locator('mat-icon')]) {
      const inner = (await part.boundingBox())!;
      const free = Math.min(inner.x - box.x, inner.y - box.y, box.x + box.width - (inner.x + inner.width), box.y + box.height - (inner.y + inner.height));
      expect(free, `${label} and the icon are 8px inside the border`).toBeGreaterThanOrEqual(8);
    }
  }
  return [go, find] as const;
}

// MR-012, RN-10 (#1645): the player's map card on a phone with no scene open: the line that says who moves, "Mover Pensantus" and
// "Procurar armadilhas" in two equal halves of one row, the light under them, the view with the map and the notices of 8 s. E2E_SHOTS_DIR, when set,
// also saves the screenshots (feat-options-support.ts).
async function scanPhoneMapCardScreens(browser: Browser, colorScheme: 'light' | 'dark'): Promise<void> {
  const width = 390;
  const master = await browser.newContext({ storageState: authStatePath('Mestre Teste'), colorScheme, viewport: sizeOf(width) });
  const player = await browser.newContext({ storageState: authStatePath('Jogador Teste'), colorScheme, viewport: sizeOf(width), ...featShotScale });
  const m = await master.newPage();
  const p = await player.newPage();
  const where = `(${colorScheme}, ${width}px)`;
  let campaignId = '';
  try {
    await Promise.all([m.goto('/'), p.goto('/')]);
    const table = await tableForScenes(m, p, `Acessibilidade cartão do mapa ${Date.now()}`, false);
    campaignId = table.campaignId;
    await setGridRPC(m, campaignId, table.mapId, 24);
    const fog = await callRPC(m, 'meurpg.maps.v1.MapService/SetMapFog', { campaignId, mapId: table.mapId, fogEnabled: true, baseLight: 'LIGHT_LEVEL_BRIGHT' });
    expect(fog.ok(), await fog.text()).toBeTruthy();
    const switchTo = async (enabled: boolean) => {
      const res = await callRPC(m, 'meurpg.maps.v1.MapService/SetMapPlayersMove', { campaignId, mapId: table.mapId, enabled });
      expect(res.ok(), await res.text()).toBeTruthy();
    };
    const card = p.getByRole('region', { name: /^Mapa ·/ });
    const move = card.getByRole('button', { name: 'Mover Pensantus', exact: true });
    const search = card.getByRole('button', { name: 'Procurar armadilhas' });
    const judge = async (screen: string, what: string) => {
      await expectScreenPasses(p, `${what} ${where}`);
      if (await card.isVisible()) {
        await card.scrollIntoViewIfNeeded();
      }
      await shootFeat(p, `1645-${screen}`, width, colorScheme);
    };

    await p.goto(`/campaigns/${campaignId}/session`);
    await expect(card.getByText('O mestre move os tokens agora.')).toBeVisible();
    await expect(card.getByRole('button', { name: /Luz que você carrega/ })).toBeVisible();
    await expect(move).toHaveCount(0);
    const alone = (await search.boundingBox())!;
    await judge('chave-desligada', 'O cartão do mapa, o mestre move os tokens');

    await switchTo(true);
    await expect(card.getByText('O mestre liberou: agora você move Pensantus.').first()).toBeVisible();
    await judge('liberou', 'O cartão do mapa, o mestre liberou');
    // A page opened with the switch on has the usual line.
    await p.reload();
    await expect(card.getByText('Use “Mover Pensantus”. Os outros ficam com o mestre.')).toBeVisible();
    await judge('mover', 'O cartão do mapa com "Mover Pensantus"');

    // Two equal halves of 48 px, side by side and alike; the search keeps its place and size with the other absent.
    const [go, find] = await expectEqualHalves(move, search);
    expect(Math.round(go.height), '"Mover" is 48 px high').toBe(48);
    expect(Math.abs(find.x - alone.x) + Math.abs(find.width - alone.width), 'the search keeps its half').toBeLessThanOrEqual(2);

    await move.click();
    const title = p.getByRole('heading', { level: 1, name: 'Mover Pensantus' });
    await expect(title).toBeVisible();
    await judge('vista', 'A vista "Mover Pensantus"');
    // A short phone: the title is for a screen reader, the map and the dock still fit with no scroll.
    await p.setViewportSize({ width: 390, height: 640 });
    await expect(p.getByRole('button', { name: 'Mover Pensantus', exact: true })).toBeInViewport({ ratio: 1 });
    await expectScreenPasses(p, `A vista "Mover Pensantus" num celular baixo ${where}`);
    await p.setViewportSize(sizeOf(width));
    await switchTo(false);
    await expect(title).toBeHidden();
    await expect(card.getByText('O mestre voltou a mover os tokens.').first()).toBeVisible();
    await judge('voltou', 'O cartão do mapa, o mestre voltou a mover os tokens');
  } finally {
    await endOpenSessionRPC(m, campaignId);
    await master.close();
    await player.close();
  }
}

for (const [colorScheme, theme] of [['light', 'claro'], ['dark', 'escuro']] as const) {
  test(`o cartão do mapa do jogador com "Mover" passa no axe e nas conferências de layout no tema ${theme}, no celular`, { tag: ['@a11y', '@MR-012', '@RN-10'] }, async ({ browser }) => {
    test.setTimeout(240_000);
    await scanPhoneMapCardScreens(browser, colorScheme);
  });
}

// MR-012, RN-10: the states of the view "Mover Pensantus" on a phone: a map with no grid, the image's row and the group check's card
// above it, the move that was made, the one that ended after the view closed (said by the map's card) and the server's refusal.
async function scanMovingViewScreens(browser: Browser, colorScheme: 'light' | 'dark'): Promise<void> {
  const width = 390;
  const master = await browser.newContext({ storageState: authStatePath('Mestre Teste'), colorScheme, viewport: sizeOf(1280) });
  const player = await browser.newContext({ storageState: authStatePath('Jogador Teste'), colorScheme, viewport: sizeOf(width) });
  const m = await master.newPage();
  const p = await player.newPage();
  const where = `(${colorScheme}, ${width}px)`;
  let campaignId = '';
  try {
    await Promise.all([m.goto('/'), p.goto('/')]);
    const table = await tableForScenes(m, p, `Acessibilidade vista de mover ${Date.now()}`, false);
    campaignId = table.campaignId;
    await setGridRPC(m, campaignId, table.mapId, 24);
    const switchTo = async (mapId: string, enabled: boolean) => {
      const res = await callRPC(m, 'meurpg.maps.v1.MapService/SetMapPlayersMove', { campaignId, mapId, enabled });
      expect(res.ok(), await res.text()).toBeTruthy();
    };
    await switchTo(table.mapId, true);
    // A second map, never given a grid.
    const picture = await uploadImageRPC(m, campaignId, 'Vau', await canvasPng(m, 1200, 800, 'Vau'));
    const bare = await createMapRPC(m, campaignId, 'Vau sem grade', picture);
    await revealMapRPC(m, campaignId, bare);
    await placeTokenRPC(m, campaignId, bare, table.characterId, 2500, 7000);
    await switchTo(bare, true);
    await setCurrentMapRPC(m, campaignId, bare);

    const card = p.getByRole('region', { name: /^Mapa ·/ });
    const move = card.getByRole('button', { name: 'Mover Pensantus', exact: true });
    const view = p.locator('app-moving-view');
    const title = p.getByRole('heading', { level: 1, name: 'Mover Pensantus' });
    const right = view.getByRole('button', { name: 'Um quadrado para a direita' });
    const go = view.getByRole('button', { name: 'Mover Pensantus', exact: true });

    await openSessionPage(p, campaignId);
    await move.click();
    await expect(view.getByText('Este mapa não tem grade: peça ao mestre para mover Pensantus.')).toBeVisible();
    await expect(right).toHaveCount(0);
    await expectScreenPasses(p, `A vista, um mapa sem grade ${where}`);

    // The master goes back to the map with the grid: the view closes.
    await setCurrentMapRPC(m, campaignId, table.mapId);
    await expect(title).toBeHidden();
    await expect(p.locator('#session-map-heading')).toContainText('Estrada do Vale');
    await move.click();
    await expect(right).toBeVisible();

    // An image shown after the view opened is a row over it.
    await showImageRPC(m, campaignId, picture);
    const news = p.getByRole('button', { name: /O mestre está mostrando uma imagem/ });
    await expect(news).toBeVisible();
    await expectScreenPasses(p, `A vista, a linha da imagem ${where}`);

    // The master asks for a check: its sheet opens over the view, and the card stays above it once the sheet is put away.
    await openSessionPage(m, campaignId);
    await m.getByRole('button', { name: 'Pedir teste em grupo' }).click();
    const ask = m.getByTestId('group-ask');
    await ask.getByLabel('Teste', { exact: true }).selectOption({ label: 'Furtividade' });
    await ask.getByLabel(/^CD \(/).fill('13');
    await ask.getByRole('button', { name: 'Pedir o teste' }).click();
    const sheet = p.getByRole('dialog');
    await expect(sheet.getByText('O mestre pede um teste de Furtividade.')).toBeVisible();
    await p.keyboard.press('Escape');
    await expect(sheet).toHaveCount(0);
    const roll = p.getByRole('button', { name: 'Rolar o teste' });
    await expect(roll).toBeVisible();
    await expect(news).toBeVisible();
    expect((await roll.boundingBox())!.y, "the check's card is above the view").toBeLessThan((await title.boundingBox())!.y);
    await expectScreenPasses(p, `A vista, o cartão do teste em grupo acima ${where}`);

    await right.click();
    await go.click();
    await expect(view.getByRole('status').filter({ hasText: 'Pensantus andou 1' })).toBeVisible();
    await expectScreenPasses(p, `A vista, o personagem andou ${where}`);

    // The answer of the next move is held until the view is closed: the map's card says how it ended.
    const moveCall = '**/meurpg.maps.v1.MapService/MoveMapTokens';
    let answer!: () => void;
    const held = new Promise<void>((resolve) => (answer = resolve));
    await p.route(moveCall, async (route) => {
      const response = await route.fetch();
      await held;
      await route.fulfill({ response });
    });
    await right.click();
    await go.click();
    await expect(view.getByRole('button', { name: 'Movendo Pensantus…' })).toBeVisible();
    await view.getByRole('button', { name: 'Voltar à sessão' }).click();
    await expect(title).toBeHidden();
    answer();
    await expect(p.locator('app-late-move .mr-notice').filter({ hasText: 'Pensantus andou 1' })).toBeVisible();
    await expectScreenPasses(p, `O cartão do mapa, o movimento que terminou depois ${where}`);
    await p.unroute(moveCall);

    // The server's own refusal: the page's next reads of the map are lost, so the view does not learn that the switch went off.
    await move.click();
    await expect(right).toBeVisible();
    await p.route('**/meurpg.maps.v1.MapService/GetMap', (route) => route.abort());
    await switchTo(table.mapId, false);
    await right.click();
    await go.click();
    await expect(view.getByRole('alert').filter({ hasText: 'O mestre voltou a mover os tokens.' })).toBeVisible();
    await expectScreenPasses(p, `A vista, o servidor recusa o movimento ${where}`);
  } finally {
    await endOpenSessionRPC(m, campaignId);
    await master.close();
    await player.close();
  }
}

for (const [colorScheme, theme] of [['light', 'claro'], ['dark', 'escuro']] as const) {
  test(`os estados da vista "Mover" do jogador passam no axe e nas conferências de layout no tema ${theme}, no celular`, { tag: ['@a11y', '@MR-012', '@RN-10'] }, async ({ browser }) => {
    test.setTimeout(240_000);
    await scanMovingViewScreens(browser, colorScheme);
  });
}

test('o cartão do mapa do jogador mantém as duas metades iguais com um nome longo, a 320 e a 390', { tag: ['@a11y', '@MR-012', '@RN-10'] }, async ({ browser }) => {
  test.setTimeout(180_000);
  const master = await browser.newContext({ storageState: authStatePath('Mestre Teste'), viewport: sizeOf(390) });
  const player = await browser.newContext({ storageState: authStatePath('Jogador Teste'), viewport: sizeOf(390) });
  const m = await master.newPage();
  const p = await player.newPage();
  const name = 'Brisa da Montanha Azul';
  let campaignId = '';
  try {
    await Promise.all([m.goto('/'), p.goto('/')]);
    const table = await tableForScenes(m, p, `Acessibilidade cartão do mapa, nome longo ${Date.now()}`, false, {}, { ...pensantus, name });
    campaignId = table.campaignId;
    await setGridRPC(m, campaignId, table.mapId, 24);
    const res = await callRPC(m, 'meurpg.maps.v1.MapService/SetMapPlayersMove', { campaignId, mapId: table.mapId, enabled: true });
    expect(res.ok(), await res.text()).toBeTruthy();
    await p.goto(`/campaigns/${campaignId}/session`);
    const card = p.getByRole('region', { name: /^Mapa ·/ });
    const move = card.getByRole('button', { name: `Mover ${name}`, exact: true });
    const search = card.getByRole('button', { name: 'Procurar armadilhas' });
    for (const width of [320, 390]) {
      await p.setViewportSize(sizeOf(width));
      await expect(move).toBeVisible();
      await expectEqualHalves(move, search);
      const icon = (await move.locator('mat-icon').boundingBox())!;
      expect([Math.round(icon.width), Math.round(icon.height)], `o ícone de "Mover" inteiro a ${width}px`).toEqual([18, 18]);
      expect(await p.evaluate(() => document.documentElement.scrollWidth - window.innerWidth), `rolagem lateral a ${width}px`).toBeLessThanOrEqual(0);
    }
  } finally {
    await endOpenSessionRPC(m, campaignId);
    await master.close();
    await player.close();
  }
});

for (const [colorScheme, width, place] of [
  ['light', 1280, 'no tema claro, no desktop'],
  ['dark', 1280, 'no tema escuro, no desktop'],
] as const) {
  test(`a ação marcada "Pela audição ou pelo olfato" passa no axe e nas conferências de layout ${place}`, { tag: ['@a11y', '@MR-036'] }, async ({ browser }) => {
    test.setTimeout(240_000);
    await scanLight(browser, ['form'], colorScheme, width);
  });
}
