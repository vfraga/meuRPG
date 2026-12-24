import { type Combatant, EncounterBlockedReason } from '../../../gen/meurpg/play/v1/combat_pb';
import { CreatureSize } from '../../../gen/meurpg/rules/v1/rules_pb';
import type { MapLayers } from '../maps/layers';
import type { Square } from './combat-grid';
import { type Direction, rangeFromSpace, rangeFt } from './spell-area';

/**
 * The space of a creature on the grid: the block of squares it takes, and what the page can say of a place before it asks
 * the server (which decides). It judges from what the page has: the map's layers, the edge and the creatures it sees.
 */

/** The side of a creature's space in squares, as the server says it (it sends none for one square). */
export function spaceSide(c: Pick<Combatant, 'spaceSquares'>): number {
  return Math.max(1, c.spaceSquares);
}

/** Whether a move of this combatant changes more than its square: it takes more than one square or squeezes, or it rides
 * or carries a creature that does. The page reads the combat again for it, since the move says only the square. */
export function moveNeedsRead(combatants: readonly Combatant[], id: string): boolean {
  const moved = combatants.find((c) => c.id === id);
  if (!moved) {
    return false;
  }
  return combatants
    .filter((c) => c.id === id || c.id === moved.mountedOnId || c.id === moved.riderId)
    .some((c) => spaceSide(c) > 1 || c.squeezed);
}

/** The squares of a block of `side` from its top-left square, in reading order. */
export function blockSquares(at: Square, side: number): Square[] {
  return Array.from({ length: side * side }, (_, i) => ({
    col: at.col + (i % side),
    row: at.row + Math.floor(i / side),
  }));
}

/** The squares a standing creature holds: its block, or less while it squeezes. */
export function heldSquares(c: Combatant): Square[] {
  return c.squeezed && c.squeezedSquares.length > 0
    ? c.squeezedSquares.map((s) => ({ col: s.col, row: s.row }))
    : blockSquares({ col: c.col, row: c.row }, spaceSide(c));
}

/** What stands on the map for a creature: its stored square, the side of the space and the squares held. */
export interface Body {
  readonly at: Square;
  readonly side: number;
  readonly held: readonly Square[];
}

/** The body the rules measure a creature from: its mount's for a rider. `null` when it is not on the map. */
export function bodyOf(combatants: readonly Combatant[], id: string): Body | null {
  const me = combatants.find((c) => c.id === id);
  const mount = me?.mountedOnId
    ? combatants.find((c) => c.id === me.mountedOnId && c.placed)
    : undefined;
  const c = mount ?? me;
  return c?.placed
    ? { at: { col: c.col, row: c.row }, side: spaceSide(c), held: heldSquares(c) }
    : null;
}

const squared = (a: Square, b: Square) => (a.col - b.col) ** 2 + (a.row - b.row) ** 2;

/** The square a creature holds that is nearest to another one, the first in reading order among equals. */
export function nearestHeld(held: readonly Square[], to: Square): Square {
  return held.reduce((best, s) => (squared(s, to) < squared(best, to) ? s : best));
}

/** The distance between two bodies, from the nearest squares they hold, in feet (the server's `SpaceRangeFt`). */
export function rangeBetween(a: Body, b: Body): number {
  return Math.min(...b.held.map((s) => rangeFromSpace(a.held, s)));
}

/** The square of an edge an area toward this side starts on: the far one, the near one, or the middle (the top or left
 * one of the two of an even side). */
function edgeOffset(toward: number, side: number): number {
  return toward === 0 ? Math.floor((side - 1) / 2) : toward > 0 ? side - 1 : 0;
}

/**
 * The square an area toward `d` leaves from, as the server's `OpenEdge` says it: the middle of that side of the space (its
 * corner on a diagonal), or the held one nearest to it; with a wall or a shut door there, the nearest free one of the side.
 * A portcullis is no wall for an area.
 */
export function edgeSquare(body: Body, d: Direction, layers: MapLayers | null): Square {
  const at = nearestHeld(body.held, {
    col: body.at.col + edgeOffset(d.dx, body.side),
    row: body.at.row + edgeOffset(d.dy, body.side),
  });
  const doors = shutDoors(layers).filter((door) => door.state !== DOOR_BARRED);
  const walls = keys([...(layers?.walls ?? []), ...doors]);
  if (!walls.has(keyOf(at))) {
    return at;
  }
  const open = body.held.filter(
    (s) =>
      ((d.dx !== 0 && s.col === at.col) || (d.dy !== 0 && s.row === at.row)) &&
      !walls.has(keyOf(s)),
  );
  return open.reduce((best, s) => (rangeFt(at, s) < rangeFt(at, best) ? s : best), open[0] ?? at);
}

