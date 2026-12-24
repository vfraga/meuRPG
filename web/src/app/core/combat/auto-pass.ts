import { DestroyRef, computed, effect, inject, signal, untracked } from '@angular/core';
import { Code, ConnectError } from '@connectrpc/connect';

import {
  type Encounter,
  type OpportunityOffer,
  ReactionKind,
  ReadiedKind,
  type ReactionWindow,
} from '../../../gen/meurpg/play/v1/combat_pb';
import type { CombatClient } from './combat-client';
import type { CombatState } from './combat-state';
import { attackWaits, barText, offersToAnswer, reactorIsMasters } from './opportunity';
import { revealBarText } from './hidden-reveal';
import { AutoPassClock, autoPassKey, autoPassText } from './reaction-autopass';
import { readiedOfWindow } from './reaction-readied';
import { masterAnsweringText, masterBarWait, rollingDice } from './readied-wait';
import { holdingWindows, openWindows } from './reactions';
import { windowsBarText } from './reaction-master';

/** How often the master's screen looks at the clock of the automatic pass of a player's optional reaction. */
const AUTO_PASS_TICK_MS = 1000;

/** The failures of the pass that are the network's, not a refusal: the pass may be sent again. */
const RETRYABLE: ReadonlySet<Code> = new Set([
  Code.Unavailable,
  Code.DeadlineExceeded,
  Code.Unknown,
  Code.Internal,
  Code.Aborted,
]);

/** What `MasterAutoPass` reads from the screen it serves. */
export interface AutoPassContext {
  readonly api: Pick<CombatClient, 'attacks' | 'moves'>;
  readonly campaignId: () => string;
  readonly encounter: () => Encounter | null;
  readonly isMaster: () => boolean;
  readonly state: () => CombatState;
  /** The windows the master is answering on this screen: their pass is not sent (#938). */
  readonly held?: () => ReadonlySet<string>;
}

/** The offers of an opportunity attack that a player's character answers, which pass after 30 s like any optional reaction,
 * without the ones whose attack waits. */
export function autoPassOffers(e: Encounter): OpportunityOffer[] {
  return offersToAnswer(e).filter((o) => !reactorIsMasters(e, o) && !attackWaits(e, o));
}

/**
 * The master's bar: "Esperando a sua resposta: escondidas atingidas", or "Esperando a sua reação: Goblin 2", with the time
 * left of the automatic pass when a player's optional reaction has a clock (`left`, by window id).
 */
export function masterWaitNote(
  e: Encounter,
  left: Readonly<Record<string, number>>,
  playerName: (characterId: string) => string,
  /** Whether a readied window's held action is released on the map: only then is the mark "on the map" (a player choosing targets sets it too). */
  onMap: (w: ReactionWindow) => boolean = (w) => readiedOfWindow(e, w)?.kind === ReadiedKind.MOVE,
  /** The readied windows the master is answering on this screen (#938). */
  answering: ReadonlySet<string> = new Set(),
): string {
  const other = revealBarText(e) || barText(e, playerName);
  if (other) {
    return other;
  }
  const mine = openWindows(e).find((w) => answering.has(w.id));
  if (mine) {
    return masterAnsweringText(mine.reactorLabel, left[mine.id]);
  }
  const soonest = Math.min(...Object.values(left));
  const text = windowsBarText(e);
  // A readied window says where its player is, and counts a minute as a minute (#857).
  const readied = holdingWindows(e).find(
    (w) => w.kind === ReactionKind.READIED && left[w.id] === soonest,
  );
  if (readied && text && Number.isFinite(soonest)) {
    const dice = rollingDice(readied);
    return masterBarWait(
      readied.reactorLabel,
      !dice && readied.rolling && onMap(readied),
      soonest,
      dice,
    );
  }
  return text && Number.isFinite(soonest)
    ? `${text} · ${autoPassText(soonest).toLowerCase()}`
    : text;
}

/**
 * The master's screen passes by itself the optional reactions and the opportunity attacks a player leaves unanswered
 * (`AUTO_PASS_SECONDS`): a second-by-second clock runs while any is waiting, and each one that is due is sent with a key of
 * its own (two tabs, or a retry, never answer twice). Call it in an injection context (a field initializer): it watches the
 * combat with an effect and stops its timer with the screen.
 */
