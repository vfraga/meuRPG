import { expect, type Browser, type Page } from '@playwright/test';
import { test } from './diagnostics';

import { expectScreenPasses } from './a11y-support';
import { pickChoice } from './casting-support';
import { openCombatPanel, openOrderRow } from './combat-layout';
import { beginAttackCombatRPC, combatRPC, getEncounterRPC, passTurnsToAndWait, pensantusAttacks, tableForCombat, type CombatTable } from './combat-support';
import { effectRow, effectsRPC } from './effects-support';
import { endOpenSessionRPC, openSessionPage } from './live-session-support';
import { waitForEncounterRevision } from './revision-support';
import { spellsTellTable } from './spells-tell-support';
import { characterRpcBody, createCharacterRPC, newSignedInContext, openActionTab, pensantus, viaTargetList } from './support';
import { castZoneRPC, moreZonesTable, zoneCard } from './zones-support';

// The screens of the spells that tell the table what they do: the Cego or Surdo pick, the lines of a spell attack, a cast's result with its lines, the
// card of a held creature with how to break free and the zone card's note, the result of Enfeitiçar Pessoa with the effect card of who is charmed
// (in the master's "Efeitos" and on the sheet of a charmed player), and the repeated save of Medo on both sides. Light on a desktop, dark on a phone.

async function scanSheets(browser: Browser, colorScheme: 'light' | 'dark', width: number): Promise<void> {
  const where = `(${colorScheme}, ${width}px)`;
  const t = await spellsTellTable(browser, 'Acessibilidade magias que avisam', width, colorScheme);
  try {
    await openActionTab(t.p, 'Magias');
    await t.p.getByRole('button', { name: 'Conjurar Cegueira/Surdez' }).click();
    const cast = t.p.getByRole('dialog', { name: 'Conjurar Cegueira/Surdez' });
    await viaTargetList(t.p, cast);
    await pickChoice(cast, 'Surdo');
    // The hidden radio stays inside its card: picking one low in the sheet does not scroll the sheet's title away.
    await expect(cast.getByRole('heading', { name: 'Conjurar Cegueira/Surdez' })).toBeInViewport();
    await expectScreenPasses(t.p, `Cegueira/Surdez, Cego ou Surdo ${where}`);
    await cast.getByRole('button', { name: 'Cancelar' }).click();
    await expect(cast).toHaveCount(0);

    await openActionTab(t.p, 'Ataques');
    await t.p.getByRole('button', { name: /^Atacar com Toque Arrepiante/ }).click();
    const attack = t.p.getByRole('dialog', { name: /Atacar com Toque Arrepiante/ });
    await viaTargetList(t.p, attack);
    await attack.locator('label', { hasText: 'Sentinela Frágil' }).click();
    await expect(attack).toContainText('o alvo não recupera PV');
    await expect(attack).toContainText('Se o alvo for morto-vivo');
    await expectScreenPasses(t.p, `Toque Arrepiante, as linhas do ataque ${where}`);
    await attack.getByRole('button', { name: 'Fechar', exact: true }).first().click();
    await expect(attack).toHaveCount(0);

    await openActionTab(t.p, 'Magias');
    await t.p.getByRole('button', { name: 'Conjurar Lentidão' }).click();
    const slow = t.p.getByRole('dialog', { name: 'Conjurar Lentidão' });
    await viaTargetList(t.p, slow);
    await pickChoice(slow, 'Sentinela Frágil');
    await slow.getByRole('button', { name: 'Conjurar Lentidão' }).click();
    await expect(t.p.getByRole('heading', { name: 'Você conjurou Lentidão' })).toBeVisible();
    await expectScreenPasses(t.p, `Lentidão, o resultado com as linhas da magia ${where}`);
  } finally {
    await t.done();
  }
}

async function scanBreakFree(browser: Browser, colorScheme: 'light' | 'dark', width: number): Promise<void> {
  const where = `(${colorScheme}, ${width}px)`;
  const t = await moreZonesTable(browser, 'Acessibilidade soltar-se', [{ label: 'Druida', at: [3, 2], face: 20 }], { width, colorScheme });
  const { m, p, campaignId } = t;
  try {
    const me = (await getEncounterRPC(m, campaignId)).combatants.find((c) => c.label === 'Pensantus')!;
    await openSessionPage(p, campaignId);
    await openSessionPage(m, campaignId);
    await passTurnsToAndWait(m, campaignId, 'Druida', p);
    await castZoneRPC(m, t, t.id('Druida'), 'spell:entangle', { col: me.col ?? 0, row: me.row ?? 0 }, 1);
    const save = p.getByRole('dialog', { name: /^Constrição/ });
    await save.getByRole('button', { name: 'Digitar o resultado' }).click();
    await save.getByLabel(/Resultado do d20/).fill('2');
    await save.getByRole('button', { name: 'Confirmar 2' }).click();
    await expect(save).toContainText('Falhou');
    await save.getByRole('button', { name: 'Fechar', exact: true }).last().click();

    await expect(p.locator('app-effect-cards').filter({ visible: true }).first()).toContainText('Para se soltar: use a ação e faça um teste de Força contra a CD da magia.');
    await expectScreenPasses(p, `O cartão de quem está impedido, como se soltar ${where}`);
    await expect(zoneCard(m, 'Constrição · Druida')).toContainText('impedido; para se soltar');
    await expectScreenPasses(m, `A zona que impede, o mestre ${where}`);
  } finally {
    await t.done();
  }
}

