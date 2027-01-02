import { expect, type Browser, type Page } from '@playwright/test';
import { test } from './diagnostics';

import { canvasJpeg, newCampaign, uploadThroughPicker } from './gallery-support';
import { saveDocumentRPC, tableWithDocumentParts } from './document-support';
import { exportThroughScreen, joinAsPlayer, tableForPackage, zipWithManifest } from './campaign-package-support';
import { expectLoaded } from './loaded';
import { endOpenSessionRPC, endSessionRPC, openRolls, openSessionPage, openLive, startSessionRPC, tableWithPensantus, endSessionFromBar, startTheatreFightRPC, beginTheatreFightRPC } from './live-session-support';
import { canvasPng, createMapRPC, createPointRPC, tableForMaps, uploadImageRPC } from './maps-support';
import { getOpenSceneRPC, openSceneRPC, rollSceneRPC, setShowDcRPC, tableForScenes } from './scene-support';
import { addClueRPC, cartClues, cartHooks, createNoteRPC } from './notes-support';
import { pickRadio } from './move-support';
import { claimRoute, linkRPC, reservedRPC, revokeLinkRPC, rowOf } from './claim-support';
import { authStatePath, callRPC, characterRpcBody, createCharacterRPC, newSignedInContext, pensantus, signIn, type TestUser, openFoldedPanel, openXpHistory } from './support';
import { awardXpRPC, createEnemyRPC, tableForXp, tableForXpCombat, winCombatRPC } from './xp-support';
import { tableForGold, threeTreasuresRPC, treasureFoundRPC } from './gold-support';
import { campaignWithEmptyPlayer, method, setTableRulesRPC } from './table-rules-support';
import { featShotScale } from './feat-options-support';
import { treasureRoute } from './treasure-support';
import { expectScreenPasses, open } from './a11y-support';
import { leaveAnyway } from './leave-support';

/** A campaign with a full-sheet enemy, created through the API as the
 * master. */
async function campaignWithNpc(page: Page): Promise<{ campaignId: string; npcId: string }> {
  const created = await callRPC(page, 'meurpg.campaigns.v1.CampaignService/CreateCampaign', {
    name: `Acessibilidade ${Date.now()}`,
    xpMode: 'XP_MODE_ENEMIES',
  });
  expect(created.ok()).toBeTruthy();
  const campaignId = (await created.json()).campaign.id as string;
  const npc = await createCharacterRPC(page, campaignId, characterRpcBody('ENEMY', { ...pensantus, name: 'Capitão Goblin' }));
  expect(npc.ok()).toBeTruthy();
  return { campaignId, npcId: (await npc.json()).character.id as string };
}

async function scanMasterScreens(browser: Browser, colorScheme: 'light' | 'dark', width: number): Promise<void> {
  const context = await browser.newContext({
    storageState: authStatePath('Mestre Teste'),
    colorScheme,
    viewport: { width, height: 900 },
  });
  const page = await context.newPage();
  try {
    await page.goto('/');
    const { campaignId, npcId } = await campaignWithNpc(page);
    const screens: [string, string][] = [
      ['Início', '/'],
      ['Campanha, aba Mesa', `/campaigns/${campaignId}`],
      ['Campanha, aba Preparação', `/campaigns/${campaignId}/prep`],
      ['Campanha, aba Regras', `/campaigns/${campaignId}/setup`],
      ['Ficha do NPC', `/campaigns/${campaignId}/characters/${npcId}`],
      ['Editar a ficha do NPC', `/campaigns/${campaignId}/characters/${npcId}/edit`],
      ['Novo NPC básico', `/campaigns/${campaignId}/npcs/new/minion`],
      ['Meu perfil', '/profile'],
      ['Créditos', '/credits'],
    ];
    for (const [screen, route] of screens) {
      await open(page, route);
      await expectScreenPasses(page, `${screen} (${colorScheme}, ${width}px)`);
    }
  } finally {
    await context.close();
  }
}

test('as telas do mestre passam no axe no tema claro, no desktop', { tag: '@a11y' }, async ({ browser }) => {
  await scanMasterScreens(browser, 'light', 1280);
});

test('as telas do mestre passam no axe no tema escuro, no celular', { tag: '@a11y' }, async ({ browser }) => {
  await scanMasterScreens(browser, 'dark', 390);
});

/** "Sessões" on the profile page: the count with its button, and the in-place
 * confirmation. A second, real sign-in of the master gives the page another
 * device to show (it sends no cookie, so it revokes nothing); the scan only
 * opens the confirmation and cancels, so no shared session ends. */
async function scanSessions(browser: Browser, colorScheme: 'light' | 'dark', width: number): Promise<void> {
  const other = await browser.newContext({ colorScheme });
  const context = await browser.newContext({
    storageState: authStatePath('Mestre Teste'),
    colorScheme,
    viewport: { width, height: 900 },
  });
  try {
    await signIn(await other.newPage(), 'Mestre Teste', '/');
    const page = await context.newPage();
    const where = `(${colorScheme}, ${width}px)`;
    await open(page, '/profile');
    const ask = page.getByRole('button', { name: 'Sair dos outros dispositivos' });
    await expect(ask).toBeVisible();
    await expectScreenPasses(page, `Perfil, sessões ${where}`);
    await ask.click();
    await expect(page.getByRole('button', { name: 'Confirmar saída' })).toBeFocused();
    await expectScreenPasses(page, `Perfil, confirmar a saída dos outros dispositivos ${where}`);
    await page.getByRole('button', { name: 'Cancelar' }).click();
    await expect(ask).toBeFocused();
  } finally {
    await context.close();
    await other.close();
  }
}

test('"Sessões" do perfil passa no axe no tema claro, no desktop', { tag: '@a11y' }, async ({ browser }) => {
  await scanSessions(browser, 'light', 1280);
});

test('"Sessões" do perfil passa no axe no tema escuro, no celular', { tag: '@a11y' }, async ({ browser }) => {
  await scanSessions(browser, 'dark', 390);
});

/** The gallery (MR-019): empty, with images, a refused upload's notice,
 * a card's delete confirmation and the lightbox open. The gallery picker
 * (shared/gallery-picker) has no screen of its own until the map form
 * (5.3) uses it; its radio-group semantics are covered by its unit tests,
 * and it joins this scan with that screen. */
async function scanGallery(browser: Browser, colorScheme: 'light' | 'dark', width: number): Promise<void> {
  const context = await browser.newContext({
    storageState: authStatePath('Mestre Teste'),
    colorScheme,
    viewport: { width, height: 900 },
  });
  const page = await context.newPage();
  const where = `(${colorScheme}, ${width}px)`;
  try {
    await page.goto('/');
    const campaignId = await newCampaign(page, `Acessibilidade galeria ${Date.now()}`);
    await open(page, `/campaigns/${campaignId}/gallery`);
    await expect(page.getByRole('heading', { name: 'Nenhuma imagem ainda' })).toBeVisible();
    await expectScreenPasses(page, `Galeria vazia ${where}`);

    await uploadThroughPicker(page, [
      { name: 'Taverna do Javali.jpg', mimeType: 'image/jpeg', buffer: await canvasJpeg(page) },
      { name: 'Covil dos goblins.jpg', mimeType: 'image/jpeg', buffer: await canvasJpeg(page, '#5b4834') },
      { name: 'mapa-antigo.gif', mimeType: 'image/gif', buffer: Buffer.from('GIF89a') },
    ]);
    await expect(page.getByRole('article', { name: 'Covil dos goblins', exact: true })).toBeVisible();
    await expect(page.getByRole('alert')).toBeVisible();
    await expectScreenPasses(page, `Galeria com imagens e um envio recusado ${where}`);

    const card = page.getByRole('article', { name: 'Taverna do Javali', exact: true });
    await card.getByRole('button', { name: 'Apagar Taverna do Javali' }).click();
    await expect(card.getByRole('button', { name: 'Apagar imagem' })).toBeFocused();
    await expectScreenPasses(page, `Galeria, confirmar exclusão ${where}`);
    await card.getByRole('button', { name: 'Cancelar' }).click();

    await card.getByRole('button', { name: 'Ver Taverna do Javali' }).first().click();
    await expect(page.getByRole('dialog', { name: 'Taverna do Javali' })).toBeVisible();
    await expectScreenPasses(page, `Galeria, imagem aberta ${where}`);
    await page.keyboard.press('Escape');

    await open(page, `/campaigns/${campaignId}/prep`);
    await expect(page.getByRole('link', { name: 'Enviar imagem' })).toBeVisible();
    await expectScreenPasses(page, `Campanha com o painel Galeria ${where}`);
  } finally {
    await context.close();
  }
}

// Five scans and three uploads in one test: more room than the default.
test('a galeria passa no axe no tema claro, no desktop', { tag: ['@a11y', '@MR-019'] }, async ({ browser }) => {
  test.slow();
  await scanGallery(browser, 'light', 1280);
});

test('a galeria passa no axe no tema escuro, no celular', { tag: ['@a11y', '@MR-019'] }, async ({ browser }) => {
  test.slow();
  await scanGallery(browser, 'dark', 390);
});

/** The campaign document (MR-018): read mode, edit mode (with its toolbar
 * and the preview), the map dialog and the image picker dialog. */
async function scanDocument(browser: Browser, colorScheme: 'light' | 'dark', width: number): Promise<void> {
  const context = await browser.newContext({
    storageState: authStatePath('Mestre Teste'),
    colorScheme,
    viewport: { width, height: 900 },
  });
  const page = await context.newPage();
  const where = `(${colorScheme}, ${width}px)`;
  try {
    await page.goto('/');
    const t = await tableWithDocumentParts(page, `Acessibilidade documento ${Date.now()}`);
    // The map dialog draws the points: one revealed, one hidden (E5-29).
    await createPointRPC(page, t.campaignId, t.mapId, { kind: 'BATTLE', name: 'Emboscada na estrada', xBp: 5000, yBp: 6500, revealed: true });
    await createPointRPC(page, t.campaignId, t.mapId, { kind: 'SUBMAP', name: 'Covil dos goblins', xBp: 2500, yBp: 3000 });
    await saveDocumentRPC(
      page,
      t.campaignId,
      `## Arco 1\n\nVeja [Mirathel e arredores](map:${t.mapId}) e [Capitão Goblin](character:${t.npcId}), com **negrito** e *itálico*.\n\n![Taverna do Javali](image:${t.imageId})\n\n## Segredos\n\n- um\n- dois`,
      0,
    );
    await open(page, `/campaigns/${t.campaignId}/document`);
    await expect(page.getByRole('button', { name: 'Mirathel e arredores' })).toBeVisible();
    await expectScreenPasses(page, `Documento, leitura ${where}`);

    await page.getByRole('button', { name: 'Mirathel e arredores' }).click();
    const dialog = page.getByRole('dialog', { name: 'Mirathel e arredores' });
    await expect(dialog.getByRole('img', { name: 'Prévia do mapa Mirathel e arredores' })).toBeVisible();
    // The names show on the picture from 520 px of map (a phone's smaller one leaves them to this list).
    await expect(dialog.getByRole('list', { name: 'Pontos deste mapa' })).toContainText('Covil dos goblins');
    await expectScreenPasses(page, `Documento, janela do mapa ${where}`);
    await page.keyboard.press('Escape');

    await page.getByRole('button', { name: 'Editar documento' }).click();
    await expect(page.getByRole('textbox', { name: 'Texto' })).toBeVisible();
    await expectScreenPasses(page, `Documento, edição ${where}`);

    await page.getByRole('button', { name: 'Imagem da galeria' }).click();
    await expect(page.getByRole('dialog', { name: 'Imagem da galeria' }).getByRole('radio').first()).toBeVisible();
    await expectScreenPasses(page, `Documento, escolher imagem ${where}`);
  } finally {
    await context.close();
  }
}

test('o documento passa no axe no tema claro, no desktop', { tag: ['@a11y', '@MR-018'] }, async ({ browser }) => {
  test.slow();
  await scanDocument(browser, 'light', 1280);
});

test('o documento passa no axe no tema escuro, no celular', { tag: ['@a11y', '@MR-018'] }, async ({ browser }) => {
  test.slow();
  await scanDocument(browser, 'dark', 390);
});

test('as telas de quem não entrou passam no axe, nos dois temas', { tag: '@a11y' }, async ({ browser }) => {
  for (const colorScheme of ['light', 'dark'] as const) {
    const context = await browser.newContext({ colorScheme });
    const page = await context.newPage();
    try {
      for (const [screen, route] of [
        ['Início', '/'],
        ['Créditos', '/credits'],
        ['Página não encontrada', '/nao-existe'],
      ]) {
        await open(page, route);
        await expectScreenPasses(page, `${screen} (${colorScheme}, sem login)`);
      }
    } finally {
      await context.close();
    }
  }
});

