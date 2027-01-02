import { expect, type Browser, type BrowserContext, type Locator, type Page } from '@playwright/test';
import { test } from './diagnostics';
import { endOpenSessionRPC, openSessionPage } from './live-session-support';
import { attackCombatSquares, beginAttackCombatRPC, combatRPC, getEncounterRPC, endTurnOf, passTurnsToAndWait, pensantusCasting, tableForCombat } from './combat-support';
import { tapSquare } from './move-support';
import { authStatePath, openActionTab, pensantus } from './support';
import { setConditionsRPC } from './favor-support';
import { featShotScale, featViewport } from './feat-options-support';
import { tapWallSquare } from './zones-support';
import { openOrderRow, openTurn } from './combat-layout';
import { waitForEncounterRevision } from './revision-support';
import { fireReadied, freezeLiveUpdates, heldSpell, longReactor, masterQueue, mapSquares, moveWindow, pickFireballPoint, placeFireball, pickSleepPoint, readyMapTable, releaseSheet, releaseTexts, scrollToLegend, spellWindow, undoFire } from './ready-map-support';
import { adjacentSquares, fireReadiedCase, goblinTrigger, heldUseAnswer, openReadySheet, pensantusReadyKit, rangedSquares, raysKit, readyAttackRPC, readyRPC, readySpellRPC, shootReady, summonOffText, type FiredCase } from './ready-support';
import { expectScreenPasses } from './a11y-support';

/**
 * "Preparar" (#582, boards 582-01, 02, 03 and 09), the player's side: the row of "Outras", the sheet of each kind, the trigger refused over 200
 * characters before anything is sent, the server's refusal in the red band and the readied card on and off the turn with its "Desistir" menu.
 */
async function scanReadyScreens(browser: Browser, colorScheme: 'light' | 'dark', width: number): Promise<void> {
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
    const table = await tableForCombat(m, p, `Acessibilidade preparar ${Date.now()}`, true, true, { sheet: pensantusReadyKit });
    campaignId = table.campaignId;
    const begun = await beginAttackCombatRPC(m, table, { Pensantus: 20, 'Capitão Goblin': 15, 'Goblin 1': 5, 'Goblin 2': 4 }, attackCombatSquares);
    const shoot = async (page: Page, screen: string): Promise<void> => shootReady(page, screen, width, colorScheme);
    // Pensantus summons nothing of the kinds the Ready sheet leaves off (a summon, an ability, a damage type), so the character's summon options are
    // answered with Mísseis Mágicos in them: the sheet then lists it off with the reason of its kind, as it does Conjurar Animais for a druid (#857).
    await p.route('**/meurpg.characters.v1.CharacterService/GetSummonOptions', (route) =>
      route.fulfill({ contentType: 'application/json', body: JSON.stringify({ spells: [{ spellKey: 'spell:magic-missile', namePt: 'Mísseis Mágicos', level: 1 }], slots: [] }) }),
    );

    await openSessionPage(p, campaignId);
    await expect(p.getByRole('heading', { name: 'Sua vez, Pensantus' })).toBeVisible();
    const other = await openActionTab(p, 'Outras');
    await expect(other.getByRole('button', { name: 'Preparar uma ação' })).toBeVisible();
    await expectScreenPasses(p, `Preparar, a linha da aba Outras ${where}`);
    await shoot(p, 'preparar-linha');

    // The sheet opens on the attack: nothing is chosen, "Preparar" waits.
    await other.getByRole('button', { name: 'Preparar uma ação' }).click();
    const sheet = p.getByRole('dialog', { name: 'Preparar uma ação' });
    await expect(sheet.getByRole('button', { name: 'Preparar', exact: true })).toBeDisabled();
    await expectScreenPasses(p, `Preparar, a folha do ataque ${where}`);
    await shoot(p, 'preparar-ataque');

    // The trigger over 200 characters is refused in the field, before anything is sent.
    const field = sheet.getByLabel('Quando dispara, nas suas palavras');
    await field.fill('a'.repeat(231));
    await expect(sheet.getByText('Até 200 caracteres.')).toBeVisible();
    await expectScreenPasses(p, `Preparar, o gatilho longo demais ${where}`);
    await shoot(p, 'preparar-campo');

    // A spell: the level to hold it with, and the warning that it is the concentration.
    await sheet.getByRole('button', { name: 'Magia', exact: true }).click();
    await expect(sheet.locator('label', { hasText: 'Sono' })).not.toContainText('Soltar pela janela');
    await expect(sheet.locator('label', { hasText: 'Mísseis Mágicos' })).toContainText(summonOffText);
    await expect(sheet.getByRole('radio', { name: /Mísseis Mágicos/ })).toBeDisabled();
    await shootReady(p, 'preparar-magia-escolha', width, colorScheme, '857');
    await sheet.locator('label', { hasText: 'Enfeitiçar Pessoa' }).click();
    await expect(sheet.getByRole('group', { name: 'Com que espaço' })).toBeVisible();
    await field.fill('Se o goblin sair da sombra do pilar');
    await expectScreenPasses(p, `Preparar, a folha da magia ${where}`);
    await shoot(p, 'preparar-magia');

    await sheet.getByRole('button', { name: 'Mover', exact: true }).click();
    await expect(sheet.getByText(/Você anda até\s.+ quando o mestre disparar\./)).toBeVisible();
    await expectScreenPasses(p, `Preparar, a folha do movimento ${where}`);
    await shoot(p, 'preparar-mover');

    await sheet.getByRole('button', { name: 'Outra', exact: true }).click();
    await expectScreenPasses(p, `Preparar, a folha de outra ação ${where}`);
    await shoot(p, 'preparar-outra');

    // The action is spent meanwhile: the server refuses and the sheet keeps what was typed.
    await sheet.getByRole('button', { name: 'Ataque', exact: true }).click();
    await sheet.locator('label', { hasText: 'Adaga' }).click();
    await waitForEncounterRevision(p, await combatRPC(m, 'TakeAction', { campaignId, encounterId: begun.id, combatantId: begun.combatants.find((c) => c.label === 'Pensantus')!.id, actionKey: 'standard:dodge' }));
    await sheet.getByRole('button', { name: 'Preparar', exact: true }).click();
    await expect(sheet.getByRole('alert')).toContainText('Sua ação já foi usada neste turno.');
    await expectScreenPasses(p, `Preparar, a recusa do servidor ${where}`);
    await shoot(p, 'preparar-recusa');
    await sheet.getByRole('button', { name: 'Cancelar' }).click();
    await expect(sheet).toHaveCount(0);

    // The next round: the action is free again, the attack is held and the card sits under the economy row.
    await endTurnOf(p, m, campaignId, 'Pensantus');
    await passTurnsToAndWait(m, campaignId, 'Pensantus', p);
    await expect(p.getByRole('heading', { name: 'Sua vez, Pensantus' })).toBeVisible();
    const again = await openReadySheet(p);
    await again.locator('label', { hasText: 'Adaga' }).click();
    await again.getByLabel('Em quem (opcional)').selectOption({ label: 'Capitão Goblin' });
    await again.getByLabel('Quando dispara, nas suas palavras').fill(goblinTrigger);
    await again.getByRole('button', { name: 'Preparar', exact: true }).click();
    await expect(again).toHaveCount(0);
    const card = p.getByRole('region', { name: 'Ação preparada: Adaga no Capitão Goblin' });
    await expect(card).toBeVisible();
    await expectScreenPasses(p, `Preparar, o cartão na vez ${where}`);
    await shoot(p, 'preparar-cartao');
    await card.getByRole('button', { name: 'Mais ações da ação preparada' }).click();
    await expect(p.getByRole('menuitem', { name: /Desistir da ação preparada/ })).toBeVisible();
    await expectScreenPasses(p, `Preparar, o menu Desistir ${where}`);
    await shoot(p, 'preparar-desistir');
    await p.keyboard.press('Escape');

    // Off the turn the card only reads.
    await endTurnOf(p, m, campaignId, 'Pensantus');
    const off = p.getByRole('region', { name: 'Ação preparada: Adaga no Capitão Goblin' });
    await expect(off).toBeVisible();
    await expect(off.getByRole('button', { name: 'Mais ações da ação preparada' })).toHaveCount(0);
    await expectScreenPasses(p, `Preparar, o cartão fora da vez ${where}`);
    await shoot(p, 'preparar-cartao-fora');
  } finally {
    if (campaignId) {
      await endOpenSessionRPC(m, campaignId);
    }
    await master.close();
    await player.close();
  }
}

for (const [colorScheme, theme] of [
  ['light', 'claro'],
  ['dark', 'escuro'],
] as const) {
  for (const width of [390, 768, 1280]) {
    test(`preparar uma ação passa no axe e nas conferências de layout no tema ${theme}, em ${width}`, { tag: ['@a11y', '@RN-31'] }, async ({ browser }) => {
      test.setTimeout(300_000);
      await scanReadyScreens(browser, colorScheme, width);
    });
  }
}

/**
 * "Ações preparadas" (#582, boards 582-04 and 582-09), the master's side: the fold in "Turno" with a row that cannot fire on its readier's own
 * turn (the reason in its line), a hidden creature that readied (the chip "Só você vê") beside a row that can, and the row once the fire
 * opened the readier's window. The order row says "Preparada" in all of them.
 */
