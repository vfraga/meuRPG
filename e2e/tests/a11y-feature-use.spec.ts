import { expect, type Browser, type Locator, type Page } from '@playwright/test';
import { test } from './diagnostics';
import { expectLoaded } from './loaded';
import { endOpenSessionRPC, openSessionPage, showMasterTab, startSessionRPC, tableWithPensantus } from './live-session-support';
import { placeTokenRPC } from './maps-support';
import { attackCombatSquares, beginAttackCombatRPC, combatRPC, getEncounterRPC, pensantusCasting, tableForCombat } from './combat-support';
import { authStatePath, callRPC, newSignedInContext, openActionTab, openCombatLog, openSpentGroup, viaTargetList } from './support';
import { FAVOR_WIDTHS, favorBox, favorCheck, favorShotScale, favorViewport, holdersRPC, setConditionsRPC, shootFavor, tickFavor, grantFavorRPC } from './favor-support';
import { sq20, thirdPlayer, type TrapTable } from './trap-support';
import { brisa } from './combat-support';
import { beginCrowdedCombatRPC, boxIn, callFeatBody, chamadosFeatBody, elementFeatBody, endSessionOf, haloFeatBody, haloSquares, markFeatBody, volleyFeatBody } from './feature-use-support';
import { featShotScale, featViewport, shootFeat } from './feat-options-support';
import { createEntryRPC, giveFeatRPC } from './content-support';
import { effectRow, effectsTable, openPanel, setExhaustionRPC } from './effects-support';
import { openOrderRow, openTurn } from './combat-layout';
import { waitForEncounterRevision } from './revision-support';
import { expectScreenPasses, sizeOf } from './a11y-support';

/**
 * "Efeitos que duram" no lado do mestre (W7-E, RN-22): o painel "Efeitos em jogo" com o relógio dos turnos, a pergunta de
 * encerrar uma concentração, "Adicionar um efeito", "Mudar a duração", o cartão do que os jogadores veem, a exaustão (e a
 * pergunta do nível 6), e, fora do combate, o painel dos personagens com "Passar o tempo" e o descanso longo com "Sem comida
 * ou bebida".
 */
async function scanEffectsScreens(browser: Browser, colorScheme: 'light' | 'dark', width: number): Promise<void> {
  const where = `(${colorScheme}, ${width}px)`;
  const t = await effectsTable(browser, 'Acessibilidade Efeitos', width, colorScheme);
  const { m } = t;
  const dialog = (name: string | RegExp) => m.getByRole('dialog', { name });
  try {
    const panel = await openPanel(t);
    await expectScreenPasses(m, `Efeitos em jogo, o painel e o relógio ${where}`);

    const bless = effectRow(panel, 'Bênção');
    await bless.getByRole('button', { name: /^Encerrar Bênção/ }).click();
    const ask = panel.getByRole('alertdialog', { name: /Encerrar Bênção de Pensantus\?/ });
    await expect(ask.getByRole('button', { name: 'Cancelar' })).toBeFocused();
    await expectScreenPasses(m, `Efeitos em jogo, encerrar uma concentração ${where}`);
    await ask.getByRole('button', { name: 'Cancelar' }).click();

    await panel.getByRole('button', { name: 'Adicionar efeito' }).click();
    await expect(dialog('Adicionar um efeito')).toBeVisible();
    await expectScreenPasses(m, `Adicionar um efeito ${where}`);
    await dialog('Adicionar um efeito').getByRole('button', { name: 'Cancelar' }).click();

    await bless.getByRole('button', { name: /^Mudar a duração de Bênção/ }).click();
    await expect(dialog(/^Mudar a duração de Bênção em (Pensantus, Goblin 1|Goblin 1, Pensantus)$/)).toBeVisible();
    await expectScreenPasses(m, `Mudar a duração ${where}`);
    await dialog(/^Mudar a duração de Bênção em (Pensantus, Goblin 1|Goblin 1, Pensantus)$/).getByRole('button', { name: 'Cancelar' }).click();

    await effectRow(panel, 'Derrubado').getByRole('button', { name: /Jogadores veem/ }).click();
    await expect(dialog('O que os jogadores veem de Derrubado em Goblin 2')).toBeVisible();
    await expectScreenPasses(m, `O que os jogadores veem de um efeito ${where}`);
    await dialog('O que os jogadores veem de Derrubado em Goblin 2').getByRole('switch', { name: 'Os jogadores veem este efeito' }).click();
    await expectScreenPasses(m, `O que os jogadores veem de um efeito, desligado ${where}`);
    await dialog('O que os jogadores veem de Derrubado em Goblin 2').getByRole('button', { name: 'Cancelar' }).click();

    await panel.getByRole('button', { name: 'Exaustão' }).click();
    const exhaustion = dialog(/^Exaustão/);
    await expect(exhaustion.getByRole('radio')).toHaveCount(7);
    await expectScreenPasses(m, `Exaustão, os níveis ${where}`);
    await exhaustion.getByRole('radio', { name: /^Nível 6/ }).check();
    await exhaustion.getByRole('button', { name: 'Salvar' }).click();
    await expect(exhaustion.getByRole('button', { name: 'Cancelar' })).toBeFocused();
    await expectScreenPasses(m, `Exaustão, a pergunta do nível 6 ${where}`);
    await exhaustion.getByRole('button', { name: 'Cancelar' }).click();
    await exhaustion.getByRole('button', { name: 'Cancelar' }).click();
  } finally {
    await t.done();
  }
}

async function scanEffectsOutsideScreens(browser: Browser, colorScheme: 'light' | 'dark', width: number): Promise<void> {
  const viewport = sizeOf(width);
  const master = await browser.newContext({ storageState: authStatePath('Mestre Teste'), colorScheme, viewport, ...featShotScale });
  const player = await browser.newContext({ storageState: authStatePath('Jogador Teste'), colorScheme, viewport: sizeOf(390) });
  const m = await master.newPage();
  const p = await player.newPage();
  const where = `(${colorScheme}, ${width}px)`;
  let campaignId = '';
  try {
    await m.goto('/');
    await p.goto('/');
    const table = await tableWithPensantus(m, p, `Acessibilidade Efeitos fora ${Date.now()}`);
    campaignId = table.campaignId;
    await startSessionRPC(m, campaignId);
    await setExhaustionRPC(m, campaignId, table.characterId, 2, 0);
    await openSessionPage(m, campaignId, 'grupo');
    const panel = m.getByRole('region', { name: 'Efeitos em jogo' });
    await expect(panel.getByText('Nenhum efeito nos personagens agora.')).toBeVisible();
    await expectScreenPasses(m, `Efeitos fora do combate, o painel e "Passar o tempo" ${where}`);
    const time = m.getByRole('group', { name: 'Passar o tempo' });
    // Each button keeps its words on one line, inside it.
    for (const preset of await time.getByRole('button').all()) {
      const text = await preset.evaluate((el) => {
        const range = document.createRange();
        range.selectNodeContents(el.querySelector('.mdc-button__label') ?? el);
        const rects = [...range.getClientRects()].filter((r) => r.width > 0);
        const frame = el.getBoundingClientRect();
        return {
          lines: new Set(rects.map((r) => Math.round(r.top))).size,
          inside: rects.every((r) => r.top >= frame.top - 1 && r.bottom <= frame.bottom + 1 && r.left >= frame.left - 1 && r.right <= frame.right + 1),
        };
      });
      expect(text, `${await preset.innerText()} on one line, inside its button`).toEqual({ lines: 1, inside: true });
    }
    await time.getByRole('button', { name: 'Outro tempo' }).click();
    await expectScreenPasses(m, `Passar o tempo, "Outro tempo" ${where}`);
    await time.getByRole('button', { name: '10 min, passar 10 minutos' }).click();
    await expect(panel).toContainText('Passou 10 minutos.');
    await expectScreenPasses(m, `Passar o tempo, o resultado ${where}`);

    const rest = m.getByRole('region', { name: 'Descanso' });
    await rest.getByRole('button', { name: 'Descanso longo' }).click();
    await expect(rest.getByRole('switch', { name: 'Sem comida ou bebida' })).toBeVisible();
    await expectScreenPasses(m, `Descanso longo, "Sem comida ou bebida" ${where}`);
    await rest.getByRole('switch', { name: 'Sem comida ou bebida' }).click();
    await expectScreenPasses(m, `Descanso longo, sem comida ou bebida ligado ${where}`);
    await rest.getByRole('button', { name: 'Cancelar' }).click();

    await panel.getByRole('button', { name: 'Exaustão' }).click();
    await expect(m.getByRole('dialog', { name: /^Exaustão/ })).toBeVisible();
    await expectScreenPasses(m, `Exaustão fora do combate ${where}`);
  } finally {
    if (campaignId) {
      await endOpenSessionRPC(m, campaignId);
    }
    await master.close();
    await player.close();
  }
}

