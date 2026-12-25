import { mkdirSync } from 'node:fs';
import { join } from 'node:path';
import { expect, type Locator, type Page } from '@playwright/test';
import { callRPC, type CharacterBuild } from './support';
import { beginAttackCombatRPC, passTurnsToAndWait, pensantusCasting, tableForCombat, type CombatTable, type Combatant, type Encounter } from './combat-support';
import { addEffectRPC } from './effects-support';
import { setConditionsRPC } from './favor-support';
import { openSessionPage } from './live-session-support';
import { idOf, playRPC } from './offturn-damage-support';
import { waitForEncounterRevision } from './revision-support';
import { setTableRulesRPC } from './table-rules-support';
import { beginTheatreRPC, startTheatreRPC } from './theatre-support';

/** Support of the "Preparar" screens (#582): the Ready sheet, the readied card and, for the master, the order row and the fold. */

/** The readied action as the JSON of a `Combatant` carries it (the master's and its owner's copy only). */
export interface ReadiedJson {
  id: string;
  triggerText: string;
  kind: string;
  actionKey?: string;
  actionNamePt?: string;
  targetCombatantId?: string;
  moveFt?: number;
  status: string;
}

/** The readied action of a combatant, or `undefined` for one that holds none (the server sends the waiting row only). */
export function readiedOf(c: Combatant): ReadiedJson | undefined {
  return (c as Combatant & { readied?: ReadiedJson }).readied;
}

/** A write of `ReadyService` (`ReadyAction`, `FireReadied`, `CancelReadied`), answered with the combat as the caller sees it. */
export async function readyRPC(page: Page, method: 'ReadyAction' | 'FireReadied' | 'CancelReadied', body: object): Promise<Encounter> {
  const res = await callRPC(page, `meurpg.play.v1.ReadyService/${method}`, { idempotencyKey: crypto.randomUUID(), ...body });
  expect(res.ok(), await res.text()).toBeTruthy();
  return (await res.json()).encounter as Encounter;
}

/**
 * What Pensantus carries in the sheet specs of the Ready action: the casting list (Mísseis Mágicos, Sono, Teia, Mãos Flamejantes) plus
 * Enfeitiçar Pessoa, a spell of one creature. The window releases them all: the placed ones on the map (#857).
 */
export const pensantusReadyKit = {
  ...pensantusCasting,
  knownSpellKeys: [...pensantusCasting.knownSpellKeys, 'spell:charm-person'],
  preparedSpellKeys: [...pensantusCasting.preparedSpellKeys, 'spell:charm-person'],
};

/** Why a spell that asks the caster a choice is off in the sheet: here a summon's creatures (the window sends no `summon` yet). */
export const summonOffText = 'Soltar pela janela ainda não dá para esta magia: ela pede as criaturas ao conjurar.';

/** The trigger of the specs: the zombie of the boards, with the goblin of the table. */
export const goblinTrigger = 'Quando o goblin passar pela porta';

/** Opens the Ready sheet from the "Outras" tab of the player's turn and returns it. */
export async function openReadySheet(page: Page): Promise<Locator> {
  const other = page.getByRole('tabpanel', { name: /^Outras\b/ });
  await page.getByRole('tablist', { name: 'Tipos de ação' }).getByRole('tab', { name: /^Outras( \d+)?(,|$)/ }).click();
  await other.getByRole('button', { name: 'Preparar uma ação' }).click();
  const sheet = page.getByRole('dialog', { name: 'Preparar uma ação' });
  await expect(sheet).toBeVisible();
  return sheet;
}

/** The folder the screenshots go to when `E2E_SHOTS_DIR` names one; otherwise nothing is written. */
const shotsDir = process.env.E2E_SHOTS_DIR;

/** Saves the viewport as `<issue>-<screen>-<width>-<claro|escuro>.png` (`582` unless `issue` says another, `857-ready-map` for the map's screens) when `E2E_SHOTS_DIR` is set; a normal run writes nothing. */
export async function shootReady(page: Page, screen: string, width: number, scheme: 'light' | 'dark', issue = '582'): Promise<void> {
  if (!shotsDir) {
    return;
  }
  mkdirSync(shotsDir, { recursive: true });
  await page.evaluate(() => document.fonts.ready);
  await page.screenshot({ path: join(shotsDir, `${issue}-${screen}-${width}-${scheme === 'light' ? 'claro' : 'escuro'}.png`) });
}

/** The player's own call of `ReadyAction`: the held attack, with the trigger of the boards (the spec has no need to drive the sheet again). */
export async function readyAttackRPC(player: Page, campaignId: string, encounter: Encounter, who: string, target?: string): Promise<Encounter> {
  const id = (label: string): string => encounter.combatants.find((c) => c.label === label)!.id;
  return readyRPC(player, 'ReadyAction', {
    campaignId,
    encounterId: encounter.id,
    combatantId: id(who),
    triggerText: goblinTrigger,
    kind: 'READIED_KIND_ATTACK',
    actionKey: 'equipment:dagger',
    ...(target ? { targetCombatantId: id(target) } : {}),
  });
}

