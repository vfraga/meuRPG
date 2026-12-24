import { expect, type Page } from '@playwright/test';

import { type CombatTable, type Encounter, attackCombatSquares, beginAttackCombatRPC } from './combat-support';
import { DRAGON } from './legendary-support';
import { callRPC } from './support';

// Setup, through the API, for the damage of a creature on somebody else's turn (#1623): the hit is made here, and what the
// specs prove through the page is the card the master settles it from.

/** Toren first and next to the dragon's tail (4,5 m), the others away from him and off the dragon's 3 x 3 squares. */
const faces: Record<string, number> = { Toren: 20, [DRAGON]: 16, 'Capitão Goblin': 6, 'Goblin 1': 4, 'Goblin 2': 3 };
const squares: Record<string, [number, number]> = { ...attackCombatSquares, 'Goblin 1': [12, 9], [DRAGON]: [8, 7] };

export const idOf = (enc: Encounter, label: string): string => enc.combatants.find((c) => c.label === label)!.id;

/** A call of `CombatService` that answers something other than the combat. */
export async function playRPC<T>(page: Page, method: string, body: object): Promise<T> {
  const res = await callRPC(page, `meurpg.play.v1.CombatService/${method}`, body);
  expect(res.ok(), await res.text()).toBeTruthy();
  return (await res.json()) as T;
}

/**
 * The combat on Toren's turn with an adult red dragon, whose tail (a legendary action) hits him: the damage waits to be rolled.
 * Answers the combat and the pending damage's id.
 */
export async function legendaryHitRPC(master: Page, table: CombatTable): Promise<{ enc: Encounter; pendingDamageId: string }> {
  const enc = await beginAttackCombatRPC(master, table, faces, squares, [], ['monster:adult-red-dragon']);
  const hit = await playRPC<{ pendingDamage: { id: string } }>(master, 'RollAttack', {
    campaignId: table.campaignId,
    encounterId: enc.id,
    attackerId: idOf(enc, DRAGON),
    attackKey: 'basic:2',
    targetId: idOf(enc, 'Toren'),
    legendaryOption: 'tail-attack',
    d20Face: 19,
    idempotencyKey: crypto.randomUUID(),
  });
  return { enc, pendingDamageId: hit.pendingDamage.id };
}

/** The master rolls the damage in the app. */
export async function rollDamageRPC(master: Page, campaignId: string, encounterId: string, pendingDamageId: string): Promise<void> {
  await playRPC(master, 'RollDamage', { campaignId, encounterId, pendingDamageId, rollInApp: true, idempotencyKey: crypto.randomUUID() });
}
