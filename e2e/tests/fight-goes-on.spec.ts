import { expect, type Page } from '@playwright/test';
import { test } from './diagnostics';

import { brisa, brisaSheet, combatRPC, getEncounterRPC, passTurnsTo } from './combat-support';
import { openOrderRow } from './combat-layout';
import { lineOf, messageBoxOf, say } from './conversa-support';
import { bittenGoblin, dalva, dalvaSheet, fightTable, joinRPC, latePlayer, nearTheSpikes, openAdding, readiedHealingRPC, readiedHitRPC, secondInTheSpikesRPC, spikesRPC } from './fight-goes-on-support';
import { openSessionPage } from './live-session-support';
import { waitForEncounterRevision } from './revision-support';
import { tvRoute } from './table-screen-support';

// A damage that waits for its player off the turn (#948, #1624): the turn card says it, its button opens the sheet at the
// damage, and the damage is rolled without anybody's turn stopping.

const hitPointsOf = async (m: Page, campaignId: string, label: string): Promise<number> =>
  (await getEncounterRPC(m, campaignId)).combatants.find((c) => c.label === label)!.hitPointsCurrent!;

test('fora da vez, o jogador rola pelo aviso o dano do ataque preparado', { tag: ['@RN-31', '@RN-02'] }, async ({ browser }) => {
  test.setTimeout(240_000);
  const t = await fightTable(browser, 'Aviso do dano preparado');
  const { m, p, campaignId } = t;
  try {
    await readiedHitRPC(t);
    await openSessionPage(p, campaignId); // after the hit: no sheet is open
    await expect(p.getByRole('dialog')).toHaveCount(0);
    const notice = p.getByTestId('owed-damage');
    await expect(notice).toContainText('Falta rolar o dano');
    await expect(notice).toContainText('Espada longa em Goblin 1');
    const before = await hitPointsOf(m, campaignId, 'Goblin 1');
    await notice.getByRole('button', { name: 'Rolar o dano' }).click();
    const sheet = p.getByRole('dialog');
    await sheet.getByRole('button', { name: /^Rolar .+ no app$/ }).click();
    await expect.poll(() => hitPointsOf(m, campaignId, 'Goblin 1')).toBeLessThan(before);
    await sheet.getByRole('button', { name: 'Fechar' }).last().click();
    await expect(sheet).toHaveCount(0);
    await expect(notice).toHaveCount(0);
    await expect(p.getByRole('heading', { name: 'Vez do Capitão Goblin' })).toBeVisible();
  } finally {
    await t.done();
  }
});

test('fora da vez, a jogadora rola pelo aviso o dano de Crescer Espinhos', { tag: ['@RN-37', '@RN-02'] }, async ({ browser }) => {
  test.setTimeout(240_000);
  const t = await fightTable(browser, 'Aviso dos espinhos', {}, { build: dalva, sheet: dalvaSheet }, nearTheSpikes);
  const { m, p, campaignId } = t;
  try {
    await openSessionPage(p, campaignId);
    await spikesRPC(t);
    const notice = p.getByTestId('owed-damage');
    await expect(notice).toContainText('Crescer Espinhos em Capitão Goblin: 4d4');
    // One notice for the spell, a line for each creature that walked in it.
    await secondInTheSpikesRPC(t);
    await expect(notice).toHaveCount(1);
    await expect(notice).toContainText('Crescer Espinhos em Goblin 1: 2d4');
    const captain = await hitPointsOf(m, campaignId, 'Capitão Goblin');
    const goblin = await hitPointsOf(m, campaignId, 'Goblin 1');
    await notice.getByRole('button', { name: 'Rolar o dano' }).click();
    const sheet = p.getByRole('dialog');
    await sheet.getByRole('button', { name: /^Rolar .+ no app$/ }).click();
    await expect.poll(() => hitPointsOf(m, campaignId, 'Capitão Goblin')).toBeLessThan(captain);
    await expect.poll(() => hitPointsOf(m, campaignId, 'Goblin 1')).toBeLessThan(goblin);
    await sheet.getByRole('button', { name: 'Fechar' }).last().click();
    await expect(sheet).toHaveCount(0);
    await expect(notice).toHaveCount(0);
    await expect(p.getByRole('heading', { name: 'Vez do Goblin 1' })).toBeVisible();
  } finally {
    await t.done();
  }
});

