import type { Combatant } from '../../../gen/meurpg/play/v1/combat_pb';
import type { MapLayers } from '../maps/layers';
import type { Square } from './combat-grid';
import { blockSquares, heldSquares, judgeSpace, spaceSide } from './space';

/** The outline of the space of a big creature at the square chosen on "Mover". */
export interface ChosenSpace {
  readonly side: number;
  readonly solid: readonly Square[];
  readonly dashed: readonly Square[];
  readonly hatched: readonly Square[];
}

export interface ChoiceQuestion {
  readonly mover: Combatant;
  /** The square chosen: the top left of the space. */
  readonly at: Square;
  readonly columns: number;
  readonly rows: number;
  readonly layers: MapLayers | null;
  readonly combatants: readonly Combatant[];
  /** The creature the mover drags along, which is not in its way. */
  readonly dragged?: string;
  /** The page says the move cannot be made. */
  readonly refused: boolean;
  /** Whether the server says the move ends squeezed; `null` when it said nothing of the square. */
  readonly squeezes: boolean | null;
}

/**
 * Solid on the squares the creature would hold; divided when it would stand squeezed (the rest dashed and hatched);
 * dashed all over when it cannot go there, with what the page sees in the way hatched. The server's word decides
 * whether it squeezes; the page only says where. `null` for a creature of one square.
 */
export function chosenSpace(q: ChoiceQuestion): ChosenSpace | null {
  const side = spaceSide(q.mover);
  if (side === 1) {
    return null;
  }
  const space = (
    solid: readonly Square[],
    dashed: readonly Square[] = [],
    hatched: readonly Square[] = [],
  ): ChosenSpace => ({ side, solid, dashed, hatched });
  if (q.at.col === q.mover.col && q.at.row === q.mover.row) {
    return space(heldSquares(q.mover));
  }
  const grapples = q.dragged ? [{ grapplerId: q.mover.id, grappledId: q.dragged }] : [];
  const judged = judgeSpace({ ...q, walks: true, grapples });
  const inTheWay = judged.state === 'wall' || judged.state === 'taken';
  if (q.refused || (q.squeezes === null && inTheWay)) {
    return space([], blockSquares(q.at, side), inTheWay ? judged.blocked : []);
  }
  if (q.squeezes !== false && judged.state === 'squeezed') {
    return space(judged.held, judged.blocked, judged.blocked);
  }
  return space(blockSquares(q.at, side));
}
