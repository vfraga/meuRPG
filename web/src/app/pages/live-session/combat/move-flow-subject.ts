import {
  type Combatant,
  CombatantKind,
  type Encounter,
  EncounterStatus,
  type GetTurnOptionsResponse,
} from '../../../../gen/meurpg/play/v1/combat_pb';
import { article } from '../../../core/combat/combat-log';
import { currentCombatant } from '../../../core/combat/combat-view';
import { mayMove } from '../../../core/combat/commanded';
import { acts } from '../../../core/combat/joint-turn';
import { ofThe } from '../../../core/combat/move-plan';

/** What decides whose moves are asked of the server. */
export interface MoveSubjectInputs {
  readonly encounter: Encounter | null;
  readonly isMaster: boolean;
  /** The "Mover" page is open for this one, on its turn. */
  readonly mover: Combatant | null;
  readonly moving: boolean;
  readonly moverActs: boolean;
  readonly reachOn: boolean;
}

/**
 * A creature the master's map head offers "A pé ou voando" for: it has a fly speed and a square, and it is the current
 * combatant, or one acting this turn whose drag is paid as the server's `paysItsWay` says (owned by no player).
 */
export function headFlyer(e: Encounter, c: Combatant): boolean {
  if (!c.placed || !(c.speedFlyFt > 0)) {
    return false;
  }
  const owned =
    !!c.ownerCharacterId &&
    !e.combatants.some((o) => o.characterId === c.ownerCharacterId && o.kind === CombatantKind.NPC);
  return c.id === e.currentCombatantId || (c.kind !== CombatantKind.PLAYER && !owned && acts(e, c));
}

/**
 * Whose `GetMoveOptions` is read: the player's own on the "Mover" page; for the master the character he acts for on that page,
 * else the creature on turn with the reach on, or one the head offers a choice for (it needs the two numbers with the
 * reach off too).
 */
export function moveSubject(i: MoveSubjectInputs): string | null {
  const e = i.encounter;
  if (!e || e.status !== EncounterStatus.ACTIVE) {
    return null;
  }
  const page = i.moving && i.moverActs && i.mover?.placed ? i.mover.id : null;
  if (!i.isMaster || page) {
    return page;
  }
  const who = currentCombatant(e);
  return who?.placed && (i.reachOn || headFlyer(e, who)) ? who.id : null;
}

/** The master's "Alcance de ..." switch, for the creature on turn that has a square. */
export function reachSwitchOf(e: Encounter | null, isMaster: boolean, on: boolean) {
  const who = e ? currentCombatant(e) : null;
  return isMaster && who?.placed ? { name: ofThe([who.label]), on } : null;
}

/** The character the master moves and orders for, by its combatant id; empty for a player and while he acts for nobody. */
export const actingIdOf = (ctx: {
  readonly isMaster: () => boolean;
  readonly own: () => Combatant | null;
}): string => (ctx.isMaster() ? (ctx.own()?.id ?? '') : '');

/** The mover's page stays: it may walk now, or a readied move of its own is being released. */
export const moverMayGo = (
  ctx: Parameters<typeof actingIdOf>[0],
  e: Encounter | null,
  who: Combatant | null,
  releasedBy: string | undefined,
): boolean => !!e && !!who && (mayMove(e, who, actingIdOf(ctx)) || releasedBy === who.id);

/** "O Canhão saiu do combate." */
export const leftText = (name: string): string =>
  `${article(name) === 'a' ? 'A' : 'O'} ${name} saiu do combate.`;

/** How far and how high the mover can jump: the creature's own options, or the character's (which the master's page for the
 * character he acts for reads too). */
export function jumpsOf(
  id: string,
  ownId: string | undefined,
  options: GetTurnOptionsResponse | null,
  creatures: ReadonlyMap<string, GetTurnOptionsResponse>,
) {
  return id && id !== ownId ? creatures.get(id)?.options?.jumps : options?.options?.jumps;
}
