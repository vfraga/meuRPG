import {
  Component,
  computed,
  effect,
  ElementRef,
  input,
  output,
  signal,
  viewChild,
} from '@angular/core';
import { MatIconModule } from '@angular/material/icon';

import type { Combatant } from '../../../gen/meurpg/play/v1/combat_pb';
import {
  DFT_PER_SQUARE,
  type Square,
  squareCenter,
  stepSquare,
} from '../../core/combat/combat-grid';
import { clampCorner, spaceSide } from '../../core/combat/space';
import { areaLine } from '../area-picker/area-moves';
import { type Chosen, ChosenFrame } from './chosen-frame';
import { boardOf, frameOf, squareIn } from './map-window';
import type { DoorSquare, MapLayers } from '../../core/maps/layers';
import { conditionTags } from '../../core/combat/conditions';
import { combatantInitial, isPlayer } from '../../core/combat/combat-view';
import { isCreature } from '../../core/combat/creature-names';
import { CombatantToken } from '../combatant-token/combatant-token';
import { fightWindow, type SquareWindow, type Vision } from '../../core/maps/vision';
import { FogBase } from '../fog-map/fog-base';
import { DoorPicks } from '../map-layers/door-picks';
import { MapLayersOverlay } from '../map-layers/map-layers';
import { gridPath, watchUnit } from './measure-unit';
import { type MapAim, type PickMark, type PickNote, PickLayer } from './pick-layer';
import { pillSide } from './pill-side';
import { centreOf, drawnSide, hitBoxes, standingSquares, tokenBox } from './space-box';
import { type DragRules, type RefusedSpace, SpaceHold, type SpaceHeld } from './space-hold';
import { SpaceLayer } from './space-layer';

export type { Chosen } from './chosen-frame';
export type { PickMark, PickNote } from './pick-layer';
export type { DragRules, RefusedSpace, SpaceHeld } from './space-hold';

/** The map's picture: its URL and size (the frame is reserved from it). */
export interface CombatMapImage {
  readonly url: string;
  readonly width: number;
  readonly height: number;
}

/** What the server said a combatant reaches (`GetMoveOptions`): the square it
 * starts from, the radius of the circle in tenths of a foot (the movement it has
 * left, or a jump's limit) and the squares it can go to. The map only draws it. */
export interface Reach {
  readonly origin: Square;
  readonly centre?: Square;
  readonly leftDft: number;
  readonly squares: readonly Square[];
}

/** A reactor whose reach a pending opportunity offer is about, and the square
 * where the mover left it: drawn for whoever answers (E9-13). */
export interface OfferMark {
  readonly reactor: Square;
  readonly left: Square | null;
}

/** Where a creature the mover drags ends up (W7-X): the square the server worked out, and the creature's initial. */
export interface DraggedMark {
  readonly square: Square;
  readonly initial: string;
}

export interface TokenDrop extends Square {
  readonly id: string;
}

/**
 * The battle map (RN-21; E6-02, E6-04, E6-05, E6-10, E6-11): the map's image,
 * the grid on top of it and a token on each combatant's square. Presentational:
 * it never calls the API; the page saves what it reports.
 *
 * - **Who is drawn:** the combatants that have a square. A player never gets a
 *   hidden one from the server; the master's hidden ones are drawn dashed.
 * - **Fog:** a player's map with the fog on is `app-fog-base` (the tiles, the layers and the
 *   shading of what they see) instead of the image; the combatants are what the server sends them.
 * - **Layers:** the walls, the difficult terrain and the cover, drawn
 *   by `app-map-layers` over the image, and the doors, one mark per kind; with `doorPicks` the master taps a door.
 * - **Reach (E6-10, docs/design/README.md):** the squares the server says a combatant
 *   can go to, tinted, inside a dashed circle of the movement left. A square the
 *   circle holds that is not tinted gets no mark of its own.
 * - **Offers (E9-13):** a dashed outline on the square of the reactor of a pending
 *   opportunity attack and a label on the square the mover left.
 * - **Moving:** the master drags any token (`masterMoves`); a player drags
 *   their own inside the reach (`ownMoveId`). With `pickSquares`, a click on
 *   a square (or an arrow key) chooses it (`choose`) and Enter confirms
 *   (`confirm`), the phone's "Mover" page. The map is one focus stop; the
 *   arrows move the choice one square.
 * - **Big creatures:** the token takes the space the server says. While one is held, with the pointer or the arrows, its
 *   space is outlined, with a ghost of the token, and `held` tells what the page judges of it (`core/combat/space`).
 *   The square grabbed stays under the pointer, the space stops at the edge, and `refused` keeps the outline of a drop
 *   the server turned down. A creature that squeezes is drawn one size smaller on a plate over its squares.
 * - **Size:** it fills its container; with `cellPx` each square has that side
 *   and the container scrolls (the "Mover" page zooms in).
 */
