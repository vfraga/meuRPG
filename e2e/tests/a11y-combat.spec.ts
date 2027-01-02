import { reservedRPC } from './claim-support';
import { dalva, dalvaSheet, fightTable, joinRPC, latePlayer, nearTheSpikes, openAdding, readiedHealingRPC, readiedHitRPC, readiedSneakRPC, rolledOnBrisaRPC, secondInTheSpikesRPC, spikesRPC } from './fight-goes-on-support';
import { expect, type Browser, type Locator, type Page } from '@playwright/test';
import { test } from './diagnostics';
import { pickerState, watchReads, type ReadAges } from './a11y-diagnostics';
import { expectLoaded } from './loaded';
import { openSheetTab, endOpenSessionRPC, openSessionPage, clickStartCombat, expectStartCombatOffered } from './live-session-support';
import { placeTokenRPC } from './maps-support';
import {
  type Encounter,
  adjustVitalsRPC,
  attackCombatSquares,
  beginAttackCombatRPC,
  combatRPC,
  getEncounterRPC,
  startEncounterRPC,
  waitTurnLeaves,
  passTurnsTo,
  passTurnsToAndWait,
  endTurnOf,
  pensantusCasting,
  tableForCombat,
  toren,
  torenSheet,
  withEffectTrait,
  withPushTrait,
  withSavePushTrait,
} from './combat-support';
import { getOpenSceneRPC, openSceneRPC, rollSceneRPC, tableForScenes } from './scene-support';
import { movingTable, paintRPC, pickRadio, tapSquare } from './move-support';
import { flyingTable, grappleRPC, halflingPath, proneRPC, tapNanquim } from './move-ways-support';
import { sessionRoute } from './creatures-combat-support';
import { beginManeuverCombatRPC, brutus, maneuverTable, spendPoolRPC } from './maneuver-support';
import {
  authStatePath,
  boxOf,
  callRPC,
  characterRpcBody,
  createCharacterRPC,
  newSignedInContext,
  pensantus,
  type CharacterBuild,
  openActionTab,
  openCombatLog,
  openSpentGroup,
  viaTargetList,
} from './support';
import { beginJointCombat, endPartRPC, jointTable } from './joint-turn-support';
import { grog, pipo, rollsTable, vex } from './combat-rolls-support';
import { closeSheet, typeD20 } from './contests-support';
import { pickChoice } from './casting-support';
import { sq20, thirdPlayer, type TrapTable } from './trap-support';
import { combatWithTwoDown, reviveRPC, tableWithDead } from './revivify-support';
import { brisa, brisaAidSheet, brisaSheet, ragna, ragnaSheet } from './combat-support';
import { featShotScale } from './feat-options-support';
import { createEntryRPC, giveFeatRPC, rerollFeatBody, spellBody } from './content-support';
import { setTableRulesRPC } from './table-rules-support';
import { rerollTable } from './reroll-support';
import { aloneFlow, damageCard, expectDashed, expectFits, otherPlayerLogFlow, rolledFlow, shootTakeOut, sneakHit, takeOutRPC, takeOutShotScale, takeOutTable, twoPartsFlow, type TakeOutOptions } from './take-out-support';
import { openCombatPanel, openOrderRow, openTurn } from './combat-layout';
import { emberBladeRPC, scanNoMapCantrip, scanTwoHitCards, shootRPC } from './a11y-riders-support';
import { tvRoute } from './table-screen-support';
import { DRAGON } from './legendary-support';
import { waitForEncounterRevision } from './revision-support';
import { concentrationInCombat } from './concentration-support';
import { setConditionsRPC } from './favor-support';
import { expectScreenPasses, open, sizeOf } from './a11y-support';
import { duplicateField, goblinsAway, nextTurnOfPensantus, openDaggerSheet, spellsTable } from './duplicates-support';
import { legendaryHitRPC, rollDamageRPC } from './offturn-damage-support';
import { openOnHerTurn, refusedEnd, wolfHitBeforeHerTurn } from './own-turn-damage-support';
import { beginPlacedCombatRPC, createCreatureNpcRPC, damageCombatantRPC } from './rests-support';
import { npcCardOf, warning as ruleWarning } from './master-warning-support';
import { archmageFight, fanaticCastsRPC, mapFight, openNpcCard, standardFight, theatreFight, turnOfNpc, type SpellsTable } from './npc-spells-support';
import { addEffectRPC, setExhaustionRPC } from './effects-support';
import { combatant, corridor, holdOver, moverAsHorse, openMasterMap, passage, plate, spaceAlert, spaceStatus, spaceTable, squeezedLegend, type Cell } from './space-support';
import { scanLight } from './light-walks';
import { scanOneRoll } from './one-roll-support';

/** The combat (MR-013, E6-01 to E6-16): the grid page, the start dialog, the
 * initiative of the master and of the player, the running combat for each, the
 * "Mover" page in each of its states, the end confirmation and the summary.
 * The master and the player each have a page at `width`; the NPCs' initiative is
 * set through the API so the screens are the same on every run. */
async function scanCombatScreens(browser: Browser, colorScheme: 'light' | 'dark', width: number): Promise<void> {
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
    const table = await tableForCombat(m, p, `Acessibilidade combate ${Date.now()}`, false);
    campaignId = table.campaignId;

    await open(m, `/campaigns/${campaignId}/maps/${table.mapId}/grid?from=session`);
    await expectScreenPasses(m, `Grade do mapa sem grade ${where}`);
    await m.getByRole('button', { name: 'Salvar grade' }).click();
    await expect(m).toHaveURL(/\/session$/);

    await expectStartCombatOffered(m);
    await expectScreenPasses(m, `Sessão com o convite ao combate ${where}`);
    await clickStartCombat(m);
    await expect(m.getByRole('dialog', { name: 'Iniciar combate' })).toBeVisible();
    for (let i = 0; i < 3; i++) {
      await m.getByRole('button', { name: 'Mais um Goblin', exact: true }).click();
    }
    await m.getByRole('button', { name: 'Mais um Capitão Goblin' }).click();
    await expectScreenPasses(m, `Iniciar combate ${where}`);
    await m.getByRole('dialog').getByRole('button', { name: 'Iniciar combate' }).click();
    await expect(m.getByText('Os NPCs rolaram sozinhos.')).toBeVisible();

    // The player before rolling, then the master's initiative with a tie and a missing roll.
    await openSessionPage(p, campaignId);
    await expect(p.getByRole('heading', { name: 'Role a iniciativa' })).toBeVisible();
    await expectScreenPasses(p, `Iniciativa do jogador, antes de rolar ${where}`);
    let enc = await getEncounterRPC(m, campaignId);
    const id = (label: string) => enc.combatants.find((c) => c.label === label)!.id;
    const face = async (label: string, d20Face: number) => {
      enc = await combatRPC(m, 'SubmitInitiative', { campaignId, encounterId: enc.id, combatantId: id(label), d20Face });
    };
    await face('Capitão Goblin', 20);
    await face('Goblin 1', 7);
    await face('Goblin 2', 7);
    await face('Goblin 3', 3);
    await expect(m.getByText('Falta a iniciativa de Pensantus.').first()).toBeVisible();
    await expectScreenPasses(m, `Iniciativa do mestre, com empate e rolagem faltando ${where}`);
    await m.getByRole('button', { name: 'Digitar pelo jogador' }).click();
    await m.getByLabel(/Resultado do d20 de Pensantus/).fill('19');
    await expectScreenPasses(m, `Iniciativa do mestre, editando ${where}`);
    await m.getByRole('button', { name: 'Salvar', exact: true }).click();
    await expect(p.getByText('Esperando o mestre começar o combate')).toBeVisible();
    await expectScreenPasses(p, `Iniciativa do jogador, depois de rolar ${where}`);
    for (const [label, col, row] of [['Goblin 1', 9, 9], ['Goblin 2', 14, 10], ['Goblin 3', 15, 4], ['Capitão Goblin', 11, 5]] as const) {
      enc = await combatRPC(m, 'MoveCombatant', { campaignId, encounterId: enc.id, combatantId: id(label), col, row });
    }

    // The combat runs: the master's screen, the player out of turn (the captain is hidden: "Vez do mestre").
    await m.getByRole('button', { name: 'Começar o combate' }).click();
    await expect(m.getByRole('button', { name: 'Próximo turno' })).toBeVisible();
    await expect(m.getByText('Vez do Capitão Goblin')).toBeVisible();
    await expectScreenPasses(m, `Combate do mestre ${where}`);
    await expect(p.getByRole('heading', { name: 'Vez do mestre' })).toBeVisible();
    await expectScreenPasses(p, `Combate do jogador, vez do mestre ${where}`);
    enc = await getEncounterRPC(m, campaignId);
    enc = await combatRPC(m, 'SetCombatantHidden', { campaignId, encounterId: enc.id, combatantId: id('Capitão Goblin'), hidden: false });
    await waitForEncounterRevision([m, p], enc);
    await expect(p.getByRole('heading', { name: 'Vez do Capitão Goblin' })).toBeVisible();
    await expectScreenPasses(p, `Combate do jogador, fora da vez ${where}`);

    // The player's turn and the "Mover" page.
    await m.getByRole('button', { name: 'Próximo turno' }).click();
    await expect(p.getByRole('heading', { name: 'Sua vez, Pensantus' })).toBeVisible();
    await expectScreenPasses(p, `Combate do jogador, sua vez ${where}`);
    await p.getByRole('button', { name: 'Mover' }).click();
    await expect(p.getByRole('heading', { name: 'Mover Pensantus' })).toBeVisible();
    await expectScreenPasses(p, `Mover, nada escolhido ${where}`);
    const map = p.getByRole('group', { name: /Mapa de batalha/ });
    const box = await boxOf(map);
    const own = (await getEncounterRPC(p, campaignId)).combatants.find((c) => c.mine)!;
    const at = (dc: number, dr: number) => ({ x: ((own.col ?? 0) + dc + 0.5) * (box.width / 20), y: ((own.row ?? 0) + dr + 0.5) * (box.height / 14) });
    await map.click({ position: at(2, 1) });
    await expect(p.getByText('Mover 3,4 m')).toBeVisible();
    await expectScreenPasses(p, `Mover, quadrado escolhido ${where}`);
    await map.click({ position: at(8, 1) });
    await expect(p.getByRole('alert').filter({ hasText: 'Longe demais' })).toBeVisible();
    await expectScreenPasses(p, `Mover, longe demais ${where}`);
    await p.getByRole('button', { name: 'Cancelar' }).click();

    // The end, with a damage waiting: Goblin 1 hits Pensantus as a reaction, from the square beside, and nothing applies it.
    const beside = { campaignId, encounterId: enc.id, combatantId: id('Goblin 1'), col: (own.col ?? 0) - 1, row: own.row ?? 0 };
    await combatRPC(m, 'MoveCombatant', { ...beside, forced: true });
    const hit = await callRPC(m, 'meurpg.play.v1.CombatService/RollAttack', {
      campaignId, encounterId: enc.id, attackerId: id('Goblin 1'), attackKey: 'basic:0', targetId: id('Pensantus'),
      idempotencyKey: crypto.randomUUID(), d20Faces: [20, 20], asReaction: true,
    });
    expect(hit.ok(), await hit.text()).toBeTruthy();
    const pendingDamageId = ((await hit.json()).pendingDamage as { id: string }).id;
    await rollDamageRPC(m, campaignId, enc.id, pendingDamageId);
    await waitForEncounterRevision([m], await getEncounterRPC(m, campaignId));

    // The master's confirmation in place, then the summary for both.
    await m.getByRole('button', { name: 'Encerrar combate' }).click();
    await expect(m.getByRole('alertdialog', { name: 'Encerrar o combate?' })).toContainText(/Será descartado: \d+ de dano em Pensantus\./);
    await expectScreenPasses(m, `Encerrar o combate, confirmação ${where}`);
    await m.getByRole('button', { name: 'Encerrar combate' }).last().click();
    await expect(m.getByRole('heading', { name: 'Combate encerrado' })).toBeVisible();
    await expect(p.getByRole('heading', { name: 'O combate acabou' })).toBeVisible(); // the player's one end-of-combat card
    await expectScreenPasses(m, `Combate encerrado, mestre ${where}`);
    await expectScreenPasses(p, `Combate encerrado, jogador ${where}`);
  } finally {
    if (campaignId) {
      await endOpenSessionRPC(m, campaignId);
    }
    await master.close();
    await player.close();
  }
}

test('o combate passa no axe e nas conferências de layout no tema claro, no desktop', { tag: ['@a11y', '@MR-013'] }, async ({ browser }) => {
  test.setTimeout(240_000);
  await scanCombatScreens(browser, 'light', 1280);
});

test('o combate passa no axe e nas conferências de layout no tema escuro, no celular', { tag: ['@a11y', '@MR-013'] }, async ({ browser }) => {
  test.setTimeout(240_000);
  await scanCombatScreens(browser, 'dark', 390);
});

/** The master's initiative setup at the desktop widths between a laptop and a wide screen (MR-013): beside the conversation column
 * of 1600px and more the board is narrower than at 1280, and the list must still read: a name on one line (an ellipsis, never a letter
 * a line), no horizontal scroll, the bar's help text on a measure of its own, and the roll and the buttons inside the row. */
async function scanMasterInitiativeSetup(browser: Browser, colorScheme: 'light' | 'dark', width: number): Promise<void> {
  const viewport = { width, height: 941 };
  const master = await browser.newContext({ storageState: authStatePath('Mestre Teste'), colorScheme, viewport, ...featShotScale });
  const player = await browser.newContext({ storageState: authStatePath('Jogador Teste'), colorScheme, viewport });
  const m = await master.newPage();
  const p = await player.newPage();
  const where = `(${colorScheme}, ${width}px)`;
  let campaignId = '';
  try {
    await m.goto('/');
    await p.goto('/');
    const table = await tableForCombat(m, p, `Acessibilidade iniciativa ${Date.now()}`, false);
    campaignId = table.campaignId;
    await m.goto(`/campaigns/${campaignId}/session`);
    await expectStartCombatOffered(m);
    await clickStartCombat(m);
    await expect(m.getByRole('dialog', { name: 'Iniciar combate' })).toBeVisible();
    for (let i = 0; i < 3; i++) {
      await m.getByRole('button', { name: 'Mais um Goblin', exact: true }).click();
    }
    await m.getByRole('button', { name: 'Mais um Capitão Goblin' }).click();
    await m.getByRole('dialog').getByRole('button', { name: 'Iniciar combate' }).click();
    await expect(m.getByText('Os NPCs rolaram sozinhos.')).toBeVisible();
    await expectScreenPasses(m, `Iniciativa do mestre, antes de começar ${where}`);

    // Every name keeps one line and nothing leaves its row or the page.
    const list = m.locator('app-initiative-setup');
    await expect(list.locator('.row__name').first()).toBeVisible();
    for (const name of await list.locator('.row__name').all()) {
      const box = await boxOf(name);
      expect(box.height, `um nome em uma linha ${where}`).toBeLessThan(26);
      expect(box.width, `um nome com largura ${where}`).toBeGreaterThan(60);
    }
    for (const row of await list.locator('.row').all()) {
      const inside = await row.evaluate((el) => {
        const r = el.getBoundingClientRect();
        return [...el.querySelectorAll('.row__formula, .row__actions button')].every((c) => {
          const b = c.getBoundingClientRect();
          return b.left >= r.left - 1 && b.right <= r.right + 1;
        });
      });
      expect(inside, `a rolagem e os botões dentro da linha ${where}`).toBe(true);
    }
    const lead = await boxOf(m.locator('.bar__lead'));
    expect(lead.width, `o texto de ajuda da barra com medida ${where}`).toBeGreaterThan(300);
    expect(await m.evaluate(() => document.documentElement.scrollWidth <= window.innerWidth), `sem rolagem lateral ${where}`).toBe(true);
  } finally {
    if (campaignId) {
      await endOpenSessionRPC(m, campaignId);
    }
    await master.close();
    await player.close();
  }
}

for (const [scheme, width] of [['light', 1440], ['dark', 1728]] as const) {
  test(`a iniciativa do mestre passa no axe e nas conferências de layout no tema ${scheme === 'light' ? 'claro' : 'escuro'}, em ${width}px`, { tag: ['@a11y', '@MR-013'] }, async ({ browser }) => {
    test.setTimeout(240_000);
    await scanMasterInitiativeSetup(browser, scheme, width);
  });
}

/** The scan of the master's card with what would explain a red one: the roll buttons and the reads' answers, before and after. */
async function expectScreenPassesExplained(page: Page, screen: string, reads: ReadAges): Promise<void> {
  const before = { buttons: await pickerState(page), readAgesMs: reads() };
  try {
    await expectScreenPasses(page, screen);
  } catch (error) {
    const after = { buttons: await pickerState(page), readAgesMs: reads() };
    await test.info().attach('roll-picker-state', { body: JSON.stringify({ screen, before, after }, null, 2), contentType: 'application/json' });
    throw error;
  }
}

/** Acting in a combat (Etapa 6, slice 6.5b; E6-06, E6-07, E6-08, E6-15, E6-11):
 * the player's "Sua vez" groups, the end-turn question, every step of the
 * attack sheet (typed roll empty, wrong, valid; the result), the log sheet on a
 * phone, and the master's card with the armor class, "Aplicar" and its
 * questions, "Desfazer última ação" and "Dano/Cura". */
async function scanActionScreens(browser: Browser, colorScheme: 'light' | 'dark', width: number): Promise<void> {
  const viewport = { width, height: 900 };
  const master = await browser.newContext({ storageState: authStatePath('Mestre Teste'), colorScheme, viewport, ...featShotScale });
  const player = await browser.newContext({ storageState: authStatePath('Jogador Teste'), colorScheme, viewport });
  const m = await master.newPage();
  const reads = watchReads(m);
  const p = await player.newPage();
  const where = `(${colorScheme}, ${width}px)`;
  let campaignId = '';
  try {
    await m.goto('/');
    await p.goto('/');
    const table = await tableForCombat(m, p, `Acessibilidade ações ${Date.now()}`, true, true);
    campaignId = table.campaignId;
    await beginAttackCombatRPC(m, table, { Pensantus: 20, 'Capitão Goblin': 15, 'Goblin 1': 5, 'Goblin 2': 4 });

    // The master acts for Pensantus, who has done nothing yet: ending that turn asks first.
    await openSessionPage(m, campaignId);
    await m.getByRole('button', { name: 'Agir por Pensantus' }).click();
    await m.getByRole('button', { name: 'Encerrar o turno de Pensantus' }).click();
    await expect(m.getByRole('alertdialog', { name: 'Passar a vez de Pensantus, que ainda não agiu?' })).toBeVisible();
    await expectScreenPasses(m, `Encerrar o turno de quem não agiu, o mestre agindo ${where}`);
    await m.getByRole('button', { name: 'Cancelar' }).click();
    await m.getByRole('button', { name: 'Voltar ao mestre' }).click();

    // The player's turn: the groups, the question when the action is free, and the attack.
    await openSessionPage(p, campaignId);
    await expect(p.getByRole('button', { name: 'Atacar com Raio de Fogo' })).toBeVisible();
    await expectScreenPasses(p, `Sua vez, com os grupos de ações ${where}`);
    if (width >= 1024) {
      // From 1024 px the conversation is the rail's second tab; its panel stays mounted and the Actions tab comes back as it was.
      await p.getByRole('tab', { name: /^Conversa/ }).click();
      await expect(p.getByRole('heading', { name: 'Conversa', level: 2 })).toBeVisible();
      await expectScreenPasses(p, `Sua vez, a aba Conversa da coluna ${where}`);
      await p.getByRole('tab', { name: /^Ações/ }).first().click();
    }
    await p.getByRole('button', { name: 'Encerrar turno' }).click();
    await expect(p.getByText('Ainda tem ação disponível. Encerrar mesmo?')).toBeVisible();
    await expectScreenPasses(p, `Encerrar turno com a ação livre ${where}`);
    await p.getByRole('button', { name: 'Voltar' }).click();

    await p.getByRole('button', { name: 'Atacar com Raio de Fogo' }).click();
    // The target is tapped on the map first (C7-04, C7-05): the map with its rings and the bar (a card in the rail from 1024 px), then the list.
    await expect(p.getByRole('region', { name: 'Escolha do alvo' })).toBeVisible();
    await expectScreenPasses(p, `Atacar, escolher o alvo no mapa ${where}`);
    await p.getByRole('region', { name: 'Escolha do alvo' }).getByRole('button', { name: 'Escolher na lista' }).click();
    await expect(p.getByRole('heading', { name: 'Atacar com Raio de Fogo' })).toBeVisible();
    await expectScreenPasses(p, `Atacar, escolher o alvo ${where}`);
    await p.locator('label', { hasText: 'Goblin 1' }).click();
    await expect(p.getByRole('button', { name: 'Digitar o resultado' })).toBeVisible();
    await expectScreenPasses(p, `Atacar, rolar ${where}`);
    await p.getByRole('button', { name: 'Digitar o resultado' }).click();
    await expectScreenPasses(p, `Rolagem física, vazia ${where}`);
    await p.getByLabel(/Role 1d20/).fill('27');
    await expect(p.getByRole('alert').filter({ hasText: 'Digite um número de 1 a 20' })).toBeVisible();
    await expectScreenPasses(p, `Rolagem física, número fora de 1 a 20 ${where}`);
    await p.getByLabel(/Role 1d20/).fill('16');
    await expect(p.getByText('22 · dado físico').or(p.getByText('16 + 6 = 22 · dado físico'))).toBeVisible();
    await expectScreenPasses(p, `Rolagem física, número válido ${where}`);
    await p.getByRole('button', { name: 'Confirmar 16' }).click();
    await expect(p.locator('.pill', { hasText: 'Acertou' })).toBeVisible();
    await expectScreenPasses(p, `Atacar, o d20 e o dano a rolar ${where}`);
    await p.getByRole('button', { name: 'Digitar o resultado' }).click();
    await p.getByLabel(/Role 1d10/).fill('9');
    await p.getByRole('button', { name: 'Confirmar 9' }).click();
    await expect(p.getByRole('button', { name: 'Voltar à sua vez' })).toBeFocused();
    await expectScreenPasses(p, `Atacar, resultado ${where}`);
    await p.getByRole('button', { name: 'Voltar à sua vez' }).click();
    await expectScreenPasses(p, `Sua vez, depois de atacar ${where}`);
    await openActionTab(p, 'Ataques');
    await expect(p.getByRole('button', { name: 'Ação · Usada', exact: true })).toHaveAttribute('aria-expanded', 'false');
    await expectScreenPasses(p, `Sua vez, o grupo da Ação usado e fechado ${where}`);
    await openSpentGroup(p, 'Ação');
    await expectScreenPasses(p, `Sua vez, o grupo da Ação usado e aberto ${where}`);
    await openCombatLog(p);
    if (width < 768) {
      await expectScreenPasses(p, `Registro do combate, folha ${where}`);
      await p.keyboard.press('Escape');
    } else {
      await expectScreenPasses(p, `Registro do combate, a dobra aberta ${where}`);
    }

    // The master: the captain's card, the roll with the armor class, the damage and the questions.
    await p.getByRole('button', { name: 'Encerrar turno' }).click();
    // The Capitão steps beside Pensantus, within the reach of its scimitar; only now, so that no foe stood beside her for her shot.
    await waitTurnLeaves(m, campaignId, 'Pensantus');
    const shot = await getEncounterRPC(m, campaignId);
    await combatRPC(m, 'MoveCombatant', { campaignId, encounterId: shot.id, combatantId: shot.combatants.find((c) => c.label === 'Capitão Goblin')!.id, col: 6, row: 7, forced: true });
    await openSessionPage(m, campaignId);
    await expect(m.getByRole('heading', { name: /Ações do Capitão Goblin|Vez do Capitão Goblin/ })).toBeVisible();
    await expectScreenPasses(m, `Cartão do mestre, antes de rolar ${where}`);
    await m.getByRole('button', { name: 'Digitar o resultado' }).click();
    await m.getByLabel(/Role 1d20/).fill('18');
    await m.getByRole('button', { name: 'Confirmar 18' }).click();
    await expect(m.getByText(/contra CA \d+ da Pensantus|contra CA \d+ do Pensantus/)).toBeVisible();
    // Pensantus can cast Escudo: a hit that is not critical waits for his reaction (E6-28b).
    await expect(m.getByRole('region', { name: 'Reações a um ataque' })).toBeVisible();
    await expect(m.getByRole('button', { name: 'Rolar dano' })).toBeDisabled();
    await expectScreenPasses(m, `Cartão do mestre, esperando a reação (Escudo) ${where}`);
    await m.getByRole('region', { name: 'Reações a um ataque' }).getByRole('button', { name: 'Deixar passar pelo jogador' }).click();
    await m.getByRole('button', { name: 'Rolar dano' }).click();
    await expect(m.getByRole('button', { name: /Aplicar \d+ de dano/ })).toBeVisible();
    await expectScreenPasses(m, `Cartão do mestre, dano para aplicar ${where}`);
    await m.getByRole('button', { name: 'Não aplicar' }).click();
    await expect(m.getByText(/Descartar o dano de \d+\?/)).toBeVisible();
    await expect(m.getByRole('button', { name: 'Voltar' })).toBeFocused();
    await expectScreenPasses(m, `Cartão do mestre, descartar o dano ${where}`);
    await m.getByRole('button', { name: 'Voltar' }).click();
    await m.getByRole('button', { name: 'Próximo turno' }).click();
    await expect(m.getByText('Há dano sem aplicar. Passar o turno mesmo assim?')).toBeVisible();
    await expectScreenPasses(m, `Próximo turno com dano sem aplicar ${where}`);
    await m.getByRole('button', { name: 'Voltar' }).click();
    await m.getByRole('button', { name: /Aplicar \d+ de dano/ }).click();
    await expect(m.getByText(/Dano de \d+ aplicado\./).first()).toBeVisible();
    // "Mais do combate": the rows open in place in the rail.
    await openCombatPanel(m, 'Efeitos');
    await expectScreenPassesExplained(m, `Mais do combate, Efeitos aberto ${where}`, reads);
    await openCombatPanel(m, 'Registro');
    await expectScreenPasses(m, `Mais do combate, Registro aberto ${where}`);
    // One "Desfazer última ação" in the open log, and its title on one line.
    await expect(m.getByRole('button', { name: 'Desfazer última ação' })).toHaveCount(1);
    const logTitle = m.getByRole('heading', { name: 'Registro do combate' });
    const lineHeight = await logTitle.evaluate((el) => parseFloat(getComputedStyle(el).lineHeight));
    expect((await logTitle.boundingBox())?.height ?? Infinity).toBeLessThanOrEqual(lineHeight + 1);
    await m.getByRole('button', { name: 'Desfazer última ação' }).click();
    await expect(m.getByText(/Desfazer o dano de \d+ aplicado em /)).toBeVisible();
    await expect(m.getByText('Ficam o ataque do Capitão Goblin e o dano rolado.')).toBeVisible();
    await expectScreenPasses(m, `Desfazer a última ação ${where}`);
    await m.getByRole('button', { name: 'Voltar' }).click();
    // A player's character opens the same sheet, which ends with the way to "Ajustar".
    await openOrderRow(m, 'Pensantus');
    await m.getByRole('button', { name: 'Dano/Cura: Pensantus' }).click();
    await expect(m.getByRole('heading', { name: 'Dano ou cura em Pensantus' })).toBeVisible();
    await expect(m.getByRole('button', { name: 'Ajustar Pensantus' })).toBeVisible();
    await expectScreenPasses(m, `Dano/Cura de um personagem ${where}`);
    // "Ajustar" closed, the focus is on the button that opened the first sheet.
    await m.getByRole('button', { name: 'Ajustar Pensantus' }).click();
    await expect(m.getByRole('heading', { name: 'Ajustar Pensantus' })).toBeFocused();
    await m.keyboard.press('Escape');
    await expect(m.getByRole('button', { name: 'Dano/Cura: Pensantus' })).toBeFocused();
    await openOrderRow(m, 'Goblin 1');
    await m.getByRole('button', { name: 'Dano/Cura: Goblin 1' }).click();
    await expect(m.getByRole('heading', { name: 'Dano ou cura em Goblin 1' })).toBeVisible();
    await expectScreenPasses(m, `Dano/Cura de um NPC ${where}`);
    await m.keyboard.press('Escape');
    await expect(m.getByRole('dialog')).toHaveCount(0);
    await adjustVitalsRPC(m, campaignId, table.characterId, { hitPointsCurrent: 0 });
    await openOrderRow(m, 'Pensantus');
    await m.getByRole('button', { name: 'Dano/Cura: Pensantus' }).click();
    await expect(m.getByRole('dialog')).toContainText(/\b0 de \d+ PV/);
    await expectScreenPasses(m, `Dano/Cura de um personagem com 0 PV ${where}`);
  } finally {
    if (campaignId) {
      await endOpenSessionRPC(m, campaignId);
    }
    await master.close();
    await player.close();
  }
}

test('agir no combate passa no axe e nas conferências de layout no tema claro, no desktop', { tag: ['@a11y', '@MR-014'] }, async ({ browser }) => {
  test.setTimeout(240_000);
  await scanActionScreens(browser, 'light', 1280);
});

test('agir no combate passa no axe e nas conferências de layout no tema escuro, no celular', { tag: ['@a11y', '@MR-014'] }, async ({ browser }) => {
  test.setTimeout(240_000);
  await scanActionScreens(browser, 'dark', 390);
});

async function checkTurnAboveTheFold(browser: Browser): Promise<void> {
  const viewport = { width: 390, height: 844 };
  const master = await browser.newContext({ storageState: authStatePath('Mestre Teste'), viewport });
  const player = await browser.newContext({ storageState: authStatePath('Jogador Teste'), viewport });
  const m = await master.newPage();
  const p = await player.newPage();
  let campaignId = '';
  try {
    await m.goto('/');
    await p.goto('/');
    const table = await tableForCombat(m, p, `Ações acima da dobra ${Date.now()}`, true, true);
    campaignId = table.campaignId;
    await beginAttackCombatRPC(m, table, { Pensantus: 20, 'Capitão Goblin': 15, 'Goblin 1': 5, 'Goblin 2': 4 });
    await openSessionPage(p, campaignId);
    await expect(p.getByRole('heading', { name: 'Sua vez, Pensantus' })).toBeVisible();

    // The shapes of the turn (the Ação, the Bônus, the Reação) are one compact row, the first of "Ações" (board 584-01); the attack is on the first screen.
    const shapes = p.getByRole('list', { name: 'O que resta da vez' }).getByRole('listitem');
    await expect(shapes).toHaveCount(4); // the Ação, the Bônus, the Reação and the walker (board 584-01)
    const row = await Promise.all((await shapes.all()).map((t) => boxOf(t)));
    expect(new Set(row.map((b) => Math.round(b.y))).size).toBe(1);
    expect(Math.max(...row.map((b) => b.height))).toBeLessThanOrEqual(80);
    await expect(p.getByRole('button', { name: 'Atacar com Raio de Fogo' })).toBeInViewport();
    // The first action row ends above the sticky bar, not behind it (8px of air).
    const firstRow = await boxOf(p.locator('app-action-row:visible').first());
    const bar = await boxOf(p.locator('app-turn-bar'));
    expect(firstRow.y + firstRow.height + 8).toBeLessThanOrEqual(bar.y);

    // The action block comes before the order of initiative.
    const actions = await boxOf(p.getByRole('heading', { name: 'O que você pode fazer' }));
    const order = await boxOf(p.getByRole('list', { name: 'Ordem de iniciativa' }));
    expect(actions.y).toBeLessThan(order.y);
  } finally {
    if (campaignId) {
      await endOpenSessionRPC(m, campaignId);
    }
    await master.close();
    await player.close();
  }
}

test('no celular de 390 x 844 as ações da vez ficam acima da dobra, logo sob o título, e a ordem vem depois', { tag: ['@a11y', '@MR-014'] }, async ({ browser }) => {
  test.setTimeout(240_000);
  await checkTurnAboveTheFold(browser);
});

/** The player's compact combat (MR-013, MR-014; boards C4-03, C6-07, C6-10): off turn, then on the turn the action tabs one by
 * one, the sticky bar of a phone or the turn bar of 1280 with exactly one "Mover" and one "Encerrar turno" in sight, the map's
 * "Ver mapa" icon, and the groups that are spent, folded and opened. */
