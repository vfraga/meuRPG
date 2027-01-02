import { ownerOf } from './creature-names';
import {
  type Combatant,
  CombatantKind,
  type Encounter,
  EncounterStatus,
  CreatureAttack,
} from '../../../gen/meurpg/play/v1/combat_pb';
import { article } from './combat-log';
import { groupFeminine, groupName, isCreature, ofOwner, pluralName } from './creature-names';
import { orderWithoutCommanded } from './order-rows';
import { distanceText } from '../units';

/**
 * Joint turns (MR-013, RN-19, RN-20): combatants adjacent in the order with
 * the same initiative total take one turn together. The server decides who is
 * in the turn that is running (`Encounter.turn_group_ids`, with each member's
 * `turn_part_ended`) and sends each viewer only what they may see; these
 * functions only read that, and group the order list for the boxes. Pure
 * TypeScript, tested without a DOM.
 */

/** The turn that is running, as the viewer is told about it. */
export interface JointTurn {
  /** The members the viewer is sent, in the order. */
  readonly members: readonly Combatant[];
  /** Who still acts. */
  readonly acting: readonly Combatant[];
  /** Whose part ended. */
  readonly ended: readonly Combatant[];
  /** NPCs alone: the master's group, which a player only hears named ("Vez
   * dos Goblins"), with no flags and no box. */
  readonly npcOnly: boolean;
  /** Everyone who still acts is hidden from the viewer: the turn waits for
   * the master's part ("Falta o mestre"). */
  readonly waitsForMaster: boolean;
}

/** The combatants of the turn that is running, in the order. Reads
 * `turn_group_ids`, and, for a copy that has none (an older server), the one
 * named in `current_combatant_id`. */
export function turnMembers(e: Encounter): Combatant[] {
  if (e.status !== EncounterStatus.ACTIVE) {
    return [];
  }
  const ids =
    e.turnGroupIds.length > 0 ? e.turnGroupIds : e.currentCombatantId ? [e.currentCombatantId] : [];
  return ids.flatMap((id) => e.combatants.find((c) => c.id === id) ?? []);
}

/** The turn is somebody else's: not the combatant's, nor, for a creature that acts on its owner's turn, its owner's. */
export function offTurn(e: Encounter | null, id: string): boolean {
  if (!e) {
    return false;
  }
  const c = e.combatants.find((x) => x.id === id);
  const onOwners = c?.actsOnOwnerBonus || c?.creatureAttack === CreatureAttack.REACTION;
  const owner = c && onOwners ? ownerOf(e, c) : null;
  return !turnMembers(e).some((m) => m.id === id || m.id === owner?.id);
}

/** The ids of the combatants that may act now: in the turn, part not ended. */
export function actingIds(e: Encounter): string[] {
  return turnMembers(e)
    .filter((c) => !c.turnPartEnded)
    .map((c) => c.id);
}

/** Whether the combatant may act now. */
export function acts(e: Encounter, c: Combatant): boolean {
  return actingIds(e).includes(c.id);
}

/**
 * Whom the master's action card is for: the first NPC of the turn that still
 * acts, so a joint turn that also holds a player (who is `current_combatant_id`,
 * the first of the group) still gives the master the NPC's attacks. `null`
 * when every member still acting is a player (or nobody is): the caller then
 * uses the current combatant.
 */
export function masterActor(e: Encounter): Combatant | null {
  const npcs = turnMembers(e).filter((c) => c.kind !== CombatantKind.PLAYER);
  return npcs.find((c) => !c.turnPartEnded && !c.defeated) ?? null;
}

/** The joint turn, or `null` for a turn of one (everything works as it
 * always did). A group the viewer sees one member of, whose part ended while
 * the master's part is missing, is still a joint turn: it says who waits. */