/** The player's own call of `ReadyAction` for a spell of one action held with a slot of its level (no target named when `target` is left out). */
export async function readySpellRPC(player: Page, campaignId: string, encounter: Encounter, who: string, spellKey: string, slotLevel: number, target?: string): Promise<Encounter> {
  const id = (label: string): string => encounter.combatants.find((c) => c.label === label)!.id;
  return readyRPC(player, 'ReadyAction', {
    campaignId,
    encounterId: encounter.id,
    combatantId: id(who),
    triggerText: goblinTrigger,
    kind: 'READIED_KIND_SPELL',
    spellKey,
    slotLevel,
    ...(target ? { targetCombatantId: id(target) } : {}),
  });
}

/** A melee distance from the Capitão (the dagger reaches him; a ranged spell attack then has disadvantage). */
export const adjacentSquares: Record<string, [number, number]> = { Pensantus: [1, 1], 'Capitão Goblin': [2, 1], 'Goblin 1': [9, 9], 'Goblin 2': [14, 10] };
/** Nobody next to the caster: a spell attack rolls one d20 a ray, unless an effect says otherwise. */
export const rangedSquares: Record<string, [number, number]> = { Pensantus: [1, 1], 'Capitão Goblin': [5, 1], 'Goblin 1': [7, 1], 'Goblin 2': [9, 1] };
const initiative = { 'Capitão Goblin': 10, 'Goblin 1': 5, 'Goblin 2': 4 };

/** The wizard with Raio Ardente (a 2nd-level slot, so a level 3 wizard) beside the kit of the other readied specs. */
export const raysKit = {
  ...pensantusReadyKit,
  knownSpellKeys: [...pensantusReadyKit.knownSpellKeys, 'spell:scorching-ray'],
  preparedSpellKeys: [...pensantusReadyKit.preparedSpellKeys, 'spell:scorching-ray'],
};

/** What a test of a readied action's window starts from: the readier, what they hold and the table's dice. */
export interface FiredCase {
  build?: CharacterBuild;
  sheet?: Record<string, unknown>;
  /** The readier's name (the character's); Pensantus unless `build` says another. */
  who?: string;
  held: { kind: 'attack' } | { kind: 'spell'; key: string; slot: number };
  target?: string;
  squares?: Record<string, [number, number]>;
  faces?: Record<string, number>;
  /** A combat with no map. */
  theatre?: boolean;
  /** Monsters of the SRD added to the combat on the map ("monster:mage"); give each a square. */
  monsters?: string[];
  /** Every die is typed; otherwise the table's default (each player chooses). */
  physical?: boolean;
  /** Conditions the readier has when the window opens ("condition:poisoned" gives disadvantage on attack rolls). */
  conditions?: string[];
  /** A Bênção on the readier: 1d4 more on the attack roll. */
  bless?: boolean;
  /** Who has the three duplicates of Reflexos when the window opens, by label; the players read the effect. */
  mirrored?: string;
  /** Joins another player before the combat starts; what it returns runs on the first turn, before the readier's own. */
  join?: (campaignId: string, master: Page) => Promise<(encounter: Encounter) => Promise<void>>;
}

/**
 * A table where the readier holds an action and the master has fired it: the readier's window is open on the player's page, the
 * master's page is on the session. The pages must be signed in and on any page of the app.
 */
