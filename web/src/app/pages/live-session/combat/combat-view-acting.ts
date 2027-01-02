import { computed, Directive, inject } from '@angular/core';

import { attacksLeftWords, stillToMakeWords } from '../../../core/combat/combat-options';
import { isDead, isDown, isPlayer, soloTitle } from '../../../core/combat/combat-view';
import { vitalsPool } from '../../../core/combat/form-pool';
import type { MineTab } from '../../../core/combat/mine';
import { moveLine } from '../../../core/combat/move-line';
import { economyShapes } from '../../../shared/economy-shapes/economy-shapes';
import { CombatViewDerivedDirective } from './combat-view-derived';
import { MasterHides } from './contest-master/master-hides';

/**
 * What the master's "Turno" reads to act for a player character (C8-01, C8-02): the card with "Agir por …" while he does not, the
 * character's shapes and hit points while he does, and whether the NPC's card is the one to draw. The character the master acts
 * for is `acting`; `own` is that one (see `CombatViewStateDirective`).
 */
@Directive()
export abstract class CombatViewActingDirective extends CombatViewDerivedDirective {
  /** The attacks left in the routine of the one creature of a tab, for the end of its turn. */
  protected creatureAttacksLeft(tab: MineTab): number {
    const options = this.creatureOptions.data().get(tab.members[0].id);
    return options?.options?.economy?.attacksLeft ?? 0;
  }

  private readonly masterFacts = inject(MasterHides);
  /** The surprised creatures this screen may know of: a player's own (their options), all of them for the master. */
  protected readonly surprisedCreatures = computed<readonly string[]>(() => [
    ...[...this.creatureOptions.data()]
      .filter(([, o]) => o.contestState?.surprised)
      .map(([id]) => id),
    ...(this.masterFacts.current()?.surprised() ?? []),
  ]);

  /** The beams and strikes still to make, said by both end buttons; from the same options as `attacksLeft`. */
  protected readonly stillToMake = computed(() =>
    stillToMakeWords(this.options()?.options?.attacks ?? []),
  );
  /**
   * What the master's "Encerrar o turno de …" and "Encerrar a parte do …" ask about, and whether its options are being read again:
   * only while he acts. The beams or strikes, else the attacks of the action still to make. Nothing when the options are
   * another's (in a joint turn an NPC that still acts is the subject).
   */
  protected readonly actingStillToMake = computed(() => {
    const c = this.acting();
    if (!c || this.subject()?.id !== c.id) {
      return '';
    }
    return this.stillToMake() || attacksLeftWords(c, this.attacksLeft());
  });
  protected readonly actingSettling = computed(() => !!this.acting() && this.turn.settling());
  /** The player character on turn, on its feet, that the master has not taken the turn of: its card has "Agir por". */
  protected readonly actCard = computed(() => {
    const c = this.masterCard();
    return c && isPlayer(c) && !this.acting() && !isDown(c) && !isDead(c) && !this.cardVisible()
      ? c
      : null;
  });
  /** "Vez do Pensantus": the same title the bar and the player's own screens give a turn. */
  protected readonly actCardTitle = computed(() => {
    const e = this.encounter();
    const c = this.actCard();
    return e && c ? soloTitle(e, c) : '';
  });
  /** The NPC card: for an NPC on turn, and for a player's turn that left damage to apply; never over the player's own card. */
  protected readonly npcCardOn = computed(() => {
    const c = this.masterCard();
    if (!c || this.acting() || this.actCard()) {
      return null;
    }
    const damage = this.cardVisible();
    if (isPlayer(c)) {
      return damage ? c : null;
    }
    return !this.laptop() || damage || this.theatre() ? c : null;
  });
  /** The hit points of the character on the card (from its vitals: the master reads the numbers). */
  protected readonly actCardHitPoints = computed(() => {
    const c = this.actCard();
    const v = c ? this.vitals().find((x) => x.characterId === c.characterId) : undefined;
    return v ? vitalsPool(v) : null;
  });
  /** The shapes of the character the master acts for, with the walker while there is a move to make. */
  protected readonly actingShapes = computed(() => {
    const c = this.acting();
    if (!c) {
      return [];
    }
    const surprised = this.contestFacts()?.surprised === true;
    const line = moveLine(c, this.contestFacts()?.grappled === true, surprised);
    return economyShapes(c, {
      surprised,
      attacksLeft: this.attacksLeft(),
      attacksPerAction: this.attacksPerAction(),
      moveText: line.canMove ? line.left : null,
    });
  });
}
