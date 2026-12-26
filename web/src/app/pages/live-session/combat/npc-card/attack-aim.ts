import { computed, effect, signal, untracked } from '@angular/core';

import type {
  Combatant,
  Encounter,
  TargetInReach,
} from '../../../../../gen/meurpg/play/v1/combat_pb';
import {
  type CombatFacts,
  defaultTarget,
  isFallen,
  isHostile,
} from '../../../../core/combat/attack-flow';

/** What the card knows when it picks a target: the attack's list, the combat and the one on turn. */
export interface AimSources {
  readonly targets: () => readonly TargetInReach[];
  readonly encounter: () => Encounter;
  readonly subject: () => Combatant;
  /** The attacks of the turn's Attack action the server counts as made. */
  readonly made: () => number;
  /** The default moved the target: what was chosen for the last one (the roll mode, the request key) starts over. */
  readonly moved: () => void;
}

/**
 * The target of the NPC card's attack. It starts on the default (`defaultTarget`: a hostile creature that stands, in
 * reach) and follows the creature when it moves, until an attack is rolled at it or the master picks one.
 * After a roll it stays for the rest of the turn, while it stands, can be targeted and is listed, unless the attack shown
 * does not reach it and reaches another that stands. An undo that takes `made` back to 0 ends that too.
 */
export class AttackAim {
  readonly id = signal('');
  /** The master chose the target himself: nothing but its leaving the list takes it away. */
  private pickedByHand = false;
  /** An attack was rolled at the target shown, this turn. */
  private held = false;
  /** The count at the last look: it says when attacks were taken back, not that none is counted yet. */
  private madeBefore = 0;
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
    /** Those that do not stand. The list says nothing of a player's character, so the combat says it for every one. */
    const fallenIds = computed(
      () =>
        new Set(
          this.from
            .encounter()
            .combatants.filter(isFallen)
            .map((c) => c.id),
        ),
    );
    effect(() => {
      const targets = this.from.targets();
      const foes = foeIds();
      const fallen = fallenIds();
      const made = this.from.made();
      untracked(() => {
        // From above 0 back to 0. A 0 that stays is a roll whose options are not read again yet.
        if (made === 0 && this.madeBefore > 0) {
          this.held = false;
        }
        this.madeBefore = made;
        const current = this.id();
        const listed = targets.find((t) => t.combatantId === current);
        if (this.pickedByHand && listed) {
          return;
        }
        this.pickedByHand = false;
        const facts: CombatFacts = {
          isFoe: (id) => foes.has(id),
          isFallen: (id) => fallen.has(id),
        };
        const next = defaultTarget(targets, facts, this.from.subject().id);
        this.held &&=
          !!listed &&
          this.keeps(
            listed,
            targets.find((t) => t.combatantId === next),
            facts.isFallen,
          );
        if (!this.held && next !== current) {
          this.id.set(next);
          this.from.moved();
        }
      });
    });
  }

  /** Whether the target rolled at stays, with `best` the default's choice now. */
  private keeps(
    held: TargetInReach,
    best: TargetInReach | undefined,
    fallen: CombatFacts['isFallen'],
  ): boolean {
    const reachesAnother = !!best && !best.tooFar && !fallen(best.combatantId);
    return !held.untargetable && !fallen(held.combatantId) && !(held.tooFar && reachesAnother);
  }

  /** The server accepted an attack roll of `attackerId` at `targetId`; one that is no longer shown is not held. */
  rolled(attackerId: string, targetId: string): void {
    this.held ||= attackerId === this.from.subject().id && targetId === this.id();
  }

  pick(id: string): void {
    this.pickedByHand = true;
    this.id.set(id);
  }

  /** A new turn: the default takes over again. */
  release(): void {
    this.pickedByHand = false;
    this.held = false;
  }
}