async function scanCompactTurnScreens(browser: Browser, colorScheme: 'light' | 'dark', width: number): Promise<void> {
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
    const table = await tableForCombat(m, p, `Acessibilidade turno compacto ${Date.now()}`, true, true, { sheet: pensantusCasting });
    campaignId = table.campaignId;
    await beginAttackCombatRPC(m, table, { Pensantus: 15, 'Capitão Goblin': 20, 'Goblin 1': 5, 'Goblin 2': 4 });

    // Off turn: the card says whose turn it is; from 1024px the rail says what the player still has, a phone has the line.
    await openSessionPage(p, campaignId);
    await expect(p.getByRole('heading', { name: 'Vez do Capitão Goblin' })).toBeVisible();
    if (width >= 1024) {
      await expect(p.getByRole('complementary', { name: 'Ações' })).toContainText('Reação · Disponível');
    } else {
      await expect(p.getByText('Sua reação: Disponível.')).toBeVisible();
    }
    await expectScreenPasses(p, `Compacto, fora da vez ${where}`);

    // The player's turn: one "Mover" and one "Encerrar turno" in sight, the tab list, and "Ver mapa" as an icon at the map's top.
    await passTurnsToAndWait(m, campaignId, 'Pensantus', p);
    await expect(p.getByRole('heading', { name: 'Sua vez, Pensantus' })).toBeVisible();
    await expect(p.getByRole('button', { name: 'Mover', exact: true })).toHaveCount(1);
    await expect(p.getByRole('button', { name: 'Encerrar turno' })).toHaveCount(1);
    await expect(p.getByRole('button', { name: 'Ver mapa' })).toHaveCount(1);
    await expect(p.getByRole('complementary', { name: 'Ações' })).toBeVisible();
    await expectScreenPasses(p, width >= 1024 ? `Compacto, a barra do turno ${where}` : `Compacto, a barra fixa ${where}`);
    for (const label of ['Ataques', 'Magias', 'Outras']) {
      await openActionTab(p, label);
      await expectScreenPasses(p, `Compacto, a aba ${label} ${where}`);
    }

    // The Action spent: its group is one folded line in every tab, and opens.
    await p.getByRole('button', { name: 'Disparada' }).click();
    for (const label of ['Outras', 'Magias', 'Ataques']) {
      await openActionTab(p, label);
      await expect(p.getByRole('button', { name: 'Ação · Usada', exact: true })).toHaveAttribute('aria-expanded', 'false');
      await expectScreenPasses(p, `Compacto, a aba ${label} com o grupo usado e fechado ${where}`);
      await openSpentGroup(p, 'Ação');
      await expectScreenPasses(p, `Compacto, a aba ${label} com o grupo usado e aberto ${where}`);
    }
    await expect(p.getByRole('button', { name: 'Mover', exact: true })).toHaveCount(1);
    await expect(p.getByRole('button', { name: 'Encerrar turno' })).toHaveCount(1);
  } finally {
    if (campaignId) {
      await endOpenSessionRPC(m, campaignId);
    }
    await master.close();
    await player.close();
  }
}

for (const [scheme, width] of [['light', 1280], ['dark', 390], ['dark', 1280], ['light', 390]] as const) {
  test(`o turno compacto do jogador passa no axe e nas conferências de layout no tema ${scheme === 'light' ? 'claro' : 'escuro'}, em ${width}px`, { tag: ['@a11y', '@MR-013', '@MR-014'] }, async ({ browser }) => {
    test.setTimeout(240_000);
    await scanCompactTurnScreens(browser, scheme, width);
  });
}

/** Moving by the circle, jumping, cover and the opportunity attacks (Etapa 9,
 * slice 9.15; E9-05, E9-06, E9-07, E9-13): the "Mover" page with nothing chosen,
 * with a cost and a warning, with a wall refused, "Saltar" (distance, then
 * height), the target list with its cover, the master's order with the mark open,
 * the master's prompt, the waiting mover, and the player's `alertdialog`. The
 * squares are chosen with the arrows under the map, which every width has. */
async function scanMoveScreens(browser: Browser, colorScheme: 'light' | 'dark', width: number): Promise<void> {
  const viewport = { width, height: 900 };
  const master = await browser.newContext({ storageState: authStatePath('Mestre Teste'), colorScheme, viewport, ...featShotScale });
  const player = await browser.newContext({ storageState: authStatePath('Jogador Teste'), colorScheme, viewport });
  const m = await master.newPage();
  const p = await player.newPage();
  const where = `(${colorScheme}, ${width}px)`;
  let campaignId = '';
  const nudge = async (name: string, times = 1) => {
    for (let i = 0; i < times; i++) {
      await p.getByRole('button', { name }).click();
    }
  };
  try {
    await m.goto('/');
    await p.goto('/');
    const table = await tableForCombat(m, p, `Acessibilidade movimento ${Date.now()}`, true, true, { sheet: pensantusCasting });
    campaignId = table.campaignId;
    await paintRPC(m, table, 'MAP_LAYER_DIFFICULT_TERRAIN', 1, [[4, 7]]);
    await paintRPC(m, table, 'MAP_LAYER_WALL', 1, [[5, 5]]);
    await paintRPC(m, table, 'MAP_LAYER_COVER', 1, [[7, 8]]);
    await beginAttackCombatRPC(
      m,
      table,
      { Pensantus: 20, 'Goblin 1': 15, 'Capitão Goblin': 10, 'Goblin 2': 4 },
      { 'Capitão Goblin': [9, 9], 'Goblin 1': [6, 7], 'Goblin 2': [15, 11] },
    );

    // The player's turn: "Mover" with nothing chosen, then a square with a cost and the warning.
    await openSessionPage(p, campaignId);
    await openSessionPage(m, campaignId);
    await expect(p.getByRole('heading', { name: 'Sua vez, Pensantus' })).toBeVisible();
    await p.getByRole('button', { name: 'Mover', exact: true }).click();
    await expect(p.getByRole('heading', { name: 'Mover Pensantus' })).toBeVisible();
    await expectScreenPasses(p, `Mover, nada escolhido ${where}`);
    await nudge('Um quadrado para a esquerda');
    await expect(p.getByText('Mover 3,0 m', { exact: true })).toBeVisible();
    await expect(p.getByText('Sair do alcance do Goblin 1 pode provocar um ataque de oportunidade.')).toBeVisible();
    await expectScreenPasses(p, `Mover, custo e aviso de ataque de oportunidade ${where}`);
    await nudge('Um quadrado para a direita');
    await nudge('Um quadrado para cima', 2);
    await expect(p.getByRole('alert').filter({ hasText: 'Sem caminho reto' })).toBeVisible();
    await expectScreenPasses(p, `Mover, parede recusada ${where}`);

    // Saltar: the limits and the circle, then the height.
    await pickRadio(p, 'Saltar');
    await expect(p.getByRole('heading', { name: 'Saltar Pensantus' })).toBeVisible();
    await expectScreenPasses(p, `Saltar, distância ${where}`);
    await pickRadio(p, 'Altura');
    await expect(p.getByRole('button', { name: 'Aumentar a altura em 0,3 m' })).toBeVisible();
    await expectScreenPasses(p, `Saltar, altura ${where}`);
    await pickRadio(p, 'Andar');

    // The move that provokes: the turn waits for the master, who has the prompt.
    await nudge('Um quadrado para a esquerda');
    await p.getByRole('button', { name: 'Mover para cá' }).click();
    await expect(p.getByRole('status').filter({ hasText: 'Esperando o mestre.' })).toBeVisible();
    await expectScreenPasses(p, `Sua vez, esperando a reação do mestre ${where}`);
    const card = m.getByRole('group', { name: 'Ataque de oportunidade de Goblin 1' });
    await expect(card.getByRole('button', { name: 'Não atacar' })).toBeFocused();
    await expectScreenPasses(m, `Ataque de oportunidade, a pergunta do mestre ${where}`);
    await card.getByRole('button', { name: 'Não atacar' }).click();
    await expect(card).toHaveCount(0);

    // Cover: the target list, and the master's order with the mark in place.
    await p.getByRole('button', { name: 'Atacar com Raio de Fogo' }).click();
    await viaTargetList(p, p.getByRole('dialog'));
    await expect(p.locator('label', { hasText: 'Capitão Goblin' })).toContainText('Meia cobertura (do mapa)');
    await expectScreenPasses(p, `Atacar, alvos com cobertura ${where}`);
    await p.getByRole('button', { name: 'Fechar' }).click();
    const order = m.getByRole('region', { name: 'Ordem de iniciativa' });
    await openOrderRow(m, 'Capitão Goblin');
    await expect(order.getByText('Meia cobertura (do mapa) contra o Pensantus').first()).toBeVisible();
    await expectScreenPasses(m, `Ordem do mestre, com a cobertura contra quem tem a vez ${where}`);
    await openOrderRow(m, 'Capitão Goblin');
    await order.getByRole('button', { name: 'Marcar cobertura de Capitão Goblin' }).click();
    await expect(order.getByRole('radiogroup', { name: 'Cobertura marcada de Capitão Goblin' })).toBeVisible();
    await expectScreenPasses(m, `Marcar cobertura, no lugar ${where}`);
    await pickRadio(order, 'Três quartos');
    await expect(order.getByText('Três quartos (marcada pelo mestre) contra o Pensantus')).toBeVisible();
    await order.getByRole('button', { name: 'Fechar' }).click();
    await openOrderRow(m, 'Goblin 2');
    await order.getByRole('button', { name: 'Mais ações para Goblin 2' }).click();
    await m.getByRole('menuitem', { name: 'Marcar como aliado' }).click();
    await expect(order.getByText('Aliado')).toBeVisible();
    await expectScreenPasses(m, `Ordem do mestre, com "Aliado" e a marca ${where}`);

    // The player's `alertdialog`: Goblin 1 has the turn and leaves Pensantus's reach.
    await p.getByRole('button', { name: 'Encerrar turno' }).click();
    await p.getByRole('button', { name: 'Encerrar turno' }).click();
    // On a phone the opened rows left "Turno" for the tab "Ordem".
    await openTurn(m);
    await expect(m.getByText('Vez do Goblin 1')).toBeVisible();
    // It steps next to Pensantus (who moved away), then out of his reach again.
    const now = await getEncounterRPC(m, campaignId);
    const goblin = now.combatants.find((c) => c.label === 'Goblin 1')!.id;
    for (const col of [5, 9]) {
      await combatRPC(m, 'MoveCombatant', { campaignId, encounterId: now.id, combatantId: goblin, col, row: 7 });
    }
    const prompt = p.getByRole('alertdialog', { name: 'Ataque de oportunidade' });
    await expect(prompt.getByRole('button', { name: 'Não atacar' })).toBeFocused();
    await expectScreenPasses(p, `Ataque de oportunidade, o aviso do jogador ${where}`);
    await expectScreenPasses(m, `Ataque de oportunidade, esperando um jogador ${where}`);
    await prompt.getByRole('button', { name: 'Não atacar' }).click();
    await expect(prompt).toHaveCount(0);
  } finally {
    if (campaignId) {
      await endOpenSessionRPC(m, campaignId);
    }
    await master.close();
    await player.close();
  }
}

test('mover, saltar, a cobertura e o ataque de oportunidade passam no axe e nas conferências de layout no tema claro, no desktop', { tag: ['@a11y', '@MR-034'] }, async ({ browser }) => {
  test.setTimeout(300_000);
  await scanMoveScreens(browser, 'light', 1280);
});

test('mover, saltar, a cobertura e o ataque de oportunidade passam no axe e nas conferências de layout no tema escuro, no celular', { tag: ['@a11y', '@MR-034'] }, async ({ browser }) => {
  test.setTimeout(300_000);
  await scanMoveScreens(browser, 'dark', 390);
});

test('mover e a pergunta do ataque de oportunidade passam no axe no tema claro, no celular de 320', { tag: ['@a11y', '@MR-034'] }, async ({ browser }) => {
  test.setTimeout(300_000);
  await scanMoveScreens(browser, 'light', 320);
});

/** Passes the screen's checks and does not scroll sideways. */
async function scanWhole(page: Page, screen: string): Promise<void> {
  await expectScreenPasses(page, screen);
  const wide = await page.evaluate(() => document.documentElement.scrollWidth - document.documentElement.clientWidth);
  expect(wide, `${screen}: a página rola de lado em ${wide}px`).toBeLessThanOrEqual(0);
}

/** "A pé" or "Voando" and prone on a map (#1229, #1164): the raven's "Mover" page and the choice on the master's map head. */
async function scanWaysScreens(browser: Browser, colorScheme: 'light' | 'dark', width: number): Promise<void> {
  const t = await flyingTable(browser, 'Acessibilidade voo', { width, colorScheme });
  const { m, p, campaignId } = t;
  const where = `(${colorScheme}, ${width}px)`;
  try {
    await m.goto(sessionRoute(campaignId));
    // The choice is for the master's drags: a phone's cropped map has none.
    if (width === 1280) {
      await expect(m.getByRole('radiogroup', { name: 'Nanquim: a pé ou voando' })).toBeVisible();
      await scanWhole(m, `O mapa do mestre com a escolha ${where}`);
    }
    await p.goto(sessionRoute(campaignId));
    await p.getByRole('button', { name: 'Mover o Nanquim' }).click();
    const ways = p.getByRole('radiogroup', { name: 'A pé ou voando' });
    await expect(ways).toBeVisible();
    await scanWhole(p, `Mover, voando ${where}`);
    await pickRadio(ways, 'A pé');
    await tapNanquim(p, campaignId);
    await expect(p.getByRole('status').filter({ hasText: 'Mover 0,0 m' })).toBeVisible();
    await scanWhole(p, `Mover, a pé no próprio quadrado ${where}`);
    // "Voando" is off for a prone creature on the ground: the raven lands first.
    await p.getByRole('button', { name: 'Mover para cá' }).click();
    await p.getByRole('button', { name: 'Mover o Nanquim' }).click();
    await proneRPC(m, campaignId, 'Nanquim');
    await expect(p.getByText('Levante-se antes de saltar ou voar.')).toBeVisible();
    await scanWhole(p, `Mover, derrubado com os dois deslocamentos ${where}`);
  } finally {
    await t.done();
  }
}

/** A prone creature that only walks (#1164), and a long jump that drags a grappled creature (#1161). */
async function scanDragScreens(browser: Browser, colorScheme: 'light' | 'dark', width: number): Promise<void> {
  const t = await movingTable(browser, 'Acessibilidade arrasto', { Toren: 20, 'Goblin 1': 15, 'Capitão Goblin': 10, 'Goblin 2': 4 }, {
    at: { 'Goblin 1': [6, 7] },
    character: { build: toren, sheet: torenSheet },
    viewport: { width, height: 900 },
    colorScheme,
  });
  const { m, p, campaignId } = t;
  const where = `(${colorScheme}, ${width}px)`;
  try {
    await grappleRPC(p, m, campaignId, 'Toren', 'Goblin 1');
    await openSessionPage(p, campaignId);
    await p.getByRole('button', { name: 'Mover', exact: true }).click();
    await pickRadio(p, 'Saltar');
    await tapSquare(p, 4, 7);
    await expect(p.getByTestId('drag-text')).toBeVisible();
    await scanWhole(p, `Saltar arrastando, a marca e a frase ${where}`);
    await proneRPC(m, campaignId, 'Toren');
    await expect(p.getByRole('radio', { name: 'Saltar' })).toBeDisabled();
    await scanWhole(p, `Mover, derrubado que só anda ${where}`);
  } finally {
    await t.done();
  }
}

/** #964: the halfling's two previews, through a larger creature and through one of its own size. */
async function scanHalflingScreens(browser: Browser, colorScheme: 'light' | 'dark', width: number): Promise<void> {
  await halflingPath(browser, 'Acessibilidade halfling', { width, colorScheme }, (p, screen) => scanWhole(p, `${screen} (${colorScheme}, ${width}px)`));
}

for (const [scheme, width] of [['light', 1280], ['dark', 1280], ['light', 390], ['dark', 390], ['light', 320]] as const) {
  for (const [title, scan] of [
    ['a escolha de andar ou voar', scanWaysScreens],
    ['o salto que arrasta e o derrubado', scanDragScreens],
    ['o halfling entre criaturas', scanHalflingScreens],
  ] as const) {
    test(`${title} passa no axe e nas conferências de layout no tema ${scheme === 'light' ? 'claro' : 'escuro'}, em ${width}px`, { tag: ['@a11y', '@MR-034'] }, async ({ browser }) => {
      test.setTimeout(300_000);
      await scan(browser, scheme, width);
    });
  }
}

/** The reaction window of an NPC (PM-04): the player's wait, the master's card of the Mago for Escudo and for
 * Contramágica, and the concentration save's prompt. */
async function scanReactionScreens(browser: Browser, colorScheme: 'light' | 'dark', width: number): Promise<void> {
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
    const table = await tableForCombat(m, p, `Acessibilidade reações ${Date.now()}`, true, true, { sheet: pensantusCasting });
    campaignId = table.campaignId;
    // The Mago joins at the start with the lowest face (the master cannot set an initiative once the combat runs).
    const begun = await beginAttackCombatRPC(m, table, { Pensantus: 20, 'Capitão Goblin': 15, 'Goblin 1': 5, 'Goblin 2': 4, Mago: 1 }, { ...attackCombatSquares, Mago: [8, 8] }, [], ['monster:mage']);
    const mage = begun.combatants.find((c) => c.label.startsWith('Mago'))!;
    let enc = begun;
    await openSessionPage(m, campaignId);
    await openSessionPage(p, campaignId);

    // Escudo of the Mago: the player's wait, then the master's card.
    await p.getByRole('button', { name: 'Atacar com Raio de Fogo' }).click();
    const sheet = p.getByRole('dialog', { name: 'Atacar com Raio de Fogo' });
    await viaTargetList(p, sheet);
    await sheet.locator('label', { hasText: mage.label }).click();
    await sheet.getByRole('button', { name: 'Digitar o resultado' }).click();
    await p.getByLabel(/Role 1d20 para Raio de Fogo/).fill('10');
    await p.getByRole('button', { name: 'Confirmar 10' }).click();
    await expect(p.getByText('Esperando o mestre.').first()).toBeVisible();
    await p.getByRole('button', { name: 'Voltar à sua vez' }).click();
    await expect(p.getByRole('status').filter({ hasText: 'Esperando o mestre.' })).toBeVisible();
    await expectScreenPasses(p, `Esperando o mestre, a reação de um NPC ${where}`);
    const card = m.getByRole('region', { name: mage.label });
    await expect(card.getByRole('button', { name: `Usar Escudo Arcano pelo ${mage.label}` })).toBeVisible();
    await expectScreenPasses(m, `A reação do Mago, Escudo Arcano ${where}`);
    await card.getByRole('button', { name: 'Deixar passar' }).click();
    await expect(p.getByRole('status').filter({ hasText: 'Esperando o mestre.' })).toHaveCount(0);

    // Contramágica of the Mago against Pensantus's cast, on his next turn.
    enc = await getEncounterRPC(m, campaignId);
    await combatRPC(m, 'EndTurn', { campaignId, encounterId: enc.id, expectedCombatantId: enc.combatants.find((c) => c.label === 'Pensantus')!.id, discardPendingDamage: true });
    enc = await passTurnsToAndWait(m, campaignId, 'Pensantus', m);
    const id = (label: string) => enc.combatants.find((c) => c.label === label)!.id;
    const cast = await callRPC(p, 'meurpg.play.v1.CombatService/CastSpell', {
      campaignId,
      encounterId: enc.id,
      casterId: id('Pensantus'),
      spellKey: 'spell:magic-missile',
      slot: { level: 1 },
      targets: [{ combatantId: id('Goblin 1'), darts: 3 }],
      idempotencyKey: crypto.randomUUID(),
    });
    expect(cast.ok(), await cast.text()).toBeTruthy();
    await expect(card.getByRole('button', { name: /Usar Contramágica/ })).toBeVisible();
    await expectScreenPasses(p, `Esperando o mestre, uma conjuração ${where}`);
    await expectScreenPasses(m, `A reação do Mago, Contramágica ${where}`);
    await card.getByRole('button', { name: 'Deixar passar' }).click();
  } finally {
    if (campaignId) {
      await endOpenSessionRPC(m, campaignId);
    }
    await master.close();
    await player.close();
  }
}

test('as reações dos NPCs passam no axe e nas conferências de layout no tema claro, no desktop', { tag: ['@a11y', '@PM-04'] }, async ({ browser }) => {
  test.setTimeout(400_000);
  await scanReactionScreens(browser, 'light', 1280);
});

test('as reações dos NPCs passam no axe e nas conferências de layout no tema escuro, no celular', { tag: ['@a11y', '@PM-04'] }, async ({ browser }) => {
  test.setTimeout(400_000);
  await scanReactionScreens(browser, 'dark', 390);
});

/** The reaction of an NPC that senses without sight: a blinded Morcego gigante (blindsight) offered the opportunity attack as
 * Pensantus walks away, and a Lich (truesight) asked about Contramágica against him while he is invisible. The player's page
 * names no sense. */
async function scanSenseReactionScreens(browser: Browser, colorScheme: 'light' | 'dark', width: number): Promise<void> {
  const viewport = { width, height: 900 };
  const master = await browser.newContext({ storageState: authStatePath('Mestre Teste'), colorScheme, viewport, ...featShotScale });
  const player = await browser.newContext({ storageState: authStatePath('Jogador Teste'), colorScheme, viewport });
  const m = await master.newPage();
  const p = await player.newPage();
  const where = `(${colorScheme}, ${width}px)`;
  const senseHint = /às cegas|visão verdadeira|sentido sísmico/i;
  let campaignId = '';
  try {
    await m.goto('/');
    await p.goto('/');
    const table = await tableForCombat(m, p, `Acessibilidade sentidos ${Date.now()}`, true, true, { sheet: pensantusCasting });
    campaignId = table.campaignId;
    let enc = await beginAttackCombatRPC(
      m,
      table,
      { Pensantus: 20, 'Capitão Goblin': 15, 'Goblin 1': 5, 'Goblin 2': 4, 'Morcego gigante': 8, Lich: 9 },
      { ...attackCombatSquares, 'Morcego gigante': [3, 7], Lich: [8, 8] },
      [],
      ['monster:giant-bat', 'monster:lich'],
    );
    await openSessionPage(m, campaignId);
    await openSessionPage(p, campaignId);
    enc = await setConditionsRPC(m, campaignId, enc, 'Morcego gigante', ['condition:blinded']);
    await waitForEncounterRevision([m, p], enc);
    const id = (label: string) => enc.combatants.find((c) => c.label === label)!.id;

    // The blinded bat feels Pensantus leave its reach.
    await combatRPC(p, 'MoveCombatant', { campaignId, encounterId: enc.id, combatantId: id('Pensantus'), col: 7, row: 7 });
    await expect(p.getByRole('status').filter({ hasText: 'Esperando o mestre.' })).toBeVisible();
    await expect(p.getByText(senseHint)).toHaveCount(0);
    await expectScreenPasses(p, `Sentidos, esperando o ataque de oportunidade ${where}`);
    const offer = m.getByRole('group', { name: 'Ataque de oportunidade de Morcego gigante' });
    await expect(offer.getByRole('button', { name: 'Não atacar' })).toBeVisible();
    await expectScreenPasses(m, `Sentidos, a oferta do morcego cego ${where}`);
    await offer.getByRole('button', { name: 'Não atacar' }).click();
    await expect(offer).toHaveCount(0);

    // The Lich sees the invisible caster.
    enc = await setConditionsRPC(m, campaignId, await getEncounterRPC(m, campaignId), 'Pensantus', ['condition:invisible']);
    await waitForEncounterRevision([m, p], enc);
    const cast = await callRPC(p, 'meurpg.play.v1.CombatService/CastSpell', {
      campaignId,
      encounterId: enc.id,
      casterId: id('Pensantus'),
      spellKey: 'spell:magic-missile',
      slot: { level: 1 },
      targets: [{ combatantId: id('Goblin 1'), darts: 3 }],
      idempotencyKey: crypto.randomUUID(),
    });
    expect(cast.ok(), await cast.text()).toBeTruthy();
    const card = m.getByRole('region', { name: 'Lich' });
    await expect(card.getByRole('button', { name: /Usar Contramágica/ })).toBeVisible();
    await expect(p.getByText(senseHint)).toHaveCount(0);
    await expectScreenPasses(p, `Sentidos, esperando a Contramágica ${where}`);
    await expectScreenPasses(m, `Sentidos, a Contramágica do Lich ${where}`);
    await card.getByRole('button', { name: 'Deixar passar' }).click();
  } finally {
    if (campaignId) {
      await endOpenSessionRPC(m, campaignId);
    }
    await master.close();
    await player.close();
  }
}

test('as reações de um NPC que percebe sem ver passam no axe e nas conferências de layout no tema claro, no desktop', { tag: ['@a11y', '@PM-04'] }, async ({ browser }) => {
  test.setTimeout(400_000);
  await scanSenseReactionScreens(browser, 'light', 1280);
});

test('as reações de um NPC que percebe sem ver passam no axe e nas conferências de layout no tema escuro, no celular', { tag: ['@a11y', '@PM-04'] }, async ({ browser }) => {
  test.setTimeout(400_000);
  await scanSenseReactionScreens(browser, 'dark', 390);
});

/** The fighter's turn (Etapa 6, slice 6.5c): Extra Attack's "1 ataque restante", Retomar o
 * Fôlego's sheet and Surto de Ação's note. */
async function scanFighterScreens(browser: Browser, colorScheme: 'light' | 'dark', width: number): Promise<void> {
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
    const table = await tableForCombat(m, p, `Acessibilidade guerreiro ${Date.now()}`, true, true, { build: toren, sheet: torenSheet });
    campaignId = table.campaignId;
    await beginAttackCombatRPC(m, table, { Toren: 20, 'Capitão Goblin': 15, 'Goblin 1': 5, 'Goblin 2': 4 });
    await adjustVitalsRPC(m, campaignId, table.characterId, { hitPointsCurrent: 20 });
    const start = await getEncounterRPC(m, campaignId);
    await combatRPC(m, 'MoveCombatant', { campaignId, encounterId: start.id, combatantId: start.combatants.find((c) => c.label === 'Toren')!.id, col: 8, row: 9 });
    await openSessionPage(p, campaignId);
    const groups = p.getByRole('region', { name: 'O que você pode fazer' });
    await expectScreenPasses(p, `Guerreiro, a vez com as habilidades ${where}`);
    await openActionTab(p, 'Guerreiro');
    await expectScreenPasses(p, `Guerreiro, a aba da classe ${where}`);
    await openActionTab(p, 'Ataques');
    await groups.getByRole('button', { name: /^Atacar com Espada/ }).click();
    const sheet = p.getByRole('dialog', { name: /Atacar com Espada/ });
    await viaTargetList(p, sheet);
    await sheet.locator('label', { hasText: 'Goblin 1' }).click();
    await p.getByRole('button', { name: 'Digitar o resultado' }).click();
    await p.getByLabel(/Role 1d20/).fill('1');
    await p.getByRole('button', { name: 'Confirmar 1' }).click();
    await expect(p.getByText('Você ainda tem 1 ataque desta ação.')).toBeVisible();
    await p.getByRole('button', { name: 'Voltar à sua vez' }).click();
    // The card and, on a phone, the sticky bar both say it with the Ação's shape.
    await expect(p.getByRole('listitem', { name: 'Ação, 1 ataque restante' }).first()).toBeVisible();
    await expectScreenPasses(p, `Ataque Extra, um ataque restante ${where}`);
    await openActionTab(p, 'Guerreiro');
    await groups.getByRole('button', { name: 'Usar Retomar o Fôlego' }).click();
    await expectScreenPasses(p, `Retomar o Fôlego, antes de rolar ${where}`);
    await p.getByRole('button', { name: 'Digitar o resultado' }).click();
    await p.getByLabel(/Role 1d10/).fill('7');
    await expectScreenPasses(p, `Retomar o Fôlego, rolagem física ${where}`);
    await p.getByRole('button', { name: 'Confirmar 7' }).click();
    await expect(p.getByText(/\d+ PV recuperados/)).toBeVisible();
    await expectScreenPasses(p, `Retomar o Fôlego, resultado ${where}`);
    await p.getByRole('button', { name: 'Voltar à sua vez' }).click();
    await openActionTab(p, 'Guerreiro');
    await expectScreenPasses(p, `Guerreiro, a aba da classe com o Ação bônus usado ${where}`);
    await openSpentGroup(p, 'Ação bônus');
    await expectScreenPasses(p, `Guerreiro, o Ação bônus usado aberto ${where}`);
    await groups.getByRole('button', { name: 'Usar Surto de Ação' }).click();
    await expect(groups.getByText('Surto de Ação: você tem outra ação.')).toBeVisible();
    await expectScreenPasses(p, `Surto de Ação, a nota ${where}`);
  } finally {
    if (campaignId) {
      await endOpenSessionRPC(m, campaignId);
    }
    await master.close();
    await player.close();
  }
}

test('o guerreiro (Ataque Extra, Retomar o Fôlego, Surto de Ação) passa no axe e nas conferências de layout no tema escuro, no desktop', { tag: ['@a11y', '@MR-014'] }, async ({ browser }) => {
  test.setTimeout(240_000);
  await scanFighterScreens(browser, 'dark', 1280);
});

test('o guerreiro (Ataque Extra, Retomar o Fôlego, Surto de Ação) passa no axe e nas conferências de layout no tema claro, no celular', { tag: ['@a11y', '@MR-014'] }, async ({ browser }) => {
  test.setTimeout(240_000);
  await scanFighterScreens(browser, 'light', 390);
});

/** The joint turn (MR-013, E8-01): the master's card and boxes, the player's
 * pill, the other members' card, "Encerrar a minha parte" and its question, the
 * state after the part ended, and the goblins' turn (a group of NPCs alone). */
async function scanJointTurnScreens(browser: Browser, colorScheme: 'light' | 'dark', width: number): Promise<void> {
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
    const joint = await jointTable(m, p, `Acessibilidade turno conjunto ${Date.now()}`);
    campaignId = joint.table.campaignId;
    await beginJointCombat(m, joint);

    await m.goto(`/campaigns/${campaignId}/session`);
    await expect(m.getByRole('heading', { name: /^Turno conjunto: / })).toBeVisible();
    await expectScreenPasses(m, `Turno conjunto, visto pelo mestre ${where}`);
    await openSessionPage(p, campaignId);
    await expect(p.getByRole('heading', { name: 'Sua vez, Pensantus' })).toBeVisible();
    await expectScreenPasses(p, `Turno conjunto, a vez do jogador ${where}`);
    await p.getByRole('button', { name: 'Encerrar a minha parte' }).click();
    await expect(p.getByRole('alertdialog', { name: 'Encerrar a sua parte?' })).toBeVisible();
    await expectScreenPasses(p, `Encerrar a minha parte, com pergunta ${where}`);
    await p.getByRole('alertdialog').getByRole('button', { name: 'Encerrar a minha parte' }).click();
    await expect(p.getByRole('heading', { name: 'Você encerrou a sua parte' })).toBeVisible();
    await expectScreenPasses(p, `Turno conjunto, depois de encerrar ${where}`);
    await expectScreenPasses(m, `Turno conjunto, uma parte encerrada ${where}`);

    await endPartRPC(m, campaignId, 'Brisa');
    await expect(p.getByRole('heading', { name: 'Vez dos Goblins' })).toBeVisible();
    await expectScreenPasses(p, `Vez de um grupo de NPCs, jogador ${where}`);
    await expectScreenPasses(m, `Vez de um grupo de NPCs, mestre ${where}`);
  } finally {
    if (campaignId) {
      await endOpenSessionRPC(m, campaignId);
    }
    await master.close();
    await player.close();
  }
}

test('o turno conjunto passa no axe e nas conferências de layout no tema claro, no desktop', { tag: ['@a11y', '@MR-013'] }, async ({ browser }) => {
  test.setTimeout(240_000);
  await scanJointTurnScreens(browser, 'light', 1280);
});

test('o turno conjunto passa no axe e nas conferências de layout no tema escuro, no celular', { tag: ['@a11y', '@MR-013'] }, async ({ browser }) => {
  test.setTimeout(240_000);
  await scanJointTurnScreens(browser, 'dark', 390);
});

test('o turno conjunto passa no axe e nas conferências de layout no celular de 320', { tag: ['@a11y', '@MR-013'] }, async ({ browser }) => {
  test.setTimeout(240_000);
  await scanJointTurnScreens(browser, 'light', 320);
});

/** "Reviver" (RN-03, PM-08d states 1 and 5): the master's dead page with "Reviver", the question in place, the refusal because the player
 * made another character, and the owner's dead page with "E agora?". */
async function scanReviveScreens(browser: Browser, colorScheme: 'light' | 'dark', width: number): Promise<void> {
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
      name: `Acessibilidade reviver ${Date.now()}`,
      xpMode: 'XP_MODE_ENEMIES',
    });
    const campaignId = (await created.json()).campaign.id as string;
    const invite = await callRPC(page, 'meurpg.campaigns.v1.CampaignService/CreateInvite', {
      campaignId,
      maxUses: 1,
      expiresIn: '86400s',
      requiresApproval: false,
    });
    const { token } = await invite.json();
    await playerPage.goto('/');
    const accepted = await callRPC(playerPage, 'meurpg.campaigns.v1.CampaignService/AcceptInvite', { token });
    expect(accepted.ok()).toBeTruthy();
    const character = await createCharacterRPC(playerPage, campaignId, characterRpcBody('PLAYER', pensantus));
    const characterId = (await character.json()).character.id as string;
    const dead = await callRPC(page, 'meurpg.characters.v1.CharacterService/MarkCharacterDead', { campaignId, characterId });
    expect(dead.status()).toBe(200);
    const route = `/campaigns/${campaignId}/characters/${characterId}`;

    await open(page, route);
    await expect(page.getByRole('button', { name: 'Reviver', exact: true })).toBeVisible();
    await expectScreenPasses(page, `Reviver, a ficha do morto ${where}`);
    await page.getByRole('button', { name: 'Reviver', exact: true }).click();
    await expect(page.getByRole('button', { name: `Reviver ${pensantus.name}` })).toBeFocused();
    await expectScreenPasses(page, `Reviver, a confirmação ${where}`);

    await open(playerPage, route);
    await expect(playerPage.getByRole('heading', { name: 'E agora?' })).toBeVisible();
    await expectScreenPasses(playerPage, `O jogador do morto, "E agora?" ${where}`);

    const replacement = await createCharacterRPC(playerPage, campaignId, characterRpcBody('PLAYER', { ...pensantus, name: 'Personagem Novo' }));
    expect(replacement.status()).toBe(200);
    await page.getByRole('button', { name: `Reviver ${pensantus.name}` }).click();
    await expect(page.getByRole('alert').filter({ hasText: 'já tem outro personagem vivo' })).toBeVisible();
    await expectScreenPasses(page, `Reviver, o jogador já tem outro personagem ${where}`);
  } finally {
    await playerContext.close();
    await context.close();
  }
}

