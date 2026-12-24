import { expect, type Page } from '@playwright/test';
import { test } from './diagnostics';

import { combatRPC, endTurnOf, getEncounterRPC, beginAttackCombatRPC, torenSheet, toren } from './combat-support';
import { DRAGON } from './legendary-support';
import { openSessionPage } from './live-session-support';
import { movingTable, tapSquare } from './move-support';
import { idOf, legendaryHitRPC, playRPC, rollDamageRPC } from './offturn-damage-support';
import { goblinTrigger, readyRPC } from './ready-support';
import { beginTheatreRPC, startTheatreRPC, theatreTable } from './theatre-support';

// The damage of a creature's hit on a player's turn (#1623): an opportunity attack, a legendary action and a readied action.
// The master settles it from the card over the player's turn, and the turn then ends.

/** The master applies the attacker's rolled damage from the card over Toren's turn; Toren loses those hit points. */
async function applyOverTheTurn(m: Page, campaignId: string, attacker: string): Promise<void> {
  const card = m.getByTestId('offturn-damages').getByRole('group', { name: `Dano de ${attacker} em Toren` });
  const apply = card.getByRole('button', { name: /^Aplicar \d+ de dano$/ });
  await expect(apply).toBeVisible();
  const amount = Number(/\d+/.exec(await apply.innerText())![0]);
  await expect(m.locator('app-combat-bar').getByText(`Falta aplicar ${amount} de dano de ${attacker}`)).toBeVisible();
  const hitPoints = async () => (await getEncounterRPC(m, campaignId)).combatants.find((c) => c.label === 'Toren')!.hitPointsCurrent!;
  const before = await hitPoints();
  await apply.click();
  await expect.poll(hitPoints).toBe(before - amount);
  await expect(card.getByRole('button', { name: /^Aplicar \d+ de dano$/ })).toHaveCount(0);
}

/** The master answers the offer of `reactor`: attacks, hits with a typed 19, rolls the damage and closes the sheet. */
async function answerAndRoll(m: Page, reactor: string): Promise<void> {
  const offer = m.getByRole('group', { name: `Ataque de oportunidade de ${reactor}` });
  await offer.getByRole('button', { name: /^Atacar com / }).click();
  const sheet = m.getByRole('dialog');
  await sheet.getByRole('button', { name: 'Digitar o resultado' }).click();
  await sheet.getByLabel(/Role 1d20/).fill('19');
  await sheet.getByRole('button', { name: 'Confirmar 19' }).click();
  await sheet.getByRole('button', { name: /^Rolar .+ no app$/ }).click();
  await expect(sheet.getByText('A reação dele foi usada.')).toBeVisible();
  await sheet.getByRole('button', { name: 'Fechar' }).last().click();
  await expect(sheet).toHaveCount(0);
}

test(
  'com mapa, o mestre aplica na vez do jogador o dano do ataque de oportunidade, e a vez se encerra',
  { tag: ['@MR-034', '@RN-21', '@RN-02'] },
  async ({ browser }) => {
    test.setTimeout(240_000);
    const { m, p, campaignId, done } = await movingTable(browser, 'Dano fora da vez', { Toren: 20, 'Capitão Goblin': 15, 'Goblin 1': 5, 'Goblin 2': 4 }, {
      at: { 'Capitão Goblin': [15, 3], 'Goblin 1': [6, 7], 'Goblin 2': [15, 11] },
      character: { build: toren, sheet: torenSheet },
    });
    try {
      await openSessionPage(p, campaignId);
      await openSessionPage(m, campaignId);
      await expect(p.getByRole('heading', { name: 'Sua vez, Toren' })).toBeVisible();
      await p.getByRole('button', { name: 'Mover', exact: true }).click();
      await tapSquare(p, 3, 7);
      await p.getByRole('button', { name: 'Mover para cá' }).click();
      await answerAndRoll(m, 'Goblin 1');
      await applyOverTheTurn(m, campaignId, 'Goblin 1');
      await endTurnOf(p, m, campaignId, 'Toren');
    } finally {
      await done();
    }
  },
);

test(
  'sem mapa, depois de recarregar a página, o mestre ainda aplica o dano do ataque de oportunidade na vez do jogador',
  { tag: ['@MR-025', '@RN-25', '@RN-02'] },
  async ({ browser }) => {
    test.setTimeout(240_000);
    const t = await theatreTable(browser, 'Dano sem mapa');
    const { m, p, table, campaignId } = t;
    try {
      const setup = await startTheatreRPC(m, table, [{ characterId: table.goblinId, count: 1, hidden: false }]);
      const enc = await beginTheatreRPC(m, table, setup, { Toren: 20, Goblin: 5 });
      await openSessionPage(m, campaignId);
      await openSessionPage(p, campaignId);
      await combatRPC(m, 'OfferOpportunity', { campaignId, encounterId: enc.id, moverId: idOf(enc, 'Toren'), reactorId: idOf(enc, 'Goblin') });
      await answerAndRoll(m, 'Goblin');
      await m.reload();
      await applyOverTheTurn(m, campaignId, 'Goblin');
      await endTurnOf(p, m, campaignId, 'Toren');
    } finally {
      await t.done();
    }
  },
);

test(
  'o mestre aplica na vez do jogador o dano de uma ação lendária, e a vez se encerra',
  { tag: ['@MR-013', '@RN-02'] },
  async ({ browser }) => {
    test.setTimeout(240_000);
    const t = await theatreTable(browser, 'Dano lendário');
    const { m, p, table, campaignId } = t;
    try {
      const { enc, pendingDamageId } = await legendaryHitRPC(m, table);
      await rollDamageRPC(m, campaignId, enc.id, pendingDamageId);
      await openSessionPage(m, campaignId);
      await openSessionPage(p, campaignId);
      await applyOverTheTurn(m, campaignId, DRAGON);
      await endTurnOf(p, m, campaignId, 'Toren');
    } finally {
      await t.done();
    }
  },
);