export function jointTurn(e: Encounter): JointTurn | null {
  const members = turnMembers(e);
  const waitsForMaster = e.masterTurn && members.length > 0;
  if (members.length < 2 && !(members.length === 1 && members[0].turnPartEnded && waitsForMaster)) {
    return null;
  }
  const npcOnly = members.every((c) => c.kind === CombatantKind.NPC);
  return {
    members,
    acting: members.filter((c) => !c.turnPartEnded),
    ended: members.filter((c) => c.turnPartEnded),
    npcOnly,
    waitsForMaster,
  };
}

/** A name with its article: "a Brisa", "o Toren". */
export function withArticle(label: string): string {
  return `${article(label)} ${label}`;
}

/** "Brisa e Toren", "Brisa, Toren e Pensantus". */
export function listNames(labels: readonly string[]): string {
  return labels.length <= 1
    ? labels.join('')
    : `${labels.slice(0, -1).join(', ')} e ${labels[labels.length - 1]}`;
}

/** What a player hears for a group of NPCs that are copies of one: "os
 * Goblins". `null` when they are not copies of one NPC (the app then lists the
 * names): never one member picked. */
export function npcPlural(labels: readonly string[]): string | null {
  const bases = labels.map((l) => l.replace(/\s+\d+$/, ''));
  if (labels.length < 2 || !bases.every((b) => b === bases[0])) {
    return null;
  }
  return `${article(bases[0]) === 'a' ? 'as' : 'os'} ${pluralName(bases[0])}`;
}

/** One entry of the order list: a combatant alone, or a box of a joint turn. */
export type OrderItem =
  | { readonly kind: 'single'; readonly combatant: Combatant }
  | {
      readonly kind: 'group';
      /** The initiative total they share. */
      readonly total: number;
      readonly members: readonly Combatant[];
      /** It is the group whose turn is running. */
      readonly onTurn: boolean;
    };

/**
 * The order list with its boxes. The master has every total, so every run of
 * two or more adjacent combatants with the same total is a box. A player has
 * only the totals of the players, so a box is a run of players with the same
 * total (an NPC-only group never shows a box: RN-20), plus the NPCs the
 * server names in the group on turn when it holds a player's character.
 */
export function orderItems(e: Encounter, master: boolean): OrderItem[] {
  const list = orderWithoutCommanded(e);
  const onTurn = turnMembers(e);
  const onTurnHoldsPlayer =
    onTurn.length > 1 && onTurn.some((c) => c.kind === CombatantKind.PLAYER);
  const inTurnGroup = new Set(onTurnHoldsPlayer ? onTurn.map((c) => c.id) : []);
  const out: OrderItem[] = [];
  let run: Combatant[] = [];
  const flush = () => {
    if (run.length > 1) {
      const total = run.find((c) => c.initiative !== undefined)?.initiative ?? 0;
      out.push({
        kind: 'group',
        total,
        members: run,
        onTurn: onTurn.length > 1 && run.some((c) => onTurn.some((t) => t.id === c.id)),
      });
    } else {
      out.push(...run.map((combatant) => ({ kind: 'single' as const, combatant })));
    }
    run = [];
  };
  for (const c of list) {
    const joins = run.length > 0 && sameGroup(run[0], c, master, inTurnGroup);
    if (!joins) {
      flush();
    }
    run.push(c);
  }
  flush();
  return out;
}

function sameGroup(
  a: Combatant,
  b: Combatant,
  master: boolean,
  inTurnGroup: ReadonlySet<string>,
): boolean {
  if (inTurnGroup.has(a.id) && inTurnGroup.has(b.id)) {
    return true;
  }
  if (inTurnGroup.has(a.id) || inTurnGroup.has(b.id)) {
    return false;
  }
  if (a.initiative === undefined || b.initiative === undefined || a.initiative !== b.initiative) {
    return false;
  }
  // A player never groups NPCs: they have no total for the player anyway. The totals of characters
  // and of their creatures are public (RN-20), so those group.
  return master || (a.kind !== CombatantKind.NPC && b.kind !== CombatantKind.NPC);
}