test('fora da vez, a jogadora rola pelo aviso a cura que preparou', { tag: ['@RN-31', '@RN-02'] }, async ({ browser }) => {
  test.setTimeout(240_000);
  const t = await fightTable(browser, 'Aviso da cura', {}, { build: brisa, sheet: brisaSheet });
  const { p, campaignId } = t;
  try {
    await readiedHealingRPC(t);
    await openSessionPage(p, campaignId);
    const notice = p.getByTestId('owed-damage');
    await expect(notice).toContainText('Falta rolar a cura');
    await expect(notice).toContainText('Curar Ferimentos em Brisa');
    await notice.getByRole('button', { name: 'Rolar a cura' }).click();
    const sheet = p.getByRole('dialog');
    await sheet.getByRole('button', { name: /^Rolar .+ no app$/ }).click();
    await sheet.getByRole('button', { name: 'Fechar' }).last().click();
    await expect(notice).toHaveCount(0);
  } finally {
    await t.done();
  }
});

test('o mestre põe no combate em andamento a personagem de quem chegou depois', { tag: ['@RN-19'] }, async ({ browser }) => {
  test.setTimeout(240_000);
  const t = await fightTable(browser, 'Quem chega depois');
  const { m, campaignId } = t;
  const late = await latePlayer(browser, t);
  try {
    const dialog = await openAdding(m, campaignId);
    // Only who is out of the fight is offered, and nobody comes marked.
    await expect(dialog.getByText('Toren', { exact: true })).toHaveCount(0);
    const brisaBox = dialog.getByRole('checkbox', { name: /Brisa/ });
    await expect(brisaBox).not.toBeChecked();
    await expect(dialog.getByText('0 de 1 entra no combate')).toBeVisible();
    await expect(dialog.getByRole('button', { name: 'Adicionar', exact: true })).toHaveAccessibleDescription('Escolha quem entra.');
    await brisaBox.check();
    await dialog.getByRole('button', { name: 'Adicionar 1 personagem' }).click();
    await expect(dialog).toHaveCount(0);
    const enc = await getEncounterRPC(m, campaignId);
    expect(enc.combatants.at(-1)!.label).toBe('Brisa');
    expect(enc.combatants.at(-1)!.initiative).toBeUndefined();
    expect(enc.currentCombatantId).toBe(t.enc.currentCombatantId);
    // She is no longer offered.
    await expect((await openAdding(m, campaignId)).getByText('Nenhum personagem do grupo para entrar.')).toBeVisible();
  } finally {
    await late.close();
    await t.done();
  }
});

test('quem já entrou por outra tela é recusado com o nome, e o diálogo lê o grupo de novo', { tag: ['@RN-19'] }, async ({ browser }) => {
  test.setTimeout(240_000);
  const t = await fightTable(browser, 'Quem já entrou');
  const { m, campaignId } = t;
  const late = await latePlayer(browser, t);
  try {
    const dialog = await openAdding(m, campaignId);
    await dialog.getByRole('checkbox', { name: /Brisa/ }).check();
    await waitForEncounterRevision(m, await joinRPC(t, late.characterId));
    await dialog.getByRole('button', { name: 'Adicionar 1 personagem' }).click();
    await expect(dialog.getByRole('alert')).toHaveText(/Brisa já está no combate\. Nada foi mudado\./);
    await expect(dialog.getByRole('checkbox', { name: /Brisa/ })).toHaveCount(0);
    await expect(dialog.getByText('Nenhum personagem do grupo para entrar.')).toBeVisible();
    await expect(dialog.getByRole('button', { name: 'Adicionar', exact: true })).toBeVisible();
    expect((await getEncounterRPC(m, campaignId)).combatants.filter((c) => c.label === 'Brisa')).toHaveLength(1);
  } finally {
    await late.close();
    await t.done();
  }
});

