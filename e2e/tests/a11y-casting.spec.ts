import { mkdirSync } from 'node:fs';
import { join } from 'node:path';
import { expect, type Browser, type Locator, type Page } from '@playwright/test';
import { test } from './diagnostics';
import { openSheetTab, endOpenSessionRPC, openSessionPage, startSessionRPC } from './live-session-support';
import {
  adjustVitalsRPC,
  attackCombatSquares,
  beginAttackCombatRPC,
  combatRPC, confirmActionUsed,
  getEncounterRPC,
  endTurnOf,
  passTurnsTo,
  passTurnsToAndWait,
  pensantusCasting,
  waitTurnLeaves,
  tableForCombat,
} from './combat-support';
import { aurora, auroraSheet, beginPlacedCombatRPC, nael, naelSheet, orla, orlaSheet } from './rests-support';
import { duplicateField, goblinsAway, nextTurnOfPensantus, openCombatCast, spellsTable } from './duplicates-support';
import { castSheet, choiceCard, openCastOf, pickChoice, pickSlotRadio, pickTargetOf, shareRays, tableForCasting, tableForRays } from './casting-support';
import { pickRadio } from './move-support';
import { salvia, salviaSheet } from './creatures-combat-support';
import { combatWithTwoDown } from './revivify-support';
import { openNpcCard } from './npc-spells-support';
import { tableForMaps } from './maps-support';
import { authStatePath, callRPC, characterRpcBody, layoutSize, newSignedInContext, pensantus, openActionTab, openCombatLog, viaTargetList } from './support';
import { FAVOR_WIDTHS, favorShotScale, favorViewport, shootFavor } from './favor-support';
import { setTableRulesRPC } from './table-rules-support';
import { secondPlayer } from './theatre-support';
import { brisa, brisaSheet } from './combat-support';
import { featShotScale } from './feat-options-support';
import { beamCasterTable, beamListTable, beamRow, castZoneRPC, enterZoneRPC, expectOnMap, expectWallCalculated, moreZonesTable, nextStep, openWallSheet, openZoneMenu, sphereTable, tapWallSquare, WALL_SPELL, wallTable, zoneAction, zoneBadges, zoneCard, zoneLayer, zoneListTable, zoneOf, zoneTable, zonesPanel } from './zones-support';
import { bardTable, cuttingBardDies, passWindow, setCuttingWords, type BardTable } from './cutting-words-support';
import { openCombatPanel, openOrderRow, openTurn } from './combat-layout';
import { waitForEncounterRevision } from './revision-support';
import { expectScreenPasses, open, sizeOf } from './a11y-support';
import { createSheetRPC, emptyTable } from './table-sheet-support';
import { createEntryRPC } from './content-support';

/** Casting, the fallen, Escudo, conditions and the master's other amount (Etapa 6,
 * slice 6.5c; E6-09, E6-13, E6-28 to E6-31): every step of the cast sheet, the
 * Escudo Arcano prompt and its answer, the conditions dialog with its tags, the
 * player's concentration line, the opportunity-attack sheet, "Aplicar outro
 * valor" with the concentration reminder, the death saves (stable, then three
 * failures) and the question that confirms a death. */
async function scanCastingScreens(browser: Browser, colorScheme: 'light' | 'dark', width: number): Promise<void> {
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
    const table = await tableForCombat(m, p, `Acessibilidade conjurar ${Date.now()}`, true, true, { sheet: pensantusCasting });
    campaignId = table.campaignId;
    await setTableRulesRPC(m, campaignId, { showSaveDc: true }); // the concentration question below says the DC
    await beginAttackCombatRPC(m, table, { Pensantus: 20, 'Capitão Goblin': 15, 'Goblin 1': 5, 'Goblin 2': 4 });
    await adjustVitalsRPC(m, campaignId, table.characterId, { spellSlotsUsed: [{ level: 1, used: 3 }, { level: 2, used: 2 }] });
    // Pensantus stands next to Goblin 1, so the dagger reaches it for an opportunity attack.
    const begun = await getEncounterRPC(m, campaignId);
    await combatRPC(m, 'MoveCombatant', { campaignId, encounterId: begun.id, combatantId: begun.combatants.find((c) => c.label === 'Pensantus')!.id, col: 8, row: 9 });
    await openSessionPage(m, campaignId);
    await openSessionPage(p, campaignId);

    // The cast sheet: the slot and the darts, then the result and the damage to roll.
    await openActionTab(p, 'Magias');
    await p.getByRole('button', { name: 'Conjurar Mísseis Mágicos' }).click();
    // The darts are tapped on the map first (C7-04): two on one creature, the third on another.
    await expect(p.getByRole('region', { name: 'Escolha do alvo' })).toBeVisible();
    await p.getByRole('button', { name: /^Escolher Capitão Goblin/ }).click();
    await p.getByRole('button', { name: /^Pôr outro dardo em Capitão Goblin/ }).click();
    await expectScreenPasses(p, `Conjurar, os dardos no mapa ${where}`);
    await p.getByRole('region', { name: 'Escolha do alvo' }).getByRole('button', { name: 'Escolher na lista' }).click();
    await expect(p.getByText('É o seu último espaço de 1º nível: depois dele, o Escudo Arcano fica sem espaço.')).toBeVisible();
    await expectScreenPasses(p, `Conjurar, o espaço e os dardos ${where}`);
    const more = (who: string) => p.getByRole('button', { name: `Pôr um dardo em ${who}` });
    await more('Capitão Goblin').click();
    await more('Capitão Goblin').click();
    await more('Goblin 1').click();
    await expect(p.getByText('3 de 3 dardos distribuídos.')).toBeVisible();
    await expectScreenPasses(p, `Conjurar, os três dardos distribuídos ${where}`);
    await p.getByRole('dialog').getByRole('button', { name: 'Conjurar Mísseis Mágicos' }).click();
    await expect(p.getByText('Falta rolar o dano.').first()).toBeVisible();
    await expectScreenPasses(p, `Conjurar, resultado com dano a rolar ${where}`);
    await p.getByRole('button', { name: 'Digitar o resultado' }).click();
    await p.getByLabel(/Role 2d4/).fill('9');
    await expect(p.getByRole('alert').filter({ hasText: 'Digite um número de 2 a 8' })).toBeVisible();
    await expect(p.getByRole('button', { name: /Confirmar/ })).toBeInViewport({ ratio: 1 });
    await expect(p.getByLabel(/Role 2d4/)).toBeInViewport({ ratio: 1 });
    await expectScreenPasses(p, `Conjurar, rolagem do dano inválida ${where}`);
    await p.getByLabel(/Role 2d4/).fill('4');
    await p.getByRole('button', { name: 'Confirmar 4' }).click();
    await p.getByRole('button', { name: 'Digitar o resultado' }).click();
    await p.getByLabel(/Role 1d4/).fill('2');
    await p.getByRole('button', { name: 'Confirmar 2' }).click();
    await expect(p.getByRole('button', { name: 'Voltar à sua vez' })).toBeFocused();
    await expectScreenPasses(p, `Conjurar, resultado final ${where}`);
    await p.getByRole('button', { name: 'Voltar à sua vez' }).click();

    // The conditions: the dialog (the master) and the tags on both screens.
    await openOrderRow(m, 'Goblin 1');
    await m.getByRole('button', { name: 'Mais ações para Goblin 1' }).click();
    await m.getByRole('menuitem', { name: 'Mudar condições' }).click();
    await expect(m.getByRole('dialog', { name: 'Condições de Goblin 1' })).toBeVisible();
    await expectScreenPasses(m, `Condições, a janela ${where}`);
    await m.getByRole('checkbox', { name: 'Envenenado' }).check();
    await m.getByRole('checkbox', { name: 'Derrubado' }).check();
    await m.getByRole('button', { name: 'Salvar condições' }).click();
    await expect(m.getByRole('list', { name: 'Condições de Goblin 1' })).toBeVisible();
    await expectScreenPasses(m, `Condições, as etiquetas na ordem do mestre ${where}`);

    // Escudo Arcano: the prompt, its answer, and the master's card meanwhile (the slots are given back: the cast took the last one).
    await adjustVitalsRPC(m, campaignId, table.characterId, { spellSlotsUsed: [{ level: 1, used: 2 }, { level: 2, used: 0 }] });
    await p.getByRole('button', { name: 'Encerrar turno' }).click();
    // The Capitão steps beside Pensantus, within the reach of its scimitar, for the attacks of its card.
    await waitTurnLeaves(m, campaignId, 'Pensantus');
    await combatRPC(m, 'MoveCombatant', { campaignId, encounterId: begun.id, combatantId: begun.combatants.find((c) => c.label === 'Capitão Goblin')!.id, col: 8, row: 8, forced: true });
    await openTurn(m);
    const card = m.getByRole('region', { name: /Ações do Capitão Goblin|Vez do Capitão Goblin/ });
    await card.getByRole('button', { name: 'Digitar o resultado' }).click();
    await card.getByLabel(/Role 1d20 para Cimitarra/).fill('11');
    await card.getByRole('button', { name: 'Confirmar 11' }).click();
    const prompt = p.getByRole('alertdialog', { name: 'Você foi atingido: usar Escudo Arcano?' });
    await expect(prompt).toBeVisible();
    await expect(prompt.getByText('Capitão Goblin · Cimitarra · Rodada 1')).toBeVisible();
    await expectScreenPasses(p, `Escudo, o aviso ${where}`);
    await expectScreenPasses(m, `Escudo, o cartão do mestre esperando ${where}`);
    await prompt.getByRole('button', { name: 'Conjurar Escudo Arcano' }).click();
    await expect(prompt.getByText('O Escudo Arcano segurou o ataque do Capitão Goblin.')).toBeVisible();
    await expectScreenPasses(p, `Escudo, o resultado ${where}`);
    // On the master's row the shield's label stays on one line, whatever the width of the screen.
    await openOrderRow(m, 'Pensantus');
    const shieldChip = m.getByRole('region', { name: 'Ordem de iniciativa' }).locator('.row__effect', { hasText: 'Escudo Arcano' });
    await expect(shieldChip).toBeVisible();
    expect((await layoutSize(shieldChip)).height).toBeLessThan(30);
    await prompt.getByRole('button', { name: 'Fechar' }).click();
    // The opened row took the phone to "Ordem"; the captain's card is in "Turno".
    await openTurn(m);
    // The captain's turn goes on: a second hit (a critical one) is damage to roll and discard; then Pensantus's turn.
    await card.getByRole('button', { name: 'Digitar o resultado' }).click();
    await card.getByLabel(/Role 1d20 para Cimitarra/).fill('20');
    await card.getByRole('button', { name: 'Confirmar 20' }).click();
    await confirmActionUsed(m);
    await card.getByRole('button', { name: 'Rolar dano' }).click();
    await card.getByRole('button', { name: 'Não aplicar' }).click();
    await card.getByRole('button', { name: 'Descartar' }).click();
    await passTurnsToAndWait(m, campaignId, 'Pensantus', [m, p]);

    // Round 2: Pensantus casts Teia (through the API) and concentrates; the line and its action are his.
    const enc2 = await getEncounterRPC(m, campaignId);
    const cast = await callRPC(p, 'meurpg.play.v1.CombatService/CastSpell', {
      campaignId,
      encounterId: enc2.id,
      casterId: enc2.combatants.find((c) => c.label === 'Pensantus')!.id,
      spellKey: 'spell:web',
      slot: { level: 2 },
      targets: [],
      idempotencyKey: crypto.randomUUID(),
    });
    expect(cast.ok(), await cast.text()).toBeTruthy();
    await expect(p.getByText('Concentrado em Teia', { exact: true })).toBeVisible();
    await expect(p.getByRole('button', { name: 'Encerrar concentração' })).toBeVisible();
    await expectScreenPasses(p, `Concentrado, a linha da vez ${where}`);
    await expectScreenPasses(m, `Concentrado, a ordem do mestre ${where}`);
    // Teia used the action, so "Encerrar turno" ends the turn without asking.
    await p.getByRole('button', { name: 'Encerrar turno' }).click();
    await waitTurnLeaves(m, campaignId, 'Pensantus');
    await passTurnsToAndWait(m, campaignId, 'Capitão Goblin', [m, p]);

    // Off turn: "Ataque de oportunidade" opens the attack sheet with the dagger (a melee weapon).
    await expect(p.getByRole('button', { name: /^Ataque de oportunidade (com |\()Adaga\)?$/ })).toBeVisible();
    await expectScreenPasses(p, `Sua reação, com o ataque de oportunidade ${where}`);
    await p.getByRole('button', { name: /^Ataque de oportunidade (com |\()Adaga\)?$/ }).click();
    await expect(p.getByRole('dialog', { name: /Adaga/ })).toBeVisible();
    await expectScreenPasses(p, `Ataque de oportunidade, escolher o alvo ${where}`);
    await p.getByRole('dialog').getByRole('button', { name: 'Fechar' }).click();

    // Another amount, with the concentration reminder (Pensantus concentrates on Teia).
    await openTurn(m);
    const card2 = m.getByRole('region', { name: /Ações do Capitão Goblin|Vez do Capitão Goblin/ });
    await card2.getByRole('button', { name: 'Digitar o resultado' }).click();
    await card2.getByLabel(/Role 1d20 para Cimitarra/).fill('20');
    await card2.getByRole('button', { name: 'Confirmar 20' }).click();
    await card2.getByRole('button', { name: 'Rolar dano' }).click();
    await card2.getByRole('button', { name: 'Aplicar outro valor' }).click();
    await expectScreenPasses(m, `Aplicar outro valor ${where}`);
    await card2.getByLabel('Dano a aplicar').fill('1');
    await card2.getByRole('button', { name: 'Aplicar 1 de dano' }).click();
    await expect(card2.getByText(/1 de dano aplicado/).first()).toBeVisible();
    // The damage on a concentrating character asks its owner for the save (PM-04): the prompt, the master's card, the result.
    const save = p.getByRole('alertdialog', { name: 'Concentração em risco: teste de resistência de Constituição contra CD 10' });
    await expect(save).toBeVisible();
    await expectScreenPasses(p, `Concentração em risco, o aviso ${where}`);
    await expectScreenPasses(m, `Concentração em risco, o cartão do mestre ${where}`);
    await save.getByRole('button', { name: 'Rolar no app' }).click();
    await expect(save.getByRole('button', { name: 'Fechar' })).toBeVisible();
    await expectScreenPasses(p, `Concentração em risco, o resultado ${where}`);
    await save.getByRole('button', { name: 'Fechar' }).click();

    // The fallen, first stable: three successes.
    await adjustVitalsRPC(m, campaignId, table.characterId, { hitPointsCurrent: 0 });
    for (let i = 0; i < 3; i++) {
      await passTurnsToAndWait(m, campaignId, 'Pensantus', [m, p]);
      await expect(p.getByRole('heading', { name: 'Pensantus está caído' })).toBeVisible();
      if (i === 0) {
        await expectScreenPasses(p, `Caído, antes de rolar ${where}`);
      }
      await p.getByRole('button', { name: 'Digitar o resultado' }).click();
      await p.getByLabel(/Role 1d20 para o teste contra a morte/).fill('15');
      if (i === 0) {
        await expectScreenPasses(p, `Caído, rolagem física ${where}`);
      }
      await p.getByRole('button', { name: 'Confirmar 15' }).click();
      await expect(p.getByRole('status').filter({ hasText: 'Teste contra a morte' })).toBeVisible();
      if (i === 0) {
        // The result line shows while the roll call is still running (the app marks itself busy and disables every button that
        // takes a call), and axe reads a button's colour live but its disabled state from a snapshot of the page: scanned
        // mid-way, a disabled grey is judged as a live label. Wait for the busy state to end on "Encerrar turno", which is on
        // the screen for the whole turn ("Encerrar concentração" is not: the concentration can end while the call lands).
        await expect(p.getByRole('button', { name: 'Encerrar turno' })).toBeEnabled();
        await expectScreenPasses(p, `Caído, depois de rolar ${where}`);
      }
      await endTurnOf(p, m, campaignId, 'Pensantus');
    }
    await expect(p.getByText('Pensantus está estável.')).toBeVisible();
    await expectScreenPasses(p, `Estável, fora da vez ${where}`);
    await passTurnsTo(m, campaignId, 'Pensantus');
    await expect(p.getByText(/Estável: não rola mais testes contra a morte/)).toBeVisible();
    await expectScreenPasses(p, `Estável, na vez ${where}`);

    // Healed and down again: now three failures, and the master's question.
    await adjustVitalsRPC(m, campaignId, table.characterId, { hitPointsCurrent: 5 });
    await adjustVitalsRPC(m, campaignId, table.characterId, { hitPointsCurrent: 0 });
    for (let i = 0; i < 2; i++) {
      await passTurnsTo(m, campaignId, 'Capitão Goblin');
      await passTurnsToAndWait(m, campaignId, 'Pensantus', [m, p]);
      await p.getByRole('button', { name: 'Digitar o resultado' }).click();
      await p.getByLabel(/Role 1d20 para o teste contra a morte/).fill(i === 0 ? '1' : '2');
      await p.getByRole('button', { name: i === 0 ? 'Confirmar 1' : 'Confirmar 2' }).click();
      await endTurnOf(p, m, campaignId, 'Pensantus');
    }
    await expect(m.getByRole('alertdialog', { name: /Confirmar a morte/ })).toBeVisible();
    await expect(m.getByRole('alertdialog', { name: /Confirmar a morte/ })).toBeInViewport({ ratio: 1 });
    await expectScreenPasses(m, `Confirmar a morte ${where}`);
    await expectScreenPasses(p, `Caído, três falhas, para o jogador ${where}`);
  } finally {
    if (campaignId) {
      await endOpenSessionRPC(m, campaignId);
    }
    await master.close();
    await player.close();
  }
}

