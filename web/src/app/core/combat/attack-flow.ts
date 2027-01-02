import {
  AttackOutcome,
  type AttackRoll,
  type Combatant,
  CombatantSide,
  CombatantState,
  type Encounter,
  type GetTurnOptionsResponse,
  type HeldRollOffer,
  type PendingDamage,
  PendingDamageStatus,
  type TargetInReach,
} from '../../../gen/meurpg/play/v1/combat_pb';
import { landingAmount } from './amount-ignoring';
import { asksLucky } from '../held-rolls/held-roll-offer';
import { metersText } from '../units';
import { joinDots, tight } from '../format/text';
import { isDead, isDown } from './combat-view';
import { listing } from './cover';
import type { CarriedDamages } from './turn-options-state';
import { diceNaturalMark, type NaturalMark } from './natural-mark';
import { targetSubParts } from './state-word';

/**
 * The steps of the attack sheet (E6-07): Alvo, Rolar, Dano. The sheet's
 * logic is kept here as small pure functions, so the stepper, the
 * messages and the result lines are tested without a DOM.
 */

/** Where the attack is: choosing a target, rolling the d20, answering the question of a held roll (the halfling's Lucky
 * about a 1, then the Bardic Inspiration die), rolling the damage, or finished (a miss, or the damage rolled). */
export type AttackStage = 'target' | 'roll' | 'lucky' | 'inspire' | 'damage' | 'done';

export interface Step {
  readonly name: 'Alvo' | 'Rolar' | 'Dano';
  readonly state: 'done' | 'current' | 'todo';
}

const ORDER: readonly Step['name'][] = ['Alvo', 'Rolar', 'Dano'];
const AT: Record<AttackStage, number> = {
  target: 0,
  roll: 1,
  lucky: 1,
  inspire: 1,
  damage: 2,
  done: 3,
};

/** The stepper: the steps before the stage are done (a check), the stage's
 * own is current (`aria-current="step"`), the rest wait. */
export function steps(stage: AttackStage): Step[] {
  return ORDER.map((name, i) => ({
    name,
    state: i < AT[stage] ? 'done' : i === AT[stage] ? 'current' : 'todo',
  }));
}

/** Where the attack goes after the d20: a hit with damage to roll goes on
 * to Dano; a miss, or a hit that has no damage to roll, is finished. */
export function stageAfterRoll(
  outcome: AttackOutcome,
  pending: PendingDamage | undefined,
): AttackStage {
  const hit = outcome === AttackOutcome.HIT || outcome === AttackOutcome.CRITICAL_HIT;
  return hit && pending?.status === PendingDamageStatus.AWAITING_ROLL ? 'damage' : 'done';
}

/** Where the attack goes after the server answered a roll or a question: the Lucky question comes first, then the
 * Bardic Inspiration one; a roll a reaction holds is finished on this sheet; else the d20's result. */
export function stageOfAnswer(res: {
  readonly roll: AttackRoll;
  readonly pending?: PendingDamage;
  readonly held?: HeldRollOffer;
}): AttackStage {
  if (res.held) {
    return asksLucky(res.held) ? 'lucky' : 'inspire';
  }
  return res.roll.heldForReaction ? 'done' : stageAfterRoll(res.roll.outcome, res.pending);
}

/** A hit whose damage waits for the target's reaction (Escudo): the attacker has nothing to roll yet,
 * and the damage is not "none". */
export function awaitsReaction(pending: PendingDamage | null | undefined): boolean {
  return pending?.status === PendingDamageStatus.AWAITING_REACTION;
}

/** The word of the outcome pill. */
export function outcomeWord(outcome: AttackOutcome): string {
  switch (outcome) {
    case AttackOutcome.CRITICAL_HIT:
      return 'Crítico';
    case AttackOutcome.HIT:
      return 'Acertou';
    default:
      return 'Errou';
  }
}

/**
 * "1 natural" beside "Errou": a natural 1 on an attack roll always misses, whatever the modifiers (SRD 5.1,
 * "Rolling 1 or 20"), and the table should see that it was the die, not the armor class. `''` for any other roll.
 */
