import { type Browser, expect, type Locator, type Page } from '@playwright/test';
import { test } from './diagnostics';

import { openRays, tableForRays } from './casting-support';
import { BEFORE, shootTargets, sizeTo, targetsSchemes, targetsShotScale, targetsWidths, whenNew } from './casting-targets-support';
import { getEncounterRPC, setGridRPC, tableForCombat } from './combat-support';
import { addCharacterEffectRPC } from './effects-support';
import { setConditionsRPC } from './favor-support';
import { expectLoaded } from './loaded';
import { endOpenSessionRPC, openSessionPage } from './live-session-support';
import { canvasPng, createMapRPC, createPointRPC, revealMapRPC, setCurrentMapRPC, tableForMaps, uploadImageRPC } from './maps-support';
import { setDiceModeRPC } from './puzzles-support';
import { fireReadiedCase } from './ready-support';
import { waitForEncounterRevision } from './revision-support';
import { tableForScenes } from './scene-support';
import { createCapitaoRPC } from './stage-support';
import { viewportOf } from './sunlight-support';
import { callRPC, gotoCampaignTab, newSignedInContext } from './support';

// The screens of the typed dice, the leave questions and the phone's map card, before and after (#1643, #947, #938, #1641, #1639,
// #1645). The checks run in a normal run (390 px, light); with `E2E_SHOTS_DIR` set the same run saves each state at 390, 768 and
// 1280, light and dark, as `<issue>-<screen>-<antes|depois>-<width>-<claro|escuro>.png`. With `E2E_BEFORE=1` the same roads run on
// the stack from before the change: what it adds is neither asserted nor waited for, and the shot is what that stack shows.

type Scheme = 'light' | 'dark';

/** The state at `width` in `scheme`, scrolled to the first of `ats` that is there. */
async function shot(page: Page, issue: number, screen: string, width: number, scheme: Scheme, ...ats: Locator[]): Promise<void> {
  await shootTargets(page, issue, `${screen}-${BEFORE ? 'antes' : 'depois'}`, width, scheme, ...ats);
}

/** The master's and the player's pages at `width`, both on the app. */
async function twoPages(browser: Browser, width: number, scheme: Scheme) {
  const options = { colorScheme: scheme, viewport: viewportOf(width), ...targetsShotScale };
  const master = await newSignedInContext(browser, 'Mestre Teste', options);
  const player = await newSignedInContext(browser, 'Jogador Teste', options);
  const m = await master.newPage();
  const p = await player.newPage();
  await Promise.all([m.goto('/'), p.goto('/')]);
  const close = async (campaignId = ''): Promise<void> => {
    if (campaignId) {
      await endOpenSessionRPC(m, campaignId);
    }
    await master.close();
    await player.close();
  };
  return { m, p, close };
}

/** #1643: an asked check with Orientação at a table of physical dice, on the player's sheet and in the master's group check. */
async function askedCheck(browser: Browser, width: number, scheme: Scheme): Promise<void> {
  const { m, p, close } = await twoPages(browser, width, scheme);
  let campaignId = '';
  try {
    const table = await tableForCombat(m, p, `Telas do teste pedido ${Date.now()}`);
    campaignId = table.campaignId;
    await setDiceModeRPC(m, campaignId, 'DICE_MODE_PHYSICAL');
    await addCharacterEffectRPC(m, campaignId, 'spell:guidance', [table.characterId]);
    await openSessionPage(m, campaignId);
    await openSessionPage(p, campaignId);
    const ask = async (): Promise<void> => {
      await m.getByRole('button', { name: 'Pedir teste em grupo' }).click();
      await m.getByTestId('group-ask').getByRole('button', { name: 'Pedir o teste' }).click();
    };

    await ask();
    const sheet = p.getByRole('dialog');
    await sheet.getByLabel(/Role 1d20/).fill('11');
    await sheet.getByRole('button', { name: /^Confirmar/ }).click();
    await whenNew(async () => {
      await sheet.getByLabel('Resultado do d4 (Outra fonte)').fill('3');
      await sheet.getByRole('button', { name: /^Confirmar/ }).click();
      await expect(sheet).toContainText('Orientação +1d4: 3');
    });
    await expect(sheet.getByTestId('group-wait')).toBeVisible();
    await shot(p, 1643, 'teste-pedido', width, scheme, sheet.getByText(/Orientação/), sheet.getByTestId('group-wait'));
    await sheet.getByRole('button', { name: 'Fechar a folha' }).click();

    const open = m.getByTestId('group-open');
    await open.getByRole('button', { name: 'Encerrar o teste' }).click();
    await expect(open).toBeHidden();
    // The roll of the change spends the Orientação, so it is given again; the stack before it never spent it.
    await whenNew(() => addCharacterEffectRPC(m, campaignId, 'spell:guidance', [table.characterId]));
    await ask();
    const roll = open.getByRole('button', { name: 'Rolar por Pensantus' });
    await roll.click();
    await open.getByLabel(/Role 1d20/).fill('9');
    await open.getByRole('button', { name: /^Confirmar/ }).click();
    await whenNew(async () => {
      await open.getByLabel('Resultado do d4 (Outra fonte)').fill('2');
      await open.getByRole('button', { name: /^Confirmar/ }).click();
      await expect(open).toContainText('Orientação +1d4: 2');
    });
    await expect(roll).toHaveCount(0);
    await shot(m, 1643, 'mestre-grupo', width, scheme, open.getByText(/Orientação/), open);
  } finally {
    await close(campaignId);
  }
}