test('conjurar, cair, o Escudo e as condições passam no axe e nas conferências de layout no tema claro, no desktop', { tag: ['@a11y', '@MR-014'] }, async ({ browser }) => {
  test.setTimeout(400_000);
  await scanCastingScreens(browser, 'light', 1280);
});

test('conjurar, cair, o Escudo e as condições passam no axe e nas conferências de layout no tema escuro, no celular', { tag: ['@a11y', '@MR-014'] }, async ({ browser }) => {
  test.setTimeout(400_000);
  await scanCastingScreens(browser, 'dark', 390);
});

/** The spells in the session (Etapa 8, slice 8.4; E8-02, E8-03): the list with its "?" and slot
 * rows, the details sheet, the cast sheet with its "?", the details over it, the result a player
 * reads, and the master's card under Sono in the log. */
async function scanCombatDetailsScreens(browser: Browser, colorScheme: 'light' | 'dark', width: number): Promise<void> {
  const viewport = { width, height: 900 };
  const master = await browser.newContext({ storageState: authStatePath('Mestre Teste'), colorScheme, viewport, ...featShotScale });
  const player = await browser.newContext({ storageState: authStatePath('Jogador Teste'), colorScheme, viewport });
  const m = await master.newPage();
  const p = await player.newPage();
  const where = `(${colorScheme}, ${width}px)`;
  const phone = width < 768;
  let campaignId = '';
  try {
    await m.goto('/');
    await p.goto('/');
    const table = await tableForCombat(m, p, `Acessibilidade magias ${Date.now()}`, true, true);
    campaignId = table.campaignId;
    // The three around Goblin 1, so Sono placed on it catches them.
    await beginAttackCombatRPC(m, table, { Pensantus: 20, 'Capitão Goblin': 15, 'Goblin 1': 5, 'Goblin 2': 4 }, { 'Capitão Goblin': [9, 10], 'Goblin 1': [9, 9], 'Goblin 2': [10, 9] });
    await openSessionPage(m, campaignId);
    await openSessionPage(p, campaignId);

    await openActionTab(p, 'Magias');
    await expect(p.getByRole('button', { name: 'Conjurar Sono' })).toBeVisible();
    await expectScreenPasses(p, `Magias e os espaços ${where}`);

    await openActionTab(p, 'Magias');
    await p.getByRole('button', { name: 'Conjurar Sono' }).click();
    const sheet = p.getByRole('dialog', { name: 'Conjurar Sono' });
    // The area picker (PM-02a, PM-02b): the map before a point, then a point with nobody seen in it and its confirmation.
    const map = sheet.getByRole('application', { name: 'Mapa: escolha o ponto da Sono' });
    await expect(map).toBeFocused();
    await expectScreenPasses(p, `Conjurar Sono, o ponto no mapa ${where}`);
    await map.press('Shift+ArrowUp');
    // The hint under the title follows the keyboard: it names the distance of the point the arrows reached, before Enter places it.
    const hint = sheet.locator('.hint');
    await expect(hint).toContainText(/Ponto a\s+\d+,\d\s+m de você/);
    const first = await hint.innerText();
    await map.press('Shift+ArrowUp');
    await expect(hint).not.toHaveText(first);
    await map.press('Enter');
    await expect(sheet.getByText(/Ponto a\s+.* de você/).first()).toBeVisible();
    await expectScreenPasses(p, `Conjurar Sono, o ponto colocado ${where}`);
    await map.press('c');
    await expect(sheet.getByRole('listbox', { name: 'Centrar em…' })).toBeFocused();
    await expectScreenPasses(p, `Conjurar Sono, "Centrar em…" ${where}`);
    await sheet.getByRole('listbox', { name: 'Centrar em…' }).press('Escape');
    await map.press('Enter');
    await expect(sheet.getByText('Ninguém que você vê está na área.')).toBeVisible();
    await expect(sheet.getByRole('button', { name: 'Mudar o local' })).toBeFocused();
    await expectScreenPasses(p, `Conjurar Sono, ninguém na área ${where}`);
    await sheet.getByRole('button', { name: 'Mudar o local' }).click();
    await sheet.getByRole('button', { name: 'Centrar em…' }).click();
    await sheet.getByRole('listbox', { name: 'Centrar em…' }).getByRole('option', { name: /Goblin 1/ }).click();
    await sheet.getByRole('button', { name: 'Confirmar local' }).click();
    await expect(sheet.getByRole('heading', { name: 'Quem está na área' })).toBeFocused();
    await expectScreenPasses(p, `Conjurar Sono, quem está na área ${where}`);
    await sheet.getByRole('button', { name: 'Detalhes de Sono' }).click();
    await expect(p.getByRole('dialog', { name: phone ? 'Descrição de Sono' : 'Sono', exact: true })).toBeVisible();
    await expectScreenPasses(p, `Detalhes de Sono por cima de Conjurar ${where}`);
    await p.getByRole('dialog', { name: phone ? 'Descrição de Sono' : 'Sono', exact: true }).getByRole('button', { name: 'Fechar' }).last().click();
    // A dialog on a desktop is named by its title, which changes with the step: ask the page.
    await sheet.getByRole('button', { name: 'Digitar o resultado' }).click();
    await p.getByLabel(/Role 5d8/).fill('20');
    await p.getByRole('button', { name: 'Confirmar 20' }).click();
    await expect(p.getByRole('heading', { name: 'Sono conjurado' })).toBeVisible();
    await expectScreenPasses(p, `Sono conjurado, o resultado do jogador ${where}`);
    await p.getByRole('button', { name: 'Voltar à sua vez' }).click();

    // The master's log is a row of "Mais do combate", folded.
    await openCombatPanel(m, 'Registro');
    await expect(m.locator('app-pool-card')).toBeVisible({ timeout: 20_000 });
    await expectScreenPasses(m, `O cartão do Sono no registro do mestre ${where}`);
  } finally {
    if (campaignId) {
      await endOpenSessionRPC(m, campaignId);
    }
    await master.close();
    await player.close();
  }
}

test('as magias na sessão passam no axe e nas conferências de layout no tema claro, no desktop', { tag: ['@a11y', '@MR-014'] }, async ({ browser }) => {
  test.setTimeout(420_000);
  await scanCombatDetailsScreens(browser, 'light', 1280);
});

test('as magias na sessão passam no axe e nas conferências de layout no tema escuro, no celular', { tag: ['@a11y', '@MR-014'] }, async ({ browser }) => {
  test.setTimeout(420_000);
  await scanCombatDetailsScreens(browser, 'dark', 390);
});

/**
 * "Cura pelas Mãos" and "Inspiração de Bardo" (PM-07c 9 and 12): the paladin's dialog (the touch, the cure, the answer), the
 * bard's gift (the list, the answer), and the question a held roll asks, "Usar a Inspiração de Bardo (d6)?". Aurora (the
 * paladin) is Jogador Teste and Orla (the bard) the other player; the master only passes the turns.
 */
async function scanLayOnHandsAndInspirationScreens(browser: Browser, colorScheme: 'light' | 'dark', width: number): Promise<void> {
  const viewport = { width, height: width <= 390 ? 700 : 900 };
  const master = await newSignedInContext(browser, 'Mestre Teste', { colorScheme, viewport });
  const player = await newSignedInContext(browser, 'Jogador Teste', { colorScheme, viewport });
  const m = await master.newPage();
  const p = await player.newPage();
  m.setDefaultTimeout(20_000);
  p.setDefaultTimeout(20_000);
  const where = `(${colorScheme}, ${width}px)`;
  let campaignId = '';
  let bard: Awaited<ReturnType<typeof secondPlayer>> | null = null;
  try {
    await m.goto('/');
    await p.goto('/');
    const table = await tableForCombat(m, p, `Acessibilidade mãos ${Date.now()}`, true, false, { build: aurora, sheet: auroraSheet });
    campaignId = table.campaignId;
    bard = await secondPlayer(browser, m, campaignId, orla, orlaSheet);
    await bard.page.setViewportSize(viewport);
    await bard.page.emulateMedia({ colorScheme });
    const b = bard.page;
    b.setDefaultTimeout(20_000);
    await beginPlacedCombatRPC(
      m,
      table,
      [table.captainId],
      { Orla: 20, Aurora: 15, 'Capitão Goblin': 5 },
      { Orla: [7, 9], Aurora: [8, 9], 'Capitão Goblin': [9, 9] },
    );
    await adjustVitalsRPC(m, campaignId, bard.characterId, { hitPointsCurrent: 3 });
    await openSessionPage(p, campaignId);
    await openSessionPage(b, campaignId);

    // Orla's turn: the gift, the list of who can be inspired, and the answer.
    await expect(b.getByRole('heading', { name: 'Sua vez, Orla' })).toBeVisible();
    await openActionTab(b, 'Bardo');
    await b.getByRole('region', { name: 'O que você pode fazer' }).getByRole('button', { name: /^Usar Inspiração de Bardo/ }).click();
    const gift = b.getByRole('dialog', { name: 'Inspiração de Bardo' });
    await expect(gift.locator('label', { hasText: 'Aurora' })).toBeVisible();
    await expectScreenPasses(b, `Inspiração de Bardo, quem inspirar ${where}`);
    await gift.locator('label', { hasText: 'Aurora' }).click();
    await gift.getByRole('button', { name: 'Inspirar Aurora' }).click();
    await expect(gift.getByText('Você inspirou Aurora.')).toBeVisible();
    await expectScreenPasses(b, `Inspiração de Bardo, dado entregue ${where}`);
    await gift.locator('button', { hasText: 'Fechar' }).click();
    await passTurnsToAndWait(m, campaignId, 'Aurora', p);

    // Aurora's turn: the die card, and the touch on Orla (hurt).
    await expect(p.getByRole('heading', { name: 'Sua vez, Aurora' })).toBeVisible();
    await expect(p.getByText('Inspiração de Bardo: d6').first()).toBeVisible();
    const groups = p.getByRole('region', { name: 'O que você pode fazer' });
    await expectScreenPasses(p, `Sua vez, com o dado de Inspiração de Bardo ${where}`);
    await openActionTab(p, 'Paladino');
    await groups.getByRole('button', { name: 'Usar Cura pelas Mãos' }).click();
    const hands = p.getByRole('dialog', { name: 'Cura pelas Mãos' });
    await expect(hands.locator('label', { hasText: 'Orla' })).toBeVisible();
    await expectScreenPasses(p, `Cura pelas Mãos, restaurar PV ${where}`);
    await hands.locator('label', { hasText: 'Neutralizar um veneno' }).click();
    await expect(hands.getByRole('button', { name: /^Neutralizar o veneno/ })).toBeVisible();
    await expectScreenPasses(p, `Cura pelas Mãos, neutralizar um veneno ${where}`);
    await hands.locator('label', { hasText: 'Restaurar PV' }).click();
    await hands.locator('label', { hasText: 'Orla' }).click();
    await hands.getByRole('button', { name: 'Mais um ponto' }).click();
    await expect(hands.getByRole('button', { name: 'Curar 6 PV em Orla' })).toBeVisible();
    await expectScreenPasses(p, `Cura pelas Mãos, mais pontos ${where}`);
    await hands.getByRole('button', { name: 'Curar 6 PV em Orla' }).click();
    await expect(hands.locator('.pill')).toContainText('Curou');
    await expectScreenPasses(p, `Cura pelas Mãos, curou ${where}`);
    await hands.locator('button', { hasText: 'Fechar' }).click();

    // The next round: the attack with the die in hand asks before the result.
    await passTurnsTo(m, campaignId, 'Orla');
    await passTurnsToAndWait(m, campaignId, 'Aurora', p);
    await expect(p.getByRole('heading', { name: 'Sua vez, Aurora' })).toBeVisible();
    await openActionTab(p, 'Ataques');
    await groups.getByRole('button', { name: /^Atacar com Espada/ }).click();
    const attack = p.getByRole('dialog', { name: /Atacar com Espada/ });
    await viaTargetList(p, attack);
    await attack.locator('label', { hasText: 'Capitão Goblin' }).click();
    await p.getByRole('button', { name: 'Digitar o resultado' }).click();
    await p.getByLabel(/Role 1d20/).fill('1');
    await p.getByRole('button', { name: 'Confirmar 1' }).click();
    await expect(p.getByRole('heading', { name: 'Usar a Inspiração de Bardo (d6)?' }).last()).toBeVisible();
    await expectScreenPasses(p, `Usar a Inspiração de Bardo, a pergunta ${where}`);
    await p.getByRole('button', { name: 'Digitar o resultado' }).last().click();
    await expectScreenPasses(p, `Usar a Inspiração de Bardo, digitar o dado ${where}`);
    await p.getByLabel(/Role 1d6/).last().fill('4');
    await p.getByRole('button', { name: 'Confirmar 4' }).last().click();
    await expect(p.getByRole('button', { name: 'Voltar à sua vez' }).last()).toBeVisible();
    await expectScreenPasses(p, `Atacar, resultado com o dado de Inspiração de Bardo ${where}`);
  } finally {
    if (campaignId) {
      await endOpenSessionRPC(m, campaignId);
    }
    await bard?.close();
    await master.close();
    await player.close();
  }
}

test('a Cura pelas Mãos e a Inspiração de Bardo passam no axe e nas conferências de layout no tema claro, no desktop', { tag: ['@a11y', '@MR-014', '@RN-02'] }, async ({ browser }) => {
  test.setTimeout(300_000);
  await scanLayOnHandsAndInspirationScreens(browser, 'light', 1280);
});

test('a Cura pelas Mãos e a Inspiração de Bardo passam no axe e nas conferências de layout no tema escuro, no desktop de 1024', { tag: ['@a11y', '@MR-014', '@RN-02'] }, async ({ browser }) => {
  test.setTimeout(300_000);
  await scanLayOnHandsAndInspirationScreens(browser, 'dark', 1024);
});

test('a Cura pelas Mãos e a Inspiração de Bardo passam no axe e nas conferências de layout no tema escuro, no celular', { tag: ['@a11y', '@MR-014', '@RN-02'] }, async ({ browser }) => {
  test.setTimeout(300_000);
  await scanLayOnHandsAndInspirationScreens(browser, 'dark', 390);
});

test('a Cura pelas Mãos e a Inspiração de Bardo passam no axe e nas conferências de layout no tema claro, no celular de 320', { tag: ['@a11y', '@MR-014', '@RN-02'] }, async ({ browser }) => {
  test.setTimeout(300_000);
  await scanLayOnHandsAndInspirationScreens(browser, 'light', 320);
});

/**
 * "Conjuração Flexível" and "Metamagia" (PM-07c 10 and 11): the sorcerer's dialog (creating a slot, converting one with the points
 * at the maximum, and the answer), the cast sheet with the Metamagic section (the options marked, the grey one with its reason),
 * and the sheet's "Recursos" and "Espaços de magia" with the slot that was created.
 */
async function scanFlexibleCastingScreens(browser: Browser, colorScheme: 'light' | 'dark', width: number): Promise<void> {
  const viewport = { width, height: width <= 390 ? 700 : 900 };
  const master = await newSignedInContext(browser, 'Mestre Teste', { colorScheme, viewport });
  const player = await newSignedInContext(browser, 'Jogador Teste', { colorScheme, viewport });
  const m = await master.newPage();
  const p = await player.newPage();
  m.setDefaultTimeout(20_000);
  p.setDefaultTimeout(20_000);
  const where = `(${colorScheme}, ${width}px)`;
  let campaignId = '';
  try {
    await m.goto('/');
    await p.goto('/');
    const table = await tableForCombat(m, p, `Acessibilidade feiticeiro ${Date.now()}`, true, false, { build: nael, sheet: naelSheet });
    campaignId = table.campaignId;
    await beginPlacedCombatRPC(m, table, [table.captainId], { Nael: 20, 'Capitão Goblin': 5 }, { Nael: [8, 9], 'Capitão Goblin': [9, 9] });
    await openSessionPage(p, campaignId);
    await expect(p.getByRole('heading', { name: 'Sua vez, Nael' })).toBeVisible();
    const groups = p.getByRole('region', { name: 'O que você pode fazer' });

    // The cast sheet with Metamagic: the options, one marked, and the grey one with its reason.
    await openActionTab(p, 'Magias');
    await groups.getByRole('button', { name: 'Conjurar Enfeitiçar Pessoa' }).click();
    const cast = p.getByRole('dialog', { name: 'Conjurar Enfeitiçar Pessoa' });
    await viaTargetList(p, cast);
    await cast.locator('label', { hasText: 'Capitão Goblin' }).click();
    await expect(cast.getByRole('heading', { name: /^Metamagia/ })).toBeVisible();
    await expect(cast.getByText('Pontos de Feitiçaria: 3 de 3')).toBeVisible();
    await expectScreenPasses(p, `Conjurar, a Metamagia ${where}`);
    await cast.locator('label', { hasText: 'Magia Cuidadosa' }).click();
    await expectScreenPasses(p, `Conjurar, a Magia Cuidadosa marcada ${where}`);
    await p.keyboard.press('Escape');
    await expect(p.getByRole('dialog')).toHaveCount(0);

    // Flexible Casting: nothing to convert at the maximum of points (the reason is written), then a slot is created.
    await openActionTab(p, 'Feiticeiro');
    await groups.getByRole('button', { name: 'Usar Conjuração Flexível: Criar Espaços de Magia' }).click();
    const flex = p.getByRole('dialog', { name: 'Conjuração Flexível' });
    await expect(flex).toContainText('Pontos de Feitiçaria: 3 de 3');
    await expectScreenPasses(p, `Conjuração Flexível, criar um espaço ${where}`);
    await flex.locator('label', { hasText: 'Espaço → pontos' }).click();
    await expectScreenPasses(p, `Conjuração Flexível, converter um espaço ${where}`);
    await flex.locator('label', { hasText: 'Pontos → espaço' }).click();
    await flex.getByRole('button', { name: /^Criar o espaço de/ }).click();
    await expect(flex.locator('.pill')).toBeVisible();
    await expectScreenPasses(p, `Conjuração Flexível, espaço criado ${where}`);
    await flex.locator('button', { hasText: 'Fechar' }).click();

    // The sheet's counters: Sorcery Points 1 of 3 and a created 1st-level slot.
    await open(p, `/campaigns/${campaignId}/characters/${table.characterId}`);
    await expect(p.getByRole('region', { name: 'Recursos' }).getByRole('listitem').filter({ hasText: 'Pontos de Feitiçaria' })).toContainText('1 de 3');
    await expect(p.getByRole('region', { name: 'Espaços de magia' })).toContainText('criado');
    await expectScreenPasses(p, `Ficha, os recursos e os espaços criados ${where}`);
  } finally {
    if (campaignId) {
      await endOpenSessionRPC(m, campaignId);
    }
    await master.close();
    await player.close();
  }
}

