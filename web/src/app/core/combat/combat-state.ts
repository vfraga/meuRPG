import type { OwnHit } from './own-hit';
import { computed, signal } from '@angular/core';

import {
  type Combatant,
  CombatantState,
  type Encounter,
  EncounterStatus,
} from '../../../gen/meurpg/play/v1/combat_pb';
import { MovedAway } from './moved-away';
import { ownerOf } from './creature-names';
import { type Removal, type SpellSave } from './group-take-out';
import { turnMembers } from './joint-turn';
import { TurnLeft } from './turn-left';
import { QuestionQueue } from './question-queue';
import { isTheatre } from './theatre';
import { turnHolder } from './turn-stand';
import { noteRead } from './wait-age';

/** What `turn_changed` carries (play.proto). */
export interface TurnChange {
  readonly encounterId: string;
  readonly round: number;
  readonly currentCombatantId: string;
  readonly masterTurn: boolean;
  /** The combat's revision with this turn; 0 (or absent) when the server gives no number to compare (a player on a fog map). */
  readonly revision?: number;
}

/** What `combatant_moved` carries (play.proto). */
export interface CombatantMove {
  readonly encounterId: string;
  readonly combatantId: string;
  readonly col: number;
  readonly row: number;
}

/** The sentence of a window that closed by itself ("Queda Suave fechou. Você já usou a sua reação."). */
export interface ReactionNotice {
  readonly windowId: string;
  readonly text: string;
}

/**
 * A combatant as a turn that moves on finds it, until the combat is read again: its part is open and no death save is due (a
 * turn to a combatant who is down is never patched: the server decides what it owes at its start, see `applyTurn`), and one
 * that takes the turn starts it with a fresh economy (Action, bonus action, reaction and movement), which the stream's turn
 * event does not carry.
 */
function startOfTurn(c: Combatant, acts: boolean): Combatant {
  const fresh = acts && !c.defeated;
  const spent = c.actionUsed || c.bonusActionUsed || c.reactionUsed || c.movementUsedDft > 0;
  if (!c.turnPartEnded && !c.deathSaveDue && !(fresh && spent)) {
    return c;
  }
  return {
    ...c,
    turnPartEnded: false,
    deathSaveDue: false,
    ...(fresh
      ? {
          actionUsed: false,
          bonusActionUsed: false,
          reactionUsed: false,
          movementUsedDft: 0,
          movementLeftDft: c.speedDft,
          movementLeftFt: Math.floor(c.speedDft / 10),
        }
      : {}),
  };
}

/**
 * Who starts a fresh economy when the turn passes to `currentId`: it, and whoever has its initiative total, of any kind (a
 * joint turn: the server's groups go by the total alone). A commanded creature has no total here.
 */
function takesTurn(e: Encounter, currentId: string, c: Combatant): boolean {
  if (c.id === currentId) {
    return true;
  }
  const total = e.combatants.find((x) => x.id === currentId)?.initiative;
  return !c.actsOnOwnerBonus && total !== undefined && c.initiative === total;
}

/**
 * Whether the turn that begins with `currentId` may be `holder`'s too. The server groups the neighbours of the order with
 * one initiative total, a commanded creature between them counting as its owner: two different totals the page has, from
 * one to the other, rule the tie out. A total the reader is not told (an NPC's, for a player) rules out nothing.
 */
function mayShareTurn(e: Encounter, currentId: string, holder: Combatant): boolean {
  if (!currentId) {
    return false; // the master's turn for this reader: no member they know acts
  }
  const from = e.combatants.findIndex((c) => c.id === currentId);
  const to = e.combatants.findIndex((c) => c.id === holder.id);
  if (from < 0 || to < 0 || from === to) {
    return true;
  }
  const totals = e.combatants
    .slice(Math.min(from, to), Math.max(from, to) + 1)
    .filter((c) => !c.actsOnOwnerBonus && c.initiative !== undefined)
    .map((c) => c.initiative);
  return new Set(totals).size < 2;
}

/**
 * Whether the turn that ends, or the one that begins with `currentId`, may be that of a commanded creature's owner (#874). The
 * creature goes with its owner, and what the server says of it (`command_block`, `commanded`, its action and movement)
 * changes with that turn: the event does not carry it.
 */
