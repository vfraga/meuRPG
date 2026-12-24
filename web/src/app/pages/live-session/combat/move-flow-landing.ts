import { effect, signal, untracked } from '@angular/core';

import {
  type Combatant,
  type Encounter,
  EncounterStatus,
} from '../../../../gen/meurpg/play/v1/combat_pb';
import type { CombatClient } from '../../../core/combat/combat-client';
import { mayMove, playsNow } from '../../../core/combat/commanded';
import { actingIdOf } from './move-flow-subject';

/** What `FlowLanding` reads from the screen. */
export interface FlowLandingContext {
  readonly api: Pick<CombatClient, 'moves'>;
  readonly campaignId: () => string;
  readonly encounter: () => Encounter | null;
  readonly isMaster: () => boolean;
  readonly own: () => Combatant | null;
}

/**
 * A creature in the air with both speeds and nothing left may still land (#1229), so "Mover" stays for it. Whether it may
 * choose is the server's (`GetMoveOptions.mode_choice`, read only for such a creature on its turn): one that hovers may not.
 * Build it in an injection context.
 */
export class FlowLanding {
  private readonly ids = signal<ReadonlySet<string>>(new Set());
  private asked = 0;

  constructor(private readonly ctx: FlowLandingContext) {
    effect(() => {
      const e = this.ctx.encounter();
      const who = e ? this.spent(e) : [];
      void e?.revision;
      untracked(() => void this.read(e?.id ?? '', who));
    });
  }

  /** "Mover" stays for this combatant, with nothing left to move. */
  may(id: string): boolean {
    return this.ids().has(id);
  }

  private spent(e: Encounter): readonly string[] {
    if (e.status !== EncounterStatus.ACTIVE) {
      return [];
    }
    return e.combatants
      .filter(
        (c) =>
          c.placed &&
          c.airborne &&
          c.speedFt > 0 &&
          c.speedFlyFt > 0 &&
          c.movementLeftDft <= 0 &&
          (this.ctx.isMaster()
            ? c.id === this.ctx.own()?.id || playsNow(e, c, this.ctx.own()?.id)
            : c.mine || c.controlledByMe) &&
          mayMove(e, c, actingIdOf(this.ctx)),
      )
      .map((c) => c.id);
  }

  private async read(encounterId: string, ids: readonly string[]): Promise<void> {
    const mine = ++this.asked;
    if (ids.length === 0) {
      this.ids.set(new Set());
      return;
    }
    const answers = await Promise.all(
      ids.map(async (id) => {
        try {
          const res = await this.ctx.api.moves.moveOptions(this.ctx.campaignId(), encounterId, id);
          return res.modeChoice ? id : '';
        } catch {
          return '';
        }
      }),
    );
    if (mine === this.asked) {
      this.ids.set(new Set(answers.filter(Boolean)));
    }
  }
}
