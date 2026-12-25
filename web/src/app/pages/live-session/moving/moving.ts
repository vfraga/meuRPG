import {
  ElementRef,
  Injector,
  type Signal,
  afterNextRender,
  effect,
  signal,
  untracked,
} from '@angular/core';

import type { MapState } from '../../../core/maps/map-state';
import type { TokenMover } from '../../../core/maps/token-mover';
import { focusWithRing } from '../../../core/creatures/focus-ring';

/** What the view reads from the session page; each one is a signal of the page. */
export interface MovingInputs {
  /** Under 768 px: only a phone has the view. */
  readonly phone: Signal<boolean>;
  /** The session is live. */
  readonly live: Signal<boolean>;
  /** The session as last read: a new object on every read. */
  readonly session: Signal<object | null>;
  /** A fight is in the place of the board. */
  readonly combatOnScreen: Signal<boolean>;
  readonly currentMapId: Signal<string | null>;
  readonly shownImage: Signal<{ readonly id: string } | null>;
  readonly mapState: MapState;
  readonly mover: TokenMover;
}

/**
 * "Mover <nome>" on a phone: the view of the session page that takes the board's place (MR-012). It holds whether the view is
 * open, where its map opens, the image the master showed since then, and every way the view closes for good.
 */
export class Moving {
  readonly open = signal(false);
  /** The player's token when the view opened: the map opens there, once. */
  readonly spot = signal<{ readonly xBp: number; readonly yBp: number } | null>(null);
  private mapId: string | null = null;
  /** The image already on show, or already seen: it has no row. */
  private readonly seen = signal('');

  constructor(
    private readonly inputs: MovingInputs,
    private readonly host: ElementRef<HTMLElement>,
    private readonly injector: Injector,
  ) {
    // What the card says of a move that ended after the view closed is old news on another map or after a new read of the
    // session. Before the closing below: a move on its way when the view closes is still said.
    effect(() => {
      inputs.currentMapId();
      inputs.session();
      untracked(() => inputs.mover.late.set(false));
    });
    effect(() => {
      if (inputs.shownImage() === null) {
        this.seen.set('');
      }
    });
    effect(() => {
      if (!this.open()) {
        return;
      }
      const narrow = inputs.phone();
      const over = this.over();
      if (!narrow || over) {
        untracked(() => this.leave(!narrow && !over));
      }
    });
  }

  /** The image shown since the view opened and not seen yet. */
  imageNews(): boolean {
    const image = this.inputs.shownImage();
    return this.open() && image !== null && image.id !== this.seen();
  }

  /** The image was opened: its row goes. */
  imageSeen(): void {
    this.seen.set(this.inputs.shownImage()?.id ?? '');
  }

  /** "Mover <nome>" was pressed on a phone; the player's token is already chosen. */
  start(): void {
    const anchor = this.inputs.mover.anchor();
    if (!anchor) {
      return;
    }
    this.mapId = this.inputs.currentMapId();
    this.spot.set({ xBp: anchor.xBp, yBp: anchor.yBp });
    this.imageSeen();
    this.open.set(true);
  }

  /** "Voltar à sessão". */
  back(): void {
    this.leave(false);
  }

  /** The session, the fight, the map, the token or the master's switch took the view's reason away. */
  private over(): boolean {
    const { live, combatOnScreen, currentMapId, mapState, mover } = this.inputs;
    if (!live() || combatOnScreen() || currentMapId() !== this.mapId) {
      return true;
    }
    // The view has a map only when it is ready: any other state has nothing to draw.
    return (
      mapState.status() !== 'ready' || mapState.map()?.playersMoveTokens !== true || !mover.anchor()
    );
  }

  /** `keep`: the choice stays for the card's panel (the screen grew past a phone). */
  private leave(keep: boolean): void {
    const { mover } = this.inputs;
    // A move on its way is still the player's own: the card says how it ended, unless the choice is kept and its panel says it.
    if (mover.busy() && !keep) {
      mover.late.set(true);
    }
    if (!keep) {
      mover.clear();
      if (!mover.busy()) {
        mover.drop();
      }
    }
    this.open.set(false);
    afterNextRender(
      () => focusBackFromMoving(this.host.nativeElement.querySelector('.player-board')),
      {
        injector: this.injector,
      },
    );
  }
}

/**
 * Focus after the view closes: "Mover <nome>"; with no button, the card's heading (the scene's "Mapa" tab has none: the line that
 * says who moves, or, with the token gone, the map's section). With all of them in a hidden tab (a scene opened meanwhile), the
 * first thing of the board that shows: its selected tab or a heading; else the session's title. Something else that holds the
 * focus by then, such as a sheet that opened by itself, keeps it.
 */
export function focusBackFromMoving(board: HTMLElement | null): void {
  if (!board) {
    return;
  }
  const page = board.ownerDocument;
  const active = page.activeElement;
  if (
    (active !== null && active !== page.body && active.isConnected) ||
    page.querySelector('mat-dialog-container, mat-bottom-sheet-container') !== null
  ) {
    return;
  }
  const shows = (el: Element) => el.closest('[hidden]') === null;
  const first = (root: ParentNode, selector: string) =>
    Array.from(root.querySelectorAll<HTMLElement>(selector)).find(shows);
  const target =
    [
      'app-player-move .pm__go',
      '#session-map-heading',
      'app-player-move .pm__line',
      'section.map, section.map-row',
      '[role="tab"][aria-selected="true"]',
      'h2, h3',
    ].reduce<HTMLElement | undefined>(
      (found, selector) => found ?? first(board, selector),
      undefined,
    ) ?? first(page, 'app-session-header h1');
  if (target && !target.matches('button, a[href], [tabindex]')) {
    target.tabIndex = -1;
  }
  focusWithRing(target);
}