// docs/design/README.md#logo-icons-and-footer and #footer: the two legal pages and the footer under them, signed out, in both
// themes at desktop and phone widths. The contents list is open beside the text on a desktop and closed on a phone.
test('os termos, a privacidade e o rodapé passam no axe nos dois temas, no desktop e no celular', { tag: ['@a11y', '@legal'] }, async ({ browser }) => {
  for (const [scheme, width] of [['light', 1280], ['dark', 1280], ['light', 390], ['dark', 390]] as const) {
    const context = await browser.newContext({ colorScheme: scheme, viewport: { width, height: 900 } });
    try {
      const page = await context.newPage();
      for (const [screen, route] of [
        ['Termos de uso', '/terms'],
        ['Política de privacidade', '/privacy'],
        ['Início', '/'],
      ]) {
        await open(page, route);
        const footer = page.getByRole('navigation', { name: 'Rodapé' });
        await expect(footer.getByRole('link')).toHaveCount(3);
        await footer.scrollIntoViewIfNeeded();
        await expectScreenPasses(page, `${screen} com rodapé (${scheme}, ${width}px)`);
      }
    } finally {
      await context.close();
    }
  }
});

// docs/design/tokens.md#colour: every control that takes focus shows the same 2px
// ring. Material's buttons remove their outline in their own styles, so
// this checks them explicitly (axe does not check that a focus ring shows).
test('os botões do Material mostram o anel de foco @a11y', async ({ page }) => {
  await page.goto('/uma-pagina-que-nao-existe');
  for (const name of ['Voltar para o início', 'Minhas campanhas']) {
    const button = page.getByRole('main').getByRole('link', { name });
    await button.focus();
    const ring = await button.evaluate((el) => {
      const style = getComputedStyle(el);
      return { style: style.outlineStyle, width: style.outlineWidth };
    });
    expect(ring, name).toEqual({ style: 'solid', width: '2px' });
  }
});

// docs/design/README.md#accessibility: every page has its own
// title (WCAG 2.4.2), the first Tab stop is "Pular para o conteúdo" (2.4.1), and a
// navigation to another page moves the focus to its heading (2.4.3).
test('cada página tem o próprio título, o primeiro Tab pula para o conteúdo e navegar leva o foco ao título @a11y', async ({ page }) => {
  await page.goto('/credits');
  await expect(page).toHaveTitle('Créditos · MeuRPG');

  // The first Tab stop is the skip link, hidden until it has the focus.
  await page.keyboard.press('Tab');
  const skip = page.getByRole('link', { name: 'Pular para o conteúdo' });
  await expect(skip).toBeFocused();
  await expect(skip).toBeInViewport();
  await page.keyboard.press('Enter');
  await expect(page.getByRole('main')).toBeFocused();
  await expect(page).toHaveURL(/\/credits$/);

  // A navigation to another page: its own title, and the focus on its heading.
  await page.goto('/nao-existe');
  await expect(page).toHaveTitle('Página não encontrada · MeuRPG');
  await page.getByRole('main').getByRole('link', { name: 'Voltar para o início' }).click();
  await expect(page).toHaveTitle('Início · MeuRPG');
  await expect(page.getByRole('heading', { level: 1 }).first()).toBeFocused();
});

/** The campaign page with someone waiting to create a character (MR-024):
 * the "Membros" row with its tag, and the removal confirmation open. */
async function scanPendingMembers(browser: Browser, colorScheme: 'light' | 'dark', width: number): Promise<void> {
  const context = await browser.newContext({
    storageState: authStatePath('Mestre Teste'),
    colorScheme,
    viewport: { width, height: 900 },
  });
  const playerContext = await newSignedInContext(browser, 'Jogador Teste');
  const page = await context.newPage();
  const where = `(${colorScheme}, ${width}px)`;
  try {
    await page.goto('/');
    const created = await callRPC(page, 'meurpg.campaigns.v1.CampaignService/CreateCampaign', {
      name: `Acessibilidade esperando ${Date.now()}`,
      xpMode: 'XP_MODE_ENEMIES',
    });
    const campaignId = (await created.json()).campaign.id as string;
    const invite = await callRPC(page, 'meurpg.campaigns.v1.CampaignService/CreateInvite', {
      campaignId,
      maxUses: 1,
      expiresIn: '86400s',
      requiresApproval: true,
    });
    const { token } = await invite.json();
    const playerPage = await playerContext.newPage();
    await playerPage.goto('/');
    const accepted = await callRPC(playerPage, 'meurpg.campaigns.v1.CampaignService/AcceptInvite', { token });
    expect(accepted.ok()).toBeTruthy();

    await open(page, `/campaigns/${campaignId}`);
    // A phone folds "Membros" to one row.
    await openFoldedPanel(page, 'Membros');
    await expect(page.getByRole('list', { name: 'Esperando para criar o personagem' })).toBeVisible();
    await expectScreenPasses(page, `Campanha com alguém sem personagem ${where}`);
    await page.getByRole('button', { name: /^Remover .* da campanha$/ }).click();
    await expect(page.getByRole('alertdialog')).toBeVisible();
    await expectScreenPasses(page, `Campanha, confirmar a remoção ${where}`);
  } finally {
    await playerContext.close();
    await context.close();
  }
}

test('quem está sem personagem passa no axe no tema claro, no desktop', { tag: ['@a11y', '@MR-024'] }, async ({ browser }) => {
  await scanPendingMembers(browser, 'light', 1280);
});

test('quem está sem personagem passa no axe no tema escuro, no celular', { tag: ['@a11y', '@MR-024'] }, async ({ browser }) => {
  await scanPendingMembers(browser, 'dark', 390);
});

/** "Pedir ajustes" (RN-15, MR-024): the master's three buttons, the form empty and with its error, the notice after the request, the
 * refusal question, and the owning player's notice and the waiting one after "Enviar de novo". */
async function scanReviewScreens(browser: Browser, colorScheme: 'light' | 'dark', width: number): Promise<void> {
  test.setTimeout(120_000);
  const context = await browser.newContext({
    storageState: authStatePath('Mestre Teste'),
    colorScheme,
    viewport: { width, height: 900 },
  });
  const playerContext = await newSignedInContext(browser, 'Jogador Teste', { colorScheme, viewport: { width, height: 900 } });
  const page = await context.newPage();
  const playerPage = await playerContext.newPage();
  const where = `(${colorScheme}, ${width}px)`;
  try {
    await page.goto('/');
    const created = await callRPC(page, 'meurpg.campaigns.v1.CampaignService/CreateCampaign', {
      name: `Acessibilidade ajustes ${Date.now()}`,
      xpMode: 'XP_MODE_ENEMIES',
    });
    const campaignId = (await created.json()).campaign.id as string;
    const invite = await callRPC(page, 'meurpg.campaigns.v1.CampaignService/CreateInvite', {
      campaignId,
      maxUses: 1,
      expiresIn: '86400s',
      requiresApproval: true,
    });
    const { token } = await invite.json();
    await playerPage.goto('/');
    const accepted = await callRPC(playerPage, 'meurpg.campaigns.v1.CampaignService/AcceptInvite', { token });
    expect(accepted.ok()).toBeTruthy();
    const character = await createCharacterRPC(playerPage, campaignId, characterRpcBody('PLAYER', pensantus));
    const route = `/campaigns/${campaignId}/characters/${(await character.json()).character.id as string}`;

    await open(page, route);
    await expect(page.getByRole('button', { name: 'Pedir ajustes', exact: true })).toBeVisible();
    await expectScreenPasses(page, `Pendente, os três botões ${where}`);

    await page.getByRole('button', { name: 'Pedir ajustes', exact: true }).click();
    await page.getByRole('button', { name: 'Enviar pedido' }).click();
    await expect(page.getByRole('alert').filter({ hasText: 'O pedido não vai sem motivo.' })).toBeVisible();
    await expectScreenPasses(page, `Pedir ajustes, sem motivo ${where}`);

    await page.getByLabel(/^O que .* precisa ajustar$/).fill('O antecedente não bate com a história. Também falta escolher o equipamento.');
    await expectScreenPasses(page, `Pedir ajustes, com o motivo ${where}`);
    await page.getByRole('button', { name: 'Enviar pedido' }).click();
    await expect(page.getByRole('button', { name: 'Pedir ajustes de novo' })).toBeFocused();
    await expectScreenPasses(page, `Pendente, ajustes pedidos ${where}`);

    await page.getByRole('button', { name: 'Recusar personagem' }).click();
    await expect(page.getByRole('button', { name: 'Cancelar' })).toBeFocused();
    await expectScreenPasses(page, `Recusar, a confirmação ${where}`);

    await open(playerPage, route);
    await expect(playerPage.getByRole('status').filter({ hasText: 'O mestre pediu ajustes.' })).toBeVisible();
    await expectScreenPasses(playerPage, `O jogador, ajustes pedidos ${where}`);
    await playerPage.getByRole('button', { name: 'Enviar de novo' }).click();
    await expect(playerPage.getByRole('status').filter({ hasText: 'Ficha enviada de novo.' })).toBeVisible();
    await expectScreenPasses(playerPage, `O jogador, ficha enviada de novo ${where}`);

    await open(page, route);
    await expect(page.getByRole('list', { name: 'Estado do personagem' })).toContainText('Pendente · reenviado');
    await expectScreenPasses(page, `Pendente, reenviado ${where}`);
  } finally {
    await playerContext.close();
    await context.close();
  }
}

test('pedir ajustes passa no axe e nas conferências de layout no tema claro, no desktop', { tag: ['@a11y', '@MR-024', '@RN-15'] }, async ({ browser }) => {
  await scanReviewScreens(browser, 'light', 1280);
});

test('pedir ajustes passa no axe e nas conferências de layout no tema escuro, no celular', { tag: ['@a11y', '@MR-024', '@RN-15'] }, async ({ browser }) => {
  await scanReviewScreens(browser, 'dark', 390);
});

/** The XP screens (Etapa 7, MR-016, RN-12): the end of a combat with "Dar XP" in each of its states, the
 * "Dar XP" dialog or sheet with its errors, the campaign's "Experiência" with its history and the question
 * of "Desfazer", the milestone's dialog and panel, the sheet with the XP block and the tag, and the NPC's
 * ND and XP (the list open, "Usar 50 XP"). Built in one function so the sweep is one place. */
