import { expect, type Browser, type Locator, type Page } from '@playwright/test';
import { test } from './diagnostics';
import { expectLoaded } from './loaded';
import { diceTable, openDice, stepModifier } from './free-dice-support';
import { chooseReaders, lineOf, messageBoxOf, openConversaTable, say } from './conversa-support';
import {
  openChatTab,
  openSheetTab,
  endOpenSessionRPC,
  endSessionRPC,
  openRolls,
  openSessionPage,
  showMapTool,
  showMasterTab,
  startSessionRPC,
  tableWithPensantus,
  openSessionMenu,
  clickStartCombat,
  startTheatreFightRPC,
} from './live-session-support';
import { canvasPng, setCurrentMapRPC, uploadImageRPC } from './maps-support';
import {
  adjustVitalsRPC,
  beginAttackCombatRPC,
  combatRPC,
  getEncounterRPC,
  startEncounterRPC,
  passTurnsTo,
  passTurnsToAndWait,
  pensantusCasting,
  tableForCombat,
  toren,
  torenSheet,
} from './combat-support';
import {
  addActionRPC,
  attachTwoImagesRPC,
  getOpenSceneRPC,
  openSceneOnlyToRPC,
  openSceneRPC,
  rollSceneRPC,
  sceneActionIdsRPC,
  setAttemptsRPC,
  setMayJoinRPC,
  setSceneImagesRPC,
  setShowDcRPC,
  tableForScenes,
} from './scene-support';
import { createCapitaoRPC, createMiraRPC, playedCombatRPC, putOnStageRPC, uploadPortrait } from './stage-support';
import { beginFogCombat, tableForFog } from './fog-support';
import { authStatePath, callRPC, newSignedInContext, openActionTab, viaTargetList, pensantus } from './support';
import { rollsTable, vex } from './combat-rolls-support';
import { alliedTable, closeSheet, contestRPC, idOf, typeD20 } from './contests-support';
import { concentrationOutside, trapResistanceOutside } from './concentration-support';
import { trapRPC } from './trap-support';
import { addCharacterEffectRPC } from './effects-support';
import { setTableRulesRPC } from './table-rules-support';
import {
  CIPHER,
  SEQUENCE,
  closePuzzleRPC,
  createCipherRPC,
  createLightsRPC,
  createLockRPC,
  createPillarsRPC,
  createRiddleRPC,
  createSequenceRPC,
  endTable,
  moveRPC,
  playSequenceRPC,
  pickPuzzleAction,
  puzzleRoute,
  releaseHintRPC,
  revealClueRPC,
  sceneClueRPC,
  secondPlayer as puzzlesSecondPlayer,
  setDiceModeRPC,
  showPuzzleRPC,
  solveByThePathRPC,
  tableForPuzzles,
  trapPointRPC,
} from './puzzles-support';
import { beginTheatreRPC, fallProneRPC, secondPlayer, startTheatreRPC, theatreTable, torenTurn } from './theatre-support';
import { readyAttackRPC, readiedOf, readyRPC } from './ready-support';
import { pickRadio } from './move-support';
import { openOrderRow } from './combat-layout';
import { brisa, brisaSheet, dalila, dalilaSheet } from './combat-support';
import { featShotScale } from './feat-options-support';
import {
  appDiceFlow,
  cutFailureFlow,
  hiddenFlow,
  hideAfterRollFlow,
  lateAnswerFlow,
  loadingFlow,
  longNameFlow,
  nobodySeesFlow,
  noBonusFlow,
  noSceneFlow,
  passFlow,
  physicalDiceFlow,
  refusalsFlow,
  sheetFlow,
  stageMenuFlow,
  twoBardsFlow,
} from './npc-check-flows';
import { npcShotScale, npcTable, shootNpc, type NpcOptions, type NpcTable, type NpcView } from './npc-check-support';
import { waitForEncounterRevision } from './revision-support';
import { chooseRow, openTvPanel, rollForTableRPC, tvRoute } from './table-screen-support';
import { expectScreenPasses, open, sizeOf } from './a11y-support';
import { scanLight } from './light-walks';

/** One message of a Connect stream: its flags (2 ends the stream), its length and its JSON. */
function envelope(flags: number, message: object): Buffer {
  const body = Buffer.from(JSON.stringify(message));
  const head = Buffer.alloc(5);
  head.writeUInt8(flags, 0);
  head.writeUInt32BE(body.length, 1);
  return Buffer.concat([head, body]);
}

/**
 * Makes the page's live stream end twice in a row because a newer stream replaced it (`ready`, then `unavailable` with
 * the `STREAM_REPLACED` reason), and leaves the next try without an answer: the page stays reconnecting, saying why.
 * The server's own cap is not used, so the screen does not depend on how many streams other tests hold.
 */
async function replaceStreamTwice(page: Page): Promise<void> {
  const replaced = Buffer.concat([
    envelope(0, { ready: {} }),
    envelope(2, {
      error: {
        code: 'unavailable',
        message: 'replaced',
        // GameSessionBlocked { reason: STREAM_REPLACED }, in protobuf.
        details: [{ type: 'meurpg.play.v1.GameSessionBlocked', value: Buffer.from([0x08, 0x04]).toString('base64') }],
      },
    }),
  ]);
  let served = 0;
  await page.route('**/meurpg.play.v1.PlayService/WatchGameSession', async (route) => {
    served++;
    if (served <= 2) {
      await route.fulfill({ status: 200, contentType: 'application/connect+json', body: replaced });
    }
  });
}

/**
 * The live session's screens (Etapa 5): the session page for the master and
 * for the player, the adjust sheet open (a dialog on the desktop, a bottom
 * sheet on the phone), and the link opened by someone who isn't in the
 * campaign. The session page keeps a stream open, so these wait for the
 * page's own "Ao vivo" instead of `networkidle`.
 */
async function scanLiveSessionScreens(browser: Browser, colorScheme: 'light' | 'dark', width: number): Promise<void> {
  test.setTimeout(90_000);
  const options = { colorScheme, viewport: { width, height: 900 } };
  const master = await browser.newContext({ ...options, storageState: authStatePath('Mestre Teste') });
  const player = await browser.newContext({ ...options, storageState: authStatePath('Jogador Teste') });
  const masterPage = await master.newPage();
  const playerPage = await player.newPage();
  const suffix = `(${colorScheme}, ${width}px)`;
  try {
    await masterPage.goto('/');
    await playerPage.goto('/');
    const { campaignId } = await tableWithPensantus(masterPage, playerPage, `Acessibilidade ao vivo ${Date.now()}`);
    const sessionId = await startSessionRPC(masterPage, campaignId);

    await openSessionPage(masterPage, campaignId, 'grupo');
    await expectScreenPasses(masterPage, `Sessão, mestre ${suffix}`);

    await masterPage.getByRole('button', { name: 'Ajustar Pensantus' }).click();
    await expect(masterPage.getByRole('dialog', { name: 'Ajustar Pensantus' })).toBeVisible();
    // Scan the sheet once it's in place: mid-animation, its text is still
    // fading in, and axe would measure the contrast of a half-drawn frame.
    await masterPage.waitForFunction(() => document.getAnimations().every((a) => a.playState !== 'running'));
    await expectScreenPasses(masterPage, `Ajustar PV ${suffix}`);
    await masterPage.getByRole('button', { name: 'Cancelar' }).click();

    await openSessionPage(playerPage, campaignId);
    await expectScreenPasses(playerPage, `Sessão, jogador ${suffix}`);
    // The numbers are in "Ficha" (a tab of the rail from 1024 px, a panel on a phone).
    await openSheetTab(playerPage);
    await expect(playerPage.getByRole('region', { name: 'Pensantus' })).toBeVisible();
    await expectScreenPasses(playerPage, `Ficha na sessão, jogador ${suffix}`);

    // The stream keeps being replaced: the bar under the header says so, on the phone too.
    await replaceStreamTwice(playerPage);
    await openSessionPage(playerPage, campaignId);
    await expect(
      playerPage.getByText('O MeuRPG está aberto em muitas páginas suas. Feche uma delas para esta continuar ao vivo.'),
    ).toBeVisible();
    await expectScreenPasses(playerPage, `Sessão com a página substituída ${suffix}`);
    await playerPage.unrouteAll({ behavior: 'ignoreErrors' });

    // A campaign Jogador Teste isn't in: the link says to ask for an invite.
    const closed = await callRPC(masterPage, 'meurpg.campaigns.v1.CampaignService/CreateCampaign', {
      name: `Mesa fechada ${Date.now()}`,
      xpMode: 'XP_MODE_ENEMIES',
    });
    await playerPage.goto(`/campaigns/${(await closed.json()).campaign.id}/session`);
    await expect(playerPage.getByRole('heading', { level: 1, name: 'Peça um convite ao mestre' })).toBeVisible();
    await expectScreenPasses(playerPage, `Sessão sem acesso ${suffix}`);

    await endSessionRPC(masterPage, campaignId, sessionId);
  } finally {
    await master.close();
    await player.close();
  }
}

test('as telas da sessão ao vivo passam no axe no tema claro, no desktop', { tag: ['@a11y', '@MR-012'] }, async ({ browser }) => {
  await scanLiveSessionScreens(browser, 'light', 1280);
});

test('as telas da sessão ao vivo passam no axe no tema escuro, no celular', { tag: ['@a11y', '@MR-012'] }, async ({ browser }) => {
  await scanLiveSessionScreens(browser, 'dark', 390);
});

/** The dice settings (RN-18): the master's "Dados" panel and the player's
 * "Como você rola os dados", as a choice and locked (the master decided). */
async function scanDiceScreens(browser: Browser, colorScheme: 'light' | 'dark', width: number): Promise<void> {
  const viewport = { width, height: 900 };
  const master = await browser.newContext({ storageState: authStatePath('Mestre Teste'), colorScheme, viewport, ...featShotScale });
  const player = await browser.newContext({ storageState: authStatePath('Jogador Teste'), colorScheme, viewport });
  const masterPage = await master.newPage();
  const playerPage = await player.newPage();
  try {
    await masterPage.goto('/');
    await playerPage.goto('/');
    const { campaignId } = await tableWithPensantus(masterPage, playerPage, `Acessibilidade dados ${Date.now()}`);
    const suffix = `(${colorScheme}, ${width}px)`;
    await open(masterPage, `/campaigns/${campaignId}/setup`);
    await expectScreenPasses(masterPage, `Campanha com Dados, mestre ${suffix}`);
    await open(playerPage, `/campaigns/${campaignId}`);
    await expectScreenPasses(playerPage, `Campanha com Como você rola os dados, jogador ${suffix}`);

    const set = await callRPC(masterPage, 'meurpg.campaigns.v1.CampaignService/SetCampaignDiceMode', { campaignId, mode: 'DICE_MODE_APP' });
    expect(set.ok()).toBeTruthy();
    await open(masterPage, `/campaigns/${campaignId}/setup`);
    await expectScreenPasses(masterPage, `Campanha com Dados, todos no app, mestre ${suffix}`);
    await open(playerPage, `/campaigns/${campaignId}`);
    await expectScreenPasses(playerPage, `Como você rola os dados, decidido pelo mestre ${suffix}`);
  } finally {
    await master.close();
    await player.close();
  }
}

test('as configurações de dados passam no axe no tema claro, no desktop', { tag: ['@a11y', '@RN-18'] }, async ({ browser }) => {
  await scanDiceScreens(browser, 'light', 1280);
});

test('as configurações de dados passam no axe no tema escuro, no celular', { tag: ['@a11y', '@RN-18'] }, async ({ browser }) => {
  await scanDiceScreens(browser, 'dark', 390);
});

/**
 * The RP scenes (Etapa 7, MR-015; E7-01 to E7-05): the point panel with its
 * actions (the list, the add form, the DC error, the empty state, the full
 * list; on a computer), the master's "Cena de RP" and the picker, the open
 * scene with its rolls, and the player's scene block, roll sheet in each of
 * its states (how, typed, the number out of 1 to 20, the result), the rolled
 * row and the page without a scene. The rolls of the master's screen are made
 * through the API so the screens are the same on every run.
 */
async function scanSceneScreens(browser: Browser, colorScheme: 'light' | 'dark', width: number): Promise<void> {
  const viewport = { width, height: width >= 768 ? 900 : 844 };
  const master = await browser.newContext({ storageState: authStatePath('Mestre Teste'), colorScheme, viewport, ...featShotScale });
  const player = await browser.newContext({ storageState: authStatePath('Jogador Teste'), colorScheme, viewport });
  const m = await master.newPage();
  const p = await player.newPage();
  const where = `(${colorScheme}, ${width}px)`;
  let campaignId = '';
  try {
    await m.goto('/');
    await p.goto('/');
    const table = await tableForScenes(m, p, `Acessibilidade cenas ${Date.now()}`);
    campaignId = table.campaignId;
    await attachTwoImagesRPC(m, table, table.cartId);

    // The editor is for a computer: a phone has the lists of points instead.
    if (width >= 768) {
      await open(m, `/campaigns/${campaignId}/maps/${table.mapId}`);
      await m.getByRole('button', { name: /^A carroça tombada, Cena de RP/ }).click();
      await expect(m.getByRole('heading', { name: 'Ações da cena' })).toBeVisible();
      await expectScreenPasses(m, `Ações da cena no ponto ${where}`);
      await expect(m.getByRole('heading', { name: 'Imagens da cena' })).toBeVisible();
      await m.getByRole('heading', { name: 'Imagens da cena' }).scrollIntoViewIfNeeded();
      await expectScreenPasses(m, `Imagens da cena no ponto, com duas imagens ${where}`);
      await m.getByRole('button', { name: 'Adicionar ação' }).click();
      await expect(m.getByRole('form', { name: 'Nova ação' })).toBeVisible();
      await expectScreenPasses(m, `Nova ação ${where}`);
      await m.getByLabel('CD (opcional)').fill('31');
      await m.getByRole('form', { name: 'Nova ação' }).getByRole('button', { name: 'Adicionar ação' }).click();
      await expect(m.getByText('A CD vai de 1 a 30.')).toBeVisible();
      await expectScreenPasses(m, `Nova ação com a CD fora de 1 a 30 ${where}`);
      await m.getByRole('button', { name: 'Cancelar' }).click();
      await m.getByRole('button', { name: /^Vau do riacho, Cena de RP/ }).click();
      await expect(m.getByText('Nenhuma ação ainda')).toBeVisible();
      await expectScreenPasses(m, `Ações da cena, vazia ${where}`);
      for (let i = 0; i < 20; i++) {
        await addActionRPC(m, table, table.fordId, { key: 'skill:arcana' });
      }
      await open(m, `/campaigns/${campaignId}/maps/${table.mapId}`);
      await m.getByRole('button', { name: /^Vau do riacho, Cena de RP/ }).click();
      await expect(m.getByText('Limite de 20 ações. Remova uma para adicionar outra.')).toBeVisible();
      await expectScreenPasses(m, `Ações da cena, lista cheia ${where}`);
    }

    // The session: "Cena de RP", the picker, the open scene with its rolls.
    await openSessionPage(m, campaignId);
    await expect(m.getByRole('heading', { name: 'Cena de RP' })).toBeVisible();
    await expectScreenPasses(m, `Sessão com "Cena de RP" ${where}`);
    await m.getByRole('button', { name: 'Abrir cena', exact: true }).click();
    await expect(m.getByRole('dialog', { name: 'Abrir uma cena' })).toBeVisible();
    await m.waitForFunction(() => document.getAnimations().every((a) => a.playState !== 'running'));
    await expectScreenPasses(m, `Abrir uma cena ${where}`);
    await m.getByRole('dialog').getByText('A carroça tombada', { exact: true }).click();
    await m.getByRole('dialog').getByRole('button', { name: 'Abrir cena', exact: true }).click();
    await expect(m.getByRole('heading', { name: 'Cena: A carroça tombada' })).toBeFocused();
    // The scene's pictures, with "Mostrar aos jogadores", then one on show.
    const sceneImages = m.getByRole('region', { name: 'Imagens da cena' });
    await expect(sceneImages).toBeVisible();
    await expectScreenPasses(m, `Cena aberta com as imagens da cena ${where}`);
    await sceneImages.getByRole('button', { name: 'Mostrar Vista da carroça aos jogadores' }).click();
    await expect(sceneImages.getByText('À mostra agora')).toBeVisible();
    await expectScreenPasses(m, `Cena aberta com uma imagem à mostra ${where}`);
    await m.getByRole('button', { name: 'Parar de mostrar', exact: true }).click();
    await expect(sceneImages.getByText('À mostra agora')).toHaveCount(0);

    // The player: the block, the roll sheet in each state, the rolled row.
    await openSessionPage(p, campaignId);
    const scene = p.getByRole('region', { name: 'Cena: A carroça tombada' });
    await expect(scene).toBeVisible();
    await expectScreenPasses(p, `Cena do jogador ${where}`);
    await scene.getByRole('button', { name: 'Rolar Procurar pistas na carroça' }).click();
    const sheet = p.getByRole('dialog', { name: 'Rolar Procurar pistas na carroça' });
    await expect(sheet.getByRole('button', { name: 'Rolar no app' })).toBeVisible();
    await p.waitForFunction(() => document.getAnimations().every((a) => a.playState !== 'running'));
    await expectScreenPasses(p, `Rolar a ação, no app ${where}`);
    await sheet.getByRole('button', { name: 'Digitar o resultado' }).click();
    await expect(sheet.getByRole('heading', { name: 'Digite o resultado do dado' })).toBeVisible();
    await expectScreenPasses(p, `Rolar a ação, digitando ${where}`);
    await sheet.getByLabel(/Role 1d20 para Investigação/).fill('27');
    await expect(sheet.getByRole('alert')).toBeVisible();
    await expectScreenPasses(p, `Rolar a ação, número fora de 1 a 20 ${where}`);
    await sheet.getByLabel(/Role 1d20 para Investigação/).fill('11');
    await expect(sheet.getByRole('status').filter({ hasText: '11 + 6 = 17' })).toBeVisible();
    await expectScreenPasses(p, `Rolar a ação, número valido ${where}`);
    await sheet.getByRole('button', { name: 'Confirmar 11' }).click();
    await expect(sheet.getByText('Seu total em Investigação')).toBeVisible();
    await expectScreenPasses(p, `Rolar a ação, resultado ${where}`);
    await sheet.getByRole('button', { name: 'Voltar à cena' }).click();
    await expect(scene.getByText('Rolada')).toBeVisible();
    await expectScreenPasses(p, `Cena do jogador, uma ação rolada ${where}`);

    // The compact scene (C5-01, C6-08, C6-09): the image on show first, "Ficha" inside the session, the folds.
    await sceneImages.getByRole('button', { name: 'Mostrar Vista da carroça aos jogadores' }).click();
    await expect(p.getByRole('region', { name: 'O mestre está mostrando' })).toBeVisible();
    await p.waitForFunction(() => document.getAnimations().every((a) => a.playState !== 'running'));
    await expectScreenPasses(p, `Cena do jogador com a imagem à mostra ${where}`);
    const sheetPanel = await openSheetTab(p);
    await expect(sheetPanel.getByRole('heading', { name: 'Magias' })).toBeVisible();
    await expect(sheetPanel.getByRole('button', { name: 'Conjurar fora do combate' })).toBeVisible();
    await expectScreenPasses(p, `Ficha do jogador, ${width >= 1024 ? 'na coluna' : width >= 768 ? 'sob a cena' : 'no painel'} ${where}`);
    if (width < 768) {
      await p.getByRole('navigation', { name: 'Seções da sessão' }).getByRole('button', { name: 'Cena' }).click();
    } else if (width >= 1024) {
      await openChatTab(p);
    }
    if (width < 768) {
      // The scene's tabs (C7-07): "Ações" is open; "Mapa" shows the map card, "Ações" again for the rest of the scan.
      const sceneTabs = p.getByRole('tablist', { name: 'Seções da cena' });
      await expect(sceneTabs.getByRole('tab', { name: 'Ações' })).toHaveAttribute('aria-selected', 'true');
      await sceneTabs.getByRole('tab', { name: 'Mapa' }).click();
      await expect(p.getByRole('tabpanel', { name: 'Mapa' }).getByRole('link', { name: 'Ver mapa' })).toBeVisible();
      await expectScreenPasses(p, `Cena do jogador, aba Mapa ${where}`);
      await sceneTabs.getByRole('tab', { name: 'Ações' }).click();
    }
    const dice = p.getByRole('region', { name: 'Rolagens da mesa' });
    await dice.getByRole('button', { name: 'Rolagens da mesa' }).click();
    await expect(dice.getByRole('button', { name: 'Rolagens da mesa' })).toHaveAttribute('aria-expanded', 'true');
    await expectScreenPasses(p, `Rolagens da mesa aberta, jogador ${where}`);
    await dice.getByRole('button', { name: 'Rolagens da mesa' }).click();
    await m.getByRole('button', { name: 'Parar de mostrar', exact: true }).click();
    await expect(p.getByRole('region', { name: 'O mestre está mostrando' })).toHaveCount(0);

    // The master with the roll and one more, with and without a DC.
    const open1 = await getOpenSceneRPC(p, campaignId);
    const ids = open1.scene!.actions.map((a) => a.id);
    await rollSceneRPC(p, campaignId, ids[3], 14);
    await rollSceneRPC(p, campaignId, ids[4], 3);
    // Each roll is a chip beside its action; opening them shows the formula and the verdict.
    await openRolls(m, 3);
    await expect(m.getByText('Não passou · CD 10')).toBeVisible();
    await expect(m.getByText('Passou · CD 12')).toBeVisible();
    await expectScreenPasses(m, `Cena aberta com três rolagens ${where}`);
    // With a scene open, the points of the map say what they do with it.
    await showMapTool(m, 'Pontos');
    await expect(m.getByText('Cena aberta agora')).toBeVisible();
    await expect(m.getByRole('button', { name: 'Trocar para esta cena: Posto da guarda' })).toBeVisible();
    await expectScreenPasses(m, `Pontos do mapa com a cena aberta ${where}`);
    await showMasterTab(m, 'cena');
    await m.getByRole('button', { name: 'Trocar cena' }).click();
    await expect(m.getByRole('dialog', { name: 'Abrir uma cena' })).toBeVisible();
    await m.waitForFunction(() => document.getAnimations().every((a) => a.playState !== 'running'));
    await expectScreenPasses(m, `Trocar cena ${where}`);
    await m.getByRole('button', { name: 'Cancelar' }).click();

    // No scene: nothing extra for the player.
    await m.getByRole('button', { name: 'Fechar cena' }).click();
    await expect(p.getByRole('region', { name: 'Cena: A carroça tombada' })).toHaveCount(0);
    await expectScreenPasses(p, `Sessão do jogador sem cena ${where}`);
    await expectScreenPasses(m, `Sessão do mestre depois de fechar a cena ${where}`);
  } finally {
    if (campaignId) {
      await endOpenSessionRPC(m, campaignId);
    }
    await master.close();
    await player.close();
  }
}