/** The ids of the NPC-only groups a player is told about (to name them). */
export function npcGroupOf(e: Encounter, id: string): readonly Combatant[] | null {
  const group = e.npcOnlyGroups.find((g) => g.combatantIds.includes(id));
  return group
    ? group.combatantIds.flatMap((x) => e.combatants.find((c) => c.id === x) ?? [])
    : null;
}

/** The order of this round, or of the next one as the server works it out (`next_round_ids`, empty when nothing that the
 * reader may read waits: then it is the same order). */
export function orderOf(e: Encounter, nextRound: boolean): Combatant[] {
  const order = orderWithoutCommanded(e);
  return nextRound && e.nextRoundIds.length > 0
    ? e.nextRoundIds.flatMap((id) => order.find((c) => c.id === id) ?? [])
    : order;
}

const NOBODY: ReadonlySet<string> = new Set();

/** The turns from the one that is running on: its members, the rest of this round and then the next round, each turn
 * with who takes it, without the defeated; the turns to come are also without who is `leaving` and a character still
 * without initiative. Empty when nobody is on turn. The one list of who plays next or before. */
export function turnsFrom(e: Encounter, leaving: ReadonlySet<string> = NOBODY): Combatant[][] {
  const members = turnMembers(e);
  if (members.length === 0) {
    return [];
  }
  const order = orderWithoutCommanded(e);
  // An NPC with no total is only masked for this reader (RN-20).
  const plays = (c: Combatant) =>
    !c.defeated &&
    !c.actsOnOwnerBonus &&
    !leaving.has(c.id) &&
    (c.initiative !== undefined || c.kind === CombatantKind.NPC);
  const rest = order.slice(Math.max(...members.map((m) => order.indexOf(m))) + 1);
  const next =
    e.nextRoundIds.length > 0 ? orderOf(e, true) : order.filter((c) => !members.includes(c));
  return [
    members.filter((c) => !c.defeated),
    ...runs(e, rest.filter(plays), false),
    ...runs(e, next.filter(plays), true),
  ];
}

/** Neighbours with the same total of that round take one turn. A player reads no NPC's total: the groups of NPCs come
 * from `npc_only_groups`. */
function runs(e: Encounter, list: readonly Combatant[], nextRound: boolean): Combatant[][] {
  const total = (c: Combatant) => {
    // A controlled mount goes where its rider's waiting total takes both.
    const lead =
      c.mountKind === 'controlled' ? e.combatants.find((x) => x.id === c.riderId) : undefined;
    return (nextRound ? (lead ?? c).initiativeNext : undefined) ?? c.initiative;
  };
  const together = (a: Combatant, b: Combatant) =>
    total(a) === undefined
      ? !!npcGroupOf(e, a.id)?.some((x) => x.id === b.id)
      : total(a) === total(b);
  const out: Combatant[][] = [];
  for (const c of list) {
    const last = out.at(-1);
    if (last && together(last[0], c)) {
      last.push(c);
    } else {
      out.push([c]);
    }
  }
  return out;
}

/** One name for the combatants of a turn: copies of one NPC as "os Goblins", creatures of one owner as "Lobos atrozes da
 * Sálvia", else their names. `inSentence` puts the articles that "O turno passa para" takes. */
export function turnName(e: Encounter, who: readonly Combatant[], inSentence = false): string {
  const labels = who.map((c) => c.label);
  if (
    who.length > 1 &&
    who.every((c) => isCreature(c) && c.ownerCharacterId === who[0].ownerCharacterId)
  ) {
    const article = inSentence ? (groupFeminine(who) ? 'as ' : 'os ') : '';
    return `${article}${groupName(who)} ${ofOwner(e, who[0])}`.trim();
  }
  const copies = who.some((c) => c.kind === CombatantKind.PLAYER) ? null : npcPlural(labels);
  return (
    copies ??
    listNames(
      who.map((c) =>
        inSentence && c.kind !== CombatantKind.PLAYER ? withArticle(c.label) : c.label,
      ),
    )
  );
}