async function scanXpScreens(browser: Browser, colorScheme: 'light' | 'dark', width: number): Promise<void> {
  const viewport = { width, height: 900 };
  const master = await browser.newContext({ storageState: authStatePath('Mestre Teste'), colorScheme, viewport, ...featShotScale });
  const player = await browser.newContext({ storageState: authStatePath('Jogador Teste'), colorScheme, viewport });
  const m = await master.newPage();
  const p = await player.newPage();
  const where = `(${colorScheme}, ${width}px)`;
  const campaigns: string[] = [];
  try {
    await m.goto('/');
    await p.goto('/');

    // The end of a combat, before the XP is given.
    const combat = await tableForXpCombat(m, p, `Acessibilidade XP ${Date.now()}`, { experiencePoints: 2600 });
    const campaignId = combat.table.campaignId;
    campaigns.push(campaignId);
    await winCombatRPC(m, combat);
    // Going live takes several calls in a row, as in `openSessionPage`: wait up to 30 s.
    await m.goto(`/campaigns/${campaignId}/session`);
    await expect(m.getByRole('button', { name: /XP do combate ainda não dado/ })).toBeVisible({ timeout: 30_000 });
    await expectScreenPasses(m, `Combate que já tinha acabado, a linha do XP ${where}`);
    await m.getByRole('button', { name: /XP do combate ainda não dado/ }).click();
    await expect(m.getByRole('heading', { name: 'Combate encerrado' })).toBeVisible();
    const block = m.getByRole('region', { name: 'Experiência do combate' });
    await expect(block.getByRole('button', { name: /^Dar 350 XP/ })).toBeVisible();
    await expectScreenPasses(m, `Fim do combate com Dar XP ${where}`);
    await block.getByRole('checkbox', { name: 'Marcar Pensantus' }).uncheck();
    await expect(block.getByText('Marque pelo menos um personagem')).toBeVisible();
    await expectScreenPasses(m, `Fim do combate, ninguém marcado ${where}`);
    await block.getByRole('checkbox', { name: 'Marcar Pensantus' }).check();

    // "Agora não": the quiet line, and "Dar XP" opened from it, with an error.
    await block.getByRole('button', { name: 'Agora não' }).click();
    await expect(block.getByRole('button', { name: /XP do combate ainda não dado/ })).toBeFocused();
    await expectScreenPasses(m, `Fim do combate, XP para depois ${where}`);
    await block.getByRole('button', { name: /XP do combate ainda não dado/ }).click();
    const dialog = m.getByRole('dialog', { name: 'Dar XP' });
    await expect(dialog.getByLabel('Motivo')).toHaveValue('Combate: Emboscada na estrada');
    await expectScreenPasses(m, `Dar XP, aberto pelo resumo ${where}`);
    await dialog.getByLabel('Motivo').fill('');
    await dialog.getByLabel('XP para o grupo').focus();
    await dialog.getByLabel('Motivo').focus();
    await dialog.getByLabel('XP para o grupo').focus();
    await expect(dialog.getByText('Escreva o motivo do XP.')).toBeVisible();
    await expectScreenPasses(m, `Dar XP, com erro ${where}`);
    await dialog.getByLabel('Motivo').fill('Combate: Emboscada na estrada');
    await dialog.getByRole('button', { name: /^Dar 350 XP/ }).click();
    await expect(block).toContainText('350 XP dados');
    await expectScreenPasses(m, `Fim do combate, XP dado ${where}`);

    // The campaign page: the panel with its history, the question, the player's view and the sheet.
    await awardXpRPC(m, campaignId, { mode: 'MANUAL', reason: 'Pela ajuda ao ferreiro', characterIds: [combat.table.characterId], amount: 40 });
    // The campaign page of a master with a session open keeps the session's stream (MR-040): not `open`.
    await openLive(m, `/campaigns/${campaignId}`);
    await expect(m.getByRole('region', { name: 'Experiência', exact: true })).toContainText('Pela ajuda ao ferreiro');
    await expectScreenPasses(m, `Campanha com Experiência, o histórico fechado, mestre ${where}`);
    await openXpHistory(m);
    await expectScreenPasses(m, `Campanha com Experiência, o histórico aberto, mestre ${where}`);
    await m.getByRole('button', { name: /^Desfazer/ }).click();
    await expect(m.getByRole('alertdialog')).toBeVisible();
    await expectScreenPasses(m, `Experiência, Desfazer a pergunta ${where}`);
    await m.getByRole('button', { name: 'Voltar' }).click();
    await m.getByRole('button', { name: 'Dar XP' }).click();
    await expect(m.getByRole('dialog', { name: 'Dar XP' })).toBeVisible();
    await m.getByRole('dialog').getByLabel('Motivo').fill('Pelo resgate do mercador');
    await m.getByRole('dialog').getByLabel('XP para o grupo').fill('150');
    await expectScreenPasses(m, `Dar XP, a qualquer hora ${where}`);
    await m.getByRole('dialog').getByRole('button', { name: 'Cancelar' }).click();
    await open(p, `/campaigns/${campaignId}`);
    await expect(p.getByRole('region', { name: 'Experiência', exact: true })).toContainText('Todos da campanha veem este histórico.');
    await expectScreenPasses(p, `Campanha com Experiência, jogador ${where}`);
    await openLive(p, `/campaigns/${campaignId}/characters/${combat.table.characterId}`);
    // The level-up block says it (MR-040), not the XP block's tag.
    await expect(p.getByRole('heading', { name: 'Pensantus pode subir de nível' })).toBeVisible();
    await expectScreenPasses(p, `Ficha com XP e Pode subir de nível ${where}`);

    // Milestones: the dialog, the panel after it and the sheet with only the tag.
    const marks = await tableForXp(m, p, `Acessibilidade marcos ${Date.now()}`, 'XP_MODE_MILESTONES');
    campaigns.push(marks.campaignId);
    await startSessionRPC(m, marks.campaignId);
    await openLive(m, `/campaigns/${marks.campaignId}`);
    await expectScreenPasses(m, `Experiência por marcos, sem marcos ${where}`);
    await m.getByRole('button', { name: 'Registrar um marco fora da lista' }).click();
    const markDialog = m.getByRole('dialog', { name: 'Registrar marco' });
    await markDialog.getByLabel('O que aconteceu').fill('Marco: a ponte do rio foi salva');
    await expectScreenPasses(m, `Registrar marco ${where}`);
    await markDialog.getByRole('button', { name: 'Registrar marco' }).click();
    await expect(m.getByRole('status').filter({ hasText: 'Marco registrado' })).toBeVisible();
    await expectScreenPasses(m, `Experiência por marcos, depois do marco ${where}`);
    await openLive(p, `/campaigns/${marks.campaignId}/characters/${marks.characterId}`);
    await expect(p.getByRole('heading', { name: /pode subir de nível/ })).toBeVisible();
    await expectScreenPasses(p, `Ficha por marcos, o bloco de subir de nível ${where}`);

    // The NPC: the minion's section with the list open, "Usar 50 XP", and the enemy's header fields.
    const npc = await createEnemyRPC(m, campaignId, 'Capitão Goblin', '1', 200);
    await open(m, `/campaigns/${campaignId}/npcs/new/minion`);
    await expectScreenPasses(m, `NPC curto com Ao ser derrotado ${where}`);
    const nd = m.getByRole('combobox', { name: 'Nível de desafio (ND)' });
    await nd.click();
    await expect(m.getByRole('option', { name: /^ND 1\/4/ })).toBeVisible();
    await expectScreenPasses(m, `NPC curto, lista de ND ${where}`);
    await m.getByRole('option', { name: /^ND 1\/4/ }).click();
    await m.getByLabel('XP ao derrotar').fill('0');
    await expect(m.getByRole('button', { name: 'Usar 50 XP' })).toBeVisible();
    await expectScreenPasses(m, `NPC curto, XP zero com Usar ${where}`);
    await m.getByRole('button', { name: 'Adicionar ataque' }).click();
    await m.getByLabel('Distância normal').fill('45');
    await m.getByLabel('Distância longa').fill('18');
    await m.getByLabel('Nome do ataque').fill('Arco longo');
    await expectScreenPasses(m, `NPC curto, ataque com a distância longa recusada ${where}`);
    await leaveAnyway(m, () => open(m, `/campaigns/${campaignId}/characters/${npc}/edit`));
    await expect(m.getByLabel('XP ao derrotar')).toHaveValue('200');
    await expectScreenPasses(m, `Inimigo, ND e XP no passo Básico ${where}`);
    await openLive(m, `/campaigns/${campaignId}/characters/${npc}`);
    await expectScreenPasses(m, `Ficha do inimigo com ND e XP ${where}`);
  } finally {
    for (const id of campaigns) {
      await endOpenSessionRPC(m, id);
    }
    await master.close();
    await player.close();
  }
}

test('as telas de XP passam no axe e nas conferências de layout no tema claro, no desktop', { tag: ['@a11y', '@MR-016'] }, async ({ browser }) => {
  test.setTimeout(240_000);
  await scanXpScreens(browser, 'light', 1280);
});

test('as telas de XP passam no axe e nas conferências de layout no tema escuro, no celular', { tag: ['@a11y', '@MR-016'] }, async ({ browser }) => {
  test.setTimeout(240_000);
  await scanXpScreens(browser, 'dark', 390);
});

/**
 * The planned milestones (Etapa 8, MR-016, RN-12, RN-20; E8-14): the empty panel, "Adicionar marco" open with its
 * error, the list, the edit field and the removal question in place, "Marcar como alcançado" (a dialog on a
 * computer, a sheet on a phone), the reached milestone with "Dar a mais alguém"'s absence (one character only),
 * "Desfazer"'s question, and the player's panel before and after the first milestone. Built in one function so
 * the sweep is one place.
 */
async function scanMilestoneScreens(browser: Browser, colorScheme: 'light' | 'dark', width: number): Promise<void> {
  const viewport = { width, height: width <= 390 ? 700 : 900 };
  const master = await browser.newContext({ storageState: authStatePath('Mestre Teste'), colorScheme, viewport, ...featShotScale });
  const player = await browser.newContext({ storageState: authStatePath('Jogador Teste'), colorScheme, viewport });
  const m = await master.newPage();
  const p = await player.newPage();
  const where = `(${colorScheme}, ${width}px)`;
  const experience = (page: Page) => page.getByRole('region', { name: 'Experiência', exact: true });
  try {
    await m.goto('/');
    await p.goto('/');
    const table = await tableForXp(m, p, `Acessibilidade marcos planejados ${Date.now()}`, 'XP_MODE_MILESTONES');
    const route = `/campaigns/${table.campaignId}`;

    // Nothing planned yet, and the player's empty state.
    await open(m, route);
    await expect(experience(m)).toContainText('Nenhum marco planejado');
    await expectScreenPasses(m, `Marcos, nenhum planejado ${where}`);
    await open(p, route);
    await expect(experience(p)).toContainText('Nenhum marco alcançado ainda');
    await expectScreenPasses(p, `Marcos, jogador antes do primeiro ${where}`);

    // "Adicionar marco" open, with its error.
    await experience(m).getByRole('button', { name: 'Adicionar marco', exact: true }).click();
    await experience(m).getByLabel('Nome do marco').press('Enter');
    await expect(experience(m).getByRole('alert')).toContainText('Escreva o nome do marco');
    await expectScreenPasses(m, `Marcos, Adicionar marco com erro ${where}`);
    for (const text of ['Salvar o mercador', 'Chegar ao Vale Seco', 'Derrotar o Barão Ivo']) {
      await experience(m).getByLabel('Nome do marco').fill(text);
      await experience(m).getByLabel('Nome do marco').press('Enter');
      await expect(experience(m).getByRole('button', { name: `Marcar como alcançado: “${text}”` })).toBeVisible();
      if (text !== 'Derrotar o Barão Ivo') {
        await experience(m).getByRole('button', { name: 'Adicionar marco', exact: true }).click();
      }
    }
    await expectScreenPasses(m, `Marcos, a lista planejada ${where}`);

    // Edit in place, and the removal question.
    await experience(m).getByRole('button', { name: 'Editar Salvar o mercador' }).click();
    await expect(experience(m).getByLabel('Nome do marco')).toHaveValue('Salvar o mercador');
    await expectScreenPasses(m, `Marcos, editar no lugar ${where}`);
    await experience(m).getByRole('button', { name: 'Cancelar' }).click();
    await experience(m).getByRole('button', { name: 'Remover Salvar o mercador' }).click();
    await expect(m.getByRole('alertdialog')).toBeVisible();
    await expectScreenPasses(m, `Marcos, remover a pergunta ${where}`);
    await m.getByRole('button', { name: 'Voltar' }).click();

    // "Marcar como alcançado".
    await experience(m).getByRole('button', { name: 'Marcar como alcançado: “Chegar ao Vale Seco”' }).click();
    await expect(m.getByRole('dialog', { name: 'Marcar “Chegar ao Vale Seco” como alcançado' })).toBeVisible();
    await expectScreenPasses(m, `Marcar como alcançado ${where}`);
    await m.getByRole('dialog').getByRole('button', { name: 'Marcar como alcançado' }).click();
    await expect(experience(m).getByRole('status').filter({ hasText: 'Marco alcançado' })).toBeVisible();
    await expectScreenPasses(m, `Marcos, depois de alcançar ${where}`);

    // "Desfazer" asks in place.
    await experience(m).getByRole('button', { name: 'Desfazer Chegar ao Vale Seco' }).click();
    await expect(m.getByRole('alertdialog')).toBeVisible();
    await expectScreenPasses(m, `Marcos, desfazer a pergunta ${where}`);
    await m.getByRole('button', { name: 'Voltar' }).click();

    // The player, after the first milestone: only the reached one, and the own character.
    await open(p, route);
    await expect(experience(p)).toContainText('Chegar ao Vale Seco');
    await expectScreenPasses(p, `Marcos, jogador depois do marco ${where}`);
  } finally {
    await master.close();
    await player.close();
  }
}

test('os marcos planejados passam no axe e nas conferências de layout no tema claro, no desktop', { tag: ['@a11y', '@MR-016'] }, async ({ browser }) => {
  test.setTimeout(240_000);
  await scanMilestoneScreens(browser, 'light', 1280);
});

test('os marcos planejados passam no axe e nas conferências de layout no tema escuro, no celular', { tag: ['@a11y', '@MR-016'] }, async ({ browser }) => {
  test.setTimeout(240_000);
  await scanMilestoneScreens(browser, 'dark', 390);
});

