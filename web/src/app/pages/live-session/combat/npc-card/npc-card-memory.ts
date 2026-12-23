import { Injectable, signal } from '@angular/core';

/** What the master last looked at on a combatant's card, in one combat. */
export interface NpcCardPlace {
  readonly tab: string;
  /** The open levels; `null` until the master opens or folds one. */
  readonly open: ReadonlySet<string> | null;
}

const START: NpcCardPlace = { tab: 'actions', open: null };

/** The card's tab and open levels, for each combatant and combat. In the page's memory only, never on the device. */
@Injectable({ providedIn: 'root' })
export class NpcCardMemory {
  private readonly places = signal<ReadonlyMap<string, NpcCardPlace>>(new Map());

  read(key: string): NpcCardPlace {
    return this.places().get(key) ?? START;
  }

  write(key: string, change: Partial<NpcCardPlace>): void {
    this.places.update((m) => new Map(m).set(key, { ...(m.get(key) ?? START), ...change }));
  }
}