test('a Conjuração Flexível, a Metamagia e os contadores da ficha passam no axe e nas conferências de layout no tema claro, no desktop', { tag: ['@a11y', '@MR-014', '@RN-02'] }, async ({ browser }) => {
  test.setTimeout(300_000);
  await scanFlexibleCastingScreens(browser, 'light', 1280);
});

test('a Conjuração Flexível, a Metamagia e os contadores da ficha passam no axe e nas conferências de layout no tema escuro, no desktop de 1024', { tag: ['@a11y', '@MR-014', '@RN-02'] }, async ({ browser }) => {
  test.setTimeout(300_000);
  await scanFlexibleCastingScreens(browser, 'dark', 1024);
});

test('a Conjuração Flexível, a Metamagia e os contadores da ficha passam no axe e nas conferências de layout no tema escuro, no celular', { tag: ['@a11y', '@MR-014', '@RN-02'] }, async ({ browser }) => {
  test.setTimeout(300_000);
  await scanFlexibleCastingScreens(browser, 'dark', 390);
});

test('a Conjuração Flexível, a Metamagia e os contadores da ficha passam no axe e nas conferências de layout no tema claro, no celular de 320', { tag: ['@a11y', '@MR-014', '@RN-02'] }, async ({ browser }) => {
  test.setTimeout(300_000);
  await scanFlexibleCastingScreens(browser, 'light', 320);
});

// ---- casting outside a combat (MR-048, W7-C) ----

async function scanOutsideCastingScreens(browser: Browser, colorScheme: 'light' | 'dark', width: number): Promise<void> {
  const viewport = { width, height: width < 700 ? 800 : 900 };
  const contexts = await Promise.all(
    (['Mestre Teste', 'Jogador Teste'] as const).map((user) =>
      browser.newContext({ storageState: authStatePath(user), colorScheme, viewport }),
    ),
  );
  const [m, p] = await Promise.all(contexts.map((c) => c.newPage()));
  const where = `(${colorScheme}, ${width}px)`;
  let campaignId = '';
  let friend: Awaited<ReturnType<typeof secondPlayer>> | null = null;
  try {
    await Promise.all([m.goto('/'), p.goto('/')]);
    const table = await tableForCasting(m, p, `Acessibilidade conjuração ${Date.now()}`);
    campaignId = table.campaignId;
    friend = await secondPlayer(browser, m, campaignId, orla, orlaSheet);
    await openSessionPage(p, campaignId);
    await openSessionPage(m, campaignId, 'grupo');
    // The player's "Magias" are in "Ficha" (the rail's tab from 1024 px, the pinned nav's panel on a phone): it stays open for the whole scan.
    await openSheetTab(p);
    await expect(p.locator('app-casting-panel').getByText('Nada foi conjurado nesta sessão ainda.')).toBeVisible();
    await expectScreenPasses(p, `A sessão com as magias, vazia ${where}`);

    // The spell, the slot and the target of Armadura Arcana, then what it did.
    await p.getByRole('button', { name: 'Conjurar fora do combate', exact: true }).click();
    await expect(castSheet(p).getByText('Magia', { exact: true }).first()).toBeVisible();
    await expectScreenPasses(p, `Conjurar, a lista de magias ${where}`);
    await choiceCard(castSheet(p), 'Armadura Arcana').click();
    await expect(castSheet(p).locator('.frame__title')).toHaveText('Armadura Arcana');
    await pickSlotRadio(castSheet(p), '1º nível');
    // Without a map the sheet asks whether a target other than the caster is beyond reach (#1475): "Ao alcance" is the default.
    await pickTargetOf(castSheet(p), 'Orla');
    await expect(castSheet(p).getByRole('radiogroup', { name: 'Distância de Orla' })).toBeVisible();
    await expectScreenPasses(p, `Conjurar Armadura Arcana, a distância de um alvo sem mapa ${where}`);
    await castSheet(p).getByRole('radiogroup', { name: 'Distância de Orla' }).getByRole('radio', { name: 'A mais de 1,5 m' }).click();
    await expect(castSheet(p).getByRole('radio', { name: 'A mais de 1,5 m' })).toHaveAttribute('aria-checked', 'true');
    await expectScreenPasses(p, `Conjurar Armadura Arcana, o alvo a mais de 1,5 m ${where}`);
    await pickTargetOf(castSheet(p), 'Pensantus');
    await expectScreenPasses(p, `Conjurar Armadura Arcana, espaço e alvo ${where}`);
    await castSheet(p).getByRole('button', { name: 'Conjurar Armadura Arcana em Pensantus' }).click();
    await expect(castSheet(p).getByText(/CA \d+ \(13 \+ Destreza\)/)).toBeVisible();
    await expectScreenPasses(p, `Conjurar Armadura Arcana, o resultado ${where}`);
    await castSheet(p).getByRole('button', { name: 'Fechar' }).last().click();

    // The spell that lasts, and the danger confirmation of ending it.
    await expect(p.locator('app-casting-panel').getByText('dura 8 horas')).toBeVisible();
    await expectScreenPasses(p, `Magias ativas ${where}`);
    await p.locator('app-casting-panel').getByRole('button', { name: 'Encerrar' }).click();
    await expect(p.locator('app-cast-confirm-sheet').getByText('Encerrar Armadura Arcana de Pensantus?')).toBeVisible();
    await expectScreenPasses(p, `Encerrar a magia, a confirmação ${where}`);
    await p.locator('app-cast-confirm-sheet').getByRole('button', { name: 'Cancelar' }).click();

    // A cast that went past a rule (mw-06): the master casts for Pensantus on two targets, one more than the slot takes.
    const past = await callRPC(m, 'meurpg.play.v1.CastingService/CastSpellOutsideCombat', {
      campaignId,
      casterCharacterId: table.characterId,
      spellKey: 'spell:mage-armor',
      slot: { level: 1 },
      targetIds: [table.characterId, friend.characterId],
      confirmedRules: ['MASTER_RULE_TARGET_COUNT'],
      idempotencyKey: crypto.randomUUID(),
    });
    expect(past.ok(), await past.text()).toBeTruthy();
    await expect(p.locator('app-casting-panel').getByText('Só você e o mestre veem')).toBeVisible();
    await expectScreenPasses(p, `O que foi conjurado, o mestre seguiu mesmo assim, visto pelo dono ${where}`);
    await m.locator('app-casting-panel').getByRole('button', { name: /O que foi conjurado nesta sessão/ }).click();
    await expect(m.locator('app-casting-panel').getByText('Você e o dono de Pensantus veem')).toBeVisible();
    await expectScreenPasses(m, `O que foi conjurado, o mestre seguiu mesmo assim, visto pelo mestre ${where}`);

    // A ritual: the way, the time computed, and the cast waiting for the master.
    const ritual = await openCastOf(p, 'Alarme');
    await pickChoice(ritual, 'Como ritual');
    await expect(ritual.getByText('1 minuto + 10 = 11 minutos')).toBeVisible();
    await expectScreenPasses(p, `Conjurar Alarme como ritual ${where}`);
    await ritual.getByRole('button', { name: 'Começar o ritual' }).click();
    await expect(ritual.getByText(/Um ritual não gasta espaço de magia/)).toBeVisible();
    await expectScreenPasses(p, `Conjurando o ritual ${where}`);
    await ritual.getByRole('button', { name: 'Fechar' }).last().click();
    await expect(p.locator('app-casting-panel').getByText('Esperando o mestre concluir')).toBeVisible();
    await expectScreenPasses(p, `A conjuração esperando o mestre ${where}`);

    // The master's queue.
    await expect(m.locator('app-casting-panel').getByRole('button', { name: 'Concluir conjuração' })).toBeVisible();
    await expectScreenPasses(m, `A fila de conjurações do mestre ${where}`);
  } finally {
    if (campaignId) {
      await endOpenSessionRPC(m, campaignId);
    }
    await friend?.close();
    await Promise.all(contexts.map((c) => c.close()));
  }
}

test('as conjurações fora do combate passam no axe e nas conferências de layout no tema claro, no desktop', { tag: ['@a11y', '@MR-048'] }, async ({ browser }) => {
  test.setTimeout(300_000);
  await scanOutsideCastingScreens(browser, 'light', 1280);
});

test('as conjurações fora do combate passam no axe e nas conferências de layout no tema escuro, no celular', { tag: ['@a11y', '@MR-048'] }, async ({ browser }) => {
  test.setTimeout(300_000);
  await scanOutsideCastingScreens(browser, 'dark', 390);
});

test('as conjurações fora do combate passam no axe e nas conferências de layout no tema claro, no celular de 320', { tag: ['@a11y', '@MR-048'] }, async ({ browser }) => {
  test.setTimeout(300_000);
  await scanOutsideCastingScreens(browser, 'light', 320);
});

// ---- the spells of issue #971: the cast result and the effect card of each ----

interface SelfCast {
  name: string;
  slot: string;
  /** A spell that reaches only the caster has no target step. */
  target: boolean;
  /** The concentration this cast ends, which the sheet asks about first. */
  ends?: string;
}

/** Casts on the caster from the open "Ficha", scans what the sheet says the cast did and closes it. */
async function scanSelfCast(p: Page, caster: string, cast: SelfCast, where: string): Promise<void> {
  await p.getByRole('button', { name: 'Conjurar fora do combate', exact: true }).click();
  const sheet = castSheet(p);
  await expect(sheet.getByText('Magia', { exact: true }).first()).toBeVisible();
  // The accessible name starts with the spell's name: the line under it keeps "Invisibilidade" apart from "Invisibilidade Maior".
  await choiceCard(sheet, `${cast.name}(?! Maior)`).click();
  await expect(sheet.locator('.frame__title')).toHaveText(cast.name);
  await pickSlotRadio(sheet, cast.slot);
  if (cast.target) {
    await pickTargetOf(sheet, caster);
  }
  await sheet.getByRole('button', { name: new RegExp(`^Conjurar ${cast.name}`) }).click();
  if (cast.ends) {
    await p.locator('app-cast-confirm-sheet').getByRole('button', { name: `Encerrar ${cast.ends} e conjurar` }).click();
  }
  await expect(sheet.locator('.result')).toContainText(caster);
  await expectScreenPasses(p, `${cast.name}, o resultado ${where}`);
  await sheet.getByRole('button', { name: 'Fechar' }).last().click();
  await expect(sheet).toHaveCount(0);
}

/** Waits for the effect's card in "Seus efeitos" and scans the screen with it. */
async function scanEffectCard(p: Page, name: string, where: string): Promise<void> {
  const card = p.locator('app-effect-cards').getByRole('group', { name, exact: true });
  await expect(card).toBeVisible();
  await card.scrollIntoViewIfNeeded();
  await expectScreenPasses(p, `${name}, o efeito em "Seus efeitos" ${where}`);
}

/** The list scrolls inside the sheet: its title and its buttons stay on the screen, on a short phone too. */
async function expectSheetFramed(p: Page, sheet: Locator, width: number, button: string | RegExp): Promise<void> {
  const size = p.viewportSize()!;
  if (width < 768) {
    await p.setViewportSize({ width, height: 640 });
  }
  await sheet.locator('app-weapon-picker input:checked').focus();
  await expect(sheet.locator('.frame__title')).toBeInViewport({ ratio: 1 });
  await expect(sheet.getByRole('button', { name: button })).toBeInViewport({ ratio: 1 });
  await p.setViewportSize(size);
}

/** Arma Mágica outside a combat: "Qual arma?" once the bearer is chosen, the bonus line, and the result. */
async function scanWeaponCast(p: Page, bearer: string, where: string): Promise<void> {
  await p.getByRole('button', { name: 'Conjurar fora do combate', exact: true }).click();
  const sheet = castSheet(p);
  await choiceCard(sheet, 'Arma Mágica').click();
  await expect(sheet.locator('.frame__title')).toHaveText('Arma Mágica');
  await pickSlotRadio(sheet, '3º nível');
  await pickTargetOf(sheet, bearer);
  await expect(sheet.getByText('Qual arma?')).toBeVisible();
  await expect(sheet.locator('app-weapon-line')).toContainText('Escolha a arma.');
  await expectScreenPasses(p, `Arma Mágica, qual arma ${where}`);
  await pickChoice(sheet, 'Adaga');
  await expectSheetFramed(p, sheet, p.viewportSize()!.width, /^Conjurar Arma Mágica/);
  await expect(sheet.locator('app-weapon-line')).toContainText(`Adaga de ${bearer}: +1 no ataque e no dano`);
  await expectScreenPasses(p, `Arma Mágica, o bônus ${where}`);
  await sheet.getByRole('button', { name: /^Conjurar Arma Mágica/ }).click();
  await p.locator('app-cast-confirm-sheet').getByRole('button', { name: 'Encerrar Nublar e conjurar' }).click();
  await expect(sheet.locator('.result')).toContainText('Adaga: +1 no ataque e no dano');
  await expectScreenPasses(p, `Arma Mágica, o resultado ${where}`);
  await sheet.getByRole('button', { name: 'Fechar' }).last().click();
  await expect(sheet).toHaveCount(0);
}

const wizardSpells = [
  'spell:invisibility',
  'spell:greater-invisibility',
  'spell:blur',
  'spell:mirror-image',
  'spell:magic-weapon',
  'spell:protection-from-evil-and-good',
  'spell:spider-climb',
];

async function scanWizardEffects(m: Page, p: Page, campaignName: string, where: string, opened: (campaignId: string) => void): Promise<void> {
  const table = await tableForMaps(
    m,
    p,
    campaignName,
    false,
    { cantripKeys: ['spell:fire-bolt'], weaponKeys: ['equipment:dagger'], knownSpellKeys: wizardSpells, preparedSpellKeys: wizardSpells },
    { ...pensantus, level: 9 },
  );
  opened(table.campaignId);
  await startSessionRPC(m, table.campaignId);
  await openSessionPage(p, table.campaignId);
  await openSheetTab(p);
  const casts: SelfCast[] = [
    { name: 'Invisibilidade', slot: '2º nível', target: true },
    { name: 'Invisibilidade Maior', slot: '4º nível', target: true, ends: 'Invisibilidade' },
    { name: 'Nublar', slot: '2º nível', target: false, ends: 'Invisibilidade Maior' },
    // Reflexos needs no concentration: Nublar goes on beside it.
    { name: 'Reflexos', slot: '2º nível', target: false },
  ];
  for (const cast of casts) {
    await scanSelfCast(p, pensantus.name, cast, where);
    await scanEffectCard(p, cast.name, where);
  }
  await scanWeaponCast(p, pensantus.name, where);
  await scanEffectCard(p, 'Arma Mágica', where);
  await expect(p.locator('app-effect-cards').getByRole('group', { name: 'Arma Mágica', exact: true })).toContainText(
    `Vale para a arma de ${pensantus.name}. Se ela mudar de mãos, o mestre ajusta.`,
  );
  const after: SelfCast[] = [
    { name: 'Proteção contra o Bem e Mal', slot: '1º nível', target: true, ends: 'Arma Mágica' },
    { name: 'Patas de Aranha', slot: '3º nível', target: true, ends: 'Proteção contra o Bem e Mal' },
  ];
  for (const cast of after) {
    await scanSelfCast(p, pensantus.name, cast, where);
    await scanEffectCard(p, cast.name, where);
  }
}

async function scanDruidEffect(m: Page, p: Page, campaignName: string, where: string, opened: (campaignId: string) => void): Promise<void> {
  const table = await tableForMaps(
    m,
    p,
    campaignName,
    false,
    { ...salviaSheet, preparedSpellKeys: ['spell:barkskin'] },
    salvia,
  );
  opened(table.campaignId);
  await startSessionRPC(m, table.campaignId);
  await openSessionPage(p, table.campaignId);
  await openSheetTab(p);
  await scanSelfCast(p, salvia.name, { name: 'Pele de Árvore', slot: '2º nível', target: true }, where);
  await scanEffectCard(p, 'Pele de Árvore', where);
}