test('quem chega depois rola na sua página e age quando chega a sua vez, sem a luta parar', { tag: ['@RN-19'] }, async ({ browser }) => {
  test.setTimeout(240_000);
  const t = await fightTable(browser, 'Quem chega rola');
  const { m, campaignId } = t;
  const late = await latePlayer(browser, t);
  const b = late.page;
  try {
    await openSessionPage(b, campaignId);
    await expect(b.getByRole('heading', { name: 'Vez do Toren' })).toBeVisible();
    const title = b.getByRole('heading', { name: 'Role a iniciativa' });
    await expect(title).toHaveCount(0);
    await waitForEncounterRevision(b, await joinRPC(t, late.characterId));
    // The card comes to the open page, before the fight, and takes the focus once.
    await expect(title).toBeFocused();
    await expect(b.getByText('Você entrou no combate')).toBeVisible();
    await expect(b.getByText('A luta continua enquanto você rola.')).toBeVisible();
    const turn = b.getByRole('heading', { name: 'Vez do Toren' });
    expect((await title.boundingBox())!.y).toBeLessThan((await turn.boundingBox())!.y);
    // The turn of another passes while she has not rolled.
    const scope = { campaignId, encounterId: t.enc.id };
    const passed = await combatRPC(m, 'EndTurn', { ...scope, expectedCombatantId: t.enc.currentCombatantId });
    await waitForEncounterRevision(b, passed);
    await expect(b.getByRole('heading', { name: 'Vez do Capitão Goblin' })).toBeVisible();
    // The die on the table: a 10 puts her after the captain, so she still acts in this round.
    await b.getByRole('button', { name: 'Digitar o resultado' }).click();
    await b.getByLabel(/Role 1d20 para a iniciativa/).fill('10');
    await b.getByRole('button', { name: /^Confirmar/ }).click();
    await expect(title).toHaveCount(0);
    const brisaNow = (await getEncounterRPC(m, campaignId)).combatants.find((c) => c.label === 'Brisa')!;
    const when = b.getByTestId('first-turn');
    await expect(when).toContainText(`Iniciativa ${brisaNow.initiative}. Você age nesta rodada.`);
    const enc = await passTurnsTo(m, campaignId, 'Brisa');
    expect(enc.round).toBe(1);
    await waitForEncounterRevision(b, enc);
    await expect(b.getByRole('heading', { name: 'Sua vez, Brisa' })).toBeVisible();
    await expect(when).toHaveCount(0);
  } finally {
    await late.close();
    await t.done();
  }
});

test('quando a resposta se perde, "Adicionar" de novo não põe ninguém duas vezes', { tag: ['@RN-19'] }, async ({ browser }) => {
  test.setTimeout(240_000);
  const t = await fightTable(browser, 'Resposta perdida');
  const { m, campaignId } = t;
  const late = await latePlayer(browser, t);
  try {
    const dialog = await openAdding(m, campaignId);
    await dialog.getByRole('checkbox', { name: /Brisa/ }).check();
    // The server does it, and its answer never comes back.
    await m.route('**/meurpg.play.v1.CombatService/AddCombatants', async (route) => {
      await route.fetch();
      await route.abort('connectionreset');
    }, { times: 1 });
    await dialog.getByRole('button', { name: 'Adicionar 1 personagem' }).click();
    await expect(dialog.getByRole('alert')).toBeVisible();
    // The master changes the choice before trying again: one goblin more.
    await dialog.locator('app-npc-row').first().getByRole('button', { name: /Mais|Aumentar|Adicionar/ }).click();
    await dialog.getByRole('button', { name: 'Adicionar 2 combatentes' }).click();
    await expect(dialog).toHaveCount(0);
    const labels = (await getEncounterRPC(m, campaignId)).combatants.map((c) => c.label);
    expect(labels.filter((l) => l === 'Brisa')).toHaveLength(1);
    expect(labels).toHaveLength(t.enc.combatants.length + 2);
  } finally {
    await late.close();
    await t.done();
  }
});

test('quem está na conversa vê que precisa rolar, e o que escreve não perde o foco', { tag: ['@RN-19'] }, async ({ browser }) => {
  test.setTimeout(240_000);
  const t = await fightTable(browser, 'Quem chega na conversa');
  const { m, campaignId } = t;
  const late = await latePlayer(browser, t, { viewport: { width: 1280, height: 800 } });
  const b = late.page;
  try {
    await openSessionPage(b, campaignId);
    // The scene is drawn until the fight is read, and the fight's rail opens on "Ações".
    await expect(b.getByRole('heading', { name: 'Vez do Toren' })).toBeVisible();
    await b.getByRole('tab', { name: /^Conversa/ }).click();
    for (let i = 1; i <= 12; i++) {
      await say(b, `Brisa chega pela trilha, passo ${i}`);
      await expect(lineOf(b, `passo ${i}`).last()).toBeVisible();
    }
    await messageBoxOf(b).fill('Cheguei a');
    await waitForEncounterRevision(b, await joinRPC(t, late.characterId));
    const title = b.getByRole('heading', { name: 'Role a iniciativa' });
    await expect(title).toBeInViewport({ ratio: 1 });
    await expect(b.getByRole('button', { name: 'Rolar no app' })).toBeInViewport({ ratio: 1 });
    await expect(messageBoxOf(b)).toBeFocused();
    await expect(messageBoxOf(b)).toHaveValue('Cheguei a');
    await b.keyboard.type(' tempo');
    await b.keyboard.press('Enter');
    await expect(title).toBeInViewport({ ratio: 1 });
    await b.getByRole('button', { name: 'Rolar no app' }).click();
    await expect(title).toHaveCount(0);
    expect((await getEncounterRPC(m, campaignId)).combatants.find((c) => c.label === 'Brisa')!.initiative).toBeDefined();
  } finally {
    await late.close();
    await t.done();
  }
});