function passesCommandedTurn(e: Encounter, currentId: string): boolean {
  const ending = new Set(turnMembers(e).map((c) => c.id));
  return e.combatants.some((c) => {
    if (!c.actsOnOwnerBonus || c.defeated) {
      return false;
    }
    const holder = turnHolder(e, c);
    return ending.has(holder.id) || mayShareTurn(e, currentId, holder);
  });
}

/** Whether a combatant is down: at 0 hit points, or marked so. */
function isDown(c: Combatant): boolean {
  return (
    c.state === CombatantState.DOWN || (c.hitPointsCurrent !== undefined && c.hitPointsCurrent <= 0)
  );
}

/**
 * Whether a move of `movedId` changes what the server says of an order to a commanded creature (#874), its
 * `command_block` and movement left: it is that creature or its owner, the creature is not defeated, and this reader is
 * one told those facts. The server serves them to the owner and the master alone; the master is told of a creature even
 * while it has no command distance and no block, so `master` says who reads.
 */
function changesOrder(e: Encounter, movedId: string, master: boolean): boolean {
  return e.combatants.some(
    (c) =>
      c.actsOnOwnerBonus &&
      !c.defeated &&
      (master || c.controlledByMe || c.commandRangeFt > 0 || !!c.commandBlock) &&
      (c.id === movedId || ownerOf(e, c)?.id === movedId),
  );
}

/** What `CombatState.beginRead` hands out. */
export interface ReadTicket {
  readonly seq: number;
  readonly applied: number;
  readonly patched: number;
}

/**
 * The open session's combat on this screen: the encounter as the caller may
 * see it, with the small updates the page makes after its own calls and
 * after the stream's events. Pure TypeScript with signals, so its rules
 * (a read that started before a later read, or before an answer, never
 * replaces it; an answer with an older revision than the copy on screen is
 * dropped; `turn_changed` applies in place only as the very next revision and `combatant_moved` in place; a combatant the screen doesn't know
 * means "read the combat again") are tested without a DOM.
 */
export class CombatState {
  private readonly movedAway = new MovedAway();

  /** Keeps "Orc saiu de perto de Lira." for that combatant (`MovedAway`). */
  noteLeft(e: Encounter, combatantId: string, leftIds: readonly string[]): void {
    this.movedAway.note(e, combatantId, leftIds);
  }

  movedAwayText(combatantId: string): string {
    return this.movedAway.text(this.encounter(), combatantId);
  }

  /** The master put the turn back to who was before the player ("O mestre devolveu a vez"). */
  readonly turnLeft = new TurnLeft();

  /** `null` while the session has had no combat. */
  readonly encounter = signal<Encounter | null>(null);
  /** Whether `encounter` is something the server said: `false` while no read was answered and after a read that failed, when
   * `null` does not mean there is no combat. */
  readonly known = signal(false);
  /** The player is on the "Mover" page (E6-10): the session page leaves its
   * header out, since the page has its own one-line one. */
  readonly moving = signal(false);
  /** The questions the player is asked in sheets: one at a time, whatever asks it. */
  readonly questions = new QuestionQueue();
  /** The player opened the full-screen map ("Ver mapa"): same one-line header. */
  readonly mapOpen = signal(false);
  /** Either full-page view is open. */
  readonly fullPage = computed(() => this.moving() || this.mapOpen());
  /** Goes up on every `combat_log_changed` and every (re)connection: the log
   * panel reads the log again whenever it changes. */
  readonly logTick = signal(0);
  /** The latest attack that hurt the player's own character, read from the combat log (the sheet says it as the attack's damage). */
  readonly ownHit = signal<OwnHit | null>(null);
  /** The parts the master took out of a damage, from the combat log (the master's and the attacker's reading carry the reason). */
  readonly logged = signal<readonly Removal[]>([]);
  /** The saves of spell hit effects the log names, newest first: what undoing a hit effect says. */
  readonly saves = signal<readonly SpellSave[]>([]);
  private readonly noted = signal<readonly Removal[]>([]);
  /** Newest first: what this page's master just took out (before the log says it), then the log's. */
  readonly removals = computed(() => [...this.noted(), ...this.logged()]);

