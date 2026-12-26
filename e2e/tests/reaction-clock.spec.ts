import { expect, type Browser, type Page } from '@playwright/test';
import { test } from './diagnostics';

import { jumpPastTheWait } from './clock-support';
import { beginAttackCombatRPC, combatRPC, getEncounterRPC, pensantusCasting, tableForCombat } from './combat-support';
import { endOpenSessionRPC, openSessionPage } from './live-session-support';
import { undoFire } from './ready-map-support';
import { waitForEncounterRevision } from './revision-support';
import { callRPC, newSignedInContext } from './support';

// The automatic pass of a player's reaction (RN-31) counts on the server's clock: the age the server sends with the window, so a
// reload, a page that reads the fight again and an undo all count right. Only the page's time can be jumped; the server's 10 s
// mark is waited for by reading the fight until it says `unanswered`. A Shield's pass is no action the log undoes, so the
// undo is told with a player's opportunity attack, whose pass is.

const captainFirst = { 'Capitão Goblin': 20, Pensantus: 15, 'Goblin 1': 5, 'Goblin 2': 4 };
const captainAdjacent: Record<string, [number, number]> = { 'Capitão Goblin': [6, 7], 'Goblin 1': [9, 9], 'Goblin 2': [14, 10] };
const phone = { width: 390, height: 844 };
const shieldName = 'Você foi atingido: usar Escudo Arcano?';

interface ClockTable {
  m: Page;
  p: Page;
  begun: Awaited<ReturnType<typeof beginAttackCombatRPC>>;
  campaignId: string;
  done: () => Promise<void>;
}

/** The Capitão's turn, next to Pensantus. Both screens are phones; the master's clock can be jumped. */
async function clockTable(browser: Browser, name: string): Promise<ClockTable> {
  const master = await newSignedInContext(browser, 'Mestre Teste', { viewport: phone });
  await master.clock.install();
  const player = await newSignedInContext(browser, 'Jogador Teste', { viewport: phone });
  const m = await master.newPage();
  const p = await player.newPage();
  await m.goto('/');
  await p.goto('/');
  const table = await tableForCombat(m, p, `${name} ${Date.now()}`, true, true, { sheet: pensantusCasting });
  const begun = await beginAttackCombatRPC(m, table, captainFirst, captainAdjacent);
  const { campaignId } = table;
  await openSessionPage(m, campaignId);
  await openSessionPage(p, campaignId);
  return {
    m,
    p,
    begun,
    campaignId,
    done: async () => {
      await endOpenSessionRPC(m, campaignId);
      await master.close();
      await player.close();
    },
  };
}

/** The Capitão hits Pensantus with the scimitar: his Escudo asks him. */
async function shieldTable(browser: Browser, name: string): Promise<ClockTable> {
  const t = await clockTable(browser, name);
  const { m, p, begun, campaignId } = t;
  const id = (label: string) => begun.combatants.find((c) => c.label === label)!.id;
  const hit = await callRPC(m, 'meurpg.play.v1.CombatService/RollAttack', {
    campaignId,
    encounterId: begun.id,
    attackerId: id('Capitão Goblin'),
    attackKey: 'equipment:scimitar',
    targetId: id('Pensantus'),
    d20Face: 11,
    idempotencyKey: crypto.randomUUID(),
  });
  expect(hit.ok(), await hit.text()).toBeTruthy();
  await waitForEncounterRevision([m, p], await getEncounterRPC(m, campaignId));
  return t;
}

/** The opportunity offers that wait, as the master reads them. */
async function openOffers(m: Page, campaignId: string): Promise<unknown[]> {
  return ((await getEncounterRPC(m, campaignId)) as unknown as { opportunityOffers?: unknown[] }).opportunityOffers ?? [];
}

/** The open reaction windows the master reads. */
async function openWindows(m: Page, campaignId: string): Promise<{ unanswered?: boolean; status?: string; openMs?: string }[]> {
  const enc = (await getEncounterRPC(m, campaignId)) as unknown as { reactionWindows?: { unanswered?: boolean; status?: string; openMs?: string }[] };
  return (enc.reactionWindows ?? []).filter((w) => w.status === 'REACTION_WINDOW_STATUS_OPEN');
}