/** Who plays after the turn that is running, as one name, and whether the caller is one of them. `null` when nobody
 * follows. */
export function afterTurn(
  e: Encounter,
): { readonly name: string; readonly mine: boolean; readonly plural: boolean } | null {
  const who = turnsFrom(e)[1];
  return who
    ? {
        name: turnName(e, who),
        mine: who.some((c) => c.mine || c.controlledByMe),
        plural: who.length > 1,
      }
    : null;
}

/** "Falta a Brisa. O turno passa quando ela encerrar a parte dela.", or the
 * plural, or "Falta o mestre...". `masterToo` adds the master's hidden part. */
export function missingLine(labels: readonly string[], masterToo: boolean): string {
  const who = [...labels.map(withArticle), ...(masterToo ? ['o mestre'] : [])];
  if (who.length === 0) {
    return '';
  }
  if (who.length === 1) {
    const feminine = who[0].startsWith('a ');
    const [he, his] = feminine ? ['ela', 'dela'] : ['ele', 'dele'];
    return `Falta ${who[0]}. O turno passa quando ${he} encerrar a parte ${his}.`;
  }
  const list = `${who.slice(0, -1).join(', ')} e ${who[who.length - 1]}`;
  return `Faltam ${list}. O turno passa quando todos encerrarem a parte deles.`;
}

/** What a member's part still has and what it spent, as the words the cards
 * list: "Ação", "Ação bônus", "Reação" and the movement left. */
export interface PartEconomy {
  /** "Ação", "Ação bônus", "Reação": still available. */
  readonly left: readonly string[];
  /** The movement left, "7,5 m · 5 quadrados", or `''` when there is none. */
  readonly movement: string;
  /** What it spent. */
  readonly used: readonly string[];
}

export function partEconomy(c: Combatant): PartEconomy {
  const left: string[] = [];
  const used: string[] = [];
  for (const [name, spent] of [
    ['Ação', c.actionUsed],
    ['Ação bônus', c.bonusActionUsed],
    ['Reação', c.reactionUsed],
  ] as const) {
    (spent ? used : left).push(name);
  }
  return { left, movement: c.movementLeftFt > 0 ? distanceText(c.movementLeftFt) : '', used };
}

/** "Ação, Ação bônus, Reação e 9 m · 6 quadrados": what the question "Encerrar
 * a sua parte?" says is still left. Empty when nothing is. */
export function leftSentence(c: Combatant): string {
  const e = partEconomy(c);
  const items = [...e.left, ...(e.movement ? [e.movement] : [])];
  return items.length <= 1
    ? items.join('')
    : `${items.slice(0, -1).join(', ')} e ${items[items.length - 1]}`;
}

/** What the own part still has, for the question before ending it: nothing when surprised. */
export function partLeftOf(c: Combatant, surprised: boolean): string {
  return surprised ? '' : leftSentence(c);
}

/** Who plays right before the caller's next turn, as "do Capitão Goblin", "dos Goblins" or "de Brisa e Toren". `''` when
 * no turn to come holds the caller's combatant. */
export function playsBefore(e: Encounter): string {
  const turns = turnsFrom(e);
  const at = turns.findIndex((t, i) => i > 0 && t.some((c) => c.mine));
  if (at < 0) {
    return '';
  }
  const who = turns[at - 1];
  if (who.length === 1) {
    return `d${withArticle(who[0].label)}`;
  }
  const said = turnName(e, who, true);
  return /^[oa]s /.test(said) ? `d${said}` : `de ${turnName(e, who)}`;
}

/** "O turno passa quando você e a Brisa encerrarem.": the others who still act,
 * by name with their article ("o mestre" stands for a part the player is not
 * told the name of). */
export function passNote(others: readonly string[], masterToo: boolean): string {
  const who = ['você', ...others.map(withArticle), ...(masterToo ? ['o mestre'] : [])];
  return `O turno passa quando ${listNames(who)} encerrar${who.length > 1 ? 'em' : ''}.`;
}