  /** The master took a part out here: its reason is known before the log is read again. */
  noteRemoval(r: Removal): void {
    this.noted.update((all) => [r, ...all]);
  }

  /** What a reaction window that closed by itself said (`reaction_window_closed`), kept in a status line until it is
   * dismissed, and gone with the combat. Nothing of it is stored in the browser. */
  readonly reactionNotice = signal<ReactionNotice | null>(null);
  /** The ended combat that is closed: left with "Voltar à sessão", or over already at the page's first read. */
  private readonly dismissedId = signal<string | null>(null);
  /** The page has had a copy of the combat (or its absence) since it started over: a later one is no first read. */
  private seen = false;

  /** The combat the page shows: running, or one that ended and wasn't left. */
  readonly shown = computed(() => {
    const e = this.encounter();
    return e && !(e.status === EncounterStatus.ENDED && e.id === this.dismissedId()) ? e : null;
  });

  /** Reads started, the last one applied, and the copies applied by other
   * means (answers to calls). Together they order the reads without the
   * encounter's `revision`: on a fog map it is a count of what the player
   * saw, which can be lower than the number of an earlier copy. */
  private readsStarted = 0;
  /** The fights the screen moved away from: an answer about one of them is late, and dropped. A read may bring one back. */
  private readonly left = new Set<string>();
  private lastReadApplied = 0;
  private applied = 0;
  /** `turn_changed` and `combatant_moved` applied in place: a read that began before one of them may not show it. */
  private patched = 0;
  /** The squeezes an in-place move let go, by combatant, with the square they held: the server has not spoken yet, and a
   * creature put back there (a refused drop) is squeezed again. Any copy from the server forgets them. */
  private readonly letGo = new Map<string, Pick<Combatant, 'col' | 'row' | 'squeezedSquares'>>();

  /** A fresh copy that is not a read: an answer to a call, or the combat
   * being started. Of two copies of the same combat the larger revision
   * wins, so an answer that began before another change and arrives after a
   * read that showed it does not bring the older copy back; another combat
   * replaces it, unless the screen already moved away from that one, whose late
   * answer is dropped. The comparison is between numbers of the same kind: a read
   * (`applyRead`) sets the number on screen whatever it is, so after the fog
   * turns on the answers compare against the player's own count. */
  apply(next: Encounter | null): void {
    const current = this.encounter();
    const older = next && current && next.id === current.id && next.revision < current.revision;
    if (older || (next && this.left.has(next.id))) {
      return;
    }
    this.noteLeftFight(next);
    this.applied++;
    this.seen = true;
    noteRead(next?.reactionWindows ?? []);
    this.letGo.clear();
    this.known.set(true);
    this.encounter.set(next);
    this.movedAway.follow(next);
    this.turnLeft.follow(next);
  }

  private noteLeftFight(next: Encounter | null): void {
    const current = this.encounter();
    if (next) {
      this.left.delete(next.id);
    }
    if (current && current.id !== next?.id) {
      this.left.add(current.id);
    }
  }

  /** Call just before asking the server for the combat; give the ticket to
   * `applyRead` with the answer. */
  beginRead(): ReadTicket {
    return { seq: ++this.readsStarted, applied: this.applied, patched: this.patched };
  }

  /** The answer to a read. It is dropped (`false`) when a read started later
   * was applied already, or a copy was applied since this one started: that
   * copy is at least as new. A stream event applied in place since it started
   * drops it too (see `patchedSince`): the read may be older than the event. */
  applyRead(ticket: ReadTicket, next: Encounter | null): boolean {
    if (
      ticket.seq < this.lastReadApplied ||
      ticket.applied !== this.applied ||
      ticket.patched !== this.patched
    ) {
      return false;
    }
    this.lastReadApplied = ticket.seq;
    if (!this.seen && next?.status === EncounterStatus.ENDED) {
      this.dismissedId.set(next.id);
    }
    this.seen = true;
    this.noteLeftFight(next);
    noteRead(next?.reactionWindows ?? []);
    this.letGo.clear();
    this.known.set(true);
    this.encounter.set(next);
    this.movedAway.follow(next);
    this.turnLeft.follow(next);
    return true;
  }

