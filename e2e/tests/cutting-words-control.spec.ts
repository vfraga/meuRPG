import { expect, type Page } from '@playwright/test';
import { test } from './diagnostics';

import { combatRPC, getEncounterRPC } from './combat-support';
import { rollsTable, type RollsTable } from './combat-rolls-support';
import { brisaBard } from './npc-check-support';
import { openSessionPage } from './live-session-support';
import { callRPC } from './support';

// The bard's switch "Também nas jogadas de aliados" (#1524): the bard's player turns it on in the settings of the row, and an ally
// of the bard (a creature the master put on the players' side) rolls an attack: the roll waits for the bard's window. Off, it does not (RN-31).

/** What the attack answers: the roll is held for a window before it is made, or it is made and its damage waits. */
interface RollAnswer {
  roll: { heldForReaction?: boolean };
  pendingDamage?: { id: string };
}

const faces = { Brisa: 1, 'Capitão Goblin': 12, 'Goblin 1': 9, 'Goblin 2': 8 };

/** The table: Brisa (a Lore bard, "Perguntar: só em ataques") beside Goblin 1, which the master puts on her side. */
async function bardTable(browser: Parameters<typeof rollsTable>[0]): Promise<RollsTable & { encounterId: string; attack: () => Promise<RollAnswer> }> {
  const t = await rollsTable(browser, 'Aliado do bardo', brisaBard, {}, faces);
  const enc = await getEncounterRPC(t.m, t.campaignId);
  const id = (label: string) => enc.combatants.find((c) => c.label === label)!.id;
  await combatRPC(t.m, 'SetCombatantSide', { campaignId: t.campaignId, encounterId: enc.id, combatantId: id('Goblin 1'), side: 'COMBATANT_SIDE_PARTY' });
  await openSessionPage(t.p, t.campaignId);
  // The ally hits the Capitão as a reaction (so it works off its turn); the answer is the roll's, held or not.
  const attack = async (): Promise<RollAnswer> => {
    const res = await callRPC(t.m, 'meurpg.play.v1.CombatService/RollAttack', {
      campaignId: t.campaignId,
      encounterId: enc.id,
      attackerId: id('Goblin 1'),
      attackKey: 'basic:0',
      targetId: id('Capitão Goblin'),
      d20Face: 15,
      asReaction: true,
      idempotencyKey: crypto.randomUUID(),
    });
    expect(res.ok(), await res.text()).toBeTruthy();
    return (await res.json()) as RollAnswer;
  };
  return { ...t, encounterId: enc.id, attack };
}

/** The bard's player opens the settings from the row and turns the switch on. */
async function allyRollsOn(p: Page): Promise<void> {
  await p.getByRole('button', { name: 'Ajustes de Palavras de Interrupção' }).click();
  const sheet = p.getByRole('dialog', { name: 'Palavras de Interrupção' });
  const allies = sheet.getByRole('switch', { name: 'Também nas jogadas de aliados' });
  await allies.click();
  await expect(allies).toHaveAttribute('aria-checked', 'true');
  await expect(sheet.getByRole('status')).toContainText('Salvo. Vale a partir da próxima jogada.');
  await sheet.getByRole('button', { name: 'Fechar' }).first().click();
  await expect(sheet).toHaveCount(0);
}

test(
  'com a chave "Também nas jogadas de aliados" ligada, o ataque de um aliado do bardo espera a janela dele, que diz "do seu lado"',
  { tag: ['@PM-04', '@RN-31'] },
  async ({ browser }) => {
    test.setTimeout(240_000);
    const t = await bardTable(browser);
    try {
      await allyRollsOn(t.p);
      const answer = await t.attack();
      expect(answer.roll.heldForReaction, 'the roll waits for the bard').toBe(true);
      const window = t.p.getByRole('alertdialog');
      await expect(window).toContainText('do seu lado');
      await window.getByRole('button', { name: 'Deixar passar' }).click();
      await expect(window).toHaveCount(0);
    } finally {
      await t.done();
    }
  },
);

test(
  'com a chave desligada, o ataque de um aliado do bardo não abre janela',
  { tag: ['@PM-04', '@RN-31'] },
  async ({ browser }) => {
    test.setTimeout(240_000);
    const t = await bardTable(browser);
    try {
      const answer = await t.attack();
      expect(answer.roll.heldForReaction, 'the roll does not wait for the bard').toBeUndefined();
      expect(answer.pendingDamage).toBeDefined();
      await expect(t.p.getByRole('alertdialog')).toHaveCount(0);
    } finally {
      await t.done();
    }
  },
);