for (const [scheme, width, words] of [
  ['light', 1280, 'no tema claro, no desktop'],
  ['dark', 390, 'no tema escuro, no celular'],
  ['light', 390, 'no tema claro, no celular'],
  ['dark', 1280, 'no tema escuro, no desktop'],
] as const) {
  test(`os efeitos que duram do mestre, no combate, passam no axe e nas conferências de layout ${words}`, { tag: ['@a11y', '@W7-E', '@RN-22'] }, async ({ browser }) => {
    test.setTimeout(300_000);
    await scanEffectsScreens(browser, scheme, width);
  });

  test(`os efeitos do mestre fora do combate, "Passar o tempo" e o descanso longo passam no axe e nas conferências de layout ${words}`, { tag: ['@a11y', '@W7-E', '@RN-22'] }, async ({ browser }) => {
    test.setTimeout(300_000);
    await scanEffectsOutsideScreens(browser, scheme, width);
  });
}

/** The effects that last on the player's screens (W7-E, RN-22): "Seus efeitos" and the exhaustion card on the live sheet,
 * the attack sheet with the d4 of Bênção typed from a physical die, the turn of a paralysed character and the saving
 * throw of the end of the turn with its three answers, its typed fields and its result. The table and the effects come
 * through the API, so every run draws the same screens. */
async function scanEffectsPlayerScreens(browser: Browser, colorScheme: 'light' | 'dark', width: number): Promise<void> {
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
    const table = await tableForCombat(m, p, `Acessibilidade efeitos ${Date.now()}`, true, true, { sheet: pensantusCasting });
    campaignId = table.campaignId;
    const enc = await beginAttackCombatRPC(m, table, { Pensantus: 20, 'Capitão Goblin': 15, 'Goblin 1': 5, 'Goblin 2': 4 });
    const me = enc.combatants.find((c) => c.label === 'Pensantus')!.id;
    const captain = enc.combatants.find((c) => c.label === 'Capitão Goblin')!.id;
    const add = async (catalogKey: string, casterId?: string) => {
      const res = await callRPC(m, 'meurpg.play.v1.LastingEffectService/AddLastingEffect', {
        campaignId,
        encounterId: enc.id,
        idempotencyKey: crypto.randomUUID(),
        targetIds: [me],
        catalogKey,
        ...(casterId ? { casterId } : {}),
        duration: { kind: 'EFFECT_DURATION_KIND_ROUNDS', rounds: 10 },
        playerVisible: true,
        audience: 'EFFECT_AUDIENCE_ALL',
      });
      expect(res.ok(), await res.text()).toBeTruthy();
    };

    // The live sheet: the card of an effect and the exhaustion card.
    await add('spell:bless');
    const exhaustion = await callRPC(m, 'meurpg.play.v1.LastingEffectService/SetExhaustion', {
      campaignId,
      idempotencyKey: crypto.randomUUID(),
      characterId: table.characterId,
      level: 4,
      expectedLevel: 0,
    });
    expect(exhaustion.ok(), await exhaustion.text()).toBeTruthy();
    await openSessionPage(p, campaignId);
    await expect(p.getByRole('heading', { name: 'Seus efeitos' })).toBeVisible();
    await expect(p.getByRole('group', { name: 'Nível 4' })).toBeVisible();
    await expectScreenPasses(p, `Seus efeitos e a exaustão na ficha ${where}`);

    // The attack sheet with the d4 of Bênção beside the d20.
    await p.getByRole('button', { name: 'Atacar com Raio de Fogo' }).click();
    // The sheet's name changes while the result is typed, and the exhaustion of level 4 makes the attack take two d20.
    const attack = p.getByRole('dialog');
    await viaTargetList(p, attack);
    await attack.locator('label', { hasText: 'Capitão Goblin' }).click();
    await attack.getByRole('button', { name: 'Digitar o resultado' }).click();
    await expect(attack.getByLabel('Resultado do d4 (Bênção)')).toBeVisible();
    await expectScreenPasses(p, `Atacar com Bênção, o d4 dos dados físicos ${where}`);
    await attack.getByLabel('Resultado do d4 (Bênção)').fill('3');
    // Two low dice: the attack misses, so no damage waits and the turn can end below.
    await attack.getByLabel('Primeiro d20').fill('2');
    await attack.getByLabel('Segundo d20').fill('5');
    await attack.getByRole('button', { name: /^Confirmar/ }).click();
    await expect(attack).toContainText('+ Bênção 1d4 (3)');
    await expectScreenPasses(p, `Atacar com Bênção, o resultado com o d4 ${where}`);
    await p.keyboard.press('Escape');
    await expect(attack).toBeHidden();

    // The turn of a paralysed character, and the saving throw of the end of the turn.
    await add('spell:hold-person', captain);
    await expect(p.getByTestId('effect-note')).toBeVisible();
    await expectScreenPasses(p, `O turno de quem está paralisado ${where}`);
    await p.getByRole('button', { name: 'Encerrar turno' }).click();
    // The dialog of a desktop is named by its title, the bottom sheet of a phone by its label.
    const save = p.getByRole('dialog', { name: /^(Teste de resistência do fim do turno|Fim do seu turno)$/ });
    await expect(save.getByRole('button', { name: 'Rolar no app' })).toBeVisible();
    await expectScreenPasses(p, `Fim do seu turno, as três respostas ${where}`);
    await save.getByRole('button', { name: 'Digitar o resultado' }).click();
    // The exhaustion of level 4 gives disadvantage on the save, and Pensantus (a Rock Gnome: Gnome Cunning, a Wisdom
    // save against a spell) has advantage: they cancel (SRD 5.1), so one d20, and Bênção adds its d4.
    await expect(save.getByLabel(/Resultado do d20/)).toBeVisible();
    await expectScreenPasses(p, `Fim do seu turno, digitando o d20 ${where}`);
    await save.getByLabel('Resultado do d4 (Bênção)').fill('2');
    await save.getByLabel(/Resultado do d20/).fill('20');
    await save.getByRole('button', { name: /Confirmar/ }).click();
    await expect(save).toContainText('Passou');
    await expectScreenPasses(p, `Fim do seu turno, o resultado ${where}`);
  } finally {
    if (campaignId) {
      await endOpenSessionRPC(m, campaignId);
    }
    await master.close();
    await player.close();
  }
}