/**
 * "Entrar na cena" (C7-06), the player outside a scene open to only some players: no scene card at all (the switch off), the card "Há uma
 * cena aberta" with the filled "Entrar na cena" (the switch on), and the scene after entering, under "Você entrou na cena". Toren is the
 * one outside; on a phone the scene comes in tabs.
 */
async function scanEnterSceneScreens(browser: Browser, colorScheme: 'light' | 'dark', width: number): Promise<void> {
  const viewport = { width, height: width >= 768 ? 900 : 844 };
  const master = await browser.newContext({ storageState: authStatePath('Mestre Teste'), colorScheme, viewport, ...featShotScale });
  const player = await browser.newContext({ storageState: authStatePath('Jogador Teste'), colorScheme, viewport });
  const m = await master.newPage();
  const p = await player.newPage();
  const where = `(${colorScheme}, ${width}px)`;
  let campaignId = '';
  let outsider: Awaited<ReturnType<typeof secondPlayer>> | undefined;
  try {
    await Promise.all([m.goto('/'), p.goto('/')]);
    const table = await tableForScenes(m, p, `Acessibilidade entrar na cena ${Date.now()}`);
    campaignId = table.campaignId;
    outsider = await secondPlayer(browser, m, campaignId, toren, {}, { storageState: authStatePath('E-mail Não Verificado'), colorScheme, viewport });
    const out = outsider.page;
    await openSceneOnlyToRPC(m, campaignId, table.cartId, 'Pensantus');
    await openSessionPage(out, campaignId);
    await expect(out.getByRole('region', { name: /A carroça tombada/ })).toHaveCount(0);
    await expectScreenPasses(out, `Entrar na cena, o interruptor desligado ${where}`);

    await setMayJoinRPC(m, campaignId, true);
    const card = out.getByRole('region', { name: 'A carroça tombada' });
    await expect(card.getByRole('button', { name: 'Entrar na cena' })).toBeVisible();
    await out.waitForFunction(() => document.getAnimations().every((a) => a.playState !== 'running'));
    await expectScreenPasses(out, `Entrar na cena, o cartão ${where}`);

    await card.getByRole('button', { name: 'Entrar na cena' }).click();
    await expect(out.getByRole('heading', { name: 'Cena: A carroça tombada' })).toBeFocused();
    await out.waitForFunction(() => document.getAnimations().every((a) => a.playState !== 'running'));
    await expectScreenPasses(out, `Entrar na cena, depois de entrar ${where}`);
  } finally {
    if (campaignId) {
      await endOpenSessionRPC(m, campaignId);
    }
    await outsider?.close();
    await master.close();
    await player.close();
  }
}

test('"Entrar na cena" passa no axe e nas conferências de layout no tema claro, no desktop', { tag: ['@a11y', '@MR-015', '@RN-10'] }, async ({ browser }) => {
  test.setTimeout(240_000);
  await scanEnterSceneScreens(browser, 'light', 1280);
});

test('"Entrar na cena" passa no axe e nas conferências de layout no tema escuro, no celular', { tag: ['@a11y', '@MR-015', '@RN-10'] }, async ({ browser }) => {
  test.setTimeout(240_000);
  await scanEnterSceneScreens(browser, 'dark', 390);
});

test('as cenas de RP passam no axe e nas conferências de layout no tema claro, no desktop', { tag: ['@a11y', '@MR-015'] }, async ({ browser }) => {
  test.setTimeout(240_000);
  await scanSceneScreens(browser, 'light', 1280);
});

test('as cenas de RP passam no axe e nas conferências de layout no tema escuro, no celular', { tag: ['@a11y', '@MR-015'] }, async ({ browser }) => {
  test.setTimeout(240_000);
  await scanSceneScreens(browser, 'dark', 390);
});

test('as cenas de RP passam no axe e nas conferências de layout no tema escuro, no desktop de 1024', { tag: ['@a11y', '@MR-015'] }, async ({ browser }) => {
  test.setTimeout(240_000);
  await scanSceneScreens(browser, 'dark', 1024);
});

test('as cenas de RP passam no axe e nas conferências de layout no tema claro, no celular de 320', { tag: ['@a11y', '@MR-015'] }, async ({ browser }) => {
  test.setTimeout(240_000);
  await scanSceneScreens(browser, 'light', 320);
});


// Etapa 8.6 (MR-031, MR-032): the NPC's portrait field, the master's and the
// players' stage with its larger view, and the combat highlights.
async function scanStageScreens(browser: Browser, colorScheme: 'light' | 'dark', width: number): Promise<void> {
  const viewport = { width, height: width >= 768 ? 900 : 844 };
  const master = await browser.newContext({ storageState: authStatePath('Mestre Teste'), colorScheme, viewport, ...featShotScale });
  const player = await browser.newContext({ storageState: authStatePath('Jogador Teste'), colorScheme, viewport });
  const m = await master.newPage();
  const p = await player.newPage();
  const where = `(${colorScheme}, ${width}px)`;
  let campaignId = '';
  try {
    await m.goto('/');
    await p.goto('/');
    const table = await tableForScenes(m, p, `Acessibilidade palco ${Date.now()}`);
    campaignId = table.campaignId;
    const miraImage = await uploadPortrait(m, campaignId, 'Retrato da Mira');
    const capitaoImage = await uploadPortrait(m, campaignId, 'Retrato do Capitão', '#6e8a52');
    const miraId = await createMiraRPC(m, campaignId, miraImage);
    const capitaoId = await createCapitaoRPC(m, campaignId, capitaoImage);
    const aldoId = await createMiraRPC(m, campaignId, '', 'Aldo');
    const ids = [miraId, capitaoId, aldoId];

    // The portrait field: with an image, the gallery picker, the question, and without.
    await open(m, `/campaigns/${campaignId}/characters/${miraId}/edit`);
    await expectScreenPasses(m, `Retrato do NPC ${where}`);
    await m.getByRole('button', { name: 'Trocar retrato' }).click();
    await expect(m.getByRole('dialog', { name: 'Escolher o retrato de Mira' })).toBeVisible();
    await m.waitForFunction(() => document.getAnimations().every((a) => a.playState !== 'running'));
    await expectScreenPasses(m, `Escolher o retrato ${where}`);
    await m.getByRole('dialog').getByRole('radio', { name: /Retrato do Capitão/ }).click();
    await expectScreenPasses(m, `Escolher o retrato, uma imagem escolhida ${where}`);
    await m.getByRole('dialog').getByRole('button', { name: 'Cancelar' }).click();
    await m.getByRole('button', { name: 'Remover retrato' }).click();
    await expect(m.getByText('A imagem continua na galeria.')).toBeVisible();
    await expectScreenPasses(m, `Remover o retrato, a pergunta ${where}`);
    await m.getByRole('button', { name: 'Voltar' }).click();
    await open(m, `/campaigns/${campaignId}/characters/${capitaoId}/edit`);
    await expectScreenPasses(m, `Retrato do inimigo ${where}`);
    await open(m, `/campaigns/${campaignId}/characters/${capitaoId}`);
    await expectScreenPasses(m, `Ficha do inimigo com o retrato ${where}`);

    // The stage: the master's cards and list, then the players' stage.
    await openSceneRPC(m, campaignId, table.cartId);
    await openSessionPage(m, campaignId);
    await openSessionPage(p, campaignId);
    await expect(m.getByRole('heading', { name: 'Cena: A carroça tombada' })).toBeVisible();
    await expectScreenPasses(m, `Em cena, vazio ${where}`);
    await m.getByRole('button', { name: 'Pôr em cena', exact: true }).click();
    await expect(m.getByRole('button', { name: 'Pôr em cena: Mira' })).toBeVisible();
    await m.waitForFunction(() => document.getAnimations().every((a) => a.playState !== 'running'));
    await expectScreenPasses(m, `Pôr em cena ${where}`);
    for (const name of ['Mira', 'Capitão Goblin']) {
      await m.getByRole('button', { name: `Pôr em cena: ${name}` }).click();
      await expect(m.getByRole('button', { name: `Tirar de cena: ${name}` }).or(m.getByText(`${name} entrou na cena.`).first()).first()).toBeVisible();
    }
    await m.getByRole('button', { name: width >= 768 ? 'Fechar' : 'Fechar', exact: true }).last().click();
    await m.getByRole('button', { name: 'Dar a fala a Capitão Goblin' }).click();
    await expect(m.getByRole('button', { name: 'Fala agora: Capitão Goblin está com a fala. Tirar a fala' })).toBeVisible();
    await expectScreenPasses(m, `Em cena, dois NPCs, um falando ${where}`);

    const stage = p.getByRole('group', { name: 'Em cena: Mira e Capitão Goblin' });
    await expect(stage).toBeVisible();
    await p.waitForFunction(() => document.getAnimations().every((a) => a.playState !== 'running'));
    await expectScreenPasses(p, `Palco do jogador, dois NPCs ${where}`);
    await stage.getByRole('button', { name: 'Mira (ver maior)' }).click();
    await expect(p.getByRole('heading', { name: 'Mira' })).toBeFocused();
    await p.waitForFunction(() => document.getAnimations().every((a) => a.playState !== 'running'));
    await expectScreenPasses(p, `Mira maior ${where}`);
    await p.keyboard.press('Escape');
    await expect(stage.getByRole('button', { name: 'Mira (ver maior)' })).toBeFocused();

    // Four on the stage: the grid on a phone, the row on a desktop.
    await putOnStageRPC(m, campaignId, aldoId);
    const extra = await createMiraRPC(m, campaignId, '', 'Barão Ivo');
    await putOnStageRPC(m, campaignId, extra);
    await expect(p.getByRole('group', { name: /^Em cena: .*, .* e / })).toBeVisible();
    await p.waitForFunction(() => document.getAnimations().every((a) => a.playState !== 'running'));
    await expectScreenPasses(p, `Palco do jogador, quatro NPCs ${where}`);
    await expect(m.getByText('A cena comporta 4 NPCs. Tire um para pôr outro.')).toBeVisible();
    await expectScreenPasses(m, `Em cena, quatro de quatro ${where}`);
    expect(ids).toHaveLength(3);
    await m.getByRole('button', { name: 'Fechar cena' }).click();
    await endOpenSessionRPC(m, campaignId);
    campaignId = '';
  } finally {
    if (campaignId) {
      await endOpenSessionRPC(m, campaignId);
    }
    await master.close();
    await player.close();
  }

  // The combat highlights, in a table of their own.
  const master2 = await browser.newContext({ storageState: authStatePath('Mestre Teste'), colorScheme, viewport });
  const player2 = await browser.newContext({ storageState: authStatePath('Jogador Teste'), colorScheme, viewport });
  const m2 = await master2.newPage();
  const p2 = await player2.newPage();
  let id2 = '';
  try {
    await m2.goto('/');
    await p2.goto('/');
    const table = await tableForCombat(m2, p2, `Acessibilidade destaques ${Date.now()}`, true, true);
    id2 = table.campaignId;
    const enc = await playedCombatRPC(m2, p2, table);
    await openSessionPage(m2, id2);
    await openSessionPage(p2, id2);
    await combatRPC(m2, 'EndEncounter', { campaignId: id2, encounterId: enc.id });
    await expect(m2.getByRole('region', { name: 'Destaques do combate' })).toBeVisible();
    await expect(p2.getByRole('region', { name: 'Destaques do combate' })).toBeVisible();
    await m2.waitForFunction(() => document.getAnimations().every((a) => a.playState !== 'running'));
    await p2.waitForFunction(() => document.getAnimations().every((a) => a.playState !== 'running'));
    await expectScreenPasses(m2, `Destaques do combate, o mestre ${where}`);
    await expectScreenPasses(p2, `Destaques do combate, o cartão do jogador ${where}`);
  } finally {
    if (id2) {
      await endOpenSessionRPC(m2, id2);
    }
    await master2.close();
    await player2.close();
  }
}

test('o retrato, o palco e os destaques passam no axe e nas conferências de layout no tema claro, no desktop', { tag: ['@a11y', '@MR-031', '@MR-032'] }, async ({ browser }) => {
  test.setTimeout(480_000);
  await scanStageScreens(browser, 'light', 1280);
});

test('o retrato, o palco e os destaques passam no axe e nas conferências de layout no tema escuro, no celular', { tag: ['@a11y', '@MR-031', '@MR-032'] }, async ({ browser }) => {
  test.setTimeout(480_000);
  await scanStageScreens(browser, 'dark', 390);
});

test('o retrato, o palco e os destaques passam no axe e nas conferências de layout no tema escuro, no desktop de 1024', { tag: ['@a11y', '@MR-031', '@MR-032'] }, async ({ browser }) => {
  test.setTimeout(480_000);
  await scanStageScreens(browser, 'dark', 1024);
});

test('o retrato, o palco e os destaques passam no axe e nas conferências de layout no tema claro, no celular de 320', { tag: ['@a11y', '@MR-031', '@MR-032'] }, async ({ browser }) => {
  test.setTimeout(480_000);
  await scanStageScreens(browser, 'light', 320);
});

// MR-015, MR-028, MR-031, RN-10: the master's side of who sees what in a scene: the eye of a stage NPC and of an action, "Quem está
// na cena" with the players as chips and "Os jogadores podem entrar", the menu "Mostrar" of a thumbnail, who sees the image on
// display, and the chooser of players (a sheet on a phone, a dialog from a tablet up).
async function scanSceneVisibilityScreens(browser: Browser, colorScheme: 'light' | 'dark', width: number): Promise<void> {
  const viewport = { width, height: width >= 768 ? 900 : 844 };
  const master = await browser.newContext({ storageState: authStatePath('Mestre Teste'), colorScheme, viewport, ...featShotScale });
  const player = await browser.newContext({ storageState: authStatePath('Jogador Teste'), colorScheme, viewport });
  const m = await master.newPage();
  const p = await player.newPage();
  const where = `(${colorScheme}, ${width}px)`;
  let campaignId = '';
  let toren2: Awaited<ReturnType<typeof secondPlayer>> | null = null;
  try {
    await m.goto('/');
    await p.goto('/');
    const table = await tableForScenes(m, p, `Acessibilidade quem vê ${Date.now()}`);
    campaignId = table.campaignId;
    toren2 = await secondPlayer(browser, m, campaignId, toren, torenSheet);
    const miraId = await createMiraRPC(m, campaignId);
    const capitaoId = await createCapitaoRPC(m, campaignId);
    const hall = await uploadImageRPC(m, campaignId, 'Vista do salão', await canvasPng(m, 640, 400, 'Vista do salão', '#7a5a40'));
    const cellar = await uploadImageRPC(m, campaignId, 'O porão', await canvasPng(m, 640, 400, 'O porão', '#5a4b42'));
    await setSceneImagesRPC(m, table, table.cartId, [hall, cellar]);
    await openSceneRPC(m, campaignId, table.cartId);
    await putOnStageRPC(m, campaignId, miraId);
    await putOnStageRPC(m, campaignId, capitaoId);
    await openSessionPage(m, campaignId);
    await expect(m.getByRole('heading', { name: 'Cena: A carroça tombada' })).toBeVisible();

    // The scene's chooser, then the scene open to Pensantus only, with the switch on.
    await m.getByRole('button', { name: 'Quem está na cena' }).click();
    const chooser = m.getByRole('dialog', { name: 'Quem está na cena?' });
    await expect(chooser).toBeVisible();
    await m.waitForFunction(() => document.getAnimations().every((a) => a.playState !== 'running'));
    await expectScreenPasses(m, `Quem está na cena, o seletor ${where}`);
    await chooser.getByRole('checkbox', { name: /Toren/ }).uncheck();
    await expectScreenPasses(m, `Quem está na cena, só a Pensantus ${where}`);
    await chooser.getByRole('button', { name: 'Pronto' }).click();
    await expect(m.getByText('Toren não está nesta cena.')).toBeVisible();
    await m.getByRole('switch', { name: 'Os jogadores podem entrar' }).click();
    await expect(m.getByRole('switch', { name: 'Os jogadores podem entrar' })).toHaveAttribute('aria-checked', 'true');
    await expectScreenPasses(m, `Cena aberta só para a Pensantus, entrar ligado ${where}`);

    // The eyes: a hidden NPC and a hidden action.
    await m.getByRole('button', { name: 'Esconder Capitão Goblin dos jogadores' }).click();
    await expect(m.locator('[data-stage-card]').filter({ hasText: 'Capitão Goblin' })).toContainText('Escondida dos jogadores');
    await m.getByRole('button', { name: 'Esconder Acalmar os cavalos dos jogadores' }).click();
    await expect(m.getByRole('region', { name: 'Ações e rolagens' }).locator('.sa__item').filter({ hasText: 'Acalmar os cavalos' })).toContainText('Escondida');
    await expectScreenPasses(m, `Um NPC e uma ação escondidos ${where}`);

    // "Mostrar" on a thumbnail, then who sees the image on display.
    await m.getByRole('button', { name: 'Mostrar Vista do salão para…' }).click();
    await expect(m.getByRole('menu').getByText('Mostrar “Vista do salão” para')).toBeVisible();
    await m.waitForFunction(() => document.getAnimations().every((a) => a.playState !== 'running'));
    await expectScreenPasses(m, `Mostrar para quem, o menu ${where}`);
    await m.getByRole('menuitem', { name: /Só quem está na cena/ }).click();
    await expect(m.getByText('Pensantus vê')).toBeVisible();
    await expectScreenPasses(m, `Imagem só para quem está na cena ${where}`);
    await m.getByRole('button', { name: 'Mudar quem vê' }).click();
    const viewers = m.getByRole('dialog', { name: 'Quem vê “Vista do salão”?' });
    await expect(viewers).toBeVisible();
    await m.waitForFunction(() => document.getAnimations().every((a) => a.playState !== 'running'));
    await expectScreenPasses(m, `Quem vê a imagem, o seletor ${where}`);
    await viewers.getByRole('button', { name: 'Cancelar' }).click();
    await expect(viewers).toBeHidden();
  } finally {
    await endOpenSessionRPC(m, campaignId);
    await toren2?.close();
    await master.close();
    await player.close();
  }
}