test('reviver passa no axe e nas conferências de layout no tema claro, no desktop', { tag: ['@a11y', '@RN-03'] }, async ({ browser }) => {
  await scanReviveScreens(browser, 'light', 1280);
});

test('reviver passa no axe e nas conferências de layout no tema escuro, no celular', { tag: ['@a11y', '@RN-03'] }, async ({ browser }) => {
  await scanReviveScreens(browser, 'dark', 390);
});

/** The dead of a combat and the master's question about Revivify (RN-03, RN-10; PM-08d states 2b and 4): "Mortos nesta luta" under the
 * order with the tag, the switch off and on (the notice only the master reads), and the dialog of a cast outside a combat waiting for him. */
async function scanDeathsScreens(browser: Browser, colorScheme: 'light' | 'dark', width: number): Promise<void> {
  test.setTimeout(180_000);
  const viewport = { width, height: 900 };
  const master = await browser.newContext({ storageState: authStatePath('Mestre Teste'), colorScheme, viewport, ...featShotScale });
  const player = await browser.newContext({ storageState: authStatePath('Jogador Teste'), colorScheme, viewport });
  const m = await master.newPage();
  const p = await player.newPage();
  const where = `(${colorScheme}, ${width}px)`;
  try {
    await m.goto('/');
    await p.goto('/');
    const table = await tableForCombat(m, p, `Acessibilidade mortos ${Date.now()}`, true, true);
    const { campaignId } = table;
    const enc = await beginAttackCombatRPC(m, table, { 'Capitão Goblin': 20, 'Goblin 1': 12, 'Goblin 2': 3, Pensantus: 15 });
    const fallen = enc.combatants.find((c) => c.label === 'Goblin 1')!;
    await combatRPC(m, 'AdjustCombatantHitPoints', { campaignId, encounterId: enc.id, combatantId: fallen.id, damage: 999 });

    await openSessionPage(m, campaignId);
    const block = m.getByRole('region', { name: /^Mortos nesta luta/ });
    await expect(block).toContainText('Mortos nesta luta (1)');
    await expect(block).toContainText('Cabe em Revivificar');
    await expect(block.getByRole('button', { name: 'Reviver' })).toHaveCount(0);
    await expectScreenPasses(m, `Mortos nesta luta ${where}`);

    await block.getByRole('switch', { name: 'Revivificar não funciona nesta morte' }).click();
    await expect(block).toContainText('Revivificar não vai aparecer para ele.');
    await expect(block).not.toContainText('Cabe em Revivificar');
    await expectScreenPasses(m, `Mortos nesta luta, o interruptor ligado ${where}`);

    // A cast outside a combat waits for the master: the dialog with the focus on its first button.
    const cast = {
      requests: [
        {
          id: crypto.randomUUID(),
          status: 'REVIVIFY_REQUEST_STATUS_PENDING',
          casterName: 'Ilaria',
          targetName: 'Toren',
          createdAt: new Date().toISOString(),
        },
      ],
    };
    await m.route('**/meurpg.play.v1.RevivifyService/ListRevivifyRequests', (r) =>
      r.fulfill({ status: 200, contentType: 'application/json', body: JSON.stringify(cast) }),
    );
    await openSessionPage(m, campaignId);
    const ask = m.getByRole('alertdialog', { name: 'Ilaria quer conjurar Revivificar em Toren' });
    await expect(ask).toBeVisible();
    await expect(ask.getByRole('button', { name: 'Faz menos de 1 minuto' })).toBeFocused();
    await expectScreenPasses(m, `Revivificar fora de combate, a pergunta do mestre ${where}`);
    await m.unroute('**/meurpg.play.v1.RevivifyService/ListRevivifyRequests');
  } finally {
    await player.close();
    await master.close();
  }
}

test('os mortos da luta e a pergunta de Revivificar passam no axe e nas conferências de layout no tema claro, no desktop', { tag: ['@a11y', '@RN-03', '@RN-10'] }, async ({ browser }) => {
  await scanDeathsScreens(browser, 'light', 1280);
});

test('os mortos da luta e a pergunta de Revivificar passam no axe e nas conferências de layout no tema escuro, no celular', { tag: ['@a11y', '@RN-03', '@RN-10'] }, async ({ browser }) => {
  await scanDeathsScreens(browser, 'dark', 390);
});

/** Revivificar (RN-03, RN-10; PM-08d states 2, 2b and 3): the sheet's three steps in a combat (the target, the diamonds not ticked and
 * ticked, the result), outside a combat (the target with the master's confirmation, the wait, his "no") and the notice the revived
 * character's player reads. */
async function scanRevivifyScreens(browser: Browser, colorScheme: 'light' | 'dark', width: number): Promise<void> {
  test.setTimeout(300_000);
  const viewport = { width, height: 900 };
  const master = await browser.newContext({ storageState: authStatePath('Mestre Teste'), colorScheme, viewport, ...featShotScale });
  const player = await browser.newContext({ storageState: authStatePath('Jogador Teste'), colorScheme, viewport });
  const m = await master.newPage();
  const p = await player.newPage();
  const where = `(${colorScheme}, ${width}px)`;
  const sheetOf = (page: Page) => page.getByRole('dialog', { name: /^Revivificar/ });
  const campaigns = [] as string[];
  try {
    await m.goto('/');
    await p.goto('/');

    // In a combat.
    const fight = await combatWithTwoDown(m, p, `Acessibilidade revivificar ${Date.now()}`);
    campaigns.push(fight.table.campaignId);
    await openSessionPage(p, fight.table.campaignId);
    await openActionTab(p, 'Magias');
    await p.getByRole('button', { name: 'Conjurar Revivificar' }).click();
    let sheet = sheetOf(p);
    await expect(sheet.getByRole('radiogroup', { name: 'Quem morreu por perto' })).toContainText('Goblin 1');
    await expectScreenPasses(p, `Revivificar, o alvo ${where}`);
    await sheet.getByRole('button', { name: 'Próximo' }).click();
    await expect(sheet.getByRole('heading', { name: 'Revivificar em Goblin 1' })).toBeFocused();
    await expectScreenPasses(p, `Revivificar, confirmar sem os diamantes ${where}`);
    await sheet.getByText('Tenho os diamantes', { exact: true }).click();
    await expectScreenPasses(p, `Revivificar, confirmar com os diamantes ${where}`);
    await sheet.getByRole('button', { name: 'Conjurar Revivificar' }).click();
    await expect(sheet.getByRole('status').filter({ hasText: 'Goblin 1 voltou à vida.' })).toBeVisible();
    await expectScreenPasses(p, `Revivificar, o resultado ${where}`);
    await endOpenSessionRPC(m, fight.table.campaignId);

    // Outside a combat.
    const dead = await tableWithDead(m, p, `Acessibilidade revivificar fora ${Date.now()}`, true);
    campaigns.push(dead.campaignId);
    await openSessionPage(m, dead.campaignId);
    await openSessionPage(p, dead.campaignId);
    await openSheetTab(p);
    await p.getByRole('button', { name: 'Revivificar', exact: true }).click();
    sheet = sheetOf(p);
    await expect(sheet).toContainText('O mestre confirma que faz menos de 1 minuto.');
    await expectScreenPasses(p, `Revivificar fora de combate, o alvo ${where}`);
    await sheet.getByRole('button', { name: 'Próximo' }).click();
    await sheet.getByText('Tenho os diamantes', { exact: true }).click();
    await sheet.getByRole('button', { name: 'Conjurar Revivificar' }).click();
    await expect(sheet.getByRole('status').filter({ hasText: 'Esperando o mestre' })).toBeVisible();
    await expectScreenPasses(p, `Revivificar fora de combate, esperando o mestre ${where}`);
    await m.getByRole('alertdialog', { name: 'Ilaria quer conjurar Revivificar em Toren' }).getByRole('button', { name: 'Já passou' }).click();
    await expect(sheet.getByRole('status').filter({ hasText: 'O mestre disse que não dá.' })).toBeVisible();
    await expectScreenPasses(p, `Revivificar fora de combate, o mestre disse que não ${where}`);
    await endOpenSessionRPC(m, dead.campaignId);

    // The notice of the one who lives again.
    const only = await tableWithDead(m, p, `Acessibilidade voltou ${Date.now()}`, false);
    campaigns.push(only.campaignId);
    await openSessionPage(p, only.campaignId);
    await reviveRPC(m, only.campaignId, only.deadId);
    await expect(p.getByRole('status').filter({ hasText: 'Você voltou à vida.' })).toContainText('Está com 1 PV.');
    await expectScreenPasses(p, `Você voltou à vida ${where}`);
  } finally {
    for (const id of campaigns) {
      await endOpenSessionRPC(m, id);
    }
    await player.close();
    await master.close();
  }
}

test('Revivificar passa no axe e nas conferências de layout no tema claro, no desktop', { tag: ['@a11y', '@RN-03', '@RN-10'] }, async ({ browser }) => {
  await scanRevivifyScreens(browser, 'light', 1280);
});

test('Revivificar passa no axe e nas conferências de layout no tema escuro, no celular', { tag: ['@a11y', '@RN-03', '@RN-10'] }, async ({ browser }) => {
  await scanRevivifyScreens(browser, 'dark', 390);
});

test('Revivificar passa no axe e nas conferências de layout no tema claro, no celular de 320', { tag: ['@a11y', '@RN-03', '@RN-10'] }, async ({ browser }) => {
  await scanRevivifyScreens(browser, 'light', 320);
});

/** The master's pending questions of the held rolls (RN-35, RN-18): in a combat, the question inside the row of the roller with
 * the chip that counts them; outside a combat, the panel above the stage. The roller answers first, so each scan waits until
 * the master's buttons are enabled (the settled state), never for a fixed time. */
async function scanHeldQuestionScreens(browser: Browser, colorScheme: 'light' | 'dark', width: number): Promise<void> {
  const where = `(${colorScheme}, ${width}px)`;
  const { m, p, campaignId, done } = await rollsTable(
    browser,
    `Acessibilidade pergunta pendente ${Date.now()}`,
    pipo,
    { weaponKeys: ['equipment:battleaxe'] },
    { Pipo: 20, 'Goblin 1': 15, 'Capitão Goblin': 5, 'Goblin 2': 4 },
    { colorScheme, playerWidth: width, masterWidth: width },
  );
  try {
    const enc = await getEncounterRPC(m, campaignId);
    const id = (label: string) => enc.combatants.find((c) => c.label === label)!.id;
    const swing = await callRPC(p, 'meurpg.play.v1.CombatService/RollAttack', {
      campaignId, encounterId: enc.id, attackerId: id('Pipo'), attackKey: 'equipment:battleaxe', targetId: id('Goblin 1'), idempotencyKey: crypto.randomUUID(), d20Face: 1,
    });
    expect(swing.ok(), await swing.text()).toBeTruthy();
    await openSessionPage(m, campaignId);
    const question = m.getByRole('region', { name: 'Tirou 1: rolar de novo?' });
    await expect(question.getByRole('button', { name: 'Ficar com o 1' })).toBeEnabled({ timeout: 30_000 });
    await expectScreenPasses(m, `Pergunta pendente na ordem do combate, o mestre pode responder ${where}`);
    await question.getByRole('button', { name: 'Digitar o resultado' }).click();
    await expect(question.getByLabel(/Número que saiu no d20/)).toBeVisible();
    await expectScreenPasses(m, `Pergunta pendente, digitando o resultado ${where}`);
  } finally {
    await done().catch(() => undefined);
  }
}

test('as perguntas pendentes na ordem do combate passam no axe e nas conferências de layout no tema claro, no desktop', { tag: ['@a11y', '@MR-014', '@RN-35'] }, async ({ browser }) => {
  test.setTimeout(240_000);
  await scanHeldQuestionScreens(browser, 'light', 1280);
});

test('as perguntas pendentes na ordem do combate passam no axe e nas conferências de layout no tema escuro, no celular', { tag: ['@a11y', '@MR-014', '@RN-35'] }, async ({ browser }) => {
  test.setTimeout(240_000);
  await scanHeldQuestionScreens(browser, 'dark', 390);
});

/** The same questions outside a combat: the "Perguntas pendentes" panel above the stage (a grid on a computer, one open card and
 * a row for each other question on a phone). */
async function scanHeldPanelScreens(browser: Browser, colorScheme: 'light' | 'dark', width: number): Promise<void> {
  const where = `(${colorScheme}, ${width}px)`;
  const options = { colorScheme, viewport: { width, height: 900 } };
  const master = await browser.newContext({ ...options, storageState: authStatePath('Mestre Teste') });
  const player = await browser.newContext({ ...options, storageState: authStatePath('Jogador Teste') });
  const m = await master.newPage();
  const p = await player.newPage();
  let campaignId = '';
  try {
    await m.goto('/');
    await p.goto('/');
    const table = await tableForScenes(m, p, `Acessibilidade perguntas ${Date.now()}`, true, { raceKey: 'race:halfling', subraceKey: 'subrace:lightfoot-halfling' });
    campaignId = table.campaignId;
    await openSceneRPC(m, campaignId, table.cartId);
    const open = await getOpenSceneRPC(p, campaignId);
    await rollSceneRPC(p, campaignId, open.scene!.actions[0].id, 1);
    await openSessionPage(m, campaignId);
    const panel = m.getByRole('region', { name: 'Perguntas pendentes' });
    await expect(panel.getByRole('button', { name: 'Ficar com o 1' })).toBeEnabled({ timeout: 30_000 });
    await expectScreenPasses(m, `Perguntas pendentes fora do combate ${where}`);
  } finally {
    if (campaignId) {
      await endOpenSessionRPC(m, campaignId);
    }
    await master.close();
    await player.close();
  }
}

test('o painel de perguntas pendentes fora do combate passa no axe e nas conferências de layout no tema claro, no desktop', { tag: ['@a11y', '@MR-014', '@MR-015', '@RN-35'] }, async ({ browser }) => {
  test.setTimeout(240_000);
  await scanHeldPanelScreens(browser, 'light', 1280);
});

test('o painel de perguntas pendentes fora do combate passa no axe e nas conferências de layout no tema escuro, no celular', { tag: ['@a11y', '@MR-014', '@MR-015', '@RN-35'] }, async ({ browser }) => {
  test.setTimeout(240_000);
  await scanHeldPanelScreens(browser, 'dark', 390);
});

/** The master answers a halfling's question for them while the roll sheet is open: the scene check's sheet and the group check's sheet
 * swap the question for "O mestre respondeu por você.", with no answer left to give. */
async function scanSheetMasterAnswers(browser: Browser, colorScheme: 'light' | 'dark', width: number): Promise<void> {
  const where = `(${colorScheme}, ${width}px)`;
  const viewport = sizeOf(width);
  const master = await browser.newContext({ storageState: authStatePath('Mestre Teste'), colorScheme, viewport, ...featShotScale });
  const player = await browser.newContext({ storageState: authStatePath('Jogador Teste'), colorScheme, viewport });
  const m = await master.newPage();
  const p = await player.newPage();
  let campaignId = '';
  try {
    await m.goto('/');
    await p.goto('/');
    const table = await tableForScenes(m, p, `Acessibilidade mestre respondeu ${Date.now()}`, true, { raceKey: 'race:halfling', subraceKey: 'subrace:lightfoot-halfling' });
    campaignId = table.campaignId;
    await openSceneRPC(m, campaignId, table.cartId);
    await openSessionPage(m, campaignId);
    await openSessionPage(p, campaignId);
    const panel = m.getByRole('region', { name: 'Perguntas pendentes' });
    const answerForThem = async (): Promise<void> => {
      const keep = panel.getByRole('button', { name: 'Ficar com o 1' });
      await expect(keep).toBeEnabled({ timeout: 30_000 });
      await keep.click();
    };

    // The scene check: the sheet is open at the question when the master keeps the 1.
    await p.getByRole('region', { name: 'Cena: A carroça tombada' }).getByRole('button', { name: 'Rolar Procurar pistas na carroça' }).click();
    const sceneSheet = p.getByRole('dialog', { name: 'Rolar Procurar pistas na carroça' });
    await typeD20(sceneSheet, 1);
    await expect(sceneSheet.getByRole('heading', { name: 'Tirou 1: rolar de novo?' })).toBeVisible();
    await answerForThem();
    await expect(sceneSheet.getByTestId('sheet-held-vanished')).toContainText('O mestre respondeu por você.');
    await expect(sceneSheet.getByRole('button', { name: 'Rolar de novo' })).toHaveCount(0);
    await expect(sceneSheet.getByRole('button', { name: /^Ficar com o/ })).toHaveCount(0);
    await expectScreenPasses(p, `O teste de cena, o mestre respondeu pelo jogador ${where}`);
    await closeSheet(sceneSheet);

    // The group check: the same, on its own sheet.
    await m.getByRole('button', { name: 'Pedir teste em grupo' }).click();
    const ask = m.getByTestId('group-ask');
    await ask.getByLabel('Teste', { exact: true }).selectOption({ label: 'Furtividade' });
    await ask.getByLabel(/^CD \(/).fill('13');
    await ask.getByRole('button', { name: 'Pedir o teste' }).click();
    const groupSheet = p.getByRole('dialog');
    await typeD20(groupSheet, 1);
    await expect(groupSheet.getByRole('heading', { name: 'Tirou 1: rolar de novo?' })).toBeVisible();
    await answerForThem();
    await expect(groupSheet.getByTestId('sheet-held-vanished')).toContainText('O mestre respondeu por você.');
    await expect(groupSheet.getByRole('button', { name: 'Rolar de novo' })).toHaveCount(0);
    await expect(groupSheet.getByRole('button', { name: /^Ficar com o/ })).toHaveCount(0);
    await expectScreenPasses(p, `O teste em grupo, o mestre respondeu pelo jogador ${where}`);
  } finally {
    if (campaignId) {
      await endOpenSessionRPC(m, campaignId);
    }
    await master.close();
    await player.close();
  }
}

test('a folha que perdeu a pergunta, o mestre respondeu, passa no axe e nas conferências de layout no tema claro, no celular', { tag: ['@a11y', '@MR-014', '@RN-35'] }, async ({ browser }) => {
  test.setTimeout(240_000);
  await scanSheetMasterAnswers(browser, 'light', 390);
});

test('a folha que perdeu a pergunta, o mestre respondeu, passa no axe e nas conferências de layout no tema escuro, no desktop', { tag: ['@a11y', '@MR-014', '@RN-35'] }, async ({ browser }) => {
  test.setTimeout(240_000);
  await scanSheetMasterAnswers(browser, 'dark', 1280);
});

/** The saving throw of the end of the turn, held for a reroll rule's question: the master keeps the d20 and the sheet the player has
 * open swaps the question for "O mestre respondeu por você.", with no answer left to give. */
async function scanEffectSaveMasterAnswers(browser: Browser, colorScheme: 'light' | 'dark', width: number): Promise<void> {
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
    const table = await tableForCombat(m, p, `Acessibilidade salvaguarda mestre ${Date.now()}`, true, true, { sheet: pensantusCasting });
    campaignId = table.campaignId;
    // The feat that rolls a d20 of 2 or lower again is given after the combat began, as the master may change a sheet.
    const feat = await createEntryRPC(m, campaignId, 'tableFeat', rerollFeatBody());
    const got = await callRPC(m, 'meurpg.characters.v1.CharacterService/GetCharacter', { campaignId, characterId: table.characterId });
    expect(got.ok(), await got.text()).toBeTruthy();
    const character = (await got.json()).character as { id: string; name: string; revision: number; sheet: { full: Record<string, unknown> } };
    const gave = await callRPC(m, 'meurpg.characters.v1.CharacterService/UpdateCharacter', {
      campaignId,
      characterId: character.id,
      revision: character.revision,
      name: character.name,
      sheet: { full: { ...character.sheet.full, featKeys: [...((character.sheet.full.featKeys as string[] | undefined) ?? []), feat] } },
    });
    expect(gave.ok(), await gave.text()).toBeTruthy();
    const enc = await beginAttackCombatRPC(m, table, { Pensantus: 20, 'Capitão Goblin': 15, 'Goblin 1': 5, 'Goblin 2': 4 });
    const me = enc.combatants.find((c) => c.label === 'Pensantus')!.id;
    const captain = enc.combatants.find((c) => c.label === 'Capitão Goblin')!.id;
    const added = await callRPC(m, 'meurpg.play.v1.LastingEffectService/AddLastingEffect', {
      campaignId,
      encounterId: enc.id,
      idempotencyKey: crypto.randomUUID(),
      targetIds: [me],
      catalogKey: 'spell:hold-person',
      casterId: captain,
      duration: { kind: 'EFFECT_DURATION_KIND_ROUNDS', rounds: 10 },
      playerVisible: true,
      audience: 'EFFECT_AUDIENCE_ALL',
    });
    expect(added.ok(), await added.text()).toBeTruthy();
    await openSessionPage(m, campaignId);
    await openSessionPage(p, campaignId);
    await p.getByRole('button', { name: 'Encerrar turno' }).click();
    const save = p.getByRole('dialog', { name: /^(Teste de resistência do fim do turno|Fim do seu turno)$/ });
    await save.getByRole('button', { name: 'Digitar o resultado' }).click();
    // A gnome saves against a spell with advantage: two d20, and the best of them (2) is the one the rule covers.
    await save.getByLabel('Primeiro d20').fill('1');
    await save.getByLabel('Segundo d20').fill('2');
    await save.getByRole('button', { name: /Confirmar/ }).click();
    await expect(save.getByRole('heading', { name: 'Tirou 2: rolar de novo?' })).toBeVisible();
    await openSessionPage(m, campaignId);
    const keep = m.getByRole('region', { name: /Tirou 2: rolar de novo\?/ }).getByRole('button', { name: 'Ficar com o 2' });
    await expect(keep).toBeEnabled({ timeout: 30_000 });
    await keep.click();
    // The window is settled with the answer, so the sheet says so where it says that the test no longer waits.
    await expect(save.getByText('O mestre respondeu por você.')).toBeVisible();
    await expect(save.getByRole('button', { name: 'Rolar de novo' })).toHaveCount(0);
    await expect(save.getByRole('button', { name: /^Ficar com o/ })).toHaveCount(0);
    await expect(save.getByRole('button', { name: 'Rolar no app' })).toHaveCount(0);
    await expectScreenPasses(p, `O teste de resistência do fim do turno, o mestre respondeu pelo jogador ${where}`);
  } finally {
    if (campaignId) {
      await endOpenSessionRPC(m, campaignId);
    }
    await master.close();
    await player.close();
  }
}

test('a resistência do fim do turno que perdeu a pergunta, o mestre respondeu, passa no axe e nas conferências de layout no tema claro, no desktop', { tag: ['@a11y', '@MR-014', '@RN-35', '@RN-22'] }, async ({ browser }) => {
  test.setTimeout(240_000);
  await scanEffectSaveMasterAnswers(browser, 'light', 1280);
});

test('a resistência do fim do turno que perdeu a pergunta, o mestre respondeu, passa no axe e nas conferências de layout no tema escuro, no celular', { tag: ['@a11y', '@MR-014', '@RN-35', '@RN-22'] }, async ({ browser }) => {
  test.setTimeout(240_000);
  await scanEffectSaveMasterAnswers(browser, 'dark', 390);
});

/** The question of a table feature's reroll (R6, R7, R9): the player's "Tirou 2: rolar de novo?" and the answer on its way, and the
 * master's card while the roller answers first, when it is the master's turn to answer, and once the roller did. */
async function scanRerollQuestionScreens(browser: Browser, colorScheme: 'light' | 'dark', width: number): Promise<void> {
  const where = `(${colorScheme}, ${width}px)`;
  const { m, p, campaignId, done, swing } = await rerollTable(browser, `Acessibilidade rolar de novo ${Date.now()}`, {
    colorScheme,
    playerWidth: width,
    masterWidth: width,
  });
  try {
    await swing(2);
    await openSessionPage(p, campaignId);
    await openSessionPage(m, campaignId);
    const asked = p.getByRole('heading', { name: 'Tirou 2: rolar de novo?' });
    await expect(asked).toBeVisible();
    await expect(p.getByText(/Sorte Teimosa: você rola este d20 de novo/)).toBeVisible();
    await expectScreenPasses(p, `Pergunta de rolar de novo, a do jogador ${where}`);
    // A reloaded page asks again with its own notice, never the Bardic Inspiration one.
    await p.reload();
    await expect(p.getByTestId('reroll-pending')).toContainText('A sua rolagem espera a sua resposta: tirou 2, rolar de novo?');
    await expect(p.getByTestId('inspiration-pending')).toHaveCount(0);
    await expectScreenPasses(p, `Pergunta de rolar de novo, a página recarregada ${where}`);

    // The master's card: while the roller answers first his buttons are disabled; then they are his.
    const question = m.getByRole('region', { name: /Tirou 2: rolar de novo\?/ });
    const keep = question.getByRole('button', { name: 'Ficar com o 2' });
    await expect(question.getByRole('button', { name: 'Rolar de novo' })).toBeDisabled();
    await expect(keep).toBeDisabled();
    await expectScreenPasses(m, `Pergunta de rolar de novo, o mestre espera o jogador ${where}`);
    await expect(keep).toBeEnabled({ timeout: 30_000 });
    await expect(question.getByText('O app rola o novo d20; não há resultado para digitar.')).toBeVisible();
    await expectScreenPasses(m, `Pergunta de rolar de novo, o mestre pode responder ${where}`);

    // The player's answer on its way: the spinner says the d20 is being rolled.
    let release!: () => void;
    const held = new Promise<void>((resolve) => (release = resolve));
    await p.route('**/meurpg.play.v1.ResourceService/AnswerHeldRoll', async (route) => {
      await held;
      await route.continue();
    });
    await p.getByRole('button', { name: 'Rolar de novo' }).click();
    await expect(p.getByText('Rolando o d20 de novo…')).toBeVisible();
    await expectScreenPasses(p, `Pergunta de rolar de novo, rolando o d20 ${where}`);
    release();
    await expect(asked).toBeHidden();
    await p.unroute('**/meurpg.play.v1.ResourceService/AnswerHeldRoll');
    await expect(m.getByText('Essa pergunta não vale mais.')).toBeVisible();
    await expectScreenPasses(m, `Pergunta de rolar de novo, a pergunta saiu da fila ${where}`);
    // The log tells the new d20 with the feature's name, to the roller and to the master.
    const rerolled = /Sorte Teimosa: 2 → \d+ · 1d20 \(\d+\) \+ \d+ = \d+/;
    // The attack sheet is a modal and hides the log behind it, at a hit (damage still to roll) and at a miss alike.
    const attackSheet = p.getByRole('dialog', { name: /^Atacar com/ });
    await attackSheet.getByRole('button', { name: 'Fechar' }).click();
    await expect(attackSheet).toBeHidden();
    await openCombatLog(p);
    await expect(p.getByText(rerolled).first()).toBeVisible();
    await expectScreenPasses(p, `Registro do combate, o d20 rolado de novo, visto por quem rolou ${where}`);
    await openCombatPanel(m, 'Registro');
    await expect(m.getByText(rerolled).first()).toBeVisible();
    await expectScreenPasses(m, `Registro do combate, o d20 rolado de novo, visto pelo mestre ${where}`);
  } finally {
    await done();
  }
}

/** The other way round: the roller does not answer and the master does, so the player reads that the master answered for them. */
async function scanRerollMasterAnswers(browser: Browser, colorScheme: 'light' | 'dark', width: number): Promise<void> {
  const where = `(${colorScheme}, ${width}px)`;
  const { m, p, campaignId, done, swing } = await rerollTable(browser, `Acessibilidade rolar de novo mestre ${Date.now()}`, {
    colorScheme,
    playerWidth: width,
    masterWidth: width,
  });
  try {
    await swing(2);
    await openSessionPage(p, campaignId);
    await openSessionPage(m, campaignId);
    await expect(p.getByRole('heading', { name: 'Tirou 2: rolar de novo?' })).toBeVisible();
    const keep = m.getByRole('region', { name: /Tirou 2: rolar de novo\?/ }).getByRole('button', { name: 'Ficar com o 2' });
    await expect(keep).toBeDisabled();
    await expect(keep).toBeEnabled({ timeout: 30_000 });
    await keep.click();
    await expect(m.getByText('Você respondeu por Vex: ficou com o 2.')).toBeVisible();
    await expectScreenPasses(m, `Pergunta de rolar de novo, o mestre respondeu ${where}`);
    await expect(p.getByTestId('held-vanished')).toContainText('O mestre respondeu por você.');
    // The attack sheet says it too, and offers no answer: the question is no longer open.
    const attackSheet = p.getByRole('dialog', { name: /^Atacar com/ });
    await expect(attackSheet.getByTestId('sheet-held-vanished')).toContainText('O mestre respondeu por você.');
    await expect(attackSheet.getByRole('button', { name: 'Rolar de novo' })).toHaveCount(0);
    await expect(attackSheet.getByRole('button', { name: /^Ficar com o/ })).toHaveCount(0);
    await expectScreenPasses(p, `Pergunta de rolar de novo, o mestre respondeu pelo jogador ${where}`);
  } finally {
    await done();
  }
}

test('a pergunta de rolar de novo passa no axe e nas conferências de layout no tema claro, no celular', { tag: ['@a11y', '@MR-014', '@RN-35'] }, async ({ browser }) => {
  test.setTimeout(240_000);
  await scanRerollQuestionScreens(browser, 'light', 390);
});

test('a pergunta de rolar de novo passa no axe e nas conferências de layout no tema escuro, no celular', { tag: ['@a11y', '@MR-014', '@RN-35'] }, async ({ browser }) => {
  test.setTimeout(240_000);
  await scanRerollQuestionScreens(browser, 'dark', 390);
});

test('a pergunta de rolar de novo passa no axe e nas conferências de layout no tema claro, no desktop', { tag: ['@a11y', '@MR-014', '@RN-35'] }, async ({ browser }) => {
  test.setTimeout(240_000);
  await scanRerollQuestionScreens(browser, 'light', 1280);
});

test('a pergunta de rolar de novo respondida pelo mestre passa no axe e nas conferências de layout no tema claro, no celular', { tag: ['@a11y', '@MR-014', '@RN-35'] }, async ({ browser }) => {
  test.setTimeout(240_000);
  await scanRerollMasterAnswers(browser, 'light', 390);
});

/** The rage (PM-07): the chip on the order and the sheet, the damage with its resistance step on the
 * master's card, and the question when the rage is about to end. */
async function scanRageScreens(browser: Browser, colorScheme: 'light' | 'dark', width: number): Promise<void> {
  const where = `(${colorScheme}, ${width}px)`;
  const { m, p, campaignId, done } = await rollsTable(
    browser,
    `Acessibilidade fúria ${Date.now()}`,
    grog,
    { weaponKeys: ['equipment:greataxe'] },
    { Grog: 20, 'Goblin 1': 15, 'Capitão Goblin': 5, 'Goblin 2': 4 },
    { colorScheme, playerWidth: width, masterWidth: width },
  );
  try {
    await openSessionPage(p, campaignId);
    await expect(p.getByRole('heading', { name: 'Sua vez, Grog' })).toBeVisible();
    // Grog is a Berserker: Fúria asks about the frenzy first, in place (SRD 5.1, Frenzy).
    await openActionTab(p, 'Bárbaro');
    await p.getByRole('button', { name: /Fúria/ }).click();
    await expect(p.getByRole('group', { name: 'Entrar em frenesi?' })).toBeVisible();
    await expectScreenPasses(p, `Entrar em frenesi? ${where}`);
    await p.getByRole('button', { name: 'Só fúria' }).click();
    await expect(p.getByText('Em fúria').first()).toBeVisible();
    await expectScreenPasses(p, `Sua vez, em fúria ${where}`);

    // Ending the turn without attacking or taking damage asks before the rage ends (after the
    // question about the free action).
    await p.getByRole('button', { name: 'Encerrar turno' }).click();
    await expect(p.getByText('Ainda tem ação disponível. Encerrar mesmo?')).toBeVisible();
    await p.getByRole('button', { name: /^Encerrar/ }).last().click();
    const question = p.getByRole('alertdialog', { name: /A sua fúria vai acabar/ });
    await expect(question).toBeVisible();
    // The state is named in the message because a failure inside a full shard did not reproduce in isolation.
    const back = question.getByRole('button', { name: 'Voltar e atacar' });
    try {
      await expect(back).toBeFocused();
    } catch (error) {
      const active = await p.evaluate(() => {
        const el = document.activeElement;
        return el
          ? `${el.tagName.toLowerCase()} "${el.getAttribute('aria-label') ?? el.textContent?.trim() ?? ''}" ${el.outerHTML.slice(0, 120)}`
          : 'nothing';
      });
      throw new Error(`"Voltar e atacar" was not focused (disabled: ${await back.isDisabled()}); the focus was on ${active}`, { cause: error });
    }
    await expectScreenPasses(p, `A fúria vai acabar? ${where}`);
    await question.getByRole('button', { name: 'Voltar e atacar' }).click();

    // He swings, the turn passes, and the goblin's blow shows the resistance on the master's card.
    const enc = await getEncounterRPC(m, campaignId);
    const id = (label: string) => enc.combatants.find((c) => c.label === label)!.id;
    const swing = await callRPC(p, 'meurpg.play.v1.CombatService/RollAttack', {
      campaignId, encounterId: enc.id, attackerId: id('Grog'), attackKey: 'equipment:greataxe', targetId: id('Goblin 1'), idempotencyKey: crypto.randomUUID(), d20Face: 2,
    });
    expect(swing.ok(), await swing.text()).toBeTruthy();
    const end = await callRPC(p, 'meurpg.play.v1.CombatService/EndTurn', { campaignId, encounterId: enc.id, expectedCombatantId: id('Grog'), idempotencyKey: crypto.randomUUID() });
    expect(end.ok(), await end.text()).toBeTruthy();
    await openSessionPage(m, campaignId);
    const card = m;
    await card.getByRole('button', { name: 'Digitar o resultado' }).click();
    await card.getByLabel(/Role 1d20/).fill('20');
    await card.getByRole('button', { name: 'Confirmar 20' }).click();
    await card.getByRole('button', { name: 'Rolar dano' }).click();
    await expect(card.getByText(/Resistência/).first()).toBeVisible();
    await expectScreenPasses(m, `Cartão do mestre, o dano com a resistência da fúria ${where}`);
  } finally {
    await done().catch(() => undefined);
  }
}

