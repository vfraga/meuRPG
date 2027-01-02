import { expect, type Browser, type BrowserContextOptions, type Locator, type Page } from '@playwright/test';

import { expectScreenPasses } from './a11y-support';
import { combatRPC, getEncounterRPC, tableForCombat, toren, torenSheet } from './combat-support';
import { endOpenSessionRPC } from './live-session-support';
import { openNpcCard } from './npc-spells-support';
import { createCreatureNpcRPC } from './rests-support';
import { newSignedInContext, type CharacterBuild } from './support';
import { beginTheatreRPC, secondPlayer, startTheatreRPC } from './theatre-support';

// One card for one roll of damage (MR-014, RN-02, ADR-0017): an SRD Mage ("Arcanista") casts Bola de Fogo, in a fight without a map,
// on two player's characters, one of them a tiefling, who resists fire. A spec or a picture script stages it here.

export interface OneRoll {
  /** The master's page, on the card of the caster. */
  m: Page;
  campaignId: string;
  /** The card of the roll, before it and after it. */
  card: Locator;
  done: () => Promise<void>;
}

const asmodea: CharacterBuild = { ...toren, name: 'Asmodea', raceKey: 'race:tiefling', race: 'Tiefling' };

/** The cast made and its damage waiting for the roll, with the master's page on it. */
export async function castOnTwo(browser: Browser, options: BrowserContextOptions): Promise<OneRoll> {
  const master = await newSignedInContext(browser, 'Mestre Teste', options);
  const player = await newSignedInContext(browser, 'Jogador Teste', {});
  const m = await master.newPage();
  const p = await player.newPage();
  await m.goto('/');
  await p.goto('/');
  const table = await tableForCombat(m, p, `Um cartão por rolagem ${Date.now()}`, false);
  const { campaignId } = table;
  const second = await secondPlayer(browser, m, campaignId, asmodea, torenSheet);
  await second.close();
  const mage = await createCreatureNpcRPC(m, campaignId, 'monster:mage', 'Arcanista');
  const started = await startTheatreRPC(m, table, [{ characterId: mage, count: 1, hidden: false }]);
  await beginTheatreRPC(m, table, started, { Arcanista: 20, Pensantus: 10, Asmodea: 8 });
  const enc = await getEncounterRPC(m, campaignId);
  const id = (label: string) => enc.combatants.find((c) => c.label === label)!.id;
  await combatRPC(m, 'CastSpell', {
    campaignId,
    encounterId: enc.id,
    casterId: id('Arcanista'),
    spellKey: 'spell:fireball',
    slot: { level: 3 },
    targets: ['Pensantus', 'Asmodea'].map((label) => ({ combatantId: id(label) })),
  });
  await openNpcCard(m, campaignId, 'Arcanista');
  return {
    m,
    campaignId,
    card: m.getByRole('group', { name: /^Dano de fogo: Bola de Fogo/ }),
    done: async () => {
      await endOpenSessionRPC(m, campaignId);
      await master.close();
      await player.close();
    },
  };
}

/** The states of the card of one roll, each through the accessibility check: before the roll, after it, a row's menu open, one done. */
export async function scanOneRoll(browser: Browser, colorScheme: 'light' | 'dark', width: number): Promise<void> {
  const { m, card, done } = await castOnTwo(browser, { viewport: { width, height: width < 768 ? 844 : 900 }, colorScheme });
  const where = `(${colorScheme}, ${width}px)`;
  try {
    await expect(card).toContainText('uma rolagem só, para os 2');
    await expectScreenPasses(m, `Um cartão por rolagem, antes de rolar ${where}`);
    await card.getByRole('button', { name: 'Rolar dano' }).click();
    await expect(card.getByRole('button', { name: 'Aplicar nos 2' })).toBeVisible();
    await expectScreenPasses(m, `Um cartão por rolagem, depois de rolar ${where}`);
    await card.getByRole('button', { name: 'Mais ações para Pensantus' }).click();
    const only = m.getByRole('menuitem', { name: 'Aplicar só em Pensantus' });
    await expect(only).toBeVisible();
    await expectScreenPasses(m, `Um cartão por rolagem, o menu de um alvo ${where}`);
    await only.click();
    await expect(card.getByRole('button', { name: 'Aplicar em Asmodea' })).toBeVisible();
    await expectScreenPasses(m, `Um cartão por rolagem, um alvo feito ${where}`);
  } finally {
    await done();
  }
}
