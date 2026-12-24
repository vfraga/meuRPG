import type { Signal } from '@angular/core';

import { RayDiceState } from '../../../../core/combat/ray-dice';
import type { ReleaseRoll } from '../../../../core/combat/release-roll';

/**
 * What the server said the rays of a readied spell take, once it refused them for it. It is kept while the window, the targets and the
 * mode stay: an update of the combat that changes none of them keeps the refusal (`RayDiceState`).
 */
export function readiedRays(windowId: string, roll: Signal<ReleaseRoll | null>) {
  const state = new RayDiceState(() => {
    const r = roll();
    return JSON.stringify([windowId, r?.kind === 'rays' ? [r.shares, r.dice] : null]);
  });
  return {
    ask: state.ask,
    /** A refusal for the number of d20 of a ray: the rows ask it and say why; false for any other. */
    refused(err: unknown): boolean {
      const r = roll();
      return r?.kind === 'rays' && state.fromRefusal(err, r.total, r.dice === 'one' ? 1 : 2);
    },
  };
}
