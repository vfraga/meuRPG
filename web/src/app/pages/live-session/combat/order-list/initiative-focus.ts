import { ElementRef, afterRenderEffect, inject } from '@angular/core';

import type { Encounter } from '../../../../../gen/meurpg/play/v1/combat_pb';
import { lacksInitiative } from './row-initiative';

/**
 * Where the focus goes once the master's own roll or typing sets an initiative: the buttons leave the opened row, and the
 * focus they held goes to the row's head. Only a press made with the focus in the block arms it, and a focus that has gone
 * elsewhere meanwhile is left there.
 */
export class InitiativeFocus {
  private armed: string | null = null;

  private readonly host = inject<ElementRef<HTMLElement>>(ElementRef).nativeElement;

  /** Built in the list's own injection context: the host is the list. */
  constructor(encounter: () => Encounter) {
    afterRenderEffect(() => {
      const e = encounter();
      const c = e.combatants.find((x) => x.id === this.armed);
      if (!c || lacksInitiative(e, c)) {
        return;
      }
      const row = this.row(c.id);
      this.armed = null;
      const on = document.activeElement;
      if (on === document.body || this.block(row)?.contains(on)) {
        row?.querySelector<HTMLElement>('.row__head')?.focus();
      }
    });
  }

  arm(id: string): void {
    this.armed = this.block(this.row(id))?.contains(document.activeElement) ? id : null;
  }

  private row(id: string): Element | null {
    return this.host.querySelector(`[data-combatant="${id}"]`);
  }

  private block(row: Element | null): Element | null {
    return row?.querySelector('app-row-initiative') ?? null;
  }
}
