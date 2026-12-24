import { expect, type Browser, type Locator, type Page } from '@playwright/test';
import { test } from './diagnostics';
import { summonCannon } from './cannon-support';
import { openOrderRow } from './combat-layout';
import { adjustVitalsRPC, combatRPC, type Encounter, getEncounterRPC } from './combat-support';
import { beginCreatureCombat, floorAt, passTurnsTo, passTurnsToAndWait, tableForCreatureCombat } from './creatures-combat-support';
import { sessionRoute } from './fog-support';
import { endOpenSessionRPC } from './live-session-support';
import { waitForEncounterRevision } from './revision-support';
import { authStatePath, callRPC } from './support';
import { expectScreenPasses } from './a11y-support';

// A free floor square of the cave at least `squares` away from the combatant.
function squareFarFrom(enc: Encounter, label: string, squares: number): { col: number; row: number } {
  const from = enc.combatants.find((c) => c.label === label)!;
  for (let col = 0; col < enc.gridColumns; col++) {
    for (let row = 0; row < enc.gridRows; row++) {
      const away = Math.max(Math.abs(col - (from.col ?? 0)), Math.abs(row - (from.row ?? 0)));
      if (away >= squares && floorAt(col, row) && !enc.combatants.some((c) => (c.col ?? 0) === col && (c.row ?? 0) === row)) {
        return { col, row };
      }
    }
  }
  throw new Error(`no floor square ${squares} away from ${label}`);
}

// On a phone the creature's bar stands above the session's pinned tabs: its button is whole over them and takes the tap.
async function expectBarAboveTabs(page: Page): Promise<void> {
  await page.evaluate(() => window.scrollTo(0, 0));
  const end = page.locator('app-creature-bar').getByRole('button', { name: 'Encerrar turno' });
  const nav = page.getByRole('navigation', { name: 'Seções da sessão' });
  await expect(end).toBeVisible();
  await expect(nav).toBeVisible();
  const [button, tabs] = await Promise.all([end.boundingBox(), nav.boundingBox()]);
  expect(button!.y + button!.height).toBeLessThanOrEqual(tabs!.y);
  const takesTap = await end.evaluate((el) => {
    const r = el.getBoundingClientRect();
    return el.contains(document.elementFromPoint(r.x + r.width / 2, r.y + r.height / 2));
  });
  expect(takesTap, 'the element at the button\'s centre belongs to the button').toBeTruthy();
}

