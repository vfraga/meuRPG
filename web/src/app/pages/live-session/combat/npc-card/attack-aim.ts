import { computed, effect, signal, untracked } from '@angular/core';

import type {
  Combatant,
  Encounter,
  TargetInReach,
} from '../../../../../gen/meurpg/play/v1/combat_pb';
import { defaultTarget, isHostile } from '../../../../core/combat/attack-flow';

/** What the card knows when it picks a target: the attack's list, the combat and the one on turn. */
export interface AimSources {
  readonly targets: () => readonly TargetInReach[];
  readonly encounter: () => Encounter;
  readonly subject: () => Combatant;
  /** The default moved the target: what was chosen for the last one (the roll mode, the request key) starts over. */
  readonly moved: () => void;
}

/**
 * The target of the NPC card's attack. It starts on the nearest hostile creature in reach, then the nearest out of reach,
 * never an ally while another creature exists, and follows the creature when it moves (the distances change) until the
 * master picks one.
 */
export class AttackAim {
  readonly id = signal('');
  /** The master chose the target himself: a move of the creature does not take it away. */
  private pickedByHand = false;
  readonly target = computed(
    () => this.from.targets().find((t) => t.combatantId === this.id()) ?? null,
  );

  constructor(private readonly from: AimSources) {}

  /** Keeps the default on the target. Called in the card's constructor, after the effect that starts a new turn. */
  follow(): void {
    /** The creatures hostile to the one on turn: the party against the enemies, by the sides of the combat. */
    const foeIds = computed(() => {
      const side = this.from.subject().side;
      return new Set(
        this.from
          .encounter()
          .combatants.filter((c) => isHostile(side, c.side))
          .map((c) => c.id),
      );
    });
    effect(() => {
      const targets = this.from.targets();
      const foes = foeIds();
      untracked(() => {
        const current = this.id();
        if (this.pickedByHand && targets.some((t) => t.combatantId === current)) {
          return;
        }
        this.pickedByHand = false;
        const next = defaultTarget(targets, (id) => foes.has(id), this.from.subject().id);
        if (next !== current) {
          this.id.set(next);
          this.from.moved();
        }
      });
    });
  }

  pick(id: string): void {
    this.pickedByHand = true;
    this.id.set(id);
  }

  /** A new turn: the default takes over again. */
  release(): void {
    this.pickedByHand = false;
  }
}
