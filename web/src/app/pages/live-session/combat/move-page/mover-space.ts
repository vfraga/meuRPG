import type { Combatant, Encounter } from '../../../../../gen/meurpg/play/v1/combat_pb';
import type { Square } from '../../../../core/combat/combat-grid';
import type { SquareVerdict } from '../../../../core/combat/move-plan';
import { clampCorner, spaceSide } from '../../../../core/combat/space';
import { chosenSpace } from '../../../../core/combat/space-choice';
import type { MapLayers } from '../../../../core/maps/layers';
import type { Chosen } from '../../../../shared/combat-map/combat-map';

/** The frame of the square chosen, with the outline of the whole space when the mover takes more than one square. */
export function spaceFrame(
  frame: Chosen | null,
  mover: Combatant | null | undefined,
  encounter: Encounter,
  layers: MapLayers,
  verdict: SquareVerdict | null,
  dragged: string | undefined,
): Chosen | null {
  if (!frame || !mover) {
    return frame;
  }
  const space = chosenSpace({
    mover,
    at: frame.square,
    columns: encounter.gridColumns,
    rows: encounter.gridRows,
    layers,
    combatants: encounter.combatants,
    dragged,
    refused: frame.refused,
    squeezes: verdict?.kind === 'ok' ? verdict.square.endsSqueezed : null,
  });
  return space ? { ...frame, space } : frame;
}

/** A square chosen, as the top left of the mover's space: the space of a big mover stops at the edge. */
export function onMap(
  mover: Combatant | null | undefined,
  at: Square,
  { gridColumns, gridRows }: Encounter,
): Square {
  return clampCorner(at, sideOf(mover), gridColumns, gridRows);
}

/** The side of the mover's space, in squares: 1 while there is no mover. */
export function sideOf(mover: Combatant | null | undefined): number {
  return mover ? spaceSide(mover) : 1;
}