test('a fúria passa no axe e nas conferências de layout no tema claro, no desktop', { tag: ['@a11y', '@PM-07a', '@PM-07b'] }, async ({ browser }) => {
  test.setTimeout(240_000);
  await scanRageScreens(browser, 'light', 1280);
});

test('a fúria passa no axe e nas conferências de layout no tema escuro, no celular', { tag: ['@a11y', '@PM-07a', '@PM-07b'] }, async ({ browser }) => {
  test.setTimeout(240_000);
  await scanRageScreens(browser, 'dark', 390);
});

// ---- Ajuda, Crítico Brutal, Talento Confiável and the jump that leaves a reach (PM-03a, PM-03b, PM-03c) ----

// Ajuda on a character at 0 hit points: the player's two pills, the awake one with the tag and the banner, the sheet page,
// and the master's row with its menu and the question that ends the spell.
async function scanAidScreens(browser: Browser, colorScheme: 'light' | 'dark', width: number): Promise<void> {
  const viewport = sizeOf(width);
  const master = await browser.newContext({ storageState: authStatePath('Mestre Teste'), colorScheme, viewport, ...featShotScale });
  const player = await browser.newContext({ storageState: authStatePath('Jogador Teste'), colorScheme, viewport });
  const m = await master.newPage();
  const p = await player.newPage();
  const where = `(${colorScheme}, ${width}px)`;
  let campaignId = '';
  let close: () => Promise<void> = async () => undefined;
  try {
    await m.goto('/');
    await p.goto('/');
    const table = await tableForCombat(m, p, `Acessibilidade Ajuda ${Date.now()}`, true, true);
    campaignId = table.campaignId;
    const third = await thirdPlayer(browser, { m, p, table, campaignId, done: async () => undefined } satisfies TrapTable, brisa, brisaAidSheet);
    close = third.close;
    const square = sq20(4, 7);
    await placeTokenRPC(m, campaignId, table.mapId, third.characterId, square.xBp, square.yBp);
    await beginAttackCombatRPC(m, table, { Brisa: 20, Pensantus: 15, 'Capitão Goblin': 10, 'Goblin 1': 5, 'Goblin 2': 4 });
    await adjustVitalsRPC(m, campaignId, table.characterId, { hitPointsCurrent: 0 });
    await openSessionPage(p, campaignId);
    await openSessionPage(m, campaignId);

    await expect(p.getByRole('status').getByText('Testes contra a morte: 0 sucessos, 0 falhas')).toBeVisible();
    await expectScreenPasses(p, `A 0 PV, as etiquetas Inconsciente e testes contra a morte ${where}`);

    const enc = await getEncounterRPC(m, campaignId);
    const id = (label: string) => enc.combatants.find((c) => c.label === label)!.id;
    const cast = await callRPC(third.page, 'meurpg.play.v1.CombatService/CastSpell', {
      campaignId,
      encounterId: enc.id,
      casterId: id('Brisa'),
      spellKey: 'spell:aid',
      slot: { level: 2 },
      targets: [{ combatantId: id('Pensantus') }],
      idempotencyKey: crypto.randomUUID(),
    });
    expect(cast.ok(), await cast.text()).toBeTruthy();
    await expect(p.getByRole('status').getByText('Acordado · testes contra a morte zerados')).toBeVisible();
    await expectScreenPasses(p, `Ajuda sobre quem estava a 0 PV, acordou ${where}`);

    const order = m.getByRole('region', { name: 'Ordem de iniciativa' });
    await openOrderRow(m, 'Pensantus');
    await expect(order.locator('.row__effect--aid')).toContainText('Ajuda +5 PV');
    await expectScreenPasses(m, `A ordem do mestre com Ajuda ${where}`);
    await order.getByRole('button', { name: 'Mais ações para Pensantus' }).click();
    await expect(m.getByRole('menuitem', { name: 'Encerrar Ajuda em Pensantus' })).toBeVisible();
    await expectScreenPasses(m, `O menu da linha com Encerrar Ajuda ${where}`);
    await m.getByRole('menuitem', { name: 'Encerrar Ajuda em Pensantus' }).click();
    const ask = m.getByRole('alertdialog', { name: /Encerrar a Ajuda d[oa] Pensantus/ });
    await expect(ask).toBeVisible();
    await expectScreenPasses(m, `Encerrar a Ajuda, a pergunta no lugar ${where}`);
    await ask.getByRole('button', { name: 'Cancelar' }).click();

    await p.goto(`/campaigns/${campaignId}/characters/${table.characterId}`);
    await expect(p.locator('app-combat-stats').getByText('5 de 28')).toBeVisible({ timeout: 30_000 });
    await expectLoaded(p);
    await expectScreenPasses(p, `A ficha com Ajuda ${where}`);
  } finally {
    await close();
    if (campaignId) {
      await endOpenSessionRPC(m, campaignId);
    }
    await master.close();
    await player.close();
  }
}

test('a Ajuda a 0 PV, no jogador, na ficha e na ordem do mestre, passa no axe e nas conferências de layout no tema claro, no desktop', { tag: ['@a11y', '@MR-014', '@RN-02'] }, async ({ browser }) => {
  test.setTimeout(420_000);
  await scanAidScreens(browser, 'light', 1280);
});

test('a Ajuda a 0 PV, no jogador, na ficha e na ordem do mestre, passa no axe e nas conferências de layout no tema escuro, no celular', { tag: ['@a11y', '@MR-014', '@RN-02'] }, async ({ browser }) => {
  test.setTimeout(420_000);
  await scanAidScreens(browser, 'dark', 390);
});

// Crítico Brutal: the critical's sum before the roll, the typed sheet with its total on the button, and the log line.
async function scanBrutalScreens(browser: Browser, colorScheme: 'light' | 'dark', width: number): Promise<void> {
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
    const table = await tableForCombat(m, p, `Acessibilidade Brutal ${Date.now()}`, true, true, { build: ragna, sheet: ragnaSheet });
    campaignId = table.campaignId;
    await beginAttackCombatRPC(m, table, { Ragna: 20, 'Capitão Goblin': 15, 'Goblin 1': 5, 'Goblin 2': 4 }, { 'Capitão Goblin': [11, 5], 'Goblin 1': [6, 7], 'Goblin 2': [14, 10] });
    await openSessionPage(p, campaignId);
    await p.getByRole('button', { name: 'Atacar com Machado grande' }).click();
    // The dialog's name follows its heading, which changes with each step: the one dialog on the page.
    const sheet = p.getByRole('dialog');
    await viaTargetList(p, sheet);
    await sheet.locator('label', { hasText: 'Goblin 1' }).click();
    await sheet.getByRole('button', { name: 'Digitar o resultado' }).click();
    await sheet.getByLabel(/Role 1d20 para Machado grande/).fill('20');
    await sheet.getByRole('button', { name: 'Confirmar 20' }).click();
    await expect(sheet.getByText('Dano do crítico')).toBeVisible();
    await expectScreenPasses(p, `Crítico Brutal, o dano do crítico antes de rolar ${where}`);
    await sheet.getByRole('button', { name: 'Digitar o resultado' }).click();
    await sheet.getByLabel(/Role 3d12/).fill('22');
    await expect(sheet.getByRole('button', { name: 'Confirmar 25' })).toBeVisible();
    await expectScreenPasses(p, `Crítico Brutal, dados físicos e o total no botão ${where}`);
    await sheet.getByRole('button', { name: 'Confirmar 25' }).click();
    await expect(sheet.getByRole('button', { name: 'Voltar à sua vez' })).toBeVisible();
    await expectScreenPasses(p, `Crítico Brutal, o resultado ${where}`);
    await sheet.getByRole('button', { name: 'Voltar à sua vez' }).click();
    // On a phone the log opens from its button; from 768px it is a fold under the map.
    const log = await openCombatLog(p);
    await expect(log).toContainText('Crítico Brutal');
    await expectScreenPasses(p, `Crítico Brutal, o registro do combate ${where}`);
  } finally {
    if (campaignId) {
      await endOpenSessionRPC(m, campaignId);
    }
    await master.close();
    await player.close();
  }
}

test('o Crítico Brutal, antes de rolar, com dados físicos e no registro, passa no axe e nas conferências de layout no tema claro, no desktop', { tag: ['@a11y', '@MR-012', '@MR-014'] }, async ({ browser }) => {
  test.setTimeout(300_000);
  await scanBrutalScreens(browser, 'light', 1280);
});

test('o Crítico Brutal, antes de rolar, com dados físicos e no registro, passa no axe e nas conferências de layout no tema escuro, no celular', { tag: ['@a11y', '@MR-012', '@MR-014'] }, async ({ browser }) => {
  test.setTimeout(300_000);
  await scanBrutalScreens(browser, 'dark', 390);
});

async function scanJumpWarningScreens(browser: Browser, colorScheme: 'light' | 'dark', width: number): Promise<void> {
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
    const table = await tableForCombat(m, p, `Acessibilidade Salto ${Date.now()}`, true, true, { build: toren, sheet: torenSheet });
    campaignId = table.campaignId;
    await beginAttackCombatRPC(m, table, { Toren: 20, 'Capitão Goblin': 15, 'Goblin 1': 5, 'Goblin 2': 4 }, { 'Capitão Goblin': [15, 3], 'Goblin 1': [4, 6], 'Goblin 2': [15, 11] });
    await openSessionPage(p, campaignId);
    await p.getByRole('button', { name: 'Mover', exact: true }).click();
    await pickRadio(p, 'Saltar');
    await expect(p.getByRole('heading', { name: 'Saltar Toren' })).toBeVisible();
    await tapSquare(p, 6, 7);
    await expect(p.getByText('Esse salto sai do alcance do Goblin 1. Ele pode atacar você de graça (ataque de oportunidade).')).toBeVisible();
    await expectScreenPasses(p, `Saltar, o aviso de que sai do alcance ${where}`);
  } finally {
    if (campaignId) {
      await endOpenSessionRPC(m, campaignId);
    }
    await master.close();
    await player.close();
  }
}

test('o salto que sai do alcance de um inimigo passa no axe e nas conferências de layout no tema claro, no desktop', { tag: ['@a11y', '@MR-034', '@RN-21'] }, async ({ browser }) => {
  test.setTimeout(240_000);
  await scanJumpWarningScreens(browser, 'light', 1280);
});

test('o salto que sai do alcance de um inimigo passa no axe e nas conferências de layout no tema escuro, no celular', { tag: ['@a11y', '@MR-034', '@RN-21'] }, async ({ browser }) => {
  test.setTimeout(240_000);
  await scanJumpWarningScreens(browser, 'dark', 390);
});

/** The master's creature actions (W7-M, MR-012): a hell hound's NPC card with its "Outras ações" area (a breath weapon with the targets
 * named in the mind's theatre), the result of the save action under the list, and the offer of a ghoul's claw rider after the hit. */
async function scanCreatureActions(browser: Browser, colorScheme: 'light' | 'dark', width: number): Promise<void> {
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
    const table = await tableForCombat(m, p, `Acessibilidade ações ${Date.now()}`, false, false, { build: vex, sheet: { weaponKeys: ['equipment:rapier'] } });
    campaignId = table.campaignId;
    const started = await callRPC(m, 'meurpg.play.v1.CombatService/StartEncounter', {
      campaignId,
      idempotencyKey: crypto.randomUUID(),
      name: 'Emboscada na estrada',
      participants: [],
      monsters: [
        { creatureKey: 'monster:hell-hound', count: 1 },
        { creatureKey: 'monster:ghoul', count: 1 },
      ],
      mode: 'ENCOUNTER_MODE_THEATRE',
    });
    expect(started.ok(), await started.text()).toBeTruthy();
    let enc = (await started.json()).encounter as Encounter;
    const hound = enc.combatants.find((c) => c.label === 'Cão infernal')!;
    const ghoul = enc.combatants.find((c) => c.label === 'Carniçal')!;
    const faces = new Map([[hound.id, 20], [ghoul.id, 19]]);
    for (const c of enc.combatants) {
      enc = await combatRPC(m, 'SubmitInitiative', { campaignId, encounterId: enc.id, combatantId: c.id, d20Face: faces.get(c.id) ?? 1 });
    }
    enc = await combatRPC(m, 'BeginCombat', { campaignId, encounterId: enc.id });
    for (const c of [hound, ghoul]) {
      enc = await combatRPC(m, 'SetCombatantHidden', { campaignId, encounterId: enc.id, combatantId: c.id, hidden: false });
    }
    await openSessionPage(m, campaignId);

    // Both monsters share the turn (the master plays one part after the other): the ghoul's claw hits and offers its rider.
    const ghoulCard = m.getByRole('region', { name: 'Vez do Carniçal' });
    await ghoulCard.locator('label', { hasText: 'Garras' }).click();
    await ghoulCard.getByRole('button', { name: 'Digitar o resultado' }).click();
    await ghoulCard.getByLabel(/Role 1d20/).fill('15');
    await ghoulCard.getByRole('button', { name: 'Confirmar 15' }).click();
    await ghoulCard.getByRole('button', { name: 'Rolar dano' }).click();
    await ghoulCard.getByRole('button', { name: /Aplicar \d+ de dano/ }).click();
    await expect(m.getByTestId('hit-rider').first()).toBeVisible();
    // The attack's button is off while the card still reads the damage as owed: scan the state the card stops on.
    await expect(ghoulCard.getByRole('button', { name: 'Rolar ataque' })).toBeEnabled();
    await expectScreenPasses(m, `A ficha do mestre, a oferta do efeito das garras ${where}`);
    await m.getByTestId('hit-rider').first().getByRole('button', { name: /^Aplicar / }).click();
    // The apply settles before the part ends, as a master does it: the offer is gone once the answer is on screen.
    await expect(m.getByTestId('hit-rider')).toHaveCount(0);
    // The page shows the server's latest combat (the rider's answer) before the part ends, so the end acts on what the page shows.
    await waitForEncounterRevision(m, await getEncounterRPC(m, campaignId), 'the rider answer');
    await waitForEncounterRevision(m, await endPartRPC(m, campaignId, 'Carniçal'), 'the end of the ghoul\'s part');

    // The hell hound's card: the actions area, then the result of the breath's saving throw.
    const card = m.getByRole('region', { name: 'Vez do Cão infernal' });
    await expect(card.getByRole('button', { name: /^Usar Sopro de fogo/ })).toBeVisible();
    await expectScreenPasses(m, `A ficha do mestre, a vez do Cão infernal com "Outras ações" ${where}`);
    await card.getByRole('button', { name: /^Usar Sopro de fogo/ }).click();
    await expect(card.getByTestId('creature-action-result')).toBeVisible();
    await expectScreenPasses(m, `A ficha do mestre, o resultado da salvaguarda da ação ${where}`);
  } finally {
    if (campaignId) {
      await endOpenSessionRPC(m, campaignId);
    }
    await master.close();
    await player.close();
  }
}

test('as ações de criatura do mestre passam no axe e nas conferências de layout no tema claro, no desktop', { tag: ['@a11y', '@MR-012'] }, async ({ browser }) => {
  test.setTimeout(240_000);
  await scanCreatureActions(browser, 'light', 1280);
});

test('as ações de criatura do mestre passam no axe e nas conferências de layout no tema escuro, no celular', { tag: ['@a11y', '@MR-012'] }, async ({ browser }) => {
  test.setTimeout(240_000);
  await scanCreatureActions(browser, 'dark', 390);
});

/** The speed line of the master's NPC card for bestiary creatures: a flier that hovers, the same one held at 0 by a condition, and one that only walks. */
async function scanNpcSpeeds(browser: Browser, colorScheme: 'light' | 'dark', width: number): Promise<void> {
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
    const table = await tableForCombat(m, p, `Acessibilidade carta do NPC ${Date.now()}`);
    campaignId = table.campaignId;
    const started = await callRPC(m, 'meurpg.play.v1.CombatService/StartEncounter', {
      campaignId,
      idempotencyKey: crypto.randomUUID(),
      name: 'Emboscada na estrada',
      participants: [],
      monsters: [
        { creatureKey: 'monster:invisible-stalker', count: 1 },
        { creatureKey: 'monster:bandit', count: 1 },
      ],
      monstersHidden: false,
    });
    expect(started.ok(), await started.text()).toBeTruthy();
    let enc = (await started.json()).encounter as Encounter;
    // The player's characters act between the two creatures, so they do not share a turn.
    const faces = new Map([['Espreitador invisível', 20], ['Bandido', 1]]);
    for (const c of enc.combatants) {
      enc = await combatRPC(m, 'SubmitInitiative', { campaignId, encounterId: enc.id, combatantId: c.id, d20Face: faces.get(c.label) ?? 10 });
    }
    enc = await combatRPC(m, 'BeginCombat', { campaignId, encounterId: enc.id });
    await openSessionPage(m, campaignId);

    const speedOfCard = (name: string) =>
      m.getByRole('region', { name: new RegExp(`^(Vez|Ações) do ${name}$`) }).locator('.stat', { hasText: 'Deslocamento' }).locator('.stat__val');
    // The desktop's compact card leaves the squares out.
    const squares = (n: number) => (width < 1024 ? ` · ${n} quadrados` : '');
    const seen = { useInnerText: true };
    const stalker = speedOfCard('Espreitador invisível');
    await expect(stalker).toHaveText(`15,0 m${squares(10)}, voo 15,0 m (paira)`, seen);
    await expectScreenPasses(m, `A carta do mestre, um NPC que voa e paira ${where}`);

    enc = await setConditionsRPC(m, campaignId, enc, 'Espreitador invisível', ['condition:stunned']);
    await waitForEncounterRevision(m, enc);
    await expect(stalker).toHaveText(`0,0 m${squares(0)}`, seen);
    await expectScreenPasses(m, `A carta do mestre, um NPC atordoado, sem deslocamento ${where}`);

    await passTurnsToAndWait(m, campaignId, 'Bandido', m);
    await expect(speedOfCard('Bandido')).toHaveText(`9,0 m${squares(6)}`, seen);
    await expectScreenPasses(m, `A carta do mestre, um NPC que só anda ${where}`);
  } finally {
    if (campaignId) {
      await endOpenSessionRPC(m, campaignId);
    }
    await master.close();
    await player.close();
  }
}

for (const [scheme, width] of [['light', 1280], ['dark', 390]] as const) {
  test(`a linha de deslocamento da carta do NPC passa no axe e nas conferências de layout no tema ${scheme === 'light' ? 'claro' : 'escuro'}, em ${width}px`, { tag: ['@a11y', '@MR-014', '@RN-21'] }, async ({ browser }) => {
    test.setTimeout(240_000);
    await scanNpcSpeeds(browser, scheme, width);
  });
}

/** The table die on a weapon attack (Golpe Certeiro, #643): the weapon list's line, the attack sheet's "Rolar" step with the
 * die (one die: a checkbox, ticked, with the physical d8; two dice: the radio group with "Nenhum"), and the pool with no use left. */
async function scanManeuverSheetScreens(browser: Browser, colorScheme: 'light' | 'dark', width: number, dice: 1 | 2): Promise<void> {
  const viewport = { width, height: 900 };
  const master = await browser.newContext({ storageState: authStatePath('Mestre Teste'), colorScheme, viewport, ...featShotScale });
  const player = await browser.newContext({ storageState: authStatePath('Jogador Teste'), colorScheme, viewport });
  const m = await master.newPage();
  const p = await player.newPage();
  const where = `(${colorScheme}, ${width}px, ${dice === 1 ? 'um dado' : 'dois dados'})`;
  let campaignId = '';
  const openSheet = async () => {
    await p.getByRole('button', { name: 'Atacar com Machado grande' }).click();
    await viaTargetList(p, p.getByRole('dialog'));
    await p.locator('label', { hasText: 'Goblin 1' }).click();
    await expect(p.getByText('Usar Golpe Certeiro')).toBeVisible();
  };
  try {
    await m.goto('/');
    await p.goto('/');
    const table = await maneuverTable(m, p, `Acessibilidade dado de manobra ${Date.now()}`, dice);
    campaignId = table.campaignId;
    await beginManeuverCombatRPC(m, table);
    await openSessionPage(p, campaignId);

    // The weapon list says the die can go in the attack.
    const note = p.getByTestId('maneuver-note');
    await expect(note).toContainText(dice === 1 ? 'pode entrar num ataque com arma' : 'podem entrar num ataque com arma');
    await expectScreenPasses(p, `Ataques, a linha do dado de manobra ${where}`);

    // "Rolar": the die offer, nothing chosen.
    await openSheet();
    const sheet = p.getByRole('dialog');
    if (dice === 1) {
      await expect(sheet.getByRole('checkbox', { name: /Usar Golpe Certeiro/ })).not.toBeChecked();
    } else {
      await expect(sheet.getByRole('radio', { name: 'Nenhum' })).toBeChecked();
    }
    await expectScreenPasses(p, `Atacar, rolar com o dado de manobra ${where}`);

    // The die ticked, and its d8 typed with the physical dice.
    if (dice === 1) {
      await pickRadio(sheet, 'Usar Golpe Certeiro');
    } else {
      await pickRadio(sheet, 'Usar Golpe Firme');
    }
    await expectScreenPasses(p, `Atacar, o dado de manobra marcado ${where}`);
    await sheet.getByRole('button', { name: 'Digitar o resultado' }).click();
    await expect(sheet.getByLabel(dice === 1 ? /Resultado do d8 \(Golpe Certeiro\)/ : /Resultado do d6 \(Golpe Firme\)/)).toBeVisible();
    await expectScreenPasses(p, `Rolagem física com o dado de manobra, vazia ${where}`);
    await sheet.getByLabel(dice === 1 ? /Resultado do d8/ : /Resultado do d6/).fill('5');
    await sheet.getByLabel(/Role 1d20/).fill('14');
    await expectScreenPasses(p, `Rolagem física com o dado de manobra, preenchida ${where}`);
    await sheet.getByRole('button', { name: 'Fechar' }).first().click();
    await expect(sheet).toHaveCount(0);

    // No use left: the die is off, with the reason under the group.
    await spendPoolRPC(m, table);
    await p.reload();
    await expect(p.getByTestId('maneuver-note')).toContainText('sem usos');
    await openSheet();
    await expect(sheet.getByText('Sem usos de Reserva de Golpes.')).toBeVisible();
    await expect(sheet.getByRole(dice === 1 ? 'checkbox' : 'radio', { name: /Usar Golpe Certeiro/ })).toBeDisabled();
    await expectScreenPasses(p, `Atacar, rolar sem usos do dado de manobra ${where}`);
  } finally {
    if (campaignId) {
      await endOpenSessionRPC(m, campaignId);
    }
    await master.close();
    await player.close();
  }
}

test('o dado de manobra no ataque (um dado) passa no axe e nas conferências de layout no tema claro, no desktop', { tag: ['@a11y', '@MR-014', '@MR-025'] }, async ({ browser }) => {
  test.setTimeout(240_000);
  await scanManeuverSheetScreens(browser, 'light', 1280, 1);
});

test('o dado de manobra no ataque (um dado) passa no axe e nas conferências de layout no tema escuro, no celular', { tag: ['@a11y', '@MR-014', '@MR-025'] }, async ({ browser }) => {
  test.setTimeout(240_000);
  await scanManeuverSheetScreens(browser, 'dark', 390, 1);
});

test('o dado de manobra no ataque (dois dados, com "Nenhum") passa no axe e nas conferências de layout no tema escuro, no desktop', { tag: ['@a11y', '@MR-014', '@MR-025'] }, async ({ browser }) => {
  test.setTimeout(240_000);
  await scanManeuverSheetScreens(browser, 'dark', 1280, 2);
});

test('o dado de manobra no ataque (dois dados, com "Nenhum") passa no axe e nas conferências de layout no tema claro, no celular', { tag: ['@a11y', '@MR-014', '@MR-025'] }, async ({ browser }) => {
  test.setTimeout(240_000);
  await scanManeuverSheetScreens(browser, 'light', 390, 2);
});

/** "Mais ações" of the NPC's card and the opportunity attack (#643): the menu with the offer on, the offer panel in place with the
 * candidates ringed on the map, the player's prompt with the die line and the attack sheet's die, then the menu with the offer off
 * and its reason (the only one who could react spent the reaction). The menu is driven with the keyboard. */
async function scanOfferScreens(browser: Browser, colorScheme: 'light' | 'dark', width: number): Promise<void> {
  const viewport = { width, height: width >= 1024 ? 800 : 844 };
  const master = await browser.newContext({ storageState: authStatePath('Mestre Teste'), colorScheme, viewport, ...featShotScale });
  const player = await browser.newContext({ storageState: authStatePath('Jogador Teste'), colorScheme, viewport });
  const m = await master.newPage();
  const p = await player.newPage();
  const where = `(${colorScheme}, ${width}px)`;
  let campaignId = '';
  try {
    await m.goto('/');
    await p.goto('/');
    const table = await maneuverTable(m, p, `Acessibilidade oferta ${Date.now()}`, 1);
    campaignId = table.campaignId;
    const start = await beginManeuverCombatRPC(m, table, { 'Goblin 1': 20, Brutus: 15, 'Capitão Goblin': 10, 'Goblin 2': 4 });
    await openSessionPage(p, campaignId);
    await openSessionPage(m, campaignId);
    await expect(m.getByText('Vez do Goblin 1').first()).toBeVisible();
    // Two NPCs on the party's side: three candidates for the offer.
    // The sides are setup, set through the API; the page waits for the combat it shows to have them.
    const setSides = async (side: 'COMBATANT_SIDE_PARTY' | 'COMBATANT_SIDE_ENEMY') => {
      let enc = start;
      for (const label of ['Goblin 2', 'Capitão Goblin']) {
        enc = await combatRPC(m, 'SetCombatantSide', { campaignId, encounterId: start.id, combatantId: start.combatants.find((c) => c.label === label)!.id, side });
      }
      await waitForEncounterRevision(m, enc, 'the sides of the NPCs');
    };
    await setSides('COMBATANT_SIDE_PARTY');
    await openTurn(m);

    // The menu, with the offer on: Enter opens it, the arrow keys move, Escape gives the focus back to the button.
    const trigger = m.getByRole('button', { name: 'Mais ações de Goblin 1' });
    await trigger.focus();
    await m.keyboard.press('Enter');
    const offerItem = m.getByRole('menuitem', { name: /Oferecer ataque de oportunidade/ });
    await expect(offerItem).toBeVisible();
    await expect(offerItem).toBeEnabled();
    await expectScreenPasses(m, `Mais ações do cartão do NPC, com a oferta ${where}`);
    await m.keyboard.press('Escape');
    await expect(offerItem).toHaveCount(0);
    await expect(trigger).toBeFocused();

    // Chosen with Enter: the panel opens in the card and takes the focus; the candidates are ringed on the map beside it.
    await m.keyboard.press('Enter');
    await expect(offerItem).toBeFocused();
    await m.keyboard.press('Enter');
    const panel = m.getByRole('region', { name: 'Oferecer ataque de oportunidade' });
    await expect(panel).toBeVisible();
    await expect(panel.getByRole('radio').first()).toBeFocused();
    await expect(panel.getByRole('radio')).toHaveCount(3);
    await expect(panel.getByText(/agora a \d/).first()).toBeVisible();
    if (width >= 1024) {
      await expect(m.locator('.cm__pick--offer')).toHaveCount(3);
    }
    // The panel has the one filled button, and its actions are in view without scrolling ("Próximo turno" is outlined meanwhile).
    const give = panel.getByRole('button', { name: /^Oferecer a / });
    await expect(give).toHaveClass(/mat-mdc-unelevated-button/);
    await expect(m.getByRole('button', { name: 'Próximo turno' }).first()).toHaveClass(/mat-mdc-outlined-button/);
    if (width >= 1024) {
      const box = await give.boundingBox();
      expect(box!.y + box!.height).toBeLessThanOrEqual(m.viewportSize()!.height);
    }
    await expectScreenPasses(m, `Oferecer ataque de oportunidade, no lugar, no mapa ${where}`);
    await panel.getByRole('button', { name: 'Não oferecer' }).click();
    await expect(panel).toHaveCount(0);
    // The two are enemies again: the only one who can react is Brutus (the offer is off once he has spent his reaction).
    await setSides('COMBATANT_SIDE_ENEMY');
    await openTurn(m);

    // The goblin leaves Brutus's reach: the player's prompt names the die; the attack sheet offers it.
    const goblin = start.combatants.find((c) => c.label === 'Goblin 1')!;
    await combatRPC(m, 'MoveCombatant', { campaignId, encounterId: start.id, combatantId: goblin.id, col: 9, row: 7 });
    const prompt = p.getByRole('alertdialog', { name: 'Ataque de oportunidade' });
    await expect(prompt.getByRole('button', { name: 'Não atacar' })).toBeFocused();
    await expect(prompt.locator('.mr-die-note')).toContainText('Golpe Certeiro (d8) pode entrar neste ataque');
    await expectScreenPasses(p, `Ataque de oportunidade, o aviso com a linha do dado ${where}`);
    await prompt.getByRole('button', { name: 'Atacar com Machado grande' }).click();
    const sheet = p.getByRole('dialog');
    await expect(sheet.getByRole('heading', { name: 'Ataque de oportunidade · Machado grande' })).toBeVisible();
    await expect(sheet.getByText('gasta a sua reação')).toBeVisible();
    await expect(sheet.getByText('Ataque de oportunidade', { exact: true })).toBeVisible();
    await expect(sheet.getByText('Usar Golpe Certeiro')).toBeVisible();
    await expectScreenPasses(p, `Ataque de oportunidade, rolar com o dado de manobra ${where}`);
    await sheet.getByRole('button', { name: 'Digitar o resultado' }).click();
    await sheet.getByLabel(/Role 1d20/).fill('1');
    await sheet.getByRole('button', { name: 'Confirmar 1' }).click();
    await expect(sheet.getByText('Sua reação foi usada.')).toBeVisible();
    await sheet.getByRole('button', { name: 'Fechar' }).last().click();

    // Nobody can react now: the offer stays in the menu, off, with its reason; Enter on it does nothing.
    await waitForEncounterRevision(m, await getEncounterRPC(m, campaignId), 'Brutus spent his reaction');
    await trigger.focus();
    await m.keyboard.press('Enter');
    await expect(offerItem).toHaveAttribute('aria-disabled', 'true');
    await expect(offerItem).toHaveAccessibleDescription('Ninguém pode reagir agora.');
    await expectScreenPasses(m, `Mais ações do cartão do NPC, com a oferta desligada e o motivo ${where}`);
    await m.keyboard.press('Escape');
    await expect(trigger).toBeFocused();
  } finally {
    if (campaignId) {
      await endOpenSessionRPC(m, campaignId);
    }
    await master.close();
    await player.close();
  }
}

test('o menu "Mais ações" do NPC e a oferta de ataque de oportunidade passam no axe e nas conferências de layout no tema claro, no desktop', { tag: ['@a11y', '@MR-014', '@MR-034'] }, async ({ browser }) => {
  test.setTimeout(300_000);
  await scanOfferScreens(browser, 'light', 1280);
});

test('o menu "Mais ações" do NPC e a oferta de ataque de oportunidade passam no axe e nas conferências de layout no tema escuro, no celular', { tag: ['@a11y', '@MR-014', '@MR-034'] }, async ({ browser }) => {
  test.setTimeout(300_000);
  await scanOfferScreens(browser, 'dark', 390);
});