export function missMark(roll: Pick<AttackRoll, 'outcome' | 'd20'>): NaturalMark {
  const mark = roll.outcome === AttackOutcome.MISS ? diceNaturalMark(roll.d20) : '';
  return mark === '1 natural' ? mark : '';
}

export function isHit(outcome: AttackOutcome): boolean {
  return outcome === AttackOutcome.HIT || outcome === AttackOutcome.CRITICAL_HIT;
}

/** A target row of the first step. */
export interface TargetRow {
  readonly id: string;
  readonly label: string;
  /** "Ferido · a 7,5 m". */
  readonly sub: string;
  /** Why it can't be chosen: "Longe demais: alcance de 36 m". */
  readonly blocked: string;
  /** The master's: the rule this target breaks; the row stays pickable and the server warns before the roll. */
  readonly warn?: string;
  /** The cover it has against this attacker, with its source ("Meia cobertura
   * (do mapa)"), or `''`; and the pictogram that goes with it. */
  readonly cover: string;
  readonly coverMark: 'half' | 'three' | null;
  /** The duplicates it has left (Reflexos), when it has any and the caller may read it. */
  readonly duplicates?: number;
}

/** The rows of the target list. `rangeFt` is the attack's reach, said when
 * a target is beyond it. */
export function targetRows(
  targets: readonly TargetInReach[],
  rangeFt: number,
  casterId = '',
  master = false,
): TargetRow[] {
  return targets.flatMap((t) => {
    const cover = listing(t, master);
    // Total cover from the map leaves the target out: the list never says what stands in the way.
    if (cover.kind === 'left-out') {
      return [];
    }
    const far = t.tooFar ? tight(`Longe demais: alcance de ${metersText(rangeFt)}`) : '';
    const warn = cover.kind === 'warned' ? cover.text : master ? far : '';
    return [
      {
        id: t.combatantId,
        label: t.label,
        sub: tight(joinDots(targetSubParts(t, casterId))),
        blocked: cover.kind === 'blocked' ? cover.text : master ? '' : far,
        ...(warn ? { warn } : {}),
        cover: cover.kind === 'listed' ? cover.text : '',
        coverMark: cover.kind === 'listed' ? cover.mark : null,
        ...(t.duplicates > 0 ? { duplicates: t.duplicates } : {}),
      },
    ];
  });
}

/** Whether a creature of side `of` is the enemy of one of side `to`: the party against the enemies. An NPC marked "Aliado" is in the
 * party; no other pairing is hostile. */
export function isHostile(of: CombatantSide, to: CombatantSide): boolean {
  return (
    (of === CombatantSide.PARTY && to === CombatantSide.ENEMY) ||
    (of === CombatantSide.ENEMY && to === CombatantSide.PARTY)
  );
}

/** A creature that is out of the fight or at 0 hit points: it does not stand. Read from the combat, never from the
 * target list, which carries no state for a player's character. */
export function isFallen(c: Pick<Combatant, 'state' | 'defeated'>): boolean {
  return isDown(c) || isDead(c) || c.state === CombatantState.DEFEATED;
}

/** What the default asks of the combat about a creature of the list, by its id. */
export interface CombatFacts {
  readonly isFoe: (combatantId: string) => boolean;
  readonly isFallen: (combatantId: string) => boolean;
}

/** In reach, then standing, then beside (a combat without a map), then nearest (no distance is farthest). */
function byPreference(fallen: CombatFacts['isFallen']) {
  return (a: TargetInReach, b: TargetInReach): number =>
    Number(a.tooFar) - Number(b.tooFar) ||
    Number(fallen(a.combatantId)) - Number(fallen(b.combatantId)) ||
    Number(b.beside) - Number(a.beside) ||
    (a.distanceFt ?? Number.MAX_SAFE_INTEGER) - (b.distanceFt ?? Number.MAX_SAFE_INTEGER);
}

/** The best of `targets`, the list's order among equals; one the attack cannot target only when there is no other. */
function preferred(
  targets: readonly TargetInReach[],
  fallen: CombatFacts['isFallen'],
): string | undefined {
  const open = targets.filter((t) => !t.untargetable);
  return [...(open.length > 0 ? open : targets)].sort(byPreference(fallen))[0]?.combatantId;
}

