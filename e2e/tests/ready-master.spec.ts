import { expect, type Browser, type Locator } from '@playwright/test';
import { test } from './diagnostics';
import { attackCombatSquares, beginAttackCombatRPC, combatRPC, getEncounterRPC, passTurnsToAndWait, pensantusCasting, tableForCombat } from './combat-support';
import { endSessionOf } from './feature-use-support';
import { goblinTrigger, readiedOf, readyAttackRPC } from './ready-support';
import { readyMapTable } from './ready-map-support';
import { openSessionPage } from './live-session-support';
import { waitForEncounterRevision } from './revision-support';
import { newSignedInContext } from './support';

/**
 * "Ações preparadas" (#582) through the real stack, the master's side: the row of whoever readied, "⏰ Preparada" in the order, "Disparar" off
 * on the readier's own turn with the reason in the row, and on from the next turn; the fire opens the readier's window, and the row says it.
 */
test('o mestre lê a ação preparada, só a dispara fora da vez de quem preparou e vê a janela aberta', { tag: ['@RN-31', '@RN-22'] }, async ({ browser }) => {
  test.setTimeout(240_000);
  const master = await newSignedInContext(browser, 'Mestre Teste', { viewport: { width: 1280, height: 900 } });
  const player = await newSignedInContext(browser, 'Jogador Teste', { viewport: { width: 1280, height: 900 } });
  const m = await master.newPage();
  const p = await player.newPage();
  let campaignId = '';
  try {
    await m.goto('/');
    await p.goto('/');
    const table = await tableForCombat(m, p, `Preparar mestre ${Date.now()}`, true, true, { sheet: pensantusCasting });
    campaignId = table.campaignId;
    const begun = await beginAttackCombatRPC(m, table, { Pensantus: 20, 'Capitão Goblin': 15, 'Goblin 1': 5, 'Goblin 2': 4 }, attackCombatSquares);
    await openSessionPage(p, campaignId);
    await expect(p.getByRole('heading', { name: 'Sua vez, Pensantus' })).toBeVisible();
    await readyAttackRPC(p, campaignId, begun, 'Pensantus', 'Capitão Goblin');

    await openSessionPage(m, campaignId);
    const fold = m.locator('app-readied-fold');
    await expect(fold.getByRole('button', { name: 'Ações preparadas' })).toBeVisible();
    const row = fold.locator('li.row');
    await expect(row).toContainText('Pensantus · Adaga no Capitão Goblin');
    await expect(row).toContainText(`“${goblinTrigger}”`);
    await expect(m.locator('app-order-list').getByTestId('order-readied')).toHaveText(/Preparada/);

    // On the readier's own turn "Disparar" is off and the row says why.
    await expect(row).toContainText('É a vez de Pensantus: só dispara fora da vez dele.');
    await expect(row.getByRole('button', { name: 'Disparar a ação de Pensantus' })).toHaveAttribute('aria-disabled', 'true');

    // On the next turn it is on; the fire opens the readier's window and the row says so.
    await passTurnsToAndWait(m, campaignId, 'Capitão Goblin', m);
    const fire = row.getByRole('button', { name: 'Disparar a ação de Pensantus' });
    await expect(fire).toBeEnabled();
    await expect(row).not.toContainText('só dispara fora da vez dele');
    await fire.click();
    await expect(row).toContainText('A janela de Pensantus já está aberta: espere a resposta.');
    await expect(fire).toHaveAttribute('aria-disabled', 'true');
    const after = await getEncounterRPC(m, campaignId);
    expect(after.reactionWindows?.map((w) => w.kind)).toContain('REACTION_KIND_READIED');
    expect(after.combatants.map(readiedOf).filter((r) => r !== undefined)).toHaveLength(1);
  } finally {
    await endSessionOf(m, campaignId);
    await master.close();
    await player.close();
  }
});

/**
 * Scrolls what holds the card (the page on a phone, the rail on a laptop) until an edge of the card is `at` pixels under the top of the
 * holder's view, and answers where the edge is then.
 */
async function putCard(card: Locator, edge: 'top' | 'bottom', at: number): Promise<number> {
  return card.evaluate(
    (el, to) => {
      let holder = el.parentElement!;
      while (holder !== document.scrollingElement && !/auto|scroll/.test(getComputedStyle(holder).overflowY)) {
        holder = holder.parentElement!;
      }
      const under = (): number => el.getBoundingClientRect()[to.edge] - (holder === document.scrollingElement ? 0 : holder.getBoundingClientRect().top);
      holder.scrollTop += under() - to.at;
      return Math.round(under());
    },
    { edge, at },
  );
}

/** Where a box starts and ends on the screen. */
async function edges(of: Locator): Promise<{ top: number; bottom: number; x: number; y: number }> {
  const b = (await of.boundingBox())!;
  return { top: b.y, bottom: b.y + b.height, x: b.x + b.width / 2, y: b.y + b.height / 2 };
}

