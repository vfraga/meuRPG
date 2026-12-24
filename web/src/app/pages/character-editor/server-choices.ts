import { signal } from '@angular/core';

import type { ChoicesPreviewVm } from './character-editor.types';

/** How long the draft rests before the server is asked: a run of keystrokes (a favored enemy's race) asks once. */
const PAUSE_MS = 300;

/**
 * Whether two answers say the same: a signal set with an equal answer would still notify, and an effect that reads the
 * draft the answer feeds (the spell sections, the hit points) would ask again, for ever, with nothing changed.
 */
export function sameAnswer<T>(a: T | null, b: T): boolean {
  return a !== null && JSON.stringify(a) === JSON.stringify(b);
}

/** What `ServerChoices` needs to know beyond the question itself. */
export interface ServerChoicesHooks<T> {
  /** What the question would send now, as text: a change of it is a new version, told or not. */
  readonly requestKey?: () => string;
  /** An answer about the draft as it is landed (never an older one). */
  readonly landed?: (res: T) => void;
}

/**
 * The one owner of what the server said about which draft: the choices it reads in the draft on screen
 * (`PreviewChoices`, PM-05). The browser knows no rule: which choices a race and a class ask, what each option stores
 * and what is still open are the server's answer. Each change of what is asked raises a version and starts a pause; an
 * answer lands only for the current version, an older one is dropped; while one is on the way the last stays; a draft
 * the server cannot read yet (no race or class) shows none; a call that fails keeps the last answer. `fresh` gives the
 * answer about the current version to whoever waits for it, on one request.
 */
export class ServerChoices<T = ChoicesPreviewVm> {
  /** The newest answer, `null` while the draft has none to show. */
  readonly answer = signal<T | null>(null);

  /** The call for the draft as it is failed: the answer on screen is about an older one. */
  readonly failed = signal(false);

  /** Whether the newest answer was asked for the input of the answer before it (`true` for the first). */
  sameInput = true;

  private timer: ReturnType<typeof setTimeout> | null = null;
  private version = 0;
  private versionKey: string | null = null;
  /** False for a version `fresh` found by itself, until `draftChanged` says the same change. */
  private told = true;
  private stamp: unknown;
  private landedVersion = -1;
  private landedKey: string | null = null;
  /** What the newest answer was asked with. */
  private landedRequest: { readonly key: string | null; readonly stamp: unknown } | null = null;
  private travelling: { readonly version: number; readonly promise: Promise<T> } | null = null;
  private stops = 0;

  /** `inputKey` says what the person entered, as text: it is read when each ask starts. */
  constructor(
    private readonly ask: () => Promise<T>,
    private readonly inputKey?: () => string,
    private readonly hooks: ServerChoicesHooks<T> = {},
  ) {}

  /**
   * The draft may have changed. `ready` is false while it lacks what the server needs (a race and a class). `stamp` is
   * what the server's answer also depends on beside the request (the page's lists of content).
   */
  draftChanged(ready: boolean, stamp?: unknown): void {
    if (!ready) {
      this.raise(null);
      this.answer.set(null);
      return;
    }
    const key = this.hooks.requestKey?.() ?? null;
    const seen = !this.told && key === this.versionKey && stamp === this.stamp;
    this.stamp = stamp;
    this.told = true;
    // The change `fresh` saw before it was said: what it asked, or what landed, stands.
    if (
      seen &&
      (this.travelling?.version === this.version || this.landedVersion === this.version)
    ) {
      return;
    }
    this.raise(key);
    this.timer = setTimeout(() => {
      this.timer = null;
      // A call that fails keeps the last answer: a blip must not take the step away from under the person.
      this.send().catch(() => undefined);
    }, PAUSE_MS);
  }

  /** Whether the answer on screen was asked with what would be asked now, whatever is on its way. */
  isCurrent(): boolean {
    const key = this.hooks.requestKey?.();
    if (this.answer() === null) {
      return false;
    }
    return key === undefined
      ? this.landedVersion === this.version
      : this.landedRequest?.key === key && this.landedRequest.stamp === this.stamp;
  }

  /**
   * The answer about the draft as it is now: at once when it has landed, else by the request that travels for it, else
   * asked now (the pause is cut). A draft that changes meanwhile is waited for. Rejects with the server's error.
   */
  async fresh(): Promise<T> {
    const stops = this.stops;
    for (;;) {
      this.sync();
      const current = this.answer();
      if (this.landedVersion === this.version && current !== null) {
        return current;
      }
      const mine = this.version;
      this.clearTimer();
      let res: T;
      try {
        res = await this.send();
      } catch (err) {
        this.sync();
        if (stops === this.stops && mine !== this.version) {
          continue;
        }
        throw err;
      }
      if (stops !== this.stops) {
        throw new Error('stopped');
      }
      this.sync();
      if (mine === this.version) {
        return res;
      }
    }
  }

  /** The page is gone: nothing more is asked, and no late answer lands. */
  stop(): void {
    this.stops++;
    this.raise(null);
    this.landedKey = null;
    this.answer.set(null);
  }

  /** A new version of the question: nothing asked before lands. */
  private raise(key: string | null): void {
    this.version++;
    this.versionKey = key;
    this.failed.set(false);
    this.clearTimer();
  }

  /** A draft that changed before anybody said so is a new version all the same. */
  private sync(): void {
    const key = this.hooks.requestKey?.();
    if (key !== undefined && key !== this.versionKey) {
      this.raise(key);
      this.told = false;
    }
  }

  /** The request of the current version: the one that travels, or a new one. */
  private send(): Promise<T> {
    if (this.travelling?.version === this.version) {
      return this.travelling.promise;
    }
    const mine = this.version;
    const key = this.inputKey?.() ?? '';
    const promise = new Promise<T>((resolve) => resolve(this.ask())).then(
      (res) => {
        this.arrived(mine);
        this.sync();
        if (mine === this.version) {
          this.land(res, key);
        }
        return res;
      },
      (err: unknown) => {
        this.arrived(mine);
        this.sync();
        this.failed.set(mine === this.version && !this.isCurrent());
        throw err;
      },
    );
    this.travelling = { version: mine, promise };
    return promise;
  }

  private arrived(version: number): void {
    if (this.travelling?.version === version) {
      this.travelling = null;
    }
  }

  private land(res: T, key: string): void {
    this.failed.set(false);
    this.landedVersion = this.version;
    this.landedRequest = { key: this.versionKey, stamp: this.stamp };
    this.sameInput = this.landedKey === null || this.landedKey === key;
    this.landedKey = key;
    if (!sameAnswer(this.answer(), res)) {
      this.answer.set(res);
    }
    this.hooks.landed?.(res);
  }

  private clearTimer(): void {
    if (this.timer !== null) {
      clearTimeout(this.timer);
      this.timer = null;
    }
  }
}