/**
 * The creature an attack starts aimed at: a hostile one (a player's character, for an NPC), in the order of `byPreference`;
 * never an ally, unless no hostile creature exists, and then one of the others in the same order, the attacker itself
 * (`attackerId`: a spell attack lists it) only when it is the only one left.
 * `facts` says whether the creature with that id is hostile to the attacker and whether it has fallen. The list itself
 * keeps the server's order.
 */
export function defaultTarget(
  targets: readonly TargetInReach[],
  facts: CombatFacts,
  attackerId = '',
): string {
  const best = (some: readonly TargetInReach[]) => preferred(some, facts.isFallen);
  return (
    best(targets.filter((t) => facts.isFoe(t.combatantId))) ??
    best(targets.filter((t) => t.combatantId !== attackerId)) ??
    best(targets) ??
    ''
  );
}

/** The line about the target after the damage is rolled: "Goblin 2
 * derrotado", or the wait for the master when the target is a player's
 * character, or the target's new state word. */
export function targetAfter(
  label: string,
  targetIsPlayer: boolean,
  pending: PendingDamage,
  stateAfter: string,
): string {
  if (pending.targetDefeated) {
    return `${label} derrotado`;
  }
  if (targetIsPlayer || pending.status === PendingDamageStatus.ROLLED) {
    return 'Esperando o mestre aplicar o dano';
  }
  return stateAfter ? `${label}: ${stateAfter.toLowerCase()}` : label;
}

/** The target's hit points after a damage: temporary points go first, then
 * the hit points, never below 0 (RN-02). */
export function hitPointsAfter(current: number, temporary: number, amount: number): number {
  return Math.max(0, current - Math.max(0, amount - temporary));
}

/** "Toren: 26 de 31 PV, depois 21". */
export function hitPointsLine(label: string, current: number, max: number, after: number): string {
  return `${label}: ${current} de ${max} PV, depois ${after}`;
}

/** Whether a damage waits for something: a reaction, its roll (or the sum of one damage type after the master took an
 * extra out of its group), or the master's apply. The master's turn options also list, with the status APPLIED, the damage a
 * take-out could still undo: that one is done, it holds nothing back. */
export function waitsForSomething(p: PendingDamage): boolean {
  switch (p.status) {
    case PendingDamageStatus.AWAITING_REACTION:
    case PendingDamageStatus.AWAITING_ROLL:
    case PendingDamageStatus.AWAITING_GROUP_SUM:
    case PendingDamageStatus.ROLLED:
      return true;
    case PendingDamageStatus.APPLIED:
    case PendingDamageStatus.DISCARDED:
    case PendingDamageStatus.UNSPECIFIED:
      return false;
  }
}

/** The damages of the attacker's turn options that wait: what a screen counts, shows or blocks the next attack for. */
export function openPendingDamages(pendings: readonly PendingDamage[]): PendingDamage[] {
  return pendings.filter(waitsForSomething);
}

/** The note when all that waits to be rolled is healing. */
export const HEALING_OWED_NOTE = 'Falta rolar a cura';

/** What the master still owes a hit: the damage waiting for "Aplicar", or
 * waiting to be rolled. `null` when nothing is pending. `whose` (" de Goblin 1") says whose it is, when it is another's. */
export function pendingNote(
  pendings: readonly PendingDamage[],
  attackerLabel: (p: PendingDamage) => string | undefined = () => undefined,
  whose = '',
): string | null {
  const rolled = pendings.filter((p) => p.status === PendingDamageStatus.ROLLED);
  if (rolled.length > 0) {
    const targets = new Set(rolled.map((p) => p.targetId)).size;
    if (targets > 1) {
      return `Falta aplicar o dano${whose} em ${targets}`; // a sum nobody takes says nothing
    }
    const sum = rolled.reduce((n, p) => n + landingAmount(p), 0);
    return `Falta aplicar ${sum} de dano${whose}`;
  }
  if (pendings.some((p) => p.status === PendingDamageStatus.AWAITING_REACTION)) {
    return 'Falta a reação do alvo';
  }
  const rolls = pendings.filter((p) => p.status === PendingDamageStatus.AWAITING_ROLL);
  const sum = pendings.find((p) => p.status === PendingDamageStatus.AWAITING_GROUP_SUM);
  if (sum && rolls.length === 0) {
    // A take-out asked the attacker for the sum of one damage type again: whose it is.
    const who = attackerLabel(sum);
    return who ? `Falta a soma de ${who}` : `Falta rolar o dano${whose}`;
  }
  if (rolls.length > 0 && rolls.every((p) => p.healing)) {
    return `${HEALING_OWED_NOTE}${whose}`;
  }
  return rolls.length > 0 || sum ? `Falta rolar o dano${whose}` : null;
}