/**
 * A combat on Pensantus's turn, both pages on the session and `width` wide. `combatOf` starts it, so each scan puts its own creatures in it.
 */
async function sessionTable(
  browser: Browser,
  name: string,
  width: number,
  colorScheme: 'light' | 'dark',
  character: Parameters<typeof tableForCombat>[5],
  combatOf: (m: Page, table: CombatTable) => ReturnType<typeof beginAttackCombatRPC>,
) {
  const viewport = { width, height: width >= 768 ? 900 : 844 };
  const master = await newSignedInContext(browser, 'Mestre Teste', { viewport, colorScheme });
  const player = await newSignedInContext(browser, 'Jogador Teste', { viewport, colorScheme });
  const m = await master.newPage();
  const p = await player.newPage();
  await m.goto('/');
  await p.goto('/');
  const table = await tableForCombat(m, p, `${name} ${Date.now()}`, true, true, character);
  const enc = await combatOf(m, table);
  await openSessionPage(m, table.campaignId);
  await openSessionPage(p, table.campaignId);
  return {
    m,
    p,
    campaignId: table.campaignId,
    encounterId: enc.id,
    id: (label: string) => enc.combatants.find((c) => c.label === label)!.id,
    done: async () => {
      await endOpenSessionRPC(m, table.campaignId);
      await master.close();
      await player.close();
    },
  };
}

/** What the card of who is charmed by Enfeitiçar Pessoa says, in the catalog's words. */
const charmTag = 'Quando a magia acabar, saberá que foi enfeitiçado por quem conjurou';

