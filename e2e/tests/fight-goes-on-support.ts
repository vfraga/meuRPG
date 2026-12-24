import { expect, type Browser, type BrowserContextOptions, type Locator, type Page } from '@playwright/test';

import { type CombatTable, type Encounter, attackCombatSquares, beginAttackCombatRPC, brisa, brisaSheet, combatRPC, getEncounterRPC, tableForCombat, toren, torenSheet } from './combat-support';
import { beginCreatureCombat, tableForCreatureCombat, type CreatureCombatTable } from './creatures-combat-support';
import { endOpenSessionRPC, openSessionPage } from './live-session-support';
import { idOf, playRPC, rollDamageRPC } from './offturn-damage-support';
import { goblinTrigger, readiedOf, readyRPC, readySpellRPC } from './ready-support';
import { pendingIdOf, type TakeOutTable } from './take-out-support';
import { secondPlayer } from './theatre-support';
import { newSignedInContext, type CharacterBuild } from './support';
import { castZoneRPC } from './zones-support';

// Setup, through the API, for a fight that never stops and that people come into (#948, #1624, #1625): a damage that waits for its
// player off the turn, and a character that arrives in round 1. What the specs prove is the screens.

export interface FightTable {
  m: Page;
  p: Page;
  table: CombatTable;
  campaignId: string;
  enc: Encounter;
  done: () => Promise<void>;
}

/** A combat on the map with the player's character on turn (Toren unless `character` says another), the captain next. */
export async function fightTable(
  browser: Browser,
  name: string,
  options: BrowserContextOptions = {},
  character: { build: CharacterBuild; sheet: Record<string, unknown> } = { build: toren, sheet: torenSheet },
  goblin: [number, number] = [6, 7],
): Promise<FightTable> {
  const master = await newSignedInContext(browser, 'Mestre Teste', { viewport: { width: 1280, height: 900 }, ...options });
  const player = await newSignedInContext(browser, 'Jogador Teste', { viewport: { width: 390, height: 844 }, ...options });
  const m = await master.newPage();
  const p = await player.newPage();
  await m.goto('/');
  await p.goto('/');
  const table = await tableForCombat(m, p, `${name} ${Date.now()}`, true, false, character);
  const enc = await beginAttackCombatRPC(m, table, { [character.build.name]: 20, 'Capitão Goblin': 15, 'Goblin 1': 5, 'Goblin 2': 3 }, { ...attackCombatSquares, 'Goblin 1': goblin });
  return {
    m,
    p,
    table,
    campaignId: table.campaignId,
    enc,
    done: async () => {
      await endOpenSessionRPC(m, table.campaignId);
      await master.close();
      await player.close();
    },
  };
}

/** Toren's readied attack hits `target` (Goblin 1) on the captain's turn: its damage waits for his player, and no sheet is open. */
export async function readiedHitRPC(t: FightTable, target = idOf(t.enc, 'Goblin 1')): Promise<void> {
  const { m, p, campaignId, enc } = t;
  const who = idOf(enc, 'Toren');
  const scope = { campaignId, encounterId: enc.id };
  const { options } = await playRPC<{ options: { attacks: { attack: { key: string } }[] } }>(p, 'GetTurnOptions', { ...scope, combatantId: who });
  await readyRPC(p, 'ReadyAction', {
    ...scope,
    combatantId: who,
    triggerText: goblinTrigger,
    kind: 'READIED_KIND_ATTACK',
    actionKey: options.attacks[0].attack.key,
    targetCombatantId: target,
  });
  await combatRPC(p, 'EndTurn', { ...scope, expectedCombatantId: who });
  const now = await getEncounterRPC(m, campaignId);
  const readied = now.combatants.find((c) => c.id === who) as unknown as { readied: { id: string } };
  const fired = await readyRPC(m, 'FireReadied', { ...scope, readiedId: readied.readied.id });
  const window = fired.reactionWindows!.find((w) => w.kind === 'REACTION_KIND_READIED')!;
  await combatRPC(p, 'AnswerReaction', { ...scope, windowId: window.id, answer: 'REACTION_CHOICE_USE', typed: 19 });
}

/** A third person with Brisa, a character of the group that is not in the fight (she was made after it began). */
export async function latePlayer(browser: Browser, t: FightTable, options: BrowserContextOptions = {}): ReturnType<typeof secondPlayer> {
  return secondPlayer(browser, t.m, t.campaignId, brisa, brisaSheet, { viewport: { width: 390, height: 844 }, ...options });
}