@Component({
  selector: 'app-combat-map',
  imports: [
    ChosenFrame,
    CombatantToken,
    DoorPicks,
    FogBase,
    MapLayersOverlay,
    MatIconModule,
    SpaceLayer,
  ],
  templateUrl: './combat-map.html',
  styleUrl: './combat-map.scss',
})
export class CombatMap {
  readonly image = input.required<CombatMapImage>();
  readonly mapName = input('');
  readonly columns = input.required<number>();
  readonly rows = input.required<number>();
  readonly combatants = input<readonly Combatant[]>([]);
  readonly isMaster = input(false);
  readonly currentId = input('');
  readonly reach = input<Reach | null>(null);
  readonly layers = input<MapLayers | null>(null);
  /** A player's map with the fog of war on (MR-036, E9-03): what they see, drawn with the tiles the server made for them in place of the image. */
  readonly fog = input<Vision | null>(null);
  /** A window of squares that is the map's frame in place of the grid, past its edge too (a player on a map with fog:
   * `fightWindow`). Squares outside the grid are black, like the ones not seen. */
  readonly view = input<SquareWindow | null>(null);
  /** The map works the window out itself, from its fog and combatants ("Ver mapa"). */
  readonly windowed = input(false);
  readonly offers = input<readonly OfferMark[]>([]);
  readonly chosen = input<Chosen | null>(null);
  /** Where the creature the mover drags ends up if the mover goes to the chosen square: a dashed token (W7-X). */
  readonly dragged = input<DraggedMark | null>(null);
  /** One square marked without a token (E6-02: "O quadrado marcado tem
   * 1,5 m"), to judge the grid's size by. */
  readonly mark = input<Square | null>(null);
  readonly masterMoves = input(false);
  /** The master's "Movimento forçado" is on: while a token is dragged, its square of origin is marked and a dashed line runs from it. */
  readonly forcedDrag = input(false);
  readonly ownMoveId = input<string | null>(null);
  readonly pickSquares = input(false);
  /** The player chooses a target on the map (C7-04): the creatures offered are ringed buttons, the ones that cannot be chosen dimmed. */
  readonly pick = input<readonly PickMark[] | null>(null);
  /** The master's map: who the monster on turn reaches, drawn and never in the way of a drag. */
  readonly aim = input<MapAim | null>(null);
  /** Why the creature the player tapped cannot be the target, as a chip over the map. */
  readonly pickNote = input<PickNote | null>(null);
  /** Side of one square in pixels; `null` fits the map to its container. */
  readonly cellPx = input<number | null>(null);
  /** The master's map: each door is a button that opens its sheet (E10-05 10), over the layers and under the tokens. */
  readonly doorPicks = input(false);
  /** The "Vez" word above the one on turn: left out where the page is about one mover (the "Mover" page). */
  readonly showTurn = input(true);
  /** A square picker's map: a tap on any token chooses its square, `hintId` describes the map, and with `sides` the line runs
   * from side to side of the two squares. */
  readonly squarePicker = input<{ readonly hintId: string; readonly sides: boolean } | null>(null);