async function scanReadyMasterScreens(browser: Browser, colorScheme: 'light' | 'dark', width: number): Promise<void> {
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
    const table = await tableForCombat(m, p, `Acessibilidade preparar mestre ${Date.now()}`, true, true, { sheet: pensantusCasting });
    campaignId = table.campaignId;
    const begun = await beginAttackCombatRPC(m, table, { Pensantus: 20, 'Capitão Goblin': 15, 'Goblin 1': 5, 'Goblin 2': 4 }, attackCombatSquares, ['Goblin 1']);
    const shoot = async (page: Page, screen: string): Promise<void> => shootReady(page, screen, width, colorScheme);
    await openSessionPage(p, campaignId);
    await expect(p.getByRole('heading', { name: 'Sua vez, Pensantus' })).toBeVisible();
    await readyAttackRPC(p, campaignId, begun, 'Pensantus', 'Capitão Goblin');

    await openSessionPage(m, campaignId);
    const row = m.locator('app-readied-fold li.row');
    await expect(row).toContainText('É a vez de Pensantus: só dispara fora da vez dele.');
    await expectScreenPasses(m, `Preparar, o mestre e a ação preparada na vez de quem preparou ${where}`);
    await m.locator('app-readied-fold').scrollIntoViewIfNeeded();
    await shoot(m, 'mestre-vez');
    await openOrderRow(m, 'Pensantus');
    await expect(m.locator('app-order-list').getByTestId('order-readied')).toHaveText(/Preparada/);
    // The mark does not eat the initiative: the number is whole ("Inic. 20"), not cut to "Inic. 2…" by the mark beside it.
    const lead = m.locator('app-order-list .row__sub', { has: m.getByTestId('order-readied') }).locator('.row__lead');
    await expect(lead).toContainText(/Inic\. \d+/);
    const cut = await lead.evaluate((el) => ({ text: el.textContent?.trim() ?? '', clipped: el.scrollWidth > el.clientWidth + 0.5, shown: el.clientWidth, wanted: el.scrollWidth }));
    expect(cut.clipped, `"${cut.text}" cabe inteiro na linha da ordem ao lado de "Preparada" (${cut.shown}px de ${cut.wanted}px) ${where}`).toBe(false);
    await expectScreenPasses(m, `Preparar, a linha da ordem com "Preparada" ${where}`);
    await shoot(m, 'mestre-ordem');
    await openTurn(m);

    // Goblin 1 (hidden) readies a Dodge on its turn; Pensantus' row can fire.
    const enc = await passTurnsToAndWait(m, campaignId, 'Goblin 1', m);
    const readied = await readyRPC(m, 'ReadyAction', {
      campaignId,
      encounterId: enc.id,
      combatantId: enc.combatants.find((c) => c.label === 'Goblin 1')!.id,
      triggerText: 'Quando o guerreiro passar pela coluna',
      kind: 'READIED_KIND_OTHER',
      actionKey: 'standard:dodge',
    });
    await waitForEncounterRevision(m, readied);
    await expect(m.locator('app-readied-fold li.row')).toHaveCount(2);
    await expect(m.locator('app-readied-fold').getByText('Só você vê')).toBeVisible();
    await expectScreenPasses(m, `Preparar, duas ações preparadas, uma de criatura escondida ${where}`);
    await m.locator('app-readied-fold').scrollIntoViewIfNeeded();
    await shoot(m, 'mestre-dois');

    // The fire opens the readier's window: the row says so and "Disparar" stays off.
    await row.filter({ hasText: 'Pensantus' }).getByRole('button', { name: 'Disparar a ação de Pensantus' }).click();
    await expect(row.filter({ hasText: 'Pensantus' })).toContainText('A janela de Pensantus já está aberta: espere a resposta.');
    await expectScreenPasses(m, `Preparar, a janela do preparado aberta ${where}`);
    await m.locator('app-readied-fold').scrollIntoViewIfNeeded();
    await shoot(m, 'mestre-janela');
  } finally {
    if (campaignId) {
      await endOpenSessionRPC(m, campaignId);
    }
    await master.close();
    await player.close();
  }
}

for (const [colorScheme, theme] of [
  ['light', 'claro'],
  ['dark', 'escuro'],
] as const) {
  for (const width of [390, 768, 1280]) {
    test(`as ações preparadas do mestre passam no axe e nas conferências de layout no tema ${theme}, em ${width}`, { tag: ['@a11y', '@RN-31'] }, async ({ browser }) => {
      test.setTimeout(300_000);
      await scanReadyMasterScreens(browser, colorScheme, width);
    });
  }
}

/** The windows and prompts of a readied action (#582): the readier's notice of a loss, the prompt of an attack, the master's queue row, the window that closed without the player and the prompt of a move. */
async function scanReadyWindowScreens(browser: Browser, colorScheme: 'light' | 'dark', width: number): Promise<void> {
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
    const table = await tableForCombat(m, p, `Acessibilidade preparar janelas ${Date.now()}`, true, true, { sheet: pensantusReadyKit });
    campaignId = table.campaignId;
    const squares: Record<string, [number, number]> = { Pensantus: [1, 1], 'Capitão Goblin': [2, 1], 'Goblin 1': [9, 9], 'Goblin 2': [14, 10] };
    const begun = await beginAttackCombatRPC(m, table, { Pensantus: 20, 'Capitão Goblin': 15, 'Goblin 1': 5, 'Goblin 2': 4 }, squares);
    const shoot = async (page: Page, screen: string): Promise<void> => shootReady(page, screen, width, colorScheme);
    await openSessionPage(p, campaignId);
    await expect(p.getByRole('heading', { name: 'Sua vez, Pensantus' })).toBeVisible();
    await waitForEncounterRevision(p, await readyAttackRPC(p, campaignId, begun, 'Pensantus', 'Capitão Goblin'));
    await openSessionPage(m, campaignId);

    // The trigger never came: the turns go round and the readier's turn starts first; the notice opens the turn.
    await passTurnsToAndWait(m, campaignId, 'Capitão Goblin', [m, p]);
    const round2 = await passTurnsToAndWait(m, campaignId, 'Pensantus', [m, p]);
    await expect(p.getByRole('heading', { name: 'Sua vez, Pensantus' })).toBeVisible();
    const notice = p.getByTestId('readied-lost');
    await expect(notice).toContainText('A sua ação preparada se perdeu.');
    await expectScreenPasses(p, `Preparar, o aviso de que a ação preparada se perdeu ${where}`);
    await shoot(p, 'aviso-perdida');
    await notice.getByRole('button', { name: 'Entendi' }).click();

    // A new readied attack, fired on the Capitão's turn: the readier's prompt and the master's row.
    await waitForEncounterRevision(p, await readyAttackRPC(p, campaignId, round2, 'Pensantus', 'Capitão Goblin'));
    await passTurnsToAndWait(m, campaignId, 'Capitão Goblin', [m, p]);
    await m.locator('app-readied-fold').getByRole('button', { name: 'Disparar a ação de Pensantus' }).click();
    const prompt = p.getByRole('alertdialog', { name: 'Ação preparada: atacar com Adaga' });
    await expect(prompt).toBeVisible();
    await expect(prompt.getByRole('radio', { name: /Capitão Goblin/ })).toBeChecked();
    await expectScreenPasses(p, `Preparar, o aviso do gatilho com um ataque ${where}`);
    await shoot(p, 'janela-ataque');
    const queue = m.locator('app-reaction-queue[part="rest"]');
    await expect(queue).toContainText(/Esperando Pensantus · passa sozinho em \d+ s/);
    await queue.scrollIntoViewIfNeeded();
    await expectScreenPasses(m, `Preparar, a janela do preparado na fila do mestre ${where}`);
    await shoot(m, 'janela-fila');

    // The master lets it pass: the readier reads that it closed without them.
    await queue.getByRole('button', { name: 'Deixar passar' }).click();
    await expect(prompt).toContainText('A janela fechou.');
    await expect(prompt.getByRole('button', { name: 'Fechar' })).toBeFocused();
    await expectScreenPasses(p, `Preparar, a janela que fechou sem resposta ${where}`);
    await shoot(p, 'janela-acabou');
    await prompt.getByRole('button', { name: 'Fechar' }).click();
    await expect(prompt).toHaveCount(0);

    // A readied move: the prompt asks, and "Mover agora" sends it to the map (the screens of the release are in `scanReadyMapScreens`).
    const round3 = await passTurnsToAndWait(m, campaignId, 'Pensantus', [m, p]);
    await waitForEncounterRevision(
      p,
      await readyRPC(p, 'ReadyAction', { campaignId, encounterId: round3.id, combatantId: round3.combatants.find((c) => c.label === 'Pensantus')!.id, triggerText: 'Quando o goblin recuar, corro até a porta', kind: 'READIED_KIND_MOVE' }),
    );
    await passTurnsToAndWait(m, campaignId, 'Capitão Goblin', [m, p]);
    await m.locator('app-readied-fold').getByRole('button', { name: 'Disparar a ação de Pensantus' }).click();
    const move = p.getByRole('alertdialog', { name: 'Ação preparada: mover' });
    await expect(move).toBeVisible();
    await expect(move).toContainText('Mover agora, até');
    await expectScreenPasses(p, `Preparar, o aviso do gatilho com um movimento ${where}`);
    await shoot(p, 'janela-mover');
    await move.getByRole('button', { name: 'Deixar passar' }).click();
    await expect(move).toHaveCount(0);

    // A readied spell of darts is released from the prompt (#857): the darts are shared out as on the cast screen, and "Soltar agora" waits for all three.
    const round4 = await passTurnsToAndWait(m, campaignId, 'Pensantus', [m, p]);
    await waitForEncounterRevision(p, await readySpellRPC(p, campaignId, round4, 'Pensantus', 'spell:magic-missile', 1, 'Capitão Goblin'));
    await passTurnsToAndWait(m, campaignId, 'Capitão Goblin', [m, p]);
    await m.locator('app-readied-fold').getByRole('button', { name: 'Disparar a ação de Pensantus' }).click();
    const spell = p.getByRole('alertdialog', { name: 'Soltar Mísseis Mágicos' });
    await expect(spell).toBeVisible();
    await expect(spell.getByText('Divida os 3 dardos entre os alvos')).toBeVisible();
    await expect(spell.getByRole('button', { name: 'Soltar agora' })).toHaveAttribute('aria-disabled', 'true');
    await expectScreenPasses(p, `Preparar, os dardos da magia ainda por repartir ${where}`);
    await shootReady(p, 'janela-dardos', width, colorScheme, '857');
    await spell.getByRole('button', { name: 'Pôr um dardo em Capitão Goblin' }).click();
    await spell.getByRole('button', { name: 'Pôr um dardo em Capitão Goblin' }).click();
    await spell.getByRole('button', { name: 'Pôr um dardo em Goblin 1' }).click();
    await expect(spell.getByText('3 de 3 dardos distribuídos.')).toBeVisible();
    await expect(spell.getByRole('button', { name: 'Soltar agora' })).not.toHaveAttribute('aria-disabled', 'true');
    await expectScreenPasses(p, `Preparar, os dardos da magia repartidos ${where}`);
    await shootReady(p, 'janela-dardos-repartidos', width, colorScheme, '857');
    await spell.getByRole('button', { name: 'Deixar passar' }).click();
    await expect(spell).toHaveCount(0);

    // A readied spell of one creature (#857): the creatures it reaches are a radio list inside the window's alertdialog.
    const roundOne = await passTurnsToAndWait(m, campaignId, 'Pensantus', [m, p]);
    await waitForEncounterRevision(p, await readySpellRPC(p, campaignId, roundOne, 'Pensantus', 'spell:charm-person', 1));
    await passTurnsToAndWait(m, campaignId, 'Capitão Goblin', [m, p]);
    await m.locator('app-readied-fold').getByRole('button', { name: 'Disparar a ação de Pensantus' }).click();
    const one = p.getByRole('alertdialog', { name: 'Soltar Enfeitiçar Pessoa' });
    await expect(one).toBeVisible();
    await expect(one.getByRole('radiogroup')).toBeVisible();
    await expect(one.getByRole('radio', { name: /Capitão Goblin/ })).toBeVisible();
    await expect(one.getByRole('button', { name: /^Soltar/ })).toHaveAttribute('aria-disabled', 'true');
    await expectScreenPasses(p, `Preparar, a magia de uma criatura com o alvo por escolher ${where}`);
    await shootReady(p, 'janela-criatura', width, colorScheme, '857');
    await one.locator('label', { hasText: 'Capitão Goblin' }).click();
    await expect(one.getByRole('radio', { name: /Capitão Goblin/ })).toBeChecked();
    await expectScreenPasses(p, `Preparar, a magia de uma criatura com o alvo escolhido ${where}`);
    await shootReady(p, 'janela-criatura-escolhida', width, colorScheme, '857');
    await one.getByRole('button', { name: 'Deixar passar' }).click();
    await expect(one).toHaveCount(0);

    // The same spell held with a 2nd circle slot takes two creatures: checkboxes in the window, and the master's row with the same list open.
    const roundMany = await passTurnsToAndWait(m, campaignId, 'Pensantus', [m, p]);
    await waitForEncounterRevision(p, await readySpellRPC(p, campaignId, roundMany, 'Pensantus', 'spell:charm-person', 2));
    await passTurnsToAndWait(m, campaignId, 'Capitão Goblin', [m, p]);
    await m.locator('app-readied-fold').getByRole('button', { name: 'Disparar a ação de Pensantus' }).click();
    const many = p.getByRole('alertdialog', { name: 'Soltar Enfeitiçar Pessoa' });
    await expect(many).toBeVisible();
    await expect(many.getByRole('group', { name: /Escolha até 2 alvos/ })).toBeVisible();
    await expect(many.getByRole('checkbox', { name: /Capitão Goblin/ })).toBeVisible();
    await expectScreenPasses(p, `Preparar, a magia de vários alvos com nenhum escolhido ${where}`);
    await shootReady(p, 'janela-criaturas', width, colorScheme, '857');
    await many.locator('label', { hasText: 'Capitão Goblin' }).click();
    await expect(many.getByRole('checkbox', { name: /Capitão Goblin/ })).toBeChecked();
    await expectScreenPasses(p, `Preparar, a magia de vários alvos com um escolhido ${where}`);
    await shootReady(p, 'janela-criaturas-escolhida', width, colorScheme, '857');
    const held = m.locator('app-reaction-queue[part="rest"]');
    await expect(held.getByRole('checkbox', { name: /Capitão Goblin/ })).toBeVisible();
    await expect(held.getByRole('button', { name: 'Soltar por Pensantus' })).toBeVisible();
    await held.scrollIntoViewIfNeeded();
    await expectScreenPasses(m, `Preparar, a fila do mestre com a magia preparada e a lista dos alvos aberta ${where}`);
    await shootReady(m, 'janela-fila-magia', width, colorScheme, '857');
    await held.getByRole('button', { name: 'Deixar passar' }).click();
    await expect(many).toContainText('A janela fechou.');
    await many.getByRole('button', { name: 'Fechar' }).click();
    await expect(many).toHaveCount(0);

    // A readied attack with no creature named: the master's row asks who, with the use off until he picks.
    const round5 = await passTurnsToAndWait(m, campaignId, 'Pensantus', [m, p]);
    await waitForEncounterRevision(p, await readyAttackRPC(p, campaignId, round5, 'Pensantus'));
    await passTurnsToAndWait(m, campaignId, 'Capitão Goblin', [m, p]);
    await m.locator('app-readied-fold').getByRole('button', { name: 'Disparar a ação de Pensantus' }).click();
    const who = m.locator('app-reaction-queue[part="rest"]');
    await expect(who.getByRole('radio', { name: /Capitão Goblin/ })).toBeVisible();
    await who.scrollIntoViewIfNeeded();
    await expectScreenPasses(m, `Preparar, a fila do mestre pedindo em quem o ataque preparado é feito ${where}`);
    await shoot(m, 'janela-fila-alvo');
    await who.getByRole('button', { name: 'Deixar passar' }).click();
  } finally {
    if (campaignId) {
      await endOpenSessionRPC(m, campaignId);
    }
    await master.close();
    await player.close();
  }
}