// #835: taking an extra out of a typed group. One table per theme and width; the screens come in the order the flow goes.
async function scanTakeOutScreens(browser: Browser, colorScheme: 'light' | 'dark', width: number): Promise<void> {
  const where = `(${colorScheme}, ${width}px)`;
  const t = await takeOutTable(browser, { colorScheme, masterWidth: width, playerWidth: width, ...takeOutShotScale });
  const { m, p, campaignId } = t;
  try {
    await sneakHit(t);
    await openSessionPage(m, campaignId);
    const card = damageCard(m);
    await expect(card.getByText('Aplicado · 15')).toBeVisible();
    await expectScreenPasses(m, `Tirar parte, o grupo na carta do mestre ${where}`);
    await expectFits(m, card, `Tirar parte, o grupo ${where}`);
    await shootTakeOut(m, 'master-group', width, colorScheme, card);

    // The panel with what it undoes, and the empty reason.
    await card.getByRole('button', { name: 'Tirar o Ataque Furtivo' }).click();
    const panel = card.getByRole('alertdialog', { name: 'Tirar o Ataque Furtivo do dano?' });
    const field = panel.getByLabel('Motivo (aparece no registro)');
    const confirm = panel.getByRole('button', { name: 'Tirar e pedir a soma' });
    await field.fill('x');
    await field.fill('');
    await expect(panel.getByText('Escreva o motivo, com até 120 caracteres.')).toBeVisible();
    await expectDashed(confirm);
    await expectScreenPasses(m, `Tirar parte, o motivo vazio ${where}`);
    await shootTakeOut(m, 'empty-reason', width, colorScheme, panel);
    await field.fill('Sem aliado perto do alvo');
    await expectScreenPasses(m, `Tirar parte, a confirmação com a lista do que se desfaz ${where}`);
    await expectFits(m, panel, `Tirar parte, a confirmação ${where}`);
    await shootTakeOut(m, 'confirm', width, colorScheme, panel);

    // Sending, then a refusal of the server: nothing changed and the panel stays.
    let release = (): void => undefined;
    const gate = new Promise<void>((resolve) => (release = resolve));
    await m.route('**/*CombatService/RemoveDamagePart', async (route) => {
      await gate;
      await route.fulfill({ status: 503, contentType: 'application/json', body: '{"code":"unavailable","message":"x"}' });
    });
    await confirm.click();
    const sending = panel.getByRole('button', { name: 'Tirando…' });
    await expect(sending).toBeVisible();
    await expectDashed(sending);
    await expectDashed(panel.getByRole('button', { name: 'Voltar' }));
    await expectScreenPasses(m, `Tirar parte, enviando ${where}`);
    await shootTakeOut(m, 'sending', width, colorScheme, panel);
    release();
    await expect(panel.getByRole('alert')).toContainText('Não deu para tirar a parte agora. Nada mudou. Tente de novo.');
    await expectScreenPasses(m, `Tirar parte, a recusa ${where}`);
    await expectFits(m, panel, `Tirar parte, a recusa ${where}`);
    await shootTakeOut(m, 'refusal', width, colorScheme, panel);
    await m.unroute('**/*CombatService/RemoveDamagePart');
    await confirm.click();

    // The master waits for the sum of the one who attacked.
    await expect(card.getByText('Esperando Vex')).toBeVisible();
    await expect(card.getByText('tirado: “Sem aliado perto do alvo”')).toBeVisible();
    await expectScreenPasses(m, `Tirar parte, a espera do mestre ${where}`);
    await expectFits(m, card, `Tirar parte, a espera ${where}`);
    await shootTakeOut(m, 'waiting-master', width, colorScheme, card);
    const strip = m.getByText('Falta a soma de Vex').first();
    await expect(strip).toBeVisible();
    await shootTakeOut(m, 'strip', width, colorScheme, strip);

    // The roller: the card on her turn, then the sheet with one field.
    const notice = p.getByText('Falta digitar de novo a soma do dano do seu ataque.');
    await expect(notice).toBeVisible();
    await expectScreenPasses(p, `Tirar parte, o aviso na vez de quem rolou ${where}`);
    await shootTakeOut(p, 'roller-card', width, colorScheme, notice);
    await p.getByRole('button', { name: 'Digitar a soma' }).click();
    const sheet = p.getByRole('dialog').filter({ has: p.getByRole('heading', { name: 'Digitar o dano de novo' }) });
    await expect(sheet.getByLabel('Rapieira, perfurante: 1d8')).toBeVisible();
    await expect(sheet.getByText(/ PV/)).toHaveCount(0);
    await expectScreenPasses(p, `Tirar parte, a folha de quem rolou ${where}`);
    await expectFits(p, sheet, `Tirar parte, a folha ${where}`);
    await shootTakeOut(p, 'roller-sheet', width, colorScheme);
    await sheet.getByLabel('Rapieira, perfurante: 1d8').fill('1');
    await sheet.getByRole('button', { name: 'Aplicar 4 de dano' }).click();
    await sheet.getByRole('button', { name: /Voltar à sua vez/ }).click();
    await expect(card.getByText('Esperando Vex')).toHaveCount(0);

    // The log: the master and the attacker read the reason.
    await openCombatPanel(m, 'Registro');
    const masterLog = m.getByRole('log', { name: 'Registro do combate' });
    await expect(masterLog.getByText(/Sem aliado perto do alvo/)).toBeVisible();
    await expectScreenPasses(m, `Tirar parte, o registro do mestre ${where}`);
    await shootTakeOut(m, 'master-log', width, colorScheme, masterLog);
    const playerLog = await openCombatLog(p);
    await expect(playerLog.getByText(/Sem aliado perto do alvo/)).toBeVisible();
    await expectScreenPasses(p, `Tirar parte, o registro de quem rolou ${where}`);
    await shootTakeOut(p, 'player-log', width, colorScheme, playerLog);
  } finally {
    await t.done().catch(() => undefined);
  }

  // The sheet was still open on the applied damage when the master took the part out: it goes back to the group field.
  const again = await takeOutTable(browser, { colorScheme, masterWidth: width, playerWidth: width, ...takeOutShotScale });
  try {
    const open = await sneakHit(again, true);
    await takeOutRPC(again, 'Sem aliado perto do alvo');
    await expect(open.getByText(/O mestre tirou o Ataque Furtivo/)).toBeVisible();
    await expect(open.getByLabel('Rapieira, perfurante: 1d8')).toBeVisible();
    await expectScreenPasses(again.p, `Tirar parte, a folha que já estava aberta ${where}`);
    await shootTakeOut(again.p, 'sheet-open', width, colorScheme);
  } finally {
    await again.done().catch(() => undefined);
  }
}

for (const [colorScheme, theme] of [
  ['light', 'claro'],
  ['dark', 'escuro'],
] as const) {
  for (const width of [390, 768, 1280]) {
    test(
      `tirar uma parte de um grupo digitado passa no axe e nas conferências de layout no tema ${theme}, em ${width}`,
      { tag: ['@a11y', '@MR-012'] },
      async ({ browser }) => {
        test.setTimeout(300_000);
        await scanTakeOutScreens(browser, colorScheme, width);
      },
    );
  }
}

// #835, board 835-04 states 2 to 4: a part alone in its type, the group that keeps two parts, and the damage rolled on a character and not applied.
async function scanTakeOutStates(browser: Browser, colorScheme: 'light' | 'dark', width: number): Promise<void> {
  const where = `(${colorScheme}, ${width}px)`;
  const view = {
    scan: async (page: Page, screen: string) => {
      await expectScreenPasses(page, `${screen} ${where}`);
      const wide = await page.evaluate(() => document.documentElement.scrollWidth - document.documentElement.clientWidth);
      expect(wide, `${screen} ${where}: a página rola de lado em ${wide}px`).toBeLessThanOrEqual(0);
    },
    shoot: (page: Page, screen: string, at?: Locator) => shootTakeOut(page, screen, width, colorScheme, at),
  };
  const states: [TakeOutOptions, (t: Awaited<ReturnType<typeof takeOutTable>>, v: typeof view) => Promise<void>][] = [
    [{ feats: ['radiant'] }, aloneFlow],
    [{ feats: ['pierce'] }, twoPartsFlow],
    [{ ally: true }, rolledFlow],
    [{ ally: true }, otherPlayerLogFlow],
  ];
  for (const [options, flow] of states) {
    const t = await takeOutTable(browser, { colorScheme, masterWidth: width, playerWidth: width, ...takeOutShotScale }, options);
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
      `tirar uma parte de um grupo digitado, os outros estados, passa no axe e nas conferências de layout no tema ${theme}, em ${width}`,
      { tag: ['@a11y', '@MR-012'] },
      async ({ browser }) => {
        test.setTimeout(420_000);
        await scanTakeOutStates(browser, colorScheme, width);
      },
    );
  }
}

/** A level 1 wizard with a low Constitution: so few hit points that one scimitar blow kills outright. */
const frail: CharacterBuild = { ...pensantus, subclassKey: undefined, subclass: undefined, level: 1, scores: { ...pensantus.scores, con: 6 } };

/** The master's damage card with the "Morte instantânea" mark, the lowered amount that takes it away, and the question
 * that follows the apply. */
async function scanInstantDeath(browser: Browser, colorScheme: 'light' | 'dark', width: number): Promise<void> {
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
    const table = await tableForCombat(m, p, `Acessibilidade morte instantânea ${Date.now()}`, true, true, { build: frail, sheet: {} });
    campaignId = table.campaignId;
    // The Capitão starts beside Pensantus (who stands on 5, 7), within the reach of its scimitar.
    await beginAttackCombatRPC(m, table, { 'Capitão Goblin': 20, Pensantus: 10, 'Goblin 1': 5, 'Goblin 2': 4 }, { 'Capitão Goblin': [6, 7], 'Goblin 1': [9, 9], 'Goblin 2': [14, 10] });
    await openSessionPage(m, campaignId);
    await m.getByRole('button', { name: 'Digitar o resultado' }).click();
    await m.getByLabel(/Role 1d20/).fill('18');
    await m.getByRole('button', { name: 'Confirmar 18' }).click();
    const damage = m.getByRole('group', { name: /^Dano de Capitão Goblin em / });
    await damage.getByRole('button', { name: 'Digitar o resultado' }).click();
    await damage.getByLabel(/Role 1d6 para o dano/).fill('6');
    await m.getByRole('button', { name: 'Confirmar 6' }).click();
    const mark = m.getByRole('status').filter({ hasText: /Morte instantânea:/ });
    await expect(mark).toContainText(/sobram \d+ de dano, o máximo é \d+ PV\./);
    await expect(mark).toContainText('Ao aplicar, Pensantus fica a 0 PV com três falhas, e você decide a morte.');
    await expectScreenPasses(m, `Cartão do mestre, dano com a marca de morte instantânea ${where}`);
    await m.getByRole('button', { name: 'Aplicar outro valor' }).click();
    await m.getByLabel('Dano a aplicar').fill('1');
    await expect(m.getByRole('status').filter({ hasText: 'Com 1 de dano não há morte instantânea.' })).toHaveCount(1);
    await expect(mark).toHaveCount(0);
    await expectScreenPasses(m, `Cartão do mestre, valor baixado sem a marca ${where}`);
    await m.getByRole('button', { name: 'Voltar' }).click();
    await m.getByRole('button', { name: /Aplicar \d+ de dano/ }).click();
    const question = m.getByRole('alertdialog', { name: /Confirmar a morte/ });
    await expect(question).toContainText('Pensantus está com três falhas.');
    await expectScreenPasses(m, `A pergunta da morte depois de um dano que mata na hora ${where}`);
  } finally {
    if (campaignId) {
      await endOpenSessionRPC(m, campaignId);
    }
    await master.close();
    await player.close();
  }
}

for (const [colorScheme, theme, width] of [
  ['light', 'claro', 1280],
  ['dark', 'escuro', 390],
] as const) {
  test(`a marca de morte instantânea passa no axe e nas conferências de layout no tema ${theme}, em ${width}px`, { tag: ['@a11y', '@RN-03'] }, async ({ browser }) => {
    test.setTimeout(240_000);
    await scanInstantDeath(browser, colorScheme, width);
  });
}

// A death save with disadvantage (Exaustão 3) takes two d20: the player's card with the source line, the app's button and the two
// typed fields, the master's card of the same save and its fields, and the result with both faces.
async function scanDeathSavePairScreens(browser: Browser, colorScheme: 'light' | 'dark', width: number): Promise<void> {
  const viewport = sizeOf(width);
  const master = await browser.newContext({ storageState: authStatePath('Mestre Teste'), colorScheme, viewport, ...featShotScale });
  const player = await browser.newContext({ storageState: authStatePath('Jogador Teste'), colorScheme, viewport });
  const m = await master.newPage();
  const p = await player.newPage();
  const where = `(${colorScheme}, ${width}px)`;
  const source = 'Exaustão: desvantagem em testes de resistência';
  let campaignId = '';
  try {
    await m.goto('/');
    await p.goto('/');
    const table = await tableForCombat(m, p, `Acessibilidade dois d20 ${Date.now()}`, true, true);
    campaignId = table.campaignId;
    await beginAttackCombatRPC(m, table, { 'Capitão Goblin': 20, Pensantus: 15, 'Goblin 1': 5, 'Goblin 2': 4 });
    await setExhaustionRPC(m, campaignId, table.characterId, 3, 0);
    await adjustVitalsRPC(m, campaignId, table.characterId, { hitPointsCurrent: 0 });
    await openSessionPage(p, campaignId);
    await openSessionPage(m, campaignId);
    await passTurnsToAndWait(m, campaignId, 'Pensantus', [m, p]);

    await expect(p.getByText(source)).toBeVisible();
    await expect(p.getByText('Role 2d20: vale o menor. 10 ou mais é um sucesso')).toBeVisible();
    await expectScreenPasses(p, `Teste contra a morte com desvantagem, dados do app ${where}`);

    await expect(m.getByRole('heading', { name: 'Pensantus está caído: teste contra a morte' })).toBeVisible();
    await expect(m.getByText(/2d20 sem modificador, vale o menor/)).toBeVisible();
    await expectScreenPasses(m, `O mestre, o teste contra a morte com desvantagem ${where}`);
    await m.getByRole('button', { name: 'Digitar o resultado' }).click();
    await expect(m.getByLabel('Primeiro d20')).toBeVisible();
    await expectScreenPasses(m, `O mestre digita os dois d20 do teste contra a morte ${where}`);

    await p.getByRole('button', { name: 'Digitar o resultado' }).click();
    await p.getByLabel('Primeiro d20').fill('17');
    await expectScreenPasses(p, `Teste contra a morte, falta o segundo d20 ${where}`);
    await p.getByLabel('Segundo d20').fill('8');
    await expectScreenPasses(p, `Teste contra a morte, os dois d20 digitados ${where}`);
    await p.getByRole('button', { name: 'Confirmar' }).click();
    await expect(p.getByRole('status').filter({ hasText: '2d20 (17, 8), vale o menor: 8 · dado físico. Falha.' })).toBeVisible();
    await expect(p.getByRole('button', { name: 'Encerrar turno' })).toBeEnabled();
    await expectScreenPasses(p, `Teste contra a morte, o resultado com o dado descartado ${where}`);
  } finally {
    if (campaignId) {
      await endOpenSessionRPC(m, campaignId);
    }
    await master.close();
    await player.close();
  }
}

test('o teste contra a morte com dois d20 passa no axe e nas conferências de layout no tema claro, no desktop', { tag: ['@a11y', '@MR-014', '@RN-03'] }, async ({ browser }) => {
  test.setTimeout(240_000);
  await scanDeathSavePairScreens(browser, 'light', 1280);
});

test('o teste contra a morte com dois d20 passa no axe e nas conferências de layout no tema escuro, no celular', { tag: ['@a11y', '@MR-014', '@RN-03'] }, async ({ browser }) => {
  test.setTimeout(240_000);
  await scanDeathSavePairScreens(browser, 'dark', 390);
});

/** Every state of the line under a saved "Dano/Cura" in a combat (#1627). */
async function scanConcentrationScreens(browser: Browser, colorScheme: 'light' | 'dark', width: number): Promise<void> {
  await concentrationInCombat(browser, colorScheme, width, (page, what) => expectScreenPasses(page, `${what} (${colorScheme}, ${width}px)`));
}

test('a linha da concentração no combate passa no axe e nas conferências de layout no tema claro, no desktop', { tag: ['@a11y', '@RN-22'] }, async ({ browser }) => {
  await scanConcentrationScreens(browser, 'light', 1280);
});

test('a linha da concentração no combate passa no axe e nas conferências de layout no tema escuro, no celular', { tag: ['@a11y', '@RN-22'] }, async ({ browser }) => {
  await scanConcentrationScreens(browser, 'dark', 390);
});

/**
 * Reflexos (Mirror Image, #971): the player's attack on a wizard with duplicates, one turn for each result: a duplicate
 * destroyed (the duplicates' d20 shows 14), the target itself (2), one more destroyed (15) and the last one. The dice are typed,
 * so every result is known.
 */
async function scanDuplicatesAttack(browser: Browser, colorScheme: 'light' | 'dark', width: number): Promise<void> {
  const where = `(${colorScheme}, ${width}px)`;
  const t = await spellsTable(browser, 'Acessibilidade reflexos ataque', { colorScheme, width }, {
    faces: { Pensantus: 20, 'Capitão Goblin': 14, 'Goblin 1': 8, 'Goblin 2': 4 },
    at: { Pensantus: [8, 9], 'Capitão Goblin': [9, 9], ...goblinsAway },
    mirrored: 'Capitão Goblin',
  });
  const { p, campaignId } = t;
  try {
    await openSessionPage(p, campaignId);
    const turns = [
      { die: '14', attack: '19', left: '3', from: '6', says: ['d20 dos reflexos: 14. O ataque foi num reflexo.', 'Acertou um reflexo', 'O reflexo se desfez. Restam 2.', 'Sem dano: o ataque foi num reflexo.'] },
      { die: '2', attack: '1', left: '2', from: '8', says: ['d20 dos reflexos: 2. O ataque foi no alvo.', 'Errou'] },
      { die: '15', attack: '19', left: '2', from: '8', says: ['d20 dos reflexos: 15. O ataque foi num reflexo.', 'O reflexo se desfez. Resta 1.'] },
      { die: '15', attack: '19', left: '1', from: '11', says: ['Era o último reflexo: a magia acabou.'] },
    ];
    for (const [i, turn] of turns.entries()) {
      if (i > 0) {
        await nextTurnOfPensantus(t);
      }
      const sheet = await openDaggerSheet(p);
      const target = sheet.locator('label.target', { hasText: 'Capitão Goblin' });
      const count = `${turn.left} ${turn.left === '1' ? 'reflexo' : 'reflexos'}`;
      await expect(target).toContainText(count);
      if (i === 0) {
        await expectScreenPasses(p, `Reflexos, a lista de alvos com a etiqueta ${where}`);
      }
      await target.click();
      const notice = sheet.locator('app-duplicates-notice');
      await expect(notice).toContainText(`Capitão Goblin tem ${count}. O d20 dos reflexos vem antes do ataque: com ${turn.from} ou mais, o ataque vai num reflexo.`);
      if (i === 0) {
        await expectScreenPasses(p, `Reflexos, o passo Rolar com o aviso ${where}`);
      }
      // A short phone, once: the notice, both dice and "Confirmar" are on the screen together.
      const short = i === 0 && width === 390;
      if (short) {
        await p.setViewportSize({ width: 390, height: 640 });
      }
      await sheet.getByRole('button', { name: 'Digitar o resultado' }).click();
      const die = duplicateField(sheet);
      const d20 = sheet.getByRole('textbox', { name: /Role 1d20/ });
      await expect(die).toBeFocused();
      if (short) {
        for (const part of [notice, die, d20, sheet.getByRole('button', { name: /^Confirmar/ })]) {
          await expect(part).toBeInViewport({ ratio: 1 });
        }
        await expectScreenPasses(p, `Reflexos, os dados digitados (390 × 640, ${colorScheme})`);
        await p.setViewportSize(sizeOf(width));
      }
      await die.fill(turn.die);
      await d20.fill(turn.attack);
      if (i === 0) {
        await expectScreenPasses(p, `Reflexos, os dois dados digitados ${where}`);
      }
      await sheet.getByRole('button', { name: /^Confirmar/ }).click();
      const result = sheet.locator('app-attack-result');
      for (const sentence of turn.says) {
        await expect(result).toContainText(sentence);
      }
      await expectScreenPasses(p, `Reflexos, o resultado ${i + 1} ${where}`);
      await sheet.getByRole('button', { name: 'Fechar' }).last().click();
      await expect(sheet).toHaveCount(0);
    }
    const log = await openCombatLog(p);
    await expect(log).toContainText('Capitão Goblin com Adaga e acertou um reflexo, que se desfez. Resta 1 reflexo.');
    await expect(log).toContainText('Era o último reflexo: a magia acabou.');
    await expectScreenPasses(p, `Reflexos, o registro do combate ${where}`);
  } finally {
    await t.done().catch(() => undefined);
  }
}

/** Reflexos on the master's NPC card: the Capitão attacks Pensantus, who has duplicates, with typed dice. */
async function scanDuplicatesNpcCard(browser: Browser, colorScheme: 'light' | 'dark', width: number): Promise<void> {
  const where = `(${colorScheme}, ${width}px)`;
  const t = await spellsTable(browser, 'Acessibilidade reflexos carta', { colorScheme, width }, {
    faces: { 'Capitão Goblin': 20, Pensantus: 14, 'Goblin 1': 8, 'Goblin 2': 4 },
    at: { Pensantus: [8, 9], 'Capitão Goblin': [9, 9], ...goblinsAway },
    mirrored: 'Pensantus',
  });
  const { m, campaignId } = t;
  try {
    await openSessionPage(m, campaignId);
    await openTurn(m);
    const card = m.locator('app-npc-card');
    await card.getByRole('combobox', { name: 'Alvo' }).click();
    await m.getByRole('option', { name: /^Pensantus/ }).click();
    const notice = card.locator('app-duplicates-notice');
    await expect(notice).toContainText('Pensantus tem 3 reflexos. O d20 dos reflexos vem antes do ataque: com 6 ou mais, o ataque vai num reflexo.');
    await expectScreenPasses(m, `Reflexos, a carta do NPC com o aviso ${where}`);
    await card.getByRole('button', { name: 'Digitar o resultado' }).click();
    const die = duplicateField(card);
    await expect(die).toBeFocused();
    await die.fill('14');
    await card.locator('app-roll-picker input').fill('19');
    await expectScreenPasses(m, `Reflexos, a carta do NPC com os dados digitados ${where}`);
    await card.getByRole('button', { name: /^Confirmar/ }).click();
    const said = card.locator('.res__said');
    for (const sentence of ['d20 dos reflexos: 14. O ataque foi num reflexo.', 'Acertou um reflexo', 'O reflexo se desfez. Restam 2.']) {
      await expect(said).toContainText(sentence);
    }
    await expect(said).not.toContainText('contra CA');
    await expectScreenPasses(m, `Reflexos, o resultado na carta do NPC ${where}`);
    await openOrderRow(m, 'Pensantus');
    await expect(m.locator('app-order-list .tag--dup')).toContainText('2 reflexos');
    await expectScreenPasses(m, `Reflexos, a ordem com a etiqueta ${where}`);
  } finally {
    await t.done().catch(() => undefined);
  }
}

for (const [theme, colorScheme, width] of [
  ['claro, no celular', 'light', 390],
  ['escuro, no desktop', 'dark', 1280],
] as const) {
  test(`o ataque do jogador num alvo com Reflexos passa no axe e nas conferências de layout no tema ${theme}`, { tag: ['@a11y', '@MR-014', '@MR-048'] }, async ({ browser }) => {
    test.setTimeout(420_000);
    await scanDuplicatesAttack(browser, colorScheme, width);
  });
}

for (const [theme, colorScheme, width] of [
  ['claro, no tablet', 'light', 768],
  ['escuro, no celular', 'dark', 390],
] as const) {
  test(`o ataque do NPC num personagem com Reflexos passa no axe e nas conferências de layout no tema ${theme}`, { tag: ['@a11y', '@MR-014', '@MR-048'] }, async ({ browser }) => {
    test.setTimeout(300_000);
    await scanDuplicatesNpcCard(browser, colorScheme, width);
  });
}

/** The log's line of a call that went past a rule (mw-06, MR-014): the master's two readings (an NPC's call, a character's) and the
 * owner's. The calls are made through the API with the rules confirmed; the server keeps only the ones really broken. */
async function scanRulesPassedLog(browser: Browser, colorScheme: 'light' | 'dark', width: number): Promise<void> {
  const viewport = sizeOf(width);
  const master = await browser.newContext({ storageState: authStatePath('Mestre Teste'), colorScheme, viewport });
  const player = await browser.newContext({ storageState: authStatePath('Jogador Teste'), colorScheme, viewport });
  const m = await master.newPage();
  const p = await player.newPage();
  const where = `(${colorScheme}, ${width}px)`;
  let campaignId = '';
  try {
    await m.goto('/');
    await p.goto('/');
    const table = await tableForCombat(m, p, `Acessibilidade regra no registro ${Date.now()}`, true, true);
    campaignId = table.campaignId;
    const enc = await beginAttackCombatRPC(m, table, { 'Goblin 1': 20, Pensantus: 15, 'Capitão Goblin': 5, 'Goblin 2': 4 });
    const idOf = (label: string) => enc.combatants.find((c) => c.label === label)!.id;
    const confirmedRules = ['MASTER_RULE_REACH', 'MASTER_RULE_ACTION_USED', 'MASTER_RULE_ATTACKS_USED'];
    for (let i = 0; i < 2; i++) {
      await combatRPC(m, 'RollAttack', {
        campaignId,
        encounterId: enc.id,
        attackerId: idOf('Goblin 1'),
        attackKey: 'basic:0',
        targetId: idOf('Pensantus'),
        d20Face: 2,
        confirmedRules,
      });
    }
    await passTurnsTo(m, campaignId, 'Pensantus');
    for (const actionKey of ['standard:dodge', 'standard:dash']) {
      await combatRPC(m, 'TakeAction', { campaignId, encounterId: enc.id, combatantId: idOf('Pensantus'), actionKey, confirmedRules });
    }

    await openSessionPage(m, campaignId);
    await openCombatPanel(m, 'Registro');
    await expect(m.getByText('Só você vê').first()).toBeVisible();
    await expect(m.getByText('Você e o dono de Pensantus veem')).toBeVisible();
    await expectScreenPasses(m, `Registro do combate, o mestre seguiu mesmo assim, visto pelo mestre ${where}`);

    await openSessionPage(p, campaignId);
    await openCombatLog(p);
    await expect(p.getByText('Só você e o mestre veem')).toBeVisible();
    await expectScreenPasses(p, `Registro do combate, o mestre seguiu mesmo assim, visto pelo dono ${where}`);
  } finally {
    if (campaignId) {
      await endOpenSessionRPC(m, campaignId);
    }
    await master.close();
    await player.close();
  }
}

test('o registro de uma chamada que passou de uma regra passa no axe e nas conferências de layout no tema claro, no desktop', { tag: ['@a11y', '@MR-014'] }, async ({ browser }) => {
  test.setTimeout(240_000);
  await scanRulesPassedLog(browser, 'light', 1280);
});

test('o registro de uma chamada que passou de uma regra passa no axe e nas conferências de layout no tema escuro, no celular', { tag: ['@a11y', '@MR-014'] }, async ({ browser }) => {
  test.setTimeout(240_000);
  await scanRulesPassedLog(browser, 'dark', 390);
});

/** The NPC's spells in a fight with a map: the card's two tabs, the list, the cast sheet and its done step, the action
 * used, the area dialog with its slot picker, innate casting and a level with no slot. */
async function scanNpcSpells(browser: Browser, colorScheme: 'light' | 'dark', width: number): Promise<void> {
  const where = `(${colorScheme}, ${width}px)`;
  const t = await mapFight(browser, 'Acessibilidade magias do NPC', { width, colorScheme });
  const { m, campaignId } = t;
  try {
    const card = await openNpcCard(m, campaignId, 'Fanático');
    const spells = card.getByRole('tab', { name: /^Magias/ });
    await expect(card.getByRole('tab', { name: 'Ataques e ações' })).toHaveAttribute('aria-selected', 'true');
    await expect(spells).toHaveAccessibleName('Magias 8, 8 magias');
    await expectScreenPasses(m, `Cartão do NPC, as duas abas, em "Ataques e ações" ${where}`);

    await spells.click();
    // The level's name changes as it opens (folded, it lists the spells), so it is found by its group.
    const second = card.locator('[data-group="l2"]');
    const hold = card.getByRole('button', { name: 'Conjurar Imobilizar Pessoa, 2º nível, 1 ação, concentração', exact: true });
    await expect(second).toHaveAttribute('aria-expanded', 'false');
    await expect(second).toHaveAccessibleName(/^2º nível, 3 livres de 3, 2 magias: /);
    await expect(card.getByRole('button', { name: /^Truques, 3 magias: / })).toHaveAttribute('aria-expanded', 'false');
    await expect(hold).toBeHidden();
    await expectScreenPasses(m, `Magias do NPC, a lista fechada ${where}`);

    await second.click();
    await expect(second).toHaveAttribute('aria-expanded', 'true');
    await expect(second).toHaveAccessibleName('2º nível, 3 livres de 3, 2 magias');
    await expect(hold).toBeVisible();
    await expectScreenPasses(m, `Magias do NPC, um nível aberto ${where}`);

    await hold.click();
    const sheet = m.getByRole('dialog');
    await expect(sheet.getByRole('heading', { name: 'Conjurar Imobilizar Pessoa' })).toBeFocused();
    await expect(sheet.getByText('Escolha o alvo (você vê todos)')).toBeVisible();
    await pickChoice(sheet, 'Pensantus');
    await expectScreenPasses(m, `Conjurar com o NPC, com mapa ${where}`);

    await sheet.getByRole('button', { name: 'Conjurar Imobilizar Pessoa' }).click();
    await expect(sheet.getByRole('heading', { name: 'Imobilizar Pessoa conjurada' })).toBeVisible();
    await expect(sheet.getByText('A ação do Fanático foi usada.')).toBeVisible();
    await expectScreenPasses(m, `Conjurar com o NPC, a magia conjurada ${where}`);
    await sheet.getByRole('button', { name: 'Fechar', exact: true }).last().click();
    await expect(sheet).toHaveCount(0);

    await expect(hold).toBeFocused();
    await expect(hold).toHaveAccessibleDescription(/O app avisa antes de conjurar\./);
    await expect(card.getByRole('button', { name: '2º nível, 2 livres de 3, 2 magias', exact: true })).toBeVisible();
    await expect(card).toContainText('Concentração: Imobilizar Pessoa');
    await expectScreenPasses(m, `Magias do NPC, a ação usada ${where}`);

    // Another concentration spell, with the Vigia hidden: the sheet tags it and says what the cast would end.
    await hideNpc(t, 'Vigia', true);
    await card.locator('[data-group="l1"]').click();
    const faith = card.getByRole('button', { name: /^Conjurar Escudo da Fé/ });
    await faith.click();
    const faithSheet = m.getByRole('dialog', { name: 'Conjurar Escudo da Fé' });
    await expect(faithSheet.locator('.mr-tag', { hasText: 'Escondido' })).toBeVisible();
    await expect(faithSheet.getByText('Escudo da Fé encerra a concentração em Imobilizar Pessoa.')).toBeVisible();
    await expectScreenPasses(m, `Conjurar com o NPC, escondido e concentração que termina ${where}`);
    await faithSheet.getByRole('button', { name: 'Cancelar' }).click();
    await expect(faithSheet).toHaveCount(0);
    await hideNpc(t, 'Vigia', false);

    // The two other 2nd-level slots go, and Escudo da Fé takes the concentration off Pensantus, so no save waits later.
    await fanaticCastsRPC(t, 'spell:hold-person', 2, 'Pensantus');
    await fanaticCastsRPC(t, 'spell:hold-person', 2, 'Pensantus');
    await fanaticCastsRPC(t, 'spell:shield-of-faith', 1, 'Fanático');

    const mage = await turnOfNpc(t, 'Arcanista');
    await mage.getByRole('tab', { name: /^Magias/ }).click();
    await expect(mage.locator('[data-group="l3"]')).toHaveAttribute('aria-expanded', 'false');
    await expectScreenPasses(m, `Magias da Arcanista, a lista fechada ${where}`);
    const leftOut = mage.getByRole('button', { name: /^Fora desta lista/ });
    await leftOut.click();
    await expect(leftOut).toHaveAttribute('aria-expanded', 'true');
    await expect(mage.getByText(/Escudo Arcano \(1º\)/)).toBeVisible();
    await expect(mage.getByText(/Contramágica \(3º\)/)).toBeVisible();
    await expectScreenPasses(m, `Magias da Arcanista, "Fora desta lista" aberto ${where}`);
    await mage.locator('[data-group="l3"]').click();
    await mage.getByRole('button', { name: /^Conjurar Bola de Fogo, 3º nível/ }).click();
    const area = m.getByRole('dialog', { name: 'Arcanista conjura Bola de Fogo' });
    const slots = area.getByRole('radiogroup', { name: 'Espaço de magia a gastar' });
    await expect(slots.getByRole('radio')).toHaveCount(3);
    await expect(slots.getByRole('radio', { name: /3º nível/ })).toBeChecked();
    await expectScreenPasses(m, `Área do NPC, a escolha do espaço ${where}`);
    await area.getByRole('button', { name: 'Cancelar' }).click();
    await expect(area).toHaveCount(0);

    const drow = await turnOfNpc(t, 'Vigia');
    await drow.getByRole('tab', { name: /^Magias/ }).click();
    await expect(drow.getByRole('button', { name: /^À vontade, 1 magia: \S/ })).toBeVisible();
    await drow.getByRole('button', { name: /^Por dia, 2 magias: \S/ }).click();
    await expect(drow.getByRole('button', { name: /^Conjurar Escuridão, 2º nível/ })).toContainText('1 uso');
    await expect(drow.getByRole('button', { name: /^Conjurar Fogo das Fadas, 1º nível/ })).toContainText('1 uso');
    await expectScreenPasses(m, `Magias do NPC, conjuração inata ${where}`);

    // Back on the Fanático, with a fresh action: the 2nd level has no slot.
    const again = await turnOfNpc(t, 'Fanático');
    const empty = again.getByRole('button', { name: '2º nível, 0 livres de 3, 2 magias, Sem espaço', exact: true });
    await expect(empty).toHaveAttribute('aria-expanded', 'true');
    const off = again.getByRole('button', { name: /^Conjurar Imobilizar Pessoa/ });
    await expect(off).toHaveAttribute('aria-disabled', 'true');
    await expect(off).toHaveAccessibleDescription(/Sem espaço/);
    await expectScreenPasses(m, `Magias do NPC, um nível sem espaço ${where}`);
  } finally {
    await t.done();
  }
}