  /** A drop the server refused for want of room: the outline stays where it was let go. */
  readonly refused = input<RefusedSpace | null>(null);

  /** How a drag moves, for what the page judges of a big creature's space. */
  readonly dragRules = input<DragRules>({ walks: false, grapples: [] });

  /** A creature offered as a target was tapped (`pick`). */
  readonly pickTap = output<string>();
  /** A square was chosen (a click, or an arrow key) in `pickSquares` mode. */
  readonly choose = output<Square>();
  /** Enter on the chosen square in `pickSquares` mode. */
  readonly confirm = output<void>();
  /** The master tapped a door (`doorPicks`). */
  readonly doorPick = output<DoorSquare>();
  /** A token was dropped on a square (a drag, or Enter after the arrows). */
  readonly tokenDrop = output<TokenDrop>();
  /** What the page judges of the space of the big creature held, `null` once it is let go. */
  readonly held = output<SpaceHeld | null>();
  /** A touch or a key on the map: what was said of the last drop is over. */
  readonly touched = output<void>();
  /** The places of the fog map whose tile has arrived. */
  readonly fogSettled = output<ReadonlySet<string>>();
  /** Whether the first load of the fog map is still going (a tile that arrives later is not a load). */
  readonly fogLoadingChange = output<boolean>();

  readonly shownView = computed(() =>
    this.windowed() ? fightWindow(this.fog(), this.combatants(), this.isMaster()) : this.view(),
  );
  /** The squares the frame shows, and where the grid's drawing lies in a window. */
  protected readonly win = computed(() => frameOf(this.shownView(), this.columns(), this.rows()));
  protected readonly board = computed(() => boardOf(this.shownView(), this.columns(), this.rows()));

  private readonly surface = viewChild<ElementRef<HTMLElement>>('surface');

  /** The token under the pointer while it is dragged, and where. */
  protected readonly drag = signal<TokenDrop | null>(null);
  /** The token the keyboard moves (the master picks one with a click). */
  private readonly picked = signal<string | null>(null);
  /** The square the arrow keys moved to, outside `pickSquares` mode. */
  protected readonly cursor = signal<Square | null>(null);
  private dragging: { id: string; moved: boolean; pointer: number; grab: Square } | null = null;

  protected readonly shown = computed(() =>
    this.combatants().filter((c) => c.placed && (this.isMaster() || !c.hidden)),
  );
  /** The squares each token covers, for the "Vez" word: it goes where it covers none. */
  private readonly occupied = computed(() => new Set(this.shown().flatMap((c) => this.cells(c))));
  protected readonly space = new SpaceHold({
    master: () => this.isMaster(),
    combatants: () => this.combatants(),
    grid: () => ({ columns: this.columns(), rows: this.rows() }),
    frame: () => this.win(),
    windowFog: () => (this.shownView() ? this.fog() : null),
    layers: () => this.layers(),
    drag: () => this.drag(),
    cursor: () => this.cursor(),
    keyboardId: () => (this.pickSquares() ? null : this.keyboardId()),
    refused: () => this.refused(),
    rules: () => this.dragRules(),
    chosen: () => this.chosen()?.space ?? null,
  });
  protected readonly layer = new PickLayer(
    () => this.pick(),
    () => this.pickNote(),
    () => this.shown(),
    () => ({ columns: this.columns(), rows: this.rows(), view: this.win() }),
    watchUnit(
      () => this.surface()?.nativeElement,
      () => this.win().cols,
    ),
    (c) => this.box(c),
  );
  protected readonly aspect = computed(() => {
    const v = this.shownView();
    return v ? `${v.cols} / ${v.rows}` : `${this.image().width} / ${this.image().height}`;
  });
  protected readonly widthPx = computed(() => {
    const cell = this.cellPx();
    return cell ? cell * this.win().cols : null;
  });
  protected readonly gridPath = computed(() => gridPath(this.win()));
  /** The squares the reach tints (the server's list). */
  protected readonly reachCells = computed<readonly Square[]>(() => this.reach()?.squares ?? []);
  /** The circle of the movement left, in squares (a square straight is 50 tenths of a foot). */
  protected readonly ringRadius = computed(() => {
    const reach = this.reach();
    return reach ? reach.leftDft / DFT_PER_SQUARE : 0;
  });
  /** The square of each reactor, outlined: the server does not say how far its reach goes, so none is drawn. */
  protected readonly reactorBoxes = computed(() =>
    this.offers().map((o) => ({ col: o.reactor.col, row: o.reactor.row, left: o.left })),
  );