for (const [colorScheme, theme] of [
  ['light', 'claro'],
  ['dark', 'escuro'],
] as const) {
  for (const width of [390, 768, 1280]) {
    test(`as janelas e os avisos da ação preparada passam no axe e nas conferências de layout no tema ${theme}, em ${width}`, { tag: ['@a11y', '@RN-31'] }, async ({ browser }) => {
      test.setTimeout(420_000);
      await scanReadyWindowScreens(browser, colorScheme, width);
    });
  }
}

/**
 * A held spell and a held move released on the map (#857, #856, boards 857-01 to 857-09), both sides: the window with its way to the map, the
 * master's row before and while the player is on the map, the cast sheet and the Mover page in release mode, the master's own dialog and
 * page with their footer, the window a second device reads, the move that cannot be made (grappled), and the sheet that read the trigger undone.
 */
async function scanReadyMapScreens(browser: Browser, colorScheme: 'light' | 'dark', width: number): Promise<void> {
  const where = `(${colorScheme}, ${width}px)`;
  const view = { ...featViewport(width), colorScheme, both: true };
  const shoot = async (page: Page, screen: string): Promise<void> => shootReady(page, screen, width, colorScheme, '857-ready-map');

  // The spell: the window, the master's row, the map, the area, the way back and the master's dialog.
  const spell = await readyMapTable(browser, 'Acessibilidade soltar magia', 'fireball', view);
  try {
    const { m, p, campaignId } = spell;
    m.setDefaultTimeout(20_000);
    p.setDefaultTimeout(20_000);
    await fireReadied(m);
    const win = spellWindow(p);
    await expect(win).toBeVisible();
    await expect(win.getByTestId('release-to-map')).toBeVisible();
    await expectScreenPasses(p, `Soltar, a janela da magia preparada com o caminho do mapa ${where}`);
    await shoot(p, 'janela-magia');
    const queue = masterQueue(m);
    await expect(queue.locator('.btns button')).toHaveText(['Deixar passar', 'Soltar por Pensantus']);
    await queue.scrollIntoViewIfNeeded();
    await expectScreenPasses(m, `Soltar, a fila do mestre esperando o jogador ${where}`);
    await shoot(m, 'fila-espera');

    await win.getByTestId('release-to-map').click();
    const sheet = releaseSheet(p);
    await expect(sheet.getByTestId('release-band')).toBeVisible();
    await expect(sheet.getByTestId('release-wait')).toHaveText(releaseTexts.onMap);
    // The point is picked, as the board draws it: "Confirmar local" is filled.
    await pickFireballPoint(sheet);
    await expect(sheet.getByRole('button', { name: 'Confirmar local' })).toBeEnabled();
    await expectScreenPasses(p, `Soltar, o mapa da magia com a faixa da ação preparada ${where}`);
    await shoot(p, 'mapa-magia');
    await expect(queue.getByTestId('readied-wait')).toContainText(/No mapa · passa sozinho em/);
    await queue.scrollIntoViewIfNeeded();
    await expectScreenPasses(m, `Soltar, a fila do mestre com o jogador no mapa ${where}`);
    await shoot(m, 'fila-no-mapa');
    await sheet.getByRole('button', { name: releaseTexts.back, exact: true }).click();
    await expect(win).toBeVisible();

    // A second device of the player reads where the table waits while the map is open on the first.
    const area = await placeFireball(p);
    await area.locator('app-area-list li').last().scrollIntoViewIfNeeded();
    await expectScreenPasses(p, `Soltar, quem está na área da magia ${where}`);
    await shoot(p, 'area-magia');
    const other = await spell.player.newPage();
    other.setDefaultTimeout(20_000);
    await openSessionPage(other, campaignId);
    await expect(spellWindow(other).getByTestId('readied-clock')).toContainText(releaseTexts.otherDevice);
    await expectScreenPasses(other, `Soltar, a janela lida no outro aparelho ${where}`);
    await shoot(other, 'janela-outro-aparelho');
    await other.close();
    await area.getByRole('button', { name: 'Mudar o local' }).click();
    await area.getByRole('button', { name: releaseTexts.back, exact: true }).click();
    await expect(win).toBeVisible();

    // The master releases for the player: his dialog with the footer.
    await expect(queue.getByRole('button', { name: 'Soltar por Pensantus' })).toBeVisible();
    await queue.getByRole('button', { name: 'Soltar por Pensantus' }).click();
    const masterSheet = releaseSheet(m, true);
    await expect(masterSheet.getByTestId('release-foot')).toHaveText(releaseTexts.masterFoot);
    // The step the board shows: the point picked and confirmed, the map at the left and who is in the area at the right.
    await pickFireballPoint(masterSheet);
    await masterSheet.getByRole('application', { name: 'Mapa: escolha o ponto da Bola de Fogo' }).press('Enter');
    await expect(masterSheet.getByRole('heading', { name: /Quem está na área/ })).toBeVisible();
    await expect(masterSheet.getByRole('button', { name: 'Conjurar Bola de Fogo' })).toBeEnabled();
    await expectScreenPasses(m, `Soltar, a janela do mestre para a magia ${where}`);
    await shoot(m, 'mestre-magia');
    await masterSheet.getByRole('button', { name: releaseTexts.back, exact: true }).click();
    await expect(masterSheet).toHaveCount(0);
  } finally {
    await spell.done();
  }

  // The move: the window with the speed at 0 (grappled), then the Mover page of the player and of the master, and the undone trigger.
  const move = await readyMapTable(browser, 'Acessibilidade soltar movimento', 'move', view);
  try {
    const { m, p, campaignId, encounter } = move;
    m.setDefaultTimeout(20_000);
    p.setDefaultTimeout(20_000);
    await waitForEncounterRevision([m, p], await setConditionsRPC(m, campaignId, encounter, 'Pensantus', ['condition:grappled']));
    await fireReadied(m);
    const win = moveWindow(p);
    await expect(win).toBeVisible();
    await expect(win.getByTestId('release-to-map')).toHaveAttribute('aria-disabled', 'true');
    await expect(win.getByText('Condição Agarrado: o seu deslocamento é 0. Dá para deixar passar.')).toBeVisible();
    await expectScreenPasses(p, `Soltar, a janela do movimento que não dá para fazer, Agarrado ${where}`);
    await shoot(p, 'janela-mover-agarrado');
    await win.getByRole('button', { name: 'Deixar passar' }).click();
    await expect(win).toHaveCount(0);

    // The next round: free again, the move is held anew and fired.
    const freed = await setConditionsRPC(m, campaignId, await getEncounterRPC(m, campaignId), 'Pensantus', []);
    const round2 = await passTurnsToAndWait(m, campaignId, 'Pensantus', [m, p]);
    expect(freed.id).toBe(round2.id);
    await expect(p.getByRole('heading', { name: 'Sua vez, Pensantus' })).toBeVisible();
    await waitForEncounterRevision(
      p,
      await readyRPC(p, 'ReadyAction', { campaignId, encounterId: round2.id, combatantId: round2.combatants.find((c) => c.label === 'Pensantus')!.id, triggerText: goblinTrigger, kind: 'READIED_KIND_MOVE' }),
    );
    await passTurnsToAndWait(m, campaignId, 'Capitão Goblin', [m, p]);
    await fireReadied(m);
    await expect(win).toBeVisible();
    await expect(win.getByTestId('release-map-notice')).toBeVisible();
    await expectScreenPasses(p, `Soltar, a janela do movimento preparado ${where}`);
    await shoot(p, 'janela-mover');
    const queue = masterQueue(m);
    await expect(queue.locator('.btns button')).toHaveText(['Deixar passar', 'Mover por Pensantus']);
    await queue.scrollIntoViewIfNeeded();
    await expectScreenPasses(m, `Soltar, a fila do mestre com o movimento preparado ${where}`);
    await shoot(m, 'fila-mover');

    await win.getByTestId('release-to-map').click();
    await expect(p.getByRole('heading', { name: 'Mover Pensantus' })).toBeVisible();
    await expect(p.getByTestId('release-note')).toBeVisible();
    // A square picked, as the board draws it: the cost card, the legend and the nudge buttons in view.
    await tapSquare(p, mapSquares.Pensantus[0] + 2, mapSquares.Pensantus[1]);
    await expect(p.locator('app-move-status .status__title')).toHaveText('Mover 3,0 m');
    await scrollToLegend(p);
    await expectScreenPasses(p, `Soltar, a página de movimento do jogador ${where}`);
    await shoot(p, 'mover-jogador');

    // The master undoes the trigger with the page open: the page says so and leaves with "Voltar à sessão".
    await undoFire(m, campaignId);
    await expect(p.getByTestId('release-gone')).toContainText('O mestre desfez o gatilho');
    await expectScreenPasses(p, `Soltar, a página de movimento depois que o mestre desfez o gatilho ${where}`);
    await shoot(p, 'mover-desfeito');
    await p.getByTestId('release-done').click();

    // The master's own page for the player's move, with the footer.
    await fireReadied(m);
    await expect(moveWindow(p)).toBeVisible();
    await masterQueue(m).getByRole('button', { name: 'Mover por Pensantus' }).click();
    await expect(m.getByTestId('release-foot')).toHaveText(releaseTexts.masterFoot);
    await tapSquare(m, mapSquares.Pensantus[0] + 2, mapSquares.Pensantus[1]);
    await expect(m.locator('app-move-status .status__title')).toHaveText('Mover 3,0 m');
    await scrollToLegend(m);
    await expectScreenPasses(m, `Soltar, a página de movimento do mestre ${where}`);
    await shoot(m, 'mover-mestre');
    await m.getByRole('button', { name: releaseTexts.back, exact: true }).click();
  } finally {
    await move.done();
  }
}