test(
  'o mestre aplica na vez do jogador o dano do ataque preparado de uma criatura, e a vez se encerra',
  { tag: ['@RN-31', '@RN-02'] },
  async ({ browser }) => {
    test.setTimeout(240_000);
    const t = await theatreTable(browser, 'Dano preparado');
    const { m, p, table, campaignId } = t;
    try {
      let enc = await beginAttackCombatRPC(m, table, { 'Goblin 1': 20, Toren: 15, 'Capitão Goblin': 6, 'Goblin 2': 3 }, {
        'Capitão Goblin': [11, 5],
        'Goblin 1': [6, 7],
        'Goblin 2': [14, 10],
      });
      const goblin = idOf(enc, 'Goblin 1');
      const scope = { campaignId, encounterId: enc.id };
      // The goblin readies its attack on its turn, and the master fires it on Toren's.
      const { options } = await playRPC<{ options: { attacks: { attack: { key: string } }[] } }>(m, 'GetTurnOptions', { ...scope, combatantId: goblin });
      await readyRPC(m, 'ReadyAction', { ...scope, combatantId: goblin, triggerText: goblinTrigger, kind: 'READIED_KIND_ATTACK', actionKey: options.attacks[0].attack.key });
      await combatRPC(m, 'EndTurn', { ...scope, expectedCombatantId: goblin });
      enc = await getEncounterRPC(m, campaignId);
      const readied = enc.combatants.find((c) => c.id === goblin) as unknown as { readied: { id: string } };
      const fired = await readyRPC(m, 'FireReadied', { ...scope, readiedId: readied.readied.id });
      const window = fired.reactionWindows!.find((w) => w.kind === 'REACTION_KIND_READIED')!;
      await combatRPC(m, 'AnswerReaction', { ...scope, windowId: window.id, answer: 'REACTION_CHOICE_USE', typed: 18, creatureIds: [idOf(enc, 'Toren')] });
      const { pendingDamages } = await playRPC<{ pendingDamages: { id: string }[] }>(m, 'GetTurnOptions', { ...scope, combatantId: goblin });
      expect(pendingDamages).toHaveLength(1);
      await rollDamageRPC(m, campaignId, enc.id, pendingDamages[0].id);

      await openSessionPage(m, campaignId);
      await openSessionPage(p, campaignId);
      await applyOverTheTurn(m, campaignId, 'Goblin 1');
      await endTurnOf(p, m, campaignId, 'Toren');
    } finally {
      await t.done();
    }
  },
);

test(
  'o mestre rola na vez de outro o dano do ataque preparado de um jogador, com a folha dele fechada',
  { tag: ['@RN-31', '@RN-02'] },
  async ({ browser }) => {
    test.setTimeout(240_000);
    const t = await theatreTable(browser, 'Dano preparado do jogador');
    const { m, p, table, campaignId } = t;
    try {
      let enc = await beginAttackCombatRPC(m, table, { Toren: 20, 'Capitão Goblin': 15, 'Goblin 1': 5, 'Goblin 2': 3 }, {
        'Capitão Goblin': [11, 5],
        'Goblin 1': [6, 7],
        'Goblin 2': [14, 10],
      });
      const toren = idOf(enc, 'Toren');
      const scope = { campaignId, encounterId: enc.id };
      // Toren readies his attack on his turn; the master fires it on the captain's, and his player uses it. The player's page is
      // only opened afterwards: no sheet is up to roll the damage.
      const { options } = await playRPC<{ options: { attacks: { attack: { key: string } }[] } }>(p, 'GetTurnOptions', { ...scope, combatantId: toren });
      await readyRPC(p, 'ReadyAction', {
        ...scope,
        combatantId: toren,
        triggerText: goblinTrigger,
        kind: 'READIED_KIND_ATTACK',
        actionKey: options.attacks[0].attack.key,
        targetCombatantId: idOf(enc, 'Goblin 1'),
      });
      await combatRPC(p, 'EndTurn', { ...scope, expectedCombatantId: toren });
      enc = await getEncounterRPC(m, campaignId);
      const readied = enc.combatants.find((c) => c.id === toren) as unknown as { readied: { id: string } };
      const fired = await readyRPC(m, 'FireReadied', { ...scope, readiedId: readied.readied.id });
      const window = fired.reactionWindows!.find((w) => w.kind === 'REACTION_KIND_READIED')!;
      await combatRPC(p, 'AnswerReaction', { ...scope, windowId: window.id, answer: 'REACTION_CHOICE_USE', typed: 19 });

      await openSessionPage(m, campaignId);
      await openSessionPage(p, campaignId);
      await expect(p.getByRole('dialog')).toHaveCount(0);
      const goblinHitPoints = async () => (await getEncounterRPC(m, campaignId)).combatants.find((c) => c.label === 'Goblin 1')!.hitPointsCurrent!;
      const before = await goblinHitPoints();
      // A goblin takes its damage with the roll: the card has no "Aplicar" for it, and goes away.
      const card = m.getByTestId('offturn-damages').getByRole('group', { name: 'Dano de Toren em Goblin 1' });
      await card.getByRole('button', { name: 'Rolar dano' }).click();
      await expect.poll(goblinHitPoints).toBeLessThan(before);
      await expect(card).toHaveCount(0);
    } finally {
      await t.done();
    }
  },
);