test('o quem vê da cena passa no axe e nas conferências de layout no tema claro, no desktop', { tag: ['@a11y', '@MR-015', '@MR-028', '@RN-10'] }, async ({ browser }) => {
  test.setTimeout(480_000);
  await scanSceneVisibilityScreens(browser, 'light', 1280);
});

test('o quem vê da cena passa no axe e nas conferências de layout no tema escuro, no celular', { tag: ['@a11y', '@MR-015', '@MR-028', '@RN-10'] }, async ({ browser }) => {
  test.setTimeout(480_000);
  await scanSceneVisibilityScreens(browser, 'dark', 390);
});

test('o quem vê da cena passa no axe e nas conferências de layout no tema escuro, no desktop de 1024', { tag: ['@a11y', '@MR-015', '@MR-028', '@RN-10'] }, async ({ browser }) => {
  test.setTimeout(480_000);
  await scanSceneVisibilityScreens(browser, 'dark', 1024);
});

test('o quem vê da cena passa no axe e nas conferências de layout no tema claro, no celular de 320', { tag: ['@a11y', '@MR-015', '@MR-028', '@RN-10'] }, async ({ browser }) => {
  test.setTimeout(480_000);
  await scanSceneVisibilityScreens(browser, 'light', 320);
});

/**
 * The options of the scene (Etapa 8, MR-015, RN-20; E8-13): the point panel with the DC switch off and on and the
 * attempts of each action (on a computer), the master's open scene with "Os jogadores veem a CD", the limits and
 * "Tentativa 1 de 3", "Dar mais uma tentativa" and its question in place and the status after it, and the
 * player's scene with the CD pill, "Passou"/"Não passou", the attempts that are left ("Restam 2 de 3 tentativas",
 * "Sem mais tentativas") and the page with the DC hidden. The rolls are made through the API, so the screens are
 * the same on every run.
 */
async function scanSceneOptionsScreens(browser: Browser, colorScheme: 'light' | 'dark', width: number): Promise<void> {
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
    const table = await tableForScenes(m, p, `Acessibilidade opções ${Date.now()}`);
    campaignId = table.campaignId;
    const ids = await sceneActionIdsRPC(m, table, table.cartId);
    await setAttemptsRPC(m, table, table.cartId, ids['Percepção'], 3);
    await setAttemptsRPC(m, table, table.cartId, ids['Acalmar os cavalos'], 0);

    // The editor: the switch off and on, and every action with its attempts. On a phone the map is read-only (its
    // points open nothing and the page says to edit them on a computer), so the editor is scanned at the desktop
    // widths, and the phone checks that it gets the read-only map instead.
    await open(m, `/campaigns/${campaignId}/maps/${table.mapId}`);
    const cart = m.getByRole('button', { name: /^A carroça tombada, Cena de RP/ });
    if (width < 768) {
      await expect(m.getByText('Para mudar pontos e tokens de lugar, abra o mapa no computador.')).toBeVisible();
      await expect(cart).toHaveCount(0);
    } else {
      await cart.click();
      await expect(m.getByRole('switch', { name: 'Mostrar a CD aos jogadores' })).toBeVisible();
      await expectScreenPasses(m, `Ações da cena com o interruptor da CD desligado ${where}`);
      await m.getByRole('switch', { name: 'Mostrar a CD aos jogadores' }).click();
      await expect(m.getByText('Como o jogador vê, antes e depois de rolar')).toBeVisible();
      await expectScreenPasses(m, `Ações da cena com o interruptor da CD ligado ${where}`);
      await expect(m.getByRole('status').filter({ hasText: 'Os jogadores agora veem a CD.' })).toHaveCount(1);
      await expect(m.getByText('Sem limite: o jogador rola quantas vezes quiser')).toBeVisible();
      await expectScreenPasses(m, `Ações da cena com "Sem limite" ${where}`);
    }

    // The session: the scene is open with the DC shown. The player rolls (Percepção 4 + 1 = 5, Investigação 11 + 6 = 17, Constituição 3 + 3 = 6).
    await setShowDcRPC(m, table, table.cartId, true);
    await openSceneRPC(m, campaignId, table.cartId);
    await openSessionPage(p, campaignId);
    const scene = p.getByRole('region', { name: 'Cena: A carroça tombada' });
    await expect(scene).toBeVisible();
    await expect(scene.getByText('CD 12')).toBeVisible();
    await expect(scene.getByText('Restam 3 de 3 tentativas')).toBeVisible();
    await expectScreenPasses(p, `Cena do jogador com a CD à mostra ${where}`);
    const open1 = await getOpenSceneRPC(p, campaignId);
    const actionIds = open1.scene!.actions.map((a) => a.id);
    await rollSceneRPC(p, campaignId, actionIds[3], 4);
    await rollSceneRPC(p, campaignId, actionIds[0], 11);
    await rollSceneRPC(p, campaignId, actionIds[4], 3);
    await expect(scene.getByText('Restam 2 de 3 tentativas')).toBeVisible();
    await expect(scene.getByText('Passou · CD 12')).toBeVisible();
    await expect(scene.getByText('Não passou · CD 10')).toBeVisible();
    await expect(scene.getByText('Sem mais tentativas').first()).toBeVisible();
    await expectScreenPasses(p, `Cena do jogador com Passou, Não passou e as tentativas ${where}`);

    await openSessionPage(m, campaignId);
    await expect(m.getByRole('heading', { name: 'Cena: A carroça tombada' })).toBeVisible();
    await expect(m.getByText('Os jogadores veem a CD')).toBeVisible();
    await openRolls(m, 3);
    await expect(m.getByText('Tentativa 1 de 1').first()).toBeVisible();
    await expectScreenPasses(m, `Cena aberta do mestre com os limites e as tentativas ${where}`);
    const grant = m.getByRole('button', { name: 'Dar mais uma tentativa a Pensantus em Resistir ao cheiro de fumaça' });
    await grant.click();
    const ask = m.getByRole('alertdialog', { name: 'Dar mais uma tentativa a Pensantus?' });
    await expect(ask.getByRole('button', { name: 'Voltar' })).toBeFocused();
    await expectScreenPasses(m, `Dar mais uma tentativa, a pergunta no lugar ${where}`);
    await ask.getByRole('button', { name: 'Dar mais uma tentativa' }).click();
    await expect(m.getByRole('status').filter({ hasText: 'Mais uma tentativa dada a Pensantus' })).toBeVisible();
    await expectScreenPasses(m, `Dar mais uma tentativa, depois de dar ${where}`);
    await expect(scene.getByText('Restam 1 de 1 tentativas').or(scene.getByText('1 tentativa')).first()).toBeVisible();
    await expectScreenPasses(p, `Cena do jogador com uma tentativa a mais ${where}`);

    // The DC hidden (the default): no CD and no "Passou" for the player.
    await setShowDcRPC(m, table, table.cartId, false);
    await expect(scene.getByText('CD 12')).toHaveCount(0);
    await expectScreenPasses(p, `Cena do jogador com a CD escondida ${where}`);
  } finally {
    if (campaignId) {
      await endOpenSessionRPC(m, campaignId);
    }
    await master.close();
    await player.close();
  }
}

test('as opções da cena passam no axe e nas conferências de layout no tema claro, no desktop', { tag: ['@a11y', '@MR-015'] }, async ({ browser }) => {
  test.setTimeout(300_000);
  await scanSceneOptionsScreens(browser, 'light', 1280);
});

test('as opções da cena passam no axe e nas conferências de layout no tema escuro, no celular', { tag: ['@a11y', '@MR-015'] }, async ({ browser }) => {
  test.setTimeout(300_000);
  await scanSceneOptionsScreens(browser, 'dark', 390);
});

test('as opções da cena passam no axe e nas conferências de layout no tema escuro, no desktop de 1024', { tag: ['@a11y', '@MR-015'] }, async ({ browser }) => {
  test.setTimeout(300_000);
  await scanSceneOptionsScreens(browser, 'dark', 1024);
});

test('as opções da cena passam no axe e nas conferências de layout no tema claro, no celular de 320', { tag: ['@a11y', '@MR-015'] }, async ({ browser }) => {
  test.setTimeout(300_000);
  await scanSceneOptionsScreens(browser, 'light', 320);
});


/**
 * Puzzles (Etapa 10, slice 10.15a: MR-038, RN-27, RN-10; E10-06 states 1 to 9): the master's list and the three forms, his live view of
 * each kind (the lock's solution asked for, "Recomeçar" and "Fechar" asked in place, a solved puzzle with its door) and the player's
 * notice and boards (the lights, the lock, the pillars, solved, a 7 × 7 board). `masterToo` is false on the narrowest phone, where only the
 * player's boards are the screens of the artboards (state 9).
 */
async function scanPuzzleScreens(browser: Browser, colorScheme: 'light' | 'dark', width: number, masterToo = true): Promise<void> {
  // Not `open()`: a campaign with a session open keeps a stream going (the XP watcher's), so the network is never idle.
  const openPage = async (page: Page, route: string) => {
    await page.goto(route);
    await expect(page.getByRole('heading', { level: 1 })).toBeVisible();
  };
  const stepPasses = async (page: Page, screen: string) => {
    await expectScreenPasses(page, screen);
  };
  const height = width < 400 ? 640 : 900;
  const masterContext = await browser.newContext({ storageState: authStatePath('Mestre Teste'), colorScheme, viewport: { width, height } });
  const playerContext = await browser.newContext({ storageState: authStatePath('Jogador Teste'), colorScheme, viewport: { width, height } });
  const master = await masterContext.newPage();
  const player = await playerContext.newPage();
  const where = `(${colorScheme}, ${width}px)`;
  let campaignId = '';
  try {
    await Promise.all([master.goto('/'), player.goto('/')]);
    const table = await tableForPuzzles(master, player, `Acessibilidade quebra-cabeças ${Date.now()}`);
    campaignId = table.campaignId;
    const lights = await createLightsRPC(master, campaignId, 'O selo da Capela', 5, { clue: 'Só o selo apagado abre o caminho.', hints: ['A luz do selo responde ao toque.', 'Cada toque troca cinco luzes de uma vez.'] });
    const lock = await createLockRPC(master, campaignId, 'O cofre do Refeitório', {
      clue: 'O fogo nasce antes da lua, e a raiz vê tudo.',
      hints: ['A pista fala de três coisas da natureza.'],
      onSolve: { action: 'PUZZLE_SOLVE_ACTION_OPEN_DOOR', message: 'A porta da Capela se abriu.', door: { mapId: table.map.mapId, col: table.door.col, row: table.door.row } },
    });
    const pillars = await createPillarsRPC(master, campaignId, 'Os pilares da Galeria', { clue: 'Os pilares obedecem ao mural.' });
    const big = await createLightsRPC(master, campaignId, 'Os candelabros da cripta', 7, { clue: 'Os candelabros guardam a cripta.' });
    // A puzzle a limit stops after one move, one the master will close under the player, and pillars the table solves.
    const stopped = await createLightsRPC(master, campaignId, 'A sala dos espelhos', 3, { onWrong: { maxMoves: 1 } });
    const closing = await createLightsRPC(master, campaignId, 'O salão fechado', 3);
    const donePillars = await createPillarsRPC(master, campaignId, 'Os pilares resolvidos', { clue: 'Os pilares obedecem ao mural.' });

    if (masterToo) {
      // The list with no puzzle at all (state 1, empty): another campaign of the master's.
      const empty = await callRPC(master, 'meurpg.campaigns.v1.CampaignService/CreateCampaign', { name: `Sem quebra-cabeças ${Date.now()}`, xpMode: 'XP_MODE_ENEMIES' });
      expect(empty.ok()).toBeTruthy();
      await openPage(master, `${puzzleRoute(((await empty.json()).campaign as { id: string }).id)}/prep`);
      await expect(master.getByText('Nenhum quebra-cabeça ainda.')).toBeVisible();
      await stepPasses(master, `Lista de quebra-cabeças vazia ${where}`);

      // The list (state 1) and the three forms (state 2), the edit form.
      await openPage(master, `${puzzleRoute(campaignId)}/prep`);
      await expect(master.getByRole('region', { name: 'Quebra-cabeças' }).getByText('O selo da Capela')).toBeVisible();
      await stepPasses(master, `Lista de quebra-cabeças ${where}`);
      await pickPuzzleAction(master, 'O selo da Capela', 'Arquivar');
      await expect(master.getByRole('heading', { name: 'Arquivar “O selo da Capela”?' })).toBeFocused();
      await stepPasses(master, `Arquivar na lista ${where}`);
      await master.getByRole('button', { name: 'Voltar' }).click();

      await openPage(master, puzzleRoute(campaignId, 'puzzles', 'new'));
      await expect(master.getByText(/\d+ acesas?, \d+ apagadas?\./)).toBeVisible({ timeout: 30_000 });
      await stepPasses(master, `Novo quebra-cabeça: as luzes ${where}`);
      await master.getByRole('radio', { name: /^Fechadura de combinação/ }).check();
      await master.getByRole('radio', { name: 'Abrir uma porta' }).check();
      await expect(master.getByLabel('Mapa', { exact: true })).toBeVisible();
      await stepPasses(master, `Novo quebra-cabeça: a fechadura, abrir uma porta ${where}`);
      await master.getByRole('radio', { name: /^Símbolos giratórios/ }).check();
      await expect(master.getByText(/Dá para resolver em \d+ giros?, no mínimo\./)).toBeVisible({ timeout: 30_000 });
      await stepPasses(master, `Novo quebra-cabeça: os símbolos giratórios ${where}`);
      await master.getByRole('button', { name: 'Criar quebra-cabeça' }).click();
      await expect(master.getByText('Dê um nome ao quebra-cabeça.')).toBeVisible();
      await stepPasses(master, `Formulário com erro ${where}`);
      await openPage(master, puzzleRoute(campaignId, 'puzzles', lock, 'edit'));
      await expect(master.getByLabel('Nome', { exact: true })).toHaveValue('O cofre do Refeitório');
      await stepPasses(master, `Editar a fechadura ${where}`);

      // The live view (states 3 to 5): each kind, the solution asked for, the two questions.
      await showPuzzleRPC(master, campaignId, lights);
      await showPuzzleRPC(master, campaignId, lock);
      await showPuzzleRPC(master, campaignId, pillars);
      await openSessionPage(master, campaignId);
      const panel = master.getByRole('region', { name: 'Quebra-cabeças' });
      await panel.getByRole('button', { name: 'Ver ao vivo O selo da Capela' }).click();
      await expect(master.getByRole('article', { name: 'O selo da Capela' })).toBeVisible();
      await stepPasses(master, `Sessão do mestre com quebra-cabeças ${where}`);
      // One card at a time, in the main column: "Ver ao vivo" on the row chooses it.
      await panel.getByRole('button', { name: 'Ver ao vivo O cofre do Refeitório' }).click();
      const lockCard = master.getByRole('article', { name: 'O cofre do Refeitório' });
      await lockCard.getByRole('button', { name: 'Mostrar a solução só para mim' }).click();
      await expect(lockCard.locator('.part__label', { hasText: 'A solução' })).toBeVisible();
      await lockCard.scrollIntoViewIfNeeded();
      await stepPasses(master, `Fechadura ao vivo, com a solução ${where}`);
      await panel.getByRole('button', { name: 'Ver ao vivo O selo da Capela' }).click();
      const lightsCard = master.getByRole('article', { name: 'O selo da Capela' });
      await lightsCard.getByRole('button', { name: 'Recomeçar' }).click();
      await expect(lightsCard.getByRole('heading', { name: 'Recomeçar “O selo da Capela”?' })).toBeFocused();
      await stepPasses(master, `Recomeçar perguntado na tela ${where}`);
      await lightsCard.getByRole('button', { name: 'Voltar' }).click();
      await lightsCard.getByRole('button', { name: 'Fechar' }).click();
      await expect(lightsCard.getByRole('heading', { name: 'Fechar “O selo da Capela”?' })).toBeFocused();
      await stepPasses(master, `Fechar perguntado na tela ${where}`);
      await lightsCard.getByRole('button', { name: 'Voltar' }).click();
      void panel;
    } else {
      await showPuzzleRPC(master, campaignId, lights);
      await showPuzzleRPC(master, campaignId, lock);
      await showPuzzleRPC(master, campaignId, pillars);
    }
    await showPuzzleRPC(master, campaignId, big);
    await showPuzzleRPC(master, campaignId, stopped);
    await showPuzzleRPC(master, campaignId, closing);
    await showPuzzleRPC(master, campaignId, donePillars);

    // The player: the notice on the session page (state 6), then each board.
    await openSessionPage(player, campaignId);
    await expect(player.getByText('O mestre mostrou um quebra-cabeça').first()).toBeVisible({ timeout: 30_000 });
    await stepPasses(player, `Aviso do quebra-cabeça mostrado ${where}`);
    const playTo = async (id: string, name: string) => {
      await player.goto(`/campaigns/${campaignId}/session?puzzle=${id}`);
      await expect(player.getByRole('heading', { level: 1, name })).toBeVisible({ timeout: 30_000 });
    };
    await playTo(lights, 'O selo da Capela');
    await expect(player.getByRole('button', { name: /^Luz na linha 1, coluna 1/ })).toBeVisible();
    await stepPasses(player, `As luzes (5 × 5) ${where}`);
    await playTo(big, 'Os candelabros da cripta');
    await expect(player.getByRole('button', { name: /^Luz na linha 7, coluna 7/ })).toBeVisible();
    await stepPasses(player, `As luzes (7 × 7) ${where}`);
    await playTo(pillars, 'Os pilares da Galeria');
    await expect(player.getByRole('group', { name: 'O mural' })).toBeVisible();
    await moveRPC(player, campaignId, pillars, { pillars: { pillar: 0, delta: 1 } });
    await expect(player.getByText('Os pilares 1 e 2 mudaram.')).toBeVisible();
    await stepPasses(player, `Os pilares ${where}`);
    await playTo(lock, 'O cofre do Refeitório');
    await expect(player.getByRole('group', { name: 'Roda 1: Lua' })).toBeVisible();
    await stepPasses(player, `A fechadura ${where}`);

    // A limit stopped it: the neutral line, the board frozen.
    await playTo(stopped, 'A sala dos espelhos');
    await moveRPC(player, campaignId, stopped, { lights: { row: 0, col: 0 } });
    await expect(player.getByText('O quebra-cabeça parou.')).toBeVisible();
    await stepPasses(player, `Parou por um limite ${where}`);
    // The master closed it while the player was reading.
    await playTo(closing, 'O salão fechado');
    await closePuzzleRPC(master, campaignId, closing);
    await expect(player.getByText('O mestre fechou o quebra-cabeça.')).toBeVisible();
    await stepPasses(player, `Fechado pelo mestre ${where}`);
    // The pillars, solved by the table.
    await solveByThePathRPC(master, player, campaignId, donePillars);
    await playTo(donePillars, 'Os pilares resolvidos');
    await expect(player.getByText('Resolvido', { exact: true })).toBeVisible();
    await stepPasses(player, `Os pilares resolvidos ${where}`);

    // Solved: the door opens, the page says what the master wrote.
    await moveRPC(player, campaignId, lock, { lock: { wheel: 0, delta: 1 } });
    await moveRPC(player, campaignId, lock, { lock: { wheel: 3, delta: -1 } });
    await expect(player.getByText('Resolvido', { exact: true })).toBeVisible();
    await stepPasses(player, `Resolvido ${where}`);
    if (masterToo) {
      await openSessionPage(master, campaignId);
      await master.getByRole('button', { name: 'Ver ao vivo Os pilares resolvidos' }).click();
      const pillarsCard = master.getByRole('article', { name: 'Os pilares resolvidos' });
      await expect(pillarsCard.getByText('Resolvido').first()).toBeVisible();
      await pillarsCard.scrollIntoViewIfNeeded();
      await stepPasses(master, `Pilares resolvidos, na visão do mestre ${where}`);
      await master.getByRole('button', { name: 'Ver ao vivo O cofre do Refeitório' }).click();
      const lockCard = master.getByRole('article', { name: 'O cofre do Refeitório' });
      await expect(lockCard.getByText('Uma porta se abriu.')).toBeVisible();
      await expect(lockCard.getByRole('img', { name: /A porta aberta no mapa/ })).toBeVisible();
      await lockCard.scrollIntoViewIfNeeded();
      await stepPasses(master, `Resolvido, com a porta aberta ${where}`);
    }
  } finally {
    if (campaignId) {
      await endTable(master, campaignId);
    }
    await masterContext.close();
    await playerContext.close();
  }
}

