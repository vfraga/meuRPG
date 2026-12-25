import { type ElementRef, computed, signal } from '@angular/core';

import type { Encounter } from '../../../gen/meurpg/play/v1/combat_pb';
import { CastBefore, CastWaitWatch } from '../../core/combat/cast-wait';
import { pluralName } from '../../core/combat/creature-names';
import type { DonePart } from '../cast-wait/cast-done-parts';
import { followCastWait, waitExit } from '../cast-wait/follow-cast-wait';
import type { ChoiceRow } from '../creatures/creature-choice-list';
import type { SummonCombatCast } from './summon-combat-cast';
import type { SummonCombat } from './summon-sheet-data';

/** A summoning in a combat that waits for somebody's answer (RN-31). Plain class the sheet builds, where there is an
 * injection context; out of a combat nothing is ever held. */
export class SummonWaiting {
  readonly wait: CastWaitWatch;
  private readonly before = new CastBefore();
  /** The creatures chosen, as they were when the cast was held. */
  readonly parts = signal<readonly DonePart[]>([]);
  /** The one way out once there is no more to choose: after the result, or while the cast waits. */
  readonly exit = computed(() =>
    this.host.done()
      ? { look: 'outlined' as const, label: 'Fechar' }
      : waitExit(this.wait, 'Fechar', 'Voltar à sua vez'),
  );

  constructor(
    private readonly combat: SummonCombat | undefined,
    private readonly host: {
      /** The casting already brought its result. */
      readonly done: () => boolean;
      readonly close: () => void;
      readonly button: () => ElementRef<HTMLElement> | undefined;
    },
  ) {
    this.wait = new CastWaitWatch(() => combat?.state.encounter() ?? null, !!combat?.master);
    followCastWait(this.wait, {
      master: !!combat?.master,
      close: host.close,
      button: host.button,
    });
  }

  /** Sends the cast of `key`: the combat on the page now is the one from before it (`CastBefore`). */
  keyed(key: string): Pick<SummonCombatCast, 'key' | 'send'> {
    const page = () => this.combat?.state.encounter() ?? null;
    return { key, send: (k, send) => this.before.send(k, page(), send) };
  }

  /** The cast was held: the choices stay as a done step. The sheet keeps its key, with nothing left to tap. */
  hold(
    reply: Encounter,
    rows: readonly ChoiceRow[],
    counts: Readonly<Record<string, number>>,
  ): void {
    const combat = this.combat;
    if (!combat) {
      return;
    }
    const names = rows.flatMap((r) => {
      const n = counts[r.key] ?? 0;
      return n ? [`${n} ${n > 1 ? pluralName(r.title) : r.title}`] : [];
    });
    this.parts.set([{ cap: 'Criaturas', names }]);
    const before = this.before.of(reply);
    combat.state.apply(reply);
    this.wait.hold({ before, casterId: combat.casterId, release: false });
  }
}