async function scanSpellEffectScreens(
  browser: Browser,
  colorScheme: 'light' | 'dark',
  width: number,
  scan: typeof scanWizardEffects,
): Promise<void> {
  const viewport = sizeOf(width);
  const contexts = await Promise.all(
    (['Mestre Teste', 'Jogador Teste'] as const).map((user) =>
      browser.newContext({ storageState: authStatePath(user), colorScheme, viewport }),
    ),
  );
  const [m, p] = await Promise.all(contexts.map((c) => c.newPage()));
  let campaignId = '';
  try {
    await Promise.all([m.goto('/'), p.goto('/')]);
    await scan(m, p, `Acessibilidade efeitos ${Date.now()}`, `(${colorScheme}, ${width}px)`, (id) => {
      campaignId = id;
    });
  } finally {
    if (campaignId) {
      await endOpenSessionRPC(m, campaignId);
    }
    await Promise.all(contexts.map((c) => c.close()));
  }
}

for (const [theme, colorScheme, width] of [
  ['claro, no desktop', 'light', 1280],
  ['escuro, no celular', 'dark', 390],
  ['claro, no celular', 'light', 390],
] as const) {
  test(`o resultado e o cartão das magias do mago passam no axe e nas conferências de layout no tema ${theme}`, { tag: ['@a11y', '@MR-048'] }, async ({ browser }) => {
    test.setTimeout(300_000);
    await scanSpellEffectScreens(browser, colorScheme, width, scanWizardEffects);
  });
  test(`o resultado e o cartão de Pele de Árvore passam no axe e nas conferências de layout no tema ${theme}`, { tag: ['@a11y', '@MR-048'] }, async ({ browser }) => {
    test.setTimeout(300_000);
    await scanSpellEffectScreens(browser, colorScheme, width, scanDruidEffect);
  });
}

/**
 * The caster's move of the Raio Lunar (RN-37) on the player's own turn: the row free, the sheet, the row spent; and the cast
 * of Espíritos Guardiões, whose step says in a note that the cast hits nobody.
 */
async function scanBeamMoveScreens(browser: Browser, colorScheme: 'light' | 'dark', width: number): Promise<void> {
  const where = `(${colorScheme}, ${width}px)`;
  const t = await beamCasterTable(browser, `Acessibilidade mover o raio ${Date.now()}`, { width, colorScheme });
  const { p } = t;
  try {
    const button = p.getByRole('button', { name: 'Mover o Raio Lunar' });
    await expect(beamRow(p)).toContainText('Até 18 m do ponto atual.');
    await expect(button).not.toHaveAttribute('aria-disabled', 'true');
    await expectScreenPasses(p, `A linha de mover o raio, livre ${where}`);

    await button.click();
    const sheet = p.getByRole('dialog', { name: 'Mover o Raio Lunar' });
    const map = sheet.getByRole('group', { name: /Mapa de batalha/ });
    await map.focus();
    await map.press('ArrowRight');
    await map.press('ArrowRight');
    await expect(sheet.getByRole('button', { name: 'Mover a zona' })).not.toHaveAttribute('aria-disabled', 'true');
    await expectScreenPasses(p, `Mover o raio, a folha do jogador com o quadrado escolhido ${where}`);
    await sheet.getByRole('button', { name: 'Mover a zona' }).click();
    await expect(sheet).toHaveCount(0);

    await expect(beamRow(p)).toContainText('Você já usou a sua ação neste turno.');
    await expectScreenPasses(p, `A linha de mover o raio, gasta ${where}`);
  } finally {
    await t.done();
  }
}

/** The master in "Agir por Folha" (RN-37): the same row, a square past the beam's 18 m, the one warning, and the row spent. */
async function scanBeamActForScreens(browser: Browser, colorScheme: 'light' | 'dark', width: number): Promise<void> {
  const where = `(${colorScheme}, ${width}px)`;
  const t = await beamCasterTable(browser, `Acessibilidade agir por Folha ${Date.now()}`, { width, colorScheme });
  const { m } = t;
  try {
    // The master's own move takes the beam where a square more than 18 m away is still on the map.
    const { id: zoneId } = await zoneOf(m, t.campaignId, 'spell:moonbeam', 'Folha');
    const moved = await combatRPC(m, 'MoveSpellZone', { campaignId: t.campaignId, encounterId: t.encounterId, zoneId, origin: { col: 16, row: 3 } });
    await waitForEncounterRevision(m, moved);
    await m.getByRole('button', { name: 'Agir por Folha' }).click();
    await expect(beamRow(m)).toContainText('Até 18 m do ponto atual.');
    await expectScreenPasses(m, `Agir por Folha, a linha de mover o raio ${where}`);

    await m.getByRole('button', { name: 'Mover o Raio Lunar' }).click();
    const sheet = m.getByRole('dialog', { name: 'Mover o Raio Lunar' });
    await expect(sheet).toContainText('Gasta a ação de Folha.');
    const map = sheet.getByRole('group', { name: /Mapa de batalha/ });
    await map.focus();
    for (let column = 16; column >= 3; column--) {
      await map.press('ArrowLeft');
      await expect(sheet).toContainText(`Coluna ${column}, linha 4`);
    }
    await expect(sheet).toContainText('21 m · 14 quadrados');
    await expectScreenPasses(m, `Agir por Folha, um quadrado além do alcance ${where}`);
    await sheet.getByRole('button', { name: 'Mover a zona' }).click();
    const anyway = m.getByRole('button', { name: 'Fazer mesmo assim' });
    await expect(anyway).toBeVisible();
    await expectScreenPasses(m, `Agir por Folha, o aviso do alcance ${where}`);
    await anyway.click();
    await expect(sheet).toHaveCount(0);
    await expect(beamRow(m)).toContainText('Você já usou a sua ação neste turno.');
    expect((await zoneOf(m, t.campaignId, 'spell:moonbeam', 'Folha')).origin?.col).toBe(2);
  } finally {
    await t.done();
  }
}

async function scanGuardiansNote(browser: Browser, colorScheme: 'light' | 'dark', width: number): Promise<void> {
  const where = `(${colorScheme}, ${width}px)`;
  const t = await moreZonesTable(browser, `Acessibilidade guardiões ${Date.now()}`, [{ label: 'Druida', at: [18, 1], face: 20 }], {
    width,
    colorScheme,
    player: { build: { ...brisa, level: 5 }, sheet: { preparedSpellKeys: ['spell:spirit-guardians'] } },
  });
  try {
    await openSessionPage(t.p, t.campaignId);
    await passTurnsToAndWait(t.m, t.campaignId, 'Brisa', t.p);
    await openActionTab(t.p, 'Magias');
    await t.p.getByRole('button', { name: 'Conjurar Espíritos Guardiões' }).click();
    const sheet = t.p.getByRole('dialog', { name: 'Conjurar Espíritos Guardiões' });
    await expect(sheet.getByRole('note').filter({ hasText: 'A conjuração não atinge ninguém.' })).toBeVisible();
    await expectScreenPasses(t.p, `Espíritos Guardiões, a nota de que a conjuração não atinge ninguém ${where}`);
  } finally {
    await t.done();
  }
}

for (const [scheme, theme] of [['light', 'claro'], ['dark', 'escuro']] as const) {
  test(`a linha de mover o Raio Lunar, a sua folha e a nota dos Espíritos Guardiões passam no axe e nas conferências de layout no tema ${theme}`, { tag: ['@a11y', '@RN-37'] }, async ({ browser }) => {
    test.setTimeout(500_000);
    await scanBeamMoveScreens(browser, scheme, 390);
    await scanGuardiansNote(browser, scheme, 390);
  });

  test(`o mestre que age por quem conjurou move o Raio Lunar além do alcance com um aviso só, no tema ${theme}`, { tag: ['@a11y', '@RN-37'] }, async ({ browser }) => {
    test.setTimeout(300_000);
    await scanBeamActForScreens(browser, scheme, 1280);
  });
}

/**
 * An area without a map (RN-37): the card of the master and of a player, and the master's edit of who is inside, as it opens
 * and with one who comes in and one who goes out.
 */
async function scanZoneListScreens(browser: Browser, colorScheme: 'light' | 'dark', width: number): Promise<void> {
  const where = `(${colorScheme}, ${width}px)`;
  const t = await zoneListTable(browser, `Acessibilidade área sem mapa ${Date.now()}`, { width, colorScheme });
  const { m, p } = t;
  try {
    const card = zoneCard(m, 'Raio Lunar · Druida');
    await expect(card).toContainText('Aqui: Batedor, Vigia');
    await expectScreenPasses(m, `A área sem mapa, o cartão do mestre ${where}`);
    await expect(zoneCard(p, 'Raio Lunar · Druida')).toContainText('Aqui: Batedor, Vigia');
    await expectScreenPasses(p, `A área sem mapa, o cartão do jogador ${where}`);

    await card.getByRole('button', { name: 'Quem está na área' }).click();
    const edit = card.getByRole('group', { name: 'Quem está na área do Raio Lunar?' });
    await expect(edit.getByRole('checkbox').first()).toBeFocused();
    await expect(edit.getByRole('status')).toContainText('Nada mudou.');
    await expectScreenPasses(m, `Quem está na área, sem mudança ${where}`);
    await edit.getByRole('checkbox', { name: 'Batedor' }).press('Space');
    await edit.getByRole('checkbox', { name: 'Espreita' }).press('Space');
    await expect(edit.getByRole('status')).toContainText('Espreita entra: faz o teste agora. Batedor sai.');
    await expect(edit.getByRole('button', { name: 'Salvar' })).toBeEnabled();
    await expectScreenPasses(m, `Quem está na área, um que entra e um que sai ${where}`);
  } finally {
    await t.done();
  }
}

/** The caster's move of an area without a map (RN-37): the turn's row, and the sheet with who is inside marked and with nobody. */
async function scanBeamListScreens(browser: Browser, colorScheme: 'light' | 'dark', width: number): Promise<void> {
  const where = `(${colorScheme}, ${width}px)`;
  const t = await beamListTable(browser, `Acessibilidade mover sem mapa ${Date.now()}`, { width, colorScheme });
  const { p } = t;
  try {
    await expect(beamRow(p)).toBeVisible();
    await expectScreenPasses(p, `A linha de mover o raio sem mapa ${where}`);
    await p.getByRole('button', { name: 'Mover o Raio Lunar' }).click();
    const sheet = p.getByRole('dialog', { name: 'Mover o Raio Lunar' });
    await expect(sheet.getByRole('status')).toContainText('1 criatura na nova área.');
    await expectScreenPasses(p, `Mover o raio sem mapa, quem está na área marcado ${where}`);
    await sheet.getByRole('checkbox', { name: /Batedor/ }).press('Space');
    await expect(sheet.getByRole('status')).toContainText('Ninguém na nova área.');
    await expectScreenPasses(p, `Mover o raio sem mapa, ninguém marcado ${where}`);
  } finally {
    await t.done();
  }
}

for (const [scheme, width] of [['light', 1280], ['dark', 1280], ['light', 390], ['dark', 390]] as const) {
  test(`a área sem mapa, a edição de quem está nela e a folha de quem a move passam no axe e nas conferências de layout no tema ${scheme === 'light' ? 'claro' : 'escuro'}, em ${width}px`, { tag: ['@a11y', '@RN-37'] }, async ({ browser }) => {
    test.setTimeout(180_000);
    await scanZoneListScreens(browser, scheme, width);
    await scanBeamListScreens(browser, scheme, width);
  });
}

/**
 * Flaming Sphere (RN-37): the sphere and the squares near it on the map, with its card; the cast that refuses a held square,
 * the free square and the list of who is near; the move that rams a creature; and the same move without a map.
 */
async function scanSphereCast(browser: Browser, colorScheme: 'light' | 'dark', width: number): Promise<void> {
  const where = `(${colorScheme}, ${width}px)`;
  const t = await sphereTable(browser, `Acessibilidade conjurar esfera ${Date.now()}`, { width, colorScheme, cast: false });
  const { p } = t;
  try {
    await openSessionPage(p, t.campaignId);
    await openActionTab(p, 'Magias');
    await p.getByRole('button', { name: 'Conjurar Esfera Flamejante' }).click();
    const sheet = p.getByRole('dialog', { name: 'Conjurar Esfera Flamejante' });
    const map = sheet.getByRole('application', { name: /^Mapa: escolha/ });
    await tapWallSquare(map, 13, 4);
    await expect(sheet.getByRole('alert')).toContainText('Batedor está nesse espaço.');
    await expectScreenPasses(p, `Conjurar a esfera, um espaço ocupado ${where}`);
    await tapWallSquare(map, 12, 3);
    await expect(sheet.getByRole('button', { name: 'Confirmar local' })).toBeEnabled();
    await expectScreenPasses(p, `Conjurar a esfera, um espaço livre ${where}`);
    await sheet.getByRole('button', { name: 'Confirmar local' }).click();
    await expect(sheet.getByText('a 1,5 m da esfera')).toHaveCount(1);
    await expectScreenPasses(p, `Conjurar a esfera, quem está perto dela ${where}`);
  } finally {
    await t.done();
  }
}

async function scanSphereMove(browser: Browser, colorScheme: 'light' | 'dark', width: number): Promise<void> {
  const where = `(${colorScheme}, ${width}px)`;
  const t = await sphereTable(browser, `Acessibilidade mover esfera ${Date.now()}`, { width, colorScheme });
  const { m, p } = t;
  try {
    await openSessionPage(m, t.campaignId);
    await openSessionPage(p, t.campaignId);
    await expect(zoneCard(m, 'Esfera Flamejante · Folha')).toContainText('Perto: Batedor');
    await expectScreenPasses(m, `A esfera no mapa e o cartão, o mestre ${where}`);
    await expect(beamRow(p)).toBeVisible();
    await expectScreenPasses(p, `A esfera no mapa e a linha de mover, quem conjurou ${where}`);
    await p.getByRole('button', { name: 'Mover a Esfera Flamejante' }).click();
    const sheet = p.getByRole('dialog', { name: 'Mover a Esfera Flamejante' });
    const map = sheet.getByRole('group', { name: /Mapa de batalha/ });
    await map.focus();
    await map.press('ArrowRight');
    await expect(sheet.getByRole('status').filter({ hasText: '1,5 m · 1 quadrado' })).toBeVisible();
    await expectScreenPasses(p, `Mover a esfera, um espaço livre ${where}`);
    for (const text of ['3 m · 2 quadrados', '4,5 m · 3 quadrados', 'A esfera bate em Vigia e para ao lado.']) {
      await map.press('ArrowRight');
      await expect(sheet.getByRole('status').filter({ hasText: text })).toBeVisible();
    }
    await expectScreenPasses(p, `Mover a esfera, ela bate em alguém ${where}`);
  } finally {
    await t.done();
  }
}

async function scanSphereList(browser: Browser, colorScheme: 'light' | 'dark', width: number): Promise<void> {
  const where = `(${colorScheme}, ${width}px)`;
  const t = await beamListTable(browser, `Acessibilidade esfera sem mapa ${Date.now()}`, { width, colorScheme, sphere: true });
  const { p } = t;
  try {
    await p.getByRole('button', { name: 'Mover a Esfera Flamejante' }).click();
    const sheet = p.getByRole('dialog', { name: 'Mover a Esfera Flamejante' });
    await expect(sheet.getByRole('radio', { name: /^Em ninguém/ })).toBeChecked();
    await expectScreenPasses(p, `Mover a esfera sem mapa, em ninguém ${where}`);
    await sheet.getByRole('radio', { name: /Vigia/ }).press('Space');
    await expect(sheet.getByRole('button', { name: 'Mover e bater' })).toBeEnabled();
    await expectScreenPasses(p, `Mover a esfera sem mapa, ela bate em alguém ${where}`);
  } finally {
    await t.done();
  }
}

for (const [scheme, width] of [['light', 1280], ['dark', 1280], ['light', 390], ['dark', 390]] as const) {
  test(`a Esfera Flamejante, no mapa, conjurada, movida e sem mapa, passa no axe e nas conferências de layout no tema ${scheme === 'light' ? 'claro' : 'escuro'}, em ${width}px`, { tag: ['@a11y', '@RN-37'] }, async ({ browser }) => {
    test.setTimeout(240_000);
    await scanSphereCast(browser, scheme, width);
    await scanSphereMove(browser, scheme, width);
    await scanSphereList(browser, scheme, width);
  });
}

/**
 * The spell zones (RN-37): the combat screen with a zone on the map and "Zonas ativas" for the master and for a player
 * (a zone of another caster with its details hidden), the question that ends a zone, the move picker and the saving throw
 * a zone asks of the player's character. Each scan waits for the state it judges: the label on the map, the heading's count
 * and the dialog, so axe never reads the screen before the zone arrived.
 */