/** The cast sheet with an NPC in a fight without a map: no distance, and the master says who is in reach. */
async function scanNpcSpellsTheatre(browser: Browser, colorScheme: 'light' | 'dark', width: number): Promise<void> {
  const where = `(${colorScheme}, ${width}px)`;
  const t = await theatreFight(browser, 'Acessibilidade magias do NPC sem mapa', { width, colorScheme });
  const { m, campaignId } = t;
  try {
    const card = await openNpcCard(m, campaignId, 'Fanático');
    await card.getByRole('tab', { name: /^Magias/ }).click();
    await card.getByRole('button', { name: /^2º nível, 3 livres de 3, 2 magias: / }).click();
    const hold = card.getByRole('button', { name: /^Conjurar Imobilizar Pessoa/ });
    await hold.click();
    const sheet = m.getByRole('dialog', { name: 'Conjurar Imobilizar Pessoa' });
    await expect(sheet.getByText('Você decide quem está ao alcance.')).toBeVisible();
    await pickChoice(sheet, 'Pensantus');
    await expectScreenPasses(m, `Conjurar com o NPC, sem mapa ${where}`);
    await sheet.getByRole('button', { name: 'Cancelar' }).click();
    await expect(sheet).toHaveCount(0);
    await expect(hold).toBeFocused();

    // A spell attack: the slot of the 1st or the 2nd level, and the d20.
    await card.locator('[data-group="l1"]').click();
    await card.getByRole('button', { name: /^Conjurar Infligir Ferimentos/ }).click();
    const inflict = m.getByRole('dialog', { name: 'Conjurar Infligir Ferimentos' });
    const slots = inflict.getByRole('radiogroup', { name: 'Espaço de magia a gastar' });
    await expect(slots.getByRole('radio')).toHaveCount(2);
    await pickChoice(inflict, 'Pensantus');
    await expect(inflict.getByRole('button', { name: 'Conjurar e rolar no app' })).toBeVisible();
    await expect(inflict.getByRole('button', { name: 'Digitar o resultado' })).toBeVisible();
    await expectScreenPasses(m, `Conjurar com o NPC, um ataque de magia ${where}`);
    await inflict.getByRole('button', { name: 'Fechar', exact: true }).click(); // the foot has the two ways to roll, and no "Cancelar"
    await expect(inflict).toHaveCount(0);
  } finally {
    await t.done();
  }
}

/** A hidden NPC, or back in sight, and the master's page reading it. */
async function hideNpc(t: SpellsTable, label: string, hidden: boolean): Promise<void> {
  const enc = await getEncounterRPC(t.m, t.campaignId);
  const combatantId = enc.combatants.find((c) => c.label === label)!.id;
  const after = await combatRPC(t.m, 'SetCombatantHidden', { campaignId: t.campaignId, encounterId: enc.id, combatantId, hidden });
  await waitForEncounterRevision(t.m, after);
}

/** A list of twenty spells on a short phone (390 x 640): the tabs, the attack under them and the list, with no overflow. */
async function scanNpcLongList(browser: Browser): Promise<void> {
  const t = await archmageFight(browser, 'Acessibilidade muitas magias do NPC', { width: 390, height: 640, colorScheme: 'dark' });
  const { m, campaignId } = t;
  const fits = async () =>
    expect(await m.evaluate(() => document.documentElement.scrollWidth - document.documentElement.clientWidth), 'sem rolagem lateral').toBeLessThanOrEqual(0);
  try {
    const card = await openNpcCard(m, campaignId, 'Arquimago');
    const tabs = card.getByRole('tablist');
    await tabs.evaluate((e) => e.scrollIntoView({ block: 'start' }));
    await expect(tabs).toBeInViewport({ ratio: 1 });
    await expect(card.getByRole('tabpanel').getByText('Adaga').first()).toBeInViewport();
    await fits();
    await expectScreenPasses(m, 'Cartão do Arquimago, o ataque sob as abas (dark, 390x640)');

    await card.getByRole('tab', { name: /^Magias/ }).click();
    await tabs.evaluate((e) => e.scrollIntoView({ block: 'start' }));
    await expect(card.locator('[data-group="l0"]')).toBeInViewport({ ratio: 1 });
    await expect(card.locator('[data-group="l9"]')).toBeAttached();
    await fits();
    await expectScreenPasses(m, 'Cartão do Arquimago, a lista de magias (dark, 390x640)');
  } finally {
    await t.done();
  }
}

for (const [scheme, theme, width] of [['light', 'claro', 1280], ['dark', 'escuro', 390]] as const) {
  test(`as magias do NPC no cartão, na folha de conjurar e na área passam no axe e nas conferências de layout no tema ${theme}, em ${width}px`, { tag: ['@a11y', '@MR-014'] }, async ({ browser }) => {
    test.setTimeout(300_000);
    await scanNpcSpells(browser, scheme, width);
  });

  test(`a folha de conjurar de um NPC sem mapa passa no axe e nas conferências de layout no tema ${theme}, em ${width}px`, { tag: ['@a11y', '@MR-014'] }, async ({ browser }) => {
    test.setTimeout(240_000);
    await scanNpcSpellsTheatre(browser, scheme, width);
  });
}

test('as magias do NPC no cartão com vinte magias cabem num celular de 640 px', { tag: ['@a11y', '@MR-014'] }, async ({ browser }) => {
  test.setTimeout(240_000);
  await scanNpcLongList(browser);
});

/** A button of the fold holds its icon and name on one line, inside its own box. */
async function expectOneLine(button: Locator): Promise<void> {
  const fits = await button.evaluate((b) => {
    const box = b.getBoundingClientRect();
    const name = b.querySelector('.std__name')!;
    const icon = b.querySelector('mat-icon')!.getBoundingClientRect();
    const lines = name.getClientRects();
    const text = lines[0];
    return {
      lines: lines.length,
      height: text.height <= 24,
      iconBeside: icon.top < text.bottom && icon.bottom > text.top && icon.right <= text.left,
      inside: icon.left >= box.left && text.right <= box.right,
    };
  });
  expect(fits, '"Esconder-se" em uma linha, com o ícone, dentro do botão').toEqual({ lines: 1, height: true, iconBeside: true, inside: true });
}

/** A side of the Batedor and the Bruto, and the master's page reading it. */
async function sidesOfNpcs(t: SpellsTable, side: 'COMBATANT_SIDE_PARTY' | 'COMBATANT_SIDE_ENEMY'): Promise<void> {
  for (const label of ['Batedor', 'Bruto']) {
    const enc = await getEncounterRPC(t.m, t.campaignId);
    const combatantId = enc.combatants.find((c) => c.label === label)!.id;
    const after = await combatRPC(t.m, 'SetCombatantSide', { campaignId: t.campaignId, encounterId: enc.id, combatantId, side });
    await waitForEncounterRevision(t.m, after);
  }
}

/** The player reads that the NPC tried to hide, and nothing of the result. */
async function expectPlayerReadsOnlyTheTry(log: Locator, label: string): Promise<void> {
  await expect(log).toContainText(`${label} tentou se esconder`);
  await expect(log).not.toContainText(/escondid|Furtividade|Percepção|não nota/i);
}

/** "Ações padrão" on the NPC's card, in one fight: the fold, the two sheets, the master's decision, what is said after, the spent action and a creature that cannot act. */
async function scanStandardActions(browser: Browser, colorScheme: 'light' | 'dark', width: number): Promise<void> {
  const where = `(${colorScheme}, ${width}px)`;
  const t = await standardFight(browser, 'Acessibilidade ações padrão do NPC', { width, colorScheme });
  const { m, p, campaignId } = t;
  try {
    await openSessionPage(p, campaignId);
    const card = await openNpcCard(m, campaignId, 'Batedor');
    const fold = card.getByRole('button', { name: /^Ações padrão/ });
    await expect(card.getByRole('heading', { name: /^Ações padrão/ })).toBeVisible();
    await expect(fold).toHaveAccessibleName(/Disparada, Desengajar, Esquivar…/);
    await expect(fold).toHaveAttribute('aria-expanded', 'false');
    // The title stays on one line; the small text beside it is what gets shorter.
    const title = await boxOf(fold.locator('.mr-fold__title'));
    expect(title.height, `o título da dobra em uma linha ${where}`).toBeLessThan(30);
    await expectScreenPasses(m, `Ações padrão, a dobra fechada ${where}`);

    await fold.click();
    await expect(fold).toHaveAttribute('aria-expanded', 'true');
    const group = card.getByRole('group', { name: 'Ações padrão' });
    const button = (name: string) => group.getByRole('button', { name, exact: true });
    await expect(button('Disparada')).toHaveAccessibleDescription('dobra o movimento do turno');
    await expect(button('Desengajar')).toHaveAccessibleDescription('sai de perto sem provocar ataque');
    await expect(button('Esquivar')).toHaveAccessibleDescription('atacá-lo tem desvantagem');
    await expect(button('Ajudar')).toHaveAccessibleDescription('vantagem para um aliado');
    await expect(button('Esconder-se')).toHaveAccessibleDescription('Furtividade contra Percepção passiva');
    await expectOneLine(button('Esconder-se'));
    if (width < 768) {
      await m.setViewportSize({ width: 360, height: 844 });
      await expectOneLine(button('Esconder-se'));
      await expectScreenPasses(m, `Ações padrão, a dobra aberta (${colorScheme}, 360px)`);
      await m.setViewportSize({ width, height: 844 });
    }
    await expectScreenPasses(m, `Ações padrão, a dobra aberta ${where}`);

    // "Ajudar": the Bruto is the ally; Pensantus, 7.5 m away, can be picked, with the reason and the gavel (the distance warns).
    await button('Ajudar').click();
    const help = m.getByRole('dialog', { name: 'Batedor ajuda' });
    await expect(help.getByRole('heading', { name: 'Batedor ajuda' })).toBeVisible();
    await expect(help.getByRole('radiogroup', { name: 'O que ajudar' })).toBeVisible();
    await expect(help.getByRole('radiogroup', { name: 'Aliado' }).getByRole('radio', { name: 'Bruto' })).toBeChecked();
    await expectScreenPasses(m, `Ajudar pelo NPC, o aliado ${where}`);
    await pickRadio(help, 'Um ataque');
    await help.getByRole('button', { name: 'Continuar' }).click();
    const farTarget = help.getByRole('radiogroup', { name: 'Alvo' }).getByRole('radio', { name: /Pensantus/ });
    await expect(farTarget).toBeEnabled();
    await expect(farTarget).toHaveAccessibleDescription(/Longe demais: no máximo 1,5\sm\./);
    await expect(help).toContainText('Fora da regra:');
    await pickRadio(help, /Pensantus/);
    await expect(help.getByRole('button', { name: 'Ajudar Bruto' })).toBeEnabled();
    await expectScreenPasses(m, `Ajudar pelo NPC, o alvo longe demais ${where}`);
    await help.getByRole('button', { name: 'Voltar' }).click();
    await help.getByRole('button', { name: 'Voltar' }).click();
    await expect(help).toHaveCount(0);

    // With both NPCs on the party's side there is nobody on the other one.
    await sidesOfNpcs(t, 'COMBATANT_SIDE_PARTY');
    await button('Ajudar').click();
    await pickRadio(help, 'Um ataque');
    await help.getByRole('button', { name: 'Continuar' }).click();
    await expect(help.getByText('Não há ninguém ao alcance do Batedor.')).toBeVisible();
    await expectScreenPasses(m, `Ajudar pelo NPC, ninguém ao alcance ${where}`);
    await help.getByRole('button', { name: 'Voltar' }).click();
    await help.getByRole('button', { name: 'Voltar' }).click();
    await expect(help).toHaveCount(0);
    await sidesOfNpcs(t, 'COMBATANT_SIDE_ENEMY');

    // "Esconder-se": the d20 is typed, so the result is the same on every run.
    await button('Esconder-se').click();
    const hide = m.getByRole('dialog', { name: 'Esconder-se' });
    await expect(hide.getByText(/Batedor não se esconde de quem o vê claramente\./)).toBeVisible();
    await expect(hide).toContainText(/Teste de Furtividade do Batedor: [+−]?\d+\./);
    await expectScreenPasses(m, `Esconder-se pelo NPC ${where}`);
    await typeD20(hide, 20);
    await expect(hide).toHaveCount(0);

    const decision = m.getByTestId('hide-card');
    await expect(decision.getByRole('heading', { name: /^Batedor tenta se esconder: Furtividade \d+$/ })).toBeVisible();
    const apply = decision.getByRole('button', { name: /^Aplicar: escondido \(1 não nota\)$/ });
    await expect(apply).toHaveClass(/mat-mdc-outlined-button/);
    await expect(decision.getByRole('button', { name: 'Recusar: não há onde se esconder' })).toBeVisible();
    await expect(decision.getByRole('textbox')).toHaveCount(0);
    await expectScreenPasses(m, `O mestre decide o Esconder-se do NPC ${where}`);
    const log = await openCombatLog(p);
    await expectPlayerReadsOnlyTheTry(log, 'Batedor');
    await expectScreenPasses(p, `Registro do jogador, o NPC tentou se esconder ${where}`);

    await apply.click();
    await expect(decision).toHaveCount(0);
    const status = card.locator('app-npc-status').getByRole('status');
    await expect(status).toContainText('Batedor está escondido de Pensantus.');
    await expect(status).toContainText('Os jogadores ainda veem o Batedor. Para tirá-lo da tela deles, use “Esconder” na ordem.');
    await expectScreenPasses(m, `Ações padrão, depois de aplicar o esconderijo ${where}`);
    await expectPlayerReadsOnlyTheTry(log, 'Batedor');

    // The Hide used the action: the buttons stay whole, and the app warns first.
    const why = card.locator('.std__why');
    await expect(why).toContainText('Ação já usada. O app avisa antes de usar.');
    await expect(button('Esquivar')).toBeEnabled();
    await expect(button('Esquivar')).toHaveAccessibleDescription(/Ação já usada\. O app avisa antes de usar\./);
    await expectScreenPasses(m, `Ações padrão, a ação usada ${where}`);
    await button('Esquivar').click();
    const warning = m.getByRole('alertdialog', { name: 'Isso quebra uma regra' });
    await expect(warning).toBeVisible();
    await expectScreenPasses(m, `Ações padrão, o aviso da ação usada ${where}`);
    await warning.getByRole('button', { name: 'Fazer mesmo assim' }).click();
    await expect(warning).toHaveCount(0);
    await expect(status).toContainText('Batedor está esquivando até o começo do próximo turno dele.');
    await expectScreenPasses(m, `Ações padrão, depois de Esquivar ${where}`);

    // The Bruto's try with a 1: everybody notices it, so there is nothing to apply as hidden.
    const orc = await turnOfNpc(t, 'Bruto');
    const orcFold = orc.getByRole('button', { name: /^Ações padrão/ });
    await orcFold.click();
    const orcGroup = orc.getByRole('group', { name: 'Ações padrão' });
    await orcGroup.getByRole('button', { name: 'Esconder-se', exact: true }).click();
    await typeD20(hide, 1);
    await expect(hide).toHaveCount(0);
    await expect(decision.getByRole('heading', { name: /^Bruto tenta se esconder: Furtividade \d+$/ })).toBeVisible();
    await expect(decision.getByRole('button', { name: 'Aplicar: ninguém é enganado' })).toBeVisible();
    await expect(decision.getByRole('button', { name: /^Aplicar: escondido/ })).toHaveCount(0);
    await expectScreenPasses(m, `O mestre decide, todos notam ${where}`);
    await expectPlayerReadsOnlyTheTry(log, 'Bruto');
    await decision.getByRole('button', { name: 'Recusar: não há onde se esconder' }).click();
    await expect(decision).toHaveCount(0);
    await expectPlayerReadsOnlyTheTry(log, 'Bruto');

    // The far Help, confirmed: the Bruto's action is spent too, so one warning says both and one yes sends it.
    await orcGroup.getByRole('button', { name: 'Ajudar', exact: true }).click();
    const orcHelp = m.getByRole('dialog', { name: 'Bruto ajuda' });
    await pickRadio(orcHelp, 'Um ataque');
    await orcHelp.getByRole('button', { name: 'Continuar' }).click();
    await pickRadio(orcHelp, /Pensantus/);
    await orcHelp.getByRole('button', { name: 'Ajudar Batedor' }).click();
    await expect(ruleWarning(m)).toContainText('A ação deste turno já foi usada');
    await expect(ruleWarning(m)).toContainText('Fora do alcance');
    await expectScreenPasses(m, `Ajudar pelo NPC, o aviso do alvo longe ${where}`);
    await ruleWarning(m).getByRole('button', { name: 'Fazer mesmo assim' }).click();
    await expect(ruleWarning(m)).toHaveCount(0);
    await expect(orcHelp).toContainText('Bruto ajudou Batedor.');
    await expectScreenPasses(m, `Ajudar pelo NPC, feito ${where}`);
    await orcHelp.getByRole('button', { name: 'Fechar', exact: true }).last().click();
    await expect(orcHelp).toHaveCount(0);

    // A creature that cannot act: the server's reason, the buttons off and still in the tab order.
    await waitForEncounterRevision(m, await setConditionsRPC(m, campaignId, await getEncounterRPC(m, campaignId), 'Bruto', ['condition:stunned']));
    await expect(orc.locator('.std__why')).toContainText('Não pode agir: Atordoado');
    for (const name of ['Disparada', 'Desengajar', 'Esquivar', 'Ajudar', 'Esconder-se']) {
      const off = orcGroup.getByRole('button', { name, exact: true });
      await expect(off).toHaveAttribute('aria-disabled', 'true');
      await expect(off).toHaveAccessibleDescription(/Não pode agir: Atordoado/);
      await off.focus();
      await expect(off).toBeFocused();
    }
    await expectScreenPasses(m, `Ações padrão, a criatura não pode agir ${where}`);
  } finally {
    await t.done();
  }
}

for (const [scheme, theme, width] of [['light', 'claro', 1280], ['dark', 'escuro', 390]] as const) {
  test(`as ações padrão no cartão do NPC passam no axe e nas conferências de layout no tema ${theme}, em ${width}px`, { tag: ['@a11y', '@MR-014', '@RN-10', '@RN-34'] }, async ({ browser }) => {
    test.setTimeout(300_000);
    await scanStandardActions(browser, scheme, width);
  });
}

/** The master at `width` and a table with a map, the player beside him; `done` ends the session. */
async function figureTable(browser: Browser, name: string, colorScheme: 'light' | 'dark', width: number) {
  const master = await newSignedInContext(browser, 'Mestre Teste', { viewport: { width, height: width >= 768 ? 900 : 844 }, colorScheme });
  const player = await newSignedInContext(browser, 'Jogador Teste', { viewport: { width: 390, height: 844 }, colorScheme });
  const m = await master.newPage();
  const p = await player.newPage();
  await m.goto('/');
  await p.goto('/');
  const table = await tableForCombat(m, p, `${name} ${Date.now()}`, true);
  const done = async () => {
    await endOpenSessionRPC(m, table.campaignId);
    await master.close();
    await player.close();
  };
  return { m, table, campaignId: table.campaignId, done };
}

/** The card of `label`, on the turn that reaches it. */
async function cardOnTurn(m: Page, campaignId: string, label: string): Promise<Locator> {
  await passTurnsToAndWait(m, campaignId, label, m);
  const card = npcCardOf(m, label);
  await expect(card).toBeVisible();
  return card;
}

/** The card's "Rolar ataque": off while a roll or a damage is out. A scan waits for it to settle. */
function rollButton(card: Locator): Locator {
  return card.getByRole('button', { name: 'Rolar ataque' });
}

async function aimAt(m: Page, card: Locator, target: string): Promise<void> {
  await card.getByRole('combobox', { name: 'Alvo' }).click();
  await m.getByRole('option', { name: new RegExp(`^${target}`) }).click();
}

/** The grip, the size and a throw: the Wight's sword, the Duergar's two attacks and the Bugbear's javelin. */
async function scanChosenFigures(browser: Browser, colorScheme: 'light' | 'dark', width: number): Promise<void> {
  const where = `(${colorScheme}, ${width}px)`;
  const t = await figureTable(browser, 'Acessibilidade figuras de dano', colorScheme, width);
  const { m, campaignId } = t;
  try {
    const npcs = [
      await createCreatureNpcRPC(m, campaignId, 'monster:wight', 'Wight'),
      await createCreatureNpcRPC(m, campaignId, 'monster:duergar', 'Duergar'),
      await createCreatureNpcRPC(m, campaignId, 'monster:bugbear', 'Bugbear'),
    ];
    const enc = await beginPlacedCombatRPC(m, t.table, npcs, { Wight: 20, Duergar: 10, Bugbear: 5, Pensantus: 1 }, { Wight: [2, 7], Duergar: [3, 7], Bugbear: [2, 8], Pensantus: [8, 8] });

    await openSessionPage(m, campaignId);
    await waitForEncounterRevision(m, enc);
    let card = await openNpcCard(m, campaignId, 'Wight');
    await pickRadio(card, /^Espada longa/);
    const grip = card.getByRole('radiogroup', { name: 'Como o Wight segura a Espada longa' });
    await expect(grip.getByRole('radio', { name: /^Uma mão/ })).toHaveAttribute('aria-checked', 'true');
    await expectScreenPasses(m, `A empunhadura do ataque ${where}`);
    await grip.getByRole('radio', { name: /^Duas mãos/ }).click();
    await expect(grip.getByRole('radio', { name: /^Duas mãos/ })).toHaveAttribute('aria-checked', 'true');
    await expectScreenPasses(m, `A empunhadura com duas mãos ${where}`);
    await aimAt(m, card, 'Duergar');
    await typeD20(card, 19);
    const damage = m.getByRole('group', { name: 'Dano de Wight em Duergar' });
    await expect(damage).toContainText('Espada longa · 1d10 + 2, duas mãos');
    await expect(rollButton(card)).toBeDisabled();
    await expectScreenPasses(m, `O cartão do dano diz a figura ${where}`);

    card = await cardOnTurn(m, campaignId, 'Duergar');
    await pickRadio(card, /^Picareta de guerra/);
    const size = card.getByRole('radiogroup', { name: 'Tamanho do Duergar' });
    await size.getByRole('radio', { name: /^Aumentado/ }).click();
    await expect(size.getByRole('radio', { name: /^Aumentado/ })).toHaveAttribute('aria-checked', 'true');
    await expectScreenPasses(m, `O tamanho do Duergar ${where}`);
    // The size is the creature's: the other attack has it too.
    await pickRadio(card, /^Azagaia/);
    await expect(size.getByRole('radio', { name: /^Aumentado/ })).toHaveAttribute('aria-checked', 'true');

    card = await cardOnTurn(m, campaignId, 'Bugbear');
    await pickRadio(card, /^Azagaia/);
    await aimAt(m, card, 'Pensantus');
    const line = card.locator('app-attack-figure');
    await expect(line).toContainText('Arremessada: 1d6 + 2 no lugar de 2d6 + 2.');
    await expectScreenPasses(m, `A azagaia arremessada ${where}`);
    await aimAt(m, card, 'Wight');
    await expect(line).not.toContainText('Arremessada');
  } finally {
    await t.done();
  }
}

/** Flat damage, no damage, four attacks, the form and a swarm at half: one fight. */
async function scanFiguresTheAppReads(browser: Browser, colorScheme: 'light' | 'dark', width: number): Promise<void> {
  const where = `(${colorScheme}, ${width}px)`;
  const t = await figureTable(browser, 'Acessibilidade dano fixo e sem dano', colorScheme, width);
  const { m, campaignId } = t;
  try {
    const npcs = [
      await createCreatureNpcRPC(m, campaignId, 'monster:rat', 'Rato'),
      await createCreatureNpcRPC(m, campaignId, 'monster:ettercap', 'Ettercap'),
      await createCreatureNpcRPC(m, campaignId, 'monster:weretiger-hybrid', 'Homem-tigre'),
      await createCreatureNpcRPC(m, campaignId, 'monster:oni', 'Oni'),
      await createCreatureNpcRPC(m, campaignId, 'monster:swarm-of-rats', 'Enxame'),
    ];
    const enc = await beginPlacedCombatRPC(
      m,
      t.table,
      npcs,
      { Rato: 20, Ettercap: 15, 'Homem-tigre': 12, Oni: 11, Enxame: 8, Pensantus: 1 },
      { Rato: [2, 7], Ettercap: [3, 7], 'Homem-tigre': [6, 7], Oni: [10, 4], Enxame: [8, 9], Pensantus: [14, 7] },
    );

    await openSessionPage(m, campaignId);
    await waitForEncounterRevision(m, enc);
    let card = await openNpcCard(m, campaignId, 'Rato');
    await expect(card).toContainText('1 perfurante');
    await expectScreenPasses(m, `A linha de um dano fixo ${where}`);
    await aimAt(m, card, 'Ettercap');
    await typeD20(card, 19);
    const flat = m.getByRole('group', { name: 'Dano de Rato em Ettercap' });
    await expect(flat).toContainText('Dano fixo de 1: não há dado para rolar.');
    await expect(rollButton(card)).toBeDisabled();
    await expectScreenPasses(m, `O dano fixo não pede dado ${where}`);
    await flat.getByRole('button', { name: 'Calcular o dano' }).click();
    // As any damage the app rolls for an NPC, it is applied at once.
    await expect(flat).toHaveCount(0);
    await expect(m.getByText('Ettercap, 43 de 44 PV')).toBeAttached();

    card = await cardOnTurn(m, campaignId, 'Ettercap');
    await pickRadio(card, /^Teia/);
    await expect(card).toContainText('sem dano · alcance 9 m');
    await expectScreenPasses(m, `A linha de um ataque sem dano ${where}`);
    await aimAt(m, card, 'Rato');
    await typeD20(card, 19);
    await expect(card).toContainText('Acertou');
    await expect(m.getByRole('group', { name: 'Dano de Ettercap em Rato' })).toHaveCount(0);
    await expect(rollButton(card)).toBeEnabled();
    await expectScreenPasses(m, `Um acerto sem dano não abre cartão ${where}`);

    card = await cardOnTurn(m, campaignId, 'Homem-tigre');
    const chips = card.getByRole('radiogroup', { name: 'Ataque' });
    await expect(chips.getByRole('radio')).toHaveCount(4);
    await chips.getByRole('radio', { name: /^Arco longo/ }).click();
    await expect(card.getByRole('status').filter({ hasText: '1d8 + 2' })).toBeVisible();
    await expectScreenPasses(m, `Quatro ataques em etiquetas ${where}`);

    card = await cardOnTurn(m, campaignId, 'Oni');
    await pickRadio(card, /^Glaive/);
    const form = card.getByRole('radiogroup', { name: 'Forma do Oni' });
    await expect(form.getByRole('radio', { name: /^Forma grande/ })).toHaveAttribute('aria-checked', 'true');
    await expect(form.getByRole('radio', { name: /^Forma pequena ou média/ })).toBeVisible();
    await expectScreenPasses(m, `A forma do Oni ${where}`);

    await damageCombatantRPC(m, campaignId, 'Enxame', 12);
    card = await cardOnTurn(m, campaignId, 'Enxame');
    await expect(card.locator('app-attack-figure')).toContainText('Com metade dos PV ou menos: 1d6 no lugar de 2d6.');
    await expectScreenPasses(m, `O enxame na metade dos PV ${where}`);
  } finally {
    await t.done();
  }
}

for (const [scheme, theme, width] of [['light', 'claro', 1280], ['dark', 'escuro', 390]] as const) {
  test(`as figuras de dano escolhidas pelo mestre passam no axe e nas conferências de layout no tema ${theme}, em ${width}px`, { tag: ['@a11y', '@MR-014', '@RN-42'] }, async ({ browser }) => {
    test.setTimeout(300_000);
    await scanChosenFigures(browser, scheme, width);
  });
  test(`o dano fixo, o ataque sem dano e a forma passam no axe e nas conferências de layout no tema ${theme}, em ${width}px`, { tag: ['@a11y', '@MR-014', '@RN-42'] }, async ({ browser }) => {
    test.setTimeout(300_000);
    await scanFiguresTheAppReads(browser, scheme, width);
  });
}

/** The text of an attack the app does not do in full (#1637): on the NPC card and the save's card, and the reminder after a
 * hit (after the damage, with no damage, and at 0 PV). The player's page never has any of it. */
async function scanHitReminders(browser: Browser, colorScheme: 'light' | 'dark', width: number): Promise<void> {
  const where = `(${colorScheme}, ${width}px)`;
  const t = await figureTable(browser, 'Acessibilidade depois do acerto', colorScheme, width);
  const { m, campaignId } = t;
  const player = await newSignedInContext(browser, 'Jogador Teste', { viewport: { width: 390, height: 844 }, colorScheme });
  const p = await player.newPage();
  try {
    const npcs = [
      await createCreatureNpcRPC(m, campaignId, 'monster:shadow', 'Sombra'),
      await createCreatureNpcRPC(m, campaignId, 'monster:ettercap', 'Ettercap'),
      await createCreatureNpcRPC(m, campaignId, 'monster:giant-centipede', 'Centopeia'),
      await createCreatureNpcRPC(m, campaignId, 'monster:shadow', 'Vulto'),
    ];
    const enc = await beginPlacedCombatRPC(
      m,
      t.table,
      npcs,
      { Sombra: 20, Ettercap: 15, Centopeia: 10, Vulto: 8, Pensantus: 1 },
      { Sombra: [2, 7], Ettercap: [3, 9], Centopeia: [4, 7], Vulto: [3, 6], Pensantus: [3, 7] },
    );
    await openSessionPage(m, campaignId);
    await waitForEncounterRevision(m, enc);
    await openSessionPage(p, campaignId);
    const playerLog = await openCombatLog(p);
    const reminder = m.getByTestId('hit-reminder');
    const said = m.getByTestId('reminder-said');
    const rest = 'O app não faz o resto deste ataque: leia e resolva na mesa.';
    const noDamage = 'O ataque Teia acertou e não tem dano. O app não faz o resto: leia e resolva na mesa.';
    const atZero = `Pensantus caiu a 0 PV. ${rest}`;

    /** The player read what the hit brings him, and nothing of the reminder. */
    const playerReads = async (line: RegExp) => {
      await expect(playerLog).toContainText(line);
      await expect(p.getByTestId('hit-reminder')).toHaveCount(0);
      await expect(p.getByTestId('reminder-said').filter({ hasText: /./ })).toHaveCount(0);
      await expect(p.locator('body')).not.toContainText('lembrete');
      await expect(p.locator('body')).not.toContainText('Texto do SRD');
    };

    /** The text behind its button, opened in place with the focus left on it. */
    const openText = async (scope: Locator, name: string) => {
      const button = scope.getByRole('button', { name, exact: true });
      await expect(button).toHaveAttribute('aria-expanded', 'false');
      const panel = m.locator(`[id="${await button.getAttribute('aria-controls')}"]`);
      await expect(panel).toBeHidden();
      await button.focus();
      await button.press('Enter');
      await expect(button).toHaveAttribute('aria-expanded', 'true');
      await expect(button).toBeFocused();
      await expect(panel).toBeVisible();
      await expect(panel).toContainText('Texto do SRD, em inglês');
    };
    const hit = async (card: Locator) => {
      await aimAt(m, card, 'Pensantus');
      await typeD20(card, 19);
    };
    const damage = async (card: Locator) => {
      await card.getByRole('button', { name: 'Rolar dano' }).click();
      await card.getByRole('button', { name: /Aplicar \d+ de dano/ }).click();
      // The reminder may come by the stream before the answer: the card settles first.
      await expect(m.getByText(/Dano de \d+ aplicado/).first()).toBeAttached();
      // A target it took to 0 PV is Inconsciente: the next attack has vantagem, and two d20.
      await expect(card.getByRole('button', { name: /^Rolar (ataque|2d20 no app)$/ })).toBeEnabled();
    };
    const closeButton = (attack: string) => reminder.getByRole('button', { name: new RegExp(`^Fechar o lembrete: ${attack},`) });

    let card = await openNpcCard(m, campaignId, 'Sombra');
    await expect(card).toContainText('O texto diz algo que o app não calcula: leia o lembrete.');
    await openText(card, 'Texto do SRD de Drenar força');
    await expectScreenPasses(m, `O texto aberto no cartão do NPC ${where}`);
    await expect(said).toHaveText('');
    await hit(card);
    await damage(card);
    await expect(said).toHaveText(rest);
    await expect(reminder.getByText(rest)).toBeVisible();
    await expect(reminder.getByText('Texto do SRD, em inglês')).toBeVisible();
    await expectScreenPasses(m, `O lembrete depois do acerto da Sombra ${where}`);
    await playerReads(/Sombra\s*(ataca|atira)[^:]*Pensantus[^:]*: acertou, \d+ de dano/);

    card = await cardOnTurn(m, campaignId, 'Ettercap');
    await pickRadio(card, /^Teia/);
    await hit(card);
    await expect(said).toHaveText(noDamage);
    await expect(reminder).toHaveCount(2);
    await expect(reminder.getByText(noDamage)).toBeVisible();
    await expect(rollButton(card)).toBeEnabled();
    await expectScreenPasses(m, `Dois lembretes, um de um ataque sem dano ${where}`);
    await playerReads(/Ettercap\s*(ataca|atira)[^:]*Pensantus[^:]*: acertou/);
    await closeButton('Drenar força').click();
    await expect(reminder).toHaveCount(1);
    await expect(closeButton('Teia')).toBeFocused();

    card = await cardOnTurn(m, campaignId, 'Centopeia');
    await hit(card);
    await damage(card);
    const save = m.getByTestId('hit-rider');
    await expect(reminder).toHaveCount(1);
    await openText(save, 'Texto do SRD de Mordida');
    await expectScreenPasses(m, `O texto aberto no cartão do teste, ao lado de um lembrete ${where}`);
    await save.getByRole('button', { name: /^Dispensar / }).click();
    await expect(save).toHaveCount(0);
    await closeButton('Teia').click();
    await expect(reminder).toHaveCount(0);
    // With no offer left the focus goes on to the order, which is its own tab on a phone.
    await openTurn(m);

    await adjustVitalsRPC(m, campaignId, t.table.characterId, { hitPointsCurrent: 1 });
    card = await cardOnTurn(m, campaignId, 'Vulto');
    await hit(card);
    await damage(card);
    await expect(said).toHaveText(atZero);
    await expect(reminder.getByText(atZero)).toBeVisible();
    await expectScreenPasses(m, `O lembrete com o alvo a 0 PV ${where}`);
    await playerReads(/Vulto\s*(ataca|atira)[^:]*Pensantus[^:]*: acertou, \d+ de dano/);
  } finally {
    await player.close();
    await t.done();
  }
}

