import { expect, type Browser, type Locator, type Page } from '@playwright/test';

import { castSheet, choiceCard, pickChoice, pickSlotRadio } from './casting-support';
import { openMap, masterLog } from './combat-layout';
import { beginAttackCombatRPC, brisa, brisaSheet, combatRPC, getEncounterRPC, passTurnsTo, tableForCombat, type Encounter } from './combat-support';
import { endOpenSessionRPC, openSessionPage } from './live-session-support';
import { createPointRPC, placeTokenRPC } from './maps-support';
import { openSceneRPC } from './scene-support';
import { putOnStageRPC } from './stage-support';
import { callRPC, characterRpcBody, createCharacterRPC, newSignedInContext, openActionTab, pensantus, viaTargetList, type CharacterBuild } from './support';

// What the specs of the master's warning share (MR-014, RN-20): a fight with a map where the rows find a creature that
// breaks a rule, and the steps that reach each screen. The setups go through the API and are legal; each row only picks
// the one thing that is out of the rules. Brisa is the player's cleric, whom the master acts for ("Agir por Brisa").
// The SRD creatures: a Wight (longsword, Multiattack), a Mummy (Dreadful Glare, within 60 ft) and a Frost Giant (Huge).

export const brisaCaster: CharacterBuild = { ...brisa, level: 5 };
export const brisaCasterSheet = { ...brisaSheet, preparedSpellKeys: ['spell:bane', 'spell:cure-wounds', 'spell:revivify'] };

export interface WarningTable {
  m: Page;
  /** The player's page: their own log of the combat. */
  p: Page;
  campaignId: string;
  encounter: Encounter;
  done: () => Promise<void>;
}

export interface Look {
  width: number;
  height: number;
  colorScheme: 'light' | 'dark';
  deviceScaleFactor?: number;
}

interface Layout {
  monsters: string[];
  faces: Record<string, number>;
  at: Record<string, [number, number]>;
}

/**
 * Brisa acts first, with a Wight and a Frost Giant beside her and two Goblins (within reach and within Perdição's 9 m),
 * and the Capitão Goblin 21 m away.
 */
const brisaTurn: Layout = {
  monsters: ['monster:wight', 'monster:frost-giant'],
  faces: { Brisa: 20, 'Capitão Goblin': 15, Wight: 10, 'Gigante do gelo': 10, 'Goblin 1': 5, 'Goblin 2': 4 },
  at: { Brisa: [5, 7], 'Goblin 1': [6, 7], 'Goblin 2': [4, 7], Wight: [5, 6], 'Gigante do gelo': [5, 8], 'Capitão Goblin': [19, 1] },
};

/**
 * The Wight acts first and the Mummy next, both far from Brisa (18 m and more; the Mummy's glare reaches 18 m); the Capitão
 * is beside the Wight and so is the Frost Giant, two sizes larger than a Medium creature.
 */
const npcTurn: Layout = {
  monsters: ['monster:wight', 'monster:mummy', 'monster:frost-giant'],
  faces: { Wight: 20, Múmia: 18, Brisa: 10, 'Capitão Goblin': 5, 'Goblin 1': 4, 'Goblin 2': 3, 'Gigante do gelo': 1 },
  at: { Brisa: [5, 7], 'Goblin 1': [6, 7], 'Goblin 2': [4, 7], Wight: [17, 1], 'Capitão Goblin': [18, 1], 'Gigante do gelo': [14, 1], Múmia: [19, 3] },
};

/**
 * The Ankheg (bite: Large or smaller, one creature at a time) acts first, next to Brisa and to a Frost Giant (Huge). The rider
 * is offered on the other side only, so the spec puts the giant on the party's.
 */
const gripTurn: Layout = {
  monsters: ['monster:ankheg', 'monster:frost-giant'],
  faces: { Ankheg: 20, Brisa: 10, 'Capitão Goblin': 5, 'Goblin 1': 4, 'Goblin 2': 3, 'Gigante do gelo': 1 },
  at: { 'Capitão Goblin': [19, 1], Ankheg: [10, 5], 'Gigante do gelo': [10, 2], Brisa: [9, 5], 'Goblin 1': [6, 7], 'Goblin 2': [4, 7] },
};

async function tableFor(browser: Browser, name: string, look: Look, layout: Layout): Promise<WarningTable> {
  const scheme = { colorScheme: look.colorScheme, deviceScaleFactor: look.deviceScaleFactor };
  const master = await newSignedInContext(browser, 'Mestre Teste', { viewport: { width: look.width, height: look.height }, ...scheme });
  const player = await newSignedInContext(browser, 'Jogador Teste', { viewport: { width: 390, height: 844 }, ...scheme });
  const m = await master.newPage();
  const p = await player.newPage();
  await m.goto('/');
  await p.goto('/');
  const table = await tableForCombat(m, p, `${name} ${Date.now()}`, true, true, { build: brisaCaster, sheet: brisaCasterSheet });
  const encounter = await beginAttackCombatRPC(m, table, layout.faces, layout.at, [], layout.monsters);
  return {
    m,
    p,
    campaignId: table.campaignId,
    encounter,
    done: async () => {
      await endOpenSessionRPC(m, table.campaignId);
      await master.close();
      await player.close();
    },
  };
}

