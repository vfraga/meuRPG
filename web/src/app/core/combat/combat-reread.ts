import { Injectable } from '@angular/core';

/**
 * Asks the page for a read of the combat that begins now, and answers when that read has been applied (or failed). The session
 * page plugs its loader in; with no page (a spec, a screen without one) it answers at once.
 */
@Injectable({ providedIn: 'root' })
export class CombatReread {
  private reader: (() => Promise<void>) | null = null;

  /** The page's reader; `null` unplugs it. */
  plug(reader: (() => Promise<void>) | null): void {
    this.reader = reader;
  }

  run(): Promise<void> {
    return this.reader ? this.reader() : Promise.resolve();
  }
}