test('os marcos planejados passam no axe e nas conferências de layout no tema claro, no celular de 320', { tag: ['@a11y', '@MR-016'] }, async ({ browser }) => {
  test.setTimeout(240_000);
  await scanMilestoneScreens(browser, 'light', 320);
});

/**
 * Clues, hooks and the players' notes (Etapa 8, MR-029, MR-030, E8-04 to
 * E8-07): the point panel's "Pistas" (empty, the list with who has each, the
 * add form with its error, the remove question, the full list) and "Ganchos e
 * anotações"; the open scene's clues and hooks (open and, on a phone, folded);
 * "Revelar pista" with nobody checked, one checked and after revealing; the
 * player's notice and the bar's button with a new clue; the notes sheet (empty,
 * the list with a clue, the filter open, a scene with nothing, a new note, the
 * limit of 2.000, editing with its two questions); and the panel on the
 * character sheet (list, form, empty).
 */
async function scanNotesScreens(browser: Browser, colorScheme: 'light' | 'dark', width: number): Promise<void> {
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
    const table = await tableForScenes(m, p, `Acessibilidade pistas ${Date.now()}`, false);
    campaignId = table.campaignId;

    // The editor is for a computer: "Pistas" and "Ganchos e anotações" in the point panel.
    if (width >= 768) {
      await open(m, `/campaigns/${campaignId}/maps/${table.mapId}`);
      await m.getByRole('button', { name: /^A carroça tombada, Cena de RP/ }).click();
      await expect(m.getByText('Nenhuma pista ainda')).toBeVisible();
      await expectScreenPasses(m, `Pistas e ganchos, vazios ${where}`);
      for (const text of cartClues) {
        await addClueRPC(m, table, table.cartId, text);
      }
      await open(m, `/campaigns/${campaignId}/maps/${table.mapId}`);
      await m.getByRole('button', { name: /^A carroça tombada, Cena de RP/ }).click();
      await expect(m.getByText('3 de 30', { exact: true })).toBeVisible();
      await m.getByRole('textbox', { name: 'Ganchos e anotações' }).fill(cartHooks);
      await expectScreenPasses(m, `Pistas e ganchos, com três pistas ${where}`);
      await m.getByRole('button', { name: 'Adicionar pista' }).click();
      await expect(m.getByRole('form', { name: 'Nova pista' })).toBeVisible();
      await expectScreenPasses(m, `Nova pista ${where}`);
      await m.getByRole('form', { name: 'Nova pista' }).getByRole('button', { name: 'Adicionar pista' }).click();
      await expect(m.getByText('Escreva a pista antes de salvar.')).toBeVisible();
      await expectScreenPasses(m, `Nova pista, com o erro ${where}`);
      await m.getByRole('form', { name: 'Nova pista' }).getByLabel('Texto da pista').fill('x'.repeat(512));
      await expect(m.getByText('512 de 500')).toBeVisible();
      await expectScreenPasses(m, `Nova pista, passou de 500 caracteres ${where}`);
      await m.getByRole('button', { name: 'Cancelar' }).click();
      await m.getByRole('button', { name: 'Remover a pista 2' }).click();
      await expect(m.getByRole('alertdialog', { name: 'Remover a pista 2?' })).toBeVisible();
      await expectScreenPasses(m, `Remover a pista, a pergunta ${where}`);
      await m.getByRole('button', { name: 'Voltar' }).click();
      await m.getByRole('button', { name: /^Vau do riacho, Cena de RP/ }).click();
      for (let i = 1; i <= 30; i++) {
        await addClueRPC(m, table, table.fordId, `Pista número ${i}`);
      }
      await open(m, `/campaigns/${campaignId}/maps/${table.mapId}`);
      await m.getByRole('button', { name: /^Vau do riacho, Cena de RP/ }).click();
      await expect(m.getByText('Limite de 30 pistas. Remova uma para adicionar outra.')).toBeVisible();
      await expectScreenPasses(m, `Pistas, lista cheia ${where}`);
    } else {
      for (const text of cartClues) {
        await addClueRPC(m, table, table.cartId, text);
      }
      const hooks = await callRPC(m, 'meurpg.maps.v1.MapService/UpdateMapPoint', { campaignId, mapId: table.mapId, pointId: table.cartId, hooks: cartHooks });
      expect(hooks.ok()).toBeTruthy();
    }
    await callRPC(m, 'meurpg.maps.v1.MapService/UpdateMapPoint', { campaignId, mapId: table.mapId, pointId: table.cartId, hooks: cartHooks });

    // The player's notes before anything arrived: the empty sheet.
    await openSessionPage(m, campaignId);
    await openSessionPage(p, campaignId);
    await p.getByRole('button', { name: 'Anotações', exact: true }).click();
    await expect(p.getByText('Nenhuma anotação ainda')).toBeVisible();
    await p.waitForFunction(() => document.getAnimations().every((a) => a.playState !== 'running'));
    await expectScreenPasses(p, `Anotações, vazias ${where}`);
    await p.getByRole('button', { name: 'Fechar' }).click();

    // The open scene with its clues and hooks, and "Revelar pista".
    await m.getByRole('button', { name: 'Abrir cena', exact: true }).click();
    await m.getByRole('dialog').getByText('A carroça tombada', { exact: true }).click();
    await m.getByRole('dialog').getByRole('button', { name: 'Abrir cena', exact: true }).click();
    await expect(m.getByRole('heading', { name: 'Cena: A carroça tombada' })).toBeFocused();
    await expectScreenPasses(m, `Cena aberta com pistas e ganchos ${where}`);
    if (width < 768) {
      await m.getByRole('button', { name: 'Ganchos e anotações' }).click();
      await expect(m.getByText(cartHooks)).toBeVisible();
      await expectScreenPasses(m, `Cena aberta, ganchos abertos ${where}`);
    }
    await m.getByRole('button', { name: 'Revelar a pista 2' }).click();
    await expect(m.getByRole('dialog', { name: 'Revelar pista' })).toBeVisible();
    await m.waitForFunction(() => document.getAnimations().every((a) => a.playState !== 'running'));
    await expectScreenPasses(m, `Revelar pista, ninguém marcado ${where}`);
    await m.getByRole('button', { name: 'Marcar todos' }).click();
    await expect(m.getByRole('button', { name: 'Revelar para Pensantus' })).toBeVisible();
    await expectScreenPasses(m, `Revelar pista, uma pessoa marcada ${where}`);
    await m.getByRole('button', { name: 'Revelar para Pensantus' }).click();
    await expect(m.getByText(/Pista revelada para todos às/)).toBeVisible();
    await expectScreenPasses(m, `Cena aberta, depois de revelar ${where}`);

    // The player: the notice, the bar's button with a new clue, the sheet.
    await expect(p.getByText('O mestre revelou uma pista para você.')).toBeVisible();
    await expect(p.getByRole('button', { name: 'Anotações, 1 nova' })).toBeVisible();
    await expectScreenPasses(p, `Sessão do jogador com a pista nova ${where}`);
    await p.getByRole('button', { name: 'Abrir anotações' }).click();
    const sheet = p.getByRole('dialog');
    await expect(sheet.getByText('Pista do mestre')).toBeVisible();
    await p.waitForFunction(() => document.getAnimations().every((a) => a.playState !== 'running'));
    await expectScreenPasses(p, `Anotações, só a pista ${where}`);
    await sheet.getByRole('button', { name: 'Nova anotação' }).click();
    await expect(sheet.getByRole('heading', { name: 'Nova anotação' })).toBeVisible();
    await expectScreenPasses(p, `Nova anotação ${where}`);
    await sheet.getByLabel('Anotação', { exact: true }).fill('x'.repeat(2000));
    await expect(sheet.getByText('Chegou ao limite de 2.000 caracteres.')).toBeVisible();
    await expectScreenPasses(p, `Nova anotação, no limite de 2.000 ${where}`);
    await sheet.getByLabel('Anotação', { exact: true }).fill('Perguntar ao ferreiro sobre o brasão de lobo');
    await sheet.getByRole('combobox', { name: /Cena \(opcional\)/ }).click();
    await expect(p.getByRole('option', { name: 'A carroça tombada' })).toBeVisible();
    await expectScreenPasses(p, `Nova anotação, escolhendo a cena ${where}`);
    await p.getByRole('option', { name: 'A carroça tombada' }).click();
    await sheet.getByRole('button', { name: 'Cancelar' }).click();
    await expect(sheet.getByRole('alertdialog', { name: 'Descartar o que você escreveu?' })).toBeVisible();
    await expectScreenPasses(p, `Nova anotação, descartar ${where}`);
    await sheet.getByRole('button', { name: 'Continuar' }).click();
    await sheet.getByRole('button', { name: 'Salvar anotação' }).click();
    await expect(sheet.getByRole('heading', { name: 'Anotações' })).toBeVisible();
    await expectScreenPasses(p, `Anotações, uma nota e uma pista ${where}`);
    await sheet.getByRole('combobox', { name: /^Cena/ }).click();
    await expect(p.getByRole('option', { name: /Todas as anotações/ })).toBeVisible();
    await expectScreenPasses(p, `Anotações, o filtro por cena aberto ${where}`);
    await p.getByRole('option', { name: /Sem cena/ }).click();
    await expect(sheet.getByText('Nada sem cena')).toBeVisible();
    await expectScreenPasses(p, `Anotações, filtro sem resultado ${where}`);
    // Reopened only once the list that faded out is gone (see notes.spec.ts).
    await expect(p.getByRole('listbox')).toHaveCount(0);
    await sheet.getByRole('combobox', { name: /^Cena/ }).click();
    await p.getByRole('option', { name: /Todas as anotações/ }).click();
    await expect(p.getByRole('listbox')).toHaveCount(0);
    await sheet.getByRole('button', { name: /^Editar a anotação/ }).click();
    await sheet.getByRole('button', { name: 'Apagar anotação' }).click();
    await expect(sheet.getByRole('alertdialog', { name: 'Apagar esta anotação?' })).toBeVisible();
    await expectScreenPasses(p, `Editar anotação, apagar ${where}`);
    await sheet.getByRole('button', { name: 'Voltar' }).click();
    await sheet.getByRole('button', { name: 'Cancelar' }).click();
    await sheet.getByRole('button', { name: 'Fechar' }).click();

    // The panel on the player's sheet; the master's own sheet page has none.
    await createNoteRPC(p, campaignId, 'Brisa me deve 5 PO');
    // Not `open()`: with a session open the sheet follows its stream, so the network is never idle.
    await p.goto(`/campaigns/${campaignId}/characters/${table.characterId}`);
    const panel = p.getByRole('region', { name: 'Anotações' });
    // Under 1200px the notes are one "Anotações (N)" row that opens on a tap (no such button on the four-column sheet).
    await expectScreenPasses(p, `Ficha com as anotações, primeira vista ${where}`);
    for (const toggle of await panel.getByRole('button', { name: /^Anotações \(\d+\)/ }).all()) {
      await toggle.click();
    }
    await expect(panel.getByText('Brisa me deve 5 PO')).toBeVisible();
    await expectScreenPasses(p, `Ficha com as anotações ${where}`);
    await panel.getByRole('button', { name: 'Nova anotação' }).click();
    await expect(panel.getByRole('heading', { name: 'Nova anotação' })).toBeVisible();
    await expectScreenPasses(p, `Ficha, nova anotação ${where}`);
    await panel.getByRole('button', { name: 'Cancelar' }).click();
    await m.goto(`/campaigns/${campaignId}/characters/${table.characterId}`);
    await expect(m.getByRole('heading', { name: 'Pensantus' }).first()).toBeVisible();
    await expect(m.getByRole('heading', { name: 'Anotações' })).toHaveCount(0);
  } finally {
    if (campaignId) {
      await endOpenSessionRPC(m, campaignId);
    }
    await master.close();
    await player.close();
  }
}

test('pistas, ganchos e anotações passam no axe e nas conferências de layout no tema claro, no desktop', { tag: ['@a11y', '@MR-029', '@MR-030'] }, async ({ browser }) => {
  test.setTimeout(600_000);
  await scanNotesScreens(browser, 'light', 1280);
});

test('pistas, ganchos e anotações passam no axe e nas conferências de layout no tema escuro, no celular', { tag: ['@a11y', '@MR-029', '@MR-030'] }, async ({ browser }) => {
  test.setTimeout(600_000);
  await scanNotesScreens(browser, 'dark', 390);
});

test('pistas, ganchos e anotações passam no axe e nas conferências de layout no tema escuro, no desktop de 1024', { tag: ['@a11y', '@MR-029', '@MR-030'] }, async ({ browser }) => {
  test.setTimeout(600_000);
  await scanNotesScreens(browser, 'dark', 1024);
});