async function scanZoneScreens(browser: Browser, colorScheme: 'light' | 'dark', width: number): Promise<void> {
  const where = `(${colorScheme}, ${width}px)`;
  const t = await zoneTable(browser, `Acessibilidade zonas ${Date.now()}`, width, colorScheme);
  const { m, p, campaignId } = t;
  try {
    await openSessionPage(m, campaignId);
    await openSessionPage(p, campaignId);

    const masterTitle = zonesPanel(m).getByRole('heading', { level: 2 });
    await expect(masterTitle).toHaveText('Zonas ativas (3)');
    await expectOnMap(m, 'Teia · Pensantus');
    await expect(zoneCard(m, 'Raio Lunar · Sombra')).toContainText('Só você vê');
    await expectScreenPasses(m, `Zonas no mapa e a lista, o mestre ${where}`);

    // The player: Teia is the last cast, so the list is whole once it shows; the details of another caster's zone are not there.
    await expect(zonesPanel(p).getByRole('heading', { level: 2 })).toHaveText('Zonas ativas (2)');
    await expect(zoneCard(p, 'Teia · Pensantus')).toBeVisible();
    await expect(zoneCard(p, 'Raio Lunar · Druida')).not.toContainText('Constituição');
    await expectScreenPasses(p, `Zonas no mapa e a lista, o jogador com detalhes ocultos ${where}`);

    // The "Mais ações" menu of a zone that moves, open: "Mover" and "Encerrar zona".
    const menu = await openZoneMenu(m, 'Raio Lunar · Druida');
    await expect(menu.getByRole('menuitem', { name: 'Mover', exact: true })).toBeVisible();
    await expect(menu.getByRole('menuitem', { name: 'Encerrar zona', exact: true })).toBeVisible();
    await expectScreenPasses(m, `Mais ações da zona, o menu aberto ${where}`);
    await m.keyboard.press('Escape');
    await expect(menu).toHaveCount(0);

    // The end: the question in place, under the zone's card.
    const web = zoneCard(m, 'Teia · Pensantus');
    await zoneAction(m, 'Teia · Pensantus', 'Encerrar zona');
    const ask = web.getByRole('group', { name: 'Encerrar a zona?' });
    await expect(ask).toBeVisible();
    await expectScreenPasses(m, `Encerrar a zona, a pergunta no lugar ${where}`);
    await ask.getByRole('button', { name: 'Não' }).click();
    await expect(ask).toHaveCount(0);

    // The move sheet: the map picker with a square picked and its preview.
    await zoneAction(m, 'Raio Lunar · Druida', 'Mover');
    const sheet = m.getByRole('dialog', { name: 'Mover o Raio Lunar' });
    await expect(sheet).toBeVisible();
    const map = sheet.getByRole('group', { name: /Mapa de batalha/ });
    await expect(map).toBeVisible();
    await expectScreenPasses(m, `Mover a zona, o mapa antes de escolher ${where}`);
    await map.focus();
    await map.press('ArrowRight');
    await map.press('ArrowRight');
    await expect(sheet.getByRole('button', { name: 'Mover a zona' })).not.toHaveAttribute('aria-disabled', 'true');
    await expectScreenPasses(m, `Mover a zona, o quadrado escolhido ${where}`);
    await sheet.getByRole('button', { name: 'Cancelar' }).click();
    await expect(sheet).toHaveCount(0);

    // The player's saving throw, for stepping into the zone: no DC.
    await enterZoneRPC(t, await zoneOf(m, campaignId, 'spell:moonbeam', 'Druida'));
    const save = p.getByRole('dialog', { name: 'Raio Lunar de Druida' });
    await expect(save).toBeVisible();
    await expect(save).toContainText('Você entrou na zona.');
    await expectScreenPasses(p, `O teste de resistência de uma zona, o jogador ${where}`);
  } finally {
    await t.done();
  }
}

test('as zonas de magia passam no axe e nas conferências de layout no tema claro, no desktop', { tag: ['@a11y', '@RN-37'] }, async ({ browser }) => {
  test.setTimeout(400_000);
  await scanZoneScreens(browser, 'light', 1280);
});

test('as zonas de magia passam no axe e nas conferências de layout no tema escuro, no desktop', { tag: ['@a11y', '@RN-37'] }, async ({ browser }) => {
  test.setTimeout(400_000);
  await scanZoneScreens(browser, 'dark', 1280);
});

test('as zonas de magia passam no axe e nas conferências de layout no tema claro, no celular', { tag: ['@a11y', '@RN-37'] }, async ({ browser }) => {
  test.setTimeout(400_000);
  await scanZoneScreens(browser, 'light', 390);
});

test('as zonas de magia passam no axe e nas conferências de layout no tema escuro, no celular', { tag: ['@a11y', '@RN-37'] }, async ({ browser }) => {
  test.setTimeout(400_000);
  await scanZoneScreens(browser, 'dark', 390);
});

/**
 * The eight spells that keep an area, past the three the scan above holds (RN-37): Fog Cloud, Darkness, Silence and Spike
 * Growth on a fog map (the master's list with the call each spell leaves to the table, the player's list with none, the legend
 * of the map), and the saving throw a player's character is asked for Grease and for Entangle. Each scan waits for the count
 * of the list and the dialog it judges.
 */
async function scanMoreZoneScreens(browser: Browser, colorScheme: 'light' | 'dark', width: number): Promise<void> {
  const where = `(${colorScheme}, ${width}px)`;
  const t = await moreZonesTable(
    browser,
    `Acessibilidade mais zonas ${Date.now()}`,
    [
      { label: 'Druida', at: [3, 2], face: 20 },
      { label: 'Mago', at: [3, 12], face: 19 },
      { label: 'Bardo', at: [1, 6], face: 18 },
      { label: 'Ervas', at: [8, 5], face: 17 },
      { label: 'Graxa', at: [16, 12], face: 16 }, // within Grease's 18 m of Pensantus
      { label: 'Raiz', at: [10, 1], face: 15 },
    ],
    { width, colorScheme, fog: true },
  );
  const { m, p, campaignId } = t;
  try {
    const me = (await getEncounterRPC(m, campaignId)).combatants.find((c) => c.label === 'Pensantus')!;
    const casts: [string, string, { col: number; row: number }, number][] = [
      ['Druida', 'spell:fog-cloud', { col: 12, row: 3 }, 1],
      ['Mago', 'spell:darkness', { col: 12, row: 10 }, 2],
      ['Bardo', 'spell:silence', { col: 3, row: 7 }, 2],
      ['Ervas', 'spike-growth', { col: 16, row: 7 }, 2],
    ];
    for (const [who, spell, origin, slot] of casts) {
      await passTurnsTo(m, campaignId, who);
      await castZoneRPC(m, t, t.id(who), spell.startsWith('spell:') ? spell : `spell:${spell}`, origin, slot);
    }
    await openSessionPage(m, campaignId);
    await openSessionPage(p, campaignId);

    await expect(zonesPanel(m).getByRole('heading', { level: 2 })).toHaveText('Zonas ativas (4)');
    await expect(zoneCard(m, 'Escuridão · Mago')).toContainText('Você decide');
    await expectScreenPasses(m, `Mais zonas no mapa e a lista, o mestre ${where}`);
    await expect(zonesPanel(p).getByRole('heading', { level: 2 })).toHaveText('Zonas ativas (4)');
    await expectOnMap(p, 'Escuridão · Mago');
    await expect(zonesPanel(p)).not.toContainText('Você decide');
    await expectScreenPasses(p, `Mais zonas no mapa e a lista, o jogador ${where}`);

    // The saving throw for what the player's character stood in at the cast: a slippery floor, then the roots.
    for (const [who, spell, title, ability] of [
      ['Graxa', 'spell:grease', 'Área Escorregadia de Graxa', 'Destreza'],
      ['Raiz', 'spell:entangle', 'Constrição', 'Força'],
    ] as const) {
      await passTurnsToAndWait(m, campaignId, who, p);
      await castZoneRPC(m, t, t.id(who), spell, { col: me.col ?? 0, row: me.row ?? 0 }, 1);
      const save = p.getByRole('dialog', { name: new RegExp(`^${title}`) });
      await expect(save).toContainText(`Teste de resistência de ${ability}.`);
      await expectScreenPasses(p, `O teste de resistência de ${title}, o jogador ${where}`);
      await save.getByRole('button', { name: 'Digitar o resultado' }).click();
      await save.getByLabel(/Resultado do d20/).fill('20');
      await save.getByRole('button', { name: 'Confirmar 20' }).click();
      await expect(save).toContainText('Passou');
      await save.getByRole('button', { name: 'Fechar', exact: true }).last().click();
      await expect(save).toHaveCount(0);
    }
  } finally {
    await t.done();
  }
}

test('mais zonas de magia passam no axe e nas conferências de layout no tema claro, no desktop', { tag: ['@a11y', '@RN-37'] }, async ({ browser }) => {
  test.setTimeout(500_000);
  await scanMoreZoneScreens(browser, 'light', 1280);
});

test('mais zonas de magia passam no axe e nas conferências de layout no tema escuro, no desktop', { tag: ['@a11y', '@RN-37'] }, async ({ browser }) => {
  test.setTimeout(500_000);
  await scanMoreZoneScreens(browser, 'dark', 1280);
});

test('mais zonas de magia passam no axe e nas conferências de layout no tema claro, no celular', { tag: ['@a11y', '@RN-37'] }, async ({ browser }) => {
  test.setTimeout(500_000);
  await scanMoreZoneScreens(browser, 'light', 390);
});

test('mais zonas de magia passam no axe e nas conferências de layout no tema escuro, no celular', { tag: ['@a11y', '@RN-37'] }, async ({ browser }) => {
  test.setTimeout(500_000);
  await scanMoreZoneScreens(browser, 'dark', 390);
});

/**
 * Wall of Fire's cast sheet (RN-37, #640), the step "Onde fica": a line before anything is placed, a line placed with its
 * side not picked and then picked, a ring the same way, and the step that follows. Each scan waits for the state it judges: the
 * server's preview ("Calculando onde a muralha fica…" gone) and the words of the missing side.
 */
async function scanWallSheetScreens(browser: Browser, colorScheme: 'light' | 'dark', width: number): Promise<void> {
  const where = `(${colorScheme}, ${width}px)`;
  const t = await wallTable(browser, `Acessibilidade muralha ${Date.now()}`, { width, colorScheme });
  const { p } = t;
  try {
    await openSessionPage(p, t.campaignId);
    const { sheet, map } = await openWallSheet(p);
    await expect(sheet.getByText('Toque no mapa para marcar onde a muralha fica.')).toBeVisible();
    await expectScreenPasses(p, `Onde fica, a linha, nada colocado ${where}`);

    // A line from (11, 3) to the south: the side is not picked, and "Próximo" says why it waits.
    await tapWallSquare(map, 11, 3);
    await sheet.getByRole('button', { name: 'Para o sul' }).click();
    await expectWallCalculated(sheet);
    await expect(sheet.getByText('Escolha o lado que queima.')).toBeVisible();
    await expect(nextStep(sheet)).toHaveAttribute('aria-disabled', 'true');
    await expectScreenPasses(p, `Onde fica, a linha, sem lado ${where}`);
    await pickRadio(sheet, 'À direita');
    await expect(nextStep(sheet)).not.toHaveAttribute('aria-disabled', 'true');
    await expectScreenPasses(p, `Onde fica, a linha com o lado ${where}`);

    // The ring: the centre at (11, 5), a diameter, "Dentro" or "Fora".
    await pickRadio(sheet, 'Anel');
    await expect(sheet.getByRole('group', { name: 'Diâmetro' })).toBeVisible();
    await tapWallSquare(map, 11, 5);
    await expectWallCalculated(sheet);
    await expect(sheet.getByRole('radio', { name: 'Dentro' })).not.toBeChecked();
    await expect(nextStep(sheet)).toHaveAttribute('aria-disabled', 'true');
    await expectScreenPasses(p, `Onde fica, o anel, sem lado ${where}`);
    await pickRadio(sheet, 'Dentro');
    await expect(nextStep(sheet)).not.toHaveAttribute('aria-disabled', 'true');
    await expectScreenPasses(p, `Onde fica, o anel com o lado ${where}`);

    // "Próximo": the list step, nobody in the area.
    await nextStep(sheet).click();
    await expect(sheet.getByRole('heading', { name: 'Quem está nela' })).toBeVisible();
    await expect(sheet.getByText('Ninguém que você vê está na área.')).toBeVisible();
    await expectScreenPasses(p, `Onde fica, quem está nela ${where}`);
  } finally {
    await t.done();
  }
}

test('a muralha de fogo na folha de conjurar passa no axe e nas conferências de layout no tema claro, no desktop', { tag: ['@a11y', '@RN-37'] }, async ({ browser }) => {
  test.setTimeout(400_000);
  await scanWallSheetScreens(browser, 'light', 1280);
});

test('a muralha de fogo na folha de conjurar passa no axe e nas conferências de layout no tema escuro, no desktop', { tag: ['@a11y', '@RN-37'] }, async ({ browser }) => {
  test.setTimeout(400_000);
  await scanWallSheetScreens(browser, 'dark', 1280);
});

test('a muralha de fogo na folha de conjurar passa no axe e nas conferências de layout no tema claro, no celular', { tag: ['@a11y', '@RN-37'] }, async ({ browser }) => {
  test.setTimeout(400_000);
  await scanWallSheetScreens(browser, 'light', 390);
});

test('a muralha de fogo na folha de conjurar passa no axe e nas conferências de layout no tema escuro, no celular', { tag: ['@a11y', '@RN-37'] }, async ({ browser }) => {
  test.setTimeout(400_000);
  await scanWallSheetScreens(browser, 'dark', 390);
});

/**
 * The master's map tab on a phone with the layers of a fog map: a Fog Cloud and a Wall of Fire with its burning side, each a
 * corner letter on the map and a name in the legend (RN-37, #640). The scan waits for the two badges and the burning layer.
 */
async function scanWallMapScreens(browser: Browser, colorScheme: 'light' | 'dark', width: number): Promise<void> {
  const where = `(${colorScheme}, ${width}px)`;
  const t = await moreZonesTable(
    browser,
    `Acessibilidade mapa muralha ${Date.now()}`,
    [
      { label: 'Druida', at: [3, 2], face: 20 },
      { label: 'Mago', at: [8, 5], face: 19, wizard: [WALL_SPELL] },
    ],
    { width, colorScheme, fog: true },
  );
  const { m, campaignId } = t;
  try {
    await passTurnsTo(m, campaignId, 'Druida');
    await castZoneRPC(m, t, t.id('Druida'), 'spell:fog-cloud', { col: 16, row: 10 }, 1);
    await passTurnsTo(m, campaignId, 'Mago');
    await castZoneRPC(m, t, t.id('Mago'), WALL_SPELL, { col: 11, row: 3 }, 4, { direction: { dx: 0, dy: 1 }, side: 'WALL_SIDE_LEFT', lengthFt: 30 });
    await openSessionPage(m, campaignId);
    await m.getByRole('tab', { name: /^Mapa/ }).click();
    const panel = m.getByRole('tabpanel', { name: /^Mapa/ });
    await expect(panel.getByRole('group', { name: /^Mapa/ })).toBeVisible();
    await expect(zoneBadges(m)).toHaveCount(2);
    await expect(zoneLayer(m).locator('.zl__burn')).toHaveCount(1);
    // The map names nothing: the legend beside it ties each letter to a name.
    await expect(panel.locator('li.legend__zone').filter({ hasText: 'Muralha de Fogo' })).toBeVisible();
    await expect(panel.locator('li.legend__zone').filter({ hasText: 'Névoa Obscurecente' })).toBeVisible();
    await expectScreenPasses(m, `Mapa com a névoa e a muralha de fogo, o mestre ${where}`);
  } finally {
    await t.done();
  }
}

test('o mapa com a névoa e a muralha de fogo passa no axe e nas conferências de layout no tema claro, no celular', { tag: ['@a11y', '@RN-37'] }, async ({ browser }) => {
  test.setTimeout(400_000);
  await scanWallMapScreens(browser, 'light', 390);
});

test('o mapa com a névoa e a muralha de fogo passa no axe e nas conferências de layout no tema escuro, no celular', { tag: ['@a11y', '@RN-37'] }, async ({ browser }) => {
  test.setTimeout(400_000);
  await scanWallMapScreens(browser, 'dark', 390);
});

/** The target step of a cast by how many creatures the spell takes: one, two, six and ten, and Chain Lightning at a 7th-level slot (one more than at its own).
 * A spell with no creature.
 * A spell attack with no enemy in reach, then with one (Shocking Grasp, and Produce Flame at 30 ft). */
