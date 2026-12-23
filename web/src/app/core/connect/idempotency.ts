import { Code, ConnectError } from '@connectrpc/connect';

import { HeldRollAsked } from '../held-rolls/held-roll-offer';

/** A fresh idempotency key (a UUID). A screen makes one per action and sends
 * it again on a retry: a second call with the same key changes nothing and
 * answers with what the first one did. */
export function newKey(): string {
  return crypto.randomUUID();
}

/**
 * The idempotency key of one action on a screen (a create button, a form), kept across the retries of that
 * action and never reused for a new one.
 *
 * - `keyFor(what)` gives the key for the action `what` describes (the values the request carries). The same
 *   values again are a retry (a second tap, or a try after a lost answer), so the key stays: the server
 *   answers with what the first call made. Other values are another action, so the key is new: the server
 *   refuses ("invalid_argument") a key used again for a different request.
 * - `renew()` is called when the action worked: the next one, even with the same values (two notes with the
 *   same text), is a new action with a new key.
 */
export class ActionKey {
  private key = '';
  private last = '';

  /** `make` mints the keys (a spec passes a counter to see them). A key is minted when an action asks for one. */
  constructor(private readonly make: () => string = newKey) {}

  keyFor(what: unknown): string {
    // BigInt values (a seed) have no JSON form of their own.
    const print = JSON.stringify(what, (_name, value: unknown) =>
      typeof value === 'bigint' ? value.toString() : value,
    );
    if (print !== this.last) {
      this.key = this.make();
      this.last = print;
    }
    return this.key;
  }

  renew(): void {
    this.last = '';
  }
}

/** The codes of a call that got no answer (a network failure reads as `Unknown`): the server may have made the change. */
const NO_ANSWER: ReadonlySet<Code> = new Set([
  Code.Unavailable,
  Code.DeadlineExceeded,
  Code.Unknown,
  Code.Canceled,
]);

export function answerLost(err: unknown): boolean {
  // The roll that waits for a question is the server's answer: nothing was lost.
  return !(err instanceof HeldRollAsked) && NO_ANSWER.has(ConnectError.from(err).code);
}

/** How many unanswered requests are remembered; past it the oldest one is dropped. */
const MAX_PENDING = 32;

/** What to repeat for each request that is still waiting for its answer. */
export class Pending<T> {
  private readonly held = new Map<string, T>();

  get(request: string): T | undefined {
    return this.held.get(request);
  }

  set(request: string, what: T): void {
    this.held.delete(request);
    this.held.set(request, what);
    if (this.held.size > MAX_PENDING) {
      this.held.delete(this.held.keys().next().value!);
    }
  }

  forget(request: string): void {
    this.held.delete(request);
  }
}
