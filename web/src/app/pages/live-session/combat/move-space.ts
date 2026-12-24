import { signal } from '@angular/core';

import type { Combatant, Encounter } from '../../../../gen/meurpg/play/v1/combat_pb';
import { encounterBlocked } from '../../../core/combat/combat-errors';
import type { Square } from '../../../core/combat/combat-grid';
import { type Holding, refusedState } from '../../../core/combat/space';
import type { RefusedSpace } from '../../../shared/combat-map/combat-map';

/** A drop turned down for want of room, with the creatures the server named as in the way. */
export interface RefusedDrop extends RefusedSpace {
  readonly who: readonly string[];
}

/** What the master's last drag left to say about a big creature's space: a refusal, or that it now squeezes. */
export class MoveSpace {
  readonly refused = signal<RefusedDrop | null>(null);
  /** The name of the creature the last drop left squeezed. */
  readonly squeezed = signal('');

  /** The grapples in force, as the master's contest card read them: the map judges a walk with them. */
  readonly grapples = signal<readonly Holding[]>([]);

  /** The next touch or key on the map, and the next drag, end both. */
  clear(): void {
    this.refused.set(null);
    this.squeezed.set('');
  }

  /** A drop went through: says so when it left the creature squeezed. */
  landed(after: Encounter | undefined, id: string): void {
    const now = after?.combatants.find((c) => c.id === id);
    if (now?.squeezed) {
      this.squeezed.set(now.label);
    }
  }

  /** Takes the server's refusal of a big creature's drop for want of room, which is said under the map and nowhere else;
   * `false` for any other error. */
  refuse(e: Encounter, c: Combatant, at: Square, err: unknown): boolean {
    const blocked = encounterBlocked(err);
    const state = blocked && blocked.spaceSquares > 1 ? refusedState(blocked.reason) : null;
    if (!blocked || !state) {
      return false;
    }
    const who = e.combatants.filter((o) => blocked.combatantIds.includes(o.id)).map((o) => o.label);
    this.refused.set({ id: c.id, at: { col: at.col, row: at.row }, state, who });
    return true;
  }
}
