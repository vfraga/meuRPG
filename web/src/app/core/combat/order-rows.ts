import type { Combatant, Encounter } from '../../../gen/meurpg/play/v1/combat_pb';
import { ownerOf } from './creature-names';

/** The order's own rows: everyone but the commanded creatures whose owner the reader has, and the fallen ones. */
export const orderWithoutCommanded = (e: Encounter): Combatant[] =>
  e.combatants.filter((c) => !c.actsOnOwnerBonus || (!c.defeated && !ownerOf(e, c)));
