import { mkdirSync } from 'node:fs';
import { join } from 'node:path';
import { expect, type Locator, type Page } from '@playwright/test';
import { callRPC } from './support';
import { pensantusCasting, type Combatant, type Encounter } from './combat-support';
import { idOf, playRPC } from './offturn-damage-support';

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

/** The server's word on the release, and the readier's notice that goes with it: a hit leaves one damage to roll, a miss none. */
export async function expectReleaseDamage(player: Page, campaignId: string, encounter: Encounter, who: string, die: ReleaseDie): Promise<void> {
  const { pendingDamages = [] } = await playRPC<{ pendingDamages?: object[] }>(player, 'GetTurnOptions', { campaignId, encounterId: encounter.id, combatantId: idOf(encounter, who) });
  expect(pendingDamages).toHaveLength(die.hits ? 1 : 0);
  await expect(player.getByTestId('owed-damage')).toHaveCount(die.hits ? 1 : 0);
}

/**
 * What follows the readier's own release on their page: a hit opens the damage's sheet by itself, over the page, and closing it leaves
 * the notice; a miss opens nothing. The page is free to read after it.
 */
export async function settleRelease(player: Page, campaignId: string, encounter: Encounter, who: string, die: ReleaseDie, attack: string): Promise<void> {
  const sheet = player.getByRole('dialog', { name: attack });
  if (die.hits) {
    await expect(sheet).toContainText('Acertou: role o dano.');
    await sheet.getByRole('button', { name: 'Fechar' }).first().click();
  }
  await expectReleaseDamage(player, campaignId, encounter, who, die);
  await expect(sheet).toHaveCount(0);
}