  /** A read failed: what is on screen may miss a combat begun meanwhile, unless something newer replaced it since. */
  readFailed(ticket: ReadTicket): void {
    if (ticket.seq >= this.lastReadApplied && ticket.applied === this.applied) {
      this.known.set(false);
    }
  }

  /** Whether an event was applied in place since the read began: the combat on screen is newer than what the read
   * may carry, so the page reads again (the next read begins after the event). */
  patchedSince(ticket: ReadTicket): boolean {
    return ticket.patched !== this.patched;
  }

  /** Whether anything replaced the combat on screen while the read was out: an event applied in place, or an answer to
   * a call. The read was dropped for it, but that answer may be older than a change the read was asked for (the
   * master revealed a monster while the player's own move was answered), so the page reads again: the next read
   * begins after both and shows the newest. A read dropped only because a later read was applied needs none. */
  changedSince(ticket: ReadTicket): boolean {
    return ticket.patched !== this.patched || ticket.applied !== this.applied;
  }

  private logFull = false;

  /** `combat_log_changed`, or a `ready`: read the log again, only what is new unless `full` (the log was rewritten, or who sees what changed). */
  touchLog(full = false): void {
    this.logFull ||= full;
    this.logTick.update((n) => n + 1);
  }

  /** Whether the next read of the log must be the whole log; asking clears it. */
  takeLogFull(): boolean {
    const full = this.logFull;
    this.logFull = false;
    return full;
  }

  /** The windows the stream announced (`reaction_window_opened`) in this page's life: one that was not announced came
   * with a read, after a reload, and its prompt says "Combate atualizado agora.". */
  private readonly announced = new Set<string>();

  noteReactionOpened(windowId: string): void {
    this.announced.add(windowId);
  }

  wasAnnounced(windowId: string): boolean {
    return this.announced.has(windowId);
  }

  /** `reaction_window_closed`: a window closed by itself; the sentence stays until `dismissReactionNotice`. */
  noteReactionClosed(windowId: string, text: string): void {
    this.reactionNotice.set(text ? { windowId, text } : null);
  }

  /** The windows the server said passed by themselves (`reaction_window_closed` with `passedAlone`). */
  private readonly passedAloneIds = signal<ReadonlySet<string>>(new Set());

  /** The server's word on a window that closed (or opened again after an undo): add it when true, drop it when false. */
  notePassedAlone(windowId: string, alone: boolean): void {
    this.passedAloneIds.update((ids) => {
      if (ids.has(windowId) === alone) return ids;
      const next = new Set(ids);
      if (alone) next.add(windowId);
      else next.delete(windowId);
      return next;
    });
  }

  /** Whether the server said this window passed by itself. */
  passedAlone(windowId: string): boolean {
    return this.passedAloneIds().has(windowId);
  }

  dismissReactionNotice(): void {
    this.reactionNotice.set(null);
  }

  clear(): void {
    this.applied++;
    this.letGo.clear();
    this.reactionNotice.set(null);
    this.passedAloneIds.set(new Set());
    this.known.set(false);
    this.encounter.set(null);
    this.turnLeft.follow(null);
    this.dismissedId.set(null);
    this.seen = false;
    this.moving.set(false);
    this.mapOpen.set(false);
  }

  /** "Voltar à sessão" on the summary of an ended combat. */
  dismissEnded(): void {
    const e = this.encounter();
    if (e) {
      this.dismissedId.set(e.id);
    }
  }

  /** The master opens the summary of the closed combat again, from the line of its XP. */
  reopenEnded(): void {
    this.dismissedId.set(null);
  }