/** The player's turn, read again from the server, with Raio Ardente shared out among the Goblins. */
async function raysSheet(p: Page, campaignId: string): Promise<Locator> {
  await openSessionPage(p, campaignId);
  await expect(p.getByRole('heading', { name: 'Sua vez, Pensantus' })).toBeVisible();
  return openRays(p);
}

/** #947: the d20 of each ray of Raio Ardente, a pair for each with advantage, and the rays resolved. */
async function scorchingRay(browser: Browser, width: number, scheme: Scheme): Promise<void> {
  const { m, p, close } = await twoPages(browser, width, scheme);
  let campaignId = '';
  try {
    ({ campaignId } = await tableForRays(m, p, `Telas dos raios ${Date.now()}`));
    const list = (sheet: Locator) => sheet.getByRole('list', { name: 'O d20 de cada raio' });
    const single = (sheet: Locator) => sheet.getByLabel(/Role 1d20 para Raio Ardente/);

    let sheet = await raysSheet(p, campaignId);
    await whenNew(async () => {
      await expect(list(sheet).getByRole('listitem')).toHaveCount(3);
    });
    await expect(list(sheet).or(single(sheet))).toBeVisible();
    await shot(p, 947, 'raio-d20', width, scheme, list(sheet), single(sheet));

    // An invisible caster attacks with advantage: two d20 a ray.
    const encounter = await getEncounterRPC(m, campaignId);
    await setConditionsRPC(m, campaignId, encounter, 'Pensantus', ['condition:invisible']);
    sheet = await raysSheet(p, campaignId);
    await whenNew(async () => {
      await expect(list(sheet).getByRole('textbox')).toHaveCount(6);
    });
    // Before the change a ray with advantage asks for one d20 too.
    await expect(list(sheet).or(single(sheet))).toBeVisible();
    await shot(p, 947, 'raio-par', width, scheme, list(sheet), single(sheet));

    await waitForEncounterRevision(p, await setConditionsRPC(m, campaignId, encounter, 'Pensantus', []));
    sheet = await raysSheet(p, campaignId);
    // On a phone the sheet keeps the name it opened with, so the result is found by its heading.
    const done = p.getByRole('dialog').filter({ has: p.getByRole('heading', { name: 'Você conjurou Raio Ardente' }) });
    if (BEFORE) {
      await single(sheet).fill('20');
    } else {
      await sheet.getByLabel('d20 do raio 1, Goblin 1').fill('20');
      await sheet.getByLabel('d20 do raio 2, Goblin 1').fill('20');
      await sheet.getByLabel('d20 do raio 3, Goblin 2').fill('1');
    }
    const confirm = sheet.getByRole('button', { name: /^Confirmar/ });
    await whenNew(async () => {
      await confirm.click();
      await expect(done.getByRole('region', { name: 'Goblin 2', exact: true }).locator('.pill')).toContainText('Errou');
    });
    // Before the change the one d20 of several rays never turns the button on: that is where the cast ends.
    if (BEFORE) await expect(confirm).toHaveAttribute('aria-disabled', 'true');
    await shot(p, 947, 'raio-resultado', width, scheme, done.locator('app-cast-result'), confirm);
  } finally {
    await close(campaignId);
  }
}

/** A table of physical dice where Pensantus holds a dagger for the Capitão and the master has fired it. */
async function heldDagger(browser: Browser, width: number, scheme: Scheme) {
  const pages = await twoPages(browser, width, scheme);
  const { campaignId } = await fireReadiedCase(pages.m, pages.p, 'Telas da ação preparada', { held: { kind: 'attack' }, target: 'Capitão Goblin', physical: true });
  return { ...pages, campaignId, close: () => pages.close(campaignId) };
}