async function scanCharm(browser: Browser, colorScheme: 'light' | 'dark', width: number): Promise<void> {
  const where = `(${colorScheme}, ${width}px)`;
  const sheet = {
    ...pensantusAttacks,
    knownSpellKeys: [...pensantusAttacks.knownSpellKeys, 'spell:charm-person'],
    preparedSpellKeys: [...pensantusAttacks.preparedSpellKeys, 'spell:charm-person'],
  };
  // Level 17 (DC 18): with Wisdom 1 the sentry's best total is 17 (20 - 5, and the wizard's proficiency, +2), so it fails whatever the two d20 say.
  const t = await sessionTable(browser, 'Acessibilidade enfeitiçar', width, colorScheme, { build: { ...pensantus, level: 17 }, sheet }, async (m, table) => {
    const sentry = await createCharacterRPC(
      m,
      table.campaignId,
      characterRpcBody('ENEMY', { ...pensantus, name: 'Sentinela Distraída', scores: { ...pensantus.scores, sab: 1 } }),
    );
    expect(sentry.ok(), await sentry.text()).toBeTruthy();
    return beginAttackCombatRPC(
      m,
      { ...table, captainId: (await sentry.json()).character.id as string },
      { Pensantus: 20, 'Sentinela Distraída': 10, 'Goblin 1': 5, 'Goblin 2': 4, Lobo: 16 },
      { 'Sentinela Distraída': [9, 10], Lobo: [8, 6], 'Goblin 1': [9, 9], 'Goblin 2': [14, 10] },
      [],
      ['monster:wolf'],
    );
  });
  const { m, p, campaignId, encounterId } = t;
  const castCharm = async (page: Page) => {
    await openActionTab(page, 'Magias');
    await page.getByRole('button', { name: 'Conjurar Enfeitiçar Pessoa' }).click();
    const cast = page.getByRole('dialog', { name: 'Conjurar Enfeitiçar Pessoa' });
    await viaTargetList(page, cast);
    await pickChoice(cast, '2º nível');
    await pickChoice(cast, 'Sentinela Distraída');
    await pickChoice(cast, 'Lobo');
    await cast.getByRole('button', { name: 'Conjurar Enfeitiçar Pessoa' }).click();
    const done = page.getByRole('dialog').filter({ has: page.getByRole('heading', { name: 'Você conjurou Enfeitiçar Pessoa' }) });
    await expect(done.getByRole('region', { name: 'Lobo' })).toContainText('Sem efeito');
    return done;
  };
  try {
    // The player reads how each target ended; an NPC's dice never reach a player.
    const mine = await castCharm(p);
    await expect(mine.getByRole('region', { name: 'Sentinela Distraída' })).toContainText('Falhou');
    await expectScreenPasses(p, `Enfeitiçar Pessoa, o resultado de quem conjurou, com Sem efeito ${where}`);
    await mine.getByRole('button', { name: 'Voltar à sua vez' }).click();
    await expect(mine).toHaveCount(0);

    // A round later the master casts it for Pensantus: his result has the two d20 and why.
    await combatRPC(m, 'EndTurn', { campaignId, encounterId, expectedCombatantId: t.id('Pensantus') });
    await passTurnsToAndWait(m, campaignId, 'Pensantus', [m, p]);
    await m.getByRole('button', { name: 'Agir por Pensantus' }).click();
    const done = await castCharm(m);
    const sentry = done.getByRole('region', { name: 'Sentinela Distraída' });
    await expect(sentry.getByRole('group', { name: /vale.*descartado|descartado.*vale/ })).toBeVisible();
    await expect(sentry).toContainText('o alvo está lutando contra o conjurador ou seus aliados');
    await expectScreenPasses(m, `Enfeitiçar Pessoa, o resultado do mestre com os dois d20 ${where}`);
    await done.getByRole('button', { name: 'Voltar à sua vez' }).click();
    await expect(done).toHaveCount(0);
    await m.getByRole('button', { name: 'Voltar ao mestre' }).click();

    await openCombatPanel(m, 'Efeitos');
    const charmed = effectRow(m.getByRole('region', { name: 'Efeitos em jogo' }).filter({ visible: true }), 'Enfeitiçar Pessoa');
    await expect(charmed).toBeVisible();
    await expect(charmed).toContainText(charmTag);
    await expectScreenPasses(m, `O cartão de quem está enfeitiçado, o mestre ${where}`);

    await openOrderRow(m, 'Sentinela Distraída');
    await expect(m.locator('app-order-list .row', { hasText: 'Sentinela Distraída' })).toContainText('Enfeitiçado');
    await expectScreenPasses(m, `A ordem do combate com quem está enfeitiçado, o mestre ${where}`);
  } finally {
    await t.done();
  }
}

/** Medo on `targetId`, cast by `casterId`, added by the master: a save of Wisdom at the end of each of the target's turns. */
async function frighten(m: Page, t: { campaignId: string; encounterId: string }, casterId: string, targetId: string): Promise<void> {
  await effectsRPC(m, 'AddLastingEffect', {
    campaignId: t.campaignId,
    encounterId: t.encounterId,
    catalogKey: 'spell:fear',
    casterId,
    targetIds: [targetId],
    saveDc: 15,
    duration: { kind: 'EFFECT_DURATION_KIND_ROUNDS', rounds: 10 },
    playerVisible: true,
    audience: 'EFFECT_AUDIENCE_ALL',
  });
}

const fight = (m: Page, table: CombatTable) => beginAttackCombatRPC(m, table, { Pensantus: 20, 'Capitão Goblin': 15, 'Goblin 1': 5, 'Goblin 2': 4 });

async function scanCharmedPlayer(browser: Browser, colorScheme: 'light' | 'dark', width: number): Promise<void> {
  const where = `(${colorScheme}, ${width}px)`;
  const t = await sessionTable(browser, 'Acessibilidade enfeitiçado', width, colorScheme, {}, fight);
  const { m, p, campaignId, encounterId } = t;
  try {
    await effectsRPC(m, 'AddLastingEffect', {
      campaignId,
      encounterId,
      catalogKey: 'spell:charm-person',
      casterId: t.id('Capitão Goblin'),
      targetIds: [t.id('Pensantus')],
      duration: { kind: 'EFFECT_DURATION_KIND_ROUNDS', rounds: 600 },
      playerVisible: true,
      audience: 'EFFECT_AUDIENCE_ALL',
    });
    const card = p.locator('app-effect-cards').filter({ visible: true }).getByRole('group', { name: 'Enfeitiçar Pessoa' });
    await expect(card).toBeVisible();
    await expect(card).toContainText(charmTag);
    await expectScreenPasses(p, `O cartão de quem joga e está enfeitiçado ${where}`);
  } finally {
    await t.done();
  }
}