/**
 * Waits for the server's 10 s mark on the open window. Two waits on the server's state, since one poll is as long as the mark: first
 * the window's own age (`open_ms`, an int64, a string in the JSON), then the mark.
 */
async function cameToTheMaster(m: Page, campaignId: string): Promise<void> {
  await expect.poll(async () => Number((await openWindows(m, campaignId))[0]?.openMs ?? 0)).toBeGreaterThanOrEqual(5000);
  await expect.poll(async () => (await openWindows(m, campaignId))[0]?.unanswered ?? false).toBe(true);
}

test('a barra do mestre no celular conta e passa depois da marca dos 10 s', { tag: ['@RN-31', '@MR-053'] }, async ({ browser }) => {
  test.setTimeout(240_000);
  const { m, campaignId, done } = await shieldTable(browser, 'Relógio da reação');
  try {
    const bar = m.locator('.phone__bar');
    await expect(bar).toContainText(/Esperando a reação de Pensantus.*passa sozinho em \d+ s/);

    // Past the mark the question is the master's too, and the count goes on: a reload reads the age the server has.
    await cameToTheMaster(m, campaignId);
    await m.reload();
    await expect(m.getByTestId('reaction-unanswered')).toBeVisible();
    await expect(bar).toContainText(/Falta responder por Pensantus.*passa sozinho em (1?\d|20) s/);

    await jumpPastTheWait(m, 31_000);
    await expect.poll(async () => (await openWindows(m, campaignId)).length).toBe(0);
    await expect(m.getByTestId('reaction-unanswered')).toHaveCount(0);
  } finally {
    await done();
  }
});

test('o ataque de oportunidade passa sozinho no celular do mestre, e depois do desfazer conta e passa de novo', { tag: ['@RN-31', '@MR-034'] }, async ({ browser }) => {
  test.setTimeout(240_000);
  const { m, p, begun, campaignId, done } = await clockTable(browser, 'Relógio desfeito');
  try {
    // The Capitão walks out of Pensantus's reach: the offer is Pensantus's player's, and the master's card counts it.
    const captain = begun.combatants.find((c) => c.label === 'Capitão Goblin')!.id;
    const moved = await combatRPC(m, 'MoveCombatant', { campaignId, encounterId: begun.id, combatantId: captain, col: 9, row: 7 });
    await waitForEncounterRevision([m, p], moved);
    const card = m.getByRole('group', { name: 'Ataque de oportunidade de Pensantus' });
    await expect(card).toContainText(/Esperando a reação .*Pensantus.*Passa sozinho em \d+ s/);

    await jumpPastTheWait(m, 31_000);
    await expect.poll(async () => (await openOffers(m, campaignId)).length).toBe(0);
    await expect(card).toHaveCount(0);

    // The pass is undone (`undoFire` takes back the last action, whatever it was): the question is back with a count of its own.
    await undoFire(m, campaignId);
    await expect(card).toContainText(/Passa sozinho em (2\d|30) s/);
    await jumpPastTheWait(m, 31_000);
    await expect.poll(async () => (await openOffers(m, campaignId)).length).toBe(0);
    await expect(card).toHaveCount(0);
  } finally {
    await done();
  }
});

test('o aviso do jogador continua a contagem depois de recarregar', { tag: ['@RN-31'] }, async ({ browser }) => {
  test.setTimeout(240_000);
  const { m, p, campaignId, done } = await shieldTable(browser, 'Relógio recarregado');
  try {
    const prompt = p.getByRole('alertdialog', { name: shieldName });
    await expect(prompt).toContainText(/Se você não responder, passa sozinho em \d+ s\./);
    await cameToTheMaster(m, campaignId);
    await p.reload();
    await expect(prompt).toContainText(/Se você não responder, passa sozinho em (1?\d|20) s\./);
  } finally {
    await done();
  }
});
