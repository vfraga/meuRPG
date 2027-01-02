import { Injectable, signal } from '@angular/core';

/**
 * The readied windows whose roll step the master has open on this screen (#938, board 938-05). While one is, the band and the row
 * say the master answers, with no time. It is this screen's own state; the step itself tells the server it is open
 * (`MasterReleaseHold`), and another master screen and the player still answer.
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