/** Before the change one press sends the use: waits until the button is gone or the server's refusal is on the screen. */
async function pressAndSettle(page: Page, button: Locator): Promise<void> {
  const answered = page.waitForResponse((r) => r.url().endsWith('/AnswerReaction'));
  await button.click();
  await answered;
  await expect.poll(async () => (await button.count()) === 0 || (await page.getByRole('alert').count()) > 0).toBe(true);
}

/** #938: the player's window of the held dagger: the target, the d20, the wait for other reactions, the damage and the end. */
async function playerWindow(browser: Browser, width: number, scheme: Scheme): Promise<void> {
  const { p, campaignId, close } = await heldDagger(browser, width, scheme);
  try {
    const prompt = p.getByRole('alertdialog', { name: 'Ação preparada: atacar com Adaga' });
    const attack = prompt.getByRole('button', { name: 'Atacar o Capitão Goblin' });
    const field = prompt.getByLabel(/Role 1d20 para Adaga/);
    await expect(attack).not.toHaveAttribute('aria-disabled', 'true');
    await shot(p, 938, 'alvo', width, scheme, prompt);
    await whenNew(async () => {
      await attack.click();
      await expect(field).toBeVisible();
      await field.fill('20');
      await shot(p, 938, 'd20', width, scheme, field);
    });

    // The wait for other reactions: the server's answer is stood in for, so nothing is written.
    const encounter = await getEncounterRPC(p, campaignId);
    const answer = '**/meurpg.play.v1.CombatService/AnswerReaction';
    await p.route(answer, (route) => route.fulfill({ contentType: 'application/json', body: JSON.stringify({ encounter, result: { used: false } }) }));
    await (BEFORE ? attack : prompt.getByRole('button', { name: 'Confirmar 20' })).click();
    const wait = prompt.getByText('A sua jogada espera as reações de outros.');
    await expect(wait).toBeVisible();
    await shot(p, 938, 'espera', width, scheme, wait);
    await p.unroute(answer);

    await openSessionPage(p, campaignId);
    await expect(attack).not.toHaveAttribute('aria-disabled', 'true');
    if (BEFORE) {
      // No roll step and no damage step there: what the press leads to is the picture of the three.
      await pressAndSettle(p, attack);
      for (const screen of ['d20', 'dano', 'depois']) {
        await shot(p, 938, screen, width, scheme, prompt);
      }
      return;
    }
    await attack.click();
    await field.fill('20');
    await prompt.getByRole('button', { name: 'Confirmar 20' }).click();
    await expect(prompt.locator('app-attack-result .pill')).toHaveText(/Crítico\s*$/);
    const damage = prompt.getByLabel(/para o dano/);
    await damage.fill('5');
    await shot(p, 938, 'dano', width, scheme, damage);
    await prompt.getByRole('button', { name: /^Confirmar \d+$/ }).click();
    const back = prompt.getByRole('button', { name: 'Voltar à sessão' });
    await expect(back).toBeVisible();
    await shot(p, 938, 'depois', width, scheme, prompt.locator('app-attack-result'));
  } finally {
    await close();
  }
}

/** #938, the master's side: his queue row, then the d20 and the damage typed for the player inside it. */
async function masterStep(browser: Browser, width: number, scheme: Scheme): Promise<void> {
  const { m, close } = await heldDagger(browser, width, scheme);
  try {
    const queue = m.locator('app-reaction-queue[part="rest"]');
    const use = queue.getByRole('button', { name: 'Atacar por Pensantus' });
    await expect(use).not.toHaveClass(/btn--off/);
    await shot(m, 938, 'mestre-alvo', width, scheme, queue);
    if (BEFORE) {
      await pressAndSettle(m, use);
      for (const screen of ['mestre-d20', 'mestre-dano', 'mestre-depois']) {
        await shot(m, 938, screen, width, scheme, queue);
      }
      return;
    }
    await use.click();
    const step = queue.getByTestId('master-step');
    const type = step.getByRole('button', { name: 'Digitar por Pensantus' });
    await type.click();
    const field = step.getByLabel(/Role 1d20 para Adaga/);
    await field.fill('20');
    await shot(m, 938, 'mestre-d20', width, scheme, field);
    await step.getByRole('button', { name: 'Confirmar 20' }).click();
    await expect(step.locator('app-attack-result .pill')).toHaveText(/Crítico\s*$/);
    await type.click();
    const damage = step.getByLabel(/para o dano/);
    await damage.fill('5');
    await shot(m, 938, 'mestre-dano', width, scheme, damage);
    await step.getByRole('button', { name: /^Confirmar \d+$/ }).click();
    await expect(step.getByRole('button', { name: 'Fechar' })).toBeVisible();
    // Rolled in the row: the bar's chip says no damage is owed any more.
    await expect(m.getByText(/Falta rolar o dano/)).toHaveCount(0);
    await shot(m, 938, 'mestre-depois', width, scheme, step);
  } finally {
    await close();
  }
}