test('pistas, ganchos e anotações passam no axe e nas conferências de layout no tema claro, no celular de 320', { tag: ['@a11y', '@MR-029', '@MR-030'] }, async ({ browser }) => {
  test.setTimeout(600_000);
  await scanNotesScreens(browser, 'light', 320);
});

/**
 * The session summary (Etapa 8, MR-032, RN-20; E8-11 states 4 and 5): the master's "Sessão encerrada" with the
 * highlights and the table, the player's card "A sessão acabou" and the plain notice after "Fechar". The rolls are
 * made through the API, with the DC shown, so the numbers are the same on every run.
 */
async function scanSessionSummaryScreens(browser: Browser, colorScheme: 'light' | 'dark', width: number): Promise<void> {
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
    const table = await tableForScenes(m, p, `Acessibilidade resumo ${Date.now()}`);
    campaignId = table.campaignId;
    await setShowDcRPC(m, table, table.cartId, true);
    await openSceneRPC(m, campaignId, table.cartId);
    await openSessionPage(p, campaignId);
    const open1 = await getOpenSceneRPC(p, campaignId);
    const actionIds = open1.scene!.actions.map((a) => a.id);
    await rollSceneRPC(p, campaignId, actionIds[0], 11);
    await rollSceneRPC(p, campaignId, actionIds[4], 3);
    await openSessionPage(m, campaignId);
    await openRolls(m, 2);
    await expect(m.getByText('Passou · CD 12')).toBeVisible();

    await endSessionFromBar(m);
    await expect(m.getByRole('heading', { name: 'Sessão encerrada' })).toBeVisible();
    await expect(m.getByRole('table', { name: 'Testes passados fora do combate' })).toBeVisible();
    await expectScreenPasses(m, `Resumo da sessão do mestre ${where}`);

    const card = p.getByRole('region', { name: 'Resumo da sessão' });
    await expect(card.getByRole('heading', { name: 'A sessão acabou' })).toBeVisible();
    await expect(card.getByRole('heading', { name: 'Seu resultado, Pensantus' })).toBeVisible();
    await expectScreenPasses(p, `Cartão "A sessão acabou" do jogador ${where}`);
    await card.getByRole('button', { name: 'Fechar' }).last().click();
    await expect(p.getByText('A sessão acabou.')).toBeVisible();
    await expectScreenPasses(p, `A sessão acabou, o aviso simples ${where}`);
  } finally {
    if (campaignId) {
      await endOpenSessionRPC(m, campaignId);
    }
    await master.close();
    await player.close();
  }
}

test('o resumo da sessão passa no axe e nas conferências de layout no tema claro, no desktop', { tag: ['@a11y', '@MR-032'] }, async ({ browser }) => {
  test.setTimeout(240_000);
  await scanSessionSummaryScreens(browser, 'light', 1280);
});

test('o resumo da sessão passa no axe e nas conferências de layout no tema escuro, no celular', { tag: ['@a11y', '@MR-032'] }, async ({ browser }) => {
  test.setTimeout(240_000);
  await scanSessionSummaryScreens(browser, 'dark', 390);
});

test('o resumo da sessão passa no axe e nas conferências de layout no tema claro, no celular de 320', { tag: ['@a11y', '@MR-032'] }, async ({ browser }) => {
  test.setTimeout(240_000);
  await scanSessionSummaryScreens(browser, 'light', 320);
});

/**
 * "Voltar à cidade" and "Mais tesouro encontrado" (Etapa 9, MR-041, MR-032; E9-09): the Experiência panel of a
 * campaign by gold with its strip and the two buttons, "Dar XP" with the strip, the conversion dialog (everything
 * checked, a change, nothing checked, a refusal, nothing to convert), the history line and the question to undo,
 * the player's view, the campaign by enemies, and the session summary with the treasure block and the card.
 */
async function scanGoldScreens(browser: Browser, colorScheme: 'light' | 'dark', width: number): Promise<void> {
  const viewport = { width, height: width >= 768 ? 900 : width <= 320 ? 568 : 844 };
  const master = await browser.newContext({ storageState: authStatePath('Mestre Teste'), colorScheme, viewport, ...featShotScale });
  const player = await browser.newContext({ storageState: authStatePath('Jogador Teste'), colorScheme, viewport });
  const m = await master.newPage();
  const p = await player.newPage();
  const where = `(${colorScheme}, ${width}px)`;
  const campaigns: string[] = [];
  const panel = (page: Page) => page.getByRole('region', { name: 'Experiência', exact: true });
  try {
    await m.goto('/');
    await p.goto('/');

    // Nothing found yet: the strip invites, and the dialog explains.
    const gold = await tableForGold(m, p, `Acessibilidade ouro ${Date.now()}`);
    campaigns.push(gold.campaignId);
    await open(m, `/campaigns/${gold.campaignId}`);
    await expect(panel(m)).toContainText('Nenhum tesouro esperando.');
    await expectScreenPasses(m, `Experiência por ouro, nada esperando ${where}`);
    await panel(m).getByRole('button', { name: 'Voltar à cidade', exact: true }).click();
    const empty = m.getByRole('dialog', { name: 'Voltar à cidade' });
    await expect(empty).toContainText('Nenhum tesouro encontrado para converter.');
    await expectScreenPasses(m, `Voltar à cidade, nada para converter ${where}`);
    await empty.getByRole('button', { name: 'Fechar', exact: true }).last().click();

    // Three finds: the strip, the dialog and its calculation in each state.
    const ids = await threeTreasuresRPC(m, gold);
    await open(m, `/campaigns/${gold.campaignId}`);
    await expect(panel(m).getByText('3 tesouros · 420 PO')).toBeVisible();
    await expectScreenPasses(m, `Experiência por ouro, três tesouros esperando ${where}`);
    await panel(m).getByRole('button', { name: 'Voltar à cidade', exact: true }).click();
    const town = m.getByRole('dialog', { name: 'Voltar à cidade' });
    await expect(town).toContainText('420 XP ÷ 1 = 420 XP para cada');
    await expectScreenPasses(m, `Voltar à cidade, tudo marcado ${where}`);
    await town.getByRole('checkbox', { name: 'Converter Ídolo de prata' }).uncheck({ force: true });
    await expect(town).toContainText('370 XP ÷ 1 = 370 XP para cada');
    await expectScreenPasses(m, `Voltar à cidade, sem um tesouro ${where}`);
    await town.getByRole('checkbox', { name: 'Marcar Pensantus' }).uncheck({ force: true });
    await expect(town).toContainText('Marque pelo menos um tesouro e um personagem.');
    await expectScreenPasses(m, `Voltar à cidade, ninguém marcado ${where}`);
    await town.getByRole('button', { name: 'Cancelar' }).click();

    // Converted meanwhile: the refusal stays in the dialog.
    await panel(m).getByRole('button', { name: 'Voltar à cidade', exact: true }).click();
    await expect(m.getByRole('dialog', { name: 'Voltar à cidade' })).toContainText('420 XP ÷ 1 = 420 XP para cada');
    const other = await callRPC(m, 'meurpg.progression.v1.ProgressionService/AwardXP', {
      campaignId: gold.campaignId,
      mode: 'XP_AWARD_MODE_GOLD',
      reason: 'Voltar à cidade',
      characterIds: gold.characterIds,
      treasurePointIds: [ids[0]],
      idempotencyKey: crypto.randomUUID(),
    });
    expect(other.ok(), await other.text()).toBeTruthy();
    await m.getByRole('dialog', { name: 'Voltar à cidade' }).getByRole('button', { name: /^Dar 420 XP/ }).click();
    await expect(m.getByRole('dialog', { name: 'Voltar à cidade' }).getByRole('alert')).toContainText('já virou XP em outro prêmio');
    await expectScreenPasses(m, `Voltar à cidade, o erro no lugar ${where}`);
    await m.getByRole('dialog', { name: 'Voltar à cidade' }).getByRole('button', { name: /^Dar 170 XP/ }).click();
    await expect(panel(m).getByRole('status').filter({ hasText: 'foram convertidos' })).toContainText('Os 2 tesouros foram convertidos.');
    // The master's history is folded under "Histórico de XP (N)": the line of the award is in it.
    await openXpHistory(m);
    await expect(panel(m).getByText('Voltar à cidade · 170 PO em 2 tesouros')).toBeVisible();
    await expectScreenPasses(m, `Experiência, depois de converter ${where}`);
    await panel(m).getByRole('button', { name: /^Desfazer/ }).click();
    await expect(panel(m).getByRole('alertdialog')).toContainText('voltam a “encontrado, não convertido”');
    await expectScreenPasses(m, `Experiência, desfazer a conversão ${where}`);
    await panel(m).getByRole('alertdialog').getByRole('button', { name: 'Desfazer XP' }).click();
    await expect(panel(m).getByRole('status').filter({ hasText: 'XP desfeito' })).toBeVisible();
    await expectScreenPasses(m, `Experiência, conversão desfeita ${where}`);

    // "Dar XP" has the strip too, and its button.
    await panel(m).getByRole('button', { name: 'Dar XP' }).click();
    const give = m.getByRole('dialog', { name: 'Dar XP' });
    await expect(give).toContainText('ou digite o ouro');
    await expectScreenPasses(m, `Dar XP por ouro com os tesouros ${where}`);
    await give.getByRole('button', { name: 'Cancelar' }).click();

    // The player: the history line and the strip's absence.
    await panel(m).getByRole('button', { name: 'Voltar à cidade', exact: true }).click();
    await m.getByRole('dialog', { name: 'Voltar à cidade' }).getByRole('button', { name: /^Dar 170 XP/ }).click();
    await expect(panel(m).getByRole('status').filter({ hasText: 'foram convertidos' })).toContainText('Os 2 tesouros foram convertidos.');
    await open(p, `/campaigns/${gold.campaignId}`);
    await expect(panel(p)).toContainText('Voltar à cidade · 170 PO em 2 tesouros');
    await expectScreenPasses(p, `Experiência por ouro, jogador ${where}`);

    // A campaign by enemies: no button, the line why.
    const enemies = await tableForGold(m, p, `Acessibilidade inimigos ${Date.now()}`, 'XP_MODE_ENEMIES');
    campaigns.push(enemies.campaignId);
    await treasureFoundRPC(m, enemies, { name: 'Baú de moedas', valuePo: 250, finders: [enemies.characterIds[0]] });
    await open(m, `/campaigns/${enemies.campaignId}`);
    await expect(panel(m)).toContainText('Esta campanha dá XP por inimigos, então o tesouro não vira XP.');
    await expectScreenPasses(m, `Experiência por inimigos, com tesouro ${where}`);

    // "Dar XP" of the live session (state 6c): the strip with the way in, then the conversion from it.
    const live = await tableForGold(m, p, `Acessibilidade ouro sessão ${Date.now()}`);
    campaigns.push(live.campaignId);
    await threeTreasuresRPC(m, live);
    await startSessionRPC(m, live.campaignId);
    await openSessionPage(m, live.campaignId, 'grupo');
    await m.getByRole('button', { name: 'Dar XP', exact: true }).click();
    const liveGive = m.getByRole('dialog', { name: 'Dar XP' });
    await expect(liveGive).toContainText('3 tesouros · 420 PO');
    await expectScreenPasses(m, `Dar XP da sessão com a faixa de tesouros ${where}`);
    await liveGive.getByRole('button', { name: 'Voltar à cidade' }).click();
    await expect(m.getByRole('dialog', { name: 'Voltar à cidade' })).toContainText('420 XP ÷ 1 = 420 XP para cada');
    await expectScreenPasses(m, `Voltar à cidade aberto do Dar XP da sessão ${where}`);
    await m.getByRole('dialog', { name: 'Voltar à cidade' }).getByRole('button', { name: 'Cancelar' }).click();
    await endOpenSessionRPC(m, live.campaignId);

    // The session summary: the master's block and the player's card.
    const summary = await tableForGold(m, p, `Acessibilidade resumo ouro ${Date.now()}`, 'XP_MODE_ENEMIES');
    campaigns.push(summary.campaignId);
    await startSessionRPC(m, summary.campaignId);
    await threeTreasuresRPC(m, summary);
    await openSessionPage(p, summary.campaignId);
    await openSessionPage(m, summary.campaignId);
    await endSessionFromBar(m);
    await expect(m.getByRole('heading', { name: 'Sessão encerrada' })).toBeVisible();
    await expect(m.getByRole('table', { name: 'Mais tesouro encontrado' })).toBeVisible();
    await expectScreenPasses(m, `Resumo da sessão com Mais tesouro encontrado, mestre ${where}`);
    const card = p.getByRole('region', { name: 'Resumo da sessão' });
    await expect(card.getByRole('heading', { name: 'A sessão acabou' })).toBeVisible();
    await expect(card).toContainText('Mais tesouro encontrado');
    await expectScreenPasses(p, `Cartão com Mais tesouro encontrado, jogador ${where}`);
  } finally {
    for (const id of campaigns) {
      await endOpenSessionRPC(m, id);
    }
    await master.close();
    await player.close();
  }
}

