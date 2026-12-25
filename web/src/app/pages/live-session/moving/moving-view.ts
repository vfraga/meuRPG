import {
  ChangeDetectionStrategy,
  Component,
  ElementRef,
  afterNextRender,
  computed,
  effect,
  input,
  output,
  untracked,
  viewChild,
} from '@angular/core';
import { MatButtonModule } from '@angular/material/button';
import { MatIconModule } from '@angular/material/icon';

import type { FogView } from '../../../core/maps/fog-view';
import type { MapState } from '../../../core/maps/map-state';
import { type Direction, squareAt } from '../../../core/maps/token-move';
import type { TokenMover } from '../../../core/maps/token-mover';
import type { TrapActivity } from '../../../../gen/meurpg/play/v1/traps_pb';
import { isPinKind } from '../../../core/traps/trap-text';
import { FogMap } from '../../../shared/fog-map/fog-map';
import { LivePill } from '../../../shared/live-pill/live-pill';
import { MoveOverlay } from '../../../shared/map-move/move-overlay';
import { MapPins } from '../../../shared/map-pins/map-pins';
import { MapPinsLegend } from '../../../shared/map-pins/map-pins-legend';
import { MapLegend } from '../../../shared/map-view/map-legend/map-legend';
import { MapView } from '../../../shared/map-view/map-view';
import { MoveAdjust } from '../../../shared/move-adjust/move-adjust';
import { TrapActivityList } from '../traps/trap-activity/trap-activity';
import { MoveSaid } from './move-said';

const ARROWS: Record<'ArrowLeft' | 'ArrowUp' | 'ArrowDown' | 'ArrowRight', Direction> = {
  ArrowLeft: 'w',
  ArrowUp: 'n',
  ArrowDown: 's',
  ArrowRight: 'e',
};

/**
 * "Mover Brisa" on a phone (MR-012): the whole screen inside the session's page, with the map and the move's dock. The page draws
 * it in the place of the board, which stays mounted and hidden; `Moving` says when it opens and closes. The choice, the call and
 * the words are `TokenMover`'s, the same as the card's panel on a computer. The server decides every move.
 */
@Component({
  selector: 'app-moving-view',
  changeDetection: ChangeDetectionStrategy.OnPush,
  imports: [
    FogMap,
    LivePill,
    MapLegend,
    MapPins,
    MapPinsLegend,
    MapView,
    MatButtonModule,
    MatIconModule,
    MoveAdjust,
    MoveOverlay,
    MoveSaid,
    TrapActivityList,
  ],
  templateUrl: './moving-view.html',
  styleUrl: './moving-view.scss',
})
export class MovingView {
  readonly mover = input.required<TokenMover>();
  readonly mapState = input.required<MapState>();
  readonly fog = input<FogView | null>(null);
  /** The player's character, in "Mover Brisa". */
  readonly name = input.required<string>();
  readonly sessionNumber = input.required<number>();
  readonly reconnecting = input(false);
  /** Where the map opens: the player's token when the view opened. */
  readonly openAt = input<{ readonly xBp: number; readonly yBp: number } | null>(null);
  readonly activity = input<readonly TrapActivity[]>([]);
  readonly back = output<void>();

  private readonly title = viewChild<ElementRef<HTMLElement>>('title');
  private readonly fogMap = viewChild(FogMap);
  private readonly plainMap = viewChild(MapView);

  protected readonly map = computed(() => this.mapState().map());
  /** There is a map to look at: with the fog on, only once the player's view of it arrived. */
  protected readonly inSight = computed(
    () => !this.map()?.fogEnabled || (this.fog()?.vision() ?? null) !== null,
  );
  protected readonly image = computed(() => {
    const image = this.map()?.image;
    return image ? { url: image.url, width: image.width, height: image.height } : null;
  });
  protected readonly markerPoints = computed(() =>
    this.mapState()
      .points()
      .filter((p) => !isPinKind(p.kind)),
  );
  protected readonly ownToken = computed(
    () =>
      this.mapState()
        .tokens()
        .find((t) => t.mine && !t.creatureId) ?? null,
  );
  protected readonly viewer = computed(() => ({ name: this.name(), own: true }));
  protected readonly noRings = [];
  protected readonly canGo = computed(
    () => this.inSight() && this.mover().target() !== null && !this.mover().busy(),
  );
  protected readonly goLabel = computed(() =>
    this.mover().busy() ? `Movendo ${this.name()}…` : `Mover ${this.name()}`,
  );

  /**
   * The chosen square, or else the token's. Squares read again as they were are no change, so they do not take the player's
   * pan away; a token that gets to the chosen square is one.
   */
  private readonly aim = computed(
    () => {
      const token = this.ownToken();
      const target = this.mover().target();
      const at = target ?? (token ? { xBp: token.xBp, yBp: token.yBp } : null);
      const grid = this.mover().grid();
      const key = [this.squareKey(target), this.squareKey(token), grid.columns, grid.rows].join();
      return at && { at, grid, key };
    },
    { equal: (a, b) => a?.key === b?.key },
  );

  /** With no grid there are no squares, and the point itself tells them apart. */
  private squareKey(at: { xBp: number; yBp: number } | null): string {
    if (!at) {
      return '';
    }
    if (!this.mover().hasGrid()) {
      return `${at.xBp}:${at.yBp}`;
    }
    const { col, row } = squareAt(at, this.mover().grid());
    return `${col}:${row}`;
  }

  focusTitle(): void {
    this.title()?.nativeElement.focus({ preventScroll: true });
  }

  constructor() {
    afterNextRender(() => this.focusTitle());
    // The map slides only when the chosen square, or the token, is outside the window.
    effect(() => {
      const aim = this.aim();
      if (aim) {
        untracked(() => (this.fogMap() ?? this.plainMap())?.keepInView(aim.at, aim.grid));
      }
    });
  }

  protected tap(point: { xBp: number; yBp: number }): void {
    if (!this.mover().busy()) {
      this.mover().tap(point);
    }
  }

  protected nudge(key: keyof typeof ARROWS): void {
    this.mover().step(ARROWS[key]);
  }

  protected go(): void {
    if (this.canGo()) {
      void this.mover().move();
    }
  }
}
