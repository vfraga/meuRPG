import { expect, type Page } from '@playwright/test';

import { attackCombatSquares, beginAttackCombatRPC, combatRPC, tableForCombat } from './combat-support';
import { test } from './diagnostics';
import { endOpenSessionRPC, openSessionPage } from './live-session-support';
import { callRPC, newSignedInContext } from './support';

// With "reduce motion" on (the config's setting), a button that turns on has its new colour at once: never the grey of a button that
// is off while it already works, which a person sees and a contrast scan judges (#1538).

/** A call of the combat by the page's person, with its answer. */
async function playRPC<T>(page: Page, method: string, body: Record<string, unknown>): Promise<T> {
  const res = await callRPC(page, `meurpg.play.v1.CombatService/${method}`, body);
  expect(res.ok(), await res.text()).toBeTruthy();
  return (await res.json()) as T;
}

test('com menos movimento, o botão de rolar que volta a valer muda de cor no mesmo instante', { tag: ['@a11y', '@MR-014'] }, async ({ browser }) => {
  test.setTimeout(120_000);
  const master = await newSignedInContext(browser, 'Mestre Teste', { viewport: { width: 1280, height: 900 } });
  const player = await newSignedInContext(browser, 'Jogador Teste');
  const m = await master.newPage();
  const p = await player.newPage();
  await m.goto('/');
  await p.goto('/');
  const table = await tableForCombat(m, p, `Menos movimento ${Date.now()}`, true, true);
  const { campaignId } = table;
  try {
    const enc = await beginAttackCombatRPC(m, table, { 'Capitão Goblin': 20, Pensantus: 15, 'Goblin 1': 5, 'Goblin 2': 4 }, { ...attackCombatSquares, Pensantus: [5, 7], 'Capitão Goblin': [6, 7] });
    const scope = { campaignId, encounterId: enc.id };
    const idOf = (label: string) => enc.combatants.find((c) => c.label === label)!.id;
    const captain = idOf('Capitão Goblin');
    const { options } = await playRPC<{ options: { attacks: { attack: { key: string } }[] } }>(m, 'GetTurnOptions', { ...scope, combatantId: captain });
    // A critical hit waits for no reaction: its damage alone holds the next roll.
    const { pendingDamage } = await playRPC<{ pendingDamage: { id: string } }>(m, 'RollAttack', {
      ...scope,
      attackerId: captain,
      attackKey: options.attacks[0].attack.key,
      targetId: idOf('Pensantus'),
      idempotencyKey: crypto.randomUUID(),
      d20Face: 20,
    });
    await openSessionPage(m, campaignId);
    const roll = m.getByRole('button', { name: 'Rolar ataque' });
    await expect(m.getByText('Role ou aplique o dano do ataque anterior antes de rolar outro.')).toBeVisible();
    await expect(roll).toHaveAttribute('aria-disabled', 'true');
    expect(await m.evaluate(() => matchMedia('(prefers-reduced-motion: reduce)').matches)).toBe(true);

    // Every state the button goes through until it is on: what it says it is and its label's colour, read in the very task that
    // changes it, before the browser draws a frame.
    const watch = await roll.evaluateHandle((button) => {
      const state = () => ({ on: button.getAttribute('aria-disabled') !== 'true', colour: getComputedStyle(button.querySelector('.mdc-button__label')!).color });
      const states = [state()];
      new MutationObserver(() => states.push(state())).observe(button, { attributes: true });
      return states;
    });
    await combatRPC(m, 'DiscardPendingDamage', { ...scope, pendingDamageId: pendingDamage.id, idempotencyKey: crypto.randomUUID() });
    await expect(roll).not.toHaveAttribute('aria-disabled', 'true');
    // The label at rest has the colour of the button that is on.
    const rest = await roll.evaluate((button) => getComputedStyle(button).color);
    await expect(roll.locator('.mdc-button__label')).toHaveCSS('color', rest);
    const states = await watch.jsonValue();
    expect(states[0].on).toBe(false);
    expect(states[0].colour).not.toBe(rest);
    expect(states.filter((s) => s.on).map((s) => s.colour)).toEqual(states.filter((s) => s.on).map(() => rest));
    expect(states.some((s) => s.on)).toBe(true);
  } finally {
    await endOpenSessionRPC(m, campaignId);
    await master.close();
    await player.close();
  }
});
