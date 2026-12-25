import { expect, type Browser, type Page } from '@playwright/test';

import { attackCombatSquares, beginAttackCombatRPC, getEncounterRPC, pensantusCasting, tableForCombat } from './combat-support';
import { grog, rollsTable } from './combat-rolls-support';
import { contestRPC, idOf } from './contests-support';
import { endOpenSessionRPC } from './live-session-support';
import { authStatePath, callRPC, pensantus } from './support';

/** The wizard of these tests: the fixture's sheet under an invented name. */
export const ELOWEN = 'Elowen';

export interface SheetQuestionTable {
  readonly m: Page;
  /** The player's page. */
  readonly p: Page;
  readonly campaignId: string;
  /** The route of the player's own sheet. */
  readonly sheet: string;
  /** The Capitão hits Elowen (15 on the die): "Usar Escudo Arcano?" waits for the player. Returns the damage that waits. */
  readonly hit: () => Promise<string>;
  readonly done: () => Promise<void>;
}

/** A fight where the Capitão acts first, beside Elowen, who can answer a hit with Escudo Arcano. */
export async function sheetQuestionTable(
  browser: Browser,
  name: string,
  viewport: { width: number; height: number },
  colorScheme?: 'light' | 'dark',
): Promise<SheetQuestionTable> {
  const scheme = colorScheme ? { colorScheme } : {};
  const master = await browser.newContext({ storageState: authStatePath('Mestre Teste'), viewport: { width: 1280, height: 900 }, ...scheme });
  const player = await browser.newContext({ storageState: authStatePath('Jogador Teste'), viewport, ...scheme });
  const m = await master.newPage();
  const p = await player.newPage();
  await m.goto('/');
  await p.goto('/');
  const table = await tableForCombat(m, p, `${name} ${Date.now()}`, true, true, { sheet: pensantusCasting, build: { ...pensantus, name: ELOWEN } });
  const { campaignId } = table;
  await beginAttackCombatRPC(
    m,
    table,
    { 'Capitão Goblin': 20, [ELOWEN]: 10, 'Goblin 1': 5, 'Goblin 2': 1 },
    { ...attackCombatSquares, 'Capitão Goblin': [6, 7] },
  );
  return {
    m,
    p,
    campaignId,
    sheet: `/campaigns/${campaignId}/characters/${table.characterId}`,
    hit: async () => {
      const enc = await getEncounterRPC(m, campaignId);
      const id = (label: string) => enc.combatants.find((c) => c.label === label)!.id;
      const res = await callRPC(m, 'meurpg.play.v1.CombatService/RollAttack', {
        campaignId,
        encounterId: enc.id,
        attackerId: id('Capitão Goblin'),
        attackKey: 'equipment:scimitar',
        targetId: id(ELOWEN),
        d20Face: 15,
        idempotencyKey: crypto.randomUUID(),
      });
      expect(res.ok(), await res.text()).toBeTruthy();
      return (await res.json()).pendingDamage.id as string;
    },
    done: async () => {
      await endOpenSessionRPC(m, campaignId);
      await master.close();
      await player.close();
    },
  };
}

/** A fight where Grog acts first, beside Goblin 1: his shove waits for him once the master has answered it. */
export async function shoveSheetTable(browser: Browser, name: string, width: number, colorScheme?: 'light' | 'dark') {
  const { m, p, table, campaignId, done } = await rollsTable(browser, name, grog, {}, { Grog: 20, 'Goblin 1': 5, 'Capitão Goblin': 4, 'Goblin 2': 3 }, { colorScheme, playerWidth: width });
  return {
    m,
    p,
    done,
    sheet: `/campaigns/${campaignId}/characters/${table.characterId}`,
    /** Grog shoves Goblin 1 and wins: the choice "derrubar ou empurrar" now waits for the player. */
    win: async () => {
      const enc = await getEncounterRPC(m, campaignId);
      const started = await contestRPC(p, 'StartContest', {
        campaignId,
        encounterId: enc.id,
        initiatorId: idOf(enc, 'Grog'),
        targetId: idOf(enc, 'Goblin 1'),
        purpose: 'CONTEST_PURPOSE_SHOVE',
        roll: { d20Faces: { faces: [20] } },
      });
      await contestRPC(m, 'RespondContest', {
        campaignId,
        encounterId: enc.id,
        contestId: (started.contest as { id: string }).id,
        skill: 'CONTEST_SKILL_ATHLETICS',
        roll: { d20Faces: { faces: [2] } },
      });
    },
  };
}
