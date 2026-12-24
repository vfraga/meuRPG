import type { Combatant, Encounter } from '../../../gen/meurpg/play/v1/combat_pb';
import { ownerOf } from './creature-names';

/**
 * Whose turn stands for a combatant (#874): a creature that acts with its owner's bonus action has no initiative and no
 * turn, so it goes with its owner; anyone else stands for itself. The turn event, the wait of an offer, the offer's form
 * and the map's crop ask here; a reader of who holds the turn or acts in a joint one reads the turn's members, which a
 * commanded creature is not.
 */
export function turnHolder(e: Encounter, c: Combatant): Combatant {
  return (c.actsOnOwnerBonus ? ownerOf(e, c) : null) ?? c;
}

/** The commanded creatures still in the fight whose turn this combatant's stands for. */
export function commandedOf(e: Encounter, owner: Combatant): Combatant[] {
  return e.combatants.filter(
    (c) => c.actsOnOwnerBonus && !c.defeated && c !== owner && turnHolder(e, c).id === owner.id,
  );
}