test('os quebra-cabeças passam no axe e nas conferências de layout no tema claro, no desktop', { tag: ['@a11y', '@MR-038'] }, async ({ browser }) => {
  test.setTimeout(420_000);
  await scanPuzzleScreens(browser, 'light', 1280);
});

test('os quebra-cabeças passam no axe e nas conferências de layout no tema escuro, no celular', { tag: ['@a11y', '@MR-038'] }, async ({ browser }) => {
  test.setTimeout(420_000);
  await scanPuzzleScreens(browser, 'dark', 390);
});

test('os quebra-cabeças passam no axe e nas conferências de layout no tema claro, no celular de 320', { tag: ['@a11y', '@MR-038'] }, async ({ browser }) => {
  test.setTimeout(300_000);
  await scanPuzzleScreens(browser, 'light', 320, false);
});

test('os quebra-cabeças passam no axe e nas conferências de layout no tema escuro, no desktop de 1024', { tag: ['@a11y', '@MR-038'] }, async ({ browser }) => {
  test.setTimeout(420_000);
  await scanPuzzleScreens(browser, 'dark', 1024);
});

/**
 * More puzzles (Etapa 10, slice 10.15b: MR-038, RN-27, RN-10, RN-18; E10-12 states 1 to 10): the master's forms for the riddle, the
 * sequence and the cipher (with the skill check, the split information and "Ao errar"), his live view of each, and the player's phone in
 * every state: the riddle (a wrong answer, no attempts left, solved, stopped), the sequence (not played, playing, repeating, a wrong
 * step with the trap), the cipher (the key not found, found, a wrong message) and a hint by a skill check (the button, a typed d20, a
 * fail, a pass) with the split information. `masterToo` is false on the narrowest phone, where only the player's phone is a screen.
 */
async function scanMorePuzzleScreens(browser: Browser, colorScheme: 'light' | 'dark', width: number, masterToo = true): Promise<void> {
  const openPage = async (page: Page, route: string) => {
    await page.goto(route);
    await expect(page.getByRole('heading', { level: 1 })).toBeVisible();
  };
  const stepPasses = async (page: Page, screen: string) => {
    await expectScreenPasses(page, screen);
  };
  // The phone states are scanned at the phones' real heights: 568 px at 320, 667 at 375.
  const height = width === 320 ? 568 : width < 400 ? (width === 375 ? 667 : 640) : 900;
  const masterContext = await browser.newContext({ storageState: authStatePath('Mestre Teste'), colorScheme, viewport: { width, height } });
  const playerContext = await browser.newContext({ storageState: authStatePath('Jogador Teste'), colorScheme, viewport: { width, height } });
  const master = await masterContext.newPage();
  const player = await playerContext.newPage();
  const where = `(${colorScheme}, ${width}px)`;
  let campaignId = '';
  let toren: Awaited<ReturnType<typeof puzzlesSecondPlayer>> | undefined;
  try {
    await Promise.all([master.goto('/'), player.goto('/')]);
    const table = await tableForPuzzles(master, player, `Acessibilidade mais quebra-cabeças ${Date.now()}`);
    campaignId = table.campaignId;
    toren = await puzzlesSecondPlayer(browser, master, campaignId);
    await setCurrentMapRPC(master, campaignId, table.map.mapId);
    const trap = await trapPointRPC(master, campaignId, table.map.mapId, 'Dardos envenenados');
    const clueId = await sceneClueRPC(master, campaignId, table.map.mapId, 'A biblioteca', 'Cada letra anda três para trás.');

    const riddle = await createRiddleRPC(master, campaignId, 'A porta da Cripta pergunta', {
      clue: 'Procure no chão da Cripta.',
      hints: ['Pense no que acompanha você ao meio-dia.', 'Ela some quando a tocha apaga.'],
      hintCheck: { skillKey: 'skill:investigation', dc: 13 },
      parts: [
        { characterId: table.characterId, text: '…os tambores ecoam três vezes antes de a porta ceder.' },
        { characterId: toren.characterId, text: 'A porta ouve o que o chão esconde…' },
      ],
      onWrong: { attemptsPerPlayer: 4 },
    });
    const sequence = await createSequenceRPC(master, campaignId, 'Os sinos do Salão do trono', { clue: 'Quem toca os sinos escuta o trono.', onWrong: { trap: { mapId: table.map.mapId, pointId: trap } } });
    const cipher = await createCipherRPC(master, campaignId, 'A carta do Capitão', { onWrong: { maxMoves: 10, timeLimitSeconds: 3600 } }, clueId);
    const stopped = await createRiddleRPC(master, campaignId, 'A porta selada', { onWrong: { maxMoves: 1 } });
    const done = await createRiddleRPC(master, campaignId, 'O enigma resolvido');

    // Shown from the start: the master's live cards and the players' screens read the same three, with one wrong answer already made.
    for (const id of [riddle, sequence, cipher]) {
      await showPuzzleRPC(master, campaignId, id);
    }
    await moveRPC(player, campaignId, riddle, { riddle: { answer: 'escuridão' } });

    if (masterToo) {
      // The three forms (states 1 to 3), with "Ao errar", the skill check and the split information.
      await openPage(master, puzzleRoute(campaignId, 'puzzles', 'new'));
      await master.getByRole('radio', { name: /^Enigma/ }).check();
      await stepPasses(master, `Novo quebra-cabeça: o enigma, vazio ${where}`);
      await master.getByLabel('Nome', { exact: true }).fill('A porta da Cripta pergunta');
      await master.getByLabel('O enigma').fill('Moro embaixo de cada passo seu, mas nunca peso nada. O que sou?');
      for (const answer of ['sombra', 'a sombra']) {
        await master.getByLabel(/^(Uma|Outra) resposta$/).fill(answer);
        await master.getByRole('button', { name: 'Adicionar', exact: true }).click();
      }
      await master.getByRole('radio', { name: 'Gastar uma tentativa do jogador' }).check();
      await master.getByRole('button', { name: 'Adicionar uma dica' }).click();
      await master.getByRole('textbox', { name: 'Dica 1' }).fill('Pense no que acompanha você ao meio-dia.');
      await master.getByLabel('Perícia', { exact: true }).selectOption('skill:investigation');
      await master.getByLabel('CD', { exact: true }).fill('13');
      await master.getByRole('button', { name: 'Adicionar parte' }).click();
      await master.getByLabel('Para quem (parte 1)').selectOption(table.characterId);
      await master.getByLabel('O que o jogador lê (parte 1)').fill('…os tambores ecoam três vezes antes de a porta ceder.');
      await stepPasses(master, `Novo quebra-cabeça: o enigma, com perícia, parte e tentativas ${where}`);
      await master.getByRole('radio', { name: 'Disparar uma armadilha do mapa' }).check();
      await expect(master.getByLabel('Armadilha do mapa', { exact: true })).toBeVisible();
      await master.getByRole('button', { name: 'Criar quebra-cabeça' }).click();
      await expect(master.getByText('Escolha a armadilha do mapa que dispara.')).toBeVisible();
      await stepPasses(master, `O enigma com a armadilha por escolher ${where}`);
      await master.getByRole('radio', { name: 'Limite de jogadas ou de tempo' }).check();
      await stepPasses(master, `O enigma, com limite de jogadas ou de tempo ${where}`);

      await master.getByRole('radio', { name: /^Sequência/ }).check();
      for (const bell of ['Sino redondo', 'Sino alto', 'Sino pequeno', 'Sino redondo']) {
        await master.locator('app-bells-board').getByRole('button', { name: bell }).click();
      }
      await master.getByRole('radio', { name: 'Disparar uma armadilha do mapa' }).check();
      await master.getByLabel('Armadilha do mapa', { exact: true }).selectOption({ label: 'Dardos envenenados · A capela' });
      await stepPasses(master, `Novo quebra-cabeça: a sequência, com a armadilha ${where}`);
      await master.getByRole('button', { name: 'Tocar para testar' }).click();
      await stepPasses(master, `A sequência tocando para o teste ${where}`);

      await master.getByRole('radio', { name: /^Cifra/ }).check();
      await master.getByLabel('Mensagem', { exact: true }).fill(CIPHER.message);
      await expect(master.locator('app-cipher-form .cipher')).toHaveText(CIPHER.ciphertext, { timeout: 30_000 });
      await master.getByLabel('Qual pista guarda a chave').selectOption(clueId);
      await stepPasses(master, `Novo quebra-cabeça: a cifra, com a chave ${where}`);
      await master.getByRole('radio', { name: 'Palavra-chave' }).check();
      await master.getByRole('textbox', { name: 'Palavra-chave' }).fill('abc');
      await master.getByRole('button', { name: 'Criar quebra-cabeça' }).click();
      await expect(master.getByText('Essa palavra-chave não troca nenhuma letra.')).toBeVisible();
      await stepPasses(master, `A cifra com a palavra-chave recusada ${where}`);

      // The live view of each (state 5): one card at a time, in the main column.
      await openSessionPage(master, campaignId);
      const panel = master.getByRole('region', { name: 'Quebra-cabeças' });
      await panel.getByRole('button', { name: 'Ver ao vivo A porta da Cripta pergunta' }).click();
      const riddleCard = master.getByRole('article', { name: 'A porta da Cripta pergunta' });
      await expect(riddleCard.getByText(/Última jogada: Pensantus tentou “escuridão”: errou/)).toBeVisible();
      await riddleCard.scrollIntoViewIfNeeded();
      await stepPasses(master, `O enigma ao vivo ${where}`);
      await playSequenceRPC(master, campaignId, sequence);
      await moveRPC(player, campaignId, sequence, { sequence: { bell: 2 } }).catch(() => undefined);
      await panel.getByRole('button', { name: 'Ver ao vivo Os sinos do Salão do trono' }).click();
      const sequenceCard = master.getByRole('article', { name: 'Os sinos do Salão do trono' });
      await expect(sequenceCard.getByText('Tocar a sequência').first()).toBeVisible();
      await sequenceCard.scrollIntoViewIfNeeded();
      await stepPasses(master, `A sequência ao vivo ${where}`);
      await panel.getByRole('button', { name: 'Ver ao vivo A carta do Capitão' }).click();
      const cipherCard = master.getByRole('article', { name: 'A carta do Capitão' });
      await expect(cipherCard.getByText(`A mensagem: ${CIPHER.message}`)).toBeVisible();
      await cipherCard.scrollIntoViewIfNeeded();
      await stepPasses(master, `A cifra ao vivo ${where}`);
    }
    await showPuzzleRPC(master, campaignId, stopped);
    await showPuzzleRPC(master, campaignId, done);

    const playTo = async (id: string, name: string) => {
      await player.goto(`/campaigns/${campaignId}/session?puzzle=${id}`);
      await expect(player.getByRole('heading', { level: 1, name })).toBeVisible({ timeout: 30_000 });
    };

    // The riddle (state 6): the field, the hint button and the player's own part (states 9).
    await playTo(riddle, 'A porta da Cripta pergunta');
    await expect(player.getByRole('button', { name: 'Tentar uma dica · Investigação' })).toBeVisible();
    await stepPasses(player, `O enigma, com a dica por perícia e a parte ${where}`);
    await player.getByLabel('Sua resposta').fill('escuridão');
    await player.getByRole('button', { name: 'Responder' }).click();
    await expect(player.getByRole('alert').filter({ hasText: 'Não é isso.' })).toBeVisible();
    await stepPasses(player, `O enigma, resposta errada ${where}`);
    // A hint, with the table's dice: the app first, then the physical d20 typed (9b).
    await player.getByRole('button', { name: 'Digitar o resultado' }).click();
    await expect(player.getByLabel('O d20 que você rolou')).toBeVisible();
    await player.getByLabel('O d20 que você rolou').fill('1');
    await stepPasses(player, `A dica por perícia, o d20 de um dado físico digitado ${where}`);
    await player.getByRole('button', { name: 'Confirmar 1' }).click();
    await expect(player.getByText('Não deu desta vez.')).toBeVisible();
    await stepPasses(player, `A dica por perícia que falhou ${where}`);
    await releaseHintRPC(master, campaignId, riddle);
    await expect(player.getByRole('button', { name: 'Tentar uma dica · Investigação' })).toBeVisible({ timeout: 30_000 });
    await setDiceModeRPC(master, campaignId, 'DICE_MODE_APP');
    await player.reload();
    await expect(player.getByRole('button', { name: 'Tentar uma dica · Investigação' })).toBeVisible({ timeout: 30_000 });
    await player.getByRole('button', { name: 'Tentar uma dica · Investigação' }).click();
    await expect(player.getByText('Você conseguiu.').or(player.getByText('Não deu desta vez.'))).toBeVisible({ timeout: 30_000 });
    await stepPasses(player, `A dica por perícia, rolada no app ${where}`);
    // Out of attempts: a dashed box with the reason.
    await moveRPC(player, campaignId, riddle, { riddle: { answer: 'luz' } });
    await moveRPC(player, campaignId, riddle, { riddle: { answer: 'sol' } });
    await expect(player.getByText('Você não tem mais tentativas.')).toBeVisible({ timeout: 30_000 });
    await stepPasses(player, `O enigma, sem tentativas ${where}`);

    // The sequence (state 7): not played, playing, repeating, a wrong step with the trap (state 10).
    await playTo(sequence, 'Os sinos do Salão do trono');
    await stepPasses(player, `A sequência ${where}`);
    await playSequenceRPC(master, campaignId, sequence);
    await expect(player.getByText('O mestre está tocando os sinos.')).toBeVisible({ timeout: 15_000 });
    await stepPasses(player, `A sequência tocando ${where}`);
    await expect(player.getByText('Agora é com vocês.')).toBeVisible({ timeout: 30_000 });
    await stepPasses(player, `A sequência, para repetir ${where}`);
    await moveRPC(player, campaignId, sequence, { sequence: { bell: 2 } });
    await expect(player.locator('.board-card').getByRole('alert').filter({ hasText: 'Errou o passo 1.' })).toBeVisible();
    await expect(player.getByText('A armadilha disparou:')).toBeVisible();
    await stepPasses(player, `A sequência, passo errado e a armadilha ${where}`);
    void SEQUENCE;

    // The cipher (state 8): the key not found, found, and a wrong message.
    await playTo(cipher, 'A carta do Capitão');
    await expect(player.getByText('Ainda não acharam a chave.')).toBeVisible();
    await stepPasses(player, `A cifra, sem a chave ${where}`);
    await revealClueRPC(master, campaignId, clueId, [table.characterId]);
    await expect(player.getByText('Pista achada na aventura')).toBeVisible({ timeout: 30_000 });
    await player.getByLabel('A mensagem decifrada').fill('o tesouro esta sobre o altar');
    await player.getByRole('button', { name: 'Conferir' }).click();
    await expect(player.getByRole('alert').filter({ hasText: 'Não é isso.' })).toBeVisible();
    await stepPasses(player, `A cifra, com a chave achada e uma mensagem errada ${where}`);

    // A limit stopped it, and a solved riddle.
    await playTo(stopped, 'A porta selada');
    await moveRPC(player, campaignId, stopped, { riddle: { answer: 'luz' } });
    await expect(player.getByText('O quebra-cabeça parou.')).toBeVisible();
    await stepPasses(player, `O enigma parou por um limite ${where}`);
    await playTo(done, 'O enigma resolvido');
    await moveRPC(player, campaignId, done, { riddle: { answer: 'sombra' } });
    await expect(player.getByText('O enigma foi respondido.')).toBeVisible({ timeout: 30_000 });
    await stepPasses(player, `O enigma resolvido ${where}`);

    // The master's view of the consequences: the trap that fired, and the puzzle a limit stopped.
    if (masterToo) {
      await openSessionPage(master, campaignId);
      const live = master.getByRole('region', { name: 'Quebra-cabeças' });
      await live.getByRole('button', { name: 'Ver ao vivo Os sinos do Salão do trono' }).click();
      const trapped = master.getByRole('article', { name: 'Os sinos do Salão do trono' });
      await expect(trapped.getByText('A armadilha disparou:')).toBeVisible();
      await trapped.scrollIntoViewIfNeeded();
      await stepPasses(master, `A sequência ao vivo, com a armadilha disparada ${where}`);
      await live.getByRole('button', { name: 'Ver ao vivo A porta selada' }).click();
      const halted = master.getByRole('article', { name: 'A porta selada' });
      await expect(halted.getByText('Parou').first()).toBeVisible();
      await halted.scrollIntoViewIfNeeded();
      await stepPasses(master, `O enigma parado por um limite, ao vivo ${where}`);
    }

    // The sequence and the cipher solved: the player's phone and the master's card.
    for (const bell of SEQUENCE) {
      await moveRPC(player, campaignId, sequence, { sequence: { bell } });
    }
    await moveRPC(player, campaignId, cipher, { cipher: { text: 'o tesouro esta sob o altar' } });
    await playTo(sequence, 'Os sinos do Salão do trono');
    await expect(player.getByText('Os sinos tocaram na ordem certa.')).toBeVisible({ timeout: 30_000 });
    await stepPasses(player, `A sequência resolvida ${where}`);
    await playTo(cipher, 'A carta do Capitão');
    await expect(player.getByText('A mensagem foi decifrada.')).toBeVisible({ timeout: 30_000 });
    await stepPasses(player, `A cifra resolvida ${where}`);
    if (masterToo) {
      const solvedPanel = master.getByRole('region', { name: 'Quebra-cabeças' });
      for (const [name, screen] of [
        ['Os sinos do Salão do trono', 'A sequência resolvida, ao vivo'],
        ['A carta do Capitão', 'A cifra resolvida, ao vivo'],
      ] as const) {
        await solvedPanel.getByRole('button', { name: `Ver ao vivo ${name}` }).click();
        const done = master.getByRole('article', { name });
        await expect(done.getByText(/resolveu “/)).toBeVisible({ timeout: 30_000 });
        await done.scrollIntoViewIfNeeded();
        await stepPasses(master, `${screen} ${where}`);
      }
    }

    // Toren's phone: the split information from the other side.
    await openPage(toren.page, `/campaigns/${campaignId}/session?puzzle=${riddle}`);
  } finally {
    if (toren) {
      await toren.close();
    }
    if (campaignId) {
      await endTable(master, campaignId);
    }
    await masterContext.close();
    await playerContext.close();
  }
}

test('os quebra-cabeças novos passam no axe e nas conferências de layout no tema claro, no desktop', { tag: ['@a11y', '@MR-038'] }, async ({ browser }) => {
  test.setTimeout(600_000);
  await scanMorePuzzleScreens(browser, 'light', 1280);
});