for (const [scheme, theme, width] of [['light', 'claro', 1280], ['dark', 'escuro', 390]] as const) {
  test(`o lembrete depois do acerto e o texto do ataque passam no axe e nas conferências de layout no tema ${theme}, em ${width}px`, { tag: ['@a11y', '@MR-014', '@RN-10', '@RN-40'] }, async ({ browser }) => {
    test.setTimeout(300_000);
    await scanHitReminders(browser, scheme, width);
  });
}

// A spell with a saving throw and a feat that adds a die to the damage (#874), with physical dice: the cast sheet's damage
// step asks for two sums, and the master sees the same damage waiting, at a phone, a tablet and a computer.
async function scanBonusDieDamageScreens(browser: Browser, colorScheme: 'light' | 'dark'): Promise<void> {
  const contexts = await Promise.all(
    (['Mestre Teste', 'Jogador Teste'] as const).map((user) =>
      browser.newContext({ storageState: authStatePath(user), colorScheme, viewport: { width: 390, height: 844 } }),
    ),
  );
  const [m, p] = await Promise.all(contexts.map((c) => c.newPage()));
  let campaignId = '';
  const scanWidths = async (page: Page, screen: string, shown: () => Locator) => {
    for (const width of [390, 768, 1280]) {
      await page.setViewportSize({ width, height: width < 768 ? 844 : 800 });
      await expect(shown()).toBeVisible();
      await expectScreenPasses(page, `${screen} (${colorScheme}, ${width}px)`);
    }
    await page.setViewportSize({ width: 390, height: 844 });
  };
  try {
    await Promise.all([m.goto('/'), p.goto('/')]);
    const table = await tableForCombat(m, p, `Acessibilidade dado a mais ${Date.now()}`, true, true, { sheet: pensantusCasting });
    campaignId = table.campaignId;
    const feat = await createEntryRPC(m, campaignId, 'tableFeat', {
      namePt: 'Chama Teimosa',
      descPt: ['As suas magias de dano queimam um pouco mais.'],
      effects: [{ type: 'spell_modifier', appliesTo: 'damage_spell', spellChange: 'bonus_damage', dice: '1', diceSides: 8 }],
    });
    await giveFeatRPC(m, campaignId, table.characterId, feat);
    await setTableRulesRPC(m, campaignId, { diceMode: 'DICE_MODE_PHYSICAL' });
    // The goblins stand in the cone from Pensantus's square.
    await beginAttackCombatRPC(m, table, { Pensantus: 20, 'Capitão Goblin': 15, 'Goblin 1': 5, 'Goblin 2': 4 }, { 'Capitão Goblin': [11, 2], 'Goblin 1': [6, 7], 'Goblin 2': [7, 7] });

    await openSessionPage(p, campaignId);
    await openActionTab(p, 'Magias');
    await p.getByRole('button', { name: 'Conjurar Mãos Flamejantes' }).click();
    const sheet = p.getByRole('dialog', { name: 'Conjurar Mãos Flamejantes' });
    await sheet.getByRole('button', { name: 'Apontar para…' }).click();
    await sheet.getByRole('listbox', { name: 'Apontar para…' }).getByRole('option', { name: /Goblin 1/ }).click();
    await sheet.getByRole('button', { name: 'Confirmar direção' }).click();
    await sheet.getByRole('button', { name: 'Conjurar Mãos Flamejantes' }).click();
    await expect(sheet.getByRole('heading', { name: /Mãos Flamejantes conjurad/ })).toBeVisible();
    // The damage step, right after the cast, asks for the damage's parts: the spell's dice and the feat's die.
    const fields = () => p.locator('app-cast-sheet app-multi-roll input');
    await expect(fields()).toHaveCount(2);
    await scanWidths(p, 'Os dois campos do dano da magia', () => fields().first());

    await openSessionPage(m, campaignId);
    const waiting = () => m.locator('app-pending-damages').getByRole('group', { name: /^Dano de fogo: Mãos Flamejantes de Pensantus/ });
    await scanWidths(m, 'O dano que o mestre espera de quem joga', waiting);
  } finally {
    if (campaignId) {
      await endOpenSessionRPC(m, campaignId);
    }
    await Promise.all(contexts.map((c) => c.close()));
  }
}

for (const [colorScheme, theme] of [['light', 'claro'], ['dark', 'escuro']] as const) {
  test(`o dano de uma magia com um dado a mais de um talento passa no axe e nas conferências de layout no tema ${theme}`, { tag: ['@a11y', '@MR-014', '@RN-23'] }, async ({ browser }) => {
    test.setTimeout(240_000);
    await scanBonusDieDamageScreens(browser, colorScheme);
  });
}

/** A block of rock two squares wide on the open floor: no smaller space fits over it. */
const rock: Cell[] = [[6, 8], [7, 8], [6, 9], [7, 9]];

/** The master's states of a big creature on the map, from a width where his map takes a drag: held where it fits, over a
 * creature, over a wall, at the edge and where it fits only squeezed, then the refusals that stay after the drop, and at
 * last the drop where it squeezes. The ogre starts at `from`. */
async function scanHeldSpace(m: Page, from: Cell, where: string): Promise<void> {
  const refusedBy = { creature: 'Não cabe aqui: Capitão Goblin está nesse espaço.', wall: 'Não cabe aqui: há uma parede nesse espaço.' };
  const held: [string, Cell, string][] = [
    ['onde cabe', [10, 8], 'Solte para colocar aqui.'],
    ['sobre uma criatura', [15, 7], refusedBy.creature],
    ['sobre uma parede', [6, 8], refusedBy.wall],
    ['na borda do mapa', [18, 3], 'encosta na borda do mapa.'],
    ['onde só cabe espremido', [13, 4], 'Aqui só cabe espremendo-se.'],
  ];
  for (const [state, at, line] of held) {
    await holdOver(m, from, at);
    await expect(spaceStatus(m)).toContainText(line);
    await expectScreenPasses(m, `Ogro segurado ${state} ${where}`);
    await m.keyboard.press('Escape');
    await m.mouse.up();
  }
  for (const [by, at, line] of [['uma criatura', [15, 7], refusedBy.creature], ['uma parede', [6, 8], refusedBy.wall]] as [string, Cell, string][]) {
    await holdOver(m, from, at);
    await m.mouse.up();
    await expect(spaceAlert(m)).toContainText(line);
    await expectScreenPasses(m, `Ogro recusado sobre ${by}, depois de solto ${where}`);
  }
  await holdOver(m, from, [13, 4]);
  await m.mouse.up();
  await expect(spaceStatus(m)).toContainText('Ogro: Espremido.');
}

/** The space of a big creature (RN-21, #973): what the master sees as he moves the ogre, the squeezed board with its
 * legend, and the player's "Mover" with the squeeze of a Large form. A phone's map of the master takes no drag (it is a
 * preview), so there only the squeezed board is scanned, the move made over the API. */
async function scanSpaceScreens(browser: Browser, colorScheme: 'light' | 'dark', width: number): Promise<void> {
  const viewport = sizeOf(width);
  const where = `(${colorScheme}, ${width}px)`;
  const mouth: Cell = [13, 6];
  const t = await spaceTable(browser, 'Acessibilidade espaço', { walls: [...corridor, ...rock], at: { Ogro: mouth }, viewport, colorScheme });
  try {
    const { m, campaignId } = t;
    await openMasterMap(m, campaignId, width);
    if (width >= 700) {
      await scanHeldSpace(m, mouth, where);
    } else {
      const ogre = await combatant(m, campaignId, 'Ogro');
      const { id } = await getEncounterRPC(m, campaignId);
      await combatRPC(m, 'MoveCombatant', { campaignId, encounterId: id, combatantId: ogre.id, col: 13, row: 4 });
    }
    await expect(plate(m)).toHaveCount(1);
    await expect(squeezedLegend(m)).toBeVisible();
    await expectScreenPasses(m, `Ogro espremido no mapa, com a legenda ${where}`);
  } finally {
    await t.done();
  }

  const mover = await moverAsHorse(browser, 'Acessibilidade espaço cavalo', { walls: passage, viewport, colorScheme });
  try {
    const { p } = mover;
    await tapSquare(p, 9, 7);
    await expect(p.getByText('Você só passa espremendo-se.', { exact: true })).toBeVisible();
    await expectScreenPasses(p, `Mover, só espremendo-se ${where}`);
  } finally {
    await mover.done();
  }
}

for (const [scheme, width] of [['light', 1280], ['dark', 390], ['dark', 1280], ['light', 390], ['light', 768], ['dark', 768]] as const) {
  test(`o espaço de uma criatura grande passa no axe e nas conferências de layout no tema ${scheme === 'light' ? 'claro' : 'escuro'}, em ${width}px`, { tag: ['@a11y', '@MR-034'] }, async ({ browser }) => {
    test.setTimeout(300_000);
    await scanSpaceScreens(browser, scheme, width);
  });
}
/** "Digitar o resultado" on a phone, tall and short: the sheet's body alone scrolls to the fields, so the title and the
 * close button stay on the screen. */
async function typingKeepsTheHead(p: Page, sheet: Locator): Promise<void> {
  const before = p.viewportSize()!;
  for (const height of [900, 640]) {
    await p.setViewportSize({ width: 390, height });
    await sheet.getByRole('button', { name: 'Digitar o resultado' }).click();
    await expect(sheet.locator('input.type__field').first()).toBeInViewport();
    await expect(sheet.getByRole('button', { name: 'Fechar' })).toBeInViewport();
    await expect(sheet.getByRole('heading', { level: 2 })).toBeInViewport();
    const scrolledAround = await sheet.locator('.sheet__body').evaluate((body) => {
      let scrolled = 0;
      for (let e = body.parentElement; e && e !== document.body; e = e.parentElement) {
        scrolled += e.scrollTop;
      }
      return scrolled;
    });
    expect(scrolledAround).toBe(0);
    await sheet.getByRole('button', { name: /no app$/ }).click();
  }
  await p.setViewportSize(before);
}

/** "Quem mais é atingido?" (#868): a weapon cantrip's hit with two enemies beside the target asks before the roll, with
 * nothing chosen and the roll waiting; with one chosen the result says what the second creature took. Without `hitDice`
 * the cantrip adds nothing to the hit at this level, the normal case below level 5: the damage has no parts. */
async function scanSecondCreature(browser: Browser, colorScheme: 'light' | 'dark', width: number, hitDice = true): Promise<void> {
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
    const sheetFields: Record<string, unknown> = { weaponKeys: ['equipment:dagger'] };
    const table = await tableForCombat(m, p, `Acessibilidade segunda criatura ${Date.now()}`, true, false, {
      sheet: sheetFields,
      before: async (id, page) => {
        const key = await emberBladeRPC(page, id, hitDice);
        sheetFields.cantripKeys = [key];
        return pensantus;
      },
    });
    campaignId = table.campaignId;
    await beginAttackCombatRPC(m, table, { Pensantus: 20, 'Capitão Goblin': 15, 'Goblin 1': 5, 'Goblin 2': 4 }, {
      'Goblin 1': [6, 7],
      'Goblin 2': [7, 7],
      'Capitão Goblin': [6, 8],
    });
    await openSessionPage(p, campaignId);
    await p.getByRole('button', { name: 'Atacar com Lâmina de Brasa com Adaga' }).click();
    const sheet = p.getByRole('dialog');
    await viaTargetList(p, sheet);
    await sheet.locator('label', { hasText: 'Goblin 1' }).click();
    await typeD20(sheet, 19);

    const question = sheet.getByRole('radiogroup', { name: /^Quem mais é atingido\?/ });
    await expect(question).toBeVisible();
    await expect(sheet.getByText('Escolha uma criatura ou “Ninguém”.')).toBeVisible();
    const roll = sheet.getByRole('button', { name: /no app$/ });
    await expect(roll).toHaveAttribute('aria-disabled', 'true');
    await expectScreenPasses(p, `Ficha de ataque, "Quem mais é atingido?" sem escolha ${where}`);

    await pickRadio(question, 'Goblin 2');
    if (width < 600) {
      await typingKeepsTheHead(p, sheet);
    }
    await roll.click();
    await expect(sheet.getByText('Também em Goblin 2:')).toBeVisible();
    await expectScreenPasses(p, `Ficha de ataque, o dano da segunda criatura ${where}`);
  } finally {
    if (campaignId) {
      await endOpenSessionRPC(m, campaignId);
    }
    await master.close();
    await player.close();
  }
}

test('a segunda criatura de um truque com arma passa no axe e nas conferências de layout no tema claro, no desktop', { tag: ['@a11y', '@MR-014'] }, async ({ browser }) => {
  test.setTimeout(240_000);
  await scanSecondCreature(browser, 'light', 1280);
});

test('a segunda criatura de um truque com arma passa no axe e nas conferências de layout no tema escuro, no celular', { tag: ['@a11y', '@MR-014'] }, async ({ browser }) => {
  test.setTimeout(240_000);
  await scanSecondCreature(browser, 'dark', 390, false);
});

/** Where the card of a push or a pull is scanned, and the traits of the table that offer it. */
interface PushScan {
  readonly colorScheme: 'light' | 'dark';
  readonly width: number;
  readonly who: 'player' | 'master';
  readonly traits: readonly string[];
  /** A trait that leaves a lasting effect, beside the pushes of `traits`. */
  readonly effect?: string;
  /** The push of `traits[0]` allows a Strength saving throw; not read with an `effect`. */
  readonly save?: boolean;
}

/** The fight of an offer, for the steps after the card is on the page. */
interface PushFight {
  readonly m: Page;
  readonly campaignId: string;
  readonly encounterId: string;
  readonly torenId: string;
}

/** Toren, with traits of the table that offer a push or a pull on each hit, shoots Goblin 1 on the map and rolls the
 * damage; `scan` gets the page of `who`, where the offer waits. */
async function onPushOffer(browser: Browser, { who, colorScheme, width, traits, effect, save }: PushScan, scan: (page: Page, fight: PushFight) => Promise<void>): Promise<void> {
  const viewport = sizeOf(width);
  const master = await browser.newContext({ storageState: authStatePath('Mestre Teste'), colorScheme, viewport, ...featShotScale });
  const player = await browser.newContext({ storageState: authStatePath('Jogador Teste'), colorScheme, viewport, ...featShotScale });
  const m = await master.newPage();
  const p = await player.newPage();
  let campaignId = '';
  try {
    await m.goto('/');
    await p.goto('/');
    const pushes = save ? withSavePushTrait(toren, traits[0]) : withPushTrait(toren, ...traits);
    const table = await tableForCombat(m, p, `Acessibilidade empurrão ${Date.now()}`, true, false, {
      before: effect ? withEffectTrait(toren, effect, ...traits) : pushes,
      sheet: { weaponKeys: ['equipment:longbow'], armorKey: 'equipment:chain-mail' },
      goblinHitPoints: 60,
    });
    campaignId = table.campaignId;
    const enc = await beginAttackCombatRPC(m, table, { Toren: 20, 'Capitão Goblin': 5, 'Goblin 1': 4, 'Goblin 2': 3 });
    const id = (label: string) => enc.combatants.find((c) => c.label === label)!.id;
    await shootRPC(p, { campaignId, encounterId: enc.id, attackerId: id('Toren') }, id('Goblin 1'));

    const page = who === 'player' ? p : m;
    await openSessionPage(page, campaignId);
    await scan(page, { m, campaignId, encounterId: enc.id, torenId: id('Toren') });
  } finally {
    if (campaignId) {
      await endOpenSessionRPC(m, campaignId);
    }
    await master.close();
    await player.close();
  }
}

/** From 1024 px up one effect is one row (board card 15) where its column has room for the words, the distances and the
 * buttons side by side; a narrower one, as the master's "Turno" can be, wraps them. */
async function expectPushRow(card: Locator): Promise<void> {
  const body = await boxOf(card.locator('.rider__body'));
  const words = await boxOf(card.locator('.rider__said'));
  const distances = await boxOf(card.getByRole('radiogroup'));
  const buttons = await boxOf(card.locator('.rider__btns'));
  const gap = await card.locator('.rider__body').evaluate((el) => parseFloat(getComputedStyle(el).columnGap) || 0);
  const wordsBasis = 240; // 15rem
  if (body.width >= wordsBasis + distances.width + buttons.width + 2 * gap) {
    expect(distances.x).toBeGreaterThanOrEqual(words.x + words.width - 1);
    expect(buttons.x).toBeGreaterThanOrEqual(distances.x + distances.width - 1);
    expect(distances.y).toBeLessThan(words.y + words.height);
  } else {
    expect(buttons.y).toBeGreaterThanOrEqual(words.y + words.height - 1);
  }
}

/** The card of the push a hit offers (#869, boards nc-01 and nc-02), on the player's page or on the master's "Turno",
 * where it names Toren and says that he decides. */
async function scanPushCard(browser: Browser, who: 'player' | 'master', colorScheme: 'light' | 'dark', width: number): Promise<void> {
  const where = `(${colorScheme}, ${width}px)`;
  await onPushOffer(browser, { who, colorScheme, width, traits: ['Onda de Choque'] }, async (page) => {
    const title = who === 'player' ? 'Onda de Choque em Goblin 1' : 'Toren: Onda de Choque em Goblin 1';
    const card = page.getByTestId('hit-rider');
    await expect(card).toHaveCount(1);
    await expect(card).toHaveAttribute('aria-label', title);
    await expect(card).toContainText('Da mesa');
    await expect(card).toContainText(who === 'player' ? 'Empurra em linha reta, para longe de você.' : 'Empurra em linha reta, para longe de Toren.');
    await expect(card.getByRole('radiogroup', { name: 'Distância do empurrão' })).toBeVisible();
    await expect(card.locator('input[type="radio"][value="10"]')).toBeChecked();
    const push = card.getByRole('button', { name: /^Empurrar 3\sm$/ });
    await expect(push).toBeEnabled();
    await expect(card.getByRole('button', { name: 'Dispensar Onda de Choque' })).toBeEnabled();
    const decides = card.getByText('Toren decide. Você pode responder por Toren.');
    await expect(decides).toHaveCount(who === 'player' ? 0 : 1);
    // The sentence of a wide screen is there from 1024 px up only.
    await expect(card.getByText('Para antes de uma parede ou de uma criatura.')).toBeVisible({ visible: width >= 1024 });

    // Nothing of the card leaves it, and on a phone the words, the distances and the buttons are one column.
    expect(await card.evaluate((el) => el.scrollWidth - el.clientWidth)).toBeLessThanOrEqual(0);
    const distances = await boxOf(card.getByRole('radiogroup'));
    const button = await boxOf(push);
    if (width < 1024) {
      const words = await boxOf(card.locator('.rider__said'));
      expect(distances.y).toBeGreaterThanOrEqual(words.y + words.height - 1);
      expect(button.y).toBeGreaterThanOrEqual(distances.y + distances.height - 1);
    } else {
      await expectPushRow(card);
    }
    await expectScreenPasses(page, `O cartão do empurrão que o acerto oferece, ${who === 'player' ? 'na página do jogador' : 'no "Turno" do mestre'} ${where}`);
  });
}

test('o cartão do empurrão de um acerto passa no axe e nas conferências de layout no tema escuro, no celular do jogador', { tag: ['@a11y', '@MR-014', '@RN-35'] }, async ({ browser }) => {
  test.setTimeout(240_000);
  await scanPushCard(browser, 'player', 'dark', 390);
});

test('o cartão do empurrão de um acerto passa no axe e nas conferências de layout no tema claro, no "Turno" do mestre no desktop', { tag: ['@a11y', '@MR-014', '@RN-35'] }, async ({ browser }) => {
  test.setTimeout(240_000);
  await scanPushCard(browser, 'master', 'light', 1280);
});

test('o cartão de dois efeitos de um acerto passa no axe no tema claro, no celular do jogador, e aplicar um deixa o outro à espera', { tag: ['@a11y', '@MR-014', '@RN-35'] }, async ({ browser }) => {
  test.setTimeout(240_000);
  await onPushOffer(browser, { who: 'player', colorScheme: 'light', width: 390, traits: ['Onda de Choque', 'Laço do Vazio'] }, async (page) => {
    const card = page.getByTestId('hit-rider');
    await expect(card).toHaveCount(1);
    await expect(card).toHaveAttribute('aria-label', 'Acerto em Goblin 1: 2 efeitos');
    await expect(card.getByRole('checkbox')).toHaveCount(2);
    await expect(card.getByRole('button', { name: 'Aplicar os dois' })).toBeEnabled();
    expect(await card.evaluate((el) => el.scrollWidth - el.clientWidth)).toBeLessThanOrEqual(0);
    await expectScreenPasses(page, 'O cartão de dois efeitos de um acerto, na página do jogador (light, 390px)');

    await card.getByText('Laço do Vazio', { exact: true }).click();
    await expect(card.getByRole('checkbox', { name: /Laço do Vazio/ })).not.toBeChecked();
    await card.getByRole('button', { name: /^Empurrar 3\sm$/ }).click();
    await expect(card).toHaveAttribute('aria-label', 'Laço do Vazio em Goblin 1');
    await expect(page.getByTestId('turn-note')).toContainText('Goblin 1');
    await expectScreenPasses(page, 'O cartão que sobra depois de aplicar um dos dois efeitos, na página do jogador (light, 390px)');
  });
});


/** The card of a lasting effect a hit offers (#869, board nc-02 card 2) on the player's page, then its answer's note. */
async function scanEffectCard(browser: Browser, colorScheme: 'light' | 'dark', width: number): Promise<void> {
  const where = `(${colorScheme}, ${width}px)`;
  await onPushOffer(browser, { who: 'player', colorScheme, width, traits: [], effect: 'Frio nos Ossos' }, async (page) => {
    const card = page.getByTestId('hit-rider');
    await expect(card).toHaveCount(1);
    await expect(card).toHaveAttribute('aria-label', 'Frio nos Ossos em Goblin 1');
    await expect(card).toContainText('Da mesa');
    await expect(card.locator('.rider__hint')).toContainText('Goblin 1');
    await expect(card.getByRole('radiogroup')).toHaveCount(0);
    const apply = card.getByRole('button', { name: 'Aplicar', exact: true });
    await expect(apply).toBeEnabled();
    await expect(card.getByRole('button', { name: 'Dispensar Frio nos Ossos' })).toBeEnabled();
    expect(await card.evaluate((el) => el.scrollWidth - el.clientWidth)).toBeLessThanOrEqual(0);
    await expectScreenPasses(page, `O cartão do efeito que um acerto oferece, na página do jogador ${where}`);

    await apply.click();
    await expect(card).toHaveCount(0);
    await expect(page.getByTestId('turn-note')).toContainText('Frio nos Ossos em Goblin 1: aplicado.');
    await expectScreenPasses(page, `A nota do efeito aplicado, na página do jogador ${where}`);
  });
}

test('o cartão do efeito de um acerto passa no axe e nas conferências de layout no tema escuro, no celular do jogador', { tag: ['@a11y', '@MR-014', '@RN-35'] }, async ({ browser }) => {
  test.setTimeout(240_000);
  await scanEffectCard(browser, 'dark', 390);
});

test('o cartão do efeito de um acerto passa no axe e nas conferências de layout no tema claro, no desktop do jogador', { tag: ['@a11y', '@MR-014', '@RN-35'] }, async ({ browser }) => {
  test.setTimeout(240_000);
  await scanEffectCard(browser, 'light', 1280);
});

/** One hit with a push and a lasting effect (#869, board nc-02 card 6): two check rows and one button. */
async function scanPushAndEffectCard(browser: Browser, colorScheme: 'light' | 'dark', width: number): Promise<void> {
  const where = `(${colorScheme}, ${width}px)`;
  await onPushOffer(browser, { who: 'player', colorScheme, width, traits: ['Onda de Choque'], effect: 'Frio nos Ossos' }, async (page) => {
    const card = page.getByTestId('hit-rider');
    await expect(card).toHaveCount(1);
    await expect(card).toHaveAttribute('aria-label', 'Acerto em Goblin 1: 2 efeitos');
    await expect(card.getByRole('checkbox')).toHaveCount(2);
    await expect(card.getByRole('button', { name: 'Aplicar os dois' })).toBeEnabled();
    expect(await card.evaluate((el) => el.scrollWidth - el.clientWidth)).toBeLessThanOrEqual(0);
    await expectScreenPasses(page, `O cartão de um empurrão e um efeito de um acerto, na página do jogador ${where}`);

    await card.getByText('Onda de Choque', { exact: true }).click();
    await expect(card.getByRole('button', { name: 'Aplicar Frio nos Ossos' })).toBeEnabled();
    await expectScreenPasses(page, `O cartão com só o efeito marcado, na página do jogador ${where}`);
  });
}

test('o cartão de um empurrão e um efeito passa no axe e nas conferências de layout no tema claro, no celular do jogador', { tag: ['@a11y', '@MR-014', '@RN-35'] }, async ({ browser }) => {
  test.setTimeout(240_000);
  await scanPushAndEffectCard(browser, 'light', 390);
});

test('o cartão de um empurrão e um efeito passa no axe e nas conferências de layout no tema escuro, no desktop do jogador', { tag: ['@a11y', '@MR-014', '@RN-35'] }, async ({ browser }) => {
  test.setTimeout(240_000);
  await scanPushAndEffectCard(browser, 'dark', 1280);
});

/** The card of a push with a saving throw (#869, board nc-02 cards 3, 11, 12 and 13): waiting for its answer, refused,
 * and left behind by the turn. The answer is held until the busy card is scanned, then refused as a lost server would. */
async function scanSavePushCard(page: Page, { m, campaignId, encounterId, torenId }: PushFight, where: string): Promise<void> {
  const card = page.getByTestId('hit-rider');
  await expect(card).toHaveAttribute('aria-label', 'Onda de Choque em Goblin 1');
  await expect(card).toContainText(/Teste de Força CD\s\d+\.\sSe falhar, é empurrado até 3\sm\./);
  const push = card.getByRole('button', { name: /^Tentar empurrar 3\sm$/ });
  await expect(push).toBeEnabled();
  await expectScreenPasses(page, `O cartão de um empurrão com teste de resistência, na página do jogador ${where}`);

  const call = '**/*CombatService/UseHitRider';
  let release!: () => void;
  const held = new Promise<void>((resolve) => (release = resolve));
  await page.route(call, async (route) => {
    await held;
    await route.fulfill({ status: 503, contentType: 'application/json', body: '{"code":"unavailable","message":"x"}' });
  });
  try {
    await push.click();
    await expect(card).toHaveAttribute('aria-busy', 'true');
    await expect(push).toBeDisabled();
    await expectScreenPasses(page, `O cartão do empurrão esperando a resposta, na página do jogador ${where}`);
  } finally {
    release();
  }
  await expect(page.getByTestId('rider-error')).toContainText('Não foi possível empurrar Goblin 1. Nada mudou: tente de novo.');
  await expect(push).toBeEnabled();
  await expectScreenPasses(page, `O cartão do empurrão recusado, na página do jogador ${where}`);
  await page.unroute(call);

  await combatRPC(m, 'EndTurn', { campaignId, encounterId, expectedCombatantId: torenId });
  await expect(page.getByTestId('rider-gone')).toContainText('A vez passou: Onda de Choque em Goblin 1 ficou sem resposta.');
  await expect(card).toHaveCount(0);
  await expectScreenPasses(page, `O aviso do empurrão que ficou sem resposta, na página do jogador ${where}`);
}

test('o empurrão com teste de resistência, esperando, recusado e sem resposta, passa no axe no tema escuro, no celular do jogador', { tag: ['@a11y', '@MR-014', '@RN-35'] }, async ({ browser }) => {
  test.setTimeout(240_000);
  await onPushOffer(browser, { who: 'player', colorScheme: 'dark', width: 390, traits: ['Onda de Choque'], save: true }, (page, fight) => scanSavePushCard(page, fight, '(dark, 390px)'));
});

test('o "Falta decidir" da folha e os dois cartões de acertos seguidos passam no axe no tema claro, no desktop do jogador', { tag: ['@a11y', '@MR-014', '@RN-35'] }, async ({ browser }) => {
  test.setTimeout(240_000);
  await scanTwoHitCards(browser, 'light', 1280);
});

test('o crítico sem mapa, o dano digitado e o que espera o mestre passam no axe no tema claro, num celular curto do jogador', { tag: ['@a11y', '@MR-014', '@RN-35'] }, async ({ browser }) => {
  test.setTimeout(240_000);
  await scanNoMapCantrip(browser, 'light', { width: 390, height: 640 });
});

/** The master's card of a creature's damage over a player's turn (#1623): still to roll, then rolled, to apply. */
async function scanOffTurnDamage(browser: Browser, colorScheme: 'light' | 'dark', width: number): Promise<void> {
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
    const table = await tableForCombat(m, p, `Acessibilidade dano fora da vez ${Date.now()}`, true, false, { build: toren, sheet: torenSheet });
    campaignId = table.campaignId;
    const { enc, pendingDamageId } = await legendaryHitRPC(m, table);
    await openSessionPage(m, campaignId);
    const card = m.getByTestId('offturn-damages');
    await expect(card.getByRole('button', { name: 'Rolar dano' })).toBeVisible();
    await expectScreenPasses(m, `Mestre, o dano de outra criatura a rolar ${where}`);
    await rollDamageRPC(m, campaignId, enc.id, pendingDamageId);
    await expect(card.getByRole('button', { name: /^Aplicar \d+ de dano$/ })).toBeVisible();
    await expectScreenPasses(m, `Mestre, o dano de outra criatura a aplicar ${where}`);
    // The note names the attacker, however long its name is, and leaves the turn's button whole on the screen.
    await expect(m.getByText('Falta aplicar').filter({ hasText: DRAGON })).toBeInViewport({ ratio: 1 });
    await expect(m.getByRole('button', { name: 'Próximo turno', exact: true })).toBeInViewport({ ratio: 1 });
  } finally {
    if (campaignId) {
      await endOpenSessionRPC(m, campaignId);
    }
    await master.close();
    await player.close();
  }
}

for (const [scheme, width] of [['light', 1280], ['dark', 390]] as const) {
  test(`o dano de uma criatura na vez de um jogador passa no axe e nas conferências de layout no tema ${scheme === 'light' ? 'claro' : 'escuro'}, em ${width}px`, { tag: ['@a11y', '@MR-013', '@RN-02'] }, async ({ browser }) => {
    test.setTimeout(240_000);
    await scanOffTurnDamage(browser, scheme, width);
  });
}

/** The player's notice of what waits off the turn (#948, #1624), as the turn card shows it at `width`. */
async function scanOwed(browser: Browser, scheme: 'light' | 'dark', width: number, what: 'damage' | 'spell' | 'healing'): Promise<void> {
  const viewport = sizeOf(width);
  const where = `(${scheme}, ${width}px)`;
  const who = { damage: undefined, spell: { build: dalva, sheet: dalvaSheet }, healing: { build: brisa, sheet: brisaSheet } }[what];
  const t = await fightTable(browser, `Acessibilidade do aviso ${what}`, { colorScheme: scheme, viewport }, who, what === 'spell' ? nearTheSpikes : undefined);
  try {
    if (what === 'spell') {
      await spikesRPC(t);
      await secondInTheSpikesRPC(t);
    } else {
      await (what === 'damage' ? readiedHitRPC(t) : readiedHealingRPC(t));
    }
    await openSessionPage(t.p, t.campaignId);
    const notice = t.p.getByTestId('owed-damage');
    await expect(notice).toContainText(what === 'healing' ? 'Falta rolar a cura' : 'Falta rolar o dano');
    await expect(notice.getByText(/ em (Goblin 1|Capitão Goblin|Brisa)/)).toHaveCount(what === 'spell' ? 2 : 1);
    expect((await boxOf(notice.getByRole('button'))).height).toBeGreaterThanOrEqual(44);
    await expectScreenPasses(t.p, `Jogador, ${what} que espera fora da vez ${where}`);
  } finally {
    await t.done();
  }
}

for (const [scheme, width] of [['light', 1280], ['dark', 390], ['light', 390], ['dark', 768]] as const) {
  for (const what of ['damage', 'spell', 'healing'] as const) {
    const name = { damage: 'dano', spell: 'dano de uma magia em dois alvos', healing: 'cura' }[what];
    test(`o aviso de ${name} que espera fora da vez passa no axe e nas conferências de layout no tema ${scheme === 'light' ? 'claro' : 'escuro'}, em ${width}px`, { tag: ['@a11y', '@RN-31', '@RN-02'] }, async ({ browser }) => {
      test.setTimeout(240_000);
      await scanOwed(browser, scheme, width, what);
    });
  }
}

