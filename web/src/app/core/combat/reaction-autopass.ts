import { ReactionKind, type ReactionWindow } from '../../../gen/meurpg/play/v1/combat_pb';
import { AUTO_PASS_SECONDS, ROLLING_WAIT_SECONDS, clockText } from './reaction-clock';
import { readiedSecondsLeft } from './readied-wait';
import { cameToMaster, isOpen } from './reactions';
import { beginningWait } from './release-mark';

export { AUTO_PASS_SECONDS, ROLLING_WAIT_SECONDS, clockText };

const MS_PER_SECOND = 1000;

/** `seconds` held between 0 and `max`. */
function clamp(seconds: number, max: number): number {
  return Math.min(max, Math.max(0, seconds));
}

/** What is left at `now` of the 30 s of a first look that began at `since`, rounded up. */
function firstLookLeft(since: number, now: number): number {
  return Math.ceil(AUTO_PASS_SECONDS - (now - since) / MS_PER_SECOND);
}

/**
 * The reactions a player may leave unanswered: using one is a choice, so not answering is the same as "Deixar passar".
 * A readied action fired by the master (READIED) is one too: its row is then ignored, and the reaction stays.
 * So is a reaction feature whose trigger happened (FEATURE): the player uses it or lets it pass. A hidden creature's window
 * comes with `unanswered` from the start, so it is the master's and nothing passes it. A readied action's window is never one that came to the master (`cameToMaster`).
 * While a readied attack's roll is held for other reactions, the server sends its window with `answerNow` false: it does not pass.
 */
const OPTIONAL_KINDS: ReadonlySet<ReactionKind> = new Set([
  ReactionKind.SHIELD,
  ReactionKind.UNCANNY_DODGE,
  ReactionKind.HELLISH_REBUKE,
  ReactionKind.COUNTERSPELL,
  ReactionKind.CUTTING_WORDS,
  ReactionKind.DEFLECT_MISSILES,
  ReactionKind.MANEUVER_REDUCE,
  ReactionKind.PROTECTION,
  ReactionKind.FEATHER_FALL,
  ReactionKind.SLOW_FALL,
  ReactionKind.READIED,
  ReactionKind.FEATURE,
]);

/**
 * Whether the window is an optional reaction: never a saving throw (concentration, an effect's, the Repreensão Infernal
 * second step), a contest or the master's check, which are answered with other calls or have to be rolled. (An
 * opportunity attack is optional too, but it is not a window: it has its own clock, over the offers.)
 */
export function isOptionalReaction(w: ReactionWindow): boolean {
  return OPTIONAL_KINDS.has(w.kind) && !w.secondStep && isOpen(w);
}

/** A window the master's screen passes after `AUTO_PASS_SECONDS`: an optional reaction of a player whose turn to answer it is. */
export function autoPasses(w: ReactionWindow): boolean {
  // A window that came to the master (`unanswered`) waits for his answer: the server handed it over, nothing passes it by itself.
  return isOptionalReaction(w) && w.reactorIsPlayer && w.answerNow && !cameToMaster(w);
}

/** Where a UUID keeps its version and variant digits ("xxxxxxxx-xxxx-Vxxx-Nxxx-xxxxxxxxxxxx"). */
const UUID_VERSION_AT = 14;
const UUID_VARIANT_AT = 19;
const HEX_MAX = 15;
const HEX = 16;

/**
 * The idempotency key of the automatic pass of a window: two tabs, or a retry, never answer twice. The server takes
 * only a UUID as a key, so it is the window's own id with every hex digit flipped, but the version and variant ones:
 * another UUID, the same on every screen.
 */
export function autoPassKey(windowId: string): string {
  return windowId
    .toLowerCase()
    .replace(/[0-9a-f]/g, (d, at: number) =>
      at === UUID_VERSION_AT || at === UUID_VARIANT_AT
        ? d
        : (HEX_MAX - parseInt(d, HEX)).toString(HEX),
    );
}

