import type { Square } from '../../../core/combat/combat-grid';

/** How far inside the squares the outline runs, in squares, so it is whole at the map's edge. */
const INSET = 0.07;

/** The sides of a square, each as its neighbour and the line along it, inset. */
const SIDES = [
  { dc: 0, dr: -1, x1: 0, y1: INSET, x2: 1, y2: INSET },
  { dc: 0, dr: 1, x1: 0, y1: 1 - INSET, x2: 1, y2: 1 - INSET },
  { dc: -1, dr: 0, x1: INSET, y1: 0, x2: INSET, y2: 1 },
  { dc: 1, dr: 0, x1: 1 - INSET, y1: 0, x2: 1 - INSET, y2: 1 },
];

/** The border of a set of squares: each side of a square with no neighbour in the set. */
export function edgesPath(squares: readonly Square[]): string {
  const has = new Set(squares.map((s) => `${s.col},${s.row}`));
  const out = (col: number, row: number) => !has.has(`${col},${row}`);
  return squares
    .flatMap((s) =>
      SIDES.filter((side) => out(s.col + side.dc, s.row + side.dr)).map((side) => {
        // At a corner of the set the line stops where the other one runs.
        const along = side.dc === 0;
        const start = along ? out(s.col - 1, s.row) : out(s.col, s.row - 1);
        const end = along ? out(s.col + 1, s.row) : out(s.col, s.row + 1);
        const x1 = s.col + side.x1 + (along && start ? INSET : 0);
        const y1 = s.row + side.y1 + (!along && start ? INSET : 0);
        const x2 = s.col + side.x2 - (along && end ? INSET : 0);
        const y2 = s.row + side.y2 - (!along && end ? INSET : 0);
        return `M${x1} ${y1}L${x2} ${y2}`;
      }),
    )
    .join('');
}

/** The middle of a square's side, where the two short hatch lines start and end. */
const MID = 0.5;

/** Three slanted lines across each square. */
export function hatchPath(squares: readonly Square[]): string {
  return squares
    .map(({ col, row }) =>
      [
        [MID, INSET, INSET, MID],
        [1 - INSET, INSET, INSET, 1 - INSET],
        [1 - INSET, MID, MID, 1 - INSET],
      ]
        .map(([x1, y1, x2, y2]) => `M${col + x1} ${row + y1}L${col + x2} ${row + y2}`)
        .join(''),
    )
    .join('');
}
