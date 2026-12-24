import {
  type Combatant,
  CombatantState,
  type Encounter,
} from '../../../gen/meurpg/play/v1/combat_pb';
import { type CommandView, commandView, playsNow } from './commanded';
import { groupName, isCreature, ownerOf } from './creature-names';
import { acts, actingIds, turnMembers } from './joint-turn';

/**
 * Everything a player moves in a combat (MR-037, E9-12): their own character and their creatures
 * (a familiar, summoned animals). The server says which are theirs (`controlled_by_me`); this
 * only gathers them into the tabs of the turn bar, one for the character and one for each
 * casting's creatures (a joint turn: they roll one initiative and act together) or for a creature
 * alone. Pure functions, tested without a DOM.
 */

/** The tab of the character itself. */
export const CHARACTER_TAB = 'character';

/** Where a tab stands in the order: its turn now, already played this round, or still to come. */
export type TabState = 'turn' | 'done' | 'wait';

export interface MineTab {
  /** `CHARACTER_TAB`, or the id of the creatures' casting (their `summon_group_id`) or of the creature alone. */
  readonly id: string;
  /** The combatants behind it: the character, or the creatures of one group, in the order. */
  readonly members: readonly Combatant[];
  readonly creature: boolean;
  /** "Sálvia", "Lobos atrozes (2)", "Nanquim". */
  readonly label: string;
  readonly state: TabState;
  /** The initiative total, when the server sent it. */
  readonly initiative: number | undefined;
  /** The members that may act now. */
  readonly acting: readonly Combatant[];
  /** A creature that acts with its owner's bonus action (#874): its word and accent are these, and it has no turn. */
  readonly command?: CommandView;
  /** The character's tab on the master's page while he acts for it (#874): its name, as the turn is not the reader's. */
  readonly actedFor?: string;
}

/**
 * The combatants the caller plays: the character and its creatures. Empty for the master, except while he acts for a
 * character (`actingId`): that character and its commanded creatures.
 */
export function controlled(e: Encounter, actingId = ''): Combatant[] {
  return e.combatants.filter((c) =>
    actingId ? c.id === actingId || playsNow(e, c, actingId) : c.controlledByMe || c.mine,
  );
}

/** The creatures the caller plays. */
export function ownCreatures(e: Encounter, actingId = ''): Combatant[] {
  return e.combatants.filter((c) => isCreature(c) && playsNow(e, c, actingId));
}

/** "Lobos atrozes (2)" for a group of several, the creature's own name for one. */
function tabLabel(members: readonly Combatant[]): string {
  return members.length > 1 ? `${groupName(members)} (${members.length})` : members[0].label;
}

/** The tabs of what the player plays: the character first, then each group in the order. The turn bar shows them only when there is more than one. */
export function mineTabs(e: Encounter, actingId = ''): MineTab[] {
  // A commanded creature at 0 hit points leaves the tabs (#874).
  const all = controlled(e, actingId).filter((c) => !(c.actsOnOwnerBonus && c.defeated));
  if (all.length === 0) {
    return [];
  }
  const acting = new Set(actingIds(e));
  const turnAt = Math.min(
    ...turnMembers(e)
      .map((m) => e.combatants.indexOf(m))
      .filter((i) => i >= 0),
  );
  const groups = new Map<string, Combatant[]>();
  for (const c of all) {
    // A commanded creature has its own tab: each is ordered on its own.
    const key =
      c.mine || c.id === actingId
        ? CHARACTER_TAB
        : (!c.actsOnOwnerBonus && c.summonGroupId) || c.id;
    groups.set(key, [...(groups.get(key) ?? []), c]);
  }
  const tabs = [...groups].map(([id, members]) => {
    const live = members.filter((m) => acting.has(m.id));
    const at = Math.min(...members.map((m) => e.combatants.indexOf(m)));
    const command = members[0].actsOnOwnerBonus
      ? commandView(e, members[0], '', !!actingId)
      : undefined;
    const state: TabState = command
      ? 'wait'
      : live.length > 0
        ? 'turn'
        : Number.isFinite(turnAt) && at < turnAt
          ? 'done'
          : turnMembers(e).some((m) => members.includes(m))
            ? 'done'
            : 'wait';
    return {
      id,
      members,
      creature: id !== CHARACTER_TAB,
      label: id === CHARACTER_TAB ? members[0].label : tabLabel(members),
      state,
      initiative: members[0].initiative,
      acting: command ? [] : live,
      command,
      actedFor: actingId && id === CHARACTER_TAB ? members[0].label : undefined,
    } satisfies MineTab;
  });
  // The character first, then the creatures in the order they act.
  return tabs.sort((a, b) => (a.id === CHARACTER_TAB ? -1 : b.id === CHARACTER_TAB ? 1 : 0));
}

/** The tab's word: "Sua vez · 10" ("Vez de Nádia · 10" for the master acting for her), "Já agiu · 13", "Espera · vez 10"; without the number when `compact` (a 320 px phone). */
export function tabWord(tab: MineTab, compact = false): string {
  if (tab.command) {
    return tab.command.tab;
  }
  const n = tab.initiative;
  switch (tab.state) {
    case 'turn': {
      const whose = tab.actedFor ? `Vez de ${tab.actedFor}` : 'Sua vez';
      return compact || n === undefined ? whose : `${whose} · ${n}`;
    }
    case 'done':
      return compact || n === undefined ? 'Já agiu' : `Já agiu · ${n}`;
    default:
      return compact || n === undefined ? 'Espera' : `Espera · vez ${n}`;
  }
}

/** The tab whose turn it is, or `''`: the page follows it when it changes. */
export function actingTab(tabs: readonly MineTab[]): string {
  return tabs.find((t) => t.state === 'turn')?.id ?? '';
}

/** The tab the page may keep showing: the chosen one while it exists, else the character's (the creatures are gone, the tabs with them). */
export function validTab(tabs: readonly MineTab[], chosen: string): string {
  return tabs.length === 0 || tabs.some((t) => t.id === chosen) ? chosen : CHARACTER_TAB;
}

/** The members of a tab whose part still has to be ended now, read from the combat as it is (one call each): "Encerrar a parte dos Lobos" ends each one that acts. */
export function membersToEnd(e: Encounter, tab: MineTab): Combatant[] {
  return tab.members.filter((member) => {
    const now = e.combatants.find((c) => c.id === member.id);
    return !!now && !now.actsOnOwnerBonus && acts(e, now);
  });
}

/** The ids of the combatants that are dying (0 hit points, making death saves). */
export function dyingIds(e: Encounter | null | undefined): Set<string> {
  return new Set(
    (e?.combatants ?? []).filter((c) => c.state === CombatantState.DYING).map((c) => c.id),
  );
}

/** The warlock of the chain's familiar, as its owner's creature block words it. */
export interface Warlock {
  readonly name: string;
  /** Its turn (or its part of a joint turn) is running. */
  readonly acting: boolean;
}

/** The character that owns a creature of the combat, or `null` when it is not in it. */
export function warlockOf(e: Encounter, creature: Combatant): Warlock | null {
  const owner = ownerOf(e, creature);
  return owner ? { name: owner.label, acting: acts(e, owner) } : null;
}
