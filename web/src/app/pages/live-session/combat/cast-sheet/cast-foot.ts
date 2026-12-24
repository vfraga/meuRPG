import { computed } from '@angular/core';

import type { CastArea } from './cast-area';
import type { CastChoices } from './cast-choices';
import type { CastState } from './cast-state';
import { listOverLimit } from './cast-targets';

let nextId = 0;

/** The cast sheet's foot and the count of the targets or rays past the slot, said over its buttons. */
export class CastFoot {
  /** The id of the count's line, which the target list points to. */
  readonly id = `cast-over-${nextId++}`;

  constructor(
    private readonly s: CastState,
    private readonly ch: CastChoices,
    private readonly ar: CastArea,
    private readonly gone: () => unknown,
  ) {}

  /** `plain` has the buttons; an attack spell's are in its roll, so its foot is only the count, when there is one. An
   * area draws its own; a typed pool has its button in its roll. */
  readonly shown = computed(() => {
    if (this.s.done() || this.gone()) {
      return '';
    }
    if (this.ch.kind() === 'attack') {
      return this.over() ? 'count' : '';
    }
    return this.ar.flow || (this.ch.kind() === 'pool' && this.ch.usesPicker()) ? '' : 'plain';
  });
  readonly line = computed(() => (this.shown() ? this.id : ''));
  readonly over = computed(() =>
    listOverLimit(this.ch.rule(), this.s.chosen(), this.s.dealt(), this.ch.dartsTotal()),
  );
}
