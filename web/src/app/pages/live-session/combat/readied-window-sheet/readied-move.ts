import { computed, signal } from '@angular/core';

import type { CombatClient } from '../../../../core/combat/combat-client';
import { moveOffText } from '../../../../core/combat/release-text';
import type { ReadiedWindowSheetData } from './readied-window-data';

/** A readied move's window: with no speed to spend (a grapple, a speed of 0) "Mover agora" is off, and a line says why. */
export class ReadiedMove {
  private readonly left = signal<number | null>(null);
  readonly off: () => boolean;
  readonly line = computed(() => {
    const who = this.data.state
      .encounter()
      ?.combatants.find((c) => c.id === this.data.window.reactorId);
    return moveOffText(who?.conditions.includes('condition:grappled') ?? false);
  });

  constructor(private readonly data: ReadiedWindowSheetData) {
    this.off = computed(() => this.left() === 0);
  }

  /** What the move can spend in this window: the server's own number, so it shows before the map opens. */
  async read(moves: CombatClient['moves']): Promise<void> {
    try {
      const res = await moves.moveOptions(
        this.data.campaignId,
        this.data.encounterId,
        this.data.window.reactorId,
      );
      this.left.set(res.movementLeftDft);
    } catch {
      // The map says it itself: the sheet keeps the button on.
    }
  }
}