export class MasterAutoPass {
  private readonly windowsClock = new AutoPassClock();
  /** The same clock for the opportunity attacks a player's character may take and has not answered. */
  private readonly offersClock = new AutoPassClock();
  private readonly now = signal(Date.now());
  /** The monotonic clock of the readied wait (`performance.now()`): a step of the wall clock does not move the 120 s. */
  private readonly mono = signal(performance.now());
  private timer: ReturnType<typeof setInterval> | undefined;

  /** The seconds left of each player's optional reaction the master's screen passes by itself, by window id. */
  readonly windowsLeft = computed<Readonly<Record<string, number>>>(() =>
    this.secondsLeft(this.windowsClock, (e) => holdingWindows(e).map((w) => w.id)),
  );
  /** The seconds left of each such offer the master's screen passes by itself, by offer id. */
  readonly offersLeft = computed<Readonly<Record<string, number>>>(() =>
    this.secondsLeft(this.offersClock, (e) => autoPassOffers(e).map((o) => o.id)),
  );

  /** The master's band: what he waits for, with the time left (`masterWaitNote`). */
  note(e: Encounter, playerName: (characterId: string) => string): string {
    return masterWaitNote(e, this.windowsLeft(), playerName, undefined, this.ctx.held?.());
  }

  constructor(private readonly ctx: AutoPassContext) {
    inject(DestroyRef).onDestroy(() => clearInterval(this.timer));
    effect(() => {
      const e = this.ctx.encounter();
      const master = this.ctx.isMaster();
      untracked(() =>
        this.watch(master && e ? holdingWindows(e) : [], master && e ? autoPassOffers(e) : []),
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

  /** Starts (or stops) the second-by-second clock of the automatic pass for the windows the master's screen waits on. */
  private watch(windows: readonly ReactionWindow[], offers: readonly OpportunityOffer[]): void {
    const now = Date.now();
    const mono = performance.now();
    this.windowsClock.sync(windows, now, mono);
    this.offersClock.syncIds(
      offers.map((o) => o.id),
      now,
    );
    this.now.set(now);
    this.mono.set(mono);
    const running = this.timer !== undefined;
    if (this.windowsClock.soonest(now, mono) === null && this.offersClock.soonest(now) === null) {
      clearInterval(this.timer);
      this.timer = undefined;
    } else if (!running) {
      this.timer = setInterval(() => this.tick(), AUTO_PASS_TICK_MS);
    }
  }

  private tick(): void {
    const now = Date.now();
    const mono = performance.now();
    this.now.set(now);
    this.mono.set(mono);
    const e = this.ctx.encounter();
    if (!e) {
      return;
    }
    // Decide from the windows as the server sent them, not as the last effect saw them.
    this.windowsClock.sync(this.ctx.isMaster() ? holdingWindows(e) : [], now, mono);
    for (const id of this.windowsClock.due(now, mono)) {
      void this.passWindow(e.id, id);
    }
    for (const id of this.offersClock.due(now)) {
      void this.passOffer(e.id, id);
    }
  }

  /** The same "Seguir sem esperar" the master taps, with a key of its own; a refusal (answered meanwhile) is ignored quietly. */
  private async passOffer(encounterId: string, offerId: string): Promise<void> {
    try {
      const res = await this.ctx.api.moves.skipOpportunity(
        this.ctx.campaignId(),
        encounterId,
        offerId,
        autoPassKey(offerId),
      );
      this.ctx.state().apply(res);
    } catch (err) {
      if (!(err instanceof ConnectError) || RETRYABLE.has(err.code)) {
        this.offersClock.release(offerId);
      }
    }
  }

  /** The same "Deixar passar" the master taps, with a key of its own; a refusal (answered meanwhile) is ignored quietly. */
  private async passWindow(encounterId: string, windowId: string): Promise<void> {
    try {
      const res = await this.ctx.api.attacks.answerReaction(
        this.ctx.campaignId(),
        encounterId,
        windowId,
        { use: false },
        autoPassKey(windowId),
      );
      this.ctx.state().apply(res.encounter);
    } catch (err) {
      if (!(err instanceof ConnectError) || RETRYABLE.has(err.code)) {
        this.windowsClock.release(windowId);
      }
    }
  }
}
