import type { Square } from '../../core/combat/combat-grid';

/** The score of a side with no square of the map beside the token: worse than any number of neighbours. */
const NO_ROOM = 99;

/** The side of a token (its top-left square and its side in squares) where the "Vez" word goes; see `CombatMap.turnSide`. */
export function pillSide(
  at: Square,
  n: number,
  taken: ReadonlySet<string>,
  columns: number,
  rows: number,
): 'above' | 'below' | 'right' | 'left' {
  const sides: { side: 'above' | 'below' | 'right' | 'left'; cells: [number, number][] }[] = [
    {
      side: 'above',
      cells: Array.from(
        { length: n + 2 },
        (_, i) => [at.col - 1 + i, at.row - 1] as [number, number],
      ),
    },
    {
      side: 'below',
      cells: Array.from(
        { length: n + 2 },
        (_, i) => [at.col - 1 + i, at.row + n] as [number, number],
      ),
    },
    {
      side: 'right',
      cells: Array.from(
        { length: n + 2 },
        (_, i) => [at.col + n, at.row - 1 + i] as [number, number],
      ),
    },
    {
      side: 'left',
      cells: Array.from(
        { length: n + 2 },
        (_, i) => [at.col - 1, at.row - 1 + i] as [number, number],
      ),
    },
  ];
  const own = (col: number, row: number) =>
    col >= at.col && col < at.col + n && row >= at.row && row < at.row + n;
  const score = (cells: [number, number][]) => {
    // The cell in the middle of the side (right against the token) is on the map or the pill has no room; the ends only count when a token is there.
    const middle = cells.slice(1, -1);
    if (middle.some(([col, row]) => col < 0 || row < 0 || col >= columns || row >= rows)) {
      return NO_ROOM;
    }
    return cells.filter(([col, row]) => !own(col, row) && taken.has(`${col},${row}`)).length;
  };
  const scored = sides.map((s) => ({ side: s.side, score: score(s.cells) }));
  return scored.reduce((best, s) => (s.score < best.score ? s : best)).side;
}