/** The master brings the character into the running fight. */
export async function joinRPC(t: FightTable, characterId: string): Promise<Encounter> {
  const enc = await combatRPC(t.m, 'AddCombatants', {
    campaignId: t.campaignId,
    encounterId: t.enc.id,
    idempotencyKey: crypto.randomUUID(),
    participants: [{ characterId }],
  });
  expect(enc.combatants.map((c) => c.label)).toContain('Brisa');
  return enc;
}

/** Dalva, a druid of level 3 with Crescer Espinhos prepared. */
export const dalva: CharacterBuild = {
  name: 'Dalva',
  raceKey: 'race:human',
  race: 'Humano',
  classKey: 'class:druid',
  class: 'Druida',
  subclassKey: 'subclass:land',
  subclass: 'Círculo da Terra',
  level: 3,
  background: 'Eremita',
  backgroundSkillKeys: [],
  backgroundSkills: [],
  extraSkillKeys: ['skill:nature', 'skill:perception'],
  extraSkills: [],
  scores: { for: 10, des: 12, con: 14, int: 10, sab: 16, car: 12 },
};
export const dalvaSheet = { preparedSpellKeys: ['spell:spike-growth'] };

/** Where Goblin 1 stands to walk through Dalva's spikes. */
export const nearTheSpikes: [number, number] = [10, 7];

/** Dalva's Crescer Espinhos by the captain, who walks two squares through it on his turn: 4d4 wait for her player. */
export async function spikesRPC(t: FightTable): Promise<void> {
  const { m, p, campaignId, enc } = t;
  const scope = { campaignId, encounterId: enc.id };
  await castZoneRPC(p, scope, idOf(enc, 'Dalva'), 'spell:spike-growth', { col: 12, row: 5 });
  await combatRPC(p, 'EndTurn', { ...scope, expectedCombatantId: idOf(enc, 'Dalva') });
  await combatRPC(m, 'MoveCombatant', { ...scope, combatantId: idOf(enc, 'Capitão Goblin'), col: 13, row: 5 });
}

/** After the captain, Goblin 1 walks one square through the spikes on its own turn (`nearTheSpikes`): 2d4 more wait. */
export async function secondInTheSpikesRPC(t: FightTable): Promise<void> {
  const { m, campaignId, enc } = t;
  const scope = { campaignId, encounterId: enc.id };
  await combatRPC(m, 'EndTurn', { ...scope, expectedCombatantId: idOf(enc, 'Capitão Goblin') });
  await combatRPC(m, 'MoveCombatant', { ...scope, combatantId: idOf(enc, 'Goblin 1'), col: 10, row: 6 });
}

/** Brisa's readied Curar Ferimentos on herself, released on the captain's turn: its healing waits for her player. */
export async function readiedHealingRPC(t: FightTable): Promise<void> {
  const { m, p, campaignId, enc } = t;
  const scope = { campaignId, encounterId: enc.id };
  const who = idOf(enc, 'Brisa');
  const held = await readySpellRPC(p, campaignId, enc, 'Brisa', 'spell:cure-wounds', 1, 'Brisa');
  await combatRPC(p, 'EndTurn', { ...scope, expectedCombatantId: who });
  const fired = await readyRPC(m, 'FireReadied', { ...scope, readiedId: readiedOf(held.combatants.find((c) => c.id === who)!)!.id });
  const window = fired.reactionWindows!.find((w) => w.kind === 'REACTION_KIND_READIED')!;
  await combatRPC(p, 'AnswerReaction', { ...scope, windowId: window.id, answer: 'REACTION_CHOICE_USE' });
}

/** Toren's readied attack hits Brisa, whom the master brought in beside him, and his player rolls it: it waits for the master. */
export async function rolledOnBrisaRPC(browser: Browser, t: FightTable): Promise<() => Promise<void>> {
  const { m, p, campaignId, enc } = t;
  const scope = { campaignId, encounterId: enc.id };
  const late = await latePlayer(browser, t);
  const brisaId = idOf(await joinRPC(t, late.characterId), 'Brisa');
  await combatRPC(m, 'MoveCombatant', { ...scope, combatantId: brisaId, col: 5, row: 8, forced: true });
  await readiedHitRPC(t, brisaId);
  const { pendingDamages } = await playRPC<{ pendingDamages: { id: string }[] }>(p, 'GetTurnOptions', { ...scope, combatantId: idOf(enc, 'Toren') });
  await rollDamageRPC(p, campaignId, enc.id, pendingDamages[0].id);
  return late.close;
}