/** The top-left square pulled back so that the whole space is on the map. */
export function clampCorner(at: Square, side: number, columns: number, rows: number): Square {
  return {
    col: Math.max(0, Math.min(at.col, columns - side)),
    row: Math.max(0, Math.min(at.row, rows - side)),
  };
}

export type SpaceState = 'free' | 'edge' | 'taken' | 'wall' | 'offMap' | 'squeezed';

export interface SpaceJudgement {
  readonly state: SpaceState;
  readonly at: Square;
  readonly side: number;
  /** The squares the creature would hold there. */
  readonly held: readonly Square[];
  /** The squares in the way: the walls, the shared ones, or those a squeeze leaves out. */
  readonly blocked: readonly Square[];
  /** The creatures in the way, by name, in combat order. */
  readonly who: readonly string[];
}

/** A grapple in force: who holds whom. */
export interface Holding {
  readonly grapplerId: string;
  readonly grappledId: string;
}

export interface SpaceQuestion {
  readonly mover: Combatant;
  /** The top-left square asked about, already on the map. */
  readonly at: Square;
  readonly columns: number;
  readonly rows: number;
  readonly layers: MapLayers | null;
  readonly combatants: readonly Combatant[];
  /** The drop walks (the master's drag without "Movimento forçado"), so it opens the closed doors it needs and takes
   * along what the mover holds; else it only places. */
  readonly walks: boolean;
  readonly grapples: readonly Holding[];
}

const keyOf = (s: Square) => `${s.col},${s.row}`;

function keys(squares: readonly Square[] | undefined): Set<string> {
  return new Set((squares ?? []).map(keyOf));
}

/** A door that is open leaves its square to stand on. */
const DOOR_OPEN = 1;

/** A portcullis: it stops a walk, not sight or an area. */
const DOOR_BARRED = 4;

/** The doors that are not open: closed, locked, barred or secret. */
function shutDoors(layers: MapLayers | null): NonNullable<MapLayers['doors']> {
  return (layers?.doors ?? []).filter((d) => d.state !== DOOR_OPEN);
}

/** The squares no creature can stand on: a wall, a column, "Não dá para passar" and, unless a walk opens the doors, any
 * door that is not open. */
function unstandable(layers: MapLayers | null, doorsOpen: boolean): Set<string> {
  const doors = doorsOpen ? [] : shutDoors(layers);
  return keys([
    ...(layers?.walls ?? []),
    ...(layers?.threeQuarters ?? []),
    ...(layers?.noPass ?? []),
    ...doors,
  ]);
}

/** Whether what is left out of a 2 by 2 space leaves two squares that only touch at a corner, where nobody stands. */
function pinched(side: number, left: readonly Square[]): boolean {
  return (
    side === 2 && left.length === 2 && left[0].col !== left[1].col && left[0].row !== left[1].row
  );
}

/** Whether a block one square smaller, inside the space, touches none of `out`. */
function fitsSmaller(at: Square, side: number, out: ReadonlySet<string>): boolean {
  const corners = blockSquares(at, 2);
  return corners.some((corner) => blockSquares(corner, side - 1).every((s) => !out.has(keyOf(s))));
}

/** The other creatures that stand on one of `squares`, and the squares they share with it. */
function inTheWay(
  q: Pick<SpaceQuestion, 'walks' | 'grapples' | 'combatants'> & {
    readonly mover: Pick<Combatant, 'id' | 'mountedOnId' | 'riderId'>;
  },
  squares: readonly Square[],
) {
  const mine = keys(squares);
  // A walk takes along the creature the mover holds, so that one is not in the way.
  const carried = q.walks ? q.grapples.find((g) => g.grapplerId === q.mover.id)?.grappledId : '';
  const shared = new Set<string>();
  const who: string[] = [];
  for (const o of q.combatants) {
    const pair = o.id === q.mover.mountedOnId || o.id === q.mover.riderId;
    if (o.id === q.mover.id || o.id === carried || pair || o.defeated || !o.placed) {
      continue;
    }
    const held = heldSquares(o).filter((s) => mine.has(keyOf(s)));
    if (held.length > 0) {
      who.push(o.label);
      held.forEach((s) => shared.add(keyOf(s)));
    }
  }
  return { who, shared: squares.filter((s) => shared.has(keyOf(s))) };
}

/** The side of the space a creature takes when it lands alone. A rider's `spaceSquares` is its mount's, which it
 * leaves behind: it lands with the space of its own size. */