for (const [scheme, width] of [['light', 1280], ['dark', 390]] as const) {
  test(`o aviso do dano de uma criatura na vez do próprio jogador passa no axe e nas conferências de layout no tema ${scheme === 'light' ? 'claro' : 'escuro'}, em ${width}px`, { tag: ['@a11y', '@MR-037', '@RN-02'] }, async ({ browser }) => {
    test.setTimeout(240_000);
    const t = await wolfHitBeforeHerTurn(browser, 'Acessibilidade do dano do lobo', { colorScheme: scheme, viewport: sizeOf(width) });
    try {
      await openOnHerTurn(t);
      const button = t.p.getByTestId('owed-damage').filter({ visible: true }).getByRole('button', { name: 'Rolar o dano: Lobo atroz 1' });
      expect((await boxOf(button)).height).toBeGreaterThanOrEqual(44);
      await expectScreenPasses(t.p, `Jogador, o dano da criatura na própria vez (${scheme}, ${width}px)`);
      await refusedEnd(t.p);
      await expectScreenPasses(t.p, `Jogador, a vez recusada pelo dano que falta rolar (${scheme}, ${width}px)`);
    } finally {
      await t.done();
    }
  });
}

for (const [scheme, width] of [['light', 1280], ['dark', 390]] as const) {
  test(`o dano rolado fora da vez que espera o mestre passa no axe e nas conferências de layout no tema ${scheme === 'light' ? 'claro' : 'escuro'}, em ${width}px`, { tag: ['@a11y', '@RN-31', '@RN-02'] }, async ({ browser }) => {
    test.setTimeout(240_000);
    const t = await fightTable(browser, 'Acessibilidade do dano que espera o mestre', { colorScheme: scheme, viewport: sizeOf(width) });
    let close = async (): Promise<void> => {};
    try {
      close = await rolledOnBrisaRPC(browser, t);
      await openSessionPage(t.p, t.campaignId);
      const wait = t.p.getByTestId('owed-wait');
      await expect(wait).toContainText(/Esperando o mestre aplicar \d+ de dano/);
      await expect(wait).toContainText('Espada longa em Brisa');
      await expectScreenPasses(t.p, `Jogador, dano rolado que espera o mestre (${scheme}, ${width}px)`);
    } finally {
      await close();
      await t.done();
    }
  });
}

for (const [scheme, width] of [['light', 1280], ['dark', 390]] as const) {
  test(`o aviso que pede de novo a soma fora da vez passa no axe e nas conferências de layout no tema ${scheme === 'light' ? 'claro' : 'escuro'}, em ${width}px`, { tag: ['@a11y', '@RN-02'] }, async ({ browser }) => {
    test.setTimeout(240_000);
    const t = await takeOutTable(browser, { colorScheme: scheme, playerWidth: width });
    try {
      await readiedSneakRPC(t);
      await takeOutRPC(t, 'Sem aliado perto do alvo');
      await openSessionPage(t.p, t.campaignId);
      const notice = t.p.getByTestId('owed-damage');
      await expect(notice).toContainText('Falta digitar de novo a soma do dano');
      await expect(notice).toContainText('Rapieira em Goblin 1. O mestre tirou uma parte.');
      await expect(notice.getByRole('button', { name: 'Digitar a soma' })).toBeVisible();
      await expectScreenPasses(t.p, `Jogador, a soma pedida de novo fora da vez (${scheme}, ${width}px)`);
    } finally {
      await t.done();
    }
  });
}

for (const [scheme, width] of [['light', 1280], ['dark', 390]] as const) {
  test(`"Adicionar combatentes" com o grupo passa no axe e nas conferências de layout no tema ${scheme === 'light' ? 'claro' : 'escuro'}, em ${width}px`, { tag: ['@a11y', '@RN-19'] }, async ({ browser }) => {
    test.setTimeout(300_000);
    const t = await fightTable(browser, 'Acessibilidade de quem chega depois', { colorScheme: scheme, viewport: sizeOf(width) });
    const { m, campaignId } = t;
    let close = async (): Promise<void> => {};
    const where = `(${scheme}, ${width}px)`;
    try {
      let dialog = await openAdding(m, campaignId);
      await expect(dialog.getByText('Nenhum personagem do grupo para entrar.')).toBeVisible();
      await expectScreenPasses(m, `Mestre, adicionar sem ninguém do grupo de fora ${where}`);
      const late = await latePlayer(browser, t);
      close = late.close;
      await reservedRPC(m, campaignId, 'Sálvia');
      dialog = await openAdding(m, campaignId);
      await expect(dialog.getByText('Reservado: ainda sem jogador')).toBeVisible();
      await expect(dialog.getByRole('checkbox', { name: /Sálvia/ })).toBeDisabled();
      const brisaBox = dialog.getByRole('checkbox', { name: /Brisa/ });
      await expectScreenPasses(m, `Mestre, adicionar com o grupo, ninguém escolhido ${where}`);
      await brisaBox.check();
      const go = dialog.getByRole('button', { name: 'Adicionar 1 personagem' });
      await expect(go).toBeEnabled();
      await expectScreenPasses(m, `Mestre, adicionar com uma personagem escolhida ${where}`);
      await waitForEncounterRevision(m, await joinRPC(t, late.characterId));
      await go.click();
      await expect(dialog.getByRole('alert')).toContainText('Brisa já está no combate. Nada foi mudado.');
      await expectScreenPasses(m, `Mestre, adicionar recusado ${where}`);
    } finally {
      await close();
      await t.done();
    }
  });
}

test('num celular baixo, "Adicionar combatentes" mostra o grupo e o primeiro NPC, e o rodapé fica', { tag: ['@a11y', '@RN-19'] }, async ({ browser }) => {
  test.setTimeout(240_000);
  const t = await fightTable(browser, 'Adicionar num celular baixo', { colorScheme: 'light', viewport: { width: 390, height: 640 } });
  let close = async (): Promise<void> => {};
  try {
    close = (await latePlayer(browser, t)).close;
    await reservedRPC(t.m, t.campaignId, 'Sálvia');
    const dialog = await openAdding(t.m, t.campaignId);
    await expect(dialog.getByText('Quem entra agora rola a iniciativa')).toBeInViewport({ ratio: 1 });
    await expect(dialog.getByText('Brisa', { exact: true })).toBeInViewport({ ratio: 1 });
    await expect(dialog.getByText('Sálvia', { exact: true })).toBeInViewport({ ratio: 1 });
    const go = dialog.getByRole('button', { name: 'Adicionar', exact: true });
    await expect(go).toBeInViewport({ ratio: 1 });
    const npc = await dialog.locator('app-npc-row').first().boundingBox();
    const foot = await dialog.locator('footer').boundingBox();
    expect(npc!.y + npc!.height, 'the first NPC ends above the footer').toBeLessThanOrEqual(foot!.y);
    await dialog.getByText('Quem está escondido só você vê').scrollIntoViewIfNeeded();
    await expect(go).toBeInViewport({ ratio: 1 });
    await expectScreenPasses(t.m, 'Mestre, adicionar num celular baixo (light, 390x640)');
  } finally {
    await close();
    await t.done();
  }
});

/** From 1024 px the conversation is a tab beside the actions, and the card stays over it. */
async function scanLateCardOverChat(page: Page, title: Locator, where: string): Promise<void> {
  if (page.viewportSize()!.width < 1024) {
    return;
  }
  await page.getByRole('tab', { name: /^Conversa/ }).click();
  await expect(title).toBeInViewport();
  await expectScreenPasses(page, `Jogadora, a iniciativa de quem entrou sobre a conversa ${where}`);
}

for (const [scheme, width] of [['light', 1280], ['dark', 390], ['light', 390], ['dark', 1280]] as const) {
  test(`a iniciativa de quem entrou no combate em andamento passa no axe e nas conferências de layout no tema ${scheme === 'light' ? 'claro' : 'escuro'}, em ${width}px`, { tag: ['@a11y', '@RN-19'] }, async ({ browser }) => {
    test.setTimeout(300_000);
    const t = await fightTable(browser, 'Acessibilidade da iniciativa de quem chega', { colorScheme: scheme, viewport: sizeOf(width) });
    const { m, campaignId } = t;
    let close = async (): Promise<void> => {};
    const where = `(${scheme}, ${width}px)`;
    try {
      const late = await latePlayer(browser, t, { colorScheme: scheme, viewport: sizeOf(width) });
      close = late.close;
      const b = late.page;
      const joined = await joinRPC(t, late.characterId);
      await openSessionPage(b, campaignId);
      const title = b.getByRole('heading', { name: 'Role a iniciativa' });
      await expect(title).toBeInViewport();
      const roll = b.getByRole('button', { name: 'Rolar no app' });
      expect((await boxOf(roll)).height).toBeGreaterThanOrEqual(44);
      await expectScreenPasses(b, `Jogadora, a iniciativa de quem entrou ${where}`);
      await scanLateCardOverChat(b, title, where);
      const brisaId = joined.combatants.find((c) => c.label === 'Brisa')!.id;
      const rolled = await combatRPC(m, 'SubmitInitiative', { campaignId, encounterId: t.enc.id, combatantId: brisaId, d20Face: 10 });
      await waitForEncounterRevision(b, rolled);
      await expect(title).toHaveCount(0);
      await expect(b.getByTestId('first-turn')).toContainText('Você age nesta rodada.');
      await expectScreenPasses(b, `Jogadora, quando age quem entrou ${where}`);
    } finally {
      await close();
      await t.done();
    }
  });
}

for (const [scheme, width] of [['light', 1280], ['dark', 390]] as const) {
  test(`quem falta rolar a iniciativa, na ordem do mestre e na da mesa, passa no axe e nas conferências de layout no tema ${scheme === 'light' ? 'claro' : 'escuro'}, em ${width}px`, { tag: ['@a11y', '@RN-19'] }, async ({ browser }) => {
    test.setTimeout(300_000);
    const t = await fightTable(browser, 'Acessibilidade de quem falta rolar', { colorScheme: scheme, viewport: sizeOf(width) });
    const { m, p, campaignId } = t;
    let close = async (): Promise<void> => {};
    const where = `(${scheme}, ${width}px)`;
    try {
      const late = await latePlayer(browser, t);
      close = late.close;
      await joinRPC(t, late.characterId);
      await openSessionPage(m, campaignId);
      await openOrderRow(m, 'Brisa');
      const row = m.locator('app-order-list').getByRole('listitem').last();
      await expect(row).toContainText('Falta a iniciativa');
      const roll = row.getByRole('button', { name: 'Rolar por Brisa' });
      expect((await boxOf(roll)).height).toBeGreaterThanOrEqual(56);
      await expectScreenPasses(m, `Mestre, a linha de quem falta rolar ${where}`);
      await row.getByRole('button', { name: 'Digitar pelo jogador' }).click();
      await expect(row.getByRole('button', { name: 'Salvar' })).toBeVisible();
      await expectScreenPasses(m, `Mestre, digitando a iniciativa na linha ${where}`);
      await openSessionPage(p, campaignId);
      await expect(p.getByText('Esperando a iniciativa')).toHaveCount(1);
      await expectScreenPasses(p, `Outro jogador, a ordem com quem espera a iniciativa ${where}`);
      const tv = await m.context().newPage();
      await tv.goto(tvRoute(campaignId));
      await expect(tv.getByText('Esperando a iniciativa')).toHaveCount(1);
      await expectScreenPasses(tv, `A TV, a ordem com quem espera a iniciativa ${where}`);
    } finally {
      await close();
      await t.done();
    }
  });
}

/** The master's line of a concentration (the name and its eye) and the players' order, on an NPC cleric's Bênção, then on
 * one of the player's own character. */
async function scanConcentrationLine(browser: Browser, colorScheme: 'light' | 'dark'): Promise<void> {
  const viewport = { width: 1280, height: 900 };
  const phone = { width: 390, height: 844 };
  const master = await newSignedInContext(browser, 'Mestre Teste', { viewport, colorScheme });
  const player = await newSignedInContext(browser, 'Jogador Teste', { viewport, colorScheme });
  const m = await master.newPage();
  const p = await player.newPage();
  const where = `(${colorScheme})`;
  let campaignId = '';
  try {
    await m.goto('/');
    await p.goto('/');
    const table = await tableForCombat(m, p, `Acessibilidade concentração ${Date.now()}`);
    campaignId = table.campaignId;
    const body = characterRpcBody('BOSS', { ...brisa, name: 'Acólita Mirra' }) as { sheet: { full: object } };
    body.sheet.full = { ...body.sheet.full, preparedSpellKeys: ['spell:bless'] };
    const acolyte = await createCharacterRPC(m, campaignId, body);
    expect(acolyte.ok(), await acolyte.text()).toBeTruthy();
    let enc = await startEncounterRPC(m, table, [{ characterId: (await acolyte.json()).character.id as string, count: 1, hidden: false }]);
    const caster = enc.combatants.find((c) => c.label === 'Acólita Mirra')!.id;
    for (const c of enc.combatants) {
      enc = await combatRPC(m, 'SubmitInitiative', { campaignId, encounterId: enc.id, combatantId: c.id, d20Face: 2 });
    }
    // The master may type an initiative again during the setup: the cleric goes first.
    enc = await combatRPC(m, 'SubmitInitiative', { campaignId, encounterId: enc.id, combatantId: caster, d20Face: 20 });
    enc = await combatRPC(m, 'BeginCombat', { campaignId, encounterId: enc.id });
    const cast = await callRPC(m, 'meurpg.play.v1.CombatService/CastSpell', {
      campaignId,
      encounterId: enc.id,
      casterId: caster,
      spellKey: 'spell:bless',
      slot: { level: 1 },
      targets: [{ combatantId: caster }],
      idempotencyKey: crypto.randomUUID(),
    });
    expect(cast.ok(), await cast.text()).toBeTruthy();

    await openSessionPage(p, campaignId);
    const column = p.locator('app-order-column');
    await expect(column.getByText('Concentração', { exact: true })).toBeVisible();
    await expectScreenPasses(p, `Ordem do jogador, concentração sem o nome ${where}`);

    // On a phone the order is a strip of chips, where the mark without the name is the word alone.
    await p.setViewportSize(phone);
    const strip = p.locator('app-order-strip');
    await expect(strip).toBeVisible();
    await expect(strip.locator('.tag--conc .tag__text')).toHaveText('Concentração');
    await expectScreenPasses(p, `Faixa do jogador no celular, concentração sem o nome ${where}`);
    await p.setViewportSize(viewport);

    await openSessionPage(m, campaignId);
    await openOrderRow(m, 'Acólita Mirra');
    const order = m.locator('app-order-list');
    await expect(order.getByText('Só você vê o nome da magia.')).toBeVisible();
    await expectScreenPasses(m, `Linha de concentração, o olho riscado ${where}`);

    // A lost answer is said in the row, and nothing changes.
    const call = '**/*CombatService/SetConcentrationNameSeen';
    await m.route(call, (r) => r.fulfill({ status: 503, contentType: 'application/json', body: '{"code":"unavailable","message":"x"}' }));
    await order.getByRole('button', { name: 'Mostrar Bênção aos jogadores' }).click();
    await expect(order.getByRole('alert')).toContainText('O que os jogadores veem não mudou.');
    await expectScreenPasses(m, `Linha de concentração, a mudança recusada ${where}`);
    await m.unroute(call);

    // The answer is held: the eye waits, then the server's answer changes it.
    let release!: () => void;
    const held = new Promise<void>((resolve) => (release = resolve));
    await m.route(call, async (r) => {
      await held;
      await r.continue();
    });
    const eye = order.getByRole('button', { name: 'Mostrar Bênção aos jogadores' });
    try {
      await eye.click();
      await expect(eye).toHaveAttribute('aria-disabled', 'true');
      await expectScreenPasses(m, `Linha de concentração, o olho esperando a resposta ${where}`);
    } finally {
      release();
    }
    await expect(order.getByRole('button', { name: 'Esconder Bênção dos jogadores' })).toBeFocused();
    await m.unroute(call);
    await expect(column.getByText('Concentração: Bênção', { exact: true })).toBeVisible();
    await expect(order.getByText('Os jogadores veem o nome da magia.')).toBeVisible();
    await expectScreenPasses(m, `Linha de concentração, o olho aberto ${where}`);

    // The same line on a phone, where the order is a tab of its own and the row opens again.
    await m.setViewportSize(phone);
    await expect(m.locator('app-combat-master-tabbed')).toBeVisible();
    await openOrderRow(m, 'Acólita Mirra');
    await expect(order.getByText('Os jogadores veem o nome da magia.')).toBeVisible();
    await expectScreenPasses(m, `Linha de concentração, o olho aberto, no celular ${where}`);

    // The player's own character concentrates: its player reads the name whatever the master chooses, and the hint says so.
    const own = enc.combatants.find((c) => c.label === 'Pensantus')!.id;
    await addEffectRPC(m, campaignId, enc.id, 'spell:bless', [own], { casterId: own, duration: { kind: 'EFFECT_DURATION_KIND_ROUNDS', rounds: 10 }, playerVisible: true });
    const row = order.locator(`li[data-combatant="${own}"]`);
    await openOrderRow(m, 'Pensantus');
    await row.getByRole('button', { name: 'Esconder Bênção dos jogadores' }).click();
    await expect(row.getByRole('button', { name: 'Mostrar Bênção aos jogadores' })).toBeFocused();
    await expect(row.locator('.hint')).toHaveText('Só você e quem conjura veem o nome da magia.');
    await expectScreenPasses(m, `Linha de concentração de um personagem de jogador, no celular ${where}`);

    await m.setViewportSize(viewport);
    await expect(m.locator('app-combat-master-tabbed')).toHaveCount(0);
    await openOrderRow(m, 'Pensantus');
    await expect(row.locator('.hint')).toHaveText('Só você e quem conjura veem o nome da magia.');
    await expectScreenPasses(m, `Linha de concentração de um personagem de jogador ${where}`);
  } finally {
    if (campaignId) {
      await endOpenSessionRPC(m, campaignId);
    }
    await master.close();
    await player.close();
  }
}

for (const scheme of ['light', 'dark'] as const) {
  test(`a linha de concentração do mestre e a ordem do jogador passam no axe no tema ${scheme === 'light' ? 'claro' : 'escuro'}, e o olho mostra o nome da magia`, { tag: ['@a11y', '@MR-014', '@RN-22'] }, async ({ browser }) => {
    test.setTimeout(240_000);
    await scanConcentrationLine(browser, scheme);
  });
}

for (const [colorScheme, width, place] of [
  ['light', 1280, 'no tema claro, no desktop'],
  ['dark', 1280, 'no tema escuro, no desktop'],
  ['light', 390, 'no tema claro, no celular'],
  ['dark', 390, 'no tema escuro, no celular'],
] as const) {
  test(`os ataques com a luz passam no axe e nas conferências de layout ${place}`, { tag: ['@a11y', '@MR-036'] }, async ({ browser }) => {
    test.setTimeout(240_000);
    await scanLight(browser, ['unseen', 'nofog'], colorScheme, width);
  });
}

// #868: the mark a weapon cantrip leaves, then the damage it opens when its bearer walks away. Pensantus (level 5) hits
// Goblin 1; the master reads the mark's chip in the order, moves the goblin on its turn, and the player declines the
// opportunity attack and finds the damage to roll, its sheet and the log's line.
async function scanMoveMark(browser: Browser, scheme: 'light' | 'dark', width: number): Promise<void> {
  const viewport = sizeOf(width);
  const where = `(${scheme}, ${width}px)`;
  const master = await browser.newContext({ storageState: authStatePath('Mestre Teste'), colorScheme: scheme, viewport });
  const player = await browser.newContext({ storageState: authStatePath('Jogador Teste'), colorScheme: scheme, viewport });
  const m = await master.newPage();
  const p = await player.newPage();
  let campaignId = '';
  try {
    await m.goto('/');
    await p.goto('/');
    const sheet: Record<string, unknown> = { weaponKeys: ['equipment:dagger'] };
    let key = '';
    const table = await tableForCombat(m, p, `Acessibilidade marca ${Date.now()}`, true, false, {
      sheet,
      before: async (id, page) => {
        key = await createEntryRPC(page, id, 'tableSpell', spellBody('Passo em Chamas', {
          level: 0, range: { kind: 'SPELL_RANGE_KIND_TOUCH' }, attack: '', damage: [], descPt: ['Quem se move depois do golpe se queima.'],
          weaponAttack: { onMove: { damageTypeKey: 'damage-type:fire', dice: '1d8', perTier: '1d8' } },
        }));
        sheet['cantripKeys'] = [key];
        return pensantus;
      },
      goblinHitPoints: 60,
    });
    campaignId = table.campaignId;
    const enc = await beginAttackCombatRPC(m, table, { Pensantus: 20, 'Goblin 1': 15, 'Capitão Goblin': 5, 'Goblin 2': 4 }, { 'Goblin 1': [6, 7], 'Goblin 2': [14, 10], 'Capitão Goblin': [14, 8] });
    const id = (label: string) => enc.combatants.find((c) => c.label === label)!.id;
    const ids = { campaignId, encounterId: enc.id };
    const swing = await callRPC(p, 'meurpg.play.v1.CombatService/RollAttack', { ...ids, attackerId: id('Pensantus'), attackKey: `${key}@equipment:dagger`, targetId: id('Goblin 1'), idempotencyKey: crypto.randomUUID(), d20Face: 18 });
    expect(swing.ok(), await swing.text()).toBeTruthy();
    await combatRPC(p, 'RollDamage', { ...ids, pendingDamageId: ((await swing.json()).pendingDamage as { id: string }).id, rollInApp: true });
    await passTurnsTo(m, campaignId, 'Goblin 1');

    await openSessionPage(m, campaignId);
    await openSessionPage(p, campaignId);
    await openOrderRow(m, 'Goblin 1');
    const chip = m.locator('app-order-list').getByText('Sofre dano se se mover').filter({ visible: true }).first();
    await expect(chip).toBeVisible();
    await expectScreenPasses(m, `Mestre, a marca de um truque na ordem ${where}`);

    await openTurn(m);
    await combatRPC(m, 'MoveCombatant', { ...ids, combatantId: id('Goblin 1'), col: 7, row: 7 });
    await p.getByRole('button', { name: 'Não atacar' }).click();
    await expect(p.getByRole('button', { name: 'Não atacar' })).toHaveCount(0);
    const notice = p.getByTestId('owed-damage').filter({ visible: true });
    await expect(notice).toContainText('Falta rolar o dano');
    await expect(notice).toContainText('Passo em Chamas em Goblin 1');
    await expectScreenPasses(p, `Jogador, o dano de uma marca a rolar ${where}`);

    await notice.getByRole('button', { name: 'Rolar o dano' }).click();
    const rolling = p.getByRole('dialog');
    await expect(rolling).toContainText('Role o dano de Passo em Chamas');
    await expectScreenPasses(p, `Jogador, rolar o dano de uma marca ${where}`);
    await p.keyboard.press('Escape');
    await expect(rolling).toHaveCount(0);

    const log = await openCombatLog(p);
    await expect(log).toContainText(/Goblin 1 se moveu: o dano de Passo em Chamas ainda vai ser rolado/i);
    await expectScreenPasses(p, `Jogador, a linha do registro do dano que espera ${where}`);
  } finally {
    if (campaignId) {
      await endOpenSessionRPC(m, campaignId);
    }
    await master.close();
    await player.close();
  }
}

for (const [scheme, width] of [['light', 390], ['dark', 1280]] as const) {
  test(`a marca de um truque e o dano do movimento passam no axe e nas conferências de layout no tema ${scheme === 'light' ? 'claro' : 'escuro'}, em ${width}px`, { tag: ['@a11y', '@MR-014'] }, async ({ browser }) => {
    test.setTimeout(240_000);
    await scanMoveMark(browser, scheme, width);
  });
}

/** A level 5 fighter whose light crossbow already shot: the row is off with the reason, and the turn goes on. */
async function scanLoadingRefusal(browser: Browser, colorScheme: 'light' | 'dark', width: number): Promise<void> {
  const viewport = { width, height: 900 };
  const master = await browser.newContext({ storageState: authStatePath('Mestre Teste'), colorScheme, viewport });
  const player = await browser.newContext({ storageState: authStatePath('Jogador Teste'), colorScheme, viewport });
  const m = await master.newPage();
  const p = await player.newPage();
  const where = `(${colorScheme}, ${width}px)`;
  let campaignId = '';
  try {
    await m.goto('/');
    await p.goto('/');
    const fighter = { ...brutus, classKey: 'class:fighter', class: 'Guerreiro', subclassKey: 'subclass:champion', subclass: 'Campeão', level: 5 };
    const table = await tableForCombat(m, p, `Acessibilidade recarga ${Date.now()}`, true, true, {
      build: fighter,
      sheet: { weaponKeys: ['equipment:crossbow-light'] },
    });
    campaignId = table.campaignId;
    const enc = await beginAttackCombatRPC(m, table, { [fighter.name]: 20, 'Capitão Goblin': 15, 'Goblin 1': 5, 'Goblin 2': 4 });
    const idOf = (label: string) => enc.combatants.find((c) => c.label === label)!.id;
    await combatRPC(m, 'RollAttack', {
      campaignId,
      encounterId: enc.id,
      attackerId: idOf(fighter.name),
      attackKey: 'equipment:crossbow-light',
      targetId: idOf('Goblin 1'),
      d20Face: 1,
      confirmedRules: ['MASTER_RULE_REACH'],
    });

    await openSessionPage(p, campaignId);
    await expect(p.getByText('Recarga: já disparou nesta ação')).toBeVisible();
    await expectScreenPasses(p, `Ataque com Recarga já usado ${where}`);
  } finally {
    if (campaignId) {
      await endOpenSessionRPC(m, campaignId);
    }
    await master.close();
    await player.close();
  }
}

test('a arma com Recarga que já disparou passa no axe e nas conferências de layout no tema claro, no desktop', { tag: ['@a11y', '@MR-014'] }, async ({ browser }) => {
  test.setTimeout(240_000);
  await scanLoadingRefusal(browser, 'light', 1280);
});

test('a arma com Recarga que já disparou passa no axe e nas conferências de layout no tema escuro, no celular', { tag: ['@a11y', '@MR-014'] }, async ({ browser }) => {
  test.setTimeout(240_000);
  await scanLoadingRefusal(browser, 'dark', 390);
});

/** What a player reads when the master undoes (#1666, #1850): the attack sheet with the damage alone undone, then with the
 * whole attack undone, the cast sheet with a spell undone, and the turn's card once an ended turn is taken back. The
 * sheet stays open in the player's page. */
async function scanUndoneScreens(browser: Browser, colorScheme: 'light' | 'dark', width: number): Promise<void> {
  const viewport = { width, height: 900 };
  const master = await browser.newContext({ storageState: authStatePath('Mestre Teste'), colorScheme, viewport });
  const player = await browser.newContext({ storageState: authStatePath('Jogador Teste'), colorScheme, viewport });
  const m = await master.newPage();
  const p = await player.newPage();
  const where = `(${colorScheme}, ${width}px)`;
  let campaignId = '';
  try {
    await m.goto('/');
    await p.goto('/');
    const table = await tableForCombat(m, p, `Acessibilidade desfazer ${Date.now()}`, true, true, { sheet: pensantusCasting });
    campaignId = table.campaignId;
    await beginAttackCombatRPC(m, table, { Pensantus: 20, 'Capitão Goblin': 15, 'Goblin 1': 5, 'Goblin 2': 4 });
    const undo = async () => {
      const { id } = await getEncounterRPC(m, campaignId);
      const log = await callRPC(m, 'meurpg.play.v1.CombatService/ListCombatLog', { campaignId, encounterId: id });
      const { undoableEventId } = (await log.json()) as { undoableEventId: string };
      await combatRPC(m, 'UndoLastAction', { campaignId, encounterId: id, expectedEventId: undoableEventId });
    };

    await openSessionPage(p, campaignId);
    await p.getByRole('button', { name: 'Atacar com Raio de Fogo' }).click();
    await p.getByRole('region', { name: 'Escolha do alvo' }).getByRole('button', { name: 'Escolher na lista' }).click();
    await p.locator('label', { hasText: 'Goblin 1' }).click();
    await p.getByRole('button', { name: 'Digitar o resultado' }).click();
    await p.getByLabel(/Role 1d20/).fill('16');
    await p.getByRole('button', { name: 'Confirmar 16' }).click();
    await p.getByRole('button', { name: 'Digitar o resultado' }).click();
    await p.getByLabel(/Role 1d10/).fill('3');
    await p.getByRole('button', { name: 'Confirmar 3' }).click();
    await expect(p.getByRole('button', { name: 'Voltar à sua vez' })).toBeFocused();

    // An NPC's damage lands at once: the first undo takes back the damage alone, the second the attack.
    await undo();
    await expect(p.getByText('O mestre desfez o dano.')).toBeVisible();
    await expectScreenPasses(p, `Atacar, o mestre desfez o dano ${where}`);
    await undo();
    await expect(p.getByTestId('sheet-undone')).toContainText('O mestre desfez este ataque. Sua ação voltou.');
    await expect(p.getByRole('button', { name: 'Voltar à sua vez' })).toBeFocused();
    await expectScreenPasses(p, `Atacar, o mestre desfez o ataque ${where}`);
    await p.getByRole('button', { name: 'Voltar à sua vez' }).click();
    await expect(p.getByRole('dialog')).toHaveCount(0);

    // A spell with a slot, cast and not yet rolled: the undo takes back the whole cast.
    await openActionTab(p, 'Magias');
    await p.getByRole('button', { name: 'Conjurar Mísseis Mágicos' }).click();
    await p.getByRole('region', { name: 'Escolha do alvo' }).getByRole('button', { name: 'Escolher na lista' }).click();
    for (let dart = 0; dart < 3; dart++) {
      await p.getByRole('button', { name: 'Pôr um dardo em Goblin 1' }).click();
    }
    await p.getByRole('dialog').getByRole('button', { name: 'Conjurar Mísseis Mágicos' }).click();
    await expect(p.getByText('Falta rolar o dano.').first()).toBeVisible();
    await undo();
    await expect(p.getByTestId('sheet-undone')).toContainText('O mestre desfez esta magia. Sua ação e o espaço de 1º nível voltaram.');
    await expect(p.getByRole('button', { name: 'Voltar à sua vez' })).toBeFocused();
    await expectScreenPasses(p, `Conjurar, o mestre desfez a magia ${where}`);
    await p.getByRole('button', { name: 'Voltar à sua vez' }).click();
    await expect(p.getByRole('dialog')).toHaveCount(0);

    // The turn comes round to Pensantus again, and the master takes back the end that brought it.
    await endTurnOf(p, m, campaignId, 'Pensantus');
    await passTurnsToAndWait(m, campaignId, 'Pensantus', p);
    await expect(p.getByRole('button', { name: 'Encerrar turno' })).toBeVisible();
    // The player's attack sheet is open, nothing rolled, when the master reads the question and takes the turn back.
    await p.getByRole('button', { name: 'Atacar com Raio de Fogo' }).click();
    await p.getByRole('region', { name: 'Escolha do alvo' }).getByRole('button', { name: 'Escolher na lista' }).click();
    await expect(p.getByRole('heading', { name: 'Atacar com Raio de Fogo' })).toBeVisible();
    await openSessionPage(m, campaignId);
    await openCombatPanel(m, 'Registro');
    await m.getByRole('button', { name: 'Desfazer última ação' }).click();
    await expect(m.getByText('Desfazer o fim do turno do Goblin 2?')).toBeVisible();
    await expectScreenPasses(m, `Desfazer o fim de um turno ${where}`);
    await m.getByRole('button', { name: 'Voltar' }).click();
    await undo();
    await expect(p.getByTestId('sheet-undone')).toContainText('O mestre devolveu a vez para o Goblin 2.');
    await expectScreenPasses(p, `Atacar, o mestre devolveu a vez com a folha aberta ${where}`);
    await p.getByRole('dialog').getByRole('button', { name: 'Fechar' }).last().click();
    // The sheet has the sentence too, until it is out of the page.
    await expect(p.getByRole('dialog')).toHaveCount(0);
    await expect(p.getByRole('region', { name: 'Vez no combate' })).toContainText('O mestre devolveu a vez para o Goblin 2. A sua vem em seguida.');
    await expectScreenPasses(p, `O cartão da vez, o mestre devolveu a vez ${where}`);
  } finally {
    if (campaignId) {
      await endOpenSessionRPC(m, campaignId);
    }
    await master.close();
    await player.close();
  }
}

for (const [scheme, width] of [['light', 390], ['dark', 1440]] as const) {
  test(`o que o jogador lê quando o mestre desfaz passa no axe e no layout no tema ${scheme === 'light' ? 'claro' : 'escuro'}, em ${width}px`, { tag: ['@a11y', '@MR-014'] }, async ({ browser }) => {
    test.setTimeout(240_000);
    await scanUndoneScreens(browser, scheme, width);
  });
}

for (const [colorScheme, theme] of [
  ['light', 'claro'],
  ['dark', 'escuro'],
] as const) {
  for (const width of [390, 768, 1280]) {
    test(`o cartão de uma rolagem para dois alvos passa no axe no tema ${theme} (${width}px)`, { tag: ['@a11y', '@MR-014', '@RN-02'] }, async ({ browser }) => {
      test.setTimeout(240_000);
      await scanOneRoll(browser, colorScheme, width);
    });
  }
}
