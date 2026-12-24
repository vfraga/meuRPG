import { computed, linkedSignal, signal, type Signal } from '@angular/core';

import type { SpellDetails } from '../../../../../gen/meurpg/rules/v1/rules_pb';
import { poolReleaseOf } from '../../../../core/combat/release-roll';
import { ExtraDiceState } from '../../../../core/effects/extra-dice-state';
import type { CastRelease } from '../cast-sheet/cast-sheet';

/**
 * The dice step of the master's map dialog for a pool he releases for a player (Sono, Leque Cromático, #938). `listed` says
 * the screen asks for the dice now.
 */
export function masterPoolStep(of: {
  readonly release: CastRelease | undefined;
  readonly spellKey: string;
  readonly name: string;
  readonly details: Signal<SpellDetails | null>;
  readonly listed: Signal<boolean>;
}) {
  /** `null` for every other cast. */
  const pool = computed(() =>
    of.release ? poolReleaseOf(of.spellKey, of.name, of.details(), of.release.slotLevel) : null,
  );
  return {
    pool,
    /** The fields are open ("Digitar por X"). */
    typing: signal(false),
    /** The sum as typed: a draft of the dialog. */
    draft: signal(''),
    /** No effect adds a die to a pool. */
    noExtra: new ExtraDiceState(),
    /** Drawn from the first time it is asked, and only hidden on the map: what was typed stays through "Mudar o local". */
    drawn: linkedSignal<boolean, boolean>({
      source: () => !!pool() && of.listed(),
      computation: (now, before) => now || !!before?.value,
    }),
  };
}
