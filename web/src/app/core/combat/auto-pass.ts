import { DestroyRef, computed, effect, inject, signal, untracked } from '@angular/core';

import {
  type Encounter,
  type OpportunityOffer,
  ReactionKind,
  ReadiedKind,
  type ReactionWindow,
} from '../../../gen/meurpg/play/v1/combat_pb';
import { attackWaits, offersToAnswer, reactorIsMasters } from './opportunity';
import { revealBarText } from './hidden-reveal';
import { AutoPassClock, autoPassText } from './reaction-autopass';
import { readiedOfWindow } from './reaction-readied';
import { masterAnsweringText, masterBarWait, rollingDice } from './readied-wait';
import { holdingWindows, openWindows } from './reactions';
import { tableWaits } from './reaction-master';

/** How often the master's screen counts down the automatic pass of a player's optional reaction. */
const AUTO_PASS_TICK_MS = 1000;

/** What `MasterAutoPass` reads from the screen it serves. */
export interface AutoPassContext {
  readonly encounter: () => Encounter | null;
  readonly isMaster: () => boolean;
  /** The windows the master is answering on this screen: once he goes back, each counts at least 30 s (#938). */
  readonly held?: () => ReadonlySet<string>;
}

/** The offers of an opportunity attack that a player answers (for their character or their creature), which pass after 30 s like
 * any optional reaction, without the ones whose attack waits. */
export function autoPassOffers(e: Encounter): OpportunityOffer[] {
  return offersToAnswer(e).filter((o) => !reactorIsMasters(e, o) && !attackWaits(e, o));
}

/** The windows of the reactions: an opportunity attack's offer has one too (`OPPORTUNITY`, the offer's id), passed by its own call. */
function reactionsOf(e: Encounter): readonly ReactionWindow[] {
  return holdingWindows(e).filter((w) => w.kind !== ReactionKind.OPPORTUNITY);
}

/** The windows of the offers a player answers, which carry each offer's start. */
function offerWindowsOf(e: Encounter): readonly ReactionWindow[] {
  const offers = new Set(autoPassOffers(e).map((o) => o.id));
  return e.reactionWindows.filter((w) => w.kind === ReactionKind.OPPORTUNITY && offers.has(w.id));
}

/**
 * The master's bar: "Esperando a sua resposta: escondidas atingidas", or "Esperando a sua reação: Goblin 2", with the time
 * left of the automatic pass when a player's optional reaction has a clock (`left`, by window id).
 */
export function masterWaitNote(
  e: Encounter,
  left: Readonly<Record<string, number>>,
  /** Whether a readied window's held action is released on the map: only then is the mark "on the map" (a player choosing targets sets it too). */
  onMap: (w: ReactionWindow) => boolean = (w) => readiedOfWindow(e, w)?.kind === ReadiedKind.MOVE,
  /** The readied windows the master is answering on this screen (#938). */
  answering: ReadonlySet<string> = new Set(),
): string {
  const reveal = revealBarText(e);
  if (reveal) {
    return reveal;
  }
  const mine = openWindows(e).find((w) => answering.has(w.id));
  if (mine) {
    return masterAnsweringText(mine.reactorLabel);
  }
  const soonest = Math.min(...Object.values(left));
  const { text, roll } = tableWaits(e);
  // A readied window says where its player is, and counts a minute as a minute (#857), while that player alone is awaited.
  const readied = holdingWindows(e).find(
    (w) => w.kind === ReactionKind.READIED && left[w.id] === soonest,
  );
  if (
    readied &&
    Number.isFinite(soonest) &&
    text === `Esperando a reação de ${readied.reactorLabel}`
  ) {
    const dice = rollingDice(readied);
    return masterBarWait(
      readied.reactorLabel,
      !dice && readied.rolling && onMap(readied),
      soonest,
      dice,
    );
  }
  // The master's own roll has no clock, whatever another window counts.
  return text && !roll && Number.isFinite(soonest)
    ? `${text} · ${autoPassText(soonest).toLowerCase()}`
    : text;
}

/**
 * The master's count of the optional reactions and the opportunity attacks a player leaves unanswered (the ones the server gave a
 * start, `opened_at`): a second-by-second clock runs while any is waiting. The server passes each one when its time is up; this
 * screen sends nothing. Call it in an injection context (a field initializer): it watches the combat with an effect and stops its
 * timer with the screen.
 */
export class MasterAutoPass {
  private readonly windowsClock = new AutoPassClock();
  /** The same clock for the opportunity attacks a player's character or creature may take and has not answered. */
  private readonly offersClock = new AutoPassClock();
  private readonly now = signal(Date.now());
  /** The monotonic clock of the readied wait (`performance.now()`): a step of the wall clock does not move the 120 s. */
  private readonly mono = signal(performance.now());
  private timer: ReturnType<typeof setInterval> | undefined;

  /** The seconds left of each player's optional reaction before it passes by itself, by window id. */
  readonly windowsLeft = computed<Readonly<Record<string, number>>>(() =>
    this.secondsLeft(this.windowsClock, (e) => reactionsOf(e).map((w) => w.id)),
  );
  /** The seconds left of each such offer before it passes by itself, by offer id. */
  readonly offersLeft = computed<Readonly<Record<string, number>>>(() =>
    this.secondsLeft(this.offersClock, (e) => autoPassOffers(e).map((o) => o.id)),
  );

  /** The master's band: what he waits for, with the time left (`masterWaitNote`). */
  note(e: Encounter): string {
    return masterWaitNote(e, this.windowsLeft(), undefined, this.ctx.held?.());
  }

  constructor(private readonly ctx: AutoPassContext) {
    inject(DestroyRef).onDestroy(() => clearInterval(this.timer));
    effect(() => {
      const e = this.ctx.encounter();
      const master = this.ctx.isMaster();
      untracked(() =>
        this.watch(master && e ? reactionsOf(e) : [], master && e ? offerWindowsOf(e) : []),
      );
    });
    effect(() => {
      const held = this.ctx.held?.();
      if (held) {
        untracked(() => this.hold(held));
      }
    });
  }

  private hold(held: ReadonlySet<string>): void {
    const now = Date.now();
    this.windowsClock.hold(held, now);
    this.now.set(now);
    this.mono.set(performance.now());
  }

  private secondsLeft(clock: AutoPassClock, idsOf: (e: Encounter) => string[]) {
    const now = this.now();
    const mono = this.mono();
    const e = this.ctx.encounter();
    const left: Record<string, number> = {};
    if (!e || !this.ctx.isMaster()) {
      return left;
    }
    for (const id of idsOf(e)) {
      const s = clock.secondsLeft(id, now, mono);
      if (s !== null) {
        left[id] = s;
      }
    }
    return left;
  }

  /** Starts (or stops) the second-by-second clock for the windows the master's screen waits on. */
  private watch(windows: readonly ReactionWindow[], offers: readonly ReactionWindow[]): void {
    const now = Date.now();
    const mono = performance.now();
    this.windowsClock.sync(windows, mono);
    this.offersClock.sync(offers, mono);
    this.now.set(now);
    this.mono.set(mono);
    const running = this.timer !== undefined;
    if (!this.windowsClock.running() && !this.offersClock.running()) {
      clearInterval(this.timer);
      this.timer = undefined;
    } else if (!running) {
      this.timer = setInterval(() => this.tick(), AUTO_PASS_TICK_MS);
    }
  }

  private tick(): void {
    this.now.set(Date.now());
    this.mono.set(performance.now());
  }
}