test('"Voltar à cidade" e o tesouro no resumo passam no axe e nas conferências de layout no tema claro, no desktop', { tag: ['@a11y', '@MR-041', '@MR-032'] }, async ({ browser }) => {
  test.setTimeout(420_000);
  await scanGoldScreens(browser, 'light', 1280);
});

test('"Voltar à cidade" e o tesouro no resumo passam no axe e nas conferências de layout no tema escuro, no celular', { tag: ['@a11y', '@MR-041', '@MR-032'] }, async ({ browser }) => {
  test.setTimeout(420_000);
  await scanGoldScreens(browser, 'dark', 390);
});

test('"Voltar à cidade" e o tesouro no resumo passam no axe e nas conferências de layout no tema escuro, no desktop de 1024', { tag: ['@a11y', '@MR-041', '@MR-032'] }, async ({ browser }) => {
  test.setTimeout(420_000);
  await scanGoldScreens(browser, 'dark', 1024);
});

test('"Voltar à cidade" e o tesouro no resumo passam no axe e nas conferências de layout no tema claro, no celular de 320', { tag: ['@a11y', '@MR-041', '@MR-032'] }, async ({ browser }) => {
  test.setTimeout(420_000);
  await scanGoldScreens(browser, 'light', 320);
});

/**
 * "Regras da mesa" (MR-025, RN-24, RN-09; E10-03 states 1 to 3): the page as saved, a style chosen (the notice and
 * the "Mudou" tags, the save bar lit), the XP mode question open in place, and the rules for a table with a long
 * list of reminders. The XP question needs XP already given, so the campaign has Pensantus and an award.
 */
async function scanTableRules(browser: Browser, colorScheme: 'light' | 'dark', width: number): Promise<void> {
  test.setTimeout(120_000);
  const mContext = await browser.newContext({ storageState: authStatePath('Mestre Teste'), colorScheme, viewport: { width, height: 900 } });
  const pContext = await newSignedInContext(browser, 'Jogador Teste');
  try {
    const m = await mContext.newPage();
    const p = await pContext.newPage();
    await Promise.all([m.goto('/'), p.goto('/')]);
    const table = await tableForXp(m, p, `Acessibilidade regras ${Date.now()}`);
    await awardXpRPC(m, table.campaignId, { mode: 'MANUAL', reason: 'A porta da torre', characterIds: [table.characterId], amount: 50 });
    await setTableRulesRPC(m, table.campaignId, { houseRules: ['Beber uma poção é uma ação bônus', 'Quem cai fica caído até o fim do turno'] });
    const where = `(${colorScheme}, ${width}px)`;

    await m.goto(`/campaigns/${table.campaignId}/setup`);
    await expect(m.getByRole('heading', { level: 1 })).toBeVisible();
    await expectLoaded(m);
    await expectScreenPasses(m, `Campanha com o painel Regras da mesa ${where}`);

    await open(m, `/campaigns/${table.campaignId}/rules`);
    await expectScreenPasses(m, `Regras da mesa ${where}`);
    await pickRadio(m, /Mesa física/);
    await expect(m.getByText(/o estilo preencheu/)).toBeVisible();
    await expectScreenPasses(m, `Regras da mesa, um estilo escolhido ${where}`);
    await pickRadio(m, /Por marcos/);
    await m.getByRole('button', { name: 'Mudar para marcos' }).click();
    await expect(m.getByRole('heading', { name: 'Mudar para “por marcos”?' })).toBeVisible();
    await expectScreenPasses(m, `Regras da mesa, mudar o modo de XP ${where}`);

    // A player is told it is the master's page.
    await open(p, `/campaigns/${table.campaignId}/rules`);
    await expect(p.getByText('Só o mestre muda as regras da mesa.')).toBeVisible();
    await expectScreenPasses(p, `Regras da mesa, visto por um jogador ${where}`);
  } finally {
    await Promise.all([mContext.close(), pContext.close()]);
  }
}

test('as regras da mesa passam no axe e nas conferências de layout no tema claro, no desktop', { tag: ['@a11y', '@RN-24', '@RN-09'] }, async ({ browser }) => {
  await scanTableRules(browser, 'light', 1280);
});

test('as regras da mesa passam no axe e nas conferências de layout no tema escuro, no celular', { tag: ['@a11y', '@RN-24', '@RN-09'] }, async ({ browser }) => {
  await scanTableRules(browser, 'dark', 390);
});

test('as regras da mesa passam no axe e nas conferências de layout no tema escuro, no celular de 320', { tag: ['@a11y', '@RN-24'] }, async ({ browser }) => {
  await scanTableRules(browser, 'dark', 320);
});

/**
 * The "Habilidades" step of a player who makes a new sheet by the table's rules (E10-03 state 4): the four ways, each
 * with what it shows (the placing of the standard array, the point buy with the points left, the 4d6 the server
 * rolled and the physical dice to type, and the typed values).
 */
async function scanTableAbilities(browser: Browser, colorScheme: 'light' | 'dark', width: number): Promise<void> {
  test.setTimeout(180_000);
  const mContext = await newSignedInContext(browser, 'Mestre Teste');
  const pContext = await browser.newContext({ storageState: authStatePath('Jogador Teste'), colorScheme, viewport: { width, height: 900 } });
  try {
    const m = await mContext.newPage();
    const p = await pContext.newPage();
    await Promise.all([m.goto('/'), p.goto('/')]);
    const campaignId = await campaignWithEmptyPlayer(m, p, `Acessibilidade habilidades ${Date.now()}`);
    const where = `(${colorScheme}, ${width}px)`;
    await open(p, `/campaigns/${campaignId}/characters/new`);
    await p.getByLabel('Nome do personagem', { exact: true }).fill('Ícaro');
    await p.getByRole('tab', { name: 'Habilidades' }).click();
    await expect(p.getByRole('radio', { name: 'Padrão' })).toBeChecked();
    await expectScreenPasses(p, `Habilidades, conjunto padrão ${where}`);

    await method(p, 'Pontos');
    for (let i = 0; i < 7; i++) {
      await p.getByRole('button', { name: 'Aumentar Sabedoria', exact: true }).click();
    }
    await expect(p.getByText('Restam 18 pontos')).toBeVisible();
    await expectScreenPasses(p, `Habilidades, compra por pontos ${where}`);

    await method(p, '4d6');
    await expectScreenPasses(p, `Habilidades, 4d6 ainda sem rolar ${where}`);
    await p.getByRole('button', { name: 'Rolar as habilidades' }).click();
    await expect(p.getByText(/Rolados em/)).toBeVisible();
    await expectScreenPasses(p, `Habilidades, 4d6 rolados pelo servidor ${where}`);

    await method(p, 'Digitar');
    await p.locator('input').and(p.getByLabel('Força', { exact: true })).fill('19');
    await expectScreenPasses(p, `Habilidades, digitar com um valor fora do limite ${where}`);

    // Physical dice: a second campaign where everybody rolls their own.
    const physical = await campaignWithEmptyPlayer(m, p, `Acessibilidade dados ${Date.now()}`);
    await setTableRulesRPC(m, physical, { diceMode: 'DICE_MODE_PHYSICAL' });
    await leaveAnyway(p, () => open(p, `/campaigns/${physical}/characters/new`));
    await p.getByRole('tab', { name: 'Habilidades' }).click();
    await method(p, '4d6');
    await expect(p.getByText('Digite os quatro dados de cada rolagem.')).toBeVisible();
    await expectScreenPasses(p, `Habilidades, dados físicos a digitar ${where}`);
  } finally {
    await Promise.all([mContext.close(), pContext.close()]);
  }
}

test('as habilidades por jeito passam no axe e nas conferências de layout no tema claro, no desktop', { tag: ['@a11y', '@RN-24'] }, async ({ browser }) => {
  await scanTableAbilities(browser, 'light', 1280);
});

test('as habilidades por jeito passam no axe e nas conferências de layout no tema escuro, no celular', { tag: ['@a11y', '@RN-24'] }, async ({ browser }) => {
  await scanTableAbilities(browser, 'dark', 390);
});

test('as habilidades por jeito passam no axe e nas conferências de layout no tema claro, no celular de 320', { tag: ['@a11y', '@RN-24'] }, async ({ browser }) => {
  await scanTableAbilities(browser, 'light', 320);
});


/**
 * The treasure generator (Etapa 10, slice 10.17c: MR-044, MR-041, RN-09, RN-10; E10-10 states 1 to 6): nothing generated, a hoard, an
 * individual treasure, a failing and a busy generator, an item's description, "Pôr no mapa" (on a map with rooms, and on a map without a
 * grid), the confirmation, a gold campaign's line and the player's notice. On a phone the item and "Pôr no mapa" are sheets.
 */
async function scanTreasureScreens(browser: Browser, colorScheme: 'light' | 'dark', width: number): Promise<void> {
  const viewport = { width, height: width >= 768 ? 900 : width <= 320 ? 568 : 844 };
  const context = await browser.newContext({ storageState: authStatePath('Mestre Teste'), colorScheme, viewport });
  const playerContext = await browser.newContext({ storageState: authStatePath('Jogador Teste'), colorScheme, viewport });
  const m = await context.newPage();
  const p = await playerContext.newPage();
  const where = `(${colorScheme}, ${width}px)`;
  try {
    await m.goto('/');
    await p.goto('/');
    const table = await tableForMaps(m, p, `Acessibilidade tesouro ${Date.now()}`);
    const campaignId = table.campaignId;
    const made = await callRPC(m, 'meurpg.maps.v1.DungeonService/CreateDungeonMap', { campaignId, name: 'A masmorra do teste', seed: '48213', options: { width: 31, height: 21, roomSideMin: 3, roomSideMax: 9 } });
    expect(made.ok(), await made.text()).toBeTruthy();
    const route = treasureRoute(campaignId);
    const generate = m.getByRole('button', { name: 'Gerar tesouro' });
    const dialogOrSheet = m.locator('mat-dialog-container, mat-bottom-sheet-container').last();

    await open(m, `/campaigns/${campaignId}/prep`);
    await expect(m.getByRole('link', { name: 'Gerar tesouro' })).toBeVisible();
    await expectScreenPasses(m, `Campanha, "Gerar tesouro" no painel Mapas ${where}`);

    await open(m, route);
    await expect(m.getByText('Nada gerado ainda.')).toBeVisible();
    await expectScreenPasses(m, `Tesouro, nada gerado ${where}`);

    // Busy: the server does not answer.
    await m.route('**/*TreasureService/GenerateTreasure', () => new Promise(() => undefined));
    await generate.click();
    await expect(m.getByRole('button', { name: 'Gerando...' })).toBeVisible();
    await expectScreenPasses(m, `Tesouro, gerando ${where}`);
    await m.unroute('**/*TreasureService/GenerateTreasure');

    // Failing.
    await m.route('**/*TreasureService/GenerateTreasure', (r) => r.fulfill({ status: 503, contentType: 'application/json', body: '{"code":"unavailable","message":"x"}' }));
    await open(m, route);
    await m.getByRole('button', { name: 'Gerar tesouro' }).click();
    await expect(m.getByRole('alert')).toContainText('o servidor não respondeu');
    await expectScreenPasses(m, `Tesouro, com falha ${where}`);
    await m.unroute('**/*TreasureService/GenerateTreasure');

    await m.getByRole('button', { name: 'Tentar de novo' }).first().click();
    await expect(m.getByTestId('treasure-seed')).toBeVisible();
    await expectScreenPasses(m, `Tesouro, o covil ${where}`);

    // An item's description.
    await m.locator('.item__desc').first().click();
    await expect(m.getByText('Texto do SRD 5.1 (tradução nossa)')).toBeVisible();
    await expectScreenPasses(m, `Tesouro, a descrição de um item ${where}`);
    await m.getByRole('button', { name: 'Ver em inglês' }).click();
    await expect(m.getByText('Texto do SRD 5.1 (em inglês)')).toBeVisible();
    await expectScreenPasses(m, `Tesouro, a descrição de um item, em inglês ${where}`);
    await m.keyboard.press('Escape');

    // "Pôr no mapa", on the dungeon (rooms), then on a map without a grid.
    const png = await canvasPng(m, 640, 400, 'Sem grade');
    const imageId = await uploadImageRPC(m, campaignId, 'Sem grade', png);
    await createMapRPC(m, campaignId, 'Mapa sem grade', imageId);
    await m.getByRole('button', { name: 'Pôr no mapa' }).click();
    await expect(dialogOrSheet.getByRole('heading', { name: 'Pôr no mapa' })).toBeVisible();
    await expect(dialogOrSheet.getByText(width < 768 ? 'Em que sala?' : /Onde\s+Na Sala/)).toBeVisible();
    if (width >= 768) {
      await expect(dialogOrSheet.locator('.mv__img')).toBeVisible();
      await expect.poll(() => dialogOrSheet.locator('.mv__img').evaluate((img: HTMLImageElement) => img.complete && img.naturalWidth > 0)).toBe(true);
    }
    await expectScreenPasses(m, `Tesouro, "Pôr no mapa" ${where}`);
    await dialogOrSheet.locator('select[data-field=map]').selectOption({ label: 'Mapa sem grade · sem grade' });
    await expect(dialogOrSheet.getByTestId('no-grid')).toBeVisible();
    await expectScreenPasses(m, `Tesouro, "Pôr no mapa" num mapa sem grade ${where}`);
    await dialogOrSheet.locator('select[data-field=map]').selectOption({ label: 'A masmorra do teste' });
    await expect(dialogOrSheet.getByTestId('no-grid')).toHaveCount(0);
    await dialogOrSheet.getByRole('button', { name: 'Pôr no mapa' }).click();
    await expect(m.getByTestId('treasure-placed')).toBeVisible();
    await expectScreenPasses(m, `Tesouro, posto no mapa ${where}`);

    await m.locator('.seg__item', { hasText: 'Individual' }).first().click();
    await generate.click();
    await expect(m.getByRole('heading', { name: /Tesouro individual/ })).toBeVisible();
    await expectScreenPasses(m, `Tesouro, o individual ${where}`);

    // A gold campaign: the line says the gold is converted in "Voltar à cidade".
    const gold = await callRPC(m, 'meurpg.campaigns.v1.CampaignService/CreateCampaign', { name: `Estrada de Ouro ${Date.now()}`, xpMode: 'XP_MODE_GOLD' });
    expect(gold.ok()).toBeTruthy();
    await open(m, treasureRoute((await gold.json()).campaign.id as string));
    await m.getByRole('button', { name: 'Gerar tesouro' }).click();
    await expect(m.getByTestId('treasure-gold-line')).toContainText('converte isto em XP');
    await expectScreenPasses(m, `Tesouro, numa campanha por ouro ${where}`);

    // A player: a calm notice.
    await open(p, route);
    await expect(p.getByText('Só o mestre gera o tesouro da campanha.')).toBeVisible();
    await expectScreenPasses(p, `Tesouro, o aviso do jogador ${where}`);
  } finally {
    await context.close();
    await playerContext.close();
  }
}

