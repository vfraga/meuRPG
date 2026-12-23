import { createClient } from '@connectrpc/connect';
import { CombatService } from '../../../gen/meurpg/play/v1/combat_pb';
import type { MasterRule } from '../../../gen/meurpg/play/v1/rule_warning_pb';
import { answerLost, newKey, Pending } from '../connect/idempotency';
import { CONNECT_TRANSPORT } from '../connect/transport';
import { inject } from '@angular/core';

/** What the parts of the combat client share: the generated client and the keyed sender. */
export class CombatClientBase {
  readonly client = createClient(CombatService, inject(CONNECT_TRANSPORT));
  /** The key of each change still waiting for its answer, by the request it carries. */
  private readonly sending = new Map<string, string>();

  /** The rules of each confirmed change still without an answer, by the request without them. */
  private readonly unanswered = new Pending<MasterRule[]>();

  /**
   * Sends a change under the key of its request: the same request again (a second tap, or a try after a lost
   * answer) keeps the key, so the server answers with what the first call did; other values are another change
   * with a new key. Once the change worked the next one, even with the same values (two equal hits), is new.
   * `confirmed` are the rules the master confirmed. When the answer to such a request is lost, the same request
   * sent without them goes with them and with its key, until the server answers.
   * A `given` key is the caller's, kept across its own retries.
   */
  async keyed<T>(
    what: readonly unknown[],
    call: (key: string, rules: MasterRule[] | undefined) => Promise<T>,
    given?: string,
    confirmed?: readonly MasterRule[],
  ): Promise<T> {
    if (given !== undefined) {
      return call(given, confirmed?.length ? [...confirmed] : undefined);
    }
    const request = printOf(what);
    const rules = confirmed?.length ? [...confirmed] : this.unanswered.get(request);
    const print = rules ? printOf([...what, rules]) : request;
    let key = this.sending.get(print);
    if (key === undefined) {
      key = newKey();
      this.sending.set(print, key);
    }
    if (rules) {
      this.unanswered.set(request, rules);
    }
    try {
      const res = await call(key, rules);
      this.sending.delete(print);
      if (rules) {
        this.unanswered.forget(request);
      }
      return res;
    } catch (err) {
      if (rules && !answerLost(err)) {
        this.sending.delete(print);
        this.unanswered.forget(request);
      }
      throw err;
    }
  }
}

function printOf(what: readonly unknown[]): string {
  return JSON.stringify(what, (_name, value: unknown) =>
    typeof value === 'bigint' ? value.toString() : value,
  );
}