/** Vex's readied attack with Sneak Attack hits the held goblin on another's turn, and the player types one sum of the dice. */
export async function readiedSneakRPC(t: TakeOutTable): Promise<void> {
  const { m, p, campaignId, encounterId } = t;
  const scope = { campaignId, encounterId };
  const who = t.id('Vex');
  const held = await readyRPC(p, 'ReadyAction', {
    ...scope,
    combatantId: who,
    triggerText: goblinTrigger,
    kind: 'READIED_KIND_ATTACK',
    actionKey: 'equipment:rapier',
    targetCombatantId: t.id('Goblin 1'),
  });
  await combatRPC(p, 'EndTurn', { ...scope, expectedCombatantId: who });
  const fired = await readyRPC(m, 'FireReadied', { ...scope, readiedId: readiedOf(held.combatants.find((c) => c.id === who)!)!.id });
  const window = fired.reactionWindows!.find((w) => w.kind === 'REACTION_KIND_READIED')!;
  await combatRPC(p, 'AnswerReaction', { ...scope, windowId: window.id, answer: 'REACTION_CHOICE_USE', d20Faces: [4, 17] });
  await playRPC(p, 'RollDamage', {
    ...scope,
    pendingDamageId: await pendingIdOf(t),
    idempotencyKey: crypto.randomUUID(),
    typedParts: [{ damageType: 'damage-type:piercing', sum: 12 }],
  });
}

/** The master's "Adicionar combatentes" of the running fight, open and with the group read. */
export async function openAdding(m: Page, campaignId: string): Promise<Locator> {
  await openSessionPage(m, campaignId);
  const order = m.getByRole('tab', { name: /^Ordem/ });
  const add = m.getByRole('button', { name: /^Adicionar/ }).first();
  await expect(order.or(add).first()).toBeVisible();
  if (await order.isVisible()) {
    await order.click(); // below 1024 px the order is a tab
  }
  await add.click();
  const dialog = m.getByRole('dialog');
  await expect(dialog.getByRole('heading', { name: 'Grupo' })).toBeVisible();
  await expect(dialog.getByText('Carregando...')).toHaveCount(0);
  return dialog;
}

/** Sálvia's conjured wolf hits Goblin 1 as a reaction and her concentration ends before the damage is rolled: the wolves are gone and it waits. */
export async function bittenGoblin(browser: Browser, name: string): Promise<Pick<FightTable, 'm' | 'p' | 'campaignId' | 'done'>> {
  const contexts = await Promise.all((['Mestre Teste', 'Jogador Teste', 'E-mail Não Verificado'] as const).map((who) => newSignedInContext(browser, who, { viewport: { width: 1280, height: 900 } })));
  const [m, p, other] = await Promise.all(contexts.map((c) => c.newPage()));
  const close = async () => {
    for (const c of contexts) {
      await c.close();
    }
  };
  let table: CreatureCombatTable;
  try {
    await Promise.all([m, p, other].map((page) => page.goto('/')));
    table = await tableForCreatureCombat(m, p, other, `${name} ${Date.now()}`);
  } catch (err) {
    await close();
    throw err;
  }
  const { campaignId } = table;
  const done = async () => {
    await endOpenSessionRPC(m, campaignId);
    await close();
  };
  try {
    const enc = await beginCreatureCombat(m, table, { Sálvia: p, Toren: other }, { Sálvia: 20, Toren: 13, 'Capitão Goblin': 5, 'Goblin 1': 4, 'Goblin 2': 3 }, { 'Capitão Goblin': [21, 3], 'Goblin 1': [6, 6], 'Goblin 2': [20, 7] });
    const scope = { campaignId, encounterId: enc.id };
    const casterId = idOf(enc, 'Sálvia');
    await playRPC(p, 'CastSpell', {
      ...scope,
      casterId,
      spellKey: 'spell:conjure-animals',
      slot: { level: 3 },
      targets: [],
      d20Face: 8,
      summon: { option: 1, creatureKeys: ['monster:dire-wolf', 'monster:dire-wolf'] },
      idempotencyKey: crypto.randomUUID(),
    });
    const wolfId = idOf(await getEncounterRPC(p, campaignId), 'Lobo atroz 1');
    await combatRPC(m, 'MoveCombatant', { ...scope, combatantId: wolfId, col: 4, row: 6, forced: true }); // its 2 x 2 squares touch the goblin and leave Sálvia and Toren theirs
    await playRPC(m, 'RollAttack', {
      ...scope,
      attackerId: wolfId,
      attackKey: 'monster:dire-wolf#bite',
      targetId: idOf(enc, 'Goblin 1'),
      asReaction: true,
      d20Faces: [18, 3], // Pack Tactics: Toren stands beside the goblin
      idempotencyKey: crypto.randomUUID(),
    });
    await combatRPC(p, 'EndConcentration', { ...scope, combatantId: casterId, idempotencyKey: crypto.randomUUID() });
  } catch (err) {
    await done();
    throw err;
  }
  return { m, p, campaignId, done };
}
