import { afterNextRender, computed, type Injector, signal } from '@angular/core';

import type { SpellDetails } from '../../../../../gen/meurpg/rules/v1/rules_pb';

/**
 * The spell's details as the master's map dialog reads them. A release waits for them: it may roll a pool, whose die goes
 * with the cast, so a read that failed is said and asked again.
 */
export function masterSpellRead(of: {
  readonly release: boolean;
  readonly read: () => Promise<SpellDetails | null>;
  readonly injector: Injector;
  /** What takes the focus once "Tentar de novo" worked: its button goes away. */
  readonly next: () => HTMLElement | undefined;
}) {
  const details = signal<SpellDetails | null>(null);
  const reading = signal(false);
  const unread = signal(false);
  const read = async (): Promise<void> => {
    reading.set(true);
    const spell = await of.read();
    details.set(spell);
    unread.set(of.release && !spell);
    reading.set(false);
  };
  return {
    details,
    reading,
    /** The read of a release failed. */
    unread,
    /** A release sends nothing yet. */
    waits: computed(() => of.release && !details()),
    read,
    /** A second press while it reads does nothing: the button stays focusable. */
    async retry(): Promise<void> {
      if (reading()) {
        return;
      }
      await read();
      if (details()) {
        afterNextRender(() => of.next()?.focus(), { injector: of.injector });
      }
    },
  };
}