test('os quebra-cabeças novos passam no axe e nas conferências de layout no tema escuro, no celular', { tag: ['@a11y', '@MR-038'] }, async ({ browser }) => {
  test.setTimeout(600_000);
  await scanMorePuzzleScreens(browser, 'dark', 390);
});

test('os quebra-cabeças novos passam no axe e nas conferências de layout no tema claro, no celular de 320', { tag: ['@a11y', '@MR-038'] }, async ({ browser }) => {
  test.setTimeout(500_000);
  await scanMorePuzzleScreens(browser, 'light', 320, false);
});

test('os quebra-cabeças novos passam no axe e nas conferências de layout no tema escuro, no desktop de 1024', { tag: ['@a11y', '@MR-038'] }, async ({ browser }) => {
  test.setTimeout(600_000);
  await scanMorePuzzleScreens(browser, 'dark', 1024);
});

/** The combat without a map (Etapa 10, slice 10.13b; E10-04): the start dialog in both modes, the master's screen with the movement, the offer and
 * the cover, the player's turn, the "Gastar movimento" sheet, the target list, the opportunity question, the player out of turn, and Brisa down with the
 * death saves the table hides (her phone, the master's order). Both pages are at `width`. */
async function scanTheatreScreens(browser: Browser, colorScheme: 'light' | 'dark', width: number, height = 900): Promise<void> {
  const viewport = { width, height };
  const master = await newSignedInContext(browser, 'Mestre Teste', { colorScheme, viewport });
  const player = await newSignedInContext(browser, 'Jogador Teste', { colorScheme, viewport });
  const m = await master.newPage();
  const p = await player.newPage();
  const where = `(${colorScheme}, ${width}px)`;
  let campaignId = '';
  let lia: Awaited<ReturnType<typeof secondPlayer>> | null = null;
  try {
    await m.goto('/');
    await p.goto('/');
    const table = await tableForCombat(m, p, `Acessibilidade teatro ${Date.now()}`, true, false, { build: toren, sheet: torenSheet });
    campaignId = table.campaignId;
    lia = await secondPlayer(browser, m, campaignId, brisa, brisaSheet);
    await lia.page.setViewportSize(viewport);
    await lia.page.emulateMedia({ colorScheme });
    await setTableRulesRPC(m, campaignId, { combatStartsWithMap: false, deathSaves: 'DEATH_SAVE_VISIBILITY_OWNER_AND_MASTER' });

    // The dialog: "Sem mapa" with its one line, and "Com mapa" with the map.
    await openSessionPage(m, campaignId);
    await clickStartCombat(m);
    const dialog = m.getByRole('dialog', { name: 'Iniciar combate' });
    await expect(dialog.getByTestId('theatre-why')).toBeVisible();
    await expectScreenPasses(m, `Iniciar combate, sem mapa ${where}`);
    await dialog.locator('label', { hasText: 'Com mapa' }).first().click();
    await expect(dialog.getByText('Mapa do combate')).toBeVisible();
    await expectScreenPasses(m, `Iniciar combate, com mapa ${where}`);
    await dialog.locator('label', { hasText: 'Sem mapa' }).first().click();
    await dialog.getByRole('button', { name: 'Mais um Goblin', exact: true }).click();
    await dialog.getByRole('button', { name: 'Mais um Capitão Goblin' }).click();
    await dialog.getByRole('button', { name: 'Iniciar combate' }).click();
    await expect(m.getByText('Os NPCs rolaram sozinhos.')).toBeVisible();
    let enc = await getEncounterRPC(m, campaignId);
    for (const c of enc.combatants.filter((x) => x.kind === 'COMBATANT_KIND_NPC')) {
      enc = await combatRPC(m, 'SetCombatantHidden', { campaignId, encounterId: enc.id, combatantId: c.id, hidden: false });
    }
    await openSessionPage(p, campaignId);
    await openSessionPage(lia.page, campaignId);
    const begun = await beginTheatreRPC(m, table, enc, { Toren: 20, Brisa: 18, Goblin: 12, 'Capitão Goblin': 10 });
    await waitForEncounterRevision([m, p], begun);

    // The master's screen, Toren on turn, and the cover's four rows.
    await expect(m.getByRole('heading', { name: /^(Ações do|Vez do) Toren$/ })).toBeVisible();
    await expectScreenPasses(m, `Combate sem mapa, mestre, vez de um jogador ${where}`);
    await m.getByRole('button', { name: 'Mudar onde Capitão Goblin está' }).click();
    await expect(m.getByRole('heading', { name: 'Capitão Goblin', exact: true })).toBeVisible();
    await expectScreenPasses(m, `Onde cada um está, o editor ${where}`);
    await m.locator('app-where-editor label', { hasText: 'Toren' }).click();
    await m.getByRole('button', { name: 'Salvar', exact: true }).click();
    await expect(m.locator('app-cover-panel').getByText('Junto de Toren', { exact: true })).toBeVisible();
    await expectScreenPasses(m, `Onde cada um está, alguém junto ${where}`);
    await expect(p.getByText('Junto de você: Capitão Goblin.')).toBeVisible();

    // The player's turn, the sheet and the target list.
    await expect(p.getByRole('heading', { name: 'Combate sem mapa' })).toBeVisible();
    await expectScreenPasses(p, `Combate sem mapa, jogador, sua vez ${where}`);
    await p.getByRole('button', { name: 'Gastar movimento' }).first().click();
    await expect(p.getByText('Você tem 9,0 m neste turno')).toBeVisible();
    await expectScreenPasses(p, `Gastar movimento ${where}`);
    for (let i = 0; i < 3; i++) {
      await p.getByRole('button', { name: 'Mais 1,5 m' }).click();
    }
    await p.getByRole('button', { name: /^Gastar 6,0/ }).click();
    await expect(p.getByText('Toren saiu de perto de Capitão Goblin.')).toBeVisible();
    await expect(p.getByText('Ninguém junto de você.')).toBeVisible();
    await expect(p.getByRole('listitem', { name: /^Movimento: 3,0\sm$/ }).first()).toBeVisible();
    await expectScreenPasses(p, `Depois de gastar o movimento ${where}`);
    await p.getByRole('button', { name: 'Atacar com Espada longa' }).click();
    await expect(p.getByText('O mestre decide quem está ao alcance.')).toBeVisible();
    await expectScreenPasses(p, `Alvos sem distância ${where}`);
    await p.getByRole('radiogroup').getByText('Capitão Goblin', { exact: true }).click();
    await p.getByRole('button', { name: 'Rolar no app' }).click();
    await expect(p.getByText(/Acertou|Errou|Crítico/).first()).toBeVisible();
    await expectScreenPasses(p, `Resultado do ataque sem mapa ${where}`);
    await p.keyboard.press('Escape');
    // The rest of the movement: "Sem movimento", the button dashed with its reason.
    await p.getByRole('button', { name: 'Gastar movimento' }).first().click();
    await p.getByRole('button', { name: 'Mais 1,5 m' }).click();
    await p.getByRole('button', { name: /^Gastar 3,0/ }).click();
    await expect(p.getByText('Você já gastou todo o movimento deste turno.')).toBeVisible();
    await expectScreenPasses(p, `Sem movimento ${where}`);

    // The master's turn for the Goblin: the offer's form, the wait and the player's question.
    enc = await combatRPC(m, 'EndTurn', { campaignId, encounterId: enc.id, expectedCombatantId: (await getEncounterRPC(m, campaignId)).currentCombatantId, discardPendingDamage: true });
    await passTurnsToAndWait(m, campaignId, 'Goblin', [m, p]);
    await expect(m.getByRole('heading', { name: /^(Ações do|Vez do) Goblin$/ })).toBeVisible();
    await expectScreenPasses(m, `Combate sem mapa, mestre, vez de um NPC ${where}`);
    // The order's menu opens the same editor (on the tabbed layouts it is in another tab than the order).
    if (width >= 1024) {
      await openOrderRow(m, 'Goblin');
      await m.getByRole('button', { name: 'Mais ações para Goblin', exact: true }).click();
      await m.getByRole('menuitem', { name: 'Cobertura e quem está junto' }).click();
      await expect(m.getByRole('heading', { name: 'Goblin', exact: true })).toBeVisible();
      await expectScreenPasses(m, `Onde cada um está, pelo menu da ordem ${where}`);
      await m.getByRole('button', { name: 'Cancelar' }).click();
      await expect(m.getByRole('button', { name: 'Mais ações para Goblin', exact: true })).toBeFocused();
    }
    await m.getByRole('button', { name: 'Mais ações de Goblin', exact: true }).click();
    await m.getByRole('menuitem', { name: /Oferecer ataque de oportunidade/ }).click();
    await expect(m.getByRole('heading', { name: 'Oferecer ataque de oportunidade' })).toBeVisible();
    await expectScreenPasses(m, `Oferecer ataque de oportunidade ${where}`);
    await m.getByRole('radio', { name: /Toren/ }).check({ force: true });
    await m.getByRole('button', { name: 'Oferecer a Toren' }).click();
    const prompt = p.getByRole('alertdialog', { name: 'Ataque de oportunidade' });
    await expect(prompt).toBeVisible();
    await expectScreenPasses(p, `Pergunta do ataque de oportunidade ${where}`);
    await expect(m.getByRole('status').filter({ hasText: 'Esperando a resposta do' })).toBeVisible();
    await expectScreenPasses(m, `Esperando a resposta do jogador ${where}`);
    await prompt.getByRole('button', { name: 'Não atacar' }).click();
    await expect(prompt).toHaveCount(0);
    await expectScreenPasses(p, `Combate sem mapa, jogador, fora da vez ${where}`);

    // Brisa falls: the death saves are hers and the master's; Toren reads only "Caída".
    await adjustVitalsRPC(m, campaignId, lia.characterId, { hitPointsCurrent: 0 });
    enc = await getEncounterRPC(m, campaignId);
    await passTurnsTo(m, campaignId, 'Toren');
    await passTurnsTo(m, campaignId, 'Brisa');
    await expect(lia.page.getByTestId('death-private')).toBeVisible();
    await expectScreenPasses(lia.page, `Brisa caída, o dono ${where}`);
    await expectScreenPasses(m, `Brisa caída, o mestre ${where}`);
    await expect(p.getByText('Caída').first()).toBeVisible();
    await expectScreenPasses(p, `Brisa caída, o outro jogador ${where}`);
  } finally {
    await lia?.close();
    await master.close();
    await player.close();
    if (campaignId) {
      const cleanup = await newSignedInContext(browser, 'Mestre Teste');
      const page = await cleanup.newPage();
      await page.goto('/');
      await endOpenSessionRPC(page, campaignId);
      await cleanup.close();
    }
  }
}

for (const [scheme, width, label] of [
  ['light', 1280, 'claro, no desktop'],
  ['dark', 1280, 'escuro, no desktop'],
  ['light', 390, 'claro, no celular'],
  ['dark', 390, 'escuro, no celular'],
] as const) {
  test(`o combate sem mapa passa no axe e nas conferências de layout no tema ${label}`, { tag: ['@a11y', '@MR-025', '@RN-25'] }, async ({ browser }) => {
    test.setTimeout(300_000);
    await scanTheatreScreens(browser, scheme, width);
  });
}

for (const [scheme, label] of [
  ['light', 'claro'],
  ['dark', 'escuro'],
] as const) {
  test(`o combate sem mapa a 320 × 568 passa no axe e nas conferências de layout no tema ${label}`, { tag: ['@a11y', '@MR-025', '@RN-25'] }, async ({ browser }) => {
    test.setTimeout(300_000);
    await scanTheatreScreens(browser, scheme, 320, 568);
  });
}

/** Both screens of a table at `width` and in `colorScheme`, on the session page. */
async function dressTheatre(t: Awaited<ReturnType<typeof theatreTable>>, colorScheme: 'light' | 'dark', width: number): Promise<void> {
  for (const page of [t.m, t.p]) {
    await page.setViewportSize({ width, height: 900 });
    await page.emulateMedia({ colorScheme });
    await openSessionPage(page, t.campaignId);
  }
}

/** The same chips on the player's cast sheet: the cast sheet, the window of a readied attack and the master's NPC card each draw them on their own. */
async function scanDistanceCast(browser: Browser, colorScheme: 'light' | 'dark', width: number): Promise<void> {
  const caster = await theatreTable(browser, 'Acessibilidade raios sem mapa', {
    build: pensantus,
    sheet: { ...pensantusCasting, knownSpellKeys: [...pensantusCasting.knownSpellKeys, 'spell:scorching-ray'], preparedSpellKeys: [...pensantusCasting.preparedSpellKeys, 'spell:scorching-ray'] },
  });
  const where = `(${colorScheme}, ${width}px)`;
  try {
    const { m, p, table, campaignId } = caster;
    const enc = await startTheatreRPC(m, table, [{ characterId: table.goblinId, count: 1, hidden: false }]);
    await dressTheatre(caster, colorScheme, width);
    await waitForEncounterRevision([m, p], await beginTheatreRPC(m, table, enc, { Pensantus: 20, Goblin: 5 }));
    await (await openActionTab(p, 'Magias')).getByRole('button', { name: 'Conjurar Raio Ardente', exact: true }).click();
    await p.getByRole('button', { name: 'Pôr um raio em Goblin' }).click();
    await expect(p.getByRole('radiogroup', { name: 'Distância de Goblin' })).toBeVisible();
    await expectScreenPasses(p, `A distância do alvo, na folha de conjurar ${where}`);
    await endOpenSessionRPC(m, campaignId);
  } finally {
    await caster.done();
  }
}

/** The same in the window of a readied attack. */
async function scanDistanceReadied(browser: Browser, colorScheme: 'light' | 'dark', width: number): Promise<void> {
  const where = `(${colorScheme}, ${width}px)`;
  const fighter = await theatreTable(browser, 'Acessibilidade preparada sem mapa', { sheet: { weaponKeys: ['equipment:dagger'], armorKey: 'equipment:chain-mail' } });
  try {
    const { m, p, campaignId } = fighter;
    await dressTheatre(fighter, colorScheme, width);
    const begun = await torenTurn(fighter);
    const who = begun.combatants.find((c) => c.label === 'Toren')!;
    const scope = { campaignId, encounterId: begun.id };
    await readyAttackRPC(p, campaignId, begun, 'Toren', 'Goblin');
    await combatRPC(p, 'EndTurn', { ...scope, expectedCombatantId: who.id });
    const now = await getEncounterRPC(m, campaignId);
    const readied = readiedOf(now.combatants.find((c) => c.id === who.id)!)!;
    await readyRPC(m, 'FireReadied', { ...scope, readiedId: readied.id });
    await expect(p.getByRole('alertdialog').getByRole('radiogroup', { name: /^Distância de/ })).toBeVisible();
    await expectScreenPasses(p, `A distância do alvo, no ataque preparado ${where}`);
  } finally {
    await fighter.done();
  }
}

/** The same on the master's NPC card. */
async function scanDistanceNpc(browser: Browser, colorScheme: 'light' | 'dark', width: number): Promise<void> {
  const where = `(${colorScheme}, ${width}px)`;
  const master = await theatreTable(browser, 'Acessibilidade cartão sem mapa');
  try {
    const { m, table, campaignId } = master;
    const started = await callRPC(m, 'meurpg.play.v1.CombatService/StartEncounter', {
      campaignId,
      idempotencyKey: crypto.randomUUID(),
      name: 'Emboscada na estrada',
      participants: [],
      monsters: [{ creatureKey: 'monster:goblin', count: 1 }],
      monstersHidden: false,
      mode: 'ENCOUNTER_MODE_THEATRE',
    });
    expect(started.ok(), await started.text()).toBeTruthy();
    await dressTheatre(master, colorScheme, width);
    await waitForEncounterRevision([m], await beginTheatreRPC(m, table, (await started.json()).encounter, { Goblin: 20, Toren: 5 }));
    await m.locator('label', { hasText: 'Arco curto' }).click();
    await expect(m.getByRole('radiogroup', { name: 'Distância de Toren' })).toBeVisible();
    // From 1280 px the numbers and "Movimento" are in the rail; below, in the card.
    await expect(m.getByRole('group', { name: 'O Goblin neste turno' })).toHaveCount(width >= 1280 ? 1 : 0);
    await expect(m.getByRole('heading', { name: 'Movimento', exact: true })).toBeVisible();
    await expectScreenPasses(m, `A distância do alvo, no cartão do NPC ${where}`);
  } finally {
    await master.done();
  }
}

for (const [scheme, width, label] of [['light', 1280, 'claro, no desktop'], ['dark', 390, 'escuro, no celular']] as const) {
  for (const [road, scan] of [
    ['na conjuração', scanDistanceCast],
    ['na ação preparada', scanDistanceReadied],
  ] as const) {
    test(`a distância do alvo ${road} passa no axe no tema ${label}`, { tag: ['@a11y', '@MR-025', '@RN-25'] }, async ({ browser }) => {
      await scan(browser, scheme, width);
    });
  }
}

// The NPC's card without a map begins with the attack: the three layouts (one column of tabs, two and three), in both themes.
for (const [scheme, label] of [['light', 'claro'], ['dark', 'escuro']] as const) {
  for (const width of [390, 768, 1280]) {
    test(`o cartão do NPC sem mapa, com a distância do alvo, passa no axe no tema ${label}, em ${width}px`, { tag: ['@a11y', '@MR-025', '@RN-25'] }, async ({ browser }) => {
      await scanDistanceNpc(browser, scheme, width);
    });
  }
}

/** How far the target is, on the player's attack sheet (#1165): a dagger, so the sheet opens on "Junto" and reaches long and beyond. */
async function scanTheatreDistance(browser: Browser, colorScheme: 'light' | 'dark', width: number): Promise<void> {
  const t = await theatreTable(browser, 'Acessibilidade adaga sem mapa', { sheet: { weaponKeys: ['equipment:dagger'], armorKey: 'equipment:chain-mail' } });
  const { m, p } = t;
  const where = `(${colorScheme}, ${width}px)`;
  try {
    for (const page of [m, p]) {
      await page.setViewportSize({ width, height: 900 });
      await page.emulateMedia({ colorScheme });
    }
    await waitForEncounterRevision([m, p], await torenTurn(t));
    await p.getByRole('button', { name: 'Atacar com Adaga' }).click();
    await p.getByRole('radiogroup').getByText('Goblin', { exact: true }).click();
    const far = p.getByRole('radiogroup', { name: 'Distância de Goblin' });
    await expect(far.getByRole('radio', { name: /^Junto/ })).toBeChecked();
    await expectScreenPasses(p, `A distância do alvo, junto ${where}`);
    await far.getByRole('radio', { name: 'Longe' }).click();
    await expect(p.getByText(/arremessada: desvantagem\./)).toBeVisible();
    await expectScreenPasses(p, `A distância do alvo, longe ${where}`);
    await far.getByRole('radio', { name: 'Além do alcance' }).click();
    await expect(p.getByText(/o ataque não chega\./)).toBeVisible();
    await expect(p.getByRole('button', { name: 'Rolar no app' })).toBeDisabled();
    await expectScreenPasses(p, `A distância do alvo, além do alcance ${where}`);
  } finally {
    await t.done();
  }
}

for (const [scheme, width, label] of [['light', 1280, 'claro, no desktop'], ['dark', 390, 'escuro, no celular']] as const) {
  test(`a distância do alvo sem mapa passa no axe e nas conferências de layout no tema ${label}`, { tag: ['@a11y', '@MR-025', '@RN-25'] }, async ({ browser }) => {
    await scanTheatreDistance(browser, scheme, width);
  });
}

