import { expect, type Page } from '@playwright/test';
import { test } from './diagnostics';

import { openOrderRow, openTurn } from './combat-layout';
import { combatRPC, endTurnOf, getEncounterRPC, passTurnsToAndWait, startEncounterRPC, tableForCombat } from './combat-support';
import { grog, rollsTable, vex } from './combat-rolls-support';
import { alliedTable, closeSheet, contestRPC, idOf, typeD20 } from './contests-support';
import { addCharacterEffectRPC } from './effects-support';
import { endOpenSessionRPC, openSessionPage } from './live-session-support';
import { setDiceModeRPC } from './puzzles-support';
import { orla, orlaSheet } from './rests-support';
import { callRPC, newSignedInContext, openActionTab, viaTargetList } from './support';
import { secondPlayer } from './theatre-support';
import { waitForEncounterRevision } from './revision-support';

test('o jogador agarra o goblin (o mestre responde), é agarrado por ele e escapa: nunca lê o total do NPC', { tag: ['@RN-34', '@RN-10', '@RN-20'] }, async ({ browser }) => {
  test.setTimeout(180_000);
  const { m, p, campaignId, done } = await rollsTable(browser, 'Agarrão', grog, {}, { Grog: 20, 'Goblin 1': 5, 'Capitão Goblin': 4, 'Goblin 2': 3 });
  try {
    await openSessionPage(p, campaignId);
    await expect(p.getByRole('heading', { name: 'Sua vez, Grog' })).toBeVisible();
    await openActionTab(p, 'Ataques');
    await p.getByRole('button', { name: /Agarrar: escolher o alvo/ }).click();
    const sheet = p.getByRole('dialog');
    await viaTargetList(p, sheet);
    await sheet.getByText('Tenho uma mão livre').click();
    await sheet.locator('label', { hasText: 'Goblin 1' }).click();
    await sheet.getByRole('button', { name: 'Rolar a disputa' }).click();
    await typeD20(sheet, 20);
    await expect(sheet.getByText(/Esperando o mestre/)).toBeVisible();
    // The master answers for the Goblin: the initiator's total is his to read.
    await openSessionPage(m, campaignId);
    const card = m.getByTestId('contest-card');
    await expect(card).toContainText('20 + 5 = 25');
    await card.locator('label', { hasText: 'Atletismo' }).click();
    await typeD20(card, 3);

    // The player reads only the win, never the Goblin's total (RN-20).
    await expect(sheet.getByText('Você venceu a disputa.')).toBeVisible();
    await expect(sheet).toContainText('Goblin 1');
    await expect(sheet).toContainText('Agarrado');
    await expect(sheet).not.toContainText('1d20 (3)');
    await closeSheet(sheet);
    const holds = m.getByTestId('grapples');
    await expect(holds).toContainText('Grog segura o Goblin 1');

    // The master lets the Goblin go; later the Goblin grapples Grog, who chooses the skill and rolls.
    await holds.getByRole('button', { name: 'Soltar Goblin 1' }).click();
    await expect(holds).toBeHidden();
    // The player's end of turn lands first: passing the turns before it would end Grog's turn twice.
    await endTurnOf(p, m, campaignId, 'Grog');
    const enc = await passTurnsToAndWait(m, campaignId, 'Goblin 1', [m, p]);
    await contestRPC(m, 'StartContest', {
      campaignId,
      encounterId: enc.id,
      initiatorId: idOf(enc, 'Goblin 1'),
      targetId: idOf(enc, 'Grog'),
      purpose: 'CONTEST_PURPOSE_GRAPPLE',
      roll: { d20Faces: { faces: [18] } },
    });
    const answer = p.getByRole('dialog');
    await expect(answer).toContainText('Goblin 1 tenta agarrar você');
    // Closed without an answer, "Responder" brings the question back while the master waits.
    await closeSheet(answer);
    const waiting = p.getByTestId('contest-pending');
    await expect(waiting).toContainText('Uma disputa espera a sua resposta.');
    await expect(m.getByTestId('contest-card')).toContainText('Esperando Grog. O jogador está respondendo no celular.');
    await waiting.getByRole('button', { name: 'Responder' }).click();
    await answer.locator('label', { hasText: 'Acrobacia' }).click();
    await typeD20(answer, 2);
    await expect(answer.getByText(/Você perdeu a disputa/)).toBeVisible();
    await expect(answer).not.toContainText('18');
    await closeSheet(answer);

    // Grappled: on her turn the speed is 0 and "Escapar" is the first line of the action; the master answers for the Goblin.
    await passTurnsToAndWait(m, campaignId, 'Grog', [m, p]);
    await expect(p.getByRole('heading', { name: 'Sua vez, Grog' })).toBeVisible();
    await expect(p.getByText('Agarrado').first()).toBeVisible();
    await openActionTab(p, 'Ataques');
    await p.getByRole('button', { name: 'Escapar do agarrão' }).click();
    const escape = p.getByRole('dialog');
    await escape.locator('label', { hasText: 'Acrobacia' }).click();
    await typeD20(escape, 19);
    await expect(escape.getByText(/Esperando o mestre/)).toBeVisible();
    const against = m.getByTestId('contest-card');
    await expect(against).toContainText('Grog tenta escapar');
    await typeD20(against, 2);
    await expect(escape.getByText(/Você se soltou/)).toBeVisible();
    await expect(escape).not.toContainText('1d20 (2)');
    await closeSheet(escape);
    await expect(p.getByText('Agarrado')).toHaveCount(0);
  } finally {
    await done().catch(() => undefined);
  }
});

