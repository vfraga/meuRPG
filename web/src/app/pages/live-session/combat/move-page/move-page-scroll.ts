import { type ElementRef, type Signal, afterRenderEffect, effect, untracked } from '@angular/core';

import type { Square } from '../../../../core/combat/combat-grid';
import { mediaQuery } from '../../../../shared/map-view/media-query';
import { type ScrollBox, centreScroll, keepInViewScroll, pageScrollBy } from './move-page-view';

/** Scrolls the map of the "Mover" page inside its frame; nothing in the wide layout, where the map fits. */
export class MapScroll {
  constructor(
    private readonly scroller: Signal<ElementRef<HTMLElement> | undefined>,
    private readonly cell: Signal<number>,
    private readonly wide: Signal<boolean>,
    /** The side of the mover's space, in squares: a square stands for the whole space it is the top left of. */
    private readonly side: Signal<number>,
  ) {}

  /** Scrolls the map so the mover's space there is in the middle of the visible part. */
  centreOn(sq: Square): void {
    this.to((box) => centreScroll(sq, this.cell(), box, this.side()));
  }

  /**
   * Keeps the chosen space in sight: inside the map's frame as soon as it is chosen, then in the page once the cost card that
   * comes with it is drawn. Call it in the page's constructor (it needs an injection context).
   */
  follow(chosen: Signal<Square | null>, dock: Signal<ElementRef<HTMLElement> | undefined>): void {
    const still = mediaQuery('(prefers-reduced-motion: reduce)');
    effect(() => {
      const to = chosen();
      if (to) {
        untracked(() => this.to((box) => keepInViewScroll(to, this.cell(), box, this.side())));
      }
    });
    afterRenderEffect(() => {
      const to = chosen();
      if (to) {
        untracked(() => this.revealOnPage(to, dock()?.nativeElement, still()));
      }
    });
  }

  /**
   * Scrolls the page so the space is not under the app bar or the dock pinned to the foot of the screen (the cost card and the
   * buttons); nothing when it shows already, and with no motion when `still`.
   */
  private revealOnPage(sq: Square, dock: HTMLElement | undefined, still: boolean): void {
    const el = this.scroller()?.nativeElement;
    if (!el || !dock || this.wide()) {
      return;
    }
    const top = el.getBoundingClientRect().top + sq.row * this.cell() - el.scrollTop;
    const bar = getComputedStyle(document.documentElement).getPropertyValue('--mr-app-bar-height');
    const by = pageScrollBy(
      { top, bottom: top + this.side() * this.cell() },
      { top: Number.parseFloat(bar) || 0, bottom: dock.getBoundingClientRect().top },
    );
    if (by !== 0) {
      window.scrollBy({ top: by, behavior: still ? 'instant' : 'smooth' });
    }
  }

  /** Scrolls to where `target` says, given the part of the map the scroller shows. */
  private to(target: (box: ScrollBox) => { left: number; top: number }): void {
    const el = this.scroller()?.nativeElement;
    if (!el || this.wide()) {
      return;
    }
    const at = target({
      left: el.scrollLeft,
      top: el.scrollTop,
      width: el.clientWidth,
      height: el.clientHeight,
    });
    el.scrollLeft = at.left;
    el.scrollTop = at.top;
  }
}
