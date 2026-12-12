import { Injectable } from '@angular/core';

/**
 * Asks the page for a read of the combat that begins now, and answers whether a read that began after the ask was applied. The
 * session page plugs its loader in; with no page (a spec, a screen without one) it answers `true` at once: the copy the screen has
 * is all there is.
 */
@Injectable({ providedIn: 'root' })
export class CombatReread {
  private reader: (() => Promise<boolean>) | null = null;

  /** The page's reader; the function it returns unplugs it, and only it (a later page's reader stays). */
  plug(reader: () => Promise<boolean>): () => void {
    this.reader = reader;
    return () => {
      if (this.reader === reader) {
        this.reader = null;
      }
    };
  }

  run(): Promise<boolean> {
    return this.reader ? this.reader() : Promise.resolve(true);
  }
}