for (const [colorScheme, theme] of [
  ['light', 'claro'],
  ['dark', 'escuro'],
] as const) {
  for (const width of [390, 768, 1280]) {
    test(`soltar a ação preparada no mapa passa no axe e nas conferências de layout no tema ${theme}, em ${width}`, { tag: ['@a11y', '@RN-31'] }, async ({ browser }) => {
      test.setTimeout(600_000);
      await scanReadyMapScreens(browser, colorScheme, width);
    });
  }
}

/** No two of the footer's parts (its line and its buttons) stand over each other. */
async function expectFooterApart(sheet: Locator): Promise<void> {
  const parts = await sheet.locator('.foot > *').all();
  const boxes = await Promise.all(parts.map(async (part) => (await part.boundingBox())!));
  expect(boxes.length).toBeGreaterThanOrEqual(3);
  for (const [i, a] of boxes.entries()) {
    for (const b of boxes.slice(i + 1)) {
      const apart = a.x + a.width <= b.x + 1 || b.x + b.width <= a.x + 1 || a.y + a.height <= b.y + 1 || b.y + b.height <= a.y + 1;
      expect(apart, 'two parts of the footer overlap').toBe(true);
    }
  }
}

/** The master releases a player's Sono on the map (#938): the two ways, then the typed sum. */
async function scanReadyMapPoolScreens(browser: Browser, colorScheme: 'light' | 'dark', width: number): Promise<void> {
  const where = `(${colorScheme}, ${width}px)`;
  const view = { ...featViewport(width), colorScheme, both: true };
  const table = await readyMapTable(browser, 'Acessibilidade soltar Sono do mestre', 'sleep', view);
  try {
    const { m } = table;
    m.setDefaultTimeout(20_000);
    await fireReadied(m);
    await masterQueue(m).getByRole('button', { name: 'Soltar por Pensantus' }).click();
    const sheet = releaseSheet(m, true, 'Sono');
    await pickSleepPoint(sheet);
    const type = sheet.getByRole('button', { name: 'Digitar por Pensantus' });
    await type.scrollIntoViewIfNeeded();
    await expectFooterApart(sheet);
    await expectScreenPasses(m, `Soltar, os dois jeitos do Sono pelo mestre ${where}`);
    await shootReady(m, 'mestre-sono-jeitos', width, colorScheme, '938');
    await type.click();
    await sheet.getByLabel(/Role 5d8 para Sono/).fill('23');
    await sheet.getByRole('button', { name: 'Confirmar 23' }).scrollIntoViewIfNeeded();
    await expectFooterApart(sheet);
    await expectScreenPasses(m, `Soltar, a soma do Sono digitada pelo mestre ${where}`);
    await shootReady(m, 'mestre-sono-soma', width, colorScheme, '938');
  } finally {
    await table.done();
  }
}

for (const [colorScheme, theme] of [
  ['light', 'claro'],
  ['dark', 'escuro'],
] as const) {
  for (const width of [390, 768, 1280]) {
    test(`o mestre solta o Sono do jogador no mapa passa no axe e nas conferências de layout no tema ${theme}, em ${width}`, { tag: ['@a11y', '@RN-31', '@RN-18'] }, async ({ browser }) => {
      test.setTimeout(600_000);
      await scanReadyMapPoolScreens(browser, colorScheme, width);
    });
  }
}

/**
 * The other states of the release on the map (#857, boards 857-07 to 857-09): the cast sheet and the master's dialog when the window went away
 * under them, the typed roll and the result with "Voltar à sessão", the Mover page that something blocks, and the window that passed by itself.
 * The wall (Muralha de Fogo) and the direction (Mãos Flamejantes) releases (cards 3 and 4) are here too: the map's picker of each, with its start or aim chosen.
 */
async function scanReadyMapEndScreens(browser: Browser, colorScheme: 'light' | 'dark', width: number): Promise<void> {
  const where = `(${colorScheme}, ${width}px)`;
  const view = { ...featViewport(width), colorScheme, both: true };
  const shoot = async (page: Page, screen: string): Promise<void> => shootReady(page, screen, width, colorScheme, '857-ready-map');

  // The window the player leaves alone is fired first and looked at last: the server passes it while the other states are scanned.
  const alone = await readyMapTable(browser, 'Acessibilidade soltar sozinho', 'fireball', view);
  try {
    const { m, p } = alone;
    p.setDefaultTimeout(20_000);
    await fireReadied(m);
    const win = spellWindow(p);
    await expect(win).toBeVisible();

    await scanReadyMapOtherEndStates(browser, view, where, shoot);

    // Passed by the server 32 s after it opened, by its own clock: the longer wait is for a run that reaches here before that.
    await expect(win).toContainText(/Passou sozinho: você não respondeu em 30 s\./, { timeout: 45_000 });
    await expectScreenPasses(p, `Soltar, a janela que passou sozinha ${where}`);
    await shoot(p, 'janela-passou-sozinha');
  } finally {
    await alone.done();
  }
}

