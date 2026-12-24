import { type Injector, afterNextRender, signal } from '@angular/core';

import type { GetTurnOptionsResponse } from '../../../../../gen/meurpg/play/v1/combat_pb';
import type { CombatClient } from '../../../../core/combat/combat-client';
import { DUPLICATE_REFUSAL, isDuplicateRefusal } from '../../../../core/combat/duplicates';
import type { ReleaseRoll, ReleaseTyped } from '../../../../core/combat/release-roll';
import type { ExtraDiceState } from '../../../../core/effects/extra-dice-state';
import { extraDiceProblem } from '../attack-sheet/attack-sheet-view';

/** What the duplicates' d20 needs of the screen that releases: the player's window, or the master's row. */
interface ImagesScreen {
  readonly api: Pick<CombatClient, 'moves'>;
  readonly campaignId: string;
  readonly encounterId: string;
  readonly reactorId: string;
  readonly injector: Injector;
  /** Takes the readier's options read again: the step is made from them. */
  readonly options: (now: GetTurnOptionsResponse) => void;
  readonly error: (text: string) => void;
}

/** The dice typed at the step of a release before the attack's own: the duplicates' d20 (Reflexos), then the ones the effects add. */
export class ReadiedImages {
  /** The duplicates' d20 of the one creature attacked, as `ExtraDice` gives it; each of several rays has its own row. */
  readonly faces = signal<readonly (number | null)[]>([]);

  constructor(private readonly screen: ImagesScreen) {}

  /** What the step sends; `null`, with the sentence on the screen, while one of these dice is missing. */
  take(
    how: 'app' | readonly number[],
    roll: ReleaseRoll,
    extra: ExtraDiceState,
  ): ReleaseTyped | null {
    if (how === 'app') {
      return how;
    }
    const face = this.faces()[0] ?? null;
    const fields = extra.fields();
    if (roll.kind === 'attack') {
      const problem =
        roll.duplicates && face === null
          ? DUPLICATE_REFUSAL
          : extraDiceProblem(fields, extra.faces());
      if (problem) {
        this.screen.error(problem);
        return null;
      }
    }
    return {
      typed: how,
      extra: fields.length ? (extra.faces() as number[]) : [],
      ...(face ? { duplicate: face } : {}),
    };
  }

  /**
   * Reads a refusal; `true` when the creature has duplicates the screen did not know of. Nothing was spent and what was typed stays:
   * the options are read again and bring the field, which takes the focus. `drawn` runs once it is there.
   */
  async refused(err: unknown, host: HTMLElement, drawn?: () => void): Promise<boolean> {
    if (!isDuplicateRefusal(err)) {
      return false;
    }
    const { api, campaignId, encounterId, reactorId, injector } = this.screen;
    this.screen.error(DUPLICATE_REFUSAL);
    try {
      this.screen.options(await api.moves.turnOptions(campaignId, encounterId, reactorId));
    } catch {
      return true; // sending again reads the options again
    }
    afterNextRender(
      () => {
        host.querySelector<HTMLElement>('[data-roll] [data-duplicate] input')?.focus();
        drawn?.();
      },
      { injector },
    );
    return true;
  }
}