/**
 * The clock of the automatic pass: when this screen first saw each window waiting for its player's answer. In memory
 * only; a reload starts the 30 s again.
 */
export class AutoPassClock {
  private readonly seen = new Map<string, number>();
  /** When this screen first saw each window marked as being rolled: the longer wait counts from here. */
  private readonly rollingSince = new Map<string, number>();
  /**
   * The readied windows as the screen last read them, with the time of that read on the monotonic clock (`performance.now()`): their
   * wait is the server's (`waited_ms` as read, plus the time since), not the device's clock set against `wait_began_at` (#857).
   */
  private readonly readied = new Map<
    string,
    { readonly w: ReactionWindow; readonly readAt: number }
  >();
  private readonly sent = new Set<string>();
  /** The windows the master is answering on this screen (`hold`), also while they stop waiting for a moment. */
  private holding: ReadonlySet<string> = new Set();
  /** When the master went back from each window he was answering: from here it waits at least `AUTO_PASS_SECONDS`. */
  private readonly wentBack = new Map<string, number>();

  /**
   * The windows this screen does not pass from `now` on, for the master is answering them. Their time runs on all the same (another screen
   * of the master's passes them when it ends), and `secondsLeft` says it. One that leaves the list waits at least the 30 s
   * of a first look, so the master can act on the window he was holding.
   */
  hold(windowIds: ReadonlySet<string>, now: number): void {
    for (const id of this.holding) {
      if (!windowIds.has(id) && this.seen.has(id)) {
        this.wentBack.set(id, now);
      }
    }
    for (const id of windowIds) {
      this.wentBack.delete(id);
    }
    this.holding = windowIds;
  }

  /** Looks at the open windows at `now` (ms; `mono` is the monotonic stamp of the same moment): forgets the gone ones, starts the clock of the new ones. */
  sync(windows: readonly ReactionWindow[], now: number, mono: number = now): void {
    const waiting = windows.filter(autoPasses);
    this.syncIds(
      waiting.map((w) => w.id),
      now,
    );
    const ids = new Set(waiting.filter((w) => w.kind === ReactionKind.READIED).map((w) => w.id));
    for (const id of [...this.readied.keys()]) {
      if (!ids.has(id)) {
        this.readied.delete(id);
      }
    }
    for (const w of waiting) {
      if (w.kind === ReactionKind.READIED) {
        // The same read seen again keeps its stamp; a new read (a new object, with its own `waited_ms`) takes this one.
        if (this.readied.get(w.id)?.w !== w) {
          this.readied.set(w.id, { w, readAt: mono });
        }
      } else if (w.rolling && !this.rollingSince.has(w.id)) {
        this.rollingSince.set(w.id, now);
      }
    }
  }

  /** The same for any list of ids waiting for a player (an opportunity attack's offer): the ones gone are forgotten. */
  syncIds(ids: Iterable<string>, now: number): void {
    const waiting = new Set(ids);
    for (const id of [...this.seen.keys()]) {
      if (!waiting.has(id)) {
        this.seen.delete(id);
        this.rollingSince.delete(id);
        this.wentBack.delete(id);
        // One that waits again is a new wait: a pass the server refused meanwhile does not count.
        this.sent.delete(id);
      }
    }
    for (const id of waiting) {
      if (!this.seen.has(id)) {
        this.seen.set(id, now);
      }
    }
  }

  /** The seconds left of a window (rounded up, never below 0), or `null` for one with no clock. */
  secondsLeft(windowId: string, now: number, mono: number = now): number | null {
    const left = this.ownSecondsLeft(windowId, now, mono);
    const back = this.wentBack.get(windowId);
    return left === null || back === undefined
      ? left
      : Math.max(left, clamp(firstLookLeft(back, now), AUTO_PASS_SECONDS));
  }