/** "Saltar" and prone without a map (#1170, #1164): the player's "Gastar movimento" in each state and the master's "Movimento". */
async function scanTheatreMovement(browser: Browser, colorScheme: 'light' | 'dark', width: number, height = 900): Promise<void> {
  const t = await theatreTable(browser, 'Acessibilidade salto');
  const { m, p } = t;
  const where = `(${colorScheme}, ${width}px)`;
  try {
    for (const page of [m, p]) {
      await page.setViewportSize({ width, height });
      await page.emulateMedia({ colorScheme });
    }
    await waitForEncounterRevision([m, p], await torenTurn(t));
    await scanSheetJumps(p, where);
    const card = m.locator('app-master-spend');
    await pickRadio(card, 'Saltar');
    await expect(card.getByText(/^Limite do Toren:/)).toBeVisible();
    await expectScreenPasses(m, `O cartão do mestre em "Saltar" ${where}`);
    await fallProneRPC(t, 'Toren');
    await p.getByRole('button', { name: 'Gastar movimento' }).first().click();
    await expect(p.getByRole('radio', { name: 'Saltar' })).toBeDisabled();
    await expectScreenPasses(p, `Gastar movimento, derrubado ${where}`);
    // Prone holds the master back from no jump: the card stays in "Saltar" until the master picks "Andar".
    await pickRadio(card, 'Andar');
    await expect(card.getByText('Rastejando: o dobro · em passos de 1,5 m')).toBeVisible();
    await expectScreenPasses(m, `O cartão do mestre com um derrubado ${where}`);
  } finally {
    await t.done();
  }
}

/** The sheet in "Saltar": at the standing limit, by distance with a run, by height, and with only 1,5 m left. */
async function scanSheetJumps(p: Page, where: string): Promise<void> {
  const open = async () => {
    await p.getByRole('button', { name: 'Gastar movimento' }).first().click();
    await pickRadio(p, 'Saltar');
  };
  await open();
  await p.getByRole('button', { name: 'Mais 1,5 m' }).click();
  await expect(p.getByText('Seu salto vai até 2,6 m parado.')).toBeVisible();
  await expectScreenPasses(p, `Saltar sem mapa, no limite parado ${where}`);
  await pickRadio(p, 'Com corrida');
  await expectScreenPasses(p, `Saltar sem mapa, distância com corrida ${where}`);
  await pickRadio(p, 'Altura');
  await expect(p.getByRole('button', { name: 'Saltar 1,8 m para cima' })).toBeVisible();
  await expectScreenPasses(p, `Saltar sem mapa, altura ${where}`);
  await pickRadio(p, 'Andar');
  // "Andar" keeps the 3,0 m chosen above.
  for (let i = 0; i < 3; i++) {
    await p.getByRole('button', { name: 'Mais 1,5 m' }).click();
  }
  await p.getByRole('button', { name: /^Gastar 7,5/ }).click();
  await expect(p.getByRole('heading', { name: 'Gastar movimento' })).toHaveCount(0);
  await open();
  await expect(p.getByText('Só restam 1,5 m.')).toBeVisible();
  await expectScreenPasses(p, `Saltar sem mapa, só restam 1,5 m ${where}`);
  await p.getByRole('button', { name: 'Cancelar' }).click();
}

for (const [scheme, width, height] of [['light', 1280, 900], ['dark', 1280, 900], ['light', 390, 900], ['dark', 390, 900], ['light', 320, 568], ['dark', 320, 568]] as const) {
  test(`o salto e o derrubado sem mapa passam no axe no tema ${scheme === 'light' ? 'claro' : 'escuro'}, em ${width}px`, { tag: ['@a11y', '@MR-025', '@RN-25'] }, async ({ browser }) => {
    test.setTimeout(300_000);
    await scanTheatreMovement(browser, scheme, width, height);
  });
}

/** The critical's line and the live total with physical dice, under "o máximo mais uma rolagem" (RN-24): the damage step on a phone. */
async function scanTheatreCritical(browser: Browser, colorScheme: 'light' | 'dark', width: number, height: number): Promise<void> {
  const viewport = { width, height };
  const master = await newSignedInContext(browser, 'Mestre Teste', { colorScheme, viewport });
  const player = await newSignedInContext(browser, 'Jogador Teste', { colorScheme, viewport });
  const m = await master.newPage();
  const p = await player.newPage();
  const where = `(${colorScheme}, ${width} × ${height})`;
  let campaignId = '';
  try {
    await m.goto('/');
    await p.goto('/');
    const table = await tableForCombat(m, p, `Acessibilidade crítico ${Date.now()}`, true, false, { build: toren, sheet: { ...torenSheet, shield: true } });
    campaignId = table.campaignId;
    await setTableRulesRPC(m, campaignId, { combatStartsWithMap: false, diceMode: 'DICE_MODE_PHYSICAL', critical: 'CRITICAL_RULE_MAX_PLUS_ROLL' });
    const { startTheatreRPC } = await import('./theatre-support');
    const enc0 = await startTheatreRPC(m, table, [{ characterId: table.captainId, count: 1, hidden: false }]);
    await beginTheatreRPC(m, table, enc0, { Toren: 20, 'Capitão Goblin': 5 });
    await openSessionPage(p, campaignId);
    await p.getByRole('button', { name: 'Atacar com Espada longa' }).click();
    await p.getByRole('radiogroup').getByText('Capitão Goblin', { exact: true }).click();
    await p.getByLabel(/Role 1d20 para Espada longa/).fill('20');
    await p.getByRole('button', { name: /^Confirmar/ }).click();
    await expect(p.getByText(/o máximo mais uma rolagem/).first()).toBeVisible();
    await p.getByLabel(/Role 1d8 para o dano/).fill('5');
    await expect(p.getByText('5 + 11 = 16')).toBeVisible();
    await expectScreenPasses(p, `Dano do crítico, dado físico ${where}`);
  } finally {
    await master.close();
    await player.close();
    if (campaignId) {
      const cleanup = await newSignedInContext(browser, 'Mestre Teste');
      const page = await cleanup.newPage();
      await page.goto('/');
      await endOpenSessionRPC(page, campaignId);
      await cleanup.close();
    }
  }
}

for (const [scheme, label] of [
  ['light', 'claro'],
  ['dark', 'escuro'],
] as const) {
  test(`o dano do crítico com dado físico passa no axe e nas conferências de layout no tema ${label}, a 320 × 568`, { tag: ['@a11y', '@RN-24', '@MR-025'] }, async ({ browser }) => {
    test.setTimeout(240_000);
    await scanTheatreCritical(browser, scheme, 320, 568);
  });
}

/** Rolls with a mode (PM-06): the attack sheet with the server's mode and its reasons, the
 * two d20, the damage extras and the parts, the master's queue of requests and his card
 * with the damage by part. */
async function scanRollModeScreens(browser: Browser, colorScheme: 'light' | 'dark', width: number): Promise<void> {
  const where = `(${colorScheme}, ${width}px)`;
  const { m, p, campaignId, done } = await rollsTable(
    browser,
    `Acessibilidade vantagem ${Date.now()}`,
    vex,
    { weaponKeys: ['equipment:rapier'] },
    { Vex: 20, 'Capitão Goblin': 15, 'Goblin 1': 5, 'Goblin 2': 4 },
    { colorScheme, playerWidth: width, masterWidth: width },
  );
  try {
    const enc = await getEncounterRPC(m, campaignId);
    const id = (label: string) => enc.combatants.find((c) => c.label === label)!.id;
    await openSessionPage(p, campaignId);
    await openSessionPage(m, campaignId);
    await expect(p.getByRole('heading', { name: 'Sua vez, Vex' })).toBeVisible();

    // A better mode than the suggestion is asked of the master: the pending request, on both screens.
    await p.getByRole('button', { name: /^Atacar com Rapieira/ }).click();
    await viaTargetList(p, p.getByRole('dialog'));
    await p.locator('label', { hasText: 'Goblin 1' }).click();
    await expectScreenPasses(p, `Atacar, o modo normal e o pedido ${where}`);
    await p.locator('.radio__word', { hasText: /^Vantagem$/ }).click();
    await p.getByLabel(/Motivo/).fill('Ele está distraído');
    await expectScreenPasses(p, `Atacar, pedir vantagem ao mestre ${where}`);
    await p.getByRole('button', { name: /Pedir ao mestre/ }).click();
    await expect(p.getByText(/Aguardando o mestre/)).toBeVisible();
    await expectScreenPasses(p, `Atacar, aguardando o mestre ${where}`);
    await expect(m.getByRole('button', { name: 'Aprovar' })).toBeVisible();
    await expectScreenPasses(m, `Fila do mestre, pedido de vantagem ${where}`);
    await m.getByRole('button', { name: 'Aprovar' }).click();

    // The approved mode: the two d20 are typed, the extra is marked, the parts are typed.
    await p.getByRole('button', { name: 'Digitar o resultado' }).click();
    await expectScreenPasses(p, `Atacar, os dois d20 ${where}`);
    await p.getByLabel(/1º|Primeiro/).first().fill('4');
    await p.getByLabel(/2º|Segundo/).first().fill('17');
    await p.getByRole('button', { name: /Confirmar/ }).click();
    await expect(p.getByText(/descartado/).first()).toBeVisible();
    await expectScreenPasses(p, `Atacar, os dois d20 e o dano a rolar ${where}`);
    const extra = p.getByRole('checkbox', { name: /Ataque Furtivo/ });
    if (await extra.isEnabled()) {
      await extra.check();
    }
    await expectScreenPasses(p, `Atacar, as partes do dano ${where}`);

    // The master's card for an NPC that took the hit: the damage by part.
    await combatRPC(m, 'SetCombatantConditions', { campaignId, encounterId: enc.id, combatantId: id('Goblin 1'), conditions: { keys: ['condition:restrained'] } });
  } finally {
    await done().catch(() => undefined);
  }
}

test('rolar com vantagem passa no axe e nas conferências de layout no tema claro, no desktop', { tag: ['@a11y', '@PM-06a', '@PM-06b'] }, async ({ browser }) => {
  test.setTimeout(240_000);
  await scanRollModeScreens(browser, 'light', 1280);
});

test('rolar com vantagem passa no axe e nas conferências de layout no tema escuro, no celular', { tag: ['@a11y', '@PM-06a', '@PM-06b'] }, async ({ browser }) => {
  test.setTimeout(240_000);
  await scanRollModeScreens(browser, 'dark', 390);
});

// Talento Confiável on a trap search: the preview and the result, with the rule said.
async function scanReliableTalentScreens(browser: Browser, colorScheme: 'light' | 'dark', width: number): Promise<void> {
  const viewport = sizeOf(width);
  const master = await browser.newContext({ storageState: authStatePath('Mestre Teste'), colorScheme, viewport, ...featShotScale });
  const player = await browser.newContext({ storageState: authStatePath('Jogador Teste'), colorScheme, viewport });
  const m = await master.newPage();
  const p = await player.newPage();
  const where = `(${colorScheme}, ${width}px)`;
  let campaignId = '';
  try {
    await m.goto('/');
    await p.goto('/');
    const table = await tableForCombat(m, p, `Acessibilidade Talento ${Date.now()}`, true, true, { build: dalila, sheet: dalilaSheet });
    campaignId = table.campaignId;
    await trapRPC(m, table, 'Fosso escondido', 6, 7, { findDc: 18 });
    await openSessionPage(p, campaignId);
    await p.getByRole('button', { name: 'Procurar armadilhas' }).click();
    const sheet = p.getByRole('dialog', { name: 'Procurar armadilhas' });
    await sheet.locator('label', { hasText: 'Investigação' }).click();
    await sheet.getByRole('button', { name: 'Digitar o resultado' }).click();
    await sheet.getByLabel(/Role 1d20 para Investigação/).fill('4');
    await expect(sheet.getByText('4 → 10 (Talento Confiável)')).toBeVisible();
    await expectScreenPasses(p, `Talento Confiável, a prévia do d20 baixo ${where}`);
    await sheet.getByRole('button', { name: /Confirmar 4/ }).click();
    await expect(sheet.getByText(/d20: 4 → 10 \(Talento Confiável\)/)).toBeVisible();
    await expectScreenPasses(p, `Talento Confiável, o resultado da busca ${where}`);
  } finally {
    if (campaignId) {
      await endOpenSessionRPC(m, campaignId);
    }
    await master.close();
    await player.close();
  }
}

test('o Talento Confiável na busca por armadilhas passa no axe e nas conferências de layout no tema claro, no desktop', { tag: ['@a11y', '@MR-035'] }, async ({ browser }) => {
  test.setTimeout(240_000);
  await scanReliableTalentScreens(browser, 'light', 1280);
});

test('o Talento Confiável na busca por armadilhas passa no axe e nas conferências de layout no tema escuro, no celular', { tag: ['@a11y', '@MR-035'] }, async ({ browser }) => {
  test.setTimeout(240_000);
  await scanReliableTalentScreens(browser, 'dark', 390);
});

// W7-X: the contests and special actions. The player's sheets (Ajudar, Esconder-se, the grapple's target, wait and result, the
// answer to an NPC's grapple) and the master's cards (the contest, Hide), on one table with a rogue and an ally.
async function scanContestScreens(browser: Browser, colorScheme: 'light' | 'dark', width: number): Promise<void> {
  const where = `(${colorScheme}, ${width}px)`;
  const { m, p, campaignId, done } = await alliedTable(
    browser,
    `Acessibilidade Disputas ${Date.now()}`,
    vex,
    { weaponKeys: ['equipment:shortsword'] },
    { Vex: 20, 'Goblin 1': 5, Tavo: 4, 'Goblin 2': 3 },
    { colorScheme, masterWidth: width, playerWidth: width },
  );
  try {
    await openSessionPage(m, campaignId);
    await openSessionPage(p, campaignId);
    await expect(p.getByRole('heading', { name: 'Sua vez, Vex' })).toBeVisible();

    // Ajudar: the ally, then the task (it is closed without helping, so the action stays).
    await openActionTab(p, 'Outras');
    await p.getByRole('button', { name: 'Ajudar', exact: true }).click();
    const help = p.getByRole('dialog');
    await expect(help.getByText('Tavo').first()).toBeVisible();
    await expectScreenPasses(p, `Ajudar, o aliado ${where}`);
    await help.locator('label', { hasText: 'Tavo' }).click();
    await help.getByRole('button', { name: 'Continuar' }).click();
    await expect(help.getByText(/Vantagem no próximo teste de Percepção/)).toBeVisible();
    await expectScreenPasses(p, `Ajudar, a tarefa ${where}`);
    await p.keyboard.press('Escape');
    await expect(p.getByRole('dialog')).toHaveCount(0);

    // Esconder-se (the bonus action of the Ação Ardilosa): the roll, the wait, the master's card and the result.
    await openActionTab(p, 'Ladino');
    await p.getByRole('button', { name: 'Usar Ação Ardilosa: Esconder' }).click();
    const hide = p.getByRole('dialog');
    await expect(hide.getByText('Seu teste de Furtividade')).toBeVisible();
    await expectScreenPasses(p, `Esconder-se, o teste ${where}`);
    await typeD20(hide, 20);
    await expect(hide.getByText(/Esperando o mestre/)).toBeVisible();
    await expectScreenPasses(p, `Esconder-se, esperando o mestre ${where}`);
    await expect(m.getByTestId('hide-card')).toBeVisible();
    await expectScreenPasses(m, `O cartão de Esconder do mestre ${where}`);
    await m.getByTestId('hide-card').getByRole('button', { name: /^Aplicar/ }).click();
    await expect(hide.getByText(/Você está escondid/)).toBeVisible();
    await expectScreenPasses(p, `Esconder-se, o resultado ${where}`);
    await closeSheet(hide);

    // Agarrar: the target, the wait for the master and his card, the result.
    await openActionTab(p, 'Ataques');
    await p.getByRole('button', { name: /Agarrar: escolher o alvo/ }).click();
    const grapple = p.getByRole('dialog');
    await viaTargetList(p, grapple);
    await grapple.getByText('Tenho uma mão livre').click();
    await grapple.locator('label', { hasText: 'Goblin 1' }).click();
    await expectScreenPasses(p, `Agarrar, o alvo ${where}`);
    await grapple.getByRole('button', { name: 'Rolar a disputa' }).click();
    await expect(grapple.getByText(/Seu teste de/)).toBeVisible();
    await expectScreenPasses(p, `Agarrar, a rolagem ${where}`);
    await typeD20(grapple, 20);
    await expect(grapple.getByText(/Esperando o mestre/)).toBeVisible();
    await expectScreenPasses(p, `Agarrar, esperando o mestre ${where}`);
    const card = m.getByTestId('contest-card');
    await expect(card).toBeVisible();
    await expectScreenPasses(m, `O cartão da disputa do mestre ${where}`);
    await card.locator('label', { hasText: 'Atletismo' }).click();
    await typeD20(card, 3);
    await expect(grapple.getByText('Você venceu a disputa.')).toBeVisible();
    await expectScreenPasses(p, `Agarrar, o resultado ${where}`);
    await closeSheet(grapple);

    // The goblin grapples her: she chooses the skill and rolls.
    await p.getByRole('button', { name: 'Encerrar turno' }).click();
    // The player's end of turn lands first: passing the turns before it would end Vex's turn twice.
    await expect(p.getByRole('heading', { name: 'Sua vez, Vex' })).toHaveCount(0);
    const enc = await passTurnsToAndWait(m, campaignId, 'Goblin 2', [m, p]);
    // Goblin 2 steps beside Vex (on 8, 9), within the reach of a grapple.
    await combatRPC(m, 'MoveCombatant', { campaignId, encounterId: enc.id, combatantId: idOf(enc, 'Goblin 2'), col: 8, row: 8, forced: true });
    await contestRPC(m, 'StartContest', {
      campaignId,
      encounterId: enc.id,
      initiatorId: idOf(enc, 'Goblin 2'),
      targetId: idOf(enc, 'Vex'),
      purpose: 'CONTEST_PURPOSE_GRAPPLE',
      roll: { d20Faces: { faces: [18] } },
    });
    const answer = p.getByRole('dialog');
    await expect(answer).toContainText('Goblin 2 tenta agarrar você');
    await expectScreenPasses(p, `A disputa de quem é agarrado, a escolha ${where}`);
    await answer.locator('label', { hasText: 'Acrobacia' }).click();
    await typeD20(answer, 2);
    await expect(answer.getByText(/Você perdeu a disputa/)).toBeVisible();
    await expectScreenPasses(p, `A disputa de quem é agarrado, o resultado ${where}`);
  } finally {
    await done().catch(() => undefined);
  }
}

test('as disputas e as ações especiais passam no axe e nas conferências de layout no tema claro, no desktop', { tag: ['@a11y', '@RN-34'] }, async ({ browser }) => {
  test.setTimeout(300_000);
  await scanContestScreens(browser, 'light', 1280);
});

test('as disputas e as ações especiais passam no axe e nas conferências de layout no tema escuro, no desktop', { tag: ['@a11y', '@RN-34'] }, async ({ browser }) => {
  test.setTimeout(300_000);
  await scanContestScreens(browser, 'dark', 1280);
});

test('as disputas e as ações especiais passam no axe e nas conferências de layout no tema claro, no celular', { tag: ['@a11y', '@RN-34'] }, async ({ browser }) => {
  test.setTimeout(300_000);
  await scanContestScreens(browser, 'light', 390);
});

test('as disputas e as ações especiais passam no axe e nas conferências de layout no tema escuro, no celular', { tag: ['@a11y', '@RN-34'] }, async ({ browser }) => {
  test.setTimeout(300_000);
  await scanContestScreens(browser, 'dark', 390);
});