test('os efeitos que duram, na tela do jogador, passam no axe e nas conferências de layout no tema claro, no desktop', { tag: ['@a11y', '@W7-E', '@RN-22'] }, async ({ browser }) => {
  test.setTimeout(240_000);
  await scanEffectsPlayerScreens(browser, 'light', 1280);
});

test('os efeitos que duram, na tela do jogador, passam no axe e nas conferências de layout no tema claro, no celular', { tag: ['@a11y', '@W7-E', '@RN-22'] }, async ({ browser }) => {
  test.setTimeout(240_000);
  await scanEffectsPlayerScreens(browser, 'light', 390);
});

test('os efeitos que duram, na tela do jogador, passam no axe e nas conferências de layout no tema escuro, no desktop', { tag: ['@a11y', '@W7-E', '@RN-22'] }, async ({ browser }) => {
  test.setTimeout(240_000);
  await scanEffectsPlayerScreens(browser, 'dark', 1280);
});

test('os efeitos que duram, na tela do jogador, passam no axe e nas conferências de layout no tema escuro, no celular', { tag: ['@a11y', '@W7-E', '@RN-22'] }, async ({ browser }) => {
  test.setTimeout(240_000);
  await scanEffectsPlayerScreens(browser, 'dark', 390);
});

/**
 * The action tabs of the turn: when the list is narrower than 480 px each tab that is not chosen is an icon and a count, 48 px high, with its
 * word in its accessible name and not drawn; the chosen tab keeps its word. From 480 px every tab shows its word.
 */
async function expectCollapsedTabs(page: Page, chosen: string): Promise<void> {
  const list = page.getByRole('tablist', { name: 'Tipos de ação' });
  const room = await boxIn(page, list);
  for (const tab of await list.getByRole('tab').all()) {
    const name = ((await tab.getAttribute('aria-label')) ?? '').replace(/\s*\d+.*$/, '');
    const word = tab.locator('.tl__label');
    const box = await boxIn(page, tab);
    if (name === chosen) {
      await expect(word, `the chosen tab ${name} keeps its word`).toBeVisible();
    } else if (room.width < 480) {
      await expect(word, `${name} is an icon and a count`).toBeHidden();
      expect(box.height, `${name} is 48 px high`).toBeCloseTo(48, 0);
      expect(box.width, `${name} is at least 48 px wide`).toBeGreaterThanOrEqual(47.5);
      expect(box.width, `${name} is no wider than an icon and a count`).toBeLessThan(80);
    } else {
      await expect(word, `${name} shows its word in a room of ${room.width}px`).toBeVisible();
    }
  }
}

/**
 * "Usar característica" (#743): the Habilidades tab with the rows of features that declare a use (the limit, whom it takes), the sheet that asks
 * who (one creature, with the reason of one out of reach, and several with check boxes) and which (the choice), the server's refusal when a target
 * moved after it was chosen, the use that worked, and the master's confirmation when it acts for Pensantus. Saves screenshots when `E2E_SHOTS_DIR`.
 */
async function scanUseFeatureScreens(browser: Browser, colorScheme: 'light' | 'dark', width: number): Promise<void> {
  const viewport = featViewport(width);
  const master = await browser.newContext({ storageState: authStatePath('Mestre Teste'), colorScheme, viewport, ...featShotScale });
  const player = await browser.newContext({ storageState: authStatePath('Jogador Teste'), colorScheme, viewport, ...featShotScale });
  const m = await master.newPage();
  const p = await player.newPage();
  m.setDefaultTimeout(20_000);
  p.setDefaultTimeout(20_000);
  const where = `(${colorScheme}, ${width}px)`;
  let campaignId = '';
  try {
    await m.goto('/');
    await p.goto('/');
    const table = await tableForCombat(m, p, `Acessibilidade usar ${Date.now()}`, true, true, { sheet: pensantusCasting });
    campaignId = table.campaignId;
    for (const body of [markFeatBody(), volleyFeatBody(), elementFeatBody()]) {
      await giveFeatRPC(m, campaignId, table.characterId, await createEntryRPC(m, campaignId, 'tableFeat', body));
    }
    // Goblin 2 stands far from Pensantus: its card says why it cannot be picked.
    const begun = await beginAttackCombatRPC(m, table, { Pensantus: 20, 'Capitão Goblin': 15, 'Goblin 1': 5, 'Goblin 2': 4 }, { ...attackCombatSquares, 'Goblin 2': [19, 10] });
    const idOf = (label: string): string => begun.combatants.find((c) => c.label === label)!.id;
    const shoot = async (page: Page, screen: string): Promise<void> => shootFeat(page, screen, width, colorScheme);

    // The master acts for Pensantus: the sheet names the character and asks to confirm.
    await openSessionPage(m, campaignId);
    await m.getByRole('button', { name: 'Agir por Pensantus' }).click();
    await expect(m.getByText('Você está agindo por Pensantus')).toBeVisible();
    await openActionTab(m, 'Habilidades');
    await m.getByRole('button', { name: 'Usar Elemento de Teste' }).click();
    const asMaster = m.getByRole('dialog', { name: /Elemento de Teste/ });
    await expect(asMaster.getByText('Em quem: Pensantus')).toBeVisible();
    await expectScreenPasses(m, `Usar característica, o mestre confirma o uso por Pensantus ${where}`);
    await shoot(m, 'usar-mestre');
    await asMaster.getByRole('button', { name: 'Cancelar' }).click();
    await expect(asMaster).toHaveCount(0);

    // The player's turn: the rows.
    await openSessionPage(p, campaignId);
    await expect(p.getByRole('heading', { name: 'Sua vez, Pensantus' })).toBeVisible();
    await openActionTab(p, 'Habilidades');
    const groups = p.getByRole('region', { name: 'O que você pode fazer' });
    await expect(groups.getByRole('button', { name: 'Usar Marca de Teste' })).toBeVisible();
    await expectScreenPasses(p, `Usar característica, as linhas da aba Habilidades ${where}`);
    await shoot(p, 'usar-linhas');

    // The tabs: with four, an inactive tab is its icon and count (48 px high, its word in its name) when the room is under 480 px (a phone, the 368 px rail).
    await expectCollapsedTabs(p, 'Habilidades');
    await shoot(p, 'usar-abas');

    // Several creatures: check boxes and the count.
    await groups.getByRole('button', { name: 'Usar Rajada de Teste' }).click();
    const volley = p.getByRole('dialog', { name: /Rajada de Teste/ });
    await expect(volley.getByText(/de\s1\sa\s3\sinimigos/).first()).toBeVisible();
    await volley.locator('label', { hasText: 'Goblin 1' }).click();
    await volley.locator('label', { hasText: 'Capitão Goblin' }).click();
    await expect(volley.getByText(/2\sde\s3\sescolhidos/)).toBeVisible();
    await expectScreenPasses(p, `Usar característica, vários alvos ${where}`);
    await shoot(p, 'usar-varios');
    await volley.getByRole('button', { name: 'Cancelar' }).click();

    // A choice: the buttons say which, and the use goes with the one picked.
    await groups.getByRole('button', { name: 'Usar Elemento de Teste' }).click();
    const element = p.getByRole('dialog', { name: /Elemento de Teste/ });
    await expect(element.getByRole('button', { name: 'Fogo', exact: true })).toHaveAttribute('aria-pressed', 'false');
    await expectScreenPasses(p, `Usar característica, a escolha de uma opção ${where}`);
    await shoot(p, 'usar-opcao');
    await element.getByRole('button', { name: 'Fogo', exact: true }).click();
    await expect(element.getByRole('button', { name: 'Fogo', exact: true })).toHaveAttribute('aria-pressed', 'true');
    await expect(element.getByRole('button', { name: 'Usar: Fogo' })).toBeEnabled();
    await expectScreenPasses(p, `Usar característica, uma opção escolhida ${where}`);
    await element.getByRole('button', { name: 'Cancelar' }).click();

    // One creature: Goblin 2 is out of reach, the other two can be picked.
    await groups.getByRole('button', { name: 'Usar Marca de Teste' }).click();
    const mark = p.getByRole('dialog', { name: /Marca de Teste/ });
    await expect(mark.locator('label', { hasText: 'Capitão Goblin' })).toBeVisible();
    await expectScreenPasses(p, `Usar característica, em quem, com um alvo fora do alcance ${where}`);
    await shoot(p, 'usar-alvo');
    await mark.locator('label', { hasText: 'Capitão Goblin' }).click();
    await expect(mark.getByRole('button', { name: 'Usar no Capitão Goblin' })).toBeEnabled();
    await expectScreenPasses(p, `Usar característica, um alvo escolhido ${where}`);

    // The captain left after it was picked: the server refuses and the sheet says who, keeping the choice.
    await combatRPC(m, 'MoveCombatant', { campaignId, encounterId: begun.id, combatantId: idOf('Capitão Goblin'), col: 19, row: 1 });
    await mark.getByRole('button', { name: 'Usar no Capitão Goblin' }).click();
    await expect(mark.getByText('saiu do alcance')).toBeVisible();
    await expectScreenPasses(p, `Usar característica, a recusa do servidor ${where}`);
    await shoot(p, 'usar-recusa');
    await mark.locator('label', { hasText: 'Goblin 1' }).click();
    await mark.getByRole('button', { name: 'Usar no Goblin 1' }).click();
    await expect(mark).toHaveCount(0);
    await expect(groups.getByText(/Uso de Marca de Teste/)).toBeVisible();
    await expectScreenPasses(p, `Usar característica, o uso feito ${where}`);
    await shoot(p, 'usar-feito');
  } finally {
    if (campaignId) {
      await endOpenSessionRPC(m, campaignId);
    }
    await master.close();
    await player.close();
  }
}

