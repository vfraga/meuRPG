import { Code, ConnectError } from '@connectrpc/connect';
import { computed, linkedSignal } from '@angular/core';

/** How many d20 one ray takes. */
export type RayCount = 1 | 2;

/** What the server said the rays take, once a cast was refused for it. */
export interface RayDiceAsk {
  /** The d20 of every ray, in the order of the rays. */
  readonly counts: readonly RayCount[];
  /** The ray the refusal names (0 is the first): its fields are typed again. */
  readonly from: number;
  /** The sentence for the person, with no reason: what a hidden effect does is not told. */
  readonly alert: string;
}

/** The ray (0 is the first) and the d20 it takes, from "ray_rolls[N]: the roll takes M d20"; `null` for any other message. */
export function rayDiceRefusal(message: string): { ray: number; count: RayCount } | null {
  const found = /ray_rolls\[(\d+)\]: the roll takes ([12]) d20/.exec(message);
  return found ? { ray: Number(found[1]), count: Number(found[2]) as RayCount } : null;
}

/** "Este raio leva só um d20: digite de novo." / "Os raios 2 e 3 levam dois d20 cada: digite os dois de cada um." */
function sentence(rays: readonly number[], count: RayCount): string {
  const several = rays.length > 1;
  const names = several
    ? `Os raios ${rays.slice(0, -1).join(', ')} e ${rays[rays.length - 1]}`
    : 'Este raio';
  const takes = several ? 'levam' : 'leva';
  const each = several ? ' cada' : '';
  return count === 1
    ? `${names} ${takes} só um d20${each}: digite de novo.`
    : `${names} ${takes} dois d20${each}: digite os dois${several ? ' de cada um' : ''}.`;
}

/**
 * The d20 each ray of a cast takes when the server says it is not the number asked (Zombaria Viciosa counts for the first
 * attack roll alone, so the rays after it take another number). Nothing is known before the roll; the refusal spends
 * nothing and names the first such ray, so it and every ray after it take that number. Held by whoever sends the rays;
 * `RayRoll` draws it.
 */
export class RayDiceState {
  readonly ask;

  /** @param key what the refusal was about (the mode, the slot, the targets, the rays): it is forgotten when this text changes,
   * not when what it is read from is made again with the same content. */
  constructor(key: () => string) {
    this.ask = linkedSignal<string, RayDiceAsk | null>({
      source: computed(key),
      computation: () => null,
    });
  }

  /** Reads a refused cast of `rays` rays that asked `count` d20 each; false when it is not about a ray's dice. */
  fromRefusal(err: unknown, rays: number, count: RayCount): boolean {
    const e = ConnectError.from(err, Code.Unavailable);
    const said = e.code === Code.InvalidArgument ? rayDiceRefusal(e.rawMessage) : null;
    if (!said || said.ray >= rays) {
      return false;
    }
    const asked = this.ask()?.counts ?? Array<RayCount>(rays).fill(count);
    const counts = asked.map((c, i) => (i < said.ray ? c : said.count));
    const changed = counts.flatMap((c, i) => (c === asked[i] ? [] : [i + 1]));
    if (!changed.length) {
      return false;
    }
    this.ask.set({ counts, from: said.ray, alert: sentence(changed, said.count) });
    return true;
  }
}