  /** The frame on the chosen square (a tap, or the arrow keys' cursor). */
  protected readonly frame = computed<Chosen | null>(() => {
    const chosen = this.chosen();
    if (chosen) {
      return chosen;
    }
    // A big creature has the outline of its space in place of the frame.
    const cursor = this.space.held() ? null : this.cursor();
    return cursor ? { square: cursor, refused: false } : null;
  });
  protected readonly framedToken = computed(() =>
    this.tokenOf(
      this.pickSquares() ? (this.ownMoveId() ?? '') : (this.picked() ?? this.ownMoveId() ?? ''),
    ),
  );

  /** The dashed line from the token to the chosen square (E6-10). */
  protected readonly path = computed(() => {
    const frame = this.frame();
    const token = this.pickSquares() ? this.originToken() : this.framedToken();
    if (!frame || !token) {
      return null;
    }
    const sides = this.squarePicker()?.sides;
    return areaLine(token, frame.square, this.columns(), this.rows(), sides, this.win().row);
  });

  /** A forced drag in progress: the square the token left, and the line from it to where it is now. */
  protected readonly forcedTrace = computed(() => {
    const drag = this.drag();
    const token =
      drag && this.forcedDrag()
        ? this.combatants().find((c) => c.id === drag.id && c.placed)
        : undefined;
    if (!drag || !token || (drag.col === token.col && drag.row === token.row)) {
      return null;
    }
    const from = squareCenter({ col: token.col, row: token.row }, this.columns(), this.rows());
    const to = squareCenter(drag, this.columns(), this.rows());
    return {
      origin: { col: token.col, row: token.row },
      x1: from.x,
      y1: from.y,
      x2: to.x,
      y2: to.y,
    };
  });

  protected readonly listed = computed(() =>
    this.shown().map((c) => ({
      id: c.id,
      text: [
        `${c.label}, coluna ${c.col + 1}, linha ${c.row + 1}`,
        ...conditionTags(c),
        ...(c.squeezed ? ['Espremido'] : []),
      ].join(', '),
    })),
  );

  protected readonly canMove = computed(
    () => this.masterMoves() || this.ownMoveId() !== null || this.pickSquares(),
  );

  constructor() {
    effect(() => this.held.emit(this.space.held()));
  }

  /** Whether the cost pill of the chosen square goes above it: below by default, but never over a door (it would hide the mark), and above at the bottom edge. */
  protected costAbove(at: Square): boolean {
    const door = (row: number) =>
      (this.layers()?.doors ?? []).some((d) => d.col === at.col && d.row === row);
    const { row, rows } = this.win();
    const belowFree = at.row + 2 < row + rows && !door(at.row + 1);
    const aboveFree = at.row > row && !door(at.row - 1);
    return !belowFree && (aboveFree || at.row + 2 >= row + rows);
  }

  protected initial(c: Combatant): string {
    return combatantInitial(c.label);
  }

  /** An NPC is the rounded square; a player's creature is round with a dashed outline (docs/design/README.md). */
  protected npc(c: Combatant): boolean {
    return !isPlayer(c) && !isCreature(c);
  }

