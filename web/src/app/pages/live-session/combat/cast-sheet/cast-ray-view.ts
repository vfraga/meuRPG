import { computed } from '@angular/core';

import { RayDiceState } from '../../../../core/combat/ray-dice';
import type { CastChoices } from './cast-choices';
import type { CastMode } from './cast-mode';
import type { CastState } from './cast-state';

/** What the cast sheet shows of the rays of a cast of several attack rolls. */
export class CastRayView {
  constructor(
    private readonly s: CastState,
    private readonly ch: CastChoices,
    private readonly md: CastMode,
    private readonly canApp: boolean,
  ) {}

  /** The typed rays, or the app's button before them. The rows stay while the mode waits for its reason: taking them away
   * would drop the typed faces and, back again, take the focus from the reason. */
  readonly shown = computed(
    () =>
      this.ch.severalRays() &&
      this.md.canType() &&
      (this.md.ready() || !this.canApp || this.s.typing()),
  );
  /** The rays still with no target, said above the app's button, which waits for them. */
  readonly owed = computed(() =>
    this.canApp && !this.s.typing() && this.md.ready() ? this.ch.raysLine().owed : '',
  );
  /** The d20 the rays take when the server says it is not the number asked. */
  readonly dice = new RayDiceState(() =>
    JSON.stringify([
      this.md.chosen(),
      this.s.picked(),
      this.s.slot(),
      this.ch.rayRows().map((r) => r.id),
    ]),
  );
  /** Why the typed rays cannot be sent yet: what the cast still needs, a mode that waits for its reason or is not the
   * caster's to pick, or targets whose modes differ with none picked. */
  readonly blocked = computed(
    () =>
      this.ch.missing() ||
      this.md.waiting() ||
      (this.md.mixed() && this.s.picked() === null
        ? 'Com dados físicos, escolha um alvo por vez.'
        : ''),
  );

  /** "Conjurar e rolar no app", or what Metamagic costs (`castText`). */
  appLabel(castText: string): string {
    return this.ch.metaCost() > 0 ? castText : 'Conjurar e rolar no app';
  }
}