test('o mestre vê quem falta rolar no fim da ordem e digita por ela, e a mesa vê que ela espera', { tag: ['@RN-19', '@RN-20'] }, async ({ browser }) => {
  test.setTimeout(240_000);
  const t = await fightTable(browser, 'Falta a iniciativa');
  const { m, p, campaignId } = t;
  const late = await latePlayer(browser, t);
  const tv = await m.context().newPage();
  try {
    await joinRPC(t, late.characterId);
    await Promise.all([openSessionPage(m, campaignId), openSessionPage(p, campaignId), openSessionPage(late.page, campaignId), tv.goto(tvRoute(campaignId))]);
    const row = m.locator('app-order-list').getByRole('listitem').last();
    await expect(row).toContainText('Brisa');
    await expect(row).toContainText('Falta a iniciativa');
    const waits = [p, tv].map((page) => page.getByText('Esperando a iniciativa'));
    for (const wait of waits) {
      await expect(wait).toHaveCount(1); // hers alone: a goblin's number is not read, and its row says nothing of it
    }
    await openOrderRow(m, 'Brisa');
    await expect(row.getByRole('button', { name: 'Rolar por Brisa' })).toBeVisible();
    const type = row.getByRole('button', { name: 'Digitar pelo jogador' });
    await type.click();
    await row.getByRole('button', { name: 'Cancelar' }).click();
    await expect(type).toBeFocused();
    await type.click();
    await row.getByRole('textbox').fill('10');
    await row.getByRole('button', { name: 'Salvar' }).click();
    await expect(m.locator('app-order-list').getByText('Falta a iniciativa')).toHaveCount(0);
    await expect(m.locator('app-order-list').getByRole('button', { name: /^Brisa/, expanded: true })).toBeFocused();
    const enc = await getEncounterRPC(m, campaignId);
    const brisaNow = enc.combatants.find((c) => c.label === 'Brisa')!;
    await expect(m.locator('app-order-list')).toContainText(`Inic. ${brisaNow.initiative}`);
    await expect(m.getByRole('button', { name: 'Rolar por Brisa' })).toHaveCount(0);
    for (const wait of waits) {
      await expect(wait).toHaveCount(0);
    }
    await expect(late.page.getByTestId('first-turn')).toContainText('Você age nesta rodada.');
  } finally {
    await late.close();
    await t.done();
  }
});

test('o dano da criatura conjurada que já saiu do combate é rolado pela jogadora dela', { tag: ['@MR-037', '@RN-02'] }, async ({ browser }) => {
  test.setTimeout(240_000);
  const t = await bittenGoblin(browser, 'Dano de quem saiu');
  const { m, p, campaignId } = t;
  try {
    await openSessionPage(p, campaignId);
    await expect(p.getByRole('dialog')).toHaveCount(0);
    const notice = p.getByTestId('owed-damage');
    await expect(notice).toContainText('Falta rolar o dano');
    await expect(notice).toContainText('Goblin 1');
    const before = await hitPointsOf(m, campaignId, 'Goblin 1');
    await notice.getByRole('button', { name: 'Rolar o dano' }).click();
    const sheet = p.getByRole('dialog');
    await sheet.getByRole('button', { name: /^Rolar .+ no app$/ }).click();
    await expect.poll(() => hitPointsOf(m, campaignId, 'Goblin 1')).toBeLessThan(before);
    await sheet.getByRole('button', { name: 'Fechar' }).last().click();
    await expect(sheet).toHaveCount(0);
    await expect(notice).toHaveCount(0);
  } finally {
    await t.done();
  }
});