  protected creature(c: Combatant): boolean {
    return isCreature(c);
  }

  /** A tap on a creature's button while choosing a target: the square under the pointer decides (see `tappedCreature`). */
  protected tapPick(event: MouseEvent, id: string): void {
    const boxes = this.shown().flatMap((c) => hitBoxes(c, this.box(c)));
    this.layer.tapped(event, id, boxes, (hit) => this.pickTap.emit(hit));
  }

  /** How many squares a side of the token is drawn on: its space, one size smaller while it squeezes. */
  protected span(c: Combatant): number {
    return drawnSide(c, this.drag()?.id === c.id, this.columns(), this.rows());
  }

  /** Where the token is drawn: its top left (between squares for a squeezed one) and its side. */
  private box(c: Combatant) {
    const drag = this.drag();
    return tokenBox(c, drag?.id === c.id ? drag : null, this.columns(), this.rows());
  }

  /** The big token under the pointer: its ghost stands for it. */
  protected inHand(c: Combatant): boolean {
    return this.drag()?.id === c.id && this.space.held()?.id === c.id;
  }

  private cells(c: Combatant): string[] {
    const drag = this.drag();
    return standingSquares(c, drag?.id === c.id ? drag : null, this.columns(), this.rows()).map(
      (s) => `${s.col},${s.row}`,
    );
  }

  /** The centre of the drawing, in percent of the map. */
  protected centerX(c: Combatant): number {
    return centreOf(this.box(c), this.columns(), this.rows()).x;
  }

  protected centerY(c: Combatant): number {
    return centreOf(this.box(c), this.columns(), this.rows()).y;
  }

  /**
   * Where the "Vez" word of the token on turn goes, so it is read as its own token's: the pill is wider than a square, so a side
   * counts as free only when the squares along it, one more at each end, hold no other token (a token diagonally by is "beside"
   * it). Above first, then below, then right, then left; when every side is taken, the side with the fewest neighbours (above on a
   * tie), and the garnet ring carries the turn.
   */
  protected turnSide(c: Combatant): 'above' | 'below' | 'right' | 'left' {
    const box = this.box(c);
    const at = { col: Math.floor(box.col), row: Math.floor(box.row) };
    const own = new Set(this.cells(c));
    const taken = new Set([...this.occupied()].filter((cell) => !own.has(cell)));
    const map = this.win();
    return pillSide(at, box.span, taken, map.cols, map.rows, map);
  }

  protected left(s: Square): number {
    return squareCenter(s, this.columns(), this.rows()).x;
  }

  protected top(s: Square): number {
    return squareCenter(s, this.columns(), this.rows()).y;
  }

  protected movable(c: Combatant): boolean {
    return this.masterMoves() || c.id === this.ownMoveId();
  }

  private tokenOf(id: string): Square | null {
    const c = this.shown().find((x) => x.id === id);
    return c ? { col: c.col, row: c.row } : null;
  }

  /** The square the reach starts from (the mover's own token). */
  private originToken(): Square | null {
    return this.reach()?.origin ?? this.tokenOf(this.ownMoveId() ?? '');
  }

  // ---- pointer ----

  private squareUnder(event: PointerEvent | MouseEvent): Square {
    return squareIn(this.win(), this.surface()!.nativeElement, event);
  }

  protected onPointerDown(event: PointerEvent): void {
    const id = (event.target as HTMLElement).closest<HTMLElement>('[data-id]')?.dataset['id'];
    const token = id ? this.shown().find((c) => c.id === id) : undefined;
    if (!token || !this.movable(token) || event.button > 0) {
      return;
    }
    this.picked.set(token.id);
    const grab = this.space.grabbed(token, this.squareUnder(event));
    this.dragging = { id: token.id, moved: false, pointer: event.pointerId, grab };
    this.surface()?.nativeElement.setPointerCapture?.(event.pointerId);
  }