interface Layout {
  readonly width: number;
  readonly height: number;
  /** Which edge of the card is put how far under the top of the view that scrolls it: a bottom above it is a card out of view. */
  readonly edge: 'top' | 'bottom';
  readonly at: number;
  /** The button leaves the pointer when the options come; else it does not move at all. */
  readonly leaves: boolean;
}

/**
 * The creature's card stands above "Disparar" and grows when the turn's first options come. The answer is held between the press and the
 * release. The rule: a press is never lost without a sign. "Disparar" is off, and says so, until the options are in; a press that begins on
 * the waiting button and ends on it once it is on is the master's own, and goes through once. Where the release falls depends on what the
 * screen shows, so each layout is set here by its own scroll: with the short card in view the button moves away from under the
 * pointer; with the whole card above the view the browser keeps the view still, and the button with it.
 * `then` reads what the release did.
 */
async function pressAcrossTheOptions(browser: Browser, on: Layout, then: (after: { fold: Locator; fire: Locator; fired: string[]; off: string | null }) => Promise<void>): Promise<void> {
  const table = await readyMapTable(browser, 'Disparar espera as opções', 'around', { width: on.width, height: on.height, both: true });
  const { m, campaignId, encounter } = table;
  try {
    const fold = m.locator('app-readied-fold');
    const fire = fold.getByRole('button', { name: 'Disparar a ação de Pensantus' });
    const card = m.locator('app-npc-card');
    const cardAttacks = card.locator('app-attack-choice');
    await expect(fire).toBeEnabled();
    await expect(cardAttacks).toBeVisible();
    let release: () => void = () => undefined;
    const gate = new Promise<void>((resolve) => (release = resolve));
    await m.route('**/meurpg.play.v1.CombatService/GetTurnOptions', async (route) => {
      await gate;
      await route.continue();
    });
    const fired: string[] = [];
    m.on('request', (r) => {
      if (r.url().endsWith('/FireReadied')) {
        fired.push(r.url());
      }
    });

    // The next creature's turn, with no options yet: its card is short.
    await waitForEncounterRevision(m, await combatRPC(m, 'EndTurn', { campaignId, encounterId: encounter.id, expectedCombatantId: encounter.currentCombatantId }));
    await expect(m.getByRole('heading', { name: /(Ações|Vez) do Goblin 1/ })).toBeAttached();
    await expect(cardAttacks).toHaveCount(0);

    // The layout, checked before the press: where the card is, and the whole button on the screen.
    expect(await putCard(card, on.edge, on.at)).toBe(on.at);
    await expect(fire).toBeInViewport({ ratio: 1 });
    const before = await edges(fire);
    await m.mouse.move(before.x, before.y);
    await m.mouse.down();
    const off = await fire.getAttribute('aria-disabled');

    // The options come with the mouse still down, and the button is on; the layout, checked again.
    release();
    await expect(cardAttacks).toBeVisible();
    await expect(fire).toBeEnabled();
    const after = await edges(fire);
    expect({ left: after.top > before.bottom, still: Math.round(after.top) === Math.round(before.top) }).toEqual({ left: on.leaves, still: !on.leaves });
    await m.mouse.up();
    await then({ fold, fire, fired, off });
  } finally {
    await table.done();
  }
}

const windowOpen = 'A janela de Pensantus já está aberta: espere a resposta.';
for (const [width, height, at] of [
  [390, 1040, 80],
  [1280, 1040, 12],
] as const) {
  test(`"Disparar" espera as primeiras opções da vez: com o cartão na tela o botão desce, e o toque seguinte é o que dispara, em ${width}`, { tag: ['@RN-31'] }, async ({ browser }) => {
    test.setTimeout(240_000);
    await pressAcrossTheOptions(browser, { width, height, edge: 'top', at, leaves: true }, async ({ fold, fire, fired, off }) => {
      expect({ off, sent: fired.length }).toEqual({ off: 'true', sent: 0 });
      await fire.click();
      await expect(fold).toContainText(windowOpen);
      expect(fired).toHaveLength(1);
    });
  });
}
for (const width of [390, 1280]) {
  test(`"Disparar" espera as primeiras opções da vez: com o cartão acima da tela o botão fica, e o toque dispara uma vez, em ${width}`, { tag: ['@RN-31'] }, async ({ browser }) => {
    test.setTimeout(240_000);
    await pressAcrossTheOptions(browser, { width, height: 700, edge: 'bottom', at: -24, leaves: false }, async ({ fold, fired, off }) => {
      await expect(fold).toContainText(windowOpen);
      expect({ off, sent: fired.length }).toEqual({ off: 'true', sent: 1 });
    });
  });
}
