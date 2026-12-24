import { computed } from '@angular/core';

import type { Combatant } from '../../../gen/meurpg/play/v1/combat_pb';
import type { Square } from '../../core/combat/combat-grid';
import {
  blockSquares,
  clampCorner,
  heldSquares,
  type Holding,
  judgeSpace,
  type SpaceJudgement,
  spaceSide,
  type SpaceState,
} from '../../core/combat/space';
import type { ChosenSpace } from '../../core/combat/space-choice';
import { combatantInitial, isPlayer } from '../../core/combat/combat-view';
import { isCreature } from '../../core/combat/creature-names';
import type { MapLayers } from '../../core/maps/layers';
import { centreOf, middleOf, tokenBox } from './space-box';

/** The big creature held over the map, and what the page judges of the place. */
export interface SpaceHeld extends SpaceJudgement {
  readonly id: string;
  readonly name: string;
}

/** A drop the server turned down for want of room. */
export interface RefusedSpace {
  readonly id: string;
  readonly at: Square;
  readonly state: SpaceState;
}

/** How a drag on the map moves: whether it walks, and who holds whom. */
export interface DragRules {
  readonly walks: boolean;
  readonly grapples: readonly Holding[];
}

export interface SpaceHoldSources {
  /** The outline is the master's: a player's drag opens "Mover", where the space is read. */
  readonly master: () => boolean;
  readonly combatants: () => readonly Combatant[];
  readonly grid: () => { readonly columns: number; readonly rows: number };
  readonly layers: () => MapLayers | null;
  /** The token under the pointer, and the top left square it is over. */
  readonly drag: () => (Square & { readonly id: string }) | null;
  /** The top left square the arrow keys went to, and the creature they move. */
  readonly cursor: () => Square | null;
  readonly keyboardId: () => string | null;
  readonly refused: () => RefusedSpace | null;
  readonly rules: () => DragRules;
  /** The outline of the square chosen on "Mover", which the page judged. */
  readonly chosen: () => ChosenSpace | null;
}

/** The states the outline draws dashed: what does not fit. */
const NO_FIT: readonly SpaceState[] = ['taken', 'wall', 'offMap'];

/** What the map knows of the big creature held: where its space goes, what to outline and the ghost of its token. */
export class SpaceHold {
  readonly held = computed<SpaceHeld | null>(() => {
    const drag = this.from.drag();
    const cursor = this.from.cursor();
    const id = drag?.id ?? (cursor ? this.from.keyboardId() : null);
    const at = drag ?? cursor;
    return this.from.master() && id && at ? this.judge(id, at) : null;
  });

  /** The outline of the space held, else of the drop the server turned down, else of the square chosen. */
  readonly outline = computed(() => {
    const refused = this.from.refused();
    const held = this.held();
    const judged = held ?? (refused ? this.judge(refused.id, refused.at) : null);
    const state = held?.state ?? refused?.state;
    if (!judged || !state || (!held && state === 'offMap')) {
      return this.from.chosen();
    }
    const block = blockSquares(judged.at, judged.side);
    if (NO_FIT.includes(state)) {
      return { solid: [], dashed: block, hatched: judged.blocked };
    }
    return {
      solid: judged.held,
      dashed: state === 'squeezed' ? judged.blocked : [],
      hatched: state === 'squeezed' ? judged.blocked : [],
    };
  });

  /** The see-through token in the hand: one size smaller, on the squares it would hold, when it would squeeze. */
  readonly ghost = computed(() => {
    const held = this.held();
    const combatant = held && this.combatant(held.id);
    if (!held || !combatant) {
      return null;
    }
    const { columns, rows } = this.from.grid();
    const middle = middleOf(held.held);
    return {
      initial: combatantInitial(combatant.label),
      npc: !isPlayer(combatant) && !isCreature(combatant),
      x: (middle.col / columns) * 100,
      y: (middle.row / rows) * 100,
      span: held.state === 'squeezed' ? held.side - 1 : held.side,
    };
  });

  /** The plate under each creature that stands squeezed. */
  readonly plates = computed(() =>
    this.standingSqueezed().map((c) => ({ id: c.id, squares: heldSquares(c) })),
  );

  /** The mark on the corner of each squeezed token, where the map draws it (in percent, and its side). */
  readonly badges = computed(() => {
    const { columns, rows } = this.from.grid();
    return this.standingSqueezed().map((c) => {
      const box = tokenBox(c, null, columns, rows);
      return { id: c.id, ...centreOf(box, columns, rows), span: box.span };
    });
  });

  constructor(private readonly from: SpaceHoldSources) {}

  /** The squeezed creatures the viewer sees, but the one in hand: they have the plate and the mark. */
  private standingSqueezed(): Combatant[] {
    const master = this.from.master();
    return this.from
      .combatants()
      .filter(
        (c) => c.placed && c.squeezed && (master || !c.hidden) && c.id !== this.from.drag()?.id,
      );
  }

  /** Whether the token takes more than one square, so that Esc gives up its drag. */
  big(id: string): boolean {
    const c = this.combatant(id);
    return !!c && spaceSide(c) > 1;
  }

  /** The square of a big token the pointer took it by, counted from its top left. */
  grabbed(c: Combatant, under: Square): Square {
    const far = spaceSide(c) - 1;
    const within = (n: number) => Math.max(0, Math.min(far, n));
    return { col: within(under.col - c.col), row: within(under.row - c.row) };
  }

  /** The top left square of a drag: the square grabbed stays under the pointer, and the space stops at the edge. */
  corner(id: string, under: Square, grab: Square): Square {
    const c = this.combatant(id);
    const side = c ? spaceSide(c) : 1;
    if (side === 1) {
      return under;
    }
    const { columns, rows } = this.from.grid();
    return clampCorner(
      { col: under.col - grab.col, row: under.row - grab.row },
      side,
      columns,
      rows,
    );
  }

  /** A big creature let go where it stands: nothing to move and nothing to ask. */
  inPlace(drop: Square & { readonly id: string }): boolean {
    const c = this.combatant(drop.id);
    return !!c && spaceSide(c) > 1 && c.col === drop.col && c.row === drop.row;
  }

  private combatant(id: string): Combatant | undefined {
    return this.from.combatants().find((c) => c.id === id);
  }

  private judge(id: string, at: Square): SpaceHeld | null {
    const mover = this.combatant(id);
    if (!mover || spaceSide(mover) === 1) {
      return null;
    }
    const { columns, rows } = this.from.grid();
    const judged = judgeSpace({
      mover,
      at: { col: at.col, row: at.row },
      columns,
      rows,
      layers: this.from.layers(),
      combatants: this.from.combatants(),
      ...this.from.rules(),
    });
    return { ...judged, id, name: mover.label };
  }
}