  protected onPointerMove(event: PointerEvent): void {
    const d = this.dragging;
    if (!d || d.pointer !== event.pointerId) {
      return;
    }
    d.moved = true;
    this.drag.set({ id: d.id, ...this.space.corner(d.id, this.squareUnder(event), d.grab) });
  }

  protected onPointerUp(event: PointerEvent): void {
    const d = this.dragging;
    this.dragging = null;
    if (!d || d.pointer !== event.pointerId) {
      return;
    }
    const drop = this.drag();
    this.drag.set(null);
    if (event.type === 'pointerup' && d.moved && drop && !this.space.inPlace(drop)) {
      this.tokenDrop.emit(drop);
    }
  }

  /** A touch on the map ends what was said of the last drop and the arrows' cursor, whatever it starts. */
  protected onPress(event: PointerEvent): void {
    this.touched.emit();
    this.cursor.set(null);
    this.onPointerDown(event);
  }

  protected onClick(event: MouseEvent): void {
    // The mover's own token is its square; another creature's is a choice only for a square picker.
    const token = (event.target as HTMLElement).closest<HTMLElement>('[data-id]')?.dataset['id'];
    const taken = !this.squarePicker() && !!token && token !== this.ownMoveId();
    if (!this.pickSquares() || taken) {
      return;
    }
    this.choose.emit(this.squareUnder(event));
  }

  // ---- keyboard ----

  protected onKeydown(event: KeyboardEvent): void {
    // A door's own button (the master's sheet) keeps Enter and the arrows for itself.
    if ((event.target as HTMLElement).closest('[data-door]') || !this.canMove()) {
      return;
    }
    this.touched.emit();
    if (event.key === 'Enter') {
      event.preventDefault();
      this.onEnter();
    } else if (event.key === 'Escape') {
      this.cursor.set(null);
      // A one-square token's drag goes on; only a big one, whose space the key gives up, stops.
      if (this.dragging && this.space.big(this.dragging.id)) {
        this.drag.set(null);
        this.dragging = null;
      }
    } else if (event.key.startsWith('Arrow')) {
      event.preventDefault();
      this.onArrow(event.key);
    }
  }

  /** Enter: confirms the chosen square (`pickSquares`), or drops the token the keyboard moves where the cursor is. */
  private onEnter(): void {
    if (this.pickSquares()) {
      this.confirm.emit();
      return;
    }
    const cursor = this.cursor();
    // A big creature outlined from whoever is on turn drops with no click before.
    const id = this.space.held()?.id ?? this.picked() ?? this.ownMoveId();
    if (cursor && id) {
      if (!this.space.inPlace({ id, ...cursor })) {
        this.tokenDrop.emit({ id, ...cursor });
      }
      this.cursor.set(null);
    }
  }

  /** An arrow: the choice (`pickSquares`) or the cursor goes one square, from where it is, else from the token the keyboard moves. */
  private onArrow(key: string): void {
    const base = this.pickSquares()
      ? (this.chosen()?.square ?? this.reach()?.origin ?? null)
      : (this.cursor() ?? this.tokenOf(this.keyboardId()));
    if (!base) {
      return;
    }
    // The space of a big creature stops at the edge.
    const mover = this.shown().find((c) => c.id === this.keyboardId());
    const side = mover ? spaceSide(mover) : 1;
    const { col, row, cols, rows } = this.win();
    const within = { col: base.col - col, row: base.row - row };
    const step = clampCorner(stepSquare(within, key, cols, rows), side, cols, rows);
    const next = { col: step.col + col, row: step.row + row };
    if (this.pickSquares()) {
      this.choose.emit(next);
    } else {
      this.cursor.set(next);
    }
  }

  /** The creature the arrow keys move. */
  private keyboardId(): string {
    return this.picked() ?? this.ownMoveId() ?? this.currentId();
  }

  protected onBlur(): void {
    this.cursor.set(null);
  }
}