/** The open damages of one attacker (or, with none, of one target), oldest first. */
export interface AttackerDamages {
  readonly attackerId: string;
  readonly pendings: PendingDamage[];
}

/**
 * The master's `pendingDamages` list every open damage of the fight. `own` is what the screen of the combatant the
 * options were asked for reads (its applied one too); `others` is what waits of the other attackers, grouped, in the
 * order of each one's oldest damage. A trap's damage has no attacker and is the traps' card's. A lasting effect's (a web
 * that burns) or a spell zone's may have none either: it is among the others, one group for each target (`attackerId` '').
 */
export function splitPendingDamages(
  pendings: readonly PendingDamage[],
  subjectId: string | undefined,
): { own: PendingDamage[]; others: AttackerDamages[] } {
  const others = new Map<string, PendingDamage[]>();
  for (const p of openPendingDamages(pendings)) {
    if (p.attackerId !== subjectId && !p.trapPointId) {
      const key = p.attackerId || `target:${p.targetId}`;
      others.set(key, [...(others.get(key) ?? []), p]);
    }
  }
  return {
    own: pendings.filter((p) => p.attackerId === subjectId),
    others: [...others.values()].map((list) => ({
      attackerId: list[0].attackerId,
      pendings: list,
    })),
  };
}

/** The combatant's own damages in its turn options: all of them, and those that wait. */
export function ownDamages(
  options: GetTurnOptionsResponse | null,
  subjectId: string,
): { all: PendingDamage[]; waiting: PendingDamage[] } {
  const all = splitPendingDamages(options?.pendingDamages ?? [], subjectId).own;
  return { all, waiting: openPendingDamages(all) };
}

/** `pendingNote` of the damage of an attacker who is not the one on turn: it says whose ("… de dano de Goblin 1"), or,
 * with no attacker in the fight, on whom ("… de dano em Toren"), counting that target's damages alone. */
function othersNote(
  others: readonly AttackerDamages[],
  labelOf: (combatantId: string) => string | undefined,
): string | null {
  const first = others.at(0);
  if (!first) {
    return null;
  }
  const who = labelOf(first.attackerId);
  const { targetId } = first.pendings[0];
  const list = who ? first.pendings : first.pendings.filter((p) => p.targetId === targetId);
  const on = who ? undefined : labelOf(targetId);
  const whose = on ? ` em ${on}` : who ? ` de ${who}` : '';
  return pendingNote(list, () => who, whose);
}

/**
 * What the master's page reads of the damages that wait, with the options asked for `subjectId`: the subject's own and
 * what its turn owes them; what the other attackers' owe, and their cards. `e` is `null` on a player's page: nothing.
 * While the answer for a new subject is on the way (`options` is `null`), `carried` keeps the others on screen.
 */
export function masterDamages(
  e: Encounter | null,
  options: GetTurnOptionsResponse | null,
  subjectId: string | undefined,
  carried: CarriedDamages | null = null,
) {
  const last = options ? null : carried;
  const all = e ? (last?.pendingDamages ?? options?.pendingDamages ?? []) : [];
  const split = splitPendingDamages(all, last ? last.subjectId : subjectId);
  const own = last ? [] : split.own;
  const { others } = split;
  const labelOf = (id: string) => e?.combatants.find((c) => c.id === id)?.label;
  const open = openPendingDamages(own);
  return {
    /** Every damage the master was told of: what the end of the fight takes. */
    all,
    own,
    owed: pendingNote(own, (p) => labelOf(p.attackerId)),
    /** All that waits of them is the target's reaction. */
    reactionOnly:
      open.length > 0 && open.every((p) => p.status === PendingDamageStatus.AWAITING_REACTION),
    otherOwed: othersNote(others, labelOf),
    cards: others.flatMap((o) => o.pendings),
  };
}
