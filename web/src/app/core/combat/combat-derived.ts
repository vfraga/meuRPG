import {
  type Combatant,
  CombatLogKind,
  type CombatLogRound,
  CombatantKind,
  CombatantState,
  CoverDegree,
  CoverSource,
  type Encounter,
  type GetMoveOptionsResponse,
  type GetTurnOptionsResponse,
  type PendingDamage,
  PendingDamageStatus,
} from '../../../gen/meurpg/play/v1/combat_pb';
import { type FallNote, fallNote } from '../traps/trap-log';
import type { Square } from './combat-grid';
import { ownCreatures } from './mine';
import { initiativeDie, isDead, isDown } from './combat-view';
import { treatedSourceName } from './combat-dice';
import { reachingAttacks } from './opportunity';

/** What the combat screen derives from the combat, the options and the log, as pure functions: each of the screen's
 * `computed`s that needed more than a line of logic is one of these, so it is tested without a component. */

/** The cover each combatant has against whoever has the turn, from the targets of the attacks and spells in the options. */
export function coverAgainst(
  opts: GetTurnOptionsResponse | null | undefined,
): Map<string, { cover: CoverDegree; source: CoverSource }> {
  const out = new Map<string, { cover: CoverDegree; source: CoverSource }>();
  for (const t of [
    ...(opts?.attackTargets ?? []).flatMap((a) => a.targets),
    ...(opts?.spellTargets ?? []).flatMap((s) => s.targets),
  ]) {
    if (
      !out.has(t.combatantId) &&
      t.cover !== CoverDegree.NONE &&
      t.cover !== CoverDegree.UNSPECIFIED
    ) {
      out.set(t.combatantId, { cover: t.cover, source: t.coverSource });
    }
  }
  return out;
}

/** A reactor an opportunity offer is about and the square the mover left, for the map (`OfferMark`). */
export interface OfferSquares {
  readonly reactor: Square;
  readonly left: Square | null;
}

/** The reactors drawn on the map for whoever answers: the placed ones, with the square the mover left when the offer is for them. */
export function offerMarks(e: Encounter): OfferSquares[] {
  return e.opportunityOffers.flatMap((o) => {
    const r = e.combatants.find((c) => c.id === o.reactorId && c.placed);
    return r
      ? [
          {
            reactor: { col: r.col, row: r.row },
            left: o.forYou ? { col: o.leftCol, row: o.leftRow } : null,
          },
        ]
      : [];
  });
}

/** The reach the master's map draws, as the server said it (`Reach`): from whoever is on turn, when it is placed and on. */
export function masterReach(
  who: Combatant | null,
  on: boolean,
  options: GetMoveOptionsResponse | null,
): { origin: Square; leftDft: number; squares: Square[] } | null {
  return on && who?.placed && options
    ? {
        origin: { col: who.col, row: who.row },
        leftDft: options.movementLeftDft,
        squares: options.reachable.map((q) => ({ col: q.col, row: q.row })),
      }
    : null;
}

/** The characters at three failures: the master is asked to confirm each death. */
export function dyingOf(e: Encounter | null): Combatant[] {
  return (e?.combatants ?? []).filter((c) => c.state === CombatantState.DYING);
}

/** The downed player characters whose death save is due this turn: the master rolls it when the player is away. */
export function deathDueOf(e: Encounter | null): Combatant[] {
  return (e?.combatants ?? []).filter(
    // `death_save_due` is the server's own word (the character is down, still rolling, on its turn and not yet rolled): the
    // state word is not asked again, so a down character shown as dying or stable by another rule still owes its save.
    (c) => c.kind === CombatantKind.PLAYER && c.deathSaveDue && !c.defeated,
  );
}

/** The melee attacks an opportunity attack can use: off turn, with the reaction free, someone in reach and the character
 * on its feet. `opts` is the player's `GetTurnOptions`. */
export function opportunityAttacks(
  own: Combatant | null,
  opts: GetTurnOptionsResponse | null,
  canReact: boolean,
): { key: string; name: string }[] {
  if (!canReact || !own || own.reactionUsed || isDown(own) || isDead(own) || !opts?.options) {
    return [];
  }
  return reachingAttacks(opts);
}

/** The damage waits for its roll: the first one, or the sum of one damage type after the master took an extra out of its group. */
export function awaitsRoll(p: PendingDamage): boolean {
  return (
    p.status === PendingDamageStatus.AWAITING_ROLL ||
    p.status === PendingDamageStatus.AWAITING_GROUP_SUM
  );
}

/** The player's hit whose damage is still to roll (the sheet was closed). */
export function pendingRollOf(opts: GetTurnOptionsResponse | null, ownId: string | undefined) {
  return opts?.pendingDamages.find((p) => awaitsRoll(p) && p.attackerId === ownId) ?? null;
}

/** What the log says of an attack no reaction stopped: the class the master's line has for that roll. */
export interface ComparedClass {
  readonly targetId: string;
  readonly total: number | undefined;
  readonly ac: number;
}

/** What the log says of the newest attack of the one on turn: `false`, or the class or `true` for a stopped one. */
export type LoggedStop = boolean | number | ComparedClass;

/** The newest attack of the one on turn was stopped by the target's Escudo (from the log). For the master, who alone
 * gets it, the answer is the class in the log's entry: the one the Escudo raised, or the target's own after a Parry.
 * One that was not stopped answers with that class too: a Escudo raises it whether or not it stops the hit. */
export function stoppedByReaction(
  rounds: readonly CombatLogRound[],
  actorId: string | undefined,
): LoggedStop {
  const entry = rounds
    .flatMap((r) => r.entries)
    .find((x) => x.kind === CombatLogKind.ATTACK && x.actorId === actorId);
  if (entry?.stoppedByReaction) {
    return entry.targetArmorClass ?? true;
  }
  const ac = entry?.targetArmorClass;
  return ac === undefined
    ? false
    : { targetId: entry!.targetId, total: entry!.attackRoll?.total, ac };
}