export async function fireReadiedCase(master: Page, player: Page, name: string, c: FiredCase): Promise<{ campaignId: string; table: CombatTable }> {
  const who = c.who ?? 'Pensantus';
  const table = await tableForCombat(master, player, `${name} ${Date.now()}`, true, true, { build: c.build, sheet: c.sheet ?? pensantusReadyKit });
  const campaignId = table.campaignId;
  if (c.physical) {
    await setTableRulesRPC(master, campaignId, { diceMode: 'DICE_MODE_PHYSICAL' });
  }
  const before = await c.join?.(campaignId, master);
  const faces = { [who]: 20, ...initiative, ...c.faces };
  let begun: Encounter;
  if (c.theatre) {
    const started = await startTheatreRPC(master, table, [
      { characterId: table.captainId, count: 1, hidden: false },
      { characterId: table.goblinId, count: 2, hidden: false },
    ]);
    begun = await beginTheatreRPC(master, table, started, faces);
  } else {
    begun = await beginAttackCombatRPC(master, table, faces, c.squares ?? adjacentSquares, [], c.monsters ?? []);
  }
  await openSessionPage(player, campaignId);
  await before?.(begun);
  await expect(player.getByRole('heading', { name: c.theatre ? 'Combate sem mapa' : `Sua vez, ${who}` })).toBeVisible();
  const held = c.held;
  const readied =
    held.kind === 'attack'
      ? await readyAttackRPC(player, campaignId, begun, who, c.target)
      : await readySpellRPC(player, campaignId, begun, who, held.key, held.slot, c.target);
  await waitForEncounterRevision(player, readied);
  if (c.conditions) {
    await waitForEncounterRevision(player, await setConditionsRPC(master, campaignId, readied, who, c.conditions));
  }
  if (c.bless) {
    const id = readied.combatants.find((x) => x.label === who)!.id;
    await addEffectRPC(master, campaignId, readied.id, 'spell:bless', [id], { casterId: id, duration: { kind: 'EFFECT_DURATION_KIND_ROUNDS', rounds: 10 } });
  }
  if (c.mirrored) {
    const id = readied.combatants.find((x) => x.label === c.mirrored)!.id;
    await addEffectRPC(master, campaignId, readied.id, 'spell:mirror-image', [id], { casterId: id, duration: { kind: 'EFFECT_DURATION_KIND_ROUNDS', rounds: 10 }, playerVisible: true });
  }
  await openSessionPage(master, campaignId);
  await passTurnsToAndWait(master, campaignId, 'Capitão Goblin', [master, player]);
  await master.locator('app-readied-fold').getByRole('button', { name: `Disparar a ação de ${who}` }).click();
  return { campaignId, table };
}

/** The damage of a hit typed into the sheet: the field, then its confirm button (it reads the total for a weapon, the dice for a spell). */
export async function typeDamage(sheet: Locator, field: RegExp, sum: string): Promise<void> {
  await sheet.getByLabel(field).fill(sum);
  await sheet.getByRole('button', { name: /^Confirmar \d+$/ }).click();
}


/** The body of a made-up answer to a readied use that is held: the combat with its wait, as the server sends it, and nothing used. */
export function heldUseAnswer(encounter: Encounter): string {
  const reactionWait = { titlePt: 'Esperando o mestre', detailPt: 'O resultado do seu ataque sai quando ele responder.' };
  return JSON.stringify({ encounter: { ...encounter, reactionWait }, result: { used: false } });
}

/** The d20 a readied attack is released with: the test chooses it, so it always takes the same road. */
export interface ReleaseDie {
  face: number;
  hits: boolean;
}
export const releaseHits: ReleaseDie = { face: 19, hits: true };
export const releaseMisses: ReleaseDie = { face: 1, hits: false };

/** The release that `page` sends goes with `die`, as `dice` d20s rolled at the table (two with advantage or disadvantage), in place of the app's own roll. */
export async function chooseReleaseDie(page: Page, die: ReleaseDie, dice = 1): Promise<void> {
  await page.route('**/meurpg.play.v1.CombatService/AnswerReaction', async (route) => {
    const body = route.request().postDataJSON() as Record<string, unknown>;
    delete body['rollInApp'];
    await route.continue({ postData: JSON.stringify({ ...body, d20Faces: Array<number>(dice).fill(die.face) }) });
  });
}

/** The server's word on the release, and the readier's notice that goes with it: a hit leaves one damage to roll, until somebody rolls it, a miss none. */
export async function expectReleaseDamage(player: Page, campaignId: string, encounter: Encounter, who: string, die: ReleaseDie): Promise<void> {
  const { pendingDamages = [] } = await playRPC<{ pendingDamages?: object[] }>(player, 'GetTurnOptions', { campaignId, encounterId: encounter.id, combatantId: idOf(encounter, who) });
  expect(pendingDamages).toHaveLength(die.hits ? 1 : 0);
  await expect(player.getByTestId('owed-damage')).toHaveCount(die.hits ? 1 : 0);
}

/**
 * The end of a release, in the sheet that sent it: the outcome of the chosen die; a hit asks its damage there, rolled in the app, and
 * no other sheet opens for it; then "Voltar à sessão" closes the sheet and nothing is left to roll.
 */
export async function finishRelease(player: Page, sheet: Locator, die: ReleaseDie): Promise<void> {
  await expect(sheet.locator('app-attack-result .pill')).toHaveText(die.hits ? /Acertou/ : /Errou/);
  const damage = sheet.getByRole('button', { name: /^Rolar .*no app$/ });
  await expect(damage).toHaveCount(die.hits ? 1 : 0);
  await expect(player.locator('[role=dialog], [role=alertdialog]')).toHaveCount(1);
  if (die.hits) {
    await damage.click();
  }
  await sheet.getByRole('button', { name: 'Voltar à sessão' }).click();
  await expect(player.locator('[role=dialog], [role=alertdialog]')).toHaveCount(0);
  await expect(player.getByTestId('owed-damage')).toHaveCount(0);
}