for (const [colorScheme, theme] of [['light', 'claro'], ['dark', 'escuro']] as const) {
  for (const width of [390, 768, 1280]) {
    test(`usar característica passa no axe e nas conferências de layout no tema ${theme}, em ${width}`, { tag: ['@a11y', '@MR-014'] }, async ({ browser }) => {
      test.setTimeout(300_000);
      await scanUseFeatureScreens(browser, colorScheme, width);
    });
  }
}

/**
 * A use with many targets (boards 743-03 and 743-07): eight enemies and Pensantus make nine cards, the list scrolls inside the sheet and the
 * sheet's head and foot stay in view: "Usar" is drawn inside the viewport without scrolling the sheet, before and after the list is scrolled.
 */
async function scanCrowdedTargets(browser: Browser, colorScheme: 'light' | 'dark', width: number): Promise<void> {
  const viewport = featViewport(width);
  const master = await browser.newContext({ storageState: authStatePath('Mestre Teste'), colorScheme, viewport, ...featShotScale });
  const player = await browser.newContext({ storageState: authStatePath('Jogador Teste'), colorScheme, viewport, ...featShotScale });
  const m = await master.newPage();
  const p = await player.newPage();
  m.setDefaultTimeout(20_000);
  p.setDefaultTimeout(20_000);
  const where = `(${colorScheme}, ${width}px)`;
  let campaignId = '';
  try {
    await m.goto('/');
    await p.goto('/');
    const table = await tableForCombat(m, p, `Acessibilidade oito alvos ${Date.now()}`, true, true, { sheet: pensantusCasting });
    campaignId = table.campaignId;
    await giveFeatRPC(m, campaignId, table.characterId, await createEntryRPC(m, campaignId, 'tableFeat', callFeatBody()));
    await beginCrowdedCombatRPC(m, table, 7);
    await openSessionPage(p, campaignId);
    await expect(p.getByRole('heading', { name: 'Sua vez, Pensantus' })).toBeVisible();
    await openActionTab(p, 'Habilidades');
    await p.getByRole('region', { name: 'O que você pode fazer' }).getByRole('button', { name: 'Usar Chamado de Teste' }).click();
    const sheet = p.getByRole('dialog', { name: /Chamado de Teste/ });
    await expect(sheet.getByRole('radio')).toHaveCount(9);
    const list = sheet.locator('.pick__list--scrolls');
    await expect(list, 'nine cards: the list scrolls inside itself').toBeVisible();
    expect(await list.evaluate((el) => el.scrollHeight > el.clientHeight), 'the list is taller than its room').toBe(true);
    // A card is not squeezed to make the list fit its room: it does not shrink, and its lines stay inside its border.
    for (const card of await sheet.locator('.opt').all()) {
      const { shrink, over } = await card.evaluate((el) => ({ shrink: getComputedStyle(el).flexShrink, over: el.scrollHeight - el.clientHeight }));
      const name = (await card.innerText()).split('\n')[0];
      expect(shrink, `the card ${name} does not shrink`).toBe('0');
      expect(over, `the lines of the card ${name} stay inside it`).toBeLessThanOrEqual(1);
    }
    const inView = async (what: string, target: Locator): Promise<void> => {
      const box = await boxIn(p, target);
      expect(box.y, `${what} starts inside the viewport`).toBeGreaterThanOrEqual(0);
      expect(box.y + box.height, `${what} ends inside the viewport`).toBeLessThanOrEqual(viewport.height);
    };
    const use = sheet.getByRole('button', { name: 'Usar', exact: true });
    await inView('"Usar"', use);
    await inView('"Cancelar"', sheet.getByRole('button', { name: 'Cancelar' }));
    await inView('the title', sheet.getByRole('heading', { name: 'Chamado de Teste' }));
    await expectScreenPasses(p, `Usar característica, oito alvos ou mais ${where}`);
    await shootFeat(p, 'usar-oito-alvos', width, colorScheme);
    // The end of the list: the head and the foot have not moved, and the last card can be picked.
    await list.evaluate((el) => el.scrollTo(0, el.scrollHeight));
    await inView('"Usar" at the end of the list', use);
    await inView('the title at the end of the list', sheet.getByRole('heading', { name: 'Chamado de Teste' }));
    await sheet.locator('label', { hasText: 'Goblin 7' }).click();
    await inView('"Usar no Goblin 7"', sheet.getByRole('button', { name: 'Usar no Goblin 7' }));
    await expectScreenPasses(p, `Usar característica, o último alvo escolhido ${where}`);
    await shootFeat(p, 'usar-oito-alvos-fim', width, colorScheme);
  } finally {
    await endSessionOf(m, campaignId);
    await master.close();
    await player.close();
  }
}