export const brisaTable = (browser: Browser, name: string, look: Look) => tableFor(browser, name, look, brisaTurn);
export const npcTable = (browser: Browser, name: string, look: Look) => tableFor(browser, name, look, npcTurn);
export const gripTable = (browser: Browser, name: string, look: Look) => tableFor(browser, name, look, gripTurn);

export interface CastOutTable {
  m: Page;
  campaignId: string;
  done: () => Promise<void>;
}

/**
 * No combat: an open session with Pensantus's token on the current map and, far from it, the token of an NPC wizard who has
 * Armadura Arcana (touch, 1,5 m) and is on the stage of an open scene (an NPC is a target only there), so the list of targets of "Conjurar como NPC" has a creature past the reach.
 */
export async function castOutTable(browser: Browser, name: string, look: Look): Promise<CastOutTable> {
  const scheme = { colorScheme: look.colorScheme, deviceScaleFactor: look.deviceScaleFactor };
  const master = await newSignedInContext(browser, 'Mestre Teste', { viewport: { width: look.width, height: look.height }, ...scheme });
  const player = await newSignedInContext(browser, 'Jogador Teste', { viewport: { width: 390, height: 844 }, ...scheme });
  const m = await master.newPage();
  const p = await player.newPage();
  await m.goto('/');
  await p.goto('/');
  const table = await tableForCombat(m, p, `${name} ${Date.now()}`);
  const body = characterRpcBody('ENEMY', { ...pensantus, name: 'Mago da Estrada' }) as { sheet: { full: object } };
  const spells = ['spell:mage-armor', 'spell:longstrider'];
  body.sheet.full = { ...body.sheet.full, knownSpellKeys: spells, preparedSpellKeys: spells };
  const made = await createCharacterRPC(m, table.campaignId, body);
  expect(made.ok(), await made.text()).toBeTruthy();
  const wizard = (await made.json()).character.id as string;
  await placeTokenRPC(m, table.campaignId, table.mapId, wizard, 9000, 1000);
  const point = await createPointRPC(m, table.campaignId, table.mapId, { kind: 'SCENE', name: 'Posto da guarda', xBp: 7200, yBp: 5600 });
  await openSceneRPC(m, table.campaignId, point);
  await putOnStageRPC(m, table.campaignId, wizard);
  return {
    m,
    campaignId: table.campaignId,
    done: async () => {
      await endOpenSessionRPC(m, table.campaignId);
      await master.close();
      await player.close();
    },
  };
}

/** The master kills a creature of the fight: the dead one Revivificar may name. */
export async function killCreature(t: WarningTable, label: string): Promise<Encounter> {
  return combatRPC(t.m, 'AdjustCombatantHitPoints', { campaignId: t.campaignId, encounterId: t.encounter.id, combatantId: idOf(t, label), damage: 999 });
}

/** "Conjurar como NPC" of the wizard, up to the step where the targets of Armadura Arcana are listed. */
export async function openCastOutAsNpc(m: Page): Promise<Locator> {
  await m.locator('app-casting-panel').getByRole('button', { name: 'Conjurar como NPC' }).click();
  const sheet = castSheet(m);
  await choiceCard(sheet, 'Mago da Estrada').click();
  await choiceCard(sheet, 'Armadura Arcana').click();
  await pickSlotRadio(sheet, '1º nível');
  return sheet;
}

/** The master marks a creature as behind total cover. */
export async function markTotalCover(t: WarningTable, label: string): Promise<Encounter> {
  return combatRPC(t.m, 'SetCombatantCover', { campaignId: t.campaignId, encounterId: t.encounter.id, combatantId: idOf(t, label), cover: 'COVER_DEGREE_TOTAL' });
}

/** The Wight makes the two longsword attacks of its Multiattack on the Capitão beside it, both misses. */
export async function spendWightAttacks(t: WarningTable): Promise<void> {
  const res = await callRPC(t.m, 'meurpg.play.v1.CombatService/GetTurnOptions', { campaignId: t.campaignId, encounterId: t.encounter.id, combatantId: idOf(t, 'Wight') });
  expect(res.ok(), await res.text()).toBeTruthy();
  const attacks = ((await res.json()).options?.attacks ?? []) as { attack: { key: string } }[];
  const sword = attacks.find((a) => JSON.stringify(a.attack).includes('Espada longa'));
  expect(sword, 'the Wight has its longsword').toBeTruthy();
  for (let i = 0; i < 2; i++) {
    await combatRPC(t.m, 'RollAttack', {
      campaignId: t.campaignId,
      encounterId: t.encounter.id,
      attackerId: idOf(t, 'Wight'),
      attackKey: sword!.attack.key,
      targetId: idOf(t, 'Capitão Goblin'),
      d20Face: 1,
    });
  }
}