export function landingSide(c: Pick<Combatant, 'mountedOnId' | 'spaceSquares' | 'size'>): number {
  return c.mountedOnId ? Math.max(1, c.size - CreatureSize.SMALL) : spaceSide(c);
}

/** A creature that lands somewhere instead of walking there: whose space has to be free, and of whom. */
export interface LandingQuestion {
  readonly mover: Pick<Combatant, 'id' | 'mountedOnId' | 'spaceSquares' | 'riderId' | 'size'>;
  readonly columns: number;
  readonly rows: number;
  readonly layers: MapLayers | null;
  readonly combatants: readonly Combatant[];
}

/**
 * The squares of the space from a top left square that keep a landing (a teleport) out, which never squeezes: those nobody
 * can stand on and those somebody else holds. A rider lands without its mount, so the mount's squares are taken for it.
 * One square of a creature of one square is kept out by a wall alone, as the server's rule says.
 */
export function landingBlockers(q: LandingQuestion): (at: Square) => Square[] {
  const side = landingSide(q.mover);
  const solid = side > 1 ? unstandable(q.layers, false) : keys(q.layers?.walls);
  const question = { ...q, mover: { ...q.mover, mountedOnId: '' }, walks: false, grapples: [] };
  return (at) => {
    const block = blockSquares(at, side);
    const shared = keys(inTheWay(question, block).shared);
    return block.filter((s) => solid.has(keyOf(s)) || shared.has(keyOf(s)));
  };
}

/** Whether the whole space from a top left square is on the map and free for a landing (see `landingBlockers`). */
export function freeForLanding(q: LandingQuestion): (at: Square) => boolean {
  const side = landingSide(q.mover);
  const blockers = landingBlockers(q);
  return (at) => at.col + side <= q.columns && at.row + side <= q.rows && blockers(at).length === 0;
}

/** What a squeeze leaves out of the block: the squares nobody can stand on, a shut door too while a smaller space fits
 * beside it. `null` where the creature does not squeeze. */
function leftOut(q: SpaceQuestion, block: readonly Square[]): readonly Square[] | null {
  const side = spaceSide(q.mover);
  for (const doorsOpen of q.walks ? [false, true] : [false]) {
    const out = unstandable(q.layers, doorsOpen);
    const left = block.filter((s) => out.has(keyOf(s)));
    if (left.length > 0 && !pinched(side, left) && fitsSmaller(q.at, side, out)) {
      return left;
    }
  }
  return null;
}

/**
 * What the page says of the mover at a place, by the server's own rule: a wall refuses when no block one square smaller is
 * free of walls, or when the walls leave a 2 by 2 space only two squares at a corner; a creature on a square that is no
 * wall refuses; a space with a square that cannot be stood on (see `unstandable`) is squeezed when a block one square
 * smaller can be, except for such a corner pair. A walk leaves a door shut when it can squeeze beside it, and opens the one
 * it needs. A creature of one square is never judged.
 */
export function judgeSpace(q: SpaceQuestion): SpaceJudgement {
  const side = spaceSide(q.mover);
  const block = blockSquares(q.at, side);
  const found = (
    state: SpaceState,
    blocked: readonly Square[] = [],
    who: readonly string[] = [],
    held: readonly Square[] = block,
  ): SpaceJudgement => ({ state, at: q.at, side, held, blocked, who });
  if (side === 1) {
    return found('free');
  }
  const walls = keys(q.layers?.walls);
  const walled = block.filter((s) => walls.has(keyOf(s)));
  if (walled.length > 0 && (pinched(side, walled) || !fitsSmaller(q.at, side, walls))) {
    return found('wall', walled);
  }
  const way = inTheWay(
    q,
    block.filter((s) => !walls.has(keyOf(s))),
  );
  if (way.who.length > 0) {
    return found('taken', way.shared, way.who);
  }
  const left = leftOut(q, block);
  if (left) {
    const held = block.filter((s) => !left.includes(s));
    return found('squeezed', left, [], held);
  }
  const edge =
    q.at.col === 0 || q.at.row === 0 || q.at.col + side === q.columns || q.at.row + side === q.rows;
  return found(edge ? 'edge' : 'free');
}

/** The state of the server's refusal of a master's drop for want of room; `null` for any other reason. */
export function refusedState(reason: EncounterBlockedReason): SpaceState | null {
  switch (reason) {
    case EncounterBlockedReason.WALL_ON_SQUARE:
      return 'wall';
    case EncounterBlockedReason.SQUARE_OCCUPIED:
      return 'taken';
    case EncounterBlockedReason.SPACE_OFF_MAP:
      return 'offMap';
    default:
      return null;
  }
}