for (const [scheme, width, label] of [
  ['light', 1280, 'tema claro, no desktop'],
  ['dark', 1024, 'tema escuro, no desktop de 1024'],
  ['dark', 390, 'tema escuro, no celular'],
  ['light', 320, 'tema claro, no celular de 320'],
] as const) {
  test(`o gerador de tesouro passa no axe e nas conferências de layout no ${label}`, { tag: ['@a11y', '@MR-044'] }, async ({ browser }) => {
    test.setTimeout(600_000);
    await scanTreasureScreens(browser, scheme, width);
  });
}

/** The campaign package (MR-050): the export page (idle, running through a
 * fulfilled `GetCampaignExport`, done with "Baixar de novo") and the import
 * page (choose, a file refused before upload, preview, refused, newer
 * version, done). The package is a real one, exported and fetched by the
 * test; the running export is the one state too quick to catch for real. */
async function scanPackage(browser: Browser, colorScheme: 'light' | 'dark', width: number, owner: TestUser): Promise<void> {
  const context = await browser.newContext({
    storageState: authStatePath(owner),
    colorScheme,
    viewport: { width, height: 900 },
  });
  const page = await context.newPage();
  const where = `(${colorScheme}, ${width}px)`;
  const input = page.getByLabel('Arquivo do pacote da campanha');
  try {
    await page.goto('/');
    const table = await tableForPackage(page, `Acessibilidade pacote ${Date.now()}`);

    await open(page, `/campaigns/${table.campaignId}/setup`);
    await expect(page.getByRole('link', { name: 'Exportar campanha' })).toBeVisible();
    await expectScreenPasses(page, `Campanha com o painel Pacote da campanha ${where}`);

    await open(page, `/campaigns/${table.campaignId}/export`);
    await expect(page.getByRole('button', { name: 'Exportar campanha' })).toBeVisible();
    await expectScreenPasses(page, `Exportar campanha, antes de exportar ${where}`);

    const running = '**/meurpg.campaignpackage.v1.CampaignPackageService/GetCampaignExport';
    await page.route(running, (route) =>
      route.fulfill({
        contentType: 'application/json',
        json: { export: { id: 'a11y', state: 'CAMPAIGN_EXPORT_STATE_RUNNING', percent: 40 }, estimatedBytes: '4096' },
      }),
    );
    await page.reload();
    await expect(page.getByRole('progressbar', { name: 'Progresso da exportação' })).toBeVisible();
    await expectScreenPasses(page, `Exportar campanha, exportando ${where}`);
    await page.unroute(running);

    await exportThroughScreen(page, table.campaignId);
    await expectLoaded(page);
    await expectScreenPasses(page, `Exportar campanha, pacote pronto ${where}`);
    const href = await page.getByRole('link', { name: 'Baixar de novo' }).getAttribute('href');
    const fetched = await page.request.get(href!);
    expect(fetched.ok()).toBeTruthy();
    const zip = await fetched.body();

    await open(page, '/campaigns');
    await expect(page.getByRole('link', { name: 'Importar campanha' })).toBeVisible();
    await expectScreenPasses(page, `Minhas campanhas com Importar campanha ${where}`);

    await open(page, '/campaigns/import');
    await expect(page.getByRole('button', { name: 'Escolher o arquivo' })).toBeVisible();
    await expectScreenPasses(page, `Importar campanha, escolher o arquivo ${where}`);

    await input.setInputFiles({ name: 'notas.txt', mimeType: 'text/plain', buffer: Buffer.from('não é um pacote') });
    await expect(page.locator('.mr-notice--danger').filter({ hasText: 'Esse arquivo não parece um pacote de campanha.' })).toBeVisible();
    await expect(page.getByRole('status').filter({ hasText: 'Esse arquivo não parece um pacote de campanha.' })).toHaveCount(1);
    await expectScreenPasses(page, `Importar campanha, arquivo recusado ${where}`);

    await input.setInputFiles({ name: 'falso.meurpg.zip', mimeType: 'application/zip', buffer: Buffer.from('só tem o nome') });
    await expect(page.getByRole('strong').filter({ hasText: 'Este pacote não pode ser criado.' })).toBeVisible({ timeout: 60_000 });
    await expectScreenPasses(page, `Importar campanha, pacote recusado ${where}`);

    await page.getByRole('button', { name: 'Escolher outro arquivo' }).click();
    await input.setInputFiles({ name: 'futuro.meurpg.zip', mimeType: 'application/zip', buffer: zipWithManifest({ format_version: 2 }) });
    await expect(page.getByRole('strong').filter({ hasText: 'Este pacote é de uma versão mais nova do MeuRPG' })).toBeVisible({ timeout: 60_000 });
    await expectScreenPasses(page, `Importar campanha, versão mais nova ${where}`);

    await page.getByRole('button', { name: 'Escolher outro arquivo' }).click();
    await input.setInputFiles({ name: 'pacote.meurpg.zip', mimeType: 'application/zip', buffer: zip });
    await expect(page.getByRole('button', { name: 'Criar campanha' })).toBeVisible({ timeout: 60_000 });
    await expectLoaded(page);
    await expectScreenPasses(page, `Importar campanha, prévia ${where}`);

    await page.getByRole('button', { name: 'Criar campanha' }).click();
    await expect(page.getByRole('heading', { level: 2, name: 'Campanha criada' })).toBeVisible({ timeout: 60_000 });
    await expectScreenPasses(page, `Importar campanha, campanha criada ${where}`);

    // The player's side of the export page: only the master exports.
    const playerContext = await newSignedInContext(browser, 'Mestre Teste', { colorScheme, viewport: { width, height: 900 } });
    try {
      const player = await playerContext.newPage();
      await player.goto('/');
      await joinAsPlayer(page, player, table.campaignId);
      await open(player, `/campaigns/${table.campaignId}/export`);
      await expect(player.getByText('Só o mestre exporta a campanha.')).toBeVisible();
      await expectScreenPasses(player, `Exportar campanha, vista do jogador ${where}`);
    } finally {
      await playerContext.close();
    }
  } finally {
    await context.close();
  }
}

test('o pacote da campanha passa no axe e nas conferências de layout no tema claro, no desktop', { tag: ['@a11y', '@MR-050'] }, async ({ browser }) => {
  test.slow();
  // One import upload per account at a time: each scan, and campaign-package.spec.ts, imports as its own account.
  await scanPackage(browser, 'light', 1280, 'Jogador Teste');
});

test('o pacote da campanha passa no axe e nas conferências de layout no tema escuro, no celular', { tag: ['@a11y', '@MR-050'] }, async ({ browser }) => {
  test.slow();
  await scanPackage(browser, 'dark', 390, 'E-mail Não Verificado');
});

/**
 * The reserved characters and their claim links (MR-049, PM-09): the master's list with a row in each state of the link, a
 * question asked in place, the dialog that makes the link (before and after), the editor of a reserved character, and the page
 * a player opens with the link: signed out (the same for every link), the card, the page of a link that cannot be used and the
 * master's own link.
 */