  /**
   * `turn_changed`. `false` when the page must read the combat again: it is about a combat the screen doesn't have, it is
   * more than one revision ahead of the copy on screen (the copy lacks what the revisions in between changed, such as a
   * character's hit points, and a patched copy would claim a revision whose data it does not have), or it moves to a
   * combatant who is down, whose start of turn (the death save due) the server sets and the event does not carry, or the
   * turn that ends or begins may be that of a commanded creature's owner (`passesCommandedTurn`), or it begins a new round
   * while a corrected initiative waits (the server puts the waiting totals in force with the round, and the event does not
   * carry them).
   * It patches in place only the very next revision, or an event with no number (a player on a fog map), and only a turn that
   * moves on: a part that ended inside a joint turn is read again.
   */
  applyTurn(turn: TurnChange): boolean {
    const e = this.encounter();
    if (!e || e.id !== turn.encounterId) {
      return false;
    }
    const revision = turn.revision ?? 0;
    if (revision > 0 && revision <= e.revision) {
      return true; // an event no newer than the combat on screen: nothing to patch, nothing to read again
    }
    if (revision > 0 && revision !== e.revision + 1) {
      return false; // a gap: what the revisions in between changed is not in the copy
    }
    if (e.combatants.some((c) => c.id === turn.currentCombatantId && isDown(c))) {
      return false; // a down combatant's turn starts with a death save the server decides
    }
    if (passesCommandedTurn(e, turn.currentCombatantId)) {
      return false;
    }
    if (turn.round > e.round && e.combatants.some((c) => c.initiativeNext !== undefined)) {
      return false; // the round puts the waiting totals in force: a new order
    }
    // A part that ended inside a joint turn moves "current" to another member of the same group, in the same round. The
    // event does not say whose part ended, and a copy that is exactly one revision behind did not take the call that ended
    // it (the part was ended from another screen, or the answer is still on its way): patching only the current
    // combatant would leave the member who ended still acting. The combat is read again.
    if (turn.round === e.round && e.turnGroupIds.includes(turn.currentCombatantId)) {
      return turn.currentCombatantId === e.currentCombatantId;
    }
    this.patched++;
    this.encounter.set({
      ...e,
      // The event was the next revision and the copy took it whole: an older answer arriving now is dropped by `apply`.
      revision: Math.max(e.revision, revision),
      round: turn.round,
      currentCombatantId: turn.currentCombatantId,
      masterTurn: turn.masterTurn,
      // The group belongs to the turn that ended; until the combat is read again the turn is the current combatant's.
      turnGroupIds: [],
      combatants: e.combatants.map((c) => startOfTurn(c, takesTurn(e, turn.currentCombatantId, c))),
    });
    this.turnLeft.follow(this.encounter());
    return true;
  }

  /** A combatant's new square, ahead of the combat: the master's own drop, and `combatant_moved` for a creature of one
   * square. The squeeze of the old square is not true of the new one, so it goes until the server says (see `letGo`).
   * `false` when the page must read the combat again: the combatant is not known (a missed `encounter_changed`), the
   * combat has no map, or the move changes an order to a commanded creature (`changesOrder`; the square is patched all
   * the same). `master`: the reader is the table's master. */
  applyMove(move: CombatantMove, master = false): boolean {
    const e = this.encounter();
    if (!e || e.id !== move.encounterId) {
      return false;
    }
    // A combat without a map has no squares (RN-25): what changed is the movement spent, which only the combat itself says.
    if (isTheatre(e)) {
      return false;
    }
    if (!e.combatants.some((c) => c.id === move.combatantId)) {
      return false;
    }
    this.patched++;
    this.encounter.set({
      ...e,
      combatants: e.combatants.map((c) => (c.id === move.combatantId ? this.movedTo(c, move) : c)),
    });
    return !changesOrder(e, move.combatantId, master);
  }

  private movedTo(c: Combatant, { col, row }: CombatantMove): Combatant {
    const moved = { ...c, placed: true, col, row };
    if (c.col === col && c.row === row) {
      return moved;
    }
    const held = this.letGo.get(c.id);
    if (held && held.col === col && held.row === row) {
      this.letGo.delete(c.id);
      return { ...moved, squeezed: true, squeezedSquares: held.squeezedSquares };
    }
    if (!c.squeezed) {
      return moved;
    }
    this.letGo.set(c.id, { col: c.col, row: c.row, squeezedSquares: c.squeezedSquares });
    return { ...moved, squeezed: false, squeezedSquares: [] };
  }
}
