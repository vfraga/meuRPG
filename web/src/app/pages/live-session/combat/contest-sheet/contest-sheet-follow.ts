/**
 * What an open "Agarrar", "Empurrar" or "Escapar" sheet follows while the turn's options change under it, until its roll
 * is sent: the targets, the maneuver, what each check rolls and who holds the character. Call in the sheet's injection
 * context.
 */

import { type Signal, type WritableSignal, computed, effect, untracked } from '@angular/core';

import { skillChoices } from '../../../../core/combat/contest-view';
import { TARGET_GONE, liveUntilSent, sheetFollow } from '../../../../core/combat/live-distances';
import type { ContestSkill } from '../../../../../gen/meurpg/play/v1/contest_types_pb';
import { type ContestSheetData, maneuverWarned, targetRowsOf } from './contest-sheet-view';

/** The sheet's own state that the options are followed for. */
export interface ContestChoice {
  readonly busy: Signal<boolean>;
  /** The contest that was started, or `''`. */
  readonly started: Signal<string>;
  /** The d20 is kept for a question. */
  readonly held: () => unknown;
  readonly targetId: WritableSignal<string | null>;
  readonly maneuverKey: WritableSignal<string>;
  readonly skill: WritableSignal<ContestSkill>;
  readonly rolling: WritableSignal<boolean>;
  readonly error: WritableSignal<string>;
}

const MANEUVER_GONE = 'O golpe escolhido não pode mais ser usado. Escolha outro.';

export class ContestFollow {
  private readonly sheet = sheetFollow(
    () => this.s.busy(),
    () => this.data.reading(),
    () => !!this.s.started() || !!this.s.held(),
  );
  readonly lost = this.sheet.lost;
  readonly sent = this.sheet.sent;
  readonly reading = this.sheet.reading;
  /** The id of the line that turns the roll off, while it is said. */
  readonly offBy = computed(() => (this.reading() ? 'contest-reading' : ''));
  readonly attack = this.sheet.keep(() => this.data.attack?.());
  readonly holderId = this.sheet.keep(() => this.data.holderId?.());
  /** An escape the server offers no more. A holder the player does not see has no id, and the escape stays. */
  readonly unheld = liveUntilSent(
    () => this.data.escape?.().length === 0,
    () => !this.sheet.follows(),
  );
  private readonly escapes = this.sheet.keep(() => this.data.escape?.() ?? []);
  readonly options = computed(() => skillChoices(this.escapes()));
  readonly rows = computed(() =>
    targetRowsOf(
      this.attack(),
      this.data.state.encounter()?.combatants ?? [],
      this.data.master,
      this.data.initiatorId,
    ),
  );

  constructor(
    private readonly data: ContestSheetData,
    private readonly s: ContestChoice,
  ) {
    this.followTarget();
    this.followManeuver();
    this.startOnBest();
  }

  /** The target tapped on the map starts chosen; with no tap the first one within the rules, as the board draws it. A pick
   * that the options offer no more goes, back to the targets, and is never replaced by another creature. */
  private followTarget(): void {
    let opened = false;
    effect(() => {
      const rows = this.rows();
      const read = !this.reading();
      if (this.sheet.sent()) {
        return;
      }
      untracked(() => {
        const id = this.s.targetId();
        if (id === null && !opened) {
          const tapped = rows.find((r) => r.id === this.data.target && !r.blocked);
          // Never a warned one by itself: the master picks it.
          const first = tapped ?? rows.find((r) => !r.blocked && !r.warn);
          opened = !!first;
          this.s.targetId.set(first?.id ?? null);
        } else if (id !== null && read && !rows.some((r) => r.id === id && !r.blocked)) {
          opened = true;
          this.s.targetId.set(null);
          this.s.rolling.set(false);
          this.say(TARGET_GONE);
        }
      });
    });
  }

  /** What one read took is said whole: the target and the maneuver may go together. */
  private say(gone: string): void {
    this.s.error.update((was) =>
      was === TARGET_GONE || was === MANEUVER_GONE ? `${was} ${gone}` : gone,
    );
  }

  /** A maneuver that can no longer be used goes back to "Só agarrar", among the golpes, and is said. */
  private followManeuver(): void {
    effect(() => {
      const key = this.s.maneuverKey();
      const usable = this.attack()?.maneuvers.some(
        (o) => o.key === key && (o.enabled || maneuverWarned(o, this.data.master)),
      );
      if (key === '' || usable || !this.sheet.follows()) {
        return;
      }
      untracked(() => {
        this.s.maneuverKey.set('');
        this.s.rolling.set(false);
        this.say(MANEUVER_GONE);
      });
    });
  }

  /** The escape starts on the skill that rolls best, once. */
  private startOnBest(): void {
    let started = false;
    effect(() => {
      const best = this.options()[0];
      if (best && !started) {
        started = true;
        this.s.skill.set(best.skill);
      }
    });
  }
}
