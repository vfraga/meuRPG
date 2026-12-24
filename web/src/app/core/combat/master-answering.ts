import { Injectable, signal } from '@angular/core';

/**
 * The readied windows whose roll step the master has open on this screen (#938, board 938-05). While one is, this screen does not send
 * that window's automatic pass; the band and the row say the master answers and how long is left. It is this screen's own state: nothing
 * is told to the server, so another master screen and the player still answer.
 */
@Injectable({ providedIn: 'root' })
export class MasterAnswering {
  private readonly open = signal<ReadonlySet<string>>(new Set());
  readonly ids = this.open.asReadonly();

  set(windowId: string, on: boolean): void {
    if (this.open().has(windowId) === on) {
      return;
    }
    this.open.update((ids) => {
      const next = new Set(ids);
      if (on) {
        next.add(windowId);
      } else {
        next.delete(windowId);
      }
      return next;
    });
  }
}