/** The states of `scanReadyMapEndScreens` other than the window that passed by itself, each on a table of its own. */
async function scanReadyMapOtherEndStates(
  browser: Browser,
  view: NonNullable<Parameters<typeof readyMapTable>[3]>,
  where: string,
  shoot: (page: Page, screen: string) => Promise<void>,
): Promise<void> {
  // The window goes away under the open screens: the trigger undone under the player's sheet, and the player letting it pass under the master's dialog.
  const gone = await readyMapTable(browser, 'Acessibilidade soltar desfeito', 'fireball', view);
  try {
    const { m, p, campaignId } = gone;
    m.setDefaultTimeout(20_000);
    p.setDefaultTimeout(20_000);
    await fireReadied(m);
    await spellWindow(p).getByTestId('release-to-map').click();
    const sheet = releaseSheet(p);
    await expect(sheet).toBeVisible();
    await undoFire(m, campaignId);
    await expect(sheet.getByTestId('release-gone')).toContainText(releaseTexts.undone);
    await expectScreenPasses(p, `Soltar, a folha da magia depois que o mestre desfez o gatilho ${where}`);
    await shoot(p, 'folha-desfeita');
    await sheet.getByTestId('release-done').click();
    await expect(sheet).toHaveCount(0);

    await fireReadied(m);
    await expect(spellWindow(p)).toBeVisible();
    await masterQueue(m).getByRole('button', { name: 'Soltar por Pensantus' }).click();
    const masterSheet = releaseSheet(m, true);
    await expect(masterSheet).toBeVisible();
    await spellWindow(p).getByRole('button', { name: 'Deixar passar' }).click();
    await expect(masterSheet.getByTestId('release-gone')).toBeVisible();
    await expectScreenPasses(m, `Soltar, a janela do mestre depois que a janela da magia fechou ${where}`);
    await shoot(m, 'mestre-fechou');
    await masterSheet.getByTestId('release-done').click();
    await expect(masterSheet).toHaveCount(0);
  } finally {
    await gone.done();
  }

  // The cast: the typed roll of the damage, then the result and its way back to the session.
  const cast = await readyMapTable(browser, 'Acessibilidade soltar conjurar', 'fireball', view);
  try {
    const { m, p } = cast;
    m.setDefaultTimeout(20_000);
    p.setDefaultTimeout(20_000);
    await fireReadied(m);
    const sheet = await placeFireball(p);
    await sheet.getByRole('button', { name: 'Conjurar Bola de Fogo' }).click();
    // The dialog is named by its title on a wide screen and keeps "Soltar Bola de Fogo" in the phone's sheet: it is found by what it shows.
    const result = p.getByRole('dialog').filter({ has: p.getByRole('heading', { name: 'Bola de Fogo conjurada' }) });
    await expect(result).toBeVisible();
    await result.getByRole('button', { name: 'Digitar o resultado' }).click();
    await result.getByLabel(/Role 8d6/).fill('28');
    await expectScreenPasses(p, `Soltar, o dado da Bola de Fogo digitado ${where}`);
    await shoot(p, 'dado-digitado');
    await result.getByRole('button', { name: 'Confirmar 28' }).click();
    await expect(result.getByRole('button', { name: releaseTexts.done })).toBeVisible();
    await expectScreenPasses(p, `Soltar, o resultado da Bola de Fogo com a volta à sessão ${where}`);
    await shoot(p, 'resultado');
    await result.getByRole('button', { name: releaseTexts.done }).click();
    await expect(result).toHaveCount(0);
  } finally {
    await cast.done();
  }

  // The move that something blocks: the page stays open with its notice.
  const blocked = await readyMapTable(browser, 'Acessibilidade soltar barrado', 'move', { ...view, blocker: true });
  try {
    const { m, p, encounter } = blocked;
    m.setDefaultTimeout(20_000);
    p.setDefaultTimeout(20_000);
    const at = encounter.combatants.find((c) => c.label === 'Pensantus')!;
    await fireReadied(m);
    await moveWindow(p).getByTestId('release-to-map').click();
    await expect(p.getByRole('heading', { name: 'Mover Pensantus' })).toBeVisible();
    await tapSquare(p, (at.col ?? 0) + 2, at.row ?? 0);
    await p.getByRole('button', { name: 'Mover para cá' }).click();
    await expect(p.locator('.mr-notice--danger')).toContainText('Algo bloqueia o caminho: nada foi gasto. Escolha outro quadrado.');
    await expectScreenPasses(p, `Soltar, a página de movimento com algo no caminho ${where}`);
    await shoot(p, 'mover-bloqueado');
  } finally {
    await blocked.done();
  }

  // The pickers of the other kinds of spell: a wall (its start chosen) and a direction (its aim chosen), each released from the window.
  for (const held of ['wall', 'direction'] as const) {
    const { name } = heldSpell[held];
    const table = await readyMapTable(browser, `Acessibilidade soltar ${held}`, held, view);
    try {
      const { m, p } = table;
      m.setDefaultTimeout(20_000);
      p.setDefaultTimeout(20_000);
      await fireReadied(m);
      await spellWindow(p, name).getByTestId('release-to-map').click();
      const sheet = releaseSheet(p, false, name);
      await expect(sheet.getByTestId('release-band')).toBeVisible();
      const map = sheet.getByRole('application', { name: /^Mapa: escolha/ });
      await expect(map).toBeFocused();
      if (held === 'wall') {
        await tapWallSquare(map, 6, 5);
        await expect(sheet.getByText(/Começo marcado/)).toBeVisible();
      } else {
        await map.press('ArrowRight');
      }
      await expectScreenPasses(p, `Soltar, o mapa ${held === 'wall' ? 'da muralha' : 'da direção'} com a faixa da ação preparada ${where}`);
      await shoot(p, held === 'wall' ? 'mapa-muralha' : 'mapa-direcao');
    } finally {
      await table.done();
    }
  }
}

for (const [colorScheme, theme] of [
  ['light', 'claro'],
  ['dark', 'escuro'],
] as const) {
  for (const width of [390, 768, 1280]) {
    test(`soltar a ação preparada no mapa, os outros estados, passa no axe e nas conferências de layout no tema ${theme}, em ${width}`, { tag: ['@a11y', '@RN-31'] }, async ({ browser }) => {
      test.setTimeout(600_000);
      await scanReadyMapEndScreens(browser, colorScheme, width);
    });
  }
}

/**
 * The kinds of release the other scans do not reach (#857): a spell placed around the caster, the same with the longest spell name and a
 * long creature name (the window, the cast sheet's band and the master's dialog title at the phone's width), a spell that stays on its
 * caster, and an area spell in a combat with no map, which the window releases from a list of creatures.
 */
async function scanReadyMapKindsScreens(browser: Browser, colorScheme: 'light' | 'dark', width: number): Promise<void> {
  const where = `(${colorScheme}, ${width}px)`;
  const view = { ...featViewport(width), colorScheme, both: true };
  const shoot = async (page: Page, screen: string): Promise<void> => shootReady(page, screen, width, colorScheme, '857-ready-map');

  // Around the caster: the map shows who is in the area and asks no point.
  const around = await readyMapTable(browser, 'Acessibilidade soltar ao redor', 'around', view);
  try {
    const { m, p } = around;
    m.setDefaultTimeout(20_000);
    p.setDefaultTimeout(20_000);
    await fireReadied(m);
    const win = spellWindow(p, heldSpell.around.name);
    await expect(win.getByTestId('release-map-notice')).toContainText('Ela age ao redor de você: o mapa mostra quem está na área.');
    await expectScreenPasses(p, `Soltar, a janela da magia ao redor de quem conjura ${where}`);
    await shoot(p, 'janela-ao-redor');
    await win.getByTestId('release-to-map').click();
    const sheet = releaseSheet(p, false, heldSpell.around.name);
    await expect(sheet.getByTestId('release-band')).toBeVisible();
    await expectScreenPasses(p, `Soltar, o mapa da magia ao redor de quem conjura ${where}`);
    await shoot(p, 'mapa-ao-redor');
  } finally {
    await around.done();
  }

  // The longest spell name and a long creature name: the window, the cast sheet's band and the master's dialog title at the phone's width.
  const long = await readyMapTable(browser, 'Acessibilidade soltar nomes longos', 'long', { ...view, reactor: longReactor });
  try {
    const { m, p } = long;
    m.setDefaultTimeout(20_000);
    p.setDefaultTimeout(20_000);
    await fireReadied(m, longReactor);
    const win = spellWindow(p, heldSpell.long.name);
    await expect(win.getByTestId('release-to-map')).toBeVisible();
    await expectScreenPasses(p, `Soltar, a janela com o nome longo da magia e da criatura ${where}`);
    await shoot(p, 'janela-nomes-longos');
    const queue = masterQueue(m);
    await queue.getByRole('button', { name: `Soltar por ${longReactor}` }).click();
    const masterSheet = releaseSheet(m, true, heldSpell.long.name, longReactor);
    await expect(masterSheet.getByTestId('release-band')).toBeVisible();
    await expectScreenPasses(m, `Soltar, o diálogo do mestre com o nome longo da magia e da criatura ${where}`);
    await shoot(m, 'mestre-nomes-longos');
    await masterSheet.getByRole('button', { name: releaseTexts.back, exact: true }).click();
    await win.getByTestId('release-to-map').click();
    const sheet = releaseSheet(p, false, heldSpell.long.name);
    await expect(sheet.getByTestId('release-band')).toBeVisible();
    await expectScreenPasses(p, `Soltar, o mapa com o nome longo da magia e da criatura ${where}`);
    await shoot(p, 'mapa-nomes-longos');
  } finally {
    await long.done();
  }

  // A spell that stays on its caster: the window releases it at once, with no way to the map.
  const self = await readyMapTable(browser, 'Acessibilidade soltar so em quem conjura', 'self', view);
  try {
    const { m, p } = self;
    m.setDefaultTimeout(20_000);
    p.setDefaultTimeout(20_000);
    await fireReadied(m);
    const win = spellWindow(p, heldSpell.self.name);
    await expect(win).toBeVisible();
    await expect(win.getByTestId('release-to-map')).toHaveCount(0);
    // The button that releases is on once the window has read what the spell asks.
    await expect(win.locator('.pair__btn').last()).toBeEnabled();
    await expectScreenPasses(p, `Soltar, a janela da magia que fica em quem conjura ${where}`);
    await shoot(p, 'janela-so-em-quem-conjura');
  } finally {
    await self.done();
  }

  // An area with no map: the window lists the creatures to pick.
  const sleep = await readyMapTable(browser, 'Acessibilidade soltar sem mapa', 'sleep', { ...view, theatre: true });
  try {
    const { m, p } = sleep;
    m.setDefaultTimeout(20_000);
    p.setDefaultTimeout(20_000);
    await fireReadied(m);
    const win = spellWindow(p, heldSpell.sleep.name);
    await expect(win).toBeVisible();
    await expect(win.getByTestId('release-to-map')).toHaveCount(0);
    // The button that releases is on once the window has read what the spell asks.
    await expect(win.locator('.pair__btn').last()).toBeEnabled();
    await expectScreenPasses(p, `Soltar, a janela da área sem mapa com a lista das criaturas ${where}`);
    await shoot(p, 'janela-sem-mapa');
  } finally {
    await sleep.done();
  }
}

