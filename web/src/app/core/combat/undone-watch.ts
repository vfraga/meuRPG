import { type Signal, effect, signal, untracked } from '@angular/core';

import {
  type CombatLogDamage,
  type CombatLogEntry,
  CombatLogKind,
  type CombatLogRound,
  type Combatant,
  type Encounter,
  PendingDamageStatus,
} from '../../../gen/meurpg/play/v1/combat_pb';
import type { CombatLogState } from './combat-log-state';
import { ownerOf } from './creature-names';
import type { TurnLeft } from './turn-left';

/** The log of the page, as a sheet reads it. */
export type UndoneLog = Pick<CombatLogState, 'rounds' | 'loaded' | 'holds'>;

/** What a player's sheet follows to say that the master took its roll, or the turn, back. */
export interface UndoFollow {
  readonly log: UndoneLog;
  readonly turnLeft: TurnLeft;
}

/** What the page gives a sheet it opens: nothing for the master, whose own undo needs no telling. */
export function undoFollow(page: {
  readonly isMaster: () => boolean;
  readonly log?: UndoneLog;
  readonly state: () => { readonly turnLeft: TurnLeft };
}): UndoFollow | undefined {
  const { log } = page;
  return page.isMaster() || !log ? undefined : { log, turnLeft: page.state().turnLeft };
}

/** The roll a sheet made, or is about to make. */
export interface WatchedRoll {
  readonly encounterId: string;
  readonly actorId: string;
  readonly kind: CombatLogKind;
  /** The attack's or spell's key; `''` when the server makes up its own (the monk's throw back). */
  readonly key: string;
  readonly targetId?: () => string | null;
  /** The roll went out: its entry is one the log did not have before. */
  readonly sent: () => boolean;
  /** The sheet was reopened at a damage never rolled: the entry is already there. */
  readonly resumed: boolean;
  /** The sheet was reopened at a held question: the server writes the entry only once it is answered. */
  readonly heldOpen?: boolean;
  /** Extra Attack: how many attacks of the action remained before this one, and how many it makes. */
  readonly attacksLeft?: number;
  readonly attacksPerAction?: number;
  /** A readied spell's slot was spent when it was readied: undoing the release does not give it back. */
  readonly slotPaidBefore?: boolean;
}

/** What the master undid of the roll: the whole of it, with what came back, or its damage alone. */
export type RollUndone =
  | { readonly kind: 'action'; readonly back: string }
  | { readonly kind: 'damage'; readonly n: number };

const ROLLED: ReadonlySet<PendingDamageStatus> = new Set([
  PendingDamageStatus.ROLLED,
  PendingDamageStatus.APPLIED,
  PendingDamageStatus.DISCARDED,
]);

type Spendable = 'actionUsed' | 'bonusActionUsed' | 'reactionUsed';

const SPENDABLE: readonly (readonly [Spendable, string])[] = [
  ['actionUsed', 'sua ação'],
  ['bonusActionUsed', 'sua ação bônus'],
  ['reactionUsed', 'sua reação'],
];

function damagesOf(entry: CombatLogEntry): CombatLogDamage[] {
  const targets = entry.spell?.targets ?? [];
  return [entry.damage, ...targets.flatMap((t) => [t.damage, ...(t.moreDamages ?? [])])].filter(
    (d): d is CombatLogDamage => !!d,
  );
}

function count(entry: CombatLogEntry, of: (s: PendingDamageStatus) => boolean): number {
  return damagesOf(entry).filter((d) => of(d.status)).length;
}

/** A hit, or a cast, whose damage is still to roll (a miss has no damage). */
export function waitsForDamage(entry: CombatLogEntry): boolean {
  return damagesOf(entry).some((d) => d.status === PendingDamageStatus.AWAITING_ROLL);
}

function targetsOf(entry: CombatLogEntry): string[] {
  return [entry.targetId, ...(entry.spell?.targets ?? []).map((t) => t.targetId)].filter(
    (id) => !!id,
  );
}

/** Whoever pays for the actor's roll: itself and, for a commanded creature, its owner. */
function payers(e: Encounter, actorId: string): Combatant[] {
  const actor = e.combatants.find((c) => c.id === actorId);
  if (!actor) {
    return [];
  }
  const owner = actor.actsOnOwnerBonus ? ownerOf(e, actor) : undefined;
  return owner ? [actor, owner] : [actor];
}

function spent(e: Encounter, actorId: string): Spendable[] {
  const who = payers(e, actorId);
  return SPENDABLE.map(([flag]) => flag).filter((flag) => who.some((c) => c[flag]));
}

/** What a cast spent besides the economy: its slot (not a release's, paid before) and its sorcery points. */
function spellWords(roll: WatchedRoll, entry: CombatLogEntry) {
  const spell = roll.slotPaidBefore ? undefined : entry.spell?.slot;
  const slot: string[] = [];
  if (spell && spell.level > 0 && !spell.resource) {
    slot.push(spell.pact ? 'o espaço de pacto' : `o espaço de ${spell.level}º nível`);
  }
  const points = (entry.spell?.sorceryPointsSpent ?? 0) > 0 ? ['os Pontos de Feitiçaria'] : [];
  return { slot, points };
}