const orderChip = (p: Page, label: string) => p.getByRole('list', { name: 'Ordem de iniciativa' }).locator('li.chip').filter({ hasText: label });
const orderRow = (m: Page, id: string) => m.locator(`app-order-list li.row[data-combatant="${id}"]`);

/** The shoved goblin stands up from the master's card, and both screens stop saying he is prone. */
async function goblinStandsUp(m: Page, p: Page, goblinId: string) {
  await openOrderRow(m, 'Goblin 1');
  await expect(orderRow(m, goblinId)).toContainText('Derrubado');
  await expect(orderChip(p, 'Goblin 1')).toContainText('Derrubado');
  await openTurn(m);
  await m.getByRole('button', { name: 'Levantar-se' }).click();
  await openOrderRow(m, 'Goblin 1');
  await expect(orderRow(m, goblinId)).not.toContainText('Derrubado');
  await expect(orderChip(p, 'Goblin 1')).not.toContainText('Derrubado');
}

/** A prone Grog stands up from "Outras": half the speed is spent, and both screens stop saying he is prone. */
async function grogStandsUp(m: Page, p: Page, campaignId: string) {
  const now = await getEncounterRPC(m, campaignId);
  const grogId = idOf(now, 'Grog');
  const downed = await combatRPC(m, 'SetCombatantConditions', { campaignId, encounterId: now.id, combatantId: grogId, conditions: { keys: ['condition:prone'] } });
  await waitForEncounterRevision([m, p], downed);
  await openOrderRow(m, 'Grog');
  await expect(orderRow(m, grogId)).toContainText('Derrubado');
  await expect(orderChip(p, 'Grog')).toContainText('Derrubado');
  await expect(p.locator('app-move-row')).toContainText('Restam 9,0 m');
  await openActionTab(p, 'Outras');
  await p.getByRole('button', { name: 'Levantar-se', exact: true }).click();
  await expect(p.locator('app-move-row')).toContainText('Restam 4,5 m');
  await expect(orderRow(m, grogId)).not.toContainText('Derrubado');
  await expect(orderChip(p, 'Grog')).not.toContainText('Derrubado');
}