for (const [colorScheme, theme] of [
  ['light', 'claro'],
  ['dark', 'escuro'],
] as const) {
  for (const width of [390, 768, 1280]) {
    test(`soltar a ação preparada, os outros tipos de magia, passa no axe e nas conferências de layout no tema ${theme}, em ${width}`, { tag: ['@a11y', '@RN-31'] }, async ({ browser }) => {
      test.setTimeout(600_000);
      await scanReadyMapKindsScreens(browser, colorScheme, width);
    });
  }
}

/**
 * The release the server refuses, and the master's states of the window that went away (#857, S1 and S3): a cast sent after the window
 *closed, while the screen (its live updates held) still shows it open, reads the gone state. The master's REACTION_USED refusal is left
 * out: the server closes the window the moment the reaction is spent (reason `reaction_spent`), so no call can reach it with the window open. The master's dialog after the trigger was undone and the Mover page after the window closed say it in the master's words.
 */
async function scanReadyMapRefusedScreens(browser: Browser, colorScheme: 'light' | 'dark', width: number): Promise<void> {
  const where = `(${colorScheme}, ${width}px)`;
  const view = { ...featViewport(width), colorScheme, both: true };
  const shoot = async (page: Page, screen: string): Promise<void> => shootReady(page, screen, width, colorScheme, '857-ready-map');
  const castRefused = (page: Page): Promise<unknown> => page.waitForResponse((r) => r.url().endsWith('/meurpg.play.v1.CombatService/CastSpell') && !r.ok());

  // The player's sheet: the window closes (the master lets it pass) while the sheet, which heard nothing, still shows it open; the cast is refused as closed.
  const player = await readyMapTable(browser, 'Acessibilidade soltar recusado jogador', 'fireball', view);
  try {
    const { m, p } = player;
    m.setDefaultTimeout(20_000);
    p.setDefaultTimeout(20_000);
    await fireReadied(m);
    const sheet = await placeFireball(p);
    const thaw = await freezeLiveUpdates(p);
    await masterQueue(m).getByRole('button', { name: 'Deixar passar' }).click();
    await expect(spellWindow(p)).toHaveCount(0);
    await expect(sheet.getByTestId('release-gone')).toHaveCount(0);
    const refused = castRefused(p);
    await sheet.getByRole('button', { name: 'Conjurar Bola de Fogo' }).click();
    await refused;
    // The map goes at once; it says what became of the window only once the page hears the table again (the pass, not the undone trigger).
    await expect(sheet.getByRole('button', { name: releaseTexts.done })).toBeVisible();
    await expect(sheet.getByTestId('release-gone')).toHaveCount(0);
    await thaw();
    await expect(sheet.getByTestId('release-gone')).toContainText(releaseTexts.passed);
    await expectScreenPasses(p, `Soltar, a folha da magia quando o servidor recusa a soltura como janela fechada ${where}`);
    await shoot(p, 'folha-recusada');
  } finally {
    await player.done();
  }

  // The master's dialog: the player lets the window pass; the master's cast is refused as closed.
  const closed = await readyMapTable(browser, 'Acessibilidade soltar recusado mestre', 'fireball', view);
  try {
    const { m, p } = closed;
    m.setDefaultTimeout(20_000);
    p.setDefaultTimeout(20_000);
    await fireReadied(m);
    await expect(spellWindow(p)).toBeVisible();
    await masterQueue(m).getByRole('button', { name: 'Soltar por Pensantus' }).click();
    const sheet = releaseSheet(m, true);
    await pickFireballPoint(sheet);
    await sheet.getByRole('application', { name: 'Mapa: escolha o ponto da Bola de Fogo' }).press('Enter');
    await expect(sheet.getByRole('heading', { name: /Quem está na área/ })).toBeFocused();
    const thaw = await freezeLiveUpdates(m);
    await spellWindow(p).getByRole('button', { name: 'Deixar passar' }).click();
    await expect(spellWindow(p)).toHaveCount(0);
    await expect(sheet.getByTestId('release-gone')).toHaveCount(0);
    const refused = castRefused(m);
    await sheet.getByRole('button', { name: /^Conjurar Bola de Fogo/ }).click();
    await refused;
    await expect(sheet.getByRole('button', { name: releaseTexts.done })).toBeVisible();
    await expect(sheet.getByTestId('release-gone')).toHaveCount(0);
    await thaw();
    await expect(sheet.getByTestId('release-gone')).toContainText(releaseTexts.passed);
    await expectScreenPasses(m, `Soltar, a janela do mestre quando o servidor recusa a soltura como janela fechada ${where}`);
    await shoot(m, 'mestre-recusada');
  } finally {
    await closed.done();
  }

  // The master's dialog after the master undid the trigger itself.
  const undone = await readyMapTable(browser, 'Acessibilidade soltar mestre desfez', 'fireball', view);
  try {
    const { m, p, campaignId } = undone;
    m.setDefaultTimeout(20_000);
    p.setDefaultTimeout(20_000);
    await fireReadied(m);
    await expect(spellWindow(p)).toBeVisible();
    await masterQueue(m).getByRole('button', { name: 'Soltar por Pensantus' }).click();
    const sheet = releaseSheet(m, true);
    await expect(sheet).toBeVisible();
    await undoFire(m, campaignId);
    await expect(sheet.getByTestId('release-gone')).toBeVisible();
    await expectScreenPasses(m, `Soltar, a janela do mestre depois que o gatilho foi desfeito ${where}`);
    await shoot(m, 'mestre-desfeito');
  } finally {
    await undone.done();
  }

  // The Mover page of the master after the window closed.
  const move = await readyMapTable(browser, 'Acessibilidade soltar mover mestre fechou', 'move', view);
  try {
    const { m, p } = move;
    m.setDefaultTimeout(20_000);
    p.setDefaultTimeout(20_000);
    await fireReadied(m);
    await expect(moveWindow(p)).toBeVisible();
    await masterQueue(m).getByRole('button', { name: 'Mover por Pensantus' }).click();
    await expect(m.getByTestId('release-foot')).toHaveText(releaseTexts.masterFoot);
    await moveWindow(p).getByRole('button', { name: 'Deixar passar' }).click();
    await expect(m.getByTestId('release-gone')).toBeVisible();
    await expectScreenPasses(m, `Soltar, a página de movimento do mestre depois que a janela fechou ${where}`);
    await shoot(m, 'mestre-mover-fechou');
  } finally {
    await move.done();
  }
}

for (const [colorScheme, theme] of [
  ['light', 'claro'],
  ['dark', 'escuro'],
] as const) {
  for (const width of [390, 768, 1280]) {
    test(`soltar a ação preparada no mapa, a soltura recusada e os estados do mestre, passa no axe e nas conferências de layout no tema ${theme}, em ${width}`, { tag: ['@a11y', '@RN-31'] }, async ({ browser }) => {
      test.setTimeout(900_000);
      await scanReadyMapRefusedScreens(browser, colorScheme, width);
    });
  }
}

/**
 * Step 2 of a readied action's window (#938, boards 938-01 to 938-04 and 938-06) at a table of physical dice: the d20, the pair, the
 * pool, the rays and Bênção's d4, a number out of range, the server's refusal, the other device, the wait for other reactions, the hit
 * with its damage and the miss.
 */
interface RollScreens {
  readonly m: Page;
  readonly p: Page;
  readonly player: BrowserContext;
  readonly campaignId: string;
  readonly scan: (page: Page, state: string, words: string) => Promise<void>;
}

/** One table per case, in its own contexts: `run` reads it, then the session ends. */
async function rollCase(browser: Browser, colorScheme: 'light' | 'dark', width: number, c: Omit<FiredCase, 'physical'>, run: (s: RollScreens) => Promise<void>): Promise<void> {
  const viewport = featViewport(width);
  const master = await browser.newContext({ storageState: authStatePath('Mestre Teste'), colorScheme, viewport, ...featShotScale });
  const player = await browser.newContext({ storageState: authStatePath('Jogador Teste'), colorScheme, viewport, ...featShotScale });
  const m = await master.newPage();
  const p = await player.newPage();
  m.setDefaultTimeout(20_000);
  p.setDefaultTimeout(20_000);
  let campaignId = '';
  try {
    await m.goto('/');
    await p.goto('/');
    ({ campaignId } = await fireReadiedCase(m, p, 'Acessibilidade rolar ao soltar', { ...c, physical: true }));
    const scan = async (page: Page, state: string, words: string): Promise<void> => {
      await expectScreenPasses(page, `Rolar ao soltar, ${words} (${colorScheme}, ${width}px)`);
      await shootReady(page, state, width, colorScheme, '938');
    };
    await run({ m, p, player, campaignId, scan });
  } finally {
    if (campaignId) {
      await endOpenSessionRPC(m, campaignId);
    }
    await master.close();
    await player.close();
  }
}

const heldDagger: Omit<FiredCase, 'physical'> = { held: { kind: 'attack' }, target: 'Capitão Goblin', squares: adjacentSquares };
const answerRoute = '**/meurpg.play.v1.CombatService/AnswerReaction';