  /** The same by the window's own time, without the 30 s the master gets when he goes back. */
  private ownSecondsLeft(windowId: string, now: number, mono: number): number | null {
    const since = this.seen.get(windowId);
    if (since === undefined) {
      return null;
    }
    // A readied window: the 30 s, then the one wait of 2 minutes the server dates from the player's first entry on the map.
    const held = this.readied.get(windowId);
    if (held) {
      return readiedSecondsLeft(held.w, since, now, held.readAt, mono);
    }
    // A window its player is rolling waits longer, counted from when this screen saw the mark (never shorter than
    // what was left: the 30 s may be nearly up when the mark arrives).
    const rolling = this.rollingSince.get(windowId);
    if (rolling !== undefined) {
      return clamp(
        Math.ceil(ROLLING_WAIT_SECONDS - (now - rolling) / MS_PER_SECOND),
        ROLLING_WAIT_SECONDS,
      );
    }
    return Math.max(0, firstLookLeft(since, now));
  }

  /** Whether the window's player said they are rolling (the master's card reads "Rolando…"). */
  isRolling(windowId: string): boolean {
    return this.rollingSince.has(windowId);
  }

  /** The windows whose 30 s are up and were not passed yet: each is returned once while it stays in the list. One the master's release is beginning the wait of waits for that call (checked again on the next tick). */
  due(now: number, mono: number = now): string[] {
    const ids = [...this.seen.keys()].filter(
      (id) =>
        !this.sent.has(id) &&
        !this.holding.has(id) &&
        !beginningWait(id) &&
        this.secondsLeft(id, now, mono) === 0,
    );
    for (const id of ids) {
      this.sent.add(id);
    }
    return ids;
  }

  /** A pass that failed for a reason that is not a refusal (the network): its window may be sent again. */
  release(windowId: string): void {
    this.sent.delete(windowId);
  }

  /** The least seconds left among the windows with a clock, or `null` when none. */
  soonest(now: number, mono: number = now): number | null {
    const left = [...this.seen.keys()].map((id) => this.secondsLeft(id, now, mono) ?? Infinity);
    return left.length === 0 ? null : Math.min(...left);
  }
}

/** "Passa sozinho em 24 s". */
export function autoPassText(seconds: number): string {
  return `Passa sozinho em ${seconds} s`;
}

/** What the player reads on their own prompt: "Se você não responder, passa sozinho em 24 s.". */
export function playerAutoPassText(seconds: number): string {
  return `Se você não responder, passa sozinho em ${seconds} s.`;
}

/**
 * The seconds left on the player's own prompt, counted from when it opened (`openedAt`, ms). The player's client never
 * answers by itself: the master's screen sends the pass.
 */
export function playerSecondsLeft(openedAt: number, now: number): number {
  return Math.max(0, Math.ceil(AUTO_PASS_SECONDS - (now - openedAt) / MS_PER_SECOND));
}

/** The master's card while the player rolls: "Rolando… passa sozinho em 1 min 52 s". */
export function rollingText(seconds: number): string {
  return `Rolando… ${autoPassText(seconds).toLowerCase()}`;
}

/** What the player reads once they are rolling, in both steps: how long the table waits for the die. */
export function playerRollingText(seconds: number): string {
  return `Você está rolando: a mesa espera ${clockText(seconds)}. Depois disso a reação passa sozinha.`;
}

/** What the player of a readied action reads once they are choosing its targets: the table waits the longer time. */
export function playerChoosingText(seconds: number): string {
  return `Você está escolhendo: a mesa espera ${clockText(seconds)}. Depois disso, passa sozinho.`;
}

/** The seconds left of the longer wait, counted from when the player said they were rolling (`startedAt`, ms). */
export function playerRollingSecondsLeft(startedAt: number, now: number): number {
  // The screen's clock ticks once a second, so `now` can be a hair older than `startedAt`: never above the wait.
  return clamp(
    Math.ceil(ROLLING_WAIT_SECONDS - (now - startedAt) / MS_PER_SECOND),
    ROLLING_WAIT_SECONDS,
  );
}