test('o jogador derruba o goblin com um empurrão e escapa de um agarrão de CD fixa sem ler a CD', { tag: ['@RN-34', '@RN-10', '@RN-20'] }, async ({ browser }) => {
  test.setTimeout(180_000);
  const { m, p, campaignId, done } = await rollsTable(browser, 'Empurrão', grog, {}, { Grog: 20, 'Goblin 1': 5, 'Capitão Goblin': 4, 'Goblin 2': 3 });
  try {
    await openSessionPage(p, campaignId);
    await expect(p.getByRole('heading', { name: 'Sua vez, Grog' })).toBeVisible();
    await openActionTab(p, 'Ataques');
    await p.getByRole('button', { name: /Empurrar: escolher o alvo/ }).click();
    const sheet = p.getByRole('dialog');
    await viaTargetList(p, sheet);
    // A shove needs no free hand (SRD 5.1): the sheet does not ask for one.
    await expect(sheet.getByText('Tenho uma mão livre')).toHaveCount(0);
    await sheet.locator('label', { hasText: 'Goblin 1' }).click();
    await sheet.getByRole('button', { name: 'Rolar a disputa' }).click();
    await typeD20(sheet, 20);
    await openSessionPage(m, campaignId);
    const card = m.getByTestId('contest-card');
    await card.locator('label', { hasText: 'Atletismo' }).click();
    await typeD20(card, 2);

    // The winner chooses what the shove does; the push is the server's square.
    await expect(sheet.getByText('Você venceu a disputa.')).toBeVisible();
    await sheet.locator('label', { hasText: 'Derrubar' }).click();
    await sheet.getByRole('button', { name: 'Confirmar' }).click();
    await expect(sheet.getByRole('button', { name: 'Confirmar' })).toBeHidden();
    await expect(sheet).not.toContainText('1d20 (2)');
    await closeSheet(sheet);

    // A grapple with a fixed escape DC (an attack of the creature): the player reads her own total and the result, never the DC.
    // The player's end of turn lands first: passing the turns before it would end Grog's turn twice.
    await endTurnOf(p, m, campaignId, 'Grog');
    const enc = await passTurnsToAndWait(m, campaignId, 'Goblin 1', [m, p]);
    await goblinStandsUp(m, p, idOf(enc, 'Goblin 1'));
    await contestRPC(m, 'StartContest', {
      campaignId,
      encounterId: enc.id,
      initiatorId: idOf(enc, 'Goblin 1'),
      targetId: idOf(enc, 'Grog'),
      purpose: 'CONTEST_PURPOSE_GRAPPLE',
      kind: 'CONTEST_KIND_ESCAPE_DC',
      escapeDc: 16,
    });
    await expect(m.getByTestId('grapples')).toContainText('CD de escape 16');
    await passTurnsToAndWait(m, campaignId, 'Grog', [m, p]);
    await openActionTab(p, 'Ataques');
    await p.getByRole('button', { name: 'Escapar do agarrão' }).click();
    const escape = p.getByRole('dialog');
    await escape.locator('label', { hasText: 'Atletismo' }).click();
    await typeD20(escape, 20);
    await expect(escape.getByText('Você escapou.')).toBeVisible();
    await expect(escape).not.toContainText('16');
    await expect(p.locator('body')).not.toContainText(/CD de escape/);
    await closeSheet(escape);
    await grogStandsUp(m, p, campaignId);
  } finally {
    await done().catch(() => undefined);
  }
});

