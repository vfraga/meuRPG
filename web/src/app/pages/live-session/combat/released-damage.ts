import { signal } from '@angular/core';

import type {
  GetTurnOptionsResponse,
  PendingDamage,
} from '../../../../gen/meurpg/play/v1/combat_pb';
import { awaitsRoll } from '../../../core/combat/combat-derived';

/** The options of the readier on screen, and the combat revision they were asked at. */
export interface ReadierOptions {
  readonly options: GetTurnOptionsResponse | null | undefined;
  readonly revision: number;
}

/**
 * The damage a released readied action leaves to the player's readier (#948): `note` keeps what waited before the use, `arm`
 * takes the release that went through, and `take` gives the new damage once, from the first options asked at or after it.
 */
export class ReleasedDamage {
  private before: { readonly reactorId: string; readonly ids: ReadonlySet<string> } | null = null;
  private readonly armed = signal<{
    readonly reactorId: string;
    readonly ids: ReadonlySet<string>;
    readonly revision: number;
  } | null>(null);

  constructor(private readonly read: (reactorId: string) => ReadierOptions) {}

  note(reactorId: string): void {
    const options = this.read(reactorId).options;
    // With no options read yet, an old damage could not be told from a new one: the notice alone says it.
    this.before = options
      ? { reactorId, ids: new Set(options.pendingDamages.map((p) => p.id)) }
      : null;
  }

  arm(reactorId: string, revision: number): void {
    if (this.before?.reactorId === reactorId) {
      this.armed.set({ ...this.before, revision });
    }
    this.before = null;
  }

  /** The damage to open now, or `null`: the release is forgotten once the options that follow it are in. */
  take(): PendingDamage | null {
    const release = this.armed();
    if (!release) {
      return null;
    }
    const { options, revision } = this.read(release.reactorId);
    if (!options || revision < release.revision) {
      return null;
    }
    this.armed.set(null);
    // The server lists them oldest first: the release's is the newest.
    const made = options.pendingDamages.filter(
      (p) => p.attackerId === release.reactorId && !release.ids.has(p.id) && awaitsRoll(p),
    );
    return made[made.length - 1] ?? null;
  }
}