async function scanSpellTargetScreens(browser: Browser, colorScheme: 'light' | 'dark', width: number): Promise<void> {
  const viewport = { width, height: 900 };
  const master = await browser.newContext({ storageState: authStatePath('Mestre Teste'), colorScheme, viewport, ...featShotScale });
  const player = await browser.newContext({ storageState: authStatePath('Jogador Teste'), colorScheme, viewport });
  const m = await master.newPage();
  const p = await player.newPage();
  const where = `(${colorScheme}, ${width}px)`;
  let campaignId = '';
  const look = async (tab: 'Ataques' | 'Magias', button: string, what: string, beforeScan?: (sheet: Locator) => Promise<void>) => {
    await openActionTab(p, tab);
    await p.getByRole('button', { name: button }).click();
    const sheet = p.getByRole('dialog', { name: button });
    await viaTargetList(p, sheet);
    await expect(sheet).toBeVisible();
    await beforeScan?.(sheet);
    await expectScreenPasses(p, `${what} ${where}`);
    await sheet.getByRole('button', { name: 'Fechar' }).click();
    await expect(sheet).toHaveCount(0);
  };
  try {
    await m.goto('/');
    await p.goto('/');
    const wizard = {
      cantripKeys: ['spell:shocking-grasp', 'spell:acid-splash', 'spell:produce-flame'],
      knownSpellKeys: ['spell:disintegrate', 'spell:slow', 'spell:seeming', 'spell:wall-of-force', 'spell:chain-lightning'],
      preparedSpellKeys: ['spell:disintegrate', 'spell:slow', 'spell:seeming', 'spell:wall-of-force', 'spell:chain-lightning'],
    };
    const table = await tableForCombat(m, p, `Acessibilidade alvos ${Date.now()}`, true, true, { sheet: wizard, build: { ...pensantus, level: 17 } });
    campaignId = table.campaignId;
    // Pensantus far from every enemy, then next to Goblin 1.
    const begun = await beginAttackCombatRPC(m, table, { Pensantus: 20, 'Capitão Goblin': 15, 'Goblin 1': 5, 'Goblin 2': 4 }, { ...attackCombatSquares, Pensantus: [2, 2] });
    const pensantusId = begun.combatants.find((c) => c.label === 'Pensantus')!.id;
    await openSessionPage(m, campaignId);
    await openSessionPage(p, campaignId);

    await look('Ataques', 'Atacar com Toque Chocante', 'Toque Chocante, nenhum inimigo ao alcance');
    await look('Ataques', 'Atacar com Criar Chamas', 'Criar Chamas, nenhum inimigo ao alcance', async (sheet) => {
      await expect(sheet.locator('label.target', { hasText: 'Goblin 1' }).getByText(/Longe demais: alcance de\s+9\s+m/)).toBeVisible();
    });
    await combatRPC(m, 'MoveCombatant', { campaignId, encounterId: begun.id, combatantId: pensantusId, col: 8, row: 9 });
    await openSessionPage(p, campaignId); // reload, so the state is not the stale one
    await look('Ataques', 'Atacar com Toque Chocante', 'Toque Chocante, um inimigo ao alcance');
    await look('Ataques', 'Atacar com Criar Chamas', 'Criar Chamas, um inimigo ao alcance', async (sheet) => {
      const row = sheet.locator('label.target', { hasText: 'Goblin 1' });
      await expect(row).toBeVisible();
      await expect(row.getByText('Longe demais')).toHaveCount(0);
    });
    await look('Magias', 'Conjurar Desintegrar', 'Alvos, uma criatura');
    await look('Ataques', 'Conjurar Espirro Ácido', 'Alvos, até duas criaturas');
    await look('Magias', 'Conjurar Lentidão', 'Alvos, até seis criaturas');
    await look('Magias', 'Conjurar Similaridade', 'Alvos, até dez criaturas');
    await look('Magias', 'Conjurar Muralha de Energia', 'Magia sem criatura');
    await look('Magias', 'Conjurar Corrente de Relâmpagos', 'Alvos, Corrente de Relâmpagos no espaço de 7º nível', async (sheet) => {
      await sheet.locator('label', { hasText: /7º\s+nível/ }).click();
      await expect(sheet.getByRole('radio', { name: /7º\s+nível/ })).toBeChecked();
      await expect(sheet.getByText('Escolha até 5 alvos (só quem você vê)')).toBeVisible();
    });
  } finally {
    if (campaignId) {
      await endOpenSessionRPC(m, campaignId);
    }
    await master.close();
    await player.close();
  }
}

for (const [scheme, width] of [['light', 390], ['dark', 768], ['light', 1280], ['dark', 1280], ['dark', 390], ['light', 768]] as const) {
  test(`os alvos de uma conjuração por quantidade passam no axe e nas conferências de layout no tema ${scheme === 'light' ? 'claro' : 'escuro'}, em ${width}px`, { tag: ['@a11y', '@MR-013', '@RN-20'] }, async ({ browser }) => {
    test.setTimeout(300_000);
    await scanSpellTargetScreens(browser, scheme, width);
  });
}

/**
 * The combat log's Channel Divinity line for Preserve Life, as the cleric's player reads it: a heal whose hit points the reader
 * reads names the hit points after ("agora com N PV"), and one whose they do not names only the points given and asked.
 * Brisa (Cleric 3, Life Domain) and Goblin 1 (marked as an ally) are hurt below half their maximum and healed in one action.
 * E2E_SHOTS_DIR, when set, also saves the player's viewport as `channel-heal-<width>-<claro|escuro>.png`.
 */
async function scanChannelHeal(browser: Browser, colorScheme: 'light' | 'dark', width: number): Promise<void> {
  test.setTimeout(300_000);
  const shots = process.env.E2E_SHOTS_DIR;
  const viewport = { width, height: 900 };
  const master = await browser.newContext({ storageState: authStatePath('Mestre Teste'), colorScheme, viewport });
  const player = await browser.newContext({ storageState: authStatePath('Jogador Teste'), colorScheme, viewport });
  const m = await master.newPage();
  const p = await player.newPage();
  const where = `(${colorScheme}, ${width}px)`;
  let campaignId = '';
  try {
    await Promise.all([m.goto('/'), p.goto('/')]);
    const table = await tableForCombat(m, p, `Acessibilidade canalizar ${Date.now()}`, true, false, { build: brisa, sheet: brisaSheet });
    campaignId = table.campaignId;
    let enc = await beginAttackCombatRPC(m, table, { Brisa: 20, 'Capitão Goblin': 15, 'Goblin 1': 5, 'Goblin 2': 4 }, { Brisa: [5, 5], 'Goblin 1': [6, 5], 'Capitão Goblin': [12, 5], 'Goblin 2': [14, 10] });
    const idOf = (label: string) => enc.combatants.find((c) => c.label === label)!.id;
    enc = await combatRPC(m, 'SetCombatantSide', { campaignId, encounterId: enc.id, combatantId: idOf('Goblin 1'), side: 'COMBATANT_SIDE_PARTY' });
    enc = await combatRPC(m, 'AdjustCombatantHitPoints', { campaignId, encounterId: enc.id, combatantId: idOf('Goblin 1'), damage: 6 });
    await adjustVitalsRPC(m, campaignId, table.characterId, { hitPointsCurrent: 3 });
    enc = await getEncounterRPC(m, campaignId);
    const taken = await combatRPC(p, 'TakeAction', {
      campaignId,
      encounterId: enc.id,
      combatantId: idOf('Brisa'),
      actionKey: 'feature:channel-divinity-preserve-life',
      preserveLife: [
        { combatantId: idOf('Brisa'), hitPoints: 4 },
        { combatantId: idOf('Goblin 1'), hitPoints: 2 },
      ],
    });
    await Promise.all([openSessionPage(p, campaignId), openSessionPage(m, campaignId)]);
    await waitForEncounterRevision([m, p], taken);
    const log = await openCombatLog(p);
    await expect(log.getByText('Brisa: recuperou 4 PV (pedido 4), agora com 7 PV', { exact: true })).toBeVisible();
    await expect(log.getByText('Goblin 1: recuperou 2 PV (pedido 2)', { exact: true })).toBeVisible();
    await expectScreenPasses(p, `Registro do combate, a cura de Canalizar Divindade ${where}`);
    if (shots) {
      mkdirSync(shots, { recursive: true });
      await log.getByText('Goblin 1: recuperou 2 PV (pedido 2)', { exact: false }).scrollIntoViewIfNeeded();
      await p.screenshot({ path: join(shots, `channel-heal-${width}-${colorScheme === 'light' ? 'claro' : 'escuro'}.png`) });
    }
  } finally {
    if (campaignId) {
      await endOpenSessionRPC(m, campaignId);
    }
    await master.close();
    await player.close();
  }
}

for (const [scheme, width] of [['light', 390], ['light', 768], ['light', 1280], ['dark', 390], ['dark', 768], ['dark', 1280]] as const) {
  test(`o registro do combate com a cura de Canalizar Divindade passa no axe e nas conferências de layout no tema ${scheme === 'light' ? 'claro' : 'escuro'}, em ${width}px`, { tag: ['@a11y', '@MR-014'] }, async ({ browser }) => {
    await scanChannelHeal(browser, scheme, width);
  });
}

/**
 * The result of a cast on creatures the spell does not touch or treats by their type (#955): Sálvia, a Druid 11 with Curar Ferimentos,
 * Malogro and Cura Completa, casts in five rounds. Curar Ferimentos on the Zumbi, from her player's page ("Sem efeito" and no reason) and
 * from the master's ("Sem efeito" and "Sem efeito em construtos e mortos-vivos"); Malogro on the Árvore desperta from her player's page (the
 * save's outcome only) and on the Arbusto desperto from the master's (the d20 with the disadvantage of a plant and its source), each with
 * the note of the spell; Cura Completa on Goblin 1, with its note. Each result is scanned and photographed at 390, 768 and 1280 with
 * `E2E_SHOTS_DIR` as `955-<state>-<width>-<claro|escuro>.png`.
 */