test('a ladina se esconde com a Ação Ardilosa sem ler quem notou, e ajuda um aliado', { tag: ['@RN-34', '@RN-10', '@RN-20'] }, async ({ browser }) => {
  test.setTimeout(180_000);
  const { m, p, campaignId, done } = await alliedTable(browser, 'Esconder', vex, { weaponKeys: ['equipment:shortsword'] }, { Vex: 20, 'Goblin 1': 5, Tavo: 4, 'Goblin 2': 3 });
  try {
    await openSessionPage(p, campaignId);
    await expect(p.getByRole('heading', { name: 'Sua vez, Vex' })).toBeVisible();
    await openActionTab(p, 'Ladino');
    await p.getByRole('button', { name: 'Usar Ação Ardilosa: Esconder' }).click();
    const sheet = p.getByRole('dialog');
    await expect(sheet).toContainText(/Você não se esconde de quem [oa] vê claramente/);
    await typeD20(sheet, 20);
    await expect(sheet.getByText(/Esperando o mestre/)).toBeVisible();

    // The master sees the total against each passive Perception and decides; the player reads one sentence.
    await openSessionPage(m, campaignId);
    const card = m.getByTestId('hide-card');
    await expect(card).toContainText('Percepção passiva');
    await card.getByRole('button', { name: /^Aplicar/ }).click();
    await expect(sheet.getByText(/Você está escondid/)).toBeVisible();
    await expect(sheet).not.toContainText(/Percepção passiva|notou|nota /);
    await closeSheet(sheet);
    await expect(p.getByText(/Escondid/).first()).toBeVisible();
    await expect(p.locator('body')).not.toContainText('Percepção passiva');

    // Help: an ally and a task (the action).
    await openActionTab(p, 'Outras');
    await p.getByRole('button', { name: 'Ajudar', exact: true }).click();
    const help = p.getByRole('dialog');
    await help.locator('label', { hasText: 'Tavo' }).click();
    await help.getByRole('button', { name: 'Continuar' }).click();
    await help.locator('label', { hasText: 'Percepção' }).click();
    await help.getByRole('button', { name: /^Ajudar Tavo/ }).click();
    await expect(help.getByRole('button', { name: /^Ajudar Tavo/ })).toBeHidden();
    await expect(help).toContainText('Você ajudou Tavo. Ele terá vantagem no próximo teste de Percepção.');
    await closeSheet(help);
  } finally {
    await done().catch(() => undefined);
  }
});

