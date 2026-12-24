import { computed } from '@angular/core';

import { DiceMode } from '../../../../../gen/meurpg/campaigns/v1/campaigns_pb';
import { RollMode } from '../../../../../gen/meurpg/play/v1/combat_rolls_pb';
import {
  d20Count,
  isBetter,
  modeStatus,
  modeWord,
  orNormal,
} from '../../../../core/combat/roll-mode';
import type { FavorSpend } from '../../../../core/play/favor-spend';
import type { RollField } from '../../../../shared/multi-roll/multi-roll';
import type { CastChoices, CastHooks } from './cast-choices';
import type { CastState } from './cast-state';

/** The two d20 a spell attack with advantage or disadvantage asks for, typed. */
export const D20_FIELDS: readonly RollField[] = [
  { key: 'd20-1', label: 'Primeiro d20', min: 1, max: 20 },
  { key: 'd20-2', label: 'Segundo d20', min: 1, max: 20 },
];

/** The roll mode of a spell attack's d20: what the targets suggest, what the caster picks. */
export class CastMode {
  readonly approval: 'free' | 'blocked';
  /** The targets chosen for a spell attack, with the circumstances of each. */
  private readonly attacked = computed(() =>
    (this.s.data.targets?.targets ?? []).filter((t) =>
      this.choices.attackedIds().includes(t.combatantId),
    ),
  );
  /** A target is picked (or has a ray): the mode can be chosen. */
  readonly hasTargets = computed(() => this.choices.attackedIds().length > 0);
  /** The targets suggest different modes: the pick, if any, counts for all of them. */
  readonly mixed = computed(
    () => new Set(this.attacked().map((t) => orNormal(t.rollMode))).size > 1,
  );
  /** Targets that differ and no pick yet: nothing is chosen. */
  readonly unpicked = computed(
    () => this.fav.mode() === null && this.mixed() && this.s.picked() === null,
  );
  readonly suggested = computed(() => orNormal(this.attacked()[0]?.rollMode ?? RollMode.NORMAL));
  readonly sources = computed(() =>
    this.attacked().length === 1 ? this.attacked()[0].sources : [],
  );
  readonly chosen = computed(() => this.fav.mode() ?? this.s.picked() ?? this.suggested());
  /** The suggestion the pick is judged against. The server judges it for each target, so: the first target's mode that the
   * pick is better than (any such one blocks a player), else the first that differs from the pick (a reason is asked), if any
   * does. */
  readonly judged = computed(() => {
    const all = this.attacked().map((t) => orNormal(t.rollMode));
    const chosen = this.chosen();
    return (
      all.find((m) => isBetter(chosen, m)) ?? all.find((m) => m !== chosen) ?? this.suggested()
    );
  });
  private readonly state = computed(() =>
    this.fav.mode() !== null || this.unpicked()
      ? 'ready'
      : modeStatus(this.approval, this.judged(), this.chosen(), this.s.reason(), null),
  );
  /** The mode the request names, with its reason: a pick that differs from a target's suggested mode. A pick that is what
   * every target suggests is no pick, so the server judges each attack roll by its own suggestion. */
  readonly sent = computed(() => {
    const mode = this.s.picked();
    return mode !== null && this.judged() !== this.chosen()
      ? { mode, reason: this.s.reason().trim() }
      : undefined;
  });
  /** The d20 of the attack may be rolled: the mode is settled. */
  readonly ready = computed(() => this.state() === 'ready');
  /** What the mode still waits for, in words; empty once it is settled. */
  readonly waiting = computed(() => {
    switch (this.state()) {
      case 'ready':
        return '';
      case 'blocked':
        return `Só o mestre dá ${modeWord(this.chosen())} aqui.`;
      default:
        return 'Escreva o motivo antes de confirmar.';
    }
  });
  readonly faceCount = computed(() => d20Count(this.chosen()));
  readonly combine = computed(() => (this.chosen() === RollMode.DISADVANTAGE ? 'lower' : 'higher'));
  /** How many d20 each ray takes, and which counts. */
  readonly rayDice = computed(() => (this.faceCount() === 1 ? 'one' : this.combine()));
  /** The d20 of a spell attack may be typed unless the master made everybody roll in the app. */
  readonly canType = computed(() => this.s.data.diceMode !== DiceMode.APP);

  constructor(
    private readonly s: CastState,
    private readonly choices: CastChoices,
    private readonly hooks: CastHooks,
    readonly fav: FavorSpend,
  ) {
    this.approval = s.data.master ? 'free' : 'blocked';
  }

  set(mode: RollMode): void {
    this.s.picked.set(mode);
    this.hooks.newCast();
  }
}