// A creature that acts with its owner's bonus action (#874): the master's "Ordem de iniciativa" with the creature under its
// owner, the owner's tab with the row that opens the creature, the creature's page free and commanded, the master's "Ordem"
// with its row open, the master's offer that asks who left a reach, another player's order (the strip below 1280 px), the master acting for the owner with the warning on
// screen and the notice of the creature at 0 PV, at a phone, a tablet and a computer.
async function scanCommandedScreens(browser: Browser, colorScheme: 'light' | 'dark'): Promise<void> {
  const contexts = await Promise.all(
    (['Mestre Teste', 'Jogador Teste', 'E-mail Não Verificado'] as const).map((user) =>
      browser.newContext({ storageState: authStatePath(user), colorScheme, viewport: { width: 390, height: 844 } }),
    ),
  );
  const [m, p, t] = await Promise.all(contexts.map((c) => c.newPage()));
  let campaignId = '';
  const scanWidths = async (page: Page, screen: string, shown: () => Locator, open?: (width: number) => Promise<void>) => {
    for (const width of [390, 768, 1280]) {
      await page.setViewportSize({ width, height: width < 768 ? 844 : 800 });
      await open?.(width);
      await expect(shown()).toBeVisible();
      await expectScreenPasses(page, `${screen} (${colorScheme}, ${width}px)`);
    }
    await page.setViewportSize({ width: 390, height: 844 });
  };
  try {
    await Promise.all([m.goto('/'), p.goto('/'), t.goto('/')]);
    const table = await tableForCreatureCombat(m, p, t, `Acessibilidade canhão ${Date.now()}`);
    campaignId = table.campaignId;
    await summonCannon(m, p, campaignId, table.heroId);
    await beginCreatureCombat(m, table, { Sálvia: p, Toren: t }, { Sálvia: 20, Toren: 12, 'Capitão Goblin': 5, 'Goblin 1': 4, 'Goblin 2': 3 }, {
      'Canhão': [6, 8],
      'Capitão Goblin': [21, 3],
      'Goblin 1': [18, 5],
      'Goblin 2': [20, 7],
    }, async () => {
      await m.goto(sessionRoute(campaignId));
      await scanWidths(m, 'A iniciativa do mestre, o canhão com a dona', () => m.locator('app-initiative-setup').getByText(/ação bônus de Sálvia/));
    });
    await passTurnsTo(m, campaignId, 'Sálvia');

    await p.goto(sessionRoute(campaignId));
    const tab = p.getByRole('tablist', { name: 'O que você joga' }).getByRole('tab', { name: /Canhão/ });
    await scanWidths(p, 'A aba da dona, a linha que abre o canhão', () => p.getByRole('button', { name: 'Abrir a aba do Canhão' }), async () => {
      await p.getByRole('tab', { name: /^Druida/ }).click();
    });
    await tab.click();
    await expectBarAboveTabs(p);
    await scanWidths(p, 'O canhão livre, na vez do dono', () => p.getByText('Andar ou atacar gasta a sua ação bônus.'));
    await p.getByRole('button', { name: 'Usar Clarão de Aviso: Canhão' }).click();
    await expect(tab).toContainText('Age agora');
    await expect(p.getByText('O Canhão já agiu neste turno.').first()).toBeVisible();
    await scanWidths(p, 'O canhão comandado', () => p.getByRole('heading', { name: 'O Canhão age com a sua ação bônus' }));

    // The cannon took its order: on its owner's turn the master says who left a reach, the owner or the cannon.
    await m.goto(sessionRoute(campaignId));
    await m.getByRole('button', { name: 'Oferecer ataque de oportunidade' }).click();
    await scanWidths(m, 'O mestre diz quem saiu do alcance', () => m.getByRole('radiogroup', { name: 'Quem saiu do alcance?' }));
    await m.getByRole('button', { name: 'Não oferecer' }).click();

    await m.goto(sessionRoute(campaignId));
    const line = () => m.locator('app-order-list').getByRole('listitem').filter({ hasText: 'Age com a ação bônus de Sálvia' });
    await scanWidths(m, 'A ordem do mestre, a linha do canhão aberta', () => line().getByRole('button', { name: /^Condições/ }), async (width) => {
      // From 1280 px the order is a column with no tab: the row opens in the layout that is scanned.
      await expect(m.getByRole('tab', { name: /^Ordem/ })).toBeVisible({ visible: width < 1280 });
      await openOrderRow(m, 'Canhão');
    });

    await t.goto(sessionRoute(campaignId));
    const other = () => t.locator('app-order-strip').getByText('Com Sálvia').or(t.locator('app-order-column').getByText('Age com a ação bônus de Sálvia'));
    await scanWidths(t, 'A ordem de outro jogador, com o canhão', () => other().filter({ visible: true }));

    // The next turn of Sálvia, with the cannon past its 18 m: the master who acts for her is warned, not refused.
    const given = await getEncounterRPC(m, campaignId);
    await combatRPC(m, 'EndTurn', { campaignId, encounterId: given.id, expectedCombatantId: given.currentCombatantId, discardPendingDamage: true });
    const enc = await passTurnsTo(m, campaignId, 'Sálvia');
    const far = squareFarFrom(enc, 'Sálvia', 13);
    const cannonId = enc.combatants.find((c) => c.label === 'Canhão')!.id;
    await combatRPC(m, 'MoveCombatant', { campaignId, encounterId: enc.id, combatantId: cannonId, ...far, forced: true });
    await m.setViewportSize({ width: 390, height: 844 });
    await m.goto(sessionRoute(campaignId));
    await m.getByRole('button', { name: 'Agir por Sálvia' }).click();
    await m.getByRole('tablist', { name: 'O que Sálvia joga' }).getByRole('tab', { name: /Canhão/ }).click();
    await m.getByRole('button', { name: 'Usar Clarão de Aviso: Canhão' }).click();
    await scanWidths(m, 'O mestre age pela dona, com o aviso do canhão', () => m.getByRole('button', { name: 'Fazer mesmo assim' }));

    // The master's hand takes the cannon to 0 PV: its owner, with the page open, is told it left the combat.
    const fallen = await combatRPC(m, 'AdjustCombatantHitPoints', { campaignId, encounterId: enc.id, combatantId: cannonId, idempotencyKey: crypto.randomUUID(), damage: 25 });
    await waitForEncounterRevision(p, fallen);
    await scanWidths(p, 'O canhão a 0 PV, o aviso da dona', () => p.getByText('O Canhão chegou a 0 PV e saiu do combate.'));
    await p.getByRole('button', { name: 'Entendi' }).click();
    await expect(p.getByText('O Canhão chegou a 0 PV e saiu do combate.')).toHaveCount(0);
  } finally {
    if (campaignId) {
      await endOpenSessionRPC(m, campaignId);
    }
    await Promise.all(contexts.map((c) => c.close()));
  }
}