// W7-X: the group check outside a combat (the master's request and open cards, the player's sheet) and the surprise card of the
// combat's setup, with the state of the one who is surprised.
async function scanGroupCheckScreens(browser: Browser, colorScheme: 'light' | 'dark', width: number): Promise<void> {
  const viewport = sizeOf(width);
  const master = await browser.newContext({ storageState: authStatePath('Mestre Teste'), colorScheme, viewport, ...featShotScale });
  const player = await browser.newContext({ storageState: authStatePath('Jogador Teste'), colorScheme, viewport });
  const m = await master.newPage();
  const p = await player.newPage();
  const where = `(${colorScheme}, ${width}px)`;
  let campaignId = '';
  try {
    await m.goto('/');
    await p.goto('/');
    const table = await tableForCombat(m, p, `Acessibilidade Teste em grupo ${Date.now()}`, true, true, { build: vex, sheet: { weaponKeys: ['equipment:shortsword'] } });
    campaignId = table.campaignId;
    await openSessionPage(m, campaignId);
    await openSessionPage(p, campaignId);

    await m.getByRole('button', { name: 'Pedir teste em grupo' }).click();
    const ask = m.getByTestId('group-ask');
    await expect(ask).toBeVisible();
    await expectScreenPasses(m, `O pedido do teste em grupo ${where}`);
    await ask.getByLabel('Teste', { exact: true }).selectOption({ label: 'Furtividade' });
    await ask.getByLabel(/^CD \(/).fill('13');
    await ask.getByRole('button', { name: 'Pedir o teste' }).click();
    const sheet = p.getByRole('dialog');
    // A party of one: "Todos" is one character, so the request is a check of its own.
    await expect(sheet.getByText('O mestre pede um teste de Furtividade.')).toBeVisible();
    await expectScreenPasses(p, `O teste em grupo, a rolagem ${where}`);
    await typeD20(sheet, 15);
    await expect(sheet.getByText(/Esperando o mestre/)).toBeVisible();
    await expectScreenPasses(p, `O teste em grupo, esperando o mestre ${where}`);
    const open = m.getByTestId('group-open');
    await expect(open).toContainText('1 de 1 responderam');
    await expectScreenPasses(m, `O teste em grupo aberto do mestre ${where}`);
    await open.getByRole('button', { name: 'Encerrar o teste' }).click();
    await expect(sheet.getByTestId('group-wait')).toHaveCount(0);
    await expect(sheet.getByText('O resultado fica com o mestre.')).toBeVisible();
    await expectScreenPasses(p, `O teste em grupo, o resultado ${where}`);
    await closeSheet(sheet);

    // The combat's setup: "Quem está surpreso?", then the player's own state.
    let enc = await startEncounterRPC(m, table, [{ characterId: table.goblinId, count: 2, hidden: false }]);
    await waitForEncounterRevision(m, enc);
    const card = m.getByTestId('surprise-card');
    await expect(card).toContainText('Quem está surpreso?');
    await expectScreenPasses(m, `Quem está surpreso? ${where}`);
    await card.locator('label:has(input[aria-label="Surpreso: Vex"])').click();
    await expect(card.getByLabel('Surpreso: Vex')).toBeChecked();
    for (const c of enc.combatants) {
      enc = await combatRPC(m, 'SubmitInitiative', { campaignId, encounterId: enc.id, combatantId: c.id, d20Face: c.label === 'Vex' ? 20 : 3 });
    }
    for (const [label, [col, row]] of Object.entries({ Vex: [8, 9], 'Goblin 1': [9, 9], 'Goblin 2': [14, 10] })) {
      enc = await combatRPC(m, 'MoveCombatant', { campaignId, encounterId: enc.id, combatantId: idOf(enc, label), col, row });
    }
    await combatRPC(m, 'BeginCombat', { campaignId, encounterId: enc.id });
    await expect(p.getByText(/Você está surpres[oa] neste turno/)).toBeVisible();
    await expectScreenPasses(p, `A surpresa do jogador ${where}`);
    await expect(m.getByRole('button', { name: 'Agir por Vex' })).toBeDisabled();
    await expectScreenPasses(m, `A vez de quem está surpreso, do mestre ${where}`);
  } finally {
    if (campaignId) {
      await endOpenSessionRPC(m, campaignId);
    }
    await master.close();
    await player.close();
  }
}

test('o teste em grupo e a surpresa passam no axe e nas conferências de layout no tema claro, no desktop', { tag: ['@a11y', '@RN-34'] }, async ({ browser }) => {
  test.setTimeout(300_000);
  await scanGroupCheckScreens(browser, 'light', 1280);
});

test('o teste em grupo e a surpresa passam no axe e nas conferências de layout no tema escuro, no desktop', { tag: ['@a11y', '@RN-34'] }, async ({ browser }) => {
  test.setTimeout(300_000);
  await scanGroupCheckScreens(browser, 'dark', 1280);
});

test('o teste em grupo e a surpresa passam no axe e nas conferências de layout no tema claro, no celular', { tag: ['@a11y', '@RN-34'] }, async ({ browser }) => {
  test.setTimeout(300_000);
  await scanGroupCheckScreens(browser, 'light', 390);
});

test('o teste em grupo e a surpresa passam no axe e nas conferências de layout no tema escuro, no celular', { tag: ['@a11y', '@RN-34'] }, async ({ browser }) => {
  test.setTimeout(300_000);
  await scanGroupCheckScreens(browser, 'dark', 390);
});

// #1643: the d4 field a physical-dice table opens on an asked check, on the player's sheet and in the master's row, and the
// effect's line of the written roll on both.
async function scanAskedCheckDieScreens(browser: Browser, colorScheme: 'light' | 'dark', width: number): Promise<void> {
  const viewport = sizeOf(width);
  const master = await browser.newContext({ storageState: authStatePath('Mestre Teste'), colorScheme, viewport, ...featShotScale });
  const player = await browser.newContext({ storageState: authStatePath('Jogador Teste'), colorScheme, viewport });
  const m = await master.newPage();
  const p = await player.newPage();
  const where = `(${colorScheme}, ${width}px)`;
  let campaignId = '';
  try {
    await m.goto('/');
    await p.goto('/');
    const table = await tableForCombat(m, p, `Acessibilidade d4 do teste ${Date.now()}`);
    campaignId = table.campaignId;
    await setDiceModeRPC(m, campaignId, 'DICE_MODE_PHYSICAL');
    await addCharacterEffectRPC(m, campaignId, 'spell:guidance', [table.characterId]);
    await openSessionPage(m, campaignId);
    await openSessionPage(p, campaignId);
    await m.getByRole('button', { name: 'Pedir teste em grupo' }).click();
    await m.getByTestId('group-ask').getByRole('button', { name: 'Pedir o teste' }).click();

    // The master's row first: it is refused, so the check still waits for the player.
    const open = m.getByTestId('group-open');
    await open.getByRole('button', { name: 'Rolar por Pensantus' }).click();
    await open.getByLabel(/Role 1d20/).fill('9');
    await open.getByRole('button', { name: /^Confirmar/ }).click();
    await expect(open.getByLabel('Resultado do d4 (Outra fonte)')).toBeVisible();
    await expectScreenPasses(m, `O d4 do teste pedido, a linha do mestre ${where}`);

    const sheet = p.getByRole('dialog');
    await sheet.getByLabel(/Role 1d20/).fill('11');
    await sheet.getByRole('button', { name: /^Confirmar/ }).click();
    await expect(sheet.getByLabel('Resultado do d4 (Outra fonte)')).toBeVisible();
    await expectScreenPasses(p, `O d4 do teste pedido, a folha do jogador ${where}`);

    // Once written, the effect's line is on the player's result and under the name in the master's list.
    await sheet.getByLabel('Resultado do d4 (Outra fonte)').fill('3');
    await sheet.getByRole('button', { name: /^Confirmar/ }).click();
    await expect(sheet).toContainText('Orientação +1d4: 3');
    await expectScreenPasses(p, `O efeito somado ao teste pedido, o resultado do jogador ${where}`);
    await expect(open).toContainText('Orientação +1d4: 3');
    await expectScreenPasses(m, `O efeito somado ao teste pedido, a lista do mestre ${where}`);
  } finally {
    if (campaignId) {
      await endOpenSessionRPC(m, campaignId);
    }
    await master.close();
    await player.close();
  }
}

for (const [colorScheme, width, place] of [
  ['light', 1280, 'no tema claro, no desktop'],
  ['dark', 1280, 'no tema escuro, no desktop'],
  ['light', 390, 'no tema claro, no celular'],
  ['dark', 390, 'no tema escuro, no celular'],
] as const) {
  test(`o d4 de um efeito num teste pedido passa no axe e nas conferências de layout ${place}`, { tag: ['@a11y', '@RN-34'] }, async ({ browser }) => {
    test.setTimeout(240_000);
    await scanAskedCheckDieScreens(browser, colorScheme, width);
  });
}

/**
 * A saving throw that fails with no die (SRD 5.1): Pensantus at 0 hit points is asked for a Dexterity save by the whole table and by a
 * scene's action. The player's card, sheet and result, the master's member row and the line of the scene roll.
 */
async function scanAutoFailScreens(browser: Browser, colorScheme: 'light' | 'dark', width: number): Promise<void> {
  const viewport = sizeOf(width);
  const master = await browser.newContext({ storageState: authStatePath('Mestre Teste'), colorScheme, viewport, ...featShotScale });
  const player = await browser.newContext({ storageState: authStatePath('Jogador Teste'), colorScheme, viewport });
  const m = await master.newPage();
  const p = await player.newPage();
  const where = `(${colorScheme}, ${width}px)`;
  let campaignId = '';
  try {
    await m.goto('/');
    await p.goto('/');
    const table = await tableForScenes(m, p, `Acessibilidade falha automática ${Date.now()}`, false);
    campaignId = table.campaignId;
    await addActionRPC(m, table, table.cartId, { key: 'save:dex', name: 'Passar pelas lâminas', dc: 14 });
    await addActionRPC(m, table, table.cartId, { key: 'save:str', name: 'Segurar a grade que cai' });
    await adjustVitalsRPC(m, campaignId, table.characterId, { hitPointsCurrent: 0 });
    await openSessionPage(m, campaignId);
    await openSessionPage(p, campaignId);
    const reason = 'A 0 pontos de vida: falha sem rolar nos testes de resistência de Força e de Destreza.';

    // The check the master asks: the list, the player's sheet before and after "Continuar", and the card.
    await m.getByRole('button', { name: 'Pedir teste em grupo' }).click();
    const ask = m.getByTestId('group-ask');
    await ask.getByLabel('Teste', { exact: true }).selectOption({ label: 'Teste de resistência de Destreza' });
    await ask.getByLabel(/^CD \(/).fill('13');
    await ask.getByRole('button', { name: 'Pedir o teste' }).click();
    const open = m.getByTestId('group-open');
    await expect(open).toContainText('A 0 pontos de vida · sem rolagem');
    await expect(open).toContainText('1 de 1 responderam');
    await expectScreenPasses(m, `Teste com falha automática, a lista do mestre ${where}`);
    const check = p.getByRole('dialog');
    await expect(check.getByTestId('auto-fail-reason')).toContainText(reason);
    await p.waitForFunction(() => document.getAnimations().every((a) => a.playState !== 'running'));
    await expectScreenPasses(p, `Teste com falha automática, a folha ${where}`);
    await closeSheet(check);
    await expect(p.getByRole('button', { name: 'Abrir a folha' })).toBeVisible();
    await expectScreenPasses(p, `Teste com falha automática, o cartão ${where}`);
    await p.getByRole('button', { name: 'Abrir a folha' }).click();
    await check.getByRole('button', { name: 'Continuar' }).click();
    await expect(check.getByText('Sem rolagem.')).toBeVisible();
    await expect(check.getByText(/Esperando o mestre/)).toBeVisible();
    await expectScreenPasses(p, `Teste com falha automática, esperando o mestre ${where}`);
    await closeSheet(check);
    await open.getByRole('button', { name: 'Encerrar o teste' }).click();

    // The scene's actions: the sheet of each save, the result and the master's line.
    await openSceneRPC(m, campaignId, table.cartId);
    const scene = p.getByRole('region', { name: 'Cena: A carroça tombada' });
    await scene.getByRole('button', { name: 'Rolar Segurar a grade que cai' }).click();
    const strength = p.getByRole('dialog', { name: 'Rolar Segurar a grade que cai' });
    await expect(strength.getByTestId('auto-fail')).toContainText('Força');
    await p.waitForFunction(() => document.getAnimations().every((a) => a.playState !== 'running'));
    await expectScreenPasses(p, `Ação com falha automática, Força ${where}`);
    await strength.getByRole('button', { name: 'Fechar' }).click();
    await scene.getByRole('button', { name: 'Rolar Passar pelas lâminas' }).click();
    const sheet = p.getByRole('dialog', { name: 'Rolar Passar pelas lâminas' });
    await expect(sheet.getByTestId('auto-fail-reason')).toContainText(reason);
    await p.waitForFunction(() => document.getAnimations().every((a) => a.playState !== 'running'));
    await expectScreenPasses(p, `Ação com falha automática, Destreza ${where}`);
    await sheet.getByRole('button', { name: 'Continuar' }).click();
    await expect(sheet.getByText('Sem rolagem.')).toBeVisible();
    await expectScreenPasses(p, `Ação com falha automática, resultado ${where}`);
    await sheet.getByRole('button', { name: 'Voltar à cena' }).click();
    await expect(scene.getByText('Sem rolagem.')).toBeVisible();
    await expectScreenPasses(p, `Cena do jogador com uma falha automática ${where}`);
    await m.getByRole('list', { name: 'Rolagens de Passar pelas lâminas' }).getByRole('button').click();
    await expect(m.getByText('Falha automática · A 0 pontos de vida, sem rolagem')).toBeVisible();
    await expectScreenPasses(m, `Cena do mestre, a linha da falha automática ${where}`);
  } finally {
    if (campaignId) {
      await endOpenSessionRPC(m, campaignId);
    }
    await master.close();
    await player.close();
  }
}

test('o teste de resistência sem dado passa no axe e nas conferências de layout no tema claro, no desktop', { tag: ['@a11y', '@RN-34'] }, async ({ browser }) => {
  test.setTimeout(300_000);
  await scanAutoFailScreens(browser, 'light', 1280);
});

test('o teste de resistência sem dado passa no axe e nas conferências de layout no tema escuro, no celular', { tag: ['@a11y', '@RN-34'] }, async ({ browser }) => {
  test.setTimeout(300_000);
  await scanAutoFailScreens(browser, 'dark', 390);
});

// The free dice roller (MR-052): the header's "Dados" button, and the sheet of a phone or the dialog of a desktop for
// both roles: the form, the master's "Só eu" chosen and the result card. The button off while the stream reconnects is
// covered by the header's spec: Playwright's offline mode does not end a stream that is already open.
async function scanFreeDiceScreens(browser: Browser, colorScheme: 'light' | 'dark', width: number): Promise<void> {
  test.setTimeout(240_000);
  const where = `(${colorScheme}, ${width}px)`;
  const { m, p, done } = await diceTable(browser, `Acessibilidade rolar dados ${Date.now()}`, { master: width, player: width }, colorScheme);
  try {
    await expect(m.getByRole('button', { name: 'Dados', exact: true })).toBeEnabled();
    await expectScreenPasses(m, `Sessão com o botão Dados, mestre ${where}`);
    await expectScreenPasses(p, `Sessão com o botão Dados, jogador ${where}`);

    // The player: the form, then the result card of 2d6 + 3.
    const playerSheet = await openDice(p);
    await expectScreenPasses(p, `Rolar dados, jogador ${where}`);
    await playerSheet.getByRole('button', { name: '2d6', exact: true }).click();
    await stepModifier(playerSheet, 0, 3);
    await playerSheet.getByRole('button', { name: 'Rolar 2d6 + 3', exact: true }).click();
    await expect(playerSheet.locator('app-free-roll-card .card__line')).toContainText('2d6 + 3 = ');
    await expect(playerSheet.getByRole('button', { name: 'Rolar 2d6 + 3 de novo' })).toBeEnabled();
    await expectScreenPasses(p, `Rolar dados, o resultado do jogador ${where}`);

    // The master's page shows the player's roll on the dice overlay. The suite runs with reduced motion, so the dice sit
    // still in a card that leaves the page usable: scan it with the "Som dos dados" toggle (off, a 44 px target) and close it.
    const overlay = m.locator('app-roll-overlay');
    await expect(overlay.locator('.result')).toContainText('Rolagem livre · 2d6 + 3', { timeout: 15_000 });
    const sound = overlay.getByRole('button', { name: 'Som dos dados' });
    await expect(sound).toHaveAttribute('aria-pressed', 'false');
    expect((await sound.boundingBox())?.height).toBeGreaterThanOrEqual(44);
    await expectScreenPasses(m, `Rolar dados, a animação dos dados do mestre ${where}`);
    await overlay.getByRole('button', { name: 'Fechar' }).click();
    await expect(overlay.locator('.result')).toBeHidden();

    await p.keyboard.press('Escape');
    await expect(playerSheet).toBeHidden();

    // The master: the form with "Para a mesa", with "Só eu" chosen, and the secret result with its badge.
    const masterSheet = await openDice(m);
    await expectScreenPasses(m, `Rolar dados, mestre, para a mesa ${where}`);
    await masterSheet.getByRole('radiogroup', { name: 'Quem vê' }).locator('label', { hasText: 'Só eu' }).click();
    await expect(masterSheet.getByRole('button', { name: 'Rolar 1d20, só eu', exact: true })).toBeVisible();
    await expectScreenPasses(m, `Rolar dados, mestre, só eu ${where}`);
    await masterSheet.getByRole('button', { name: 'Rolar 1d20, só eu', exact: true }).click();
    await expect(masterSheet.getByText('Só você viu esta rolagem.')).toBeVisible();
    await expectScreenPasses(m, `Rolar dados, o resultado secreto do mestre ${where}`);
    await m.keyboard.press('Escape');
    await expect(masterSheet).toBeHidden();
  } finally {
    await done();
  }
}

test('o rolador de dados livre passa no axe e nas conferências de layout no tema claro, no desktop', { tag: ['@a11y', '@MR-052'] }, async ({ browser }) => {
  await scanFreeDiceScreens(browser, 'light', 1280);
});

test('o rolador de dados livre passa no axe e nas conferências de layout no tema claro, no celular', { tag: ['@a11y', '@MR-052'] }, async ({ browser }) => {
  await scanFreeDiceScreens(browser, 'light', 390);
});

test('o rolador de dados livre passa no axe e nas conferências de layout no tema escuro, no desktop', { tag: ['@a11y', '@MR-052'] }, async ({ browser }) => {
  await scanFreeDiceScreens(browser, 'dark', 1280);
});

test('o rolador de dados livre passa no axe e nas conferências de layout no tema escuro, no celular', { tag: ['@a11y', '@MR-052'] }, async ({ browser }) => {
  await scanFreeDiceScreens(browser, 'dark', 390);
});

// The scene's conversation (MR-051, RN-36): the empty panel, the lines (a narration, a whisper, an NPC), the "Para"
// chooser open (a dialog on a computer, a bottom sheet on a phone) and, on a phone, the "Conversa" tab with its unread
// count and the full-screen view. Each scan waits for the state it names: a line, the tab's name, the chooser's line.
async function scanConversationScreens(browser: Browser, colorScheme: 'light' | 'dark', width: number): Promise<void> {
  const table = await openConversaTable(browser, `Acessibilidade conversa ${Date.now()}`, { width, colorScheme });
  const { master: m, pensantus: p } = table;
  const where = `(${colorScheme}, ${width}px)`;
  const phone = width < 768;
  const openChat = async (page: Page) => {
    if (phone) {
      await page.getByRole('button', { name: /^Conversa( \d+, \d+ mensage(?:m|ns) novas?)?$/ }).click();
    }
    // The empty feed is not drawn; the panel is there once its message box is.
    await expect(messageBoxOf(page)).toBeVisible();
  };
  try {
    await openChat(m);
    await expect(m.getByText('A conversa começa quando o mestre narrar a cena.')).toBeVisible();
    await expectScreenPasses(m, `Conversa vazia, do mestre ${where}`);

    // The chooser, with two ways to choose and its live line.
    await m.getByLabel('Para', { exact: true }).click();
    const chooser = m.getByRole('dialog', { name: 'Quem lê esta mensagem?' });
    await chooser.locator('label', { hasText: 'Só algumas pessoas' }).click();
    await chooser.getByRole('checkbox', { name: /^Pensantus/ }).check();
    await expect(chooser.getByRole('status')).toContainText('Pensantus lê esta mensagem.');
    await expectScreenPasses(m, `Conversa, quem lê esta mensagem ${where}`);
    await chooser.getByRole('button', { name: 'Pronto' }).click();
    await expect(chooser).toBeHidden();

    const whisper = `Um sussurro só para Pensantus ${Date.now()}`;
    await say(m, whisper);
    await expect(lineOf(m, whisper)).toContainText('só para Pensantus');
    await chooseReaders(m, []);
    const narration = `A taverna fica em silêncio quando você entra ${Date.now()}`;
    await say(m, narration);
    await expect(lineOf(m, narration)).toBeVisible();
    await m.getByRole('combobox', { name: 'Falar como' }).click();
    await m.getByRole('option', { name: /^Capitão Goblin/ }).click();
    const npc = `Quem ousa entrar no meu covil? ${Date.now()}`;
    await say(m, npc);
    await expect(lineOf(m, npc)).toContainText('Capitão Goblin');
    await expectScreenPasses(m, `Conversa, do mestre com as linhas ${where}`);

    // The player: on a phone the tab says there is news, then the full-screen view.
    if (phone) {
      await expect(p.getByRole('button', { name: /^Conversa \d+, \d+ mensage(?:m|ns) novas?$/ })).toBeVisible();
      // The notice at the top of the page says the same, in view without scrolling; it is awaited by its words.
      const notice = p.getByRole('button', { name: /^Conversa: \d+ mensage(?:m|ns) novas? Abrir$/ });
      await expect(notice).toBeVisible();
      await expect(notice).toBeInViewport();
      await expectScreenPasses(p, `Aviso de mensagens novas no topo e aba Conversa com mensagens novas ${where}`);
    }
    await openChat(p);
    await expect(lineOf(p, npc)).toBeVisible();
    await expect(lineOf(p, whisper)).toContainText('Sussurro do mestre · só você lê');
    await expectScreenPasses(p, `Conversa, do jogador ${where}`);

    // Signed out with a line typed: the sentence, "Entrar" and what signing in loses.
    await messageBoxOf(p).fill('Eu abro a porta devagar.');
    await p.context().clearCookies();
    await p.getByRole('button', { name: 'Enviar', exact: true }).click();
    await expect(p.getByText('Você saiu da conta. Entre de novo para continuar.').first()).toBeVisible();
    await expectScreenPasses(p, `Conversa, de quem saiu da conta ${where}`);
  } finally {
    await table.close();
  }
}

test('a conversa da cena passa no axe e nas conferências de layout no tema claro, no desktop', { tag: ['@a11y', '@MR-051', '@RN-36'] }, async ({ browser }) => {
  test.setTimeout(240_000);
  await scanConversationScreens(browser, 'light', 1280);
});

test('a conversa da cena passa no axe e nas conferências de layout no tema escuro, no desktop', { tag: ['@a11y', '@MR-051', '@RN-36'] }, async ({ browser }) => {
  test.setTimeout(240_000);
  await scanConversationScreens(browser, 'dark', 1280);
});

test('a conversa da cena passa no axe e nas conferências de layout no tema claro, no celular', { tag: ['@a11y', '@MR-051', '@RN-36'] }, async ({ browser }) => {
  test.setTimeout(240_000);
  await scanConversationScreens(browser, 'light', 390);
});

test('a conversa da cena passa no axe e nas conferências de layout no tema escuro, no celular', { tag: ['@a11y', '@MR-051', '@RN-36'] }, async ({ browser }) => {
  test.setTimeout(240_000);
  await scanConversationScreens(browser, 'dark', 390);
});

/**
 * The session bar and the pinned nav (compact screens): the bar is one row of 56 px for the master and the player, the
 * master's "Sessão" menu and the end asked in place under it pass the scans, and on a phone the nav sits at the bottom of the screen.
 */
async function scanSessionBar(browser: Browser, colorScheme: 'light' | 'dark', width: number): Promise<void> {
  const phone = width < 768;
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
    const table = await tableWithPensantus(m, p, `Acessibilidade barra ${Date.now()}`);
    campaignId = table.campaignId;
    await startSessionRPC(m, campaignId);
    await openSessionPage(p, campaignId);
    await openSessionPage(m, campaignId);

    for (const [who, page] of [['mestre', m], ['jogador', p]] as const) {
      const bar = page.locator('app-session-header .bar');
      await expect(bar).toBeVisible();
      const box = await bar.boundingBox();
      // 60 px on a computer, 56 px on a phone (C6-10).
      const barHeight = phone ? 56 : 60;
      expect(box?.height).toBeGreaterThanOrEqual(barHeight - 1);
      expect(box?.height).toBeLessThanOrEqual(barHeight + 1);
      await expect(page.getByRole('link', { name: /^Voltar para a campanha/ })).toBeVisible();
      await expect(page.getByRole('button', { name: /^Dados|^Rolando/ })).toBeVisible();
      await expectScreenPasses(page, `Barra da sessão, ${who} ${where}`);
      if (phone) {
        const nav = page.getByRole('navigation', { name: 'Seções da sessão' });
        await expect(nav).toBeVisible();
        const navBox = await nav.boundingBox();
        expect(Math.round((navBox?.y ?? 0) + (navBox?.height ?? 0))).toBe(viewport.height);
        // The open section is a 48 px pill, and nothing sits under the nav: the footer's links are not drawn on a live phone screen.
        const pill = await nav.locator('[aria-current="true"]').boundingBox();
        expect(Math.round(pill?.height ?? 0)).toBe(48);
        // The footer arrives when the browser is idle: wait for it, so the next line judges the CSS and not an absent footer.
        await expect(page.getByRole('navigation', { name: 'Rodapé', includeHidden: true })).toBeAttached();
        await expect(page.getByRole('link', { name: 'Termos de uso' })).toBeHidden();
      }
    }

    // The master's menu, then the end asked in place with "Cancelar" focused.
    await openSessionMenu(m);
    await expect(m.getByRole('menuitem', { name: 'Copiar link da sessão' })).toBeVisible();
    await expectScreenPasses(m, `Menu Sessão aberto ${where}`);
    await m.getByRole('menuitem', { name: 'Encerrar sessão' }).click();
    const ask = m.getByRole('group', { name: /Encerrar a sessão \d+\? Ela não reabre depois\./ });
    await expect(ask).toBeVisible();
    await expect(ask.getByRole('button', { name: 'Cancelar' })).toBeFocused();
    await expectScreenPasses(m, `Encerrar a sessão perguntado no lugar ${where}`);
    await ask.getByRole('button', { name: 'Cancelar' }).click();
    await expect(ask).toHaveCount(0);

    // With a combat being set up, the same question says first that the end takes it (#1626).
    await startTheatreFightRPC(m, campaignId);
    await openSessionMenu(m);
    await m.getByRole('menuitem', { name: 'Encerrar sessão' }).click();
    await expect(ask).toContainText('O combate que você está montando acaba com a sessão');
    await expectScreenPasses(m, `Encerrar a sessão com um combate ${where}`);
    await ask.getByRole('button', { name: 'Cancelar' }).click();
    await expect(ask).toHaveCount(0);
  } finally {
    if (campaignId) {
      await endOpenSessionRPC(m, campaignId);
    }
    await master.close();
    await player.close();
  }
}

test('a barra da sessão, o menu "Sessão" e a navegação fixa passam no axe e nas conferências de layout no tema claro, no desktop', { tag: ['@a11y', '@MR-011', '@MR-032'] }, async ({ browser }) => {
  test.setTimeout(240_000);
  await scanSessionBar(browser, 'light', 1280);
});

test('a barra da sessão, o menu "Sessão" e a navegação fixa passam no axe e nas conferências de layout no tema escuro, no celular', { tag: ['@a11y', '@MR-011', '@MR-032'] }, async ({ browser }) => {
  test.setTimeout(240_000);
  await scanSessionBar(browser, 'dark', 390);
});

test('a barra da sessão, o menu "Sessão" e a navegação fixa passam no axe e nas conferências de layout no tema claro, no celular de 320', { tag: ['@a11y', '@MR-011', '@MR-032'] }, async ({ browser }) => {
  test.setTimeout(240_000);
  await scanSessionBar(browser, 'light', 320);
});

/** The master acts for a player's character (MR-053, C8-01 to C8-04): the character's card with "Agir por", the rail while acting, the target
 * asked for the character, and the card of a downed character, whose death save leads the turn. */
async function scanMasterActs(browser: Browser, colorScheme: 'light' | 'dark', width: number): Promise<void> {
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
    const table = await tableForCombat(m, p, `Acessibilidade mestre age ${Date.now()}`, true, true, { sheet: pensantusCasting });
    campaignId = table.campaignId;
    await beginAttackCombatRPC(m, table, { Pensantus: 20, 'Capitão Goblin': 15, 'Goblin 1': 5, 'Goblin 2': 4 });

    await openSessionPage(m, campaignId);
    await expect(m.getByRole('button', { name: 'Agir por Pensantus' })).toBeVisible();
    await expectScreenPasses(m, `O mestre, a vez de Pensantus com "Agir por" ${where}`);
    await m.getByRole('button', { name: 'Agir por Pensantus' }).click();
    await expect(m.getByText('Você está agindo por Pensantus')).toBeVisible();
    await expectScreenPasses(m, `O mestre age por Pensantus ${where}`);
    await m.getByRole('button', { name: 'Atacar com Raio de Fogo' }).click();
    await expect(m.getByRole('region', { name: 'Escolha do alvo' })).toBeVisible();
    await expectScreenPasses(m, `O mestre escolhe o alvo de Pensantus no mapa ${where}`);
    await m.getByRole('region', { name: 'Escolha do alvo' }).getByRole('button', { name: 'Cancelar' }).click();
    await m.getByRole('button', { name: 'Voltar ao mestre' }).click();

    // A downed character: the death save leads the turn, "Próximo turno" is the dashed button.
    await adjustVitalsRPC(m, campaignId, table.characterId, { hitPointsCurrent: 0 });
    const enc = await getEncounterRPC(m, campaignId);
    await combatRPC(m, 'EndTurn', { campaignId, encounterId: enc.id, expectedCombatantId: enc.currentCombatantId });
    await passTurnsToAndWait(m, campaignId, 'Pensantus', m);
    await expect(m.getByRole('heading', { name: 'Pensantus está caído: teste contra a morte' })).toBeVisible();
    await expectScreenPasses(m, `O mestre, o teste contra a morte de Pensantus ${where}`);
    await m.getByRole('button', { name: 'Digitar o resultado' }).click();
    await expectScreenPasses(m, `O mestre digita o teste contra a morte ${where}`);
  } finally {
    if (campaignId) {
      await endOpenSessionRPC(m, campaignId);
    }
    await master.close();
    await player.close();
  }
}