// The master grants it from the "Mais" menu of an order row and of the "Grupo" row, and reads who has it (the "★ Inspiração" mark and
// "1 com Inspiração"); the holder's player reads the notice, the chip in the band and the panel on the sheet; another player reads
// nothing; a read that fails draws nothing. Every state is scanned and photographed at 390, 768 and 1280 px.
async function scanFavorScreens(browser: Browser, colorScheme: 'light' | 'dark'): Promise<void> {
  const viewport = favorViewport(1280);
  const master = await newSignedInContext(browser, 'Mestre Teste', {
    viewport,
    colorScheme,
    ...favorShotScale,
  });
  const player = await newSignedInContext(browser, 'Jogador Teste', {
    viewport,
    colorScheme,
    ...favorShotScale,
  });
  const m = await master.newPage();
  const p = await player.newPage();
  let campaignId = '';
  let close: () => Promise<void> = async () => undefined;
  // One state at every width: `show` brings it up and says where to look; `hide` takes it down again (a menu is closed).
  const everyWidth = async (
    page: Page,
    name: string,
    what: string,
    show: () => Promise<Locator>,
    hide?: () => Promise<void>,
  ) => {
    for (const width of FAVOR_WIDTHS) {
      await page.setViewportSize(favorViewport(width));
      const at = await show();
      await expectScreenPasses(page, `${what} (${colorScheme}, ${width}px)`);
      await shootFavor(page, name, width, colorScheme, at);
      await hide?.();
    }
  };
  const menuItem = (page: Page) => page.getByRole('menuitem', { name: /^Dar Inspiração/ });
  const closeMenu = async (page: Page) => {
    await page.keyboard.press('Escape');
    await expect(page.locator('.mat-mdc-menu-panel')).toHaveCount(0);
  };
  try {
    await Promise.all([m.goto('/'), p.goto('/')]);
    const table = await tableForCombat(m, p, `Acessibilidade Inspiração ${Date.now()}`, true, true);
    campaignId = table.campaignId;
    const third = await thirdPlayer(
      browser,
      {
        m,
        p,
        table,
        campaignId,
        done: async () => undefined,
      } satisfies TrapTable,
      brisa,
    );
    close = third.close;
    const square = sq20(4, 7);
    await placeTokenRPC(m, campaignId, table.mapId, third.characterId, square.xBp, square.yBp);
    const b = third.page;
    await openSessionPage(p, campaignId);
    await openSessionPage(b, campaignId);

    // Outside a combat: the "Grupo" row's menu, before and after the grant.
    await openSessionPage(m, campaignId, 'grupo');
    const openGrupoMenu = async (name: string) => {
      await showMasterTab(m, 'grupo');
      await m.getByRole('button', { name: `Mais ações de ${name}` }).click();
      await expect(menuItem(m)).toBeVisible();
      return m.locator('.mat-mdc-menu-panel');
    };
    expect(await holdersRPC(m, campaignId)).toEqual([]);
    await everyWidth(
      m,
      'grupo-menu-dar',
      'O Grupo, o menu de Pensantus com "Dar Inspiração"',
      () => openGrupoMenu('Pensantus'),
      () => closeMenu(m),
    );
    await m.setViewportSize(favorViewport(1280));
    await openGrupoMenu('Pensantus');
    await menuItem(m).click();
    await expect(m.locator('.js-favor-note')).toHaveText('Pensantus ganhou Inspiração.');
    await expect(m.locator('.js-favor-count')).toContainText('1 com Inspiração');
    // The master reads the holder; the holder's player reads their own character; another player reads nobody.
    expect(await holdersRPC(m, campaignId)).toEqual([table.characterId]);
    expect(await holdersRPC(p, campaignId)).toEqual([table.characterId]);
    expect(await holdersRPC(b, campaignId)).toEqual([]);
    await everyWidth(
      m,
      'grupo-com-inspiracao',
      'O Grupo, com a marca ao lado do nome e o contador',
      async () => {
        await showMasterTab(m, 'grupo');
        await expect(m.locator('.js-favor-count')).toBeVisible();
        return m.locator('app-party-panel');
      },
    );
    await everyWidth(
      m,
      'grupo-menu-ja-tem',
      'O Grupo, o menu de Pensantus, que já tem a Inspiração: o item tracejado com o motivo',
      async () => {
        const panel = await openGrupoMenu('Pensantus');
        await expect(menuItem(m)).toBeDisabled();
        await expect(menuItem(m)).toContainText('Pensantus já tem Inspiração.');
        return panel;
      },
      () => closeMenu(m),
    );

    // The holder's player reads the notice, on the page they had open; the other player reads nothing.
    const notice = p.locator('app-favor-notice');
    await expect(notice).toContainText(
      'O mestre deu Inspiração a você. Use antes de rolar um d20 seu.',
    );
    await expect(b.locator('app-favor-notice .text')).toHaveCount(0);
    await everyWidth(
      p,
      'aviso-do-jogador',
      'O aviso ao jogador que ganhou a Inspiração',
      async () => notice,
    );

    // The sheet: the panel for the owner, with no "Passar a…", and its title alone for the master.
    const sheetRoute = `/campaigns/${campaignId}/characters/${table.characterId}`;
    await p.goto(sheetRoute);
    const panel = p.locator('app-favor-panel');
    await expect(panel.getByRole('heading', { name: 'Inspiração' })).toBeVisible({
      timeout: 30_000,
    });
    await expect(panel).toContainText(
      'Do mestre. Vantagem num d20 seu: marque “Usar a Inspiração” antes de rolar.',
    );
    await expect(panel.getByRole('button')).toHaveCount(0);
    await expectLoaded(p);
    await everyWidth(
      p,
      'ficha-painel',
      'A ficha de quem tem a Inspiração: o painel, sem "Passar a…"',
      async () => panel,
    );
    await m.goto(sheetRoute);
    const masterPanel = m.locator('app-favor-panel');
    await expect(masterPanel.getByRole('heading', { name: 'Inspiração' })).toBeVisible({
      timeout: 30_000,
    });
    await expect(masterPanel.locator('.favor__text')).toHaveCount(0);
    await expectLoaded(m);
    await everyWidth(
      m,
      'ficha-painel-mestre',
      'A ficha de quem tem a Inspiração, lida pelo mestre',
      async () => masterPanel,
    );

    // A combat: Pensantus has the first turn.
    await beginAttackCombatRPC(m, table, {
      Pensantus: 20,
      Brisa: 15,
      'Capitão Goblin': 10,
      'Goblin 1': 5,
      'Goblin 2': 4,
    });
    await openSessionPage(m, campaignId);
    await openSessionPage(p, campaignId);
    await openSessionPage(b, campaignId);
    const order = m.getByRole('region', { name: 'Ordem de iniciativa' });
    const rowMenu = async (name: string) => {
      await openOrderRow(m, name);
      await order.getByRole('button', { name: `Mais ações para ${name}` }).click();
      await expect(m.getByRole('menuitem').first()).toBeVisible();
      return m.locator('.mat-mdc-menu-panel');
    };

    // The player's band: the chip on their own turn; nothing for the other player.
    const chip = p.locator('app-favor-chip');
    await expect(chip).toHaveCount(1);
    await expect(chip).toContainText('Inspiração');
    await expect(b.locator('app-favor-chip')).toHaveCount(0);
    await everyWidth(p, 'vez-com-chip', 'Sua vez, com "Inspiração" na faixa', async () => {
      await openTurn(p);
      return chip;
    });

    // The master's order: the mark in the holder's row, the item on a player's row, dashed for a holder, absent on an NPC.
    await everyWidth(
      m,
      'ordem-com-selo',
      'A ordem do mestre, com a marca da Inspiração na linha de Pensantus',
      async () => {
        await openOrderRow(m, 'Pensantus');
        const mark = m.getByTestId('order-favor');
        await expect(mark).toHaveCount(1);
        return mark.locator('xpath=ancestor::li[1]');
      },
    );
    await everyWidth(
      m,
      'ordem-menu-dar',
      'A ordem, o menu de Brisa com "Dar Inspiração"',
      async () => {
        const menu = await rowMenu('Brisa');
        await expect(menuItem(m)).toBeEnabled();
        return menu;
      },
      () => closeMenu(m),
    );
    await m.setViewportSize(favorViewport(1280));
    await rowMenu('Brisa');
    await menuItem(m).click();
    await expect(m.locator('.js-favor-note')).toHaveText('Brisa ganhou Inspiração.');
    await expect(b.locator('app-favor-notice')).toContainText(
      'O mestre deu Inspiração a você. Use antes de rolar um d20 seu.',
    );
    await everyWidth(
      m,
      'ordem-menu-ja-tem',
      'A ordem, o menu de Brisa, que já tem a Inspiração: o item tracejado com o motivo',
      async () => {
        const menu = await rowMenu('Brisa');
        await expect(menuItem(m)).toBeDisabled();
        await expect(menuItem(m)).toContainText('Brisa já tem Inspiração.');
        return menu;
      },
      () => closeMenu(m),
    );
    await everyWidth(
      m,
      'ordem-menu-npc',
      'A ordem, o menu de um NPC: sem "Dar Inspiração"',
      async () => {
        const menu = await rowMenu('Goblin 2');
        await expect(menuItem(m)).toHaveCount(0);
        return menu;
      },
      () => closeMenu(m),
    );

    // A read that fails draws nothing: no chip, no notice, and the turn goes on.
    await p.route('**/meurpg.play.v1.FavorService/GetFavor', (route) => route.abort());
    await openSessionPage(p, campaignId);
    await expect(p.getByRole('button', { name: 'Encerrar turno' }).first()).toBeVisible();
    await expect(chip).toHaveCount(0);
    await expect(p.locator('app-favor-notice .text')).toHaveCount(0);
    await everyWidth(
      p,
      'vez-sem-leitura',
      'Sua vez, com a leitura da Inspiração falhando: nada a mais na faixa',
      async () => {
        await openTurn(p);
        return p.getByRole('region', { name: 'Vez no combate' });
      },
    );
    await p.unroute('**/meurpg.play.v1.FavorService/GetFavor');
  } finally {
    await close();
    if (campaignId) {
      await endOpenSessionRPC(m, campaignId);
    }
    await master.close();
    await player.close();
  }
}

