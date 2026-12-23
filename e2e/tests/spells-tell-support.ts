import { expect, type Browser, type Page } from '@playwright/test';

import { beginAttackCombatRPC, pensantusAttacks, tableForCombat } from './combat-support';
import { openSessionPage } from './live-session-support';
import { characterRpcBody, createCharacterRPC, newSignedInContext, pensantus } from './support';

/** A wizard whose saving throw DC (18) no roll of a creature with Constitution 4 reaches: the save is failed for sure. */
const archmage = { ...pensantus, level: 17 };

/**
 * A combat in which Pensantus, on his turn, holds Cegueira/Surdez, Lentidão and Toque Arrepiante, next to an invented NPC too frail to
 * pass the save ("Sentinela Frágil"). The master and the player are both on the session page.
 */
export async function spellsTellTable(browser: Browser, name: string, width = 1280, colorScheme: 'light' | 'dark' = 'light') {
  const viewport = { width, height: width >= 768 ? 900 : 844 };
  const master = await newSignedInContext(browser, 'Mestre Teste', { viewport, colorScheme });
  const player = await newSignedInContext(browser, 'Jogador Teste', { viewport, colorScheme });
  const m: Page = await master.newPage();
  const p: Page = await player.newPage();
  await m.goto('/');
  await p.goto('/');
  const sheet = {
    ...pensantusAttacks,
    cantripKeys: [...pensantusAttacks.cantripKeys, 'spell:chill-touch'],
    knownSpellKeys: [...pensantusAttacks.knownSpellKeys, 'spell:blindness-deafness', 'spell:slow'],
    preparedSpellKeys: [...pensantusAttacks.preparedSpellKeys, 'spell:blindness-deafness', 'spell:slow'],
  };
  const table = await tableForCombat(m, p, `${name} ${Date.now()}`, true, true, { build: archmage, sheet });
  const frail = await createCharacterRPC(
    m,
    table.campaignId,
    characterRpcBody('ENEMY', { ...pensantus, name: 'Sentinela Frágil', scores: { ...pensantus.scores, con: 3 } }),
  );
  expect(frail.ok(), await frail.text()).toBeTruthy();
  const frailId = (await frail.json()).character.id as string;
  await beginAttackCombatRPC(
    m,
    { ...table, captainId: frailId },
    { Pensantus: 20, 'Sentinela Frágil': 10, 'Goblin 1': 5, 'Goblin 2': 4 },
    { 'Sentinela Frágil': [9, 10], 'Goblin 1': [9, 9], 'Goblin 2': [14, 10] },
  );
  await openSessionPage(m, table.campaignId);
  await openSessionPage(p, table.campaignId);
  return {
    m,
    p,
    done: async () => {
      await master.close();
      await player.close();
    },
  };
}