test('o teste em grupo é encerrado pelo mestre sem mostrar a CD, e a surpresa marcada aparece só para quem a sofre', { tag: ['@RN-34', '@RN-10', '@RN-20'] }, async ({ browser }) => {
  test.setTimeout(180_000);
  const master = await newSignedInContext(browser, 'Mestre Teste', { viewport: { width: 1280, height: 900 } });
  const player = await newSignedInContext(browser, 'Jogador Teste', { viewport: { width: 390, height: 844 } });
  const m = await master.newPage();
  const p = await player.newPage();
  await m.goto('/');
  await p.goto('/');
  const table = await tableForCombat(m, p, `Grupo ${Date.now()}`, true, true, { build: vex, sheet: { weaponKeys: ['equipment:shortsword'] } });
  const { campaignId } = table;
  try {
    await openSessionPage(m, campaignId);
    await openSessionPage(p, campaignId);

    // The master asks for a Stealth check with a DC he keeps to himself; the player rolls and waits.
    await m.getByRole('button', { name: 'Pedir teste em grupo' }).click();
    const ask = m.getByTestId('group-ask');
    await ask.getByLabel('Teste', { exact: true }).selectOption({ label: 'Furtividade' });
    await ask.getByLabel(/^CD \(/).fill('13');
    await ask.getByRole('button', { name: 'Pedir o teste' }).click();
    // The sheet opens by itself on the player's screen.
    const sheet = p.getByRole('dialog');
    // A party of one: "Todos" is one character, so it is a check of its own (a group needs two or more).
    await expect(sheet).toContainText('O mestre pede um teste de Furtividade.');
    await typeD20(sheet, 15);
    await expect(sheet.getByText(/Esperando o mestre/)).toBeVisible();
    await expect(sheet).not.toContainText(/CD/);

    const open = m.getByTestId('group-open');
    await expect(open).toContainText('1 de 1');
    await expect(open).not.toContainText('Veredito do grupo');
    await open.getByRole('button', { name: 'Encerrar o teste' }).click();
    await expect(sheet.getByTestId('group-wait')).toHaveCount(0);
    await expect(sheet.getByText('O resultado fica com o mestre.')).toBeVisible();
    await expect(p.locator('body')).not.toContainText(/CD 13|CD: 13/);
    await closeSheet(sheet);

    // The combat opens: the master marks who is surprised in the start screen, the player reads only her own state.
    let enc = await startEncounterRPC(m, table, [{ characterId: table.goblinId, count: 2, hidden: false }]);
    await waitForEncounterRevision(m, enc);
    const card = m.getByTestId('surprise-card');
    await expect(card).toContainText('Quem está surpreso?');
    await card.locator('label:has(input[aria-label="Surpreso: Vex"])').click();
    await expect(card.getByLabel('Surpreso: Vex')).toBeChecked();
    for (const c of enc.combatants) {
      enc = await combatRPC(m, 'SubmitInitiative', { campaignId, encounterId: enc.id, combatantId: c.id, d20Face: c.label === 'Vex' ? 20 : 3 });
    }
    for (const [label, [col, row]] of Object.entries({ Vex: [8, 9], 'Goblin 1': [9, 9], 'Goblin 2': [14, 10] })) {
      enc = await combatRPC(m, 'MoveCombatant', { campaignId, encounterId: enc.id, combatantId: idOf(enc, label), col, row });
    }
    await combatRPC(m, 'BeginCombat', { campaignId, encounterId: enc.id });
    await expect(p.getByRole('heading', { name: 'Sua vez, Vex' })).toBeVisible();
    await expect(p.getByText(/Você está surpres[oa] neste turno/)).toBeVisible();
    // Her map shows no movement left, and the master reads the same state in his order and on the turn's card.
    await expect(p.locator('app-move-row')).toContainText('Indisponível');
    await expect(p.locator('app-move-row')).not.toContainText('Restam');
    await openSessionPage(m, campaignId);
    await expect(m.locator('app-order-list').getByText(/^Surpreso/)).toHaveCount(1);
    await expect(m.getByRole('button', { name: 'Agir por Vex' })).toBeDisabled();
    await expect(m.locator('app-act-as-card')).toContainText('Surpreso');
    await expect(p.getByRole('button', { name: 'Passar o turno' })).toBeVisible();
    for (const line of ['Atacar', 'Movimento', 'Ação bônus', 'Reação']) {
      await expect(p.getByText(line, { exact: true }).first()).toBeVisible();
    }
    await expect(p.getByText(/Surpresa/).first()).toBeVisible();
  } finally {
    await endOpenSessionRPC(m, campaignId).catch(() => undefined);
    await master.close();
    await player.close();
  }
});

test('com dados físicos, o teste pedido leva o d4 da Orientação, digitado pelo jogador e, por ele, pelo mestre', { tag: ['@RN-18', '@RN-22', '@RN-34'] }, async ({ browser }) => {
  test.setTimeout(240_000);
  const master = await newSignedInContext(browser, 'Mestre Teste', { viewport: { width: 1280, height: 900 } });
  const player = await newSignedInContext(browser, 'Jogador Teste', { viewport: { width: 390, height: 844 } });
  const m = await master.newPage();
  const p = await player.newPage();
  await m.goto('/');
  await p.goto('/');
  const table = await tableForCombat(m, p, `Orientação ${Date.now()}`);
  const { campaignId, characterId } = table;
  try {
    await setDiceModeRPC(m, campaignId, 'DICE_MODE_PHYSICAL');
    await addCharacterEffectRPC(m, campaignId, 'spell:guidance', [characterId]);
    await openSessionPage(m, campaignId);
    await openSessionPage(p, campaignId);
    const askInvestigation = async () => {
      await m.getByRole('button', { name: 'Pedir teste em grupo' }).click();
      const ask = m.getByTestId('group-ask');
      await ask.getByLabel('Teste', { exact: true }).selectOption({ label: 'Investigação' });
      await ask.getByRole('button', { name: 'Pedir o teste' }).click();
    };

    // The player types the d20; the server says the roll takes one more die, and the field names no effect.
    await askInvestigation();
    const sheet = p.getByRole('dialog');
    const d20 = sheet.getByLabel(/Role 1d20/);
    await d20.fill('11');
    await sheet.getByRole('button', { name: /^Confirmar/ }).click();
    await expect(sheet.getByRole('alert')).toContainText('Esta rolagem leva mais um d4');
    const d4 = sheet.getByLabel('Resultado do d4 (Outra fonte)');
    await expect(d4).toBeVisible();
    await expect(d20).toHaveValue('11');

    // With the field empty nothing is sent.
    await sheet.getByRole('button', { name: /^Confirmar/ }).click();
    await expect(sheet.getByRole('alert')).toContainText('Digite o resultado do d4 antes de confirmar.');
    await d4.fill('3');
    await sheet.getByRole('button', { name: /^Confirmar/ }).click();
    await expect(sheet).toContainText('Orientação +1d4: 3');
    await sheet.getByRole('button', { name: 'Fechar a folha' }).click();
    await expect(sheet).toBeHidden();

    // The master ends that check, gives the Guidance again and rolls the next one for the player.
    const open = m.getByTestId('group-open');
    await open.getByRole('button', { name: 'Encerrar o teste' }).click();
    await expect(open).toBeHidden();
    await addCharacterEffectRPC(m, campaignId, 'spell:guidance', [characterId]);
    await askInvestigation();
    await open.getByRole('button', { name: 'Rolar por Pensantus' }).click();
    await open.getByLabel(/Role 1d20/).fill('9');
    await open.getByRole('button', { name: /^Confirmar/ }).click();
    await expect(open.getByRole('alert')).toContainText('Esta rolagem leva mais um d4');
    await open.getByLabel('Resultado do d4 (Outra fonte)').fill('2');
    await open.getByRole('button', { name: /^Confirmar/ }).click();
    await expect(open).toContainText('Orientação +1d4: 2');
  } finally {
    await endOpenSessionRPC(m, campaignId).catch(() => undefined);
    await master.close();
    await player.close();
  }
});

test('com dados físicos, o mestre rola por um jogador com a Orientação e uma Inspiração de Bardo: a linha fecha sem erro e a pergunta vai para "Perguntas pendentes"', { tag: ['@RN-18', '@RN-22', '@RN-35'] }, async ({ browser }) => {
  test.setTimeout(240_000);
  const master = await newSignedInContext(browser, 'Mestre Teste', { viewport: { width: 1280, height: 900 } });
  const player = await newSignedInContext(browser, 'Jogador Teste', { viewport: { width: 390, height: 844 } });
  const m = await master.newPage();
  const p = await player.newPage();
  let bard: Awaited<ReturnType<typeof secondPlayer>> | undefined;
  await m.goto('/');
  await p.goto('/');
  const table = await tableForCombat(m, p, `Orientação e Inspiração ${Date.now()}`);
  const { campaignId, characterId } = table;
  try {
    bard = await secondPlayer(browser, m, campaignId, orla, orlaSheet);
    const gift = await callRPC(bard.page, 'meurpg.play.v1.ResourceService/GiveBardicInspirationOutside', {
      campaignId,
      targetCharacterId: characterId,
      idempotencyKey: crypto.randomUUID(),
    });
    expect(gift.ok(), await gift.text()).toBeTruthy();
    await setDiceModeRPC(m, campaignId, 'DICE_MODE_PHYSICAL');
    await addCharacterEffectRPC(m, campaignId, 'spell:guidance', [characterId]);
    await openSessionPage(m, campaignId);
    await m.getByRole('button', { name: 'Pedir teste em grupo' }).click();
    await m.getByTestId('group-ask').getByRole('button', { name: 'Pedir o teste' }).click();

    const open = m.getByTestId('group-open');
    await open.getByRole('button', { name: 'Rolar por Pensantus' }).click();
    await open.getByLabel(/Role 1d20/).fill('9');
    await open.getByRole('button', { name: /^Confirmar/ }).click();
    await expect(open.getByRole('alert')).toContainText('Esta rolagem leva mais um d4');
    await open.getByLabel('Resultado do d4 (Outra fonte)').fill('2');
    await open.getByRole('button', { name: /^Confirmar/ }).click();

    // The roll waits for the answer about the die: no error, no form, and the question is where the master answers.
    await expect(open.getByLabel('Resultado do d4 (Outra fonte)')).toBeHidden();
    await expect(open.getByRole('alert')).toHaveCount(0);
    const keep = m.getByRole('region', { name: 'Perguntas pendentes' }).getByRole('button', { name: 'Guardar o dado' });
    await expect(keep).toBeEnabled({ timeout: 30_000 });
    await keep.click();
    await expect(open).toContainText('Orientação +1d4: 2');
  } finally {
    await endOpenSessionRPC(m, campaignId).catch(() => undefined);
    await bard?.close();
    await master.close();
    await player.close();
  }
});
