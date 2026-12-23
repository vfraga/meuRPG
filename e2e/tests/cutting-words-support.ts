import { expect, type Browser, type Locator, type Page } from '@playwright/test';

import { adjustVitalsRPC, combatRPC, getEncounterRPC, passTurnsTo, passTurnsToAndWait } from './combat-support';
import { rollsTable, type RollsTable } from './combat-rolls-support';
import { brisaBard } from './npc-check-support';
import { openSessionPage } from './live-session-support';
import { callRPC } from './support';

// The table of the bard's Cutting Words control (#1524): Brisa (a Lore bard of level 5, "Perguntar: só em ataques") in a running combat
// with the master, the Capitão Goblin and two goblins, one of which (Goblin 1) the master may put on her side. Brisa has the lowest
// initiative, so the combat opens on a goblin's turn and her row is the one of the reaction.

/** What the attack answers: the roll is held for a window before it is made, or it is made and its damage waits. */
export interface RollAnswer {
  roll: { heldForReaction?: boolean };
  pendingDamage?: { id: string };
}

export const BARD_FACES = { Brisa: 1, 'Capitão Goblin': 12, 'Goblin 1': 9, 'Goblin 2': 8 };

export type BardLook = Parameters<typeof rollsTable>[5];

export interface BardTable extends RollsTable {
  encounterId: string;
  /** The id of a combatant of the combat, by its label. */
  id: (label: string) => string;
  /** A creature hits another on its own turn (the turns are ended until it is its turn); the answer is the roll's, held or not. */
  attack: (attacker?: string, target?: string) => Promise<RollAnswer>;
}

/** The table: Brisa beside Goblin 1, which the master puts on her side unless `ally` is false. */
export async function bardTable(browser: Browser, look: BardLook = {}, ally = true): Promise<BardTable> {
  const t = await rollsTable(browser, 'Aliado do bardo', brisaBard, {}, BARD_FACES, look);
  const enc = await getEncounterRPC(t.m, t.campaignId);
  const id = (label: string) => enc.combatants.find((c) => c.label === label)!.id;
  if (ally) {
    await combatRPC(t.m, 'SetCombatantSide', { campaignId: t.campaignId, encounterId: enc.id, combatantId: id('Goblin 1'), side: 'COMBATANT_SIDE_PARTY' });
  }
  // Each attacker stands beside who it hits, within its melee reach: the Capitão beside Goblin 1, Goblin 2 beside Brisa (on 8, 9).
  for (const [label, col, row] of [['Capitão Goblin', 10, 9], ['Goblin 2', 7, 9]] as const) {
    await combatRPC(t.m, 'MoveCombatant', { campaignId: t.campaignId, encounterId: enc.id, combatantId: id(label), col, row, forced: true });
  }
  await openSessionPage(t.p, t.campaignId);
  const attack = async (attacker = 'Goblin 1', target = 'Capitão Goblin'): Promise<RollAnswer> => {
    await passTurnsTo(t.m, t.campaignId, attacker);
    const res = await callRPC(t.m, 'meurpg.play.v1.CombatService/RollAttack', {
      campaignId: t.campaignId,
      encounterId: enc.id,
      attackerId: id(attacker),
      attackKey: 'basic:0',
      targetId: id(target),
      d20Face: 15,
      idempotencyKey: crypto.randomUUID(),
    });
    expect(res.ok(), await res.text()).toBeTruthy();
    return (await res.json()) as RollAnswer;
  };
  return { ...t, encounterId: enc.id, id, attack };
}

/** Brisa's settings through the API, as the control calls them (what the screens read is the same either way); `by` is the page that calls (hers, the player's, unless the master is named). */
export async function setCuttingWords(t: BardTable, change: { ask?: string; allies?: boolean }, by: Page = t.p): Promise<void> {
  const res = await callRPC(by, 'meurpg.characters.v1.CharacterService/SetCuttingWords', { campaignId: t.campaignId, characterId: t.table.characterId, ...change });
  expect(res.ok(), await res.text()).toBeTruthy();
}

/** The bard's player opens the settings from the row and turns the switch on. */
export async function allyRollsOn(p: Page): Promise<void> {
  await p.getByRole('button', { name: 'Ajustes de Palavras de Interrupção' }).click();
  const sheet = p.getByRole('dialog', { name: 'Palavras de Interrupção' });
  const allies = sheet.getByRole('switch', { name: 'Também nas jogadas de aliados' });
  await allies.click();
  await expect(allies).toHaveAttribute('aria-checked', 'true');
  await expect(sheet.getByRole('status')).toContainText('Salvo. Vale a partir da próxima jogada.');
  await sheet.getByRole('button', { name: 'Fechar' }).first().click();
  await expect(sheet).toHaveCount(0);
}

/** The call that answers a reaction window ("Usar" or "Deixar passar"). */
export const ANSWER_REACTION = '**/meurpg.play.v1.CombatService/AnswerReaction';

/**
 * "Deixar passar" on the bard's window, then the wait for the app's own signal: the window closes when the answer comes
 * back, so the test waits for that answer (registered before the click) and only then for the window to be gone. The answer
 * may be as slow as the server makes it: the time it takes is not what the step asserts.
 */
export async function passWindow(p: Page, window: Locator): Promise<void> {
  const answered = p.waitForResponse((res) => res.url().endsWith('CombatService/AnswerReaction'));
  await window.getByRole('button', { name: 'Deixar passar' }).click();
  const res = await answered;
  expect(res.ok(), await res.text()).toBeTruthy();
  await expect(window).toHaveCount(0);
}

/** Brisa dies: down at 0 PV, three failed death saves on her turns, the master confirms. */
export async function cuttingBardDies(t: BardTable): Promise<void> {
  await adjustVitalsRPC(t.m, t.campaignId, t.table.characterId, { hitPointsCurrent: 0 });
  for (let save = 1; save <= 3; save++) {
    await passTurnsTo(t.m, t.campaignId, 'Brisa');
    await combatRPC(t.m, 'RollDeathSave', { campaignId: t.campaignId, encounterId: t.encounterId, combatantId: t.id('Brisa'), d20Face: 5 });
    await passTurnsToAndWait(t.m, t.campaignId, 'Capitão Goblin', t.p);
  }
  await combatRPC(t.m, 'ConfirmDeath', { campaignId: t.campaignId, encounterId: t.encounterId, combatantId: t.id('Brisa') });
}