/** The window at step 2 of the held dagger. */
async function daggerStep(p: Page): Promise<Locator> {
  const prompt = p.getByRole('alertdialog', { name: 'Ação preparada: atacar com Adaga' });
  await prompt.getByRole('button', { name: 'Atacar o Capitão Goblin' }).click();
  await expect(prompt.getByTestId('readied-clock')).toContainText('Você está rolando');
  return prompt;
}

/** "Voltar" and the confirm button stand side by side inside the footer, neither over the other, and the clock's sentence wraps in it. */
async function expectFootInside(prompt: Locator): Promise<void> {
  const foot = prompt.locator('app-roll-picker .actions');
  const [box, back, confirm] = await Promise.all([foot, foot.getByRole('button', { name: 'Voltar' }), foot.getByRole('button', { name: /^Confirmar/ })].map(async (el) => (await el.boundingBox())!));
  expect(back.x + back.width, '"Voltar" ends before the confirm button').toBeLessThanOrEqual(confirm.x);
  expect(confirm.x + confirm.width, 'the confirm button is inside the footer').toBeLessThanOrEqual(box.x + box.width + 1);
  expect(await foot.evaluate((el) => el.scrollWidth - el.clientWidth), 'nothing sticks out of the footer').toBeLessThanOrEqual(0);
}

async function scanWeaponRollScreens(browser: Browser, colorScheme: 'light' | 'dark', width: number): Promise<void> {
  // One d20: the field, out of range, the refusal, the other device and the miss.
  await rollCase(browser, colorScheme, width, heldDagger, async ({ p, player, campaignId, scan }) => {
    const prompt = await daggerStep(p);
    const field = prompt.getByLabel(/Role 1d20 para Adaga/);
    await expectFootInside(prompt);
    await scan(p, 'passo-d20', 'o passo do d20');
    await field.fill('23');
    await expect(prompt).toContainText('Digite um número de 1 a 20');
    await expectFootInside(prompt);
    await expect(prompt.getByRole('button', { name: 'Confirmar', exact: true })).toHaveAttribute('aria-disabled', 'true');
    await scan(p, 'numero-fora', 'o número fora da faixa');

    await p.route(answerRoute, (route) => route.fulfill({ status: 503, contentType: 'application/json', body: JSON.stringify({ code: 'unavailable', message: 'sem resposta' }) }));
    await field.fill('14');
    await prompt.getByRole('button', { name: 'Confirmar 14' }).click();
    await expect(prompt.getByRole('alert')).toContainText('Não deu para responder à reação');
    await scan(p, 'recusa', 'a recusa do servidor');
    await p.unroute(answerRoute);

    const other = await player.newPage();
    other.setDefaultTimeout(20_000);
    await openSessionPage(other, campaignId);
    await expect(other.getByTestId('readied-clock')).toContainText('Você está rolando em outro aparelho.');
    // The use button turns on when the targets arrive, which can be after the clock: the scan reads it at rest.
    await expect(other.getByRole('button', { name: 'Atacar o Capitão Goblin' })).not.toHaveAttribute('aria-disabled', 'true');
    await scan(other, 'outro-aparelho', 'o outro aparelho');
    await other.close();

    await field.fill('1');
    await prompt.getByRole('button', { name: 'Confirmar 1' }).click();
    await expect(prompt.locator('app-attack-result .pill')).toContainText('Errou');
    await expect(prompt.getByRole('button', { name: 'Voltar à sessão' })).toBeVisible();
    await scan(p, 'errou', 'o ataque errado');
  });

  // With Bênção: the d4 above the d20, then the hit with its damage owed and rolled.
  await rollCase(browser, colorScheme, width, { ...heldDagger, bless: true }, async ({ p, scan }) => {
    const prompt = await daggerStep(p);
    await prompt.getByLabel('Resultado do d4 (Bênção)').fill('3');
    await prompt.getByLabel(/Role 1d20 para Adaga/).fill('20');
    await expect(prompt.getByRole('button', { name: /^Confirmar \d+$/ })).not.toHaveAttribute('aria-disabled', 'true');
    await expectFootInside(prompt);
    await scan(p, 'passo-bencao', 'o d20 com o d4 da Bênção');
    await prompt.getByRole('button', { name: /^Confirmar \d+$/ }).click();
    await expect(prompt.locator('app-attack-result .pill')).toHaveText(/Crítico\s*$/);
    await prompt.getByLabel(/para o dano/).fill('5');
    await scan(p, 'acertou-dano', 'o acerto com o dano por rolar');
    await prompt.getByRole('button', { name: /^Confirmar \d+$/ }).click();
    await expect(prompt.getByRole('button', { name: 'Voltar à sessão' })).toBeVisible();
    await scan(p, 'dano-rolado', 'o dano rolado');
  });

  // Disadvantage: the pair, then the roll that waits for other reactions (the server's answer is stood in for).
  await rollCase(browser, colorScheme, width, { ...heldDagger, conditions: ['condition:poisoned'] }, async ({ p, campaignId, scan }) => {
    const prompt = await daggerStep(p);
    await prompt.getByLabel('Primeiro d20').fill('17');
    await prompt.getByLabel('Segundo d20').fill('8');
    await expect(prompt).toContainText('Desvantagem');
    await scan(p, 'passo-par', 'o par de d20 com desvantagem');
    const encounter = await getEncounterRPC(p, campaignId);
    await p.route(answerRoute, (route) => route.fulfill({ contentType: 'application/json', body: heldUseAnswer(encounter) }));
    await prompt.getByRole('button', { name: 'Confirmar', exact: true }).click();
    await expect(prompt).toContainText('A sua jogada espera as reações de outros.');
    await scan(p, 'esperando', 'a espera pelas reações de outros');
    await p.unroute(answerRoute);
  });
}

async function scanSpellRollScreens(browser: Browser, colorScheme: 'light' | 'dark', width: number): Promise<void> {
  const rays: Omit<FiredCase, 'physical'> = { build: { ...pensantus, level: 3 }, sheet: raysKit, held: { kind: 'spell', key: 'spell:scorching-ray', slot: 2 }, squares: rangedSquares };
  await rollCase(browser, colorScheme, width, rays, async ({ p, scan }) => {
    const prompt = p.getByRole('alertdialog', { name: 'Soltar Raio Ardente' });
    for (const who of ['Capitão Goblin', 'Goblin 1', 'Goblin 2']) {
      await prompt.getByRole('button', { name: `Pôr um raio em ${who}` }).click();
    }
    await prompt.getByRole('button', { name: 'Soltar agora' }).click();
    const rows = prompt.getByRole('list', { name: 'O d20 de cada raio' }).getByRole('listitem');
    await expect(rows).toHaveCount(3);
    await scan(p, 'passo-raios', 'o d20 de cada raio');
    if (width === 390) {
      // "Voltar" and the confirm button side by side, the same height, the confirm's words on one line.
      const confirm = prompt.getByRole('button', { name: 'Confirmar os 3 raios' });
      for (const button of [prompt.getByRole('button', { name: 'Voltar' }), confirm]) {
        expect((await button.boundingBox())?.height).toBe(48);
      }
      expect(await confirm.locator('.mdc-button__label').evaluate((label) => label.getClientRects().length)).toBe(1);
    }
    // Each field by its whole name: a row's text ("Capitão Goblin" and "20 + 6") can read as another ray's target.
    const d20Of = (ray: number, who: string): Locator => prompt.getByRole('textbox', { name: `d20 do raio ${ray}, ${who}`, exact: true });
    await d20Of(1, 'Capitão Goblin').fill('20');
    await d20Of(2, 'Goblin 1').fill('24');
    await expect(prompt).toContainText('Faltam o d20 do raio 2 e o do raio 3.');
    await scan(p, 'raios-fora', 'um raio fora da faixa e outro por digitar');
    await d20Of(2, 'Goblin 1').fill('1');
    await d20Of(3, 'Goblin 2').fill('20');
    await prompt.getByRole('button', { name: 'Confirmar os 3 raios' }).click();
    await expect(prompt).toContainText('Dano em Capitão Goblin.');
    await scan(p, 'raios-resultado', 'o resultado dos raios com o dano por rolar');
  });

  // A pool of dice (Sono), in a combat with no map.
  const sleep: Omit<FiredCase, 'physical'> = { held: { kind: 'spell', key: 'spell:sleep', slot: 1 }, theatre: true };
  await rollCase(browser, colorScheme, width, sleep, async ({ p, scan }) => {
    const prompt = p.getByRole('alertdialog', { name: 'Soltar Sono' });
    await prompt.locator('label', { hasText: 'Capitão Goblin' }).click();
    await prompt.getByRole('button', { name: 'Soltar agora' }).click();
    await prompt.getByLabel(/Role 5d8 para Sono/).fill('23');
    await scan(p, 'passo-soma', 'a soma dos dados do Sono');
    await prompt.getByRole('button', { name: 'Confirmar 23' }).click();
    await expect(prompt.locator('app-cast-result')).toContainText('Sua rolagem');
    await expect(prompt.getByRole('button', { name: 'Voltar à sessão' })).toBeVisible();
    await scan(p, 'soma-resultado', 'o resultado do Sono');
  });
}

/** The master's "Atacar por Pensantus", once the list of creatures answered and the button is on. */
async function openMasterStep(queue: Locator, use = 'Atacar por Pensantus'): Promise<Locator> {
  const button = queue.getByRole('button', { name: use });
  await expect(button).not.toHaveClass(/btn--off/);
  await button.click();
  const step = queue.getByTestId('master-step');
  await expect(step.getByRole('button', { name: 'Digitar por Pensantus' })).toBeVisible();
  return step;
}

/** The icon of the phone bar's chip keeps its 14 px beside a note of two lines. */
async function expectChipIconWhole(m: Page): Promise<void> {
  const icon = m.locator('.phone__bar > .mr-tag mat-icon');
  expect((await icon.boundingBox())!.width).toBeGreaterThanOrEqual(13.5);
}