async function scanCastResult(browser: Browser, colorScheme: 'light' | 'dark'): Promise<void> {
  const viewport = favorViewport(1280);
  const master = await newSignedInContext(browser, 'Mestre Teste', { viewport, colorScheme, ...favorShotScale });
  const player = await newSignedInContext(browser, 'Jogador Teste', { viewport, colorScheme, ...favorShotScale });
  const m = await master.newPage();
  const p = await player.newPage();
  let campaignId = '';
  const everyWidth = async (page: Page, name: string, what: string, at: () => Locator) => {
    for (const width of FAVOR_WIDTHS) {
      await page.setViewportSize(favorViewport(width));
      await expectScreenPasses(page, `${what} (${colorScheme}, ${width}px)`);
      await shootFavor(page, `955-${name}`, width, colorScheme, at());
    }
    await page.setViewportSize(favorViewport(1280));
  };
  // The sheet of the spell for `target` is open on its result when this returns: `by` casts it, the player's page or the master's.
  const cast = async (by: Page, spell: string, target: string): Promise<Locator> => {
    await openActionTab(by, 'Magias');
    await by.getByRole('button', { name: `Conjurar ${spell}` }).click();
    const sheet = by.getByRole('dialog', { name: `Conjurar ${spell}` });
    await viaTargetList(by, sheet);
    await sheet.locator('label', { hasText: target }).click();
    await expect(sheet.getByRole('radio', { name: new RegExp(`^${target}`) })).toBeChecked();
    await sheet.getByRole('button', { name: `Conjurar ${spell}` }).click();
    // A spell that reads hit points names its sheet "<spell> conjurada", the others "Você conjurou <spell>".
    const done = by.getByRole('dialog', { name: new RegExp(`^(Você conjurou ${spell}|${spell} conjurada)$`) });
    await expect(done.locator('app-cast-result')).toBeVisible();
    return done;
  };
  const rollDamage = async (done: Locator, dice: string, sum: string) => {
    await done.getByRole('button', { name: 'Digitar o resultado' }).click();
    await done.getByLabel(new RegExp(`Role ${dice}`)).fill(sum);
    await done.getByRole('button', { name: `Confirmar ${sum}` }).click();
    await expect(done.getByText('Falta rolar o dano.')).toHaveCount(0);
  };
  const nextRound = async () => {
    await endTurnOf(p, m, campaignId, 'Sálvia');
    await passTurnsToAndWait(m, campaignId, 'Sálvia', [m, p]);
  };
  try {
    await m.goto('/');
    await p.goto('/');
    const druid = { ...salvia, level: 11 };
    const sheet = { weaponKeys: ['equipment:quarterstaff'], preparedSpellKeys: ['spell:cure-wounds', 'spell:blight', 'spell:heal'] };
    const table = await tableForCombat(m, p, `Acessibilidade resultado da conjuração ${Date.now()}`, true, true, { build: druid, sheet });
    campaignId = table.campaignId;
    const faces = { Sálvia: 20, 'Capitão Goblin': 15, 'Goblin 1': 5, 'Goblin 2': 4, Zumbi: 12, 'Arbusto desperto': 13, 'Árvore desperta': 17 };
    const squares = { ...attackCombatSquares, Sálvia: [8, 8] as [number, number], Zumbi: [9, 8] as [number, number], 'Arbusto desperto': [7, 8] as [number, number], 'Árvore desperta': [6, 9] as [number, number] };
    await beginAttackCombatRPC(m, table, faces, squares, [], ['monster:zombie', 'monster:awakened-shrub', 'monster:awakened-tree']);
    await adjustVitalsRPC(m, campaignId, table.characterId, { hitPointsCurrent: 20 });
    await openSessionPage(m, campaignId);
    await openSessionPage(p, campaignId);

    // Round 1: Curar Ferimentos on the Zumbi, cast by the player: the pill and no reason.
    let done = await cast(p, 'Curar Ferimentos', 'Zumbi');
    await expect(done.locator('app-cast-result')).toContainText('Sem efeito');
    await expect(done.locator('app-cast-result')).not.toContainText('Sem efeito em construtos e mortos-vivos');
    await everyWidth(p, 'sem-efeito-jogador', 'Curar Ferimentos num morto-vivo, o jogador', () => done);
    await done.getByRole('button', { name: 'Voltar à sua vez' }).click();
    await nextRound();

    // Round 2: the same cast by the master for Sálvia: the pill and the reason.
    await m.getByRole('button', { name: 'Agir por Sálvia' }).click();
    done = await cast(m, 'Curar Ferimentos', 'Zumbi');
    await expect(done.locator('app-cast-result')).toContainText('Sem efeito em construtos e mortos-vivos');
    await everyWidth(m, 'sem-efeito-mestre', 'Curar Ferimentos num morto-vivo, o mestre', () => done);
    await done.getByRole('button', { name: 'Fechar' }).first().click();
    await m.getByRole('button', { name: 'Voltar ao mestre' }).click();
    await nextRound();

    // Round 3: Malogro on the Árvore desperta, the player's page: the save's outcome only, then the damage and the note.
    done = await cast(p, 'Malogro', 'Árvore desperta');
    await expect(done.locator('app-cast-result')).not.toContainText('Desvantagem');
    await everyWidth(p, 'malogro-planta-jogador', 'Malogro numa planta, o jogador', () => done);
    await rollDamage(done, '8d8', '36');
    const plantNote = done.getByText('Uma planta que não é criatura, como uma árvore ou um arbusto, murcha e morre, sem teste de resistência: o mestre aplica isso.');
    await expect(plantNote).toBeVisible();
    await everyWidth(p, 'notas-malogro-jogador', 'As notas de Malogro, o jogador', () => plantNote);
    await done.getByRole('button', { name: 'Voltar à sua vez' }).click();
    await nextRound();

    // Round 4: Malogro on the Arbusto desperto, the master's page: the d20 with the disadvantage of a plant and its source.
    await m.getByRole('button', { name: 'Agir por Sálvia' }).click();
    done = await cast(m, 'Malogro', 'Arbusto desperto');
    await expect(done.getByText('Criatura do tipo planta: desvantagem no teste de resistência', { exact: true })).toBeVisible();
    await everyWidth(m, 'malogro-planta-mestre', 'Malogro numa planta, o mestre', () => done);
    await rollDamage(done, '8d8', '36');
    await done.getByRole('button', { name: 'Fechar' }).first().click();
    await m.getByRole('button', { name: 'Voltar ao mestre' }).click();
    await nextRound();

    // Round 5: Cura Completa on Goblin 1 (the list of a heal has no Sálvia), the player's page: its note.
    done = await cast(p, 'Cura Completa', 'Goblin 1');
    const healNote = done.getByText('Também encerra doenças: o mestre aplica isso.');
    await expect(healNote).toBeVisible();
    await everyWidth(p, 'notas-cura-completa-jogador', 'As notas de Cura Completa, o jogador', () => healNote);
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
  test(`o resultado de Curar Ferimentos num morto-vivo, de Malogro numa planta e as notas de Cura Completa passam no axe e nas conferências de layout no tema ${theme}, em 390, 768 e 1280`, { tag: ['@a11y', '@MR-014', '@RN-02', '@RN-10'] }, async ({ browser }) => {
    test.setTimeout(600_000);
    await scanCastResult(browser, colorScheme);
  });
}

// #1524: the bard's control of Palavras de Interrupção in a running combat. The player's row (at rest, busy, refused, no window possible,
// a window open, the master's change, dead), the settings sheet, the master's "Mais" menu with its group, the ally window and the editor's
// subsection, in both themes at 390 and 1280. One table per scan: the first scan reads the player's page, the second the master's and the window.
const CUTTING_CALL = '**/meurpg.characters.v1.CharacterService/SetCuttingWords';

/** Scans a screen of the bard's control. */
function cuttingScanner(colorScheme: 'light' | 'dark', width: number): (page: Page, screen: string) => Promise<void> {
  return (page, screen) => expectScreenPasses(page, `Palavras de Interrupção no combate, ${screen} (${colorScheme}, ${width}px)`);
}

/** The sheet open, a change held on the way (busy) and a change refused (the control goes back, the notice at the top). */
async function cuttingSheetStates(p: Page, scan: (page: Page, screen: string) => Promise<void>): Promise<void> {
  await p.getByRole('button', { name: 'Ajustes de Palavras de Interrupção' }).click();
  const sheet = p.getByRole('dialog', { name: 'Palavras de Interrupção' });
  await expect(sheet).toBeVisible();
  await scan(p, 'a folha de ajustes');
  let release: () => void = () => undefined;
  const held = new Promise<void>((resolve) => {
    release = resolve;
  });
  await p.route(CUTTING_CALL, async (route) => {
    await held;
    await route.continue();
  });
  await sheet.getByText('Nunca', { exact: true }).click();
  await expect(sheet.locator('[aria-busy="true"]')).toBeVisible();
  await expect(sheet.getByRole('status')).toContainText('Salvando...');
  await scan(p, 'a folha, o ajuste em andamento');
  release();
  await expect(sheet.locator('[aria-busy="true"]')).toHaveCount(0);
  await expect(sheet.getByRole('status')).toContainText('Com "Nunca", nenhuma janela abre.');
  await scan(p, 'a folha com "Nunca"');
  await p.unroute(CUTTING_CALL);
  await p.route(CUTTING_CALL, (route) => route.fulfill({ status: 503, contentType: 'application/json', body: JSON.stringify({ code: 'unavailable', message: 'down' }) }));
  await sheet.getByText('Em ataques, testes e dano', { exact: true }).click();
  await expect(sheet.getByRole('alert')).toContainText('Não deu para salvar.');
  await expect(sheet.getByRole('alert')).toContainText('voltou a "Nunca"');
  await scan(p, 'a folha, o ajuste recusado');
  await p.unroute(CUTTING_CALL);
  // Two changes at once: the late echo of the first is not read as the master's change.
  await sheet.getByText('Em ataques, testes e dano', { exact: true }).click();
  await sheet.getByText('Só em ataques', { exact: true }).click();
  await expect(sheet.getByRole('status')).toContainText('Salvo. Vale a partir da próxima jogada.');
  await sheet.getByRole('button', { name: 'Fechar' }).first().click();
  await expect(sheet).toHaveCount(0);
}

/** A window of the bard's open while the sheet is: the status says the open window keeps what it opened with. */
async function cuttingWindowOpenStates(t: BardTable, scan: (page: Page, screen: string) => Promise<void>, phone: boolean): Promise<void> {
  await t.p.getByRole('button', { name: 'Ajustes de Palavras de Interrupção' }).click();
  const sheet = t.p.getByRole('dialog', { name: 'Palavras de Interrupção' });
  await sheet.getByRole('switch', { name: 'Também nas jogadas de aliados' }).click();
  await expect(sheet.getByRole('status')).toContainText('Salvo. Vale a partir da próxima jogada.');
  await t.attack();
  const window = t.p.getByRole('alertdialog');
  await expect(window).toContainText('do seu lado');
  // The phone's bottom sheet gives way to the window, which says its own line.
  // The anchored panel stays under the window, with the status of the open window.
  if (phone) {
    await expect(sheet).toHaveCount(0);
    await expect(window.locator('.quiet')).toContainText('Pergunta ligada em "Também nas jogadas de aliados".');
  } else {
    await expect(t.p.locator('.cw__status')).toContainText('A janela aberta agora fica como abriu');
  }
  await scan(t.p, 'a janela aberta');
  await passWindow(t.p, window);
  if (!phone) {
    await sheet.getByRole('button', { name: 'Fechar' }).first().click();
    await expect(sheet).toHaveCount(0);
  }
}

/** Brisa's own turn: her row in the "Bardo" tab, where the Reação mark and the sentence sit with the other features. */
async function cuttingBardOnTurn(t: BardTable, scan: (page: Page, screen: string) => Promise<void>): Promise<void> {
  await passTurnsToAndWait(t.m, t.campaignId, 'Brisa', t.p);
  const tab = await openActionTab(t.p, 'Bardo');
  await expect(tab).toContainText('Pergunta só em ataques');
  await scan(t.p, 'a linha de Palavras de Interrupção na vez, na aba Bardo');
  await combatRPC(t.m, 'EndTurn', { campaignId: t.campaignId, encounterId: t.encounterId, expectedCombatantId: t.id('Brisa'), discardPendingDamage: true });
}

/** The master's change refused (the warning in the row) and made while a window of the bard's is open (the line says it counts from the next roll). */
async function cuttingMasterChanges(t: BardTable, scan: (page: Page, screen: string) => Promise<void>): Promise<void> {
  await t.m.route(CUTTING_CALL, (route) => route.fulfill({ status: 503, contentType: 'application/json', body: JSON.stringify({ code: 'unavailable', message: 'down' }) }));
  await t.m.getByRole('button', { name: 'Mais ações para Brisa' }).click();
  await t.m.getByRole('menuitemradio', { name: 'Nunca' }).click();
  await expect(t.m.getByRole('alert').filter({ hasText: 'não mudou. O servidor não respondeu' })).toBeVisible();
  await scan(t.m, 'a recusa da mudança do mestre');
  await t.m.unroute(CUTTING_CALL);
  await t.attack();
  const window = t.p.getByRole('alertdialog');
  await expect(window).toContainText('do seu lado');
  await t.m.getByRole('button', { name: 'Mais ações para Brisa' }).click();
  await t.m.getByRole('menuitemradio', { name: 'Em ataques, testes e dano' }).click();
  await expect(t.m.getByTestId('order-cutting-words')).toContainText('vale na próxima jogada');
  await scan(t.m, 'a linha do mestre com a janela aberta');
  await passWindow(t.p, window);
}

/** An enemy rolls against the bard: the window keeps its copy, with the note. */
async function cuttingEnemyWindow(t: BardTable, scan: (page: Page, screen: string) => Promise<void>): Promise<void> {
  await t.attack('Goblin 2', 'Brisa');
  const window = t.p.getByRole('alertdialog');
  await expect(window).toContainText('Goblin 2 ataca');
  await scan(t.p, 'a janela da jogada de um inimigo');
  await passWindow(t.p, window);
}

async function scanCuttingWordsPlayer(browser: Browser, colorScheme: 'light' | 'dark', width: number): Promise<void> {
  const t = await bardTable(browser, { colorScheme, masterWidth: width, playerWidth: width });
  const scan = cuttingScanner(colorScheme, width);
  const row = t.p.locator('app-cutting-words-row').filter({ has: t.p.locator('app-action-row') });
  try {
    await expect(row).toContainText('Pergunta só em ataques');
    await scan(t.p, 'a linha em repouso');
    await cuttingBardOnTurn(t, scan);
    await cuttingSheetStates(t.p, scan);
    await setCuttingWords(t, { ask: 'CUTTING_WORDS_ASK_ALL' }, t.m);
    await expect(t.p.locator('app-cutting-words-row [role="status"]')).toContainText('O mestre mudou Palavras de Interrupção: pergunta em ataques, testes e dano.');
    await scan(t.p, 'a mudança do mestre');
    await cuttingWindowOpenStates(t, scan, width < 768);
    await adjustVitalsRPC(t.m, t.campaignId, t.table.characterId, { resourcesUsed: [{ key: 'bardic_inspiration', used: 3 }] });
    await expect(row).toContainText('Sem usos de Inspiração de Bardo: nenhuma janela abre até um descanso.');
    await expect(row).not.toContainText('0 usos');
    await expect(t.p.getByRole('button', { name: 'Ajustes de Palavras de Interrupção' })).not.toHaveAttribute('aria-disabled', 'true');
    await scan(t.p, 'sem janela possível');
    await cuttingBardDies(t);
    await expect(row).toContainText('Brisa morreu: os ajustes não mudam.');
    await expect(row).not.toContainText('0 usos');
    await expect(t.p.getByRole('button', { name: 'Ajustes de Palavras de Interrupção' })).toHaveAttribute('aria-disabled', 'true');
    await scan(t.p, 'a linha de quem morreu');
    await openSessionPage(t.m, t.campaignId);
    await openOrderRow(t.m, 'Brisa');
    await expect(t.m.getByRole('button', { name: 'Mais ações para Brisa' })).toHaveCount(0);
    await expect(t.m.getByRole('button', { name: 'Condições de Brisa' })).toHaveCount(0);
    await scan(t.m, 'a linha do bardo morto na ordem do mestre, sem "Mais" nem "Condições"');
  } finally {
    await t.done();
  }
}

async function scanCuttingWordsMaster(browser: Browser, colorScheme: 'light' | 'dark', width: number): Promise<void> {
  const t = await bardTable(browser, { colorScheme, masterWidth: width, playerWidth: width });
  const scan = cuttingScanner(colorScheme, width);
  try {
    await setCuttingWords(t, { allies: true });
    await openSessionPage(t.m, t.campaignId);
    await openOrderRow(t.m, 'Brisa');
    await expect(t.m.getByTestId('order-cutting-words')).toContainText('Palavras de Interrupção: pergunta só em ataques · aliados também');
    await t.m.getByRole('button', { name: 'Mais ações para Brisa' }).click();
    await expect(t.m.getByRole('group', { name: 'Palavras de Interrupção · Perguntar' })).toBeVisible();
    await scan(t.m, 'o menu Mais do mestre');
    await t.m.keyboard.press('Escape');
    await cuttingMasterChanges(t, scan);
    // The turns go round, so that Goblin 1 has its action again for this attack.
    await passTurnsTo(t.m, t.campaignId, 'Goblin 2');
    await t.attack();
    const window = t.p.getByRole('alertdialog');
    await expect(window).toContainText('do seu lado');
    await scan(t.p, 'a janela da jogada de um aliado');
    await passWindow(t.p, window);
    await cuttingEnemyWindow(t, scan);
    await t.m.goto(`/campaigns/${t.campaignId}/characters/${t.table.characterId}/edit`);
    const subsection = t.m.getByRole('heading', { level: 3, name: 'Palavras de Interrupção' });
    await subsection.scrollIntoViewIfNeeded();
    await expect(subsection).toBeVisible();
    await scan(t.m, 'a subseção do editor');
  } finally {
    await t.done();
  }
}

for (const [colorScheme, theme] of [
  ['light', 'claro'],
  ['dark', 'escuro'],
] as const) {
  for (const width of [390, 1280]) {
    test(`a linha de Palavras de Interrupção do jogador, a folha de ajustes e os estados da linha passam no axe e nas conferências de layout no tema ${theme}, em ${width}`, { tag: ['@a11y', '@PM-04', '@RN-31'] }, async ({ browser }) => {
      test.setTimeout(400_000);
      await scanCuttingWordsPlayer(browser, colorScheme, width);
    });
    test(`o menu Mais do mestre, a janela da jogada de um aliado e a subseção do editor de Palavras de Interrupção passam no axe e nas conferências de layout no tema ${theme}, em ${width}`, { tag: ['@a11y', '@PM-04', '@RN-31'] }, async ({ browser }) => {
      test.setTimeout(400_000);
      await scanCuttingWordsMaster(browser, colorScheme, width);
    });
  }
}

// ---- the high elf's cantrip of a character with no spellcasting of its own (RN-33) ----

async function scanHighElfCantrip(browser: Browser, colorScheme: 'light' | 'dark', width: number): Promise<void> {
  const master = await browser.newContext({ storageState: authStatePath('Mestre Teste'), colorScheme, viewport: sizeOf(width) });
  const player = await browser.newContext({ storageState: authStatePath('Jogador Teste'), colorScheme, viewport: sizeOf(width) });
  const m = await master.newPage();
  const p = await player.newPage();
  const where = `(${colorScheme}, ${width}px)`;
  let campaignId = '';
  try {
    await Promise.all([m.goto('/'), p.goto('/')]);
    campaignId = (await emptyTable(m, p, `Acessibilidade truque do alto elfo ${Date.now()}`)).campaignId;
    // Intelligence 15 + 1 of the high elf = 16 (+3), Wisdom 10 (+0) and Charisma 8 (-1): only Intelligence gives +5 to attack.
    const body = characterRpcBody('PLAYER', {
      name: 'Ilvara',
      raceKey: 'race:elf',
      race: 'Elfo',
      subraceKey: 'subrace:high-elf',
      subrace: 'Alto Elfo',
      classKey: 'class:fighter',
      class: 'Guerreiro',
      level: 1,
      background: 'Sentinela',
      backgroundSkillKeys: ['skill:history', 'skill:insight'],
      backgroundSkills: ['História', 'Intuição'],
      extraSkillKeys: ['skill:athletics', 'skill:survival'],
      extraSkills: ['Atletismo', 'Sobrevivência'],
      scores: { for: 16, des: 14, con: 14, int: 15, sab: 10, car: 8 },
    }) as { sheet: { full: object } };
    body.sheet.full = {
      ...body.sheet.full,
      featureChoiceKeys: ['feature:fighter-fighting-style-defense', 'trait:high-elf-cantrip=spell:fire-bolt'],
    };
    const characterId = await createSheetRPC(p, campaignId, body);

    // Before the session: with one open the sheet keeps its stream, and `open` waits for an idle network.
    await open(p, `/campaigns/${campaignId}/characters/${characterId}`);
    const granted = p.getByRole('region', { name: 'Magias concedidas' });
    await expect(granted.getByRole('listitem')).toHaveCount(1);
    await expect(granted.getByRole('listitem')).toContainText('Raio de Fogo');
    await expect(granted.getByRole('listitem')).toContainText('Truque de Alto Elfo · Inteligência · CD 13 · ataque +5');
    await expectScreenPasses(p, `A ficha, o truque do alto elfo em "Magias concedidas" ${where}`);

    await startSessionRPC(m, campaignId);
    await openSessionPage(p, campaignId);
    await openSheetTab(p);
    await p.getByRole('button', { name: 'Conjurar fora do combate', exact: true }).click();
    await expect(choiceCard(castSheet(p), 'Raio de Fogo')).toBeVisible();
    await expectScreenPasses(p, `Conjurar, a lista com o truque do alto elfo ${where}`);
    await choiceCard(castSheet(p), 'Raio de Fogo').click();
    await expect(castSheet(p).locator('.frame__title')).toHaveText('Raio de Fogo');
    await expect(choiceCard(castSheet(p), 'Truque de Alto Elfo')).toContainText('À vontade · Inteligência · CD 13 · ataque +5');
    await expectScreenPasses(p, `Conjurar o truque do alto elfo, com o ataque de Inteligência ${where}`);
  } finally {
    if (campaignId) {
      await endOpenSessionRPC(m, campaignId);
    }
    await Promise.all([master.close(), player.close()]);
  }
}

for (const [scheme, width] of [['light', 1280], ['dark', 390]] as const) {
  test(`o truque do alto elfo na ficha e ao conjurar passa no axe e nas conferências de layout no tema ${scheme === 'light' ? 'claro' : 'escuro'}, a ${width} px`, { tag: ['@a11y', '@MR-048', '@RN-33'] }, async ({ browser }) => {
    test.setTimeout(180_000);
    await scanHighElfCantrip(browser, scheme, width);
  });
}

// Mending out of combat on the caster's own creatures (#874): a hurt one to choose, a full one off with its reason, the
// cast waiting for the master and what it gave back once concluded, at a phone, a tablet and a computer.
async function scanMendingScreens(browser: Browser, colorScheme: 'light' | 'dark'): Promise<void> {
  const contexts = await Promise.all(
    (['Mestre Teste', 'Jogador Teste'] as const).map((user) =>
      browser.newContext({ storageState: authStatePath(user), colorScheme, viewport: { width: 390, height: 844 } }),
    ),
  );
  const [m, p] = await Promise.all(contexts.map((c) => c.newPage()));
  let campaignId = '';
  const scanWidths = async (page: Page, screen: string, shown: () => Locator, open?: () => Promise<void>) => {
    for (const width of [390, 768, 1280]) {
      await page.setViewportSize({ width, height: width < 768 ? 844 : 800 });
      await open?.();
      await expect(shown()).toBeVisible();
      await expectScreenPasses(page, `${screen} (${colorScheme}, ${width}px)`);
    }
    await page.setViewportSize({ width: 390, height: 844 });
  };
  try {
    await Promise.all([m.goto('/'), p.goto('/')]);
    const table = await tableForMaps(m, p, `Acessibilidade consertar ${Date.now()}`, false, { cantripKeys: ['spell:mending'] }, { ...pensantus, level: 5 });
    campaignId = table.campaignId;
    const automaton = await createEntryRPC(m, campaignId, 'tableCreature', {
      namePt: 'Autômato',
      baseKey: 'monster:animated-armor',
      hitPoints: 31,
      mendingDice: '2d6',
    });
    const ids: string[] = [];
    for (const name of ['Relógio', 'Sino']) {
      const given = await callRPC(m, 'meurpg.characters.v1.CharacterService/GiveCreature', { campaignId, characterId: table.characterId, monsterKey: automaton, name });
      expect(given.ok(), await given.text()).toBeTruthy();
      ids.push((await given.json()).creature.id as string);
    }
    const hurt = await callRPC(m, 'meurpg.characters.v1.CharacterService/AdjustCreatureHitPoints', { campaignId, creatureId: ids[0], damage: 20 });
    expect(hurt.ok(), await hurt.text()).toBeTruthy();
    await startSessionRPC(m, campaignId);
    await openSessionPage(p, campaignId);
    await openSessionPage(m, campaignId, 'grupo');

    await openSheetTab(p);
    const sheet = await openCastOf(p, 'Consertar');
    await expect(choiceCard(sheet, 'Sino').locator('input')).toBeDisabled();
    await expect(sheet.getByText('Já está com todos os pontos de vida.')).toBeVisible();
    await scanWidths(p, 'Consertar, a criatura ferida e a inteira', () => choiceCard(sheet, 'Relógio'));
    await pickTargetOf(sheet, 'Relógio');
    await sheet.locator('button.cast').click();
    await expect(sheet.getByText(/Conjurando \(1 min\)/)).toBeVisible();
    await scanWidths(p, 'Consertar, a conjuração esperando', () => sheet.getByText(/Conjurando \(1 min\)/));
    await sheet.getByRole('button', { name: 'Fechar' }).last().click();

    await m.locator('app-casting-panel').getByRole('button', { name: 'Concluir conjuração de Consertar' }).click();
    const log = () => p.locator('app-casting-panel').locator('.casting__log li').filter({ hasText: /Relógio recuperou \d+ PV/ });
    await expect(log()).toBeVisible();
    await scanWidths(p, 'Consertar, o resultado', log, async () => {
      await openSheetTab(p);
    });
  } finally {
    if (campaignId) {
      await endOpenSessionRPC(m, campaignId);
    }
    await Promise.all(contexts.map((c) => c.close()));
  }
}

for (const [colorScheme, theme] of [['light', 'claro'], ['dark', 'escuro']] as const) {
  test(`Consertar numa criatura de quem conjura passa no axe e nas conferências de layout no tema ${theme}`, { tag: ['@a11y', '@MR-048'] }, async ({ browser }) => {
    test.setTimeout(240_000);
    await scanMendingScreens(browser, colorScheme);
  });
}

/** The d20 of each ray (#947): the rows empty, with one bad number, and with a pair for each ray. */
async function scanRayScreens(browser: Browser, colorScheme: 'light' | 'dark', width: number): Promise<void> {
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
    const table = await tableForRays(m, p, `Acessibilidade raios ${Date.now()}`);
    campaignId = table.campaignId;
    await openSessionPage(p, campaignId);
    const sheet = await shareRays(p);
    await expectScreenPasses(p, `Raio Ardente, um d20 por raio, campos vazios ${where}`);

    await sheet.getByLabel('d20 do raio 1, Goblin 1').fill('15');
    await sheet.getByLabel('d20 do raio 2, Goblin 1').fill('24');
    await expect(sheet.getByText('Digite um número de 1 a 20')).toBeVisible();
    await expectScreenPasses(p, `Raio Ardente, um número inválido ${where}`);

    await pickRadio(sheet, 'Desvantagem');
    await sheet.getByLabel(/Motivo/).fill('fumaça');
    await sheet.getByLabel('Primeiro d20 do raio 1, Goblin 1').fill('15');
    await sheet.getByLabel('Segundo d20 do raio 1, Goblin 1').fill('9');
    await expect(sheet.getByText(/Conta o menor: 9 \+/)).toBeVisible();
    await expectScreenPasses(p, `Raio Ardente, um par por raio ${where}`);
  } finally {
    if (campaignId) {
      await endOpenSessionRPC(m, campaignId);
    }
    await master.close();
    await player.close();
  }
}

