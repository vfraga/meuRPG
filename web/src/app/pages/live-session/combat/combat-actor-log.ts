import { type Signal, computed } from '@angular/core';

import type { CombatLogRound } from '../../../../gen/meurpg/play/v1/combat_pb';
import {
  attacksLogged,
  type LoggedAttack,
  type LoggedStop,
  type RechargeRoll,
  rechargeRolls,
  stoppedByReaction,
} from '../../../core/combat/combat-derived';

/** What the card of the one on turn reads of the combat log. */
export interface ActorLog {
  /** What the log says of their newest attack: stopped by the target's Escudo, or the class it was compared with last, for the master. */
  readonly reactionStopped: Signal<LoggedStop>;
  /** The d6 rolled for the creature at the start of its turn (a Recharge action it had spent). */
  readonly rechargeRolls: Signal<RechargeRoll[]>;
  /** The attacks they made this round: what the card's Multiattack goes on from. `null` while the log is not read (no round). */
  readonly attacksLogged: Signal<LoggedAttack[] | null>;
}

export function actorLogOf(
  rounds: () => readonly CombatLogRound[],
  round: () => number | undefined,
  actorId: () => string | undefined,
): ActorLog {
  return {
    reactionStopped: computed(() => stoppedByReaction(rounds(), actorId())),
    rechargeRolls: computed(() => rechargeRolls(rounds(), round(), actorId())),
    attacksLogged: computed(() =>
      rounds().length > 0 ? attacksLogged(rounds(), round(), actorId()) : null,
    ),
  };
}