/**
 * The spend box "Inspiração do mestre" in the attack sheet (#581, RN-43, boards 581-03 and 581-07): open and unticked; ticked, with the
 * roll-mode segment only reading ("pela Inspiração", the other cells dashed); with a disadvantage, reading Normal; dashed when the target
 * already gives advantage; dashed when the master acts for the player; dashed when the read fails; and, after the roll, the result's
 * "Vantagem: Inspiração" with the log line "Pensantus usou a Inspiração.". Every state is scanned and photographed at 390, 768 and 1280.
 * The other sheets share the one component and the one helper, and their wiring is in the specs of each sheet.
 */
async function scanFavorSpend(browser: Browser, colorScheme: 'light' | 'dark'): Promise<void> {
  const viewport = favorViewport(1280);
  const master = await newSignedInContext(browser, 'Mestre Teste', {
    viewport,
    colorScheme,
    ...favorShotScale,
  });
  const player = await newSignedInContext(browser, 'Jogador Teste', {
    viewport,
    colorScheme,
    ...favorShotScale,
  });
  const m = await master.newPage();
  const p = await player.newPage();
  let campaignId = '';
  const everyWidth = async (page: Page, name: string, what: string, at: () => Locator) => {
    for (const width of FAVOR_WIDTHS) {
      await page.setViewportSize(favorViewport(width));
      await expectScreenPasses(page, `${what} (${colorScheme}, ${width}px)`);
      await shootFavor(page, name, width, colorScheme, at());
    }
  };
  // Pensantus attacks Goblin 1 with Raio de Fogo; the sheet is open on the "Rolar" step when this returns.
  const openAttack = async (page: Page): Promise<Locator> => {
    await page.getByRole('button', { name: 'Atacar com Raio de Fogo' }).click();
    await viaTargetList(page, page.getByRole('dialog'));
    await page.locator('label', { hasText: 'Goblin 1' }).click();
    await expect(page.getByRole('heading', { name: 'Como rolar o d20' })).toBeVisible();
    return page.getByRole('dialog');
  };
  const closeSheet = async (page: Page) => {
    await page.keyboard.press('Escape');
    await expect(page.getByRole('dialog')).toHaveCount(0);
  };
  // The sheet reads the target's circumstances from the combat options, which the page fetches again after a condition changes: a sheet
  // opened right then can still hold the old ones (seen on the real stack: the "Envenenado" disadvantage missing from the sources). So
  // the sheet is opened until it lists the source the state must show, and every assertion after it is as strict as before.
  const openAttackShowing = async (page: Page, source: string): Promise<Locator> => {
    let sheet = page.getByRole('dialog');
    await expect(async () => {
      if (await page.getByRole('dialog').count()) {
        await closeSheet(page);
      }
      sheet = await openAttack(page);
      await expect(sheet.getByText(source)).toBeVisible({ timeout: 1_500 });
    }).toPass({ timeout: 30_000, intervals: [500, 1_000, 2_000] });
    return sheet;
  };
  try {
    await Promise.all([m.goto('/'), p.goto('/')]);
    const table = await tableForCombat(
      m,
      p,
      `Acessibilidade gasto da Inspiração ${Date.now()}`,
      true,
      true,
      { sheet: pensantusCasting },
    );
    campaignId = table.campaignId;
    let enc = await beginAttackCombatRPC(m, table, {
      Pensantus: 20,
      'Capitão Goblin': 15,
      'Goblin 1': 5,
      'Goblin 2': 4,
    });
    await grantFavorRPC(m, campaignId, table.characterId);
    await openSessionPage(m, campaignId);
    await openSessionPage(p, campaignId);
    await expect(p.locator('app-favor-chip')).toHaveCount(1);

    // Open, unticked: the box above "Como rolar o d20", the hint, and the segment as the server suggests.
    let sheet = await openAttack(p);
    await expect(favorBox(sheet)).toContainText('Vantagem nesta jogada · ela sai da sua ficha');
    await expect(favorCheck(sheet)).not.toBeChecked();
    await expect(sheet.getByText('pela Inspiração')).toHaveCount(0);
    await everyWidth(p, 'gasto-aberta', 'Atacar, a caixa "Inspiração do mestre" desmarcada', () =>
      favorBox(sheet),
    );

    // Ticked: the segment only reads the mode, the other cells dashed, and the reason says how to choose again.
    await tickFavor(sheet);
    await expect(sheet.getByText('Desmarque a caixa')).toBeVisible();
    await expect(sheet.getByRole('radio', { name: /Normal/ })).toBeDisabled();
    await everyWidth(
      p,
      'gasto-marcada',
      'Atacar, a caixa marcada: o modo só é lido, "pela Inspiração"',
      () => favorBox(sheet),
    );
    await favorCheck(sheet).uncheck();
    await closeSheet(p);

    // With a disadvantage (Envenenado), the mode reads Normal and says they cancel.
    enc = await setConditionsRPC(m, campaignId, enc, 'Pensantus', ['condition:poisoned']);
    await waitForEncounterRevision([m, p], enc);
    await expect(p.getByText('Envenenado').first()).toBeVisible();
    sheet = await openAttackShowing(p, 'Você está Envenenado: desvantagem');
    await tickFavor(sheet);
    await expect(
      sheet.getByText(
        /Desvantagem \(.*\) e Inspiração se anulam: um d20\. Desmarque a caixa para voltar a desvantagem\./,
      ),
    ).toBeVisible();
    await everyWidth(
      p,
      'gasto-desvantagem',
      'Atacar com desvantagem, a caixa marcada: o modo lê Normal',
      () => favorBox(sheet),
    );
    await favorCheck(sheet).uncheck();
    await closeSheet(p);
    enc = await setConditionsRPC(m, campaignId, enc, 'Pensantus', []);
    await waitForEncounterRevision([m, p], enc);

    // Dashed with the reason when the target already gives advantage (Contido), still reachable and not ticked by a click.
    enc = await setConditionsRPC(m, campaignId, enc, 'Goblin 1', ['condition:restrained']);
    await waitForEncounterRevision([m, p], enc);
    sheet = await openAttackShowing(p, 'Alvo Impedido: vantagem');
    await expect(favorCheck(sheet)).toHaveAttribute('aria-disabled', 'true');
    await expect(favorBox(sheet)).toContainText(
      'A Inspiração não mudaria esta rolagem: ela já tem vantagem',
    );
    await expect(favorCheck(sheet)).toBeDisabled();
    await expect(favorCheck(sheet)).not.toBeChecked();
    // Playwright never clicks a control that is not enabled, so the click is sent to the element itself: it must do nothing.
    await favorCheck(sheet).dispatchEvent('click');
    await expect(favorCheck(sheet)).not.toBeChecked();
    await everyWidth(
      p,
      'gasto-ja-tem-vantagem',
      'Atacar, a caixa tracejada: o alvo já dá vantagem',
      () => favorBox(sheet),
    );
    await closeSheet(p);
    enc = await setConditionsRPC(m, campaignId, enc, 'Goblin 1', []);
    await waitForEncounterRevision([m, p], enc);

    // Dashed when the master acts for the player: only the player spends their Inspiração.
    await m.getByRole('button', { name: 'Agir por Pensantus' }).click();
    await expect(m.getByText('Você está agindo por Pensantus')).toBeVisible();
    const byMaster = await openAttack(m);
    await expect(favorBox(byMaster)).toContainText('O mestre agindo por Pensantus');
    await expect(favorBox(byMaster)).toContainText(
      'Só quem joga com este personagem pode usar a Inspiração dele.',
    );
    await expect(favorCheck(byMaster)).toHaveAttribute('aria-disabled', 'true');
    await everyWidth(
      m,
      'gasto-mestre-age',
      'Atacar pelo mestre, a caixa tracejada: só quem joga usa a Inspiração',
      () => favorBox(byMaster),
    );
    await closeSheet(m);
    await m.getByRole('button', { name: 'Voltar ao mestre' }).click();

    // The read fails: the box is there, dashed, with the reason; the roll goes on without it.
    await p.route('**/meurpg.play.v1.FavorService/GetFavor', (route) => route.abort());
    await openSessionPage(p, campaignId);
    sheet = await openAttack(p);
    await expect(favorBox(sheet)).toContainText(
      'Não deu para ler a Inspiração agora. Tente de novo em instantes.',
    );
    await expect(favorCheck(sheet)).toHaveAttribute('aria-disabled', 'true');
    await everyWidth(
      p,
      'gasto-sem-leitura',
      'Atacar, a caixa tracejada: a leitura da Inspiração falhou',
      () => favorBox(sheet),
    );
    await closeSheet(p);
    await p.unroute('**/meurpg.play.v1.FavorService/GetFavor');
    await openSessionPage(p, campaignId);

    // The roll: "Vantagem: Inspiração" under the result, the Inspiração leaves the sheet, and the log says so.
    await p.setViewportSize(favorViewport(1280));
    sheet = await openAttack(p);
    await tickFavor(sheet);
    await sheet.getByRole('button', { name: /^Rolar 2d20 no app/ }).click();
    await expect(sheet.getByText(/Acertou|Errou|Crítico/).first()).toBeVisible();
    // The dice animation covers the sheet until it is dismissed (a tap on its veil, or 10 s): the shot is of the result the player reads under it,
    // with the two d20 ("vale" / "descartado") and the line "Vantagem: Inspiração".
    await expect(async () => {
      if (await p.locator('app-roll-overlay .scrim').count()) {
        await p.locator('app-roll-overlay .veil').dispatchEvent('click');
      }
      await expect(p.locator('app-roll-overlay .scrim')).toHaveCount(0, { timeout: 1_500 });
    }).toPass({ timeout: 20_000, intervals: [500, 1_000] });
    const result = sheet.locator('app-attack-result');
    await expect(result.getByText('Vantagem: Inspiração')).toBeVisible();
    await expect(result.getByText('vale')).toBeVisible();
    await expect(result.getByText('descartado')).toBeVisible();
    expect(await holdersRPC(m, campaignId)).toEqual([]);
    await everyWidth(p, 'gasto-resultado', 'Atacar, o resultado com "Vantagem: Inspiração"', () => result);
    await p.setViewportSize(favorViewport(1280));
    await closeSheet(p);
    await expect(p.locator('app-favor-chip')).toHaveCount(0);
    const log = await openCombatLog(p);
    await expect(log).toContainText('Pensantus usou a Inspiração.');
    await expectScreenPasses(p, `O registro, "Pensantus usou a Inspiração." (${colorScheme})`);
  } finally {
    if (campaignId) {
      await endOpenSessionRPC(m, campaignId);
    }
    await master.close();
    await player.close();
  }
}