for (const [colorScheme, width, name] of [
  ['light', 1280, 'no tema claro, no desktop'],
  ['light', 390, 'no tema claro, no celular'],
  ['dark', 1280, 'no tema escuro, no desktop'],
  ['dark', 390, 'no tema escuro, no celular'],
] as const) {
  test(`o d20 de cada raio passa no axe e nas conferências de layout ${name}`, { tag: ['@a11y', '@MR-014', '@RN-18'] }, async ({ browser }) => {
    await scanRayScreens(browser, colorScheme, width);
  });
}

/**
 * Acid Arrow and Scorching Ray on a target with Reflexos (#971). Acid Arrow's dice are typed: a duplicate is struck and missed
 * (a natural 1), so the three stay for the rays, whose dice are the app's: each ray has its line whatever they show.
 */
async function scanDuplicatesCastScreens(browser: Browser, colorScheme: 'light' | 'dark', width: number): Promise<void> {
  const where = `(${colorScheme}, ${width}px)`;
  const t = await spellsTable(browser, 'Acessibilidade reflexos magia', { colorScheme, width }, {
    faces: { Pensantus: 20, 'Capitão Goblin': 14, 'Goblin 1': 8, 'Goblin 2': 4 },
    // Twenty feet apart: an adjacent enemy would put the ranged attack at a disadvantage.
    at: { Pensantus: [8, 9], 'Capitão Goblin': [12, 9], ...goblinsAway },
    mirrored: 'Capitão Goblin',
  });
  const { p, campaignId } = t;
  try {
    await openSessionPage(p, campaignId);
    const arrow = await openCombatCast(p, 'Flecha Ácida');
    await arrow.locator('label.target', { hasText: 'Capitão Goblin' }).click();
    const notice = arrow.locator('app-duplicates-notice');
    await expect(notice).toContainText('Capitão Goblin tem 3 reflexos. O d20 dos reflexos vem antes do ataque: com 6 ou mais, o ataque vai num reflexo.');
    await expectScreenPasses(p, `Flecha Ácida num alvo com reflexos, o aviso ${where}`);
    await arrow.getByRole('button', { name: 'Digitar o resultado' }).click();
    const die = duplicateField(arrow);
    await expect(die).toBeFocused();
    await die.fill('14');
    await arrow.getByRole('textbox', { name: /Role 1d20 para Flecha Ácida/ }).fill('1');
    await expectScreenPasses(p, `Flecha Ácida num alvo com reflexos, os dados digitados ${where}`);
    await arrow.getByRole('button', { name: /^Confirmar/ }).click();
    const result = arrow.locator('app-cast-result');
    for (const sentence of ['d20 dos reflexos: 14. O ataque foi num reflexo.', 'Nenhum reflexo se desfez. Restam 3.', 'Sem dano: o ataque foi num reflexo.']) {
      await expect(result).toContainText(sentence);
    }
    await expectScreenPasses(p, `Flecha Ácida num alvo com reflexos, o resultado ${where}`);
    await arrow.getByRole('button', { name: 'Fechar' }).last().click();
    await expect(arrow).toHaveCount(0);

    await nextTurnOfPensantus(t);
    const rays = await openCombatCast(p, 'Raio Ardente');
    for (let ray = 0; ray < 3; ray++) {
      await rays.getByRole('button', { name: 'Pôr um raio em Capitão Goblin' }).click();
    }
    await expect(rays.locator('app-duplicates-notice')).toHaveCount(1);
    await expect(rays.locator('app-duplicates-notice')).toContainText('Capitão Goblin tem 3 reflexos.');
    await expectScreenPasses(p, `Raio Ardente num alvo com reflexos, um aviso ${where}`);
    await rays.getByRole('button', { name: 'Conjurar e rolar no app' }).click();
    for (let ray = 1; ray <= 3; ray++) {
      await expect(rays.locator('app-cast-result .ray', { hasText: `Raio ${ray}` })).toContainText('d20 dos reflexos:');
    }
    await expectScreenPasses(p, `Raio Ardente num alvo com reflexos, o resultado ${where}`);
  } finally {
    await t.done().catch(() => undefined);
  }
}

/**
 * Arma Mágica in a combat (#971): the bearer, "Qual arma?" with the magical quarterstaff off, the bonus at two slot levels,
 * the rows that cannot bear the spell (Brisa with no weapon, a Goblin for a player) and the result.
 */
async function scanWeaponCombatScreens(browser: Browser, colorScheme: 'light' | 'dark', width: number): Promise<void> {
  const where = `(${colorScheme}, ${width}px)`;
  const t = await spellsTable(browser, 'Acessibilidade arma mágica', { colorScheme, width }, {
    faces: { Pensantus: 20, Brisa: 16, 'Capitão Goblin': 12, 'Goblin 1': 8, 'Goblin 2': 4 },
    at: { Pensantus: [8, 9], Brisa: [8, 10], 'Goblin 1': [9, 9], 'Capitão Goblin': [14, 3], 'Goblin 2': [17, 3] },
    brisa: true,
  });
  const { p, campaignId } = t;
  try {
    await openSessionPage(p, campaignId);
    const sheet = await openCombatCast(p, 'Arma Mágica');
    await expect(sheet.locator('label.target', { hasText: 'Brisa' })).toContainText('Sem arma que possa receber a magia');
    await expect(sheet.locator('label.target', { hasText: 'Goblin 1' })).toContainText('Só o mestre escolhe a arma de um NPC');
    await expectScreenPasses(p, `Arma Mágica no combate, os alvos ${where}`);
    await sheet.locator('label.target', { hasText: 'Pensantus' }).click();
    const picker = sheet.locator('app-weapon-picker');
    await expect(picker.getByText('Qual arma?')).toBeVisible();
    await expect(picker.locator('label', { hasText: 'Bordão' })).toContainText('Esta arma não pode receber a magia');
    await expect(picker.locator('label', { hasText: 'Bordão' }).locator('input')).toBeDisabled();
    const line = sheet.locator('app-weapon-line');
    await expect(line).toContainText('Escolha a arma.');
    await expectScreenPasses(p, `Arma Mágica no combate, qual arma ${where}`);
    await pickChoice(sheet, 'Adaga');
    await expectSheetFramed(p, sheet, width, 'Cancelar');
    await pickSlotRadio(sheet, '2º nível');
    await expect(line).toContainText('Adaga de Pensantus: +1 no ataque e no dano');
    await expectScreenPasses(p, `Arma Mágica no combate, o bônus do 2º nível ${where}`);
    await pickSlotRadio(sheet, '4º nível');
    await expect(line).toContainText('Adaga de Pensantus: +2 no ataque e no dano');
    await expectScreenPasses(p, `Arma Mágica no combate, o bônus do 4º nível ${where}`);
    await sheet.getByRole('button', { name: /^Conjurar Arma Mágica/ }).click();
    await expect(sheet).toContainText('Adaga: +2 no ataque e no dano, mágica');
    await expectScreenPasses(p, `Arma Mágica no combate, o resultado ${where}`);
  } finally {
    await t.done().catch(() => undefined);
  }
}

for (const [theme, colorScheme, width] of [
  ['claro, no desktop', 'light', 1280],
  ['escuro, no tablet', 'dark', 768],
] as const) {
  test(`as magias de ataque num alvo com Reflexos passam no axe e nas conferências de layout no tema ${theme}`, { tag: ['@a11y', '@MR-048'] }, async ({ browser }) => {
    test.setTimeout(300_000);
    await scanDuplicatesCastScreens(browser, colorScheme, width);
  });
}

for (const [theme, colorScheme, width] of [
  ['claro, no celular', 'light', 390],
  ['escuro, no tablet', 'dark', 768],
] as const) {
  test(`Arma Mágica no combate passa no axe e nas conferências de layout no tema ${theme}`, { tag: ['@a11y', '@MR-048'] }, async ({ browser }) => {
    test.setTimeout(300_000);
    await scanWeaponCombatScreens(browser, colorScheme, width);
  });
}

/** A spell that waits (RN-31): the caster's sheet while the answer has not come, and when it came. */
async function scanWaitingCast(browser: Browser, colorScheme: 'light' | 'dark', width: number): Promise<void> {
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
    const table = await tableForCombat(m, p, `Acessibilidade espera ${Date.now()}`, true, true, { sheet: pensantusCasting, build: { ...pensantus, name: 'Elowen' } });
    campaignId = table.campaignId;
    const faces = { Elowen: 20, 'Capitão Goblin': 15, 'Goblin 1': 5, 'Goblin 2': 4, Mago: 1 };
    const begun = await beginAttackCombatRPC(m, table, faces, { ...attackCombatSquares, Mago: [8, 8] }, [], ['monster:mage']);
    const mage = begun.combatants.find((c) => c.label.startsWith('Mago'))!.label;
    await openSessionPage(m, campaignId);
    await openSessionPage(p, campaignId);
    const spells = await openActionTab(p, 'Magias');
    await spells.getByRole('button', { name: 'Conjurar Mísseis Mágicos' }).click();
    const sheet = p.getByRole('dialog', { name: /Mísseis Mágicos/ });
    await viaTargetList(p, sheet);
    for (let i = 0; i < 3; i++) {
      await sheet.getByRole('button', { name: 'Pôr um dardo em Goblin 1' }).click();
    }
    await sheet.getByRole('button', { name: 'Conjurar Mísseis Mágicos' }).click();
    await expect(sheet.getByText('Esperando o mestre')).toBeVisible();
    await expectScreenPasses(p, `Conjurar, a magia que espera ${where}`);
    await m.getByRole('region', { name: mage }).getByRole('button', { name: 'Deixar passar' }).click();
    await expect(sheet.getByText('A resposta veio')).toBeVisible();
    await expectScreenPasses(p, `Conjurar, a resposta veio ${where}`);
  } finally {
    if (campaignId) {
      await endOpenSessionRPC(m, campaignId);
    }
    await master.close();
    await player.close();
  }
}

for (const width of [320, 390, 1280]) {
  for (const [scheme, theme] of [['light', 'claro'], ['dark', 'escuro']] as const) {
    test(`a magia que espera passa no axe e nas conferências de layout no tema ${theme}, em ${width}px`, { tag: ['@a11y', '@RN-31'] }, async ({ browser }) => {
      test.setTimeout(240_000);
      await scanWaitingCast(browser, scheme, width);
    });
  }
}

/** The wait in the three other sheets (RN-31): the player's Revivificar, the player's summon, and the master's area cast. */
async function scanOtherWaitingCasts(browser: Browser, colorScheme: 'light' | 'dark', width: number): Promise<void> {
  const viewport = { width, height: 900 };
  const master = await browser.newContext({ storageState: authStatePath('Mestre Teste'), colorScheme, viewport });
  const player = await browser.newContext({ storageState: authStatePath('Jogador Teste'), colorScheme, viewport });
  const m = await master.newPage();
  const p = await player.newPage();
  const where = `(${colorScheme}, ${width}px)`;
  const campaigns: string[] = [];
  const fight = async (name: string, options: Parameters<typeof tableForCombat>[5], label: string, mage: number) => {
    const table = await tableForCombat(m, p, `Acessibilidade ${name} ${Date.now()}`, true, true, options);
    campaigns.push(table.campaignId);
    const faces = { [label]: 18, 'Capitão Goblin': 12, 'Goblin 1': 5, 'Goblin 2': 4, Mago: mage };
    const enc = await beginAttackCombatRPC(m, table, faces, { ...attackCombatSquares, Mago: [8, 8] }, [], ['monster:mage']);
    return { campaignId: table.campaignId, enc };
  };
  try {
    await m.goto('/');
    await p.goto('/');

    const { table: fallen } = await combatWithTwoDown(m, p, 'Acessibilidade espera, Revivificar', true);
    campaigns.push(fallen.campaignId);
    await openSessionPage(p, fallen.campaignId);
    await openActionTab(p, 'Magias');
    await p.getByRole('button', { name: 'Conjurar Revivificar' }).click();
    const revive = p.getByRole('dialog', { name: 'Revivificar' });
    await revive.getByRole('button', { name: 'Próximo' }).click();
    await revive.getByText('Tenho os diamantes', { exact: true }).click();
    await revive.getByRole('button', { name: 'Conjurar Revivificar' }).click();
    await expect(revive.getByText('Esperando o mestre')).toBeVisible();
    await expect(revive).not.toContainText(/Contramágica|Mago|reação/);
    await expectScreenPasses(p, `Revivificar, a magia que espera ${where}`);

    const called = await fight('espera, convocar', { build: salvia, sheet: salviaSheet }, 'Sálvia', 1);
    await openSessionPage(p, called.campaignId);
    await openActionTab(p, 'Magias');
    await p.getByRole('button', { name: 'Conjurar Animais' }).click();
    const summon = p.locator('mat-dialog-container, mat-bottom-sheet-container');
    await summon.locator('label', { hasText: /2\s+feras\s+de\s+ND\s+1\s/ }).click();
    await summon.getByRole('button', { name: 'Escolher Lobo', exact: true }).click();
    await summon.getByRole('button', { name: 'Mais Lobo', exact: true }).click();
    await summon.getByRole('button', { name: 'Conjurar Animais', exact: true }).click();
    await expect(summon.getByText('Esperando o mestre')).toBeVisible();
    await expect(summon).not.toContainText(/Contramágica|Mago|reação/);
    await expectScreenPasses(p, `Conjurar Animais, a magia que espera ${where}`);

    // The master's: the Mago casts, and a player's character may answer. Only the master reads for whom the spell waits.
    const wizard = { knownSpellKeys: ['spell:counterspell'], preparedSpellKeys: ['spell:counterspell'] };
    const burning = await fight('espera, a área do mestre', { build: { ...pensantus, name: 'Elowen', level: 5 }, sheet: wizard }, 'Elowen', 20);
    const card = await openNpcCard(m, burning.campaignId, burning.enc.combatants.find((c) => c.label.startsWith('Mago'))!.label);
    await card.getByRole('tab', { name: /^Magias/ }).click();
    await card.locator('[data-group="l3"]').click();
    await card.getByRole('button', { name: /^Conjurar Bola de Fogo, 3º nível/ }).click();
    const area = m.getByRole('dialog', { name: /conjura Bola de Fogo/ });
    await area.getByRole('button', { name: 'Centrar em…' }).click();
    await area.getByRole('listbox', { name: 'Centrar em…' }).getByRole('option', { name: /Goblin 2/ }).click();
    await area.getByRole('button', { name: 'Confirmar local' }).click();
    await area.getByRole('button', { name: 'Conjurar Bola de Fogo' }).click();
    await expect(area.getByText('Esperando a reação de Elowen')).toBeVisible();
    await expect(area.getByRole('button', { name: /^(Conjurar|Mudar o local)/ })).toHaveCount(0);
    await expectScreenPasses(m, `A área do mestre, a magia que espera ${where}`);
  } finally {
    for (const id of campaigns) {
      await endOpenSessionRPC(m, id);
    }
    await master.close();
    await player.close();
  }
}

for (const width of [320, 390, 1280]) {
  for (const [scheme, theme] of [['light', 'claro'], ['dark', 'escuro']] as const) {
    test(`a espera em Revivificar, em convocar e na área do mestre passa no axe e nas conferências de layout no tema ${theme}, em ${width}px`, { tag: ['@a11y', '@RN-31'] }, async ({ browser }) => {
      test.setTimeout(300_000);
      await scanOtherWaitingCasts(browser, scheme, width);
    });
  }
}
