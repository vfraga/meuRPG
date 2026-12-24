import type { Combatant } from '../../../gen/meurpg/play/v1/combat_pb';
import type { Square } from '../../core/combat/combat-grid';
import { blockSquares, clampCorner, heldSquares, spaceSide } from '../../core/combat/space';
import type { HitBox } from './pick-hit';

/** Where the map draws a token: its top left, between squares for a squeezed one, and its side in squares. */
export interface TokenBox {
  readonly col: number;
  readonly row: number;
  readonly span: number;
}

/** The side the token is drawn on: its space, one size smaller while it stands squeezed (not while it is dragged). */
export function drawnSide(c: Combatant, dragged: boolean, columns: number, rows: number): number {
  const side = spaceSide(c) - (c.squeezed && !dragged ? 1 : 0);
  return Math.max(1, Math.min(side, columns, rows));
}

/** The squares a token stands on: where it is dragged, or what its creature holds (on the map). */
export function standingSquares(
  c: Combatant,
  dragged: Square | null,
  columns: number,
  rows: number,
): Square[] {
  const side = spaceSide(c);
  if (dragged || !c.squeezed) {
    return blockSquares(clampCorner(dragged ?? c, side, columns, rows), side);
  }
  return heldSquares(c);
}

/** The middle of the squares, in squares. */
export function middleOf(squares: readonly Square[]): { col: number; row: number } {
  const cols = squares.map((s) => s.col);
  const rows = squares.map((s) => s.row);
  return {
    col: (Math.min(...cols) + Math.max(...cols) + 1) / 2,
    row: (Math.min(...rows) + Math.max(...rows) + 1) / 2,
  };
}

/** The token centred on the squares its creature stands on. */
export function tokenBox(
  c: Combatant,
  dragged: Square | null,
  columns: number,
  rows: number,
): TokenBox {
  const span = drawnSide(c, !!dragged, columns, rows);
  const middle = middleOf(standingSquares(c, dragged, columns, rows));
  return { col: middle.col - span / 2, row: middle.row - span / 2, span };
}

/** A box's centre in percent of the map. */
export function centreOf(box: TokenBox, columns: number, rows: number): { x: number; y: number } {
  return {
    x: ((box.col + box.span / 2) / columns) * 100,
    y: ((box.row + box.span / 2) / rows) * 100,
  };
}

/** What a tap may hit: a squeezed creature only on the squares it holds. */
export function hitBoxes(c: Combatant, box: TokenBox): HitBox[] {
  return c.squeezed
    ? heldSquares(c).map((s) => ({ id: c.id, ...s, span: 1 }))
    : [{ id: c.id, ...box }];
}