export const idOf = (t: WarningTable, label: string): string => t.encounter.combatants.find((c) => c.label === label)!.id;

/** The revision of the combat: it moves with every write. */
export async function revisionOf(t: WarningTable): Promise<number> {
  return (await getEncounterRPC(t.m, t.campaignId)).revision;
}

/** The Wight spends its action before its attack is rolled. */
export async function spendWightAction(t: WarningTable): Promise<void> {
  await combatRPC(t.m, 'TakeAction', { campaignId: t.campaignId, encounterId: t.encounter.id, combatantId: idOf(t, 'Wight'), actionKey: 'standard:dodge' });
}

/** Passes the turn to Goblin 1, who then attacks the Capitão from past its reach, so the log has a line that went past a rule.
 * `confirmedRules` is left out on the app from before the change, which takes the attack with no question. */
export async function goblinAttacksFar(t: WarningTable, confirmedRules?: string[]): Promise<void> {
  await passTurnsTo(t.m, t.campaignId, 'Goblin 1');
  await combatRPC(t.m, 'RollAttack', {
    campaignId: t.campaignId,
    encounterId: t.encounter.id,
    attackerId: idOf(t, 'Goblin 1'),
    attackKey: 'basic:0',
    targetId: idOf(t, 'Capitão Goblin'),
    d20Face: 2,
    ...(confirmedRules ? { confirmedRules } : {}),
  });
}

/** The warning itself. */
export const warning = (page: Page): Locator => page.getByRole('alertdialog', { name: /^Isso quebra (uma regra|\d+ regras)$/ });

/** Opens the session and takes Brisa's turn. */
export async function actAsBrisa(t: WarningTable): Promise<void> {
  await openSessionPage(t.m, t.campaignId);
  await t.m.getByRole('button', { name: 'Agir por Brisa' }).click();
  await expect(t.m.getByText('Você está agindo por Brisa')).toBeVisible();
}

/** "Conjurar Perdição" of Brisa, at the 1st level, with the list of targets (not the map's). */
export async function openBane(m: Page): Promise<Locator> {
  await openActionTab(m, 'Magias');
  await m.getByRole('button', { name: 'Conjurar Perdição' }).click();
  const sheet = m.getByRole('dialog', { name: 'Conjurar Perdição' });
  await viaTargetList(m, sheet);
  await choiceCard(sheet, '1º nível').click();
  return sheet;
}

export async function openMace(m: Page): Promise<Locator> {
  await openActionTab(m, 'Ataques');
  await m.getByRole('button', { name: 'Atacar com Maça' }).click();
  const sheet = m.getByRole('dialog', { name: 'Atacar com Maça' });
  await viaTargetList(m, sheet);
  return sheet;
}

export async function openGrapple(m: Page): Promise<Locator> {
  await openActionTab(m, 'Ataques');
  await m.getByRole('button', { name: /Agarrar: escolher o alvo/ }).click();
  const sheet = m.getByRole('dialog');
  await viaTargetList(m, sheet);
  return sheet;
}

/** The map waits for the mace's target and the master taps the Capitão, far from Brisa. */
export async function tapFarOnMap(m: Page): Promise<Locator> {
  await openActionTab(m, 'Ataques');
  await m.getByRole('button', { name: 'Atacar com Maça' }).click();
  const asking = m.getByRole('region', { name: 'Escolha do alvo' });
  await expect(asking).toBeVisible();
  await openMap(m);
  // The name of the button is "Escolher … como alvo" for a creature that can be tapped, and "…: reason" for one that cannot.
  await m.getByRole('button', { name: /^(Escolher Capitão Goblin como alvo|Capitão Goblin: )/ }).click();
  return asking;
}

/** The NPC card of the creature on turn. */
export const npcCardOf = (m: Page, label: string): Locator => m.getByRole('region', { name: new RegExp(`^(Vez|Ações) d[ao] ${label}$`) });

/** The Wight's card with the longsword chosen and Brisa, out of its reach, as the target. */
export async function aimWightAtBrisa(m: Page): Promise<Locator> {
  const card = npcCardOf(m, 'Wight');
  await pickChoice(card, 'Espada longa');
  await card.getByRole('combobox', { name: 'Alvo' }).click();
  await m.getByRole('option', { name: /^Brisa/ }).click();
  return card;
}

/** "Agarrar ou empurrar por um NPC" with the Frost Giant as the target. */
export async function openNpcGrapple(m: Page): Promise<Locator> {
  await m.getByRole('button', { name: 'Agarrar ou empurrar por um NPC' }).click();
  const sheet = m.getByRole('dialog', { name: 'Agarrar ou empurrar por um NPC' });
  const target = sheet.getByLabel('Alvo', { exact: true });
  const giant = target.getByRole('option', { name: /^Gigante do gelo/ });
  await expect(giant).toHaveCount(1);
  await target.selectOption((await giant.getAttribute('value'))!);
  return sheet;
}

export const logOf = masterLog;