/** "Voltar para a campanha" with something typed: the question, or, before the change, wherever the link lands. */
async function leaveTyped(page: Page, screen: string, width: number, scheme: Scheme): Promise<void> {
  const from = page.url();
  await page.getByRole('link', { name: 'Voltar para a campanha' }).click();
  const ask = page.getByRole('dialog', { name: 'Sair sem salvar?' });
  await whenNew(async () => {
    await expect(ask).toBeVisible();
  });
  await expect.poll(async () => (await ask.count()) > 0 || page.url() !== from).toBe(true);
  await expectLoaded(page);
  await shot(page, 1641, screen, width, scheme, ask);
  if ((await ask.count()) > 0) {
    await ask.getByRole('button', { name: 'Sair e descartar' }).click();
    await expect(ask).toBeHidden();
  }
}

/** #1641: leaving a sheet's notes, a map point and the campaign document with something typed. A phone has no map editor. */
async function leaving(browser: Browser, scheme: Scheme): Promise<void> {
  const { m, p, close } = await twoPages(browser, targetsWidths[0], scheme);
  try {
    const table = await tableForMaps(m, p, `Telas de sair ${Date.now()}`);
    const campaign = `/campaigns/${table.campaignId}`;
    const captain = await createCapitaoRPC(m, table.campaignId);
    const image = await uploadImageRPC(m, table.campaignId, 'Mapa', await canvasPng(m, 1200, 800, 'Mapa'));
    const mapId = await createMapRPC(m, table.campaignId, 'Vale Seco', image);
    await createPointRPC(m, table.campaignId, mapId, { kind: 'BATTLE', name: 'Fosso escondido', xBp: 4000, yBp: 6000 });
    const editorWidths = targetsWidths.filter((width) => width >= 768);
    for (const width of targetsWidths) {
      await sizeTo(m, width);
      await m.goto(`${campaign}/characters/${captain}`);
      await m.getByRole('textbox', { name: 'Notas' }).fill('Foge quando o bando cai.');
      await leaveTyped(m, 'ficha', width, scheme);

      await gotoCampaignTab(m, table.campaignId, 'Preparação');
      await m.getByRole('link', { name: /^Documento da campanha/ }).click();
      await m.getByRole('button', { name: 'Editar documento' }).click();
      await m.getByRole('textbox', { name: 'Texto' }).fill('A estrada velha do moinho.');
      await leaveTyped(m, 'documento', width, scheme);
    }
    // In a normal run (390 only) the editor is read at a computer's width.
    for (const width of editorWidths.length ? editorWidths : [1280]) {
      await sizeTo(m, width);
      await m.goto(`${campaign}/maps/${mapId}`);
      await m.getByRole('button', { name: /^Fosso escondido, Batalha/ }).click();
      await m.getByRole('textbox', { name: 'Nome', exact: true }).fill('Fosso escondido na trilha');
      await leaveTyped(m, 'mapa', width, scheme);
    }
  } finally {
    await close();
  }
}

/** #1639: "Salvar grade" on a painted map; before the change it saves at once and lands on the map. */
async function gridQuestion(browser: Browser, scheme: Scheme): Promise<void> {
  const { m, p, close } = await twoPages(browser, targetsWidths[0], scheme);
  try {
    const { campaignId } = await tableForMaps(m, p, `Telas da grade ${Date.now()}`);
    const image = await uploadImageRPC(m, campaignId, 'Mapa', await canvasPng(m, 1200, 800, 'Mapa'));
    const mapId = await createMapRPC(m, campaignId, 'Vale Seco', image);
    for (const width of targetsWidths) {
      await setGridRPC(m, campaignId, mapId, 20);
      const painted = await callRPC(m, 'meurpg.maps.v1.MapService/PaintMapCells', { campaignId, mapId, layer: 'MAP_LAYER_WALL', value: 1, squares: [{ col: 2, row: 2 }] });
      expect(painted.ok(), await painted.text()).toBeTruthy();
      await sizeTo(m, width);
      await m.goto(`/campaigns/${campaignId}/maps/${mapId}/grid`);
      await m.getByLabel('Quadrados de 1,5 m na largura').fill('21');
      await m.getByRole('button', { name: 'Salvar grade' }).click();
      const question = m.getByRole('heading', { name: 'Mudar a grade?' });
      await whenNew(async () => {
        await expect(question).toBeFocused();
      });
      if (BEFORE) {
        await expect(m).not.toHaveURL(/\/grid$/);
        await expectLoaded(m);
      }
      await shot(m, 1639, 'grade', width, scheme, question);
    }
  } finally {
    await close();
  }
}