/** One roll of a Recharge action's d6 at the start of its creature's turn, from the log (the master's and the controller's). */
export interface RechargeRoll {
  readonly action: string;
  readonly face: number;
  readonly recharged: boolean;
}

/** The d6 the server rolled at the start of this round's turn of the creature, for each Recharge action it had spent. */
export function rechargeRolls(
  rounds: readonly CombatLogRound[],
  round: number | undefined,
  actorId: string | undefined,
): RechargeRoll[] {
  const out: RechargeRoll[] = [];
  for (const entry of rounds.find((r) => r.round === round)?.entries ?? []) {
    if (
      entry.kind === CombatLogKind.RECHARGE_ROLLED &&
      entry.actorId === actorId &&
      entry.recharge
    ) {
      out.push({
        action: entry.recharge.actionName,
        face: entry.recharge.face,
        recharged: entry.recharge.recharged,
      });
    }
  }
  return out;
}

/** An attack's line of the combat log: the id of the line and the key of the attack. */
export interface LoggedAttack {
  readonly id: string;
  readonly key: string;
}

/** The attacks the combatant made this round, newest first: no reaction, and the log leaves undone ones out. */
export function attacksLogged(
  rounds: readonly CombatLogRound[],
  round: number | undefined,
  actorId: string | undefined,
): LoggedAttack[] {
  const entries = rounds.find((r) => r.round === round)?.entries ?? [];
  return entries
    .filter((e) => e.kind === CombatLogKind.ATTACK && e.actorId === actorId && !e.asReaction)
    .map((e) => ({ id: e.id, key: e.key }));
}

/** The first trap of the round's log that caught the combatant. */
function trapNoteIn(
  round: CombatLogRound | undefined,
  combatantId: string,
  who = '',
): FallNote | null {
  for (const entry of round?.entries ?? []) {
    if (entry.kind === CombatLogKind.TRAP_TRIGGERED && entry.trap) {
      const note = fallNote(entry.trap, combatantId, who);
      if (note) {
        return note;
      }
    }
  }
  return null;
}

/** What a trap did to this player's character this round, from the combat log. */
export function trapNote(
  e: Encounter | null,
  own: Combatant | null,
  rounds: readonly CombatLogRound[],
): FallNote | null {
  if (!e || !own) {
    return null;
  }
  return trapNoteIn(
    rounds.find((r) => r.round === e.round),
    own.id,
  );
}

/** The same note for each of the player's creatures that a trap caught (a wolf or Nanquim that walked into one on its own part). */
export function creatureTrapNotes(
  e: Encounter | null,
  master: boolean,
  rounds: readonly CombatLogRound[],
): Map<string, FallNote> {
  const notes = new Map<string, FallNote>();
  if (!e || master) {
    return notes;
  }
  const round = rounds.find((r) => r.round === e.round);
  for (const c of ownCreatures(e)) {
    const note = trapNoteIn(round, c.id, c.label);
    if (note) {
      notes.set(c.id, note);
    }
  }
  return notes;
}

/** The d20 the app just rolled for a combatant's initiative, and the line the initiative card tells it: "15 + 4 = 19", "15 − 1 = 14",
 * "15 = 15" with no modifier. `null` while any of the three numbers is missing. */
export function initiativeLine(c: Combatant | undefined): { face: number; line: string } | null {
  if (
    c?.initiativeFace === undefined ||
    c.initiativeBonus === undefined ||
    c.initiative === undefined
  ) {
    return null;
  }
  const mod =
    c.initiativeBonus === 0
      ? ''
      : ` ${c.initiativeBonus < 0 ? '\u2212' : '+'} ${Math.abs(c.initiativeBonus)}`;
  const die = initiativeDie(c);
  const raised = c.initiativeTreatedAs;
  const name = treatedSourceName(c.initiativeTreatedAsSource, c.initiativeTreatedAsSourceName);
  const d20 =
    raised === undefined ? `${c.initiativeFace}` : `${c.initiativeFace} → ${raised} (${name})`;
  return {
    face: c.initiativeFace,
    line: `${d20}${mod}${die ? ` + ${die}` : ''} = ${c.initiative}`,
  };
}

/** What the player reads after a feature spent the action: Action Surge gives the action back, frenzy says so, any other is "Usou X.". */
export function featureNote(name: string, resourceKey: string, frenzy: boolean): string {
  if (frenzy) {
    return `${name}: você entrou em frenesi.`;
  }
  return resourceKey === 'action_surge' ? `${name}: você tem outra ação.` : `Usou ${name}.`;
}

/**
 * The player character on turn who has not acted yet (Action, bonus action and movement all unspent; a reaction does not
 * count): "Próximo turno" asks before passing their turn. `''` for an NPC, a creature, one who acted, and a character at 0 hit
 * points: their death save is the whole turn, so once it is made (or while it is due) the turn passes without asking. `''`
 * for a surprised one too: they could not act.
 */
export function unactedPlayerOnTurn(
  e: Encounter | null,
  surprised: (combatantId: string) => boolean = () => false,
): string {
  const c = e?.combatants.find((x) => x.id === e.currentCombatantId);
  const idle =
    !!c &&
    c.kind === CombatantKind.PLAYER &&
    !c.defeated &&
    c.state !== CombatantState.DOWN &&
    c.state !== CombatantState.DYING &&
    c.state !== CombatantState.STABLE &&
    !c.deathSaveDue &&
    !c.actionUsed &&
    !c.bonusActionUsed &&
    c.movementUsedDft === 0;
  return idle && !surprised(c.id) ? c.label : '';
}
