import type { Combatant } from '../../../gen/meurpg/play/v1/combat_pb';
import type { MapLayers } from '../maps/layers';
import { Sight, type Vision } from '../maps/vision';
import { metersFixed } from '../units';
import { DFT_PER_SQUARE, type Square } from './combat-grid';
import {
  blockSquares,
  bodyOf,
  clampCorner,
  freeForLanding,
  landingBlockers,
  type LandingQuestion,
  landingSide,
} from './space';
import type { ChosenSpace } from './space-choice';
import { rangeFromSpace } from './spell-area';

/** What a player is told of a square the teleport cannot use: the same words as the server's refusal. */
export const TOO_FAR_TEXT = 'Longe demais';
export const UNAVAILABLE_TEXT = 'Esse espaço não está disponível';

/** Tenths of a foot in a foot: the ring of the map takes the reach in tenths. */
export const DFT_PER_FOOT = 10;

/** Whether a square can be picked: yes, beyond the spell's reach, or taken/seen-not (the server says no for either). */
export type Verdict = 'ok' | 'far' | 'unavailable';

/** What the picker knows of the map and of who is on it. */
export interface TeleportScene {
  readonly caster: Square | null;
  readonly reachFt: number;
  /** The master picks anywhere: the server says if the square cannot be used. */
  readonly master: boolean;
  readonly casterId: string;
  readonly combatants: readonly Combatant[];
  readonly layers: MapLayers | null;
  /** A player's fog: only a square they see can be picked. */
  readonly fog: Vision | null;
  readonly columns: number;
  readonly rows: number;
}

const SEEN_NOW: ReadonlySet<number> = new Set([Sight.Grey, Sight.Dim, Sight.Bright]);

/** The square's key in the fog's states: row-major. */
function keyOf(s: Square, columns: number): number {
  return s.row * columns + s.col;
}

/** The squares the caster holds, which the range is measured from as the server does: its mount's for a rider, fewer
 * while it squeezes. */
export function casterSpace(scene: TeleportScene): readonly Square[] {
  const body = bodyOf(scene.combatants, scene.casterId);
  return body?.held ?? (scene.caster ? [scene.caster] : []);
}

/** The caster as it lands: by itself, with the space of its own size. */
function landing(scene: TeleportScene): LandingQuestion {
  const { columns, rows, layers, combatants } = scene;
  const mover = combatants.find((c) => c.id === scene.casterId) ?? {
    id: scene.casterId,
    spaceSquares: 0,
    riderId: '',
    mountedOnId: '',
    size: 0,
  };
  return { mover, columns, rows, layers, combatants };
}

/** A square tried, as the top left of the caster's space: pulled back so that the whole space is on the map. */
export function onMap(scene: TeleportScene, square: Square): Square {
  return clampCorner(square, landingSide(landing(scene).mover), scene.columns, scene.rows);
}

/** The outline of a big caster's space from a square: solid when it can land there, else dashed all over with what is in
 * the way hatched. Nothing for a caster of one square. */
export function landingSpace(
  scene: TeleportScene,
  at: Square,
  refused: boolean,
): ChosenSpace | undefined {
  const question = landing(scene);
  const side = landingSide(question.mover);
  if (side === 1) {
    return undefined;
  }
  const block = blockSquares(at, side);
  return refused
    ? { side, solid: [], dashed: block, hatched: landingBlockers(question)(at) }
    : { side, solid: block, dashed: [], hatched: [] };
}

/** The circle of the reach around the squares held: centred on them, and wider than the reach by the distance from that
 * centre to the farthest of them, so that no square in range stands outside it. */
export function reachRing(held: readonly Square[], reachFt: number) {
  const middle = (at: readonly number[]) => (Math.min(...at) + Math.max(...at)) / 2;
  const centre = { col: middle(held.map((s) => s.col)), row: middle(held.map((s) => s.row)) };
  const spread = Math.max(...held.map((s) => Math.hypot(s.col - centre.col, s.row - centre.row)));
  return { centre, leftDft: reachFt * DFT_PER_FOOT + spread * DFT_PER_SQUARE };
}

/** The judge of a square (the top left of the space the caster would take), with the walls read once. */
export function teleportJudge(scene: TeleportScene): (square: Square) => Verdict {
  const { columns, fog } = scene;
  const question = landing(scene);
  const held = casterSpace(scene);
  const free = freeForLanding(question);
  const unseen = (s: Square) =>
    !!fog?.fogEnabled && !SEEN_NOW.has(fog.states[keyOf(s, columns)] ?? Sight.Unseen);
  return (square) => {
    if (scene.master) {
      return 'ok';
    }
    if (held.length > 0 && rangeFromSpace(held, square) > scene.reachFt) {
      return 'far';
    }
    return free(square) && !blockSquares(square, landingSide(question.mover)).some(unseen)
      ? 'ok'
      : 'unavailable';
  };
}

/** Every square of the grid the player can pick, for the tint. Empty for the master, who is not held to any. */
export function pickableSquares(scene: TeleportScene): Square[] {
  if (scene.master) {
    return [];
  }
  const judge = teleportJudge(scene);
  const out: Square[] = [];
  for (let row = 0; row < scene.rows; row++) {
    for (let col = 0; col < scene.columns; col++) {
      if (judge({ col, row }) === 'ok') {
        out.push({ col, row });
      }
    }
  }
  return out;
}

/** The refusal's words, or empty for a square that can be picked. */
export function verdictText(verdict: Verdict): string {
  if (verdict === 'far') {
    return TOO_FAR_TEXT;
  }
  return verdict === 'unavailable' ? UNAVAILABLE_TEXT : '';
}

/** What the live region says of a square: where it is, how far, and whether it can be picked. */
export function squareSpoken(
  square: Square,
  from: readonly Square[] | null,
  verdict: Verdict,
): string {
  const place = `Coluna ${square.col + 1}, linha ${square.row + 1}`;
  const far = from?.length ? `, a ${metersFixed(rangeFromSpace(from, square))}` : '';
  return verdict === 'ok'
    ? `${place}${far}. Escolhido.`
    : `${place}${far}. ${verdictText(verdict)}.`;
}