async function scanFearPlayer(browser: Browser, colorScheme: 'light' | 'dark', width: number): Promise<void> {
  const where = `(${colorScheme}, ${width}px)`;
  const t = await sessionTable(browser, 'Acessibilidade medo jogador', width, colorScheme, {}, fight);
  const { m, p } = t;
  try {
    await frighten(m, t, t.id('Capitão Goblin'), t.id('Pensantus'));
    const card = p.locator('app-effect-cards').filter({ visible: true }).first();
    // The player's own card is named after the spell; the condition's word is on the master's order of the fight.
    await expect(card).toContainText('Medo');
    await p.getByRole('button', { name: 'Encerrar turno' }).click();
    // The action of the turn is unspent, so the app asks first.
    await p.getByRole('alertdialog').getByRole('button', { name: 'Encerrar turno' }).click();
    const save = p.getByRole('dialog', { name: /^(Teste de resistência do fim do turno|Fim do seu turno)$/ });
    const skip = save.getByRole('button', { name: 'Vejo quem conjurou: não rolar' });
    await expect(skip).toBeVisible();
    await expect(save.getByRole('button', { name: 'Rolar no app' })).toBeVisible();
    await expect(save.getByRole('button', { name: 'Digitar o resultado' })).toBeVisible();
    await expectScreenPasses(p, `Medo, o teste repetido de quem joga ${where}`);
    await skip.click();
    await expect(save).toHaveCount(0);
    await expect(card).toContainText('Medo');
    await openOrderRow(m, 'Pensantus');
    await expect(m.locator('app-order-list .row', { hasText: 'Pensantus' })).toContainText('Amedrontado');
  } finally {
    await t.done();
  }
}

async function scanFearCreature(browser: Browser, colorScheme: 'light' | 'dark', width: number): Promise<void> {
  const where = `(${colorScheme}, ${width}px)`;
  const t = await sessionTable(browser, 'Acessibilidade medo criatura', width, colorScheme, {}, fight);
  const { m, p, campaignId, encounterId } = t;
  try {
    await frighten(m, t, t.id('Pensantus'), t.id('Goblin 1'));
    await passTurnsToAndWait(m, campaignId, 'Goblin 1', [m, p]);
    await waitForEncounterRevision(m, await combatRPC(m, 'EndTurn', { campaignId, encounterId, expectedCombatantId: t.id('Goblin 1') }));
    const skip = m.getByRole('button', { name: 'Vê quem conjurou: não rola' });
    await expect(skip).toBeVisible();
    await expectScreenPasses(m, `Medo, o teste repetido de uma criatura na fila do mestre ${where}`);
    await skip.click();
    await expect(skip).toHaveCount(0);
    await expect(m.getByRole('alertdialog')).toHaveCount(0);
  } finally {
    await t.done();
  }
}

for (const [scheme, width] of [['light', 1280], ['dark', 390]] as const) {
  const theme = scheme === 'light' ? 'claro' : 'escuro';
  test(`o Cego ou Surdo e as linhas do Toque Arrepiante passam no axe e nas conferências de layout no tema ${theme}, em ${width}px`, { tag: ['@a11y', '@MR-014'] }, async ({ browser }) => {
    test.setTimeout(400_000);
    await scanSheets(browser, scheme, width);
  });
  test(`o cartão de quem pode se soltar passa no axe e nas conferências de layout no tema ${theme}, em ${width}px`, { tag: ['@a11y', '@RN-37'] }, async ({ browser }) => {
    test.setTimeout(400_000);
    await scanBreakFree(browser, scheme, width);
  });
  test(`o resultado do Enfeitiçar Pessoa e o cartão de quem está enfeitiçado passam no axe e nas conferências de layout no tema ${theme}, em ${width}px`, { tag: ['@a11y', '@MR-014'] }, async ({ browser }) => {
    test.setTimeout(400_000);
    await scanCharm(browser, scheme, width);
  });
  test(`o cartão de quem joga e está enfeitiçado passa no axe e nas conferências de layout no tema ${theme}, em ${width}px`, { tag: ['@a11y', '@MR-014', '@RN-22'] }, async ({ browser }) => {
    test.setTimeout(400_000);
    await scanCharmedPlayer(browser, scheme, width);
  });
  test(`o teste repetido do Medo de quem joga passa no axe e nas conferências de layout no tema ${theme}, em ${width}px`, { tag: ['@a11y', '@MR-014', '@RN-22'] }, async ({ browser }) => {
    test.setTimeout(400_000);
    await scanFearPlayer(browser, scheme, width);
  });
  test(`o teste repetido do Medo na fila do mestre passa no axe e nas conferências de layout no tema ${theme}, em ${width}px`, { tag: ['@a11y', '@MR-014', '@RN-22'] }, async ({ browser }) => {
    test.setTimeout(400_000);
    await scanFearCreature(browser, scheme, width);
  });
}