/** #1645: the player's map card with no scene open: with the switch on, off, and on a map where they have no piece. */
async function phoneCard(browser: Browser, scheme: Scheme): Promise<void> {
  const { m, p, close } = await twoPages(browser, targetsWidths[0], scheme);
  let campaignId = '';
  try {
    const table = await tableForScenes(m, p, `Telas do cartão do mapa ${Date.now()}`, false);
    campaignId = table.campaignId;
    await setGridRPC(m, campaignId, table.mapId, 24);
    const fog = await callRPC(m, 'meurpg.maps.v1.MapService/SetMapFog', { campaignId, mapId: table.mapId, fogEnabled: true, baseLight: 'LIGHT_LEVEL_BRIGHT' });
    expect(fog.ok(), await fog.text()).toBeTruthy();
    const image = await uploadImageRPC(m, campaignId, 'Vau', await canvasPng(m, 1200, 800, 'Vau'));
    const emptyId = await createMapRPC(m, campaignId, 'Vau sem peças', image);
    await revealMapRPC(m, campaignId, emptyId);
    const move = p.getByRole('button', { name: 'Mover Pensantus', exact: true });
    const card = p.getByRole('region', { name: /^Mapa ·/ });
    const title = p.locator('#session-map-heading');
    // The card is the phone's; a wider screen has the panel of the map, under the same heading.
    const state = async (screen: string, mapId: string, enabled: boolean, mapName: string, width: number): Promise<void> => {
      await setCurrentMapRPC(m, campaignId, mapId);
      const res = await callRPC(m, 'meurpg.maps.v1.MapService/SetMapPlayersMove', { campaignId, mapId, enabled });
      expect(res.ok(), await res.text()).toBeTruthy();
      await openSessionPage(p, campaignId);
      await expect(title).toContainText(mapName);
      await whenNew(async () => {
        await expect(move).toHaveCount(screen === '1645-mover' ? 1 : 0);
        if (screen === '1645-desligado') {
          await expect(p.getByText('O mestre move os tokens agora.')).toBeVisible();
        }
      });
      await expectLoaded(p);
      await shot(p, 1645, screen.slice('1645-'.length), width, scheme, card, title);
    };
    for (const width of targetsWidths) {
      await sizeTo(p, width);
      await state('1645-mover', table.mapId, true, 'Estrada do Vale', width);
      await state('1645-desligado', table.mapId, false, 'Estrada do Vale', width);
      await state('1645-sem-peca', emptyId, true, 'Vau sem peças', width);
    }
  } finally {
    await close(campaignId);
  }
}

/** A road that starts a table of its own at each width. */
async function atEachWidth(road: (width: number) => Promise<void>): Promise<void> {
  for (const width of targetsWidths) {
    await road(width);
  }
}

const screens: readonly [string, string, (browser: Browser, scheme: Scheme) => Promise<void>][] = [
  ['o teste pedido com a Orientação, do jogador e do mestre', '@RN-18', (b, s) => atEachWidth((w) => askedCheck(b, w, s))],
  ['os d20 do Raio Ardente', '@RN-18', (b, s) => atEachWidth((w) => scorchingRay(b, w, s))],
  ['a janela da ação preparada do jogador', '@RN-31', (b, s) => atEachWidth((w) => playerWindow(b, w, s))],
  ['o passo do mestre na ação preparada', '@RN-31', (b, s) => atEachWidth((w) => masterStep(b, w, s))],
  ['a pergunta antes de sair com algo digitado', '@MR-008', leaving],
  ['a pergunta antes de mudar a grade pintada', '@RN-25', gridQuestion],
  ['o cartão do mapa do jogador no celular', '@MR-012', phoneCard],
];

for (const scheme of targetsSchemes) {
  const theme = scheme === 'light' ? 'claro' : 'escuro';
  for (const [name, tag, road] of screens) {
    test(`as telas: ${name}, no tema ${theme}`, { tag: [tag] }, async ({ browser }) => {
      test.setTimeout(420_000);
      await road(browser, scheme);
    });
  }
}