test('o mestre agir por um personagem passa no axe e nas conferências de layout no tema claro, no desktop', { tag: ['@a11y', '@MR-053'] }, async ({ browser }) => {
  test.setTimeout(240_000);
  await scanMasterActs(browser, 'light', 1280);
});

test('o mestre agir por um personagem passa no axe e nas conferências de layout no tema escuro, no celular', { tag: ['@a11y', '@MR-053'] }, async ({ browser }) => {
  test.setTimeout(240_000);
  await scanMasterActs(browser, 'dark', 390);
});

/** The Tela da mesa (#648): the master's panel in the live session (open, then with a pin that has a dashed row beside it) and the TV tab it opens
 * (the waiting screen, the map with a roll, the combat on the map), in one table with the fog on. The TV tab is a page of the master's own context. */
async function scanTableScreen(browser: Browser, colorScheme: 'light' | 'dark', width: number): Promise<void> {
  const viewport = { width, height: 900 };
  const master = await browser.newContext({ storageState: authStatePath('Mestre Teste'), colorScheme, viewport, ...featShotScale });
  const pensantusPlayer = await browser.newContext({ storageState: authStatePath('Jogador Teste'), colorScheme, viewport });
  const torenPlayer = await browser.newContext({ storageState: authStatePath('E-mail Não Verificado'), colorScheme, viewport });
  const m = await master.newPage();
  const where = `(${colorScheme}, ${width}px)`;
  let campaignId = '';
  try {
    const ap = await pensantusPlayer.newPage();
    const bp = await torenPlayer.newPage();
    await Promise.all([m.goto('/'), ap.goto('/'), bp.goto('/')]);
    const table = await tableForFog(m, ap, bp, `Acessibilidade tela da mesa ${Date.now()}`);
    campaignId = table.campaignId;
    const fog = await callRPC(m, 'meurpg.maps.v1.MapService/SetMapFog', { campaignId, mapId: table.mapId, groupVision: true });
    expect(fog.ok(), await fog.text()).toBeTruthy();
    await openSessionPage(m, campaignId);

    const tv = await master.newPage();
    await tv.goto(tvRoute(campaignId));
    await expect(tv.locator('app-fog-map img[src$="as=tv"]').first()).toBeVisible();

    // The panel with the TV open and following the table.
    const panel = await openTvPanel(m);
    await expect(panel.getByTestId('tv-state')).toContainText('Aberta');
    await expect(panel.getByTestId('tv-pin-combat').getByRole('radio')).toBeDisabled();
    await expectScreenPasses(m, `Tela da mesa, o painel aberto ${where}`);

    // Pinned to the waiting screen: the combat row stays dashed, with its reason.
    await chooseRow(panel, 'tv-pin-idle');
    await expect(panel.getByTestId('tv-now')).toContainText('A tela de espera, fixa.');
    await expectScreenPasses(m, `Tela da mesa, a TV fixa na espera e a linha tracejada ${where}`);
    await expect(tv.getByRole('heading', { level: 2, name: 'Nada à mostra ainda' })).toBeVisible();
    await expectLoaded(tv);
    await expectScreenPasses(tv, `A TV, a tela de espera ${where}`);

    // Following the table again: the map the group sees, with a roll beside it.
    await chooseRow(panel, 'tv-mirror');
    await rollForTableRPC(m, campaignId);
    await expect(tv.locator('app-fog-map img[src$="as=tv"]').first()).toBeVisible();
    await expect(tv.getByTestId('tv-roll-last')).toBeVisible();
    await expectLoaded(tv);
    await expectScreenPasses(tv, `A TV, o mapa e a rolagem ${where}`);

    // The combat, drawn on the map.
    await beginFogCombat(m, table);
    await expect(tv.getByRole('heading', { level: 2, name: 'Ordem' })).toBeVisible();
    await expectLoaded(tv);
    await expectScreenPasses(tv, `A TV, o combate no mapa ${where}`);
  } finally {
    if (campaignId) {
      await endOpenSessionRPC(m, campaignId);
    }
    await master.close();
    await pensantusPlayer.close();
    await torenPlayer.close();
  }
}

test('a Tela da mesa, o painel do mestre e a TV, passa no axe e nas conferências de layout no tema claro, no desktop', { tag: ['@a11y', '@RN-10'] }, async ({ browser }) => {
  await scanTableScreen(browser, 'light', 1280);
});

test('a Tela da mesa, o painel do mestre e a TV, passa no axe e nas conferências de layout no tema escuro, no celular', { tag: ['@a11y', '@RN-10'] }, async ({ browser }) => {
  await scanTableScreen(browser, 'dark', 390);
});

// #591: Cutting Words outside a combat. The sheet "Teste de um NPC", the master's card, the bard's question and the nine states of the
// board 591-08, each at every width and theme. One table per flow; the flows assert what the boards say and call back at each screen.
type NpcFlow = (t: NpcTable, v: NpcView) => Promise<void>;

async function scanNpcCheck(browser: Browser, colorScheme: 'light' | 'dark', width: number, flows: [NpcOptions, NpcFlow][]): Promise<void> {
  const where = `(${colorScheme}, ${width}px)`;
  const view: NpcView = {
    scan: async (page: Page, screen: string) => {
      await expectScreenPasses(page, `Palavras de Interrupção, ${screen} ${where}`);
      const wide = await page.evaluate(() => document.documentElement.scrollWidth - document.documentElement.clientWidth);
      expect(wide, `Palavras de Interrupção, ${screen} ${where}: a página rola de lado em ${wide}px`).toBeLessThanOrEqual(0);
    },
    shoot: (page: Page, screen: string, at?: Locator) => shootNpc(page, screen, width, colorScheme, at),
  };
  for (const [options, flow] of flows) {
    const t = await npcTable(browser, { colorScheme, masterWidth: width, playerWidth: width, ...npcShotScale }, options);
    try {
      await flow(t, view);
    } finally {
      await t.done().catch(() => undefined);
    }
  }
}

for (const [colorScheme, theme] of [
  ['light', 'claro'],
  ['dark', 'escuro'],
] as const) {
  for (const width of [390, 768, 1280]) {
    test(
      `Palavras de Interrupção fora de combate, a folha, o cartão e a pergunta, passam no axe e nas conferências de layout no tema ${theme}, em ${width}`,
      { tag: ['@a11y', '@MR-015', '@RN-10'] },
      async ({ browser }) => {
        test.setTimeout(480_000);
        await scanNpcCheck(browser, colorScheme, width, [
          [{}, sheetFlow],
          [{}, appDiceFlow],
          [{ physical: true }, physicalDiceFlow],
          [{}, passFlow],
        ]);
      },
    );
    test(
      `Palavras de Interrupção fora de combate, os outros estados, passam no axe e nas conferências de layout no tema ${theme}, em ${width}`,
      { tag: ['@a11y', '@MR-015', '@RN-10'] },
      async ({ browser }) => {
        test.setTimeout(900_000);
        await scanNpcCheck(browser, colorScheme, width, [
          [{ other: 'bard' }, twoBardsFlow],
          [{ other: 'bard' }, lateAnswerFlow],
          [{}, hiddenFlow],
          [{}, hideAfterRollFlow],
          [{ other: 'bard', longName: true }, longNameFlow],
          [{}, stageMenuFlow],
          [{}, noBonusFlow],
          [{}, refusalsFlow],
          [{}, loadingFlow],
          [{}, cutFailureFlow],
          [{ other: 'fighter' }, nobodySeesFlow],
          [{ noScene: true }, noSceneFlow],
        ]);
      },
    );
  }
}

for (const [colorScheme, width, place] of [
  ['light', 1280, 'no tema claro, no desktop'],
  ['dark', 1280, 'no tema escuro, no desktop'],
  ['light', 390, 'no tema claro, no celular'],
  ['dark', 390, 'no tema escuro, no celular'],
] as const) {
  test(`os testes de Percepção com a luz passam no axe e nas conferências de layout ${place}`, { tag: ['@a11y', '@MR-036'] }, async ({ browser }) => {
    test.setTimeout(240_000);
    await scanLight(browser, ['list', 'ask', 'scene'], colorScheme, width);
  });
}

/** Every state of the line under a saved "Dano/Cura" and a trap's damage outside a combat (#1627). */
async function scanOutsideConcentrationScreens(browser: Browser, colorScheme: 'light' | 'dark', width: number): Promise<void> {
  await concentrationOutside(browser, colorScheme, width, (page, what) => expectScreenPasses(page, `${what} (${colorScheme}, ${width}px)`));
}

test('a linha da concentração fora do combate passa no axe e nas conferências de layout no tema claro, no desktop', { tag: ['@a11y', '@RN-22'] }, async ({ browser }) => {
  await scanOutsideConcentrationScreens(browser, 'light', 1280);
});

test('a linha da concentração fora do combate passa no axe e nas conferências de layout no tema escuro, no celular', { tag: ['@a11y', '@RN-22'] }, async ({ browser }) => {
  await scanOutsideConcentrationScreens(browser, 'dark', 390);
});

/** The trap's card with the line of a resistance (#1166). */
async function scanTrapResistanceScreen(browser: Browser, colorScheme: 'light' | 'dark', width: number): Promise<void> {
  await trapResistanceOutside(browser, colorScheme, width, (page, what) => expectScreenPasses(page, `${what} (${colorScheme}, ${width}px)`));
}

test('o cartão de dano de armadilha com resistência passa no axe e nas conferências de layout no tema claro, no desktop', { tag: ['@a11y', '@RN-02'] }, async ({ browser }) => {
  await scanTrapResistanceScreen(browser, 'light', 1280);
});

test('o cartão de dano de armadilha com resistência passa no axe e nas conferências de layout no tema escuro, no celular', { tag: ['@a11y', '@RN-02'] }, async ({ browser }) => {
  await scanTrapResistanceScreen(browser, 'dark', 390);
});