// The keys of the creature's attacks by name, as its owner's turn options give them.
async function attackKeysOf(player: Page, campaignId: string, encounterId: string, combatantId: string): Promise<Record<string, string>> {
  const res = await callRPC(player, 'meurpg.play.v1.CombatService/GetTurnOptions', { campaignId, encounterId, combatantId });
  expect(res.ok(), await res.text()).toBeTruthy();
  const { options } = (await res.json()) as { options: { attacks: { attack: { key: string; namePt: string } }[] } };
  return Object.fromEntries(options.attacks.map((a) => [a.attack.namePt, a.attack.key]));
}

// The last thing done in the combat, undone by the master, as the log's "Desfazer última ação" does.
async function undoLast(master: Page, campaignId: string, encounterId: string): Promise<Encounter> {
  const res = await callRPC(master, 'meurpg.play.v1.CombatService/ListCombatLog', { campaignId, encounterId });
  expect(res.ok(), await res.text()).toBeTruthy();
  return combatRPC(master, 'UndoLastAction', { campaignId, encounterId, expectedEventId: (await res.json()).undoableEventId });
}

// Each state of the commanded creature's page, as its owner reads it (#874): outside the owner's turn, the hit whose damage
// waits, the order the master undid, done for the turn, too far, the bonus action spent elsewhere and the owner at 0 PV.
async function scanCreatureStates(browser: Browser, colorScheme: 'light' | 'dark'): Promise<void> {
  const contexts = await Promise.all(
    (['Mestre Teste', 'Jogador Teste', 'E-mail Não Verificado'] as const).map((user) =>
      browser.newContext({ storageState: authStatePath(user), colorScheme, viewport: { width: 390, height: 844 } }),
    ),
  );
  const [m, p, t] = await Promise.all(contexts.map((c) => c.newPage()));
  const block = p.locator('app-creature-block');
  // The block's own line; the rows under it repeat its reason.
  const why = (text: string | RegExp) => block.locator('p.why').filter({ hasText: text });
  const tab = p.getByRole('tablist', { name: 'O que você joga' }).getByRole('tab', { name: /Canhão/ });
  let campaignId = '';
  const state = async (screen: string, tabWord: string, shown: Locator) => {
    for (const width of [390, 768, 1280]) {
      await p.setViewportSize({ width, height: width < 768 ? 844 : 800 });
      await expect(tab).toContainText(tabWord);
      await expect(shown).toBeVisible();
      await expectScreenPasses(p, `${screen} (${colorScheme}, ${width}px)`);
    }
    await p.setViewportSize({ width: 390, height: 844 });
  };
  try {
    await Promise.all([m.goto('/'), p.goto('/'), t.goto('/')]);
    const table = await tableForCreatureCombat(m, p, t, `Acessibilidade estados do canhão ${Date.now()}`, { extraPreparedSpellKeys: ['spell:healing-word'] });
    campaignId = table.campaignId;
    await summonCannon(m, p, campaignId, table.heroId);
    await beginCreatureCombat(m, table, { Sálvia: p, Toren: t }, { Toren: 20, Sálvia: 12, 'Capitão Goblin': 5, 'Goblin 1': 4, 'Goblin 2': 3 }, {
      'Canhão': [6, 8],
      'Capitão Goblin': [21, 3],
      'Goblin 1': [18, 5],
      'Goblin 2': [20, 7],
    });
    await p.goto(sessionRoute(campaignId));
    await tab.click();
    await expect(block.getByRole('button', { name: 'Usar Clarão de Aviso: Canhão' })).toBeVisible();
    await state('O canhão fora da vez da dona', 'Espera a sua vez', why('Só na sua vez.'));

    let enc = await passTurnsToAndWait(m, campaignId, 'Sálvia', p);
    // A turn of the owner's opens on the owner's own tab.
    await tab.click();
    const id = (label: string) => enc.combatants.find((c) => c.label === label)!.id;
    const cannonId = id('Canhão');
    const keys = await attackKeysOf(p, campaignId, enc.id, cannonId);
    const attack = async (name: string, target: string, d20Face: number) =>
      waitForEncounterRevision(p, await combatRPC(p, 'RollAttack', { campaignId, encounterId: enc.id, attackerId: cannonId, attackKey: keys[name], targetId: id(target), idempotencyKey: crypto.randomUUID(), d20Face }));

    // A natural 20 always hits: the damage is left to roll.
    await attack('Disparo', 'Goblin 1', 20);
    await expect(block.getByRole('button', { name: 'Rolar o dano: Canhão' })).toBeVisible();
    await expect(block.getByText('O Canhão já atacou neste turno.').first()).toBeVisible();
    await state('O canhão acertou e o dano falta', 'Age agora', block.locator('.owed').getByText('Falta rolar o dano do ataque do Canhão.'));

    await waitForEncounterRevision(p, await undoLast(m, campaignId, enc.id));
    await expect(block.getByText('Falta rolar o dano do ataque do Canhão.')).toHaveCount(0);
    await expect(block.getByText('O Canhão já atacou neste turno.')).toHaveCount(0);
    await state('O mestre desfez o ataque do canhão', 'Com o seu bônus', block.locator('.undone').getByText('O mestre desfez o ataque do Canhão: a sua ação bônus voltou.'));

    // The whole movement (25 ft) walked and both attacks of its action spent on a natural 1. The second is a blow, so a goblin
    // stands beside where it stops.
    await combatRPC(p, 'MoveCombatant', { campaignId, encounterId: enc.id, combatantId: cannonId, col: 11, row: 8 });
    await attack('Disparo', 'Goblin 1', 1);
    await combatRPC(m, 'MoveCombatant', { campaignId, encounterId: enc.id, combatantId: id('Goblin 2'), col: 12, row: 8, forced: true });
    await attack('Pancada', 'Goblin 2', 1);
    await state('O canhão que já andou e atacou', 'Já agiu', why('O Canhão já andou e atacou neste turno.'));

    await combatRPC(m, 'EndTurn', { campaignId, encounterId: enc.id, expectedCombatantId: id('Sálvia'), discardPendingDamage: true });
    enc = await passTurnsToAndWait(m, campaignId, 'Sálvia', p);
    await tab.click();
    const forced = (col: number, row: number) =>
      combatRPC(m, 'MoveCombatant', { campaignId, encounterId: enc.id, combatantId: cannonId, col, row, forced: true });
    const far = squareFarFrom(enc, 'Sálvia', 13);
    await forced(far.col, far.row);
    await state('O canhão longe demais', 'Longe demais', why(/Longe\s+demais:\s+ele\s+obedece\s+a\s+até\s+18\s*m\s+de\s+Sálvia\./));
    await forced(11, 8);

    // Palavra Curativa costs the bonus action, so none is left for the creature.
    await waitForEncounterRevision(
      p,
      await combatRPC(p, 'CastSpell', { campaignId, encounterId: enc.id, casterId: id('Sálvia'), spellKey: 'spell:healing-word', slot: { level: 1 }, targets: [{ combatantId: id('Toren') }], idempotencyKey: crypto.randomUUID(), rollInApp: true }),
    );
    await state('O canhão sem a ação bônus', 'Sem ação bônus', why('Ação bônus já usada'));

    await adjustVitalsRPC(m, campaignId, table.heroId, { hitPointsCurrent: 0 });
    await state('O canhão com a dona a 0 PV', 'Sem ação bônus', why('Sálvia não pode agir: o Canhão não recebe ordem.'));
  } finally {
    if (campaignId) {
      await endOpenSessionRPC(m, campaignId);
    }
    await Promise.all(contexts.map((c) => c.close()));
  }
}

for (const [colorScheme, theme] of [['light', 'claro'], ['dark', 'escuro']] as const) {
  test(`os estados da criatura comandada passam no axe e nas conferências de layout no tema ${theme}`, { tag: ['@a11y', '@MR-037'] }, async ({ browser }) => {
    test.setTimeout(360_000);
    await scanCreatureStates(browser, colorScheme);
  });
}

for (const [colorScheme, theme] of [['light', 'claro'], ['dark', 'escuro']] as const) {
  test(`a criatura comandada pela ação bônus passa no axe e nas conferências de layout no tema ${theme}`, { tag: ['@a11y', '@MR-037'] }, async ({ browser }) => {
    test.setTimeout(360_000);
    await scanCommandedScreens(browser, colorScheme);
  });
}