async function scanClaims(browser: Browser, colorScheme: 'light' | 'dark', width: number): Promise<void> {
  test.setTimeout(150_000);
  const view = { colorScheme, viewport: { width, height: 900 } } as const;
  // The master's "Copiar link" writes to the clipboard, which a headless browser allows only when it is granted.
  const mContext = await browser.newContext({ storageState: authStatePath('Mestre Teste'), permissions: ['clipboard-read', 'clipboard-write'], ...view });
  const pContext = await browser.newContext({ storageState: authStatePath('Jogador Teste'), ...view });
  const gContext = await browser.newContext({ storageState: { cookies: [], origins: [] }, ...view });
  const where = `(${colorScheme}, ${width}px)`;
  try {
    const m = await mContext.newPage();
    const p = await pContext.newPage();
    const g = await gContext.newPage();
    await Promise.all([m.goto('/'), p.goto('/')]);
    const created = await callRPC(m, 'meurpg.campaigns.v1.CampaignService/CreateCampaign', { name: `Acessibilidade reservados ${Date.now()}`, xpMode: 'XP_MODE_ENEMIES' });
    expect(created.ok()).toBeTruthy();
    const campaignId = (await created.json()).campaign.id as string;
    const kai = await reservedRPC(m, campaignId, 'Kai');
    const salvia = await reservedRPC(m, campaignId, 'Sálvia');
    const ragna = await reservedRPC(m, campaignId, 'Ragna');
    const brisa = await reservedRPC(m, campaignId, 'Brisa');
    const salviaToken = await linkRPC(m, campaignId, salvia);
    await linkRPC(m, campaignId, ragna);
    await revokeLinkRPC(m, campaignId, ragna);
    const kaiToken = await linkRPC(m, campaignId, kai);
    const brisaToken = await linkRPC(m, campaignId, brisa);
    // The player takes Brisa, so the list has "Assumido por".
    await p.goto(claimRoute(brisaToken));
    await p.getByRole('button', { name: 'Assumir este personagem' }).click();
    await expect(p.getByRole('heading', { level: 1 })).toHaveText('Pronto: Brisa é seu');

    // The master's list: no link, sent, revoked and claimed, one row each.
    await open(m, `/campaigns/${campaignId}`);
    await expect(rowOf(m, 'Sálvia')).toContainText('Link enviado');
    await expect(rowOf(m, 'Ragna')).toContainText('Link revogado');
    await expect(rowOf(m, 'Brisa')).toContainText('Assumido por');
    await expectScreenPasses(m, `Personagens reservados ${where}`);
    await rowOf(m, 'Sálvia').getByRole('button', { name: /Revogar o link de Sálvia/ }).click();
    await expect(rowOf(m, 'Sálvia').getByRole('group', { name: 'Revogar o link de Sálvia?' })).toBeVisible();
    await expectScreenPasses(m, `Personagens reservados, revogar o link ${where}`);
    await rowOf(m, 'Sálvia').getByRole('button', { name: 'Cancelar' }).click();
    await rowOf(m, 'Brisa').getByRole('button', { name: /Devolver à reserva: Brisa/ }).click();
    await expect(rowOf(m, 'Brisa').getByRole('group', { name: 'Devolver Brisa à reserva?' })).toBeVisible();
    await expectScreenPasses(m, `Personagens reservados, devolver à reserva ${where}`);
    await rowOf(m, 'Brisa').getByRole('button', { name: 'Cancelar' }).click();
    await rowOf(m, 'Ragna').getByRole('button', { name: 'Excluir Ragna' }).click();
    await expect(rowOf(m, 'Ragna').getByRole('group', { name: 'Excluir Ragna?' })).toBeVisible();
    await expectScreenPasses(m, `Personagens reservados, excluir ${where}`);
    await rowOf(m, 'Ragna').getByRole('button', { name: 'Cancelar' }).click();

    // The dialog: the validity, then the link shown once.
    await rowOf(m, 'Ragna').getByRole('button', { name: /Gerar novo link/ }).click();
    const dialog = m.getByRole('dialog', { name: 'Gerar link para o jogador' });
    await expect(dialog.getByRole('radio', { name: '7 dias' })).toBeChecked();
    await expectScreenPasses(m, `Gerar link para o jogador ${where}`);
    await dialog.getByRole('button', { name: 'Gerar link' }).click();
    await expect(dialog.locator('.claim-link__field')).toBeVisible();
    await expectScreenPasses(m, `Gerar link para o jogador, o link ${where}`);
    await dialog.getByRole('button', { name: 'Copiar link' }).click();
    await expect(dialog.getByText('Link copiado.')).toBeVisible();
    await expectScreenPasses(m, `Gerar link para o jogador, link copiado ${where}`);

    await open(m, `/campaigns/${campaignId}/reserved/new`);
    await expect(m.getByText('Personagem reservado.')).toBeVisible();
    await expectScreenPasses(m, `Criar personagem para um jogador ${where}`);

    // The player's pages: the card, the page of a link that cannot be used, the master's own link and the signed-out page.
    await p.goto(claimRoute(kaiToken));
    await expect(p.getByRole('heading', { level: 1 })).toHaveText('Este personagem é seu?');
    await expectScreenPasses(p, `Link do personagem, o cartão ${where}`);
    await p.goto(claimRoute('x'));
    await expect(p.getByRole('heading', { level: 1 })).toHaveText('Este link não pode ser usado');
    await expectScreenPasses(p, `Link do personagem, o link que não vale ${where}`);
    await m.goto(claimRoute(salviaToken));
    await expect(m.getByRole('heading', { level: 1 })).toHaveText('Este link é para um jogador');
    await expectScreenPasses(m, `Link do personagem, o link do próprio mestre ${where}`);
    await g.goto(claimRoute(salviaToken));
    await expect(g.getByRole('heading', { level: 1 })).toHaveText('Assumir um personagem');
    await expect(g.getByRole('button', { name: 'Entrar com Google' })).toBeVisible();
    await expectScreenPasses(g, `Link do personagem, sem entrar ${where}`);
  } finally {
    await Promise.all([mContext.close(), pContext.close(), gContext.close()]);
  }
}

test('os reservados e os links passam no axe e nas conferências de layout no tema claro, no desktop', { tag: ['@a11y', '@MR-049'] }, async ({ browser }) => {
  await scanClaims(browser, 'light', 1280);
});

test('os reservados e os links passam no axe e nas conferências de layout no tema escuro, no desktop de 1024', { tag: ['@a11y', '@MR-049'] }, async ({ browser }) => {
  await scanClaims(browser, 'dark', 1024);
});

test('os reservados e os links passam no axe e nas conferências de layout no tema escuro, no celular', { tag: ['@a11y', '@MR-049'] }, async ({ browser }) => {
  await scanClaims(browser, 'dark', 390);
});

test('os reservados e os links passam no axe e nas conferências de layout no tema claro, no celular de 320', { tag: ['@a11y', '@MR-049'] }, async ({ browser }) => {
  await scanClaims(browser, 'light', 320);
});

/**
 * "Sessões anteriores" (PM-01): the campaign page's panel with a long list (the master's, the player's, and a
 * player's before any session ended, where it does not exist), the summary page of the master (with a combat's
 * table, without it) and of a player, the neighbours' links, a number that does not exist, and the generic page.
 */
async function scanPastSessions(browser: Browser, colorScheme: 'light' | 'dark', width: number): Promise<void> {
  const viewport = { width, height: width <= 390 ? 700 : 900 };
  const master = await browser.newContext({ storageState: authStatePath('Mestre Teste'), colorScheme, viewport, ...featShotScale });
  const player = await browser.newContext({ storageState: authStatePath('Jogador Teste'), colorScheme, viewport });
  const m = await master.newPage();
  const p = await player.newPage();
  const where = `(${colorScheme}, ${width}px)`;
  let campaignId = '';
  try {
    await m.goto('/');
    await p.goto('/');
    const table = await tableWithPensantus(m, p, `Acessibilidade sessões anteriores ${Date.now()}`);
    campaignId = table.campaignId;
    const route = `/campaigns/${campaignId}`;

    // Nothing ended yet: the master's empty box, and no panel for the player.
    await open(m, route);
    await openFoldedPanel(m, 'Sessões anteriores');
    await expect(m.getByRole('region', { name: 'Sessões anteriores' })).toContainText('Nenhuma sessão encerrada ainda');
    await expectScreenPasses(m, `Sessões anteriores, vazio do mestre ${where}`);
    await open(p, route);
    await expect(p.getByRole('region', { name: 'Sessões anteriores' })).toHaveCount(0);
    await expectScreenPasses(p, `Sessões anteriores, o jogador sem nenhuma ${where}`);

    // Six ended sessions: five show and "Mostrar as outras 1".
    for (let i = 0; i < 6; i++) {
      await endSessionRPC(m, campaignId, await startSessionRPC(m, campaignId));
    }
    await open(m, route);
    await openFoldedPanel(m, 'Sessões anteriores');
    const panel = (page: Page) => page.getByRole('region', { name: 'Sessões anteriores' });
    // A phone says "Sessões anteriores · 6"; a wider screen "6 encerradas".
    await expect(panel(m)).toContainText(width < 768 ? '· 6' : '6 encerradas');
    await expect(panel(m).getByRole('button', { name: 'Mostrar as outras 1' })).toBeVisible();
    await expectScreenPasses(m, `Sessões anteriores, lista do mestre ${where}`);
    await panel(m).getByRole('button', { name: 'Mostrar as outras 1' }).click();
    await expect(panel(m).getByRole('link', { name: 'Ver resumo da Sessão 1' })).toBeFocused();
    await expectScreenPasses(m, `Sessões anteriores, a lista inteira ${where}`);
    await open(p, route);
    await expect(panel(p)).toContainText('6 encerradas');
    await expectScreenPasses(p, `Sessões anteriores, lista do jogador ${where}`);

    // The summary page, as the master and as the player, and the pager.
    await open(m, `${route}/sessions/3`);
    await expect(m.getByRole('heading', { name: 'Em números' })).toBeVisible();
    await expect(m.getByRole('navigation', { name: 'Outras sessões' })).toContainText('Sessão 4');
    await expectScreenPasses(m, `O resumo da sessão, mestre ${where}`);
    await m.getByRole('navigation', { name: 'Outras sessões' }).getByRole('link', { name: 'Sessão 4' }).focus();
    await expectScreenPasses(m, `O resumo da sessão, foco na sessão vizinha ${where}`);
    await open(p, `${route}/sessions/3`);
    await expect(p.getByRole('heading', { name: 'A sessão acabou' })).toBeVisible();
    await expectScreenPasses(p, `O resumo da sessão, jogador ${where}`);

    // A number that does not exist, and the page for anyone who may not know.
    await open(m, `${route}/sessions/9`);
    await expect(m.getByRole('heading', { level: 1, name: 'Não há Sessão 9' })).toBeVisible();
    await expectScreenPasses(m, `O resumo da sessão, número que não existe ${where}`);
    await open(p, `${route}/sessions/abc`);
    await expect(p.getByRole('heading', { level: 1, name: 'Página não encontrada' })).toBeVisible();
    await expectScreenPasses(p, `O resumo da sessão, página genérica ${where}`);
  } finally {
    if (campaignId) {
      await endOpenSessionRPC(m, campaignId);
    }
    await master.close();
    await player.close();
  }
}

test('as sessões anteriores e o resumo passam no axe e nas conferências de layout no tema claro, no desktop', { tag: ['@a11y', '@MR-032'] }, async ({ browser }) => {
  test.setTimeout(240_000);
  await scanPastSessions(browser, 'light', 1280);
});

test('as sessões anteriores e o resumo passam no axe e nas conferências de layout no tema escuro, no celular', { tag: ['@a11y', '@MR-032'] }, async ({ browser }) => {
  test.setTimeout(240_000);
  await scanPastSessions(browser, 'dark', 390);
});

test('as sessões anteriores e o resumo passam no axe e nas conferências de layout no tema claro, no celular de 320', { tag: ['@a11y', '@MR-032'] }, async ({ browser }) => {
  test.setTimeout(240_000);
  await scanPastSessions(browser, 'light', 320);
});

/** The campaign page's "Encerrar sessão" asked in place with a combat open, in setup and then running (#1626): the warning is
 * said before the question. */
async function scanEndSessionWithFight(browser: Browser, colorScheme: 'light' | 'dark', width: number): Promise<void> {
  const phone = width < 768;
  const viewport = { width, height: phone ? 844 : 900 };
  const master = await browser.newContext({ storageState: authStatePath('Mestre Teste'), colorScheme, viewport });
  const player = await browser.newContext({ storageState: authStatePath('Jogador Teste'), colorScheme, viewport });
  const m = await master.newPage();
  const p = await player.newPage();
  let campaignId = '';
  try {
    await m.goto('/');
    await p.goto('/');
    const table = await tableWithPensantus(m, p, `Acessibilidade encerrar ${Date.now()}`);
    campaignId = table.campaignId;
    await startSessionRPC(m, campaignId);
    await startTheatreFightRPC(m, campaignId);
    // The campaign page of a master with a session open keeps the session's stream: not `open`.
    await openLive(m, `/campaigns/${campaignId}`);

    const askToEnd = async (says: string, fight: string) => {
      if (phone) {
        await m.getByRole('button', { name: 'Mais ações da sessão' }).click();
        await m.getByRole('menuitem', { name: 'Encerrar sessão' }).click();
      } else {
        await m.getByRole('button', { name: 'Encerrar sessão' }).click();
      }
      const ask = m.getByRole('group', { name: /Encerrar a sessão \d+\? Ela não reabre depois\./ });
      await expect(ask).toContainText(says);
      await expect(ask.getByRole('button', { name: 'Confirmar encerramento' })).toBeEnabled();
      await expectScreenPasses(m, `Campanha, encerrar a sessão com um combate ${fight} (${colorScheme}, ${width}px)`);
      await ask.getByRole('button', { name: 'Cancelar' }).click();
      await expect(ask).toHaveCount(0);
    };

    await askToEnd('O combate que você está montando acaba com a sessão', 'em montagem');
    // The confirm reads the combat each time it opens: no reload is needed to see it running.
    await beginTheatreFightRPC(m, campaignId);
    await askToEnd('Para dar o XP', 'em andamento');
  } finally {
    if (campaignId) {
      await endOpenSessionRPC(m, campaignId);
    }
    await master.close();
    await player.close();
  }
}

test('a confirmação de encerrar a sessão com um combate, na campanha, passa no axe no tema claro, no celular de 320', { tag: ['@a11y', '@MR-011'] }, async ({ browser }) => {
  test.setTimeout(180_000);
  await scanEndSessionWithFight(browser, 'light', 320);
});

test('a confirmação de encerrar a sessão com um combate, na campanha, passa no axe no tema claro, no desktop', { tag: ['@a11y', '@MR-011'] }, async ({ browser }) => {
  test.setTimeout(180_000);
  await scanEndSessionWithFight(browser, 'light', 1280);
});

test('a confirmação de encerrar a sessão com um combate, na campanha, passa no axe no tema escuro, no celular', { tag: ['@a11y', '@MR-011'] }, async ({ browser }) => {
  test.setTimeout(180_000);
  await scanEndSessionWithFight(browser, 'dark', 390);
});