/** "Sua ação e o espaço de 3º nível voltaram.": `''` when nothing came back. */
function backWords(roll: WatchedRoll, entry: CombatLogEntry, freed: readonly Spendable[]): string {
  const left = roll.attacksLeft ?? 0;
  if ((roll.attacksPerAction ?? 1) > 1 && left > 0 && left < (roll.attacksPerAction ?? 1)) {
    return `Você ainda tem ${left} ${left === 1 ? 'ataque' : 'ataques'} desta ação.`;
  }
  const words = SPENDABLE.filter(([flag]) => freed.includes(flag)).map(([, word]) => word);
  const { slot, points } = spellWords(roll, entry);
  words.push(...slot, ...points);
  if (words.length === 0) {
    return '';
  }
  const last = words.pop()!;
  const list = words.length > 0 ? `${words.join(', ')} e ${last}` : last;
  const verb = words.length > 0 || points.length > 0 ? 'voltaram' : 'voltou';
  return `${list[0].toUpperCase()}${list.slice(1)} ${verb}.`;
}

/** The log entry of one roll, followed until the master takes it back. */
class Follower {
  /** The entries the log had before the roll was sent. */
  private known: ReadonlySet<string> | null = null;
  private entry: CombatLogEntry | null = null;
  private readonly freed = new Set<Spendable>();
  private redone = 0;
  private over = false;
  /** The combat's revision at the last read of the log that still had the entry. */
  private heldAt = 0;

  constructor(private readonly roll: WatchedRoll) {}

  /** What this read of the log (`newLog`) or of the combat says was undone, if anything new. */
  read(
    entries: readonly CombatLogEntry[],
    e: Encounter,
    sent: boolean,
    newLog: boolean,
  ): RollUndone | null {
    if (this.over) {
      return null;
    }
    if (!this.entry) {
      this.entry = this.claim(entries, sent);
      if (!this.entry) {
        return null;
      }
      this.heldAt = e.revision;
    }
    const before = this.entry;
    const now = entries.find((x) => x.id === before.id);
    if (!now) {
      return this.gone(before, e);
    }
    this.entry = now;
    if (newLog) {
      this.heldAt = e.revision;
    }
    spent(e, this.roll.actorId).forEach((flag) => this.freed.add(flag));
    return this.damageBack(before, now);
  }

  private claim(entries: readonly CombatLogEntry[], sent: boolean): CombatLogEntry | null {
    if (this.roll.resumed) {
      return entries.find((x) => this.matches(x) && waitsForDamage(x)) ?? null;
    }
    if (this.roll.heldOpen ? !this.known : !sent) {
      this.known = new Set(entries.map((x) => x.id));
      return null;
    }
    const known = this.known;
    return (known && entries.find((x) => !known.has(x.id) && this.matches(x))) || null;
  }

  private matches(x: CombatLogEntry): boolean {
    const target = this.roll.targetId?.();
    return (
      x.kind === this.roll.kind &&
      x.actorId === this.roll.actorId &&
      (!this.roll.key || x.key === this.roll.key) &&
      (!target || !x.targetId || x.targetId === target)
    );
  }

  /**
   * The entry left the log. The log and the combat are two reads: with nothing given back in the combat in hand, the
   * verdict waits for a combat as new as that log (an undo and a hide both raise the revision). With its target gone
   * and nothing given back, the master only hid the target: nothing.
   */
  private gone(entry: CombatLogEntry, e: Encounter): RollUndone | null {
    const now = spent(e, this.roll.actorId);
    const freed = [...this.freed].filter((flag) => !now.includes(flag));
    if (freed.length === 0 && e.revision <= this.heldAt) {
      return null;
    }
    this.over = true;
    const there = targetsOf(entry).every((id) => e.combatants.some((c) => c.id === id));
    if (!there && freed.length === 0) {
      return null;
    }
    return { kind: 'action', back: backWords(this.roll, entry, freed) };
  }

  /** A damage that was rolled, or applied, waits for its roll again. Applied back to rolled is nothing. */
  private damageBack(before: CombatLogEntry, now: CombatLogEntry): RollUndone | null {
    const waiting = (s: PendingDamageStatus) => s === PendingDamageStatus.AWAITING_ROLL;
    const back =
      count(now, waiting) > count(before, waiting) &&
      count(now, (s) => ROLLED.has(s)) < count(before, (s) => ROLLED.has(s));
    return back ? { kind: 'damage', n: ++this.redone } : null;
  }
}

/** What the master undid of a sheet's roll, read from the page's own log and combat. Call it in an injection context. */
export function watchUndoneRoll(
  log: UndoneLog,
  encounter: () => Encounter | null,
  roll: WatchedRoll,
): Signal<RollUndone | null> {
  const undone = signal<RollUndone | null>(null);
  const follower = new Follower(roll);
  let lastRounds: readonly CombatLogRound[] | null = null;
  effect(() => {
    const rounds = log.rounds();
    const loaded = log.loaded();
    const e = encounter();
    const sent = roll.sent();
    untracked(() => {
      if (!loaded || !e || e.id !== roll.encounterId || !log.holds(e.id)) {
        return;
      }
      const newLog = rounds !== lastRounds;
      lastRounds = rounds;
      const found = follower.read(
        rounds.flatMap((r) => r.entries),
        e,
        sent,
        newLog,
      );
      if (found) {
        undone.set(found);
      }
    });
  });
  return undone;
}
