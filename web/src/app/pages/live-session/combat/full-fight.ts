import { DOCUMENT } from '@angular/common';
import {
  type Signal,
  type WritableSignal,
  DestroyRef,
  ElementRef,
  Injector,
  afterNextRender,
  computed,
  effect,
  inject,
  signal,
  untracked,
} from '@angular/core';

import { fullscreenOfHost } from '../../../core/ui/fullscreen';

/** What is not set aside behind a fight that covers the window: what opens or speaks over it. */
const OVER = '.cdk-overlay-container, .cdk-live-announcer-element, app-roll-overlay';

/**
 * The master's "Ver mapa": the combat view's host in full screen, without the app's bar and the session's header. With no browser
 * full screen (an iPhone) the host covers the window (`cover`) and the rest of the page is inert and still. The order is folded while
 * full; leaving, however it ends, puts fold and scroll back. Under 1024 px focus follows the button. Make it in an injection context.
 */
export class FullFight {
  private readonly doc = inject(DOCUMENT);
  private readonly host = inject<ElementRef<HTMLElement>>(ElementRef).nativeElement;
  private readonly browser = fullscreenOfHost();
  /** The host covers the window by itself. */
  readonly cover = signal(false);
  readonly full = computed(() => (this.browser.available ? this.browser.active() : this.cover()));
  private scroll = 0;
  private before: { folded: boolean; uncover?: () => void } | null = null;

  constructor(
    private readonly allowed: Signal<boolean>,
    orderFolded: () => WritableSignal<boolean>,
  ) {
    const injector = inject(Injector);
    const focus = (selector: string) =>
      this.host.querySelector<HTMLElement>(selector)?.focus({ preventScroll: true });
    effect(() => {
      const full = this.full();
      const stays = allowed();
      untracked(() => {
        if (full && !stays) {
          this.toggle();
        } else if (full && !this.before) {
          const uncover = this.browser.available ? undefined : this.setAside();
          this.before = { folded: orderFolded()(), uncover };
          orderFolded().set(true);
          afterNextRender(() => focus('.phone__head button'), { injector });
        } else if (!full && this.before) {
          this.before.uncover?.();
          orderFolded().set(this.before.folded);
          this.before = null;
          const back = () => {
            focus('.phone .card__open, .phone .card__full');
            window.scrollTo(0, this.scroll);
          };
          // The page has its height again only once it is drawn.
          afterNextRender(back, { injector });
        }
      });
    });
    inject(DestroyRef).onDestroy(() => this.before?.uncover?.());
  }

  toggle(): void {
    if (!this.full()) {
      if (!this.allowed()) {
        return;
      }
      // Read before the browser takes the host out of the page's flow.
      this.scroll = window.scrollY;
    }
    if (this.browser.available) {
      this.browser.toggle();
    } else {
      this.cover.update((on) => !on);
    }
  }

  /** Sets the page behind aside, what it adds later too, and holds its scroll; returns what puts it all back. */
  private setAside(): () => void {
    const root = this.doc.documentElement;
    const parents: Element[] = [];
    for (let p = this.host.parentElement; p && p !== root; p = p.parentElement) {
      parents.push(p);
    }
    const set: Element[] = [];
    const aside = () => {
      for (const other of parents.flatMap((p) => Array.from(p.children))) {
        if (!other.contains(this.host) && !other.matches(OVER) && !other.hasAttribute('inert')) {
          other.setAttribute('inert', '');
          set.push(other);
        }
      }
    };
    const added = new MutationObserver(aside);
    parents.forEach((p) => added.observe(p, { childList: true }));
    aside();
    const overflow = root.style.overflow;
    root.style.overflow = 'hidden';
    return () => {
      added.disconnect();
      set.forEach((el) => el.removeAttribute('inert'));
      root.style.overflow = overflow;
    };
  }
}