for (const [colorScheme, theme] of [['light', 'claro'], ['dark', 'escuro']] as const) {
  test(`a Inspiração do mestre passa no axe e nas conferências de layout no tema ${theme}: o Grupo, a ordem, a faixa do jogador, o aviso, o painel da ficha e a leitura que falha, em 390, 768 e 1280`, { tag: ['@a11y', '@RN-43', '@RN-10'] }, async ({ browser }) => {
    test.setTimeout(720_000);
    await scanFavorScreens(browser, colorScheme);
  });
  test(`a caixa "Inspiração do mestre" da folha de ataque passa no axe e nas conferências de layout no tema ${theme}: aberta, marcada, com desvantagem, tracejada (vantagem já dada, o mestre age, leitura que falha) e o resultado, em 390, 768 e 1280`, { tag: ['@a11y', '@RN-43', '@RN-10'] }, async ({ browser }) => {
    test.setTimeout(720_000);
    await scanFavorSpend(browser, colorScheme);
  });
  for (const width of [390, 1280]) {
    test(`usar característica com oito alvos passa no axe e mantém "Usar" à vista no tema ${theme}, em ${width}`, { tag: ['@a11y', '@MR-014'] }, async ({ browser }) => {
      test.setTimeout(300_000);
      await scanCrowdedTargets(browser, colorScheme, width);
    });
  }
}

