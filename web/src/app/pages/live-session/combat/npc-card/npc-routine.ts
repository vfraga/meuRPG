import { computed, effect, signal, untracked } from '@angular/core';

import type {
  Combatant,
  GetTurnOptionsResponse,
} from '../../../../../gen/meurpg/play/v1/combat_pb';
import type { Attack, Creature } from '../../../../../gen/meurpg/rules/v1/rules_pb';
import { actionChipOf, routineCount, routinesOf, routineUnderWay } from './multiattack';

/**
 * The card's run through a creature's Multiattack: the routines this NPC can make (none for a creature without one, and the card is
 * then as it was), the one picked and how far it got. Made in the card's injection context, for its effect.
 */
export class NpcRoutine {
  /** The routine the master picked, when the creature has a choice between several. */
  readonly index = signal(0);
  /** "Encerrar os ataques": the creature whose routine the master ended before its last attack; its action counts as used. */
  private readonly endedFor = signal('');

  constructor(
    private readonly read: {
      readonly subject: () => Combatant;
      readonly block: () => Creature | null;
      readonly attacks: () => readonly Attack[];
      readonly options: () => GetTurnOptionsResponse | null;
    },
  ) {
    // A new turn (no attack counted, the action free) starts the routine again.
    effect(() => {
      if (this.made() === 0 && !read.subject().actionUsed && untracked(() => this.ended())) {
        this.forget();
      }
    });
  }

  readonly ended = computed(() => this.endedFor() === this.read.subject().id);
  readonly all = computed(() => routinesOf(this.read.block(), this.read.attacks()));
  readonly current = computed(
    () => this.all()[Math.min(this.index(), this.all().length - 1)] ?? null,
  );
  /** The attacks of the Attack action made this turn and of how many, from the count the server keeps. */
  private readonly count = computed(() =>
    routineCount(this.current()?.total ?? 0, this.read.options()?.options?.economy),
  );
  readonly made = computed(() => this.count().made);
  readonly of = computed(() => this.count().of);
  /** The routine is done: its last attack was made, or the master ended it. */
  readonly done = computed(() => !!this.current() && (this.ended() || this.made() >= this.of()));
  /** Some of the routine was made and more may be: the action is under way, not used. */
  readonly underWay = computed(() =>
    routineUnderWay(
      !!this.current() && !this.done(),
      this.made(),
      this.read.subject().actionUsed,
      this.read.options()?.options?.economy?.attacksLeft,
    ),
  );
  /** The "Ação" chip. */
  readonly chip = computed(() =>
    actionChipOf(this.current(), {
      underWay: this.underWay(),
      done: this.done(),
      made: this.made(),
      of: this.of(),
      actionUsed: this.read.subject().actionUsed,
    }),
  );

  /** "Encerrar os ataques": the rest of the routine is not made; the action counts as used. */
  end(): void {
    this.endedFor.set(this.read.subject().id);
  }

  /** The routine is not ended any more. */
  forget(): void {
    this.endedFor.set('');
  }
}