/** "Pensantus rola o dado · passa sozinho em 1 min 48 s" takes at most two lines of 18px in the phone bar's chip (with its padding and border). */
async function expectChipInTwoLines(m: Page): Promise<void> {
  const chip = m.locator('.phone__bar > .mr-tag');
  await expect(chip).toContainText('passa sozinho em');
  await chip.locator('.phone__wait > span:not(.phone__sep)').nth(1).evaluate((el) => {
    el.firstChild!.nodeValue = 'passa sozinho em 2 min';
  });
  // One read of it all: the clock ticks, and the chip grows as "2 min" becomes "1 min 59 s".
  const { box, icon, dot, lines } = await chip.evaluate((el) => {
    const read = (of: Element) => {
      const { x, y, width, height } = of.getBoundingClientRect();
      return { x, y, width, height, text: of.textContent ?? '' };
    };
    return {
      box: read(el),
      icon: read(el.querySelector('.mat-icon')!),
      dot: read(el.querySelector('.phone__sep')!),
      lines: [...el.querySelectorAll('.phone__wait > span:not(.phone__sep)')].map(read),
    };
  });
  expect(box.height).toBeLessThan(50);
  // The clock's part starts the second line, and the "·" before it is not drawn.
  expect(lines).toHaveLength(2);
  const [state, clock] = lines;
  expect(clock.text).toMatch(/^\s*passa sozinho/);
  expect(clock.y).toBeGreaterThanOrEqual(state.y + state.height - 1);
  expect(dot.width).toBeLessThanOrEqual(1);
  // Each line of the words has 6px free at both sides of the chip, the icon's side included.
  expect(icon.x - box.x).toBeGreaterThanOrEqual(6);
  for (const words of lines) {
    expect(box.x + box.width - (words.x + words.width)).toBeGreaterThanOrEqual(6);
  }
}

/** The turn button of the phone's bar is whole inside the screen, and the chip's icon beside it too. */
async function expectTurnButtonInside(m: Page, width: number): Promise<void> {
  const next = (await m.getByRole('button', { name: 'Próximo turno' }).boundingBox())!;
  expect(next.x + next.width).toBeLessThanOrEqual(width);
  await expectChipIconWhole(m);
}

/** The master's side of the same release (boards 938-05 and 938-06, cards 5 and 12): his queue row and the step inside it. */
async function scanMasterRollScreens(browser: Browser, colorScheme: 'light' | 'dark', width: number): Promise<void> {
  await rollCase(browser, colorScheme, width, heldDagger, async ({ m, p, scan }) => {
    const queue = m.locator('app-reaction-queue[part="rest"]');
    const prompt = await daggerStep(p);
    await expect(queue.getByTestId('readied-wait')).toContainText('rola o dado');
    await expect(queue.getByRole('button', { name: 'Atacar por Pensantus' })).not.toHaveClass(/btn--off/);
    await queue.scrollIntoViewIfNeeded();
    if (width === 390) {
      await expectChipIconWhole(m);
    }
    if (width === 390) {
      // The sentence of the player's roll: the band breaks it in two lines.
      await expect(m.locator('.phone__bar > .mr-tag')).toContainText('Pensantus rola o dado');
      await expectChipInTwoLines(m);
      await expectTurnButtonInside(m, width);
    }
    await scan(m, 'mestre-rolando', 'a linha do mestre enquanto o jogador rola');
    await prompt.getByRole('button', { name: 'Voltar' }).click();
    await expect(queue.getByTestId('readied-wait')).not.toContainText('rola o dado');

    const step = await openMasterStep(queue);
    await step.scrollIntoViewIfNeeded();
    // The two ways take at most two lines each, stacked where the column is narrow (two lines of a button are under 60px).
    for (const name of ['Rolar no app', 'Digitar por Pensantus']) {
      expect((await step.getByRole('button', { name }).boundingBox())!.height).toBeLessThan(60);
    }
    if (width === 390) {
      // With the step open the band says who answers, and no time.
      const chip = m.locator('.phone__bar > .mr-tag');
      await expect(chip).toContainText('Você responde por Pensantus');
      await expect(chip).not.toContainText('passa sozinho');
      await expectTurnButtonInside(m, width);
      // With the step closed the bar says the time again and leaves the turn button whole inside the screen.
      await step.getByRole('button', { name: 'Voltar' }).click();
      await expect(chip).toContainText('passa sozinho em');
      await expectTurnButtonInside(m, width);
      await openMasterStep(queue);
      await step.scrollIntoViewIfNeeded();
    }
    await scan(m, 'mestre-escolha', 'o mestre antes de escolher como rolar');
    await step.getByRole('button', { name: 'Digitar por Pensantus' }).click();
    const field = step.getByLabel(/Role 1d20 para Adaga/);
    await field.fill('14');
    await expect(step.getByRole('button', { name: 'Confirmar 14' })).not.toHaveAttribute('aria-disabled', 'true');
    // "Confirmar 14" stays on one line: the height of a one-line button.
    expect((await step.getByRole('button', { name: 'Confirmar 14' }).boundingBox())!.height).toBeLessThan(52);
    await step.scrollIntoViewIfNeeded();
    await scan(m, 'mestre-d20', 'o mestre digita o d20');
    await field.fill('23');
    await expect(step).toContainText('Digite um número de 1 a 20');
    await scan(m, 'mestre-numero-fora', 'o número do mestre fora da faixa');

    await m.route(answerRoute, (route) => route.fulfill({ status: 503, contentType: 'application/json', body: JSON.stringify({ code: 'unavailable', message: 'sem resposta' }) }));
    await field.fill('20');
    await step.getByRole('button', { name: 'Confirmar 20' }).click();
    await expect(step.getByRole('alert')).toContainText('Não deu para responder a reação');
    await expect(step.getByRole('button', { name: 'Confirmar 20' })).not.toHaveAttribute('aria-disabled', 'true');
    await step.scrollIntoViewIfNeeded();
    await scan(m, 'mestre-recusa', 'a recusa do servidor ao mestre');
    await m.unroute(answerRoute);

    await step.getByRole('button', { name: 'Confirmar 20' }).click();
    await expect(step.locator('app-attack-result .pill')).toHaveText(/Crítico\s*$/);
    await expect(step.getByRole('button', { name: 'Digitar por Pensantus' })).toBeVisible();
    await step.scrollIntoViewIfNeeded();
    await scan(m, 'mestre-dano-escolha', 'o dano do mestre antes de escolher como rolar');
    await step.getByRole('button', { name: 'Digitar por Pensantus' }).click();
    await step.getByLabel(/para o dano/).fill('5');
    await expect(step.getByRole('button', { name: /^Confirmar \d+$/ })).not.toHaveAttribute('aria-disabled', 'true');
    await step.scrollIntoViewIfNeeded();
    await scan(m, 'mestre-acertou-dano', 'o acerto do mestre com o dano por rolar');
    await step.getByRole('button', { name: /^Confirmar \d+$/ }).click();
    await expect(step.locator('app-attack-result .part', { hasText: 'Dano' })).toContainText('dado físico');
    await step.scrollIntoViewIfNeeded();
    await scan(m, 'mestre-dano-rolado', 'o dano rolado pelo mestre');
  });

  // The player answers while the master's step is open.
  await rollCase(browser, colorScheme, width, heldDagger, async ({ m, p, scan }) => {
    const step = await openMasterStep(m.locator('app-reaction-queue[part="rest"]'));
    await p.getByRole('alertdialog', { name: 'Ação preparada: atacar com Adaga' }).getByRole('button', { name: 'Deixar passar' }).click();
    await expect(step).toContainText('A ação preparada de Pensantus foi deixada passar.');
    await expect(step.getByRole('button', { name: 'Fechar' })).toBeVisible();
    await step.scrollIntoViewIfNeeded();
    await scan(m, 'mestre-respondida', 'o passo do mestre depois da resposta do jogador');
  });

  // The rays, typed by the master.
  const rays: Omit<FiredCase, 'physical'> = { build: { ...pensantus, level: 3 }, sheet: raysKit, held: { kind: 'spell', key: 'spell:scorching-ray', slot: 2 }, squares: rangedSquares };
  await rollCase(browser, colorScheme, width, rays, async ({ m, scan }) => {
    const queue = m.locator('app-reaction-queue[part="rest"]');
    for (const who of ['Capitão Goblin', 'Goblin 1', 'Goblin 2']) {
      await queue.getByRole('button', { name: `Pôr um raio em ${who}` }).click();
    }
    const step = await openMasterStep(queue, 'Soltar por Pensantus');
    await step.getByRole('button', { name: 'Digitar por Pensantus' }).click();
    await expect(step.getByRole('list', { name: 'O d20 de cada raio' }).getByRole('listitem')).toHaveCount(3);
    await step.scrollIntoViewIfNeeded();
    await scan(m, 'mestre-raios', 'o mestre digita o d20 de cada raio');
  });
}

for (const [colorScheme, theme] of [
  ['light', 'claro'],
  ['dark', 'escuro'],
] as const) {
  // The tablet width is for the pictures: it runs when they are asked for.
  for (const width of process.env.E2E_SHOTS_DIR ? [390, 768, 1280] : [390, 1280]) {
    test(`o passo dos dados da arma preparada passa no axe e nas conferências de layout no tema ${theme}, em ${width}`, { tag: ['@a11y', '@RN-31', '@RN-18'] }, async ({ browser }) => {
      test.setTimeout(600_000);
      await scanWeaponRollScreens(browser, colorScheme, width);
    });
    test(`o passo dos dados da magia preparada passa no axe e nas conferências de layout no tema ${theme}, em ${width}`, { tag: ['@a11y', '@RN-31', '@RN-18'] }, async ({ browser }) => {
      test.setTimeout(600_000);
      await scanSpellRollScreens(browser, colorScheme, width);
    });
    test(`o passo dos dados do mestre na linha da fila passa no axe e nas conferências de layout no tema ${theme}, em ${width}`, { tag: ['@a11y', '@RN-31', '@RN-18'] }, async ({ browser }) => {
      test.setTimeout(600_000);
      await scanMasterRollScreens(browser, colorScheme, width);
    });
  }
}