/**
 * The feature window and the master's override (#743, boards 743-02 and 743-06): the master uses a rest resource (the log says what it cost
 * and what is left), the bonus action is spent and its next row stays on with the reason, the sheet says why and "Usar" opens the
 * warning. The Capitão then starts its turn 10 feet from Pensantus: her player's prompt, the master's card, and the prompt after the
 * master let the window pass (the time ran out). Saves screenshots when `E2E_SHOTS_DIR`.
 */
async function scanFeatureWindowScreens(browser: Browser, colorScheme: 'light' | 'dark', width: number): Promise<void> {
  const viewport = featViewport(width);
  const master = await browser.newContext({
    storageState: authStatePath('Mestre Teste'),
    colorScheme,
    viewport,
    ...featShotScale,
  });
  const player = await browser.newContext({
    storageState: authStatePath('Jogador Teste'),
    colorScheme,
    viewport,
    ...featShotScale,
  });
  const m = await master.newPage();
  const p = await player.newPage();
  m.setDefaultTimeout(20_000);
  p.setDefaultTimeout(20_000);
  const where = `(${colorScheme}, ${width}px)`;
  let campaignId = '';
  try {
    await m.goto('/');
    await p.goto('/');
    const table = await tableForCombat(m, p, `Acessibilidade janela ${Date.now()}`, true, true, {
      sheet: pensantusCasting,
    });
    campaignId = table.campaignId;
    for (const body of [chamadosFeatBody(), markFeatBody(), haloFeatBody()]) {
      await giveFeatRPC(m, campaignId, table.characterId, await createEntryRPC(m, campaignId, 'tableFeat', body));
    }
    const begun = await beginAttackCombatRPC(m, table, { Pensantus: 20, 'Capitão Goblin': 15, 'Goblin 1': 5, 'Goblin 2': 4 }, haloSquares);
    const shoot = async (page: Page, screen: string): Promise<void> => shootFeat(page, screen, width, colorScheme);

    // The master acts for Pensantus: the resource is used, the bonus action is spent, and the next use is warned about.
    await openSessionPage(m, campaignId);
    await m.getByRole('button', { name: 'Agir por Pensantus' }).click();
    await openActionTab(m, 'Habilidades');
    await m.getByRole('button', { name: 'Usar Chamados de Teste' }).click();
    await m
      .getByRole('dialog', { name: /Chamados de Teste/ })
      .getByRole('button', { name: 'Usar', exact: true })
      .click();
    const spent = (await openSpentGroup(m, 'Ação bônus')).getByRole('button', {
      name: /Usar Marca de Teste: o app avisa antes de usar/,
    });
    await expect(spent).toBeEnabled();
    await expectScreenPasses(m, `Usar característica, a linha que o app avisa antes de usar ${where}`);
    await shoot(m, 'usar-linha-assim');
    await spent.click();
    const over = m.getByRole('dialog', { name: /Marca de Teste/ });
    // The Capitão is within the mark's 9 m of Pensantus, so the spent bonus action is the one rule in the way.
    await over.locator('label', { hasText: 'Capitão Goblin' }).click();
    const use = over.getByRole('button', { name: 'Usar no Capitão Goblin' });
    await expect(over.getByText(/O app avisa antes de usar\./)).toBeVisible();
    await expect(use).toBeEnabled();
    await expectScreenPasses(m, `Usar característica, a folha com a frase do aviso ${where}`);
    await shoot(m, 'usar-confirma-assim');
    const unused = (await getEncounterRPC(m, campaignId)).revision;
    await use.click();
    const warning = m.getByRole('alertdialog', { name: 'Isso quebra uma regra' });
    await expect(warning).toContainText('A ação bônus deste turno já foi usada');
    await expectScreenPasses(m, `Usar característica, o aviso sobre a folha ${where}`);
    await shoot(m, 'usar-aviso');
    await warning.getByRole('button', { name: 'Cancelar' }).click();
    await expect(warning).toHaveCount(0);
    await expect(use).toBeEnabled();
    expect((await getEncounterRPC(m, campaignId)).revision).toBe(unused);
    await use.click();
    await warning.getByRole('button', { name: 'Fazer mesmo assim' }).click();
    await expect(over).toHaveCount(0);

    // The Capitão starts its turn near Pensantus: the window opens for her player and the master reads its card.
    await openSessionPage(p, campaignId);
    await expect(p.getByRole('heading', { name: 'Sua vez, Pensantus' })).toBeVisible();
    const after = await combatRPC(m, 'EndTurn', {
      campaignId,
      encounterId: begun.id,
      expectedCombatantId: begun.currentCombatantId,
      discardPendingDamage: true,
    });
    await waitForEncounterRevision(p, after);
    const prompt = p.getByRole('alertdialog', { name: /Halo de esporos/ });
    await expect(prompt.getByRole('radio', { name: /Capitão Goblin/ })).toBeChecked();
    await expectScreenPasses(p, `Usar característica, a janela do Halo de esporos ${where}`);
    await shoot(p, 'usar-janela');
    await expect(m.getByText(/Halo\sde\sesporos\s·\so\sCapitão\sGoblin\scomeçou\sa\svez/).first()).toBeVisible();
    await expectScreenPasses(m, `Usar característica, a janela do Halo na fila do mestre ${where}`);
    await shoot(m, 'usar-fila-mestre');

    // The time ran out (the master lets it pass): the prompt says so, the reaction stays free, and it only closes.
    const window = (await getEncounterRPC(m, campaignId)).reactionWindows?.[0] as { id: string } | undefined;
    expect(window, 'the window is open').toBeTruthy();
    const res = await callRPC(m, 'meurpg.play.v1.CombatService/AnswerReaction', {
      campaignId,
      encounterId: after.id,
      windowId: window!.id,
      answer: 'REACTION_CHOICE_PASS',
      idempotencyKey: crypto.randomUUID(),
    });
    expect(res.ok(), await res.text()).toBeTruthy();
    await expect(prompt.getByText(/Você não respondeu a tempo: o Capitão Goblin seguiu\. A sua reação continua livre\./)).toBeVisible();
    await expectScreenPasses(p, `Usar característica, a janela que fechou sozinha ${where}`);
    await shoot(p, 'usar-janela-perdida');
    await prompt.getByRole('button', { name: 'Fechar' }).click();
    await expect(prompt).toHaveCount(0);

    // The owner's log says what the use cost and what is left of it.
    const log = await openCombatLog(p);
    await expect(log.getByText(/gastou a ação bônus e 1 uso de Chamados de Teste \(restam 1 de 2\)/)).toBeVisible();
    await expectScreenPasses(p, `Usar característica, o registro com o custo do uso ${where}`);
    await shoot(p, 'usar-registro');
  } finally {
    await endSessionOf(m, campaignId);
    await master.close();
    await player.close();
  }
}

for (const [colorScheme, theme] of [
  ['light', 'claro'],
  ['dark', 'escuro'],
] as const) {
  for (const width of [390, 768, 1280]) {
    test(
      `a janela do Halo e o uso que o app avisa passam no axe e nas conferências de layout no tema ${theme}, em ${width}`,
      { tag: ['@a11y', '@MR-014'] },
      async ({ browser }) => {
        test.setTimeout(300_000);
        await scanFeatureWindowScreens(browser, colorScheme, width);
      },
    );
  }
}
