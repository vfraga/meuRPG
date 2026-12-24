import { DOCUMENT } from '@angular/common';
import {
  DestroyRef,
  Injector,
  afterNextRender,
  effect,
  inject,
  signal,
  untracked,
} from '@angular/core';

import { AuthService } from '../../core/auth/auth.service';

/** The two sentences of "Sair sem salvar?": what is lost and what happens to it. */
export interface LeaveWords {
  readonly lost: string;
  readonly detail: string;
}

/** The words of a form that holds something typed: "O que você escreveu <where> ainda não foi salvo.". */
export function typedIn(where: string): LeaveWords {
  return {
    lost: `O que você escreveu ${where} ainda não foi salvo.`,
    detail: 'Se sair agora, ele se perde.',
  };
}

export interface LeaveOptions {
  /** The browser's own question too, on a reload or a closed tab, while something is unsaved. */
  readonly browser?: boolean;
  /** Something else the browser must ask about, with no dialog of its own here (the map editor's strokes). */
  readonly alsoUnsaved?: () => boolean;
}

/**
 * The one way a page asks before it loses what was typed, on a leave by a link, a button, the browser's back or "Sair".
 * The page's route guard calls `confirm()` and `app-leave-question` draws the question; with `browser`, a `beforeunload`
 * listener is there only while something is unsaved. Once the session ended nothing asks: what was typed cannot be saved
 * any more. Build it in the page's field initializers (it injects).
 */
export class LeaveQuestion {
  /** The question on screen, `null` while there is none. */
  readonly question = signal<LeaveWords | null>(null);

  private readonly injector = inject(Injector);
  private readonly document = inject(DOCUMENT);
  private pending: Promise<boolean> | null = null;
  private resolve: ((leave: boolean) => void) | null = null;
  private trigger: HTMLElement | null = null;

  constructor(
    private readonly words: () => LeaveWords | null,
    options: LeaveOptions = {},
  ) {
    inject(DestroyRef).onDestroy(() => this.resolve?.(true));
    // What the question was about got saved while it waited: there is nothing to answer, and the person goes.
    effect(() => {
      if (this.question() !== null && this.words() === null) {
        untracked(() => this.answer(true));
      }
    });
    if (!options.browser) {
      return;
    }
    const unsaved = () => this.words() !== null || (options.alsoUnsaved?.() ?? false);
    effect((onCleanup) => {
      const view = this.document.defaultView;
      if (!view || !unsaved()) {
        return;
      }
      const ask = (event: BeforeUnloadEvent) => {
        if (!this.signedOut() && unsaved()) {
          event.preventDefault();
        }
      };
      view.addEventListener('beforeunload', ask);
      onCleanup(() => view.removeEventListener('beforeunload', ask));
    });
  }

  /** Whether the session ended: read only when there is something to lose, so a page with nothing typed asks nobody. */
  signedOut(): boolean {
    return this.injector.get(AuthService).state().status === 'signed-out';
  }

  /**
   * For the route guard: `true` when there is nothing to lose, else the answer to the question. `returnTo` is where the focus
   * goes on "Continuar editando", for a page that asked something else first; by default it is where the focus is now.
   */
  confirm(returnTo?: Element | null): boolean | Promise<boolean> {
    const words = this.words();
    if (!words || this.signedOut()) {
      this.answer(true); // an open question has nothing left to ask about
      return true;
    }
    // A second navigation while the question is open (the back button twice) waits for the same answer.
    if (this.pending) {
      return this.pending;
    }
    const active = returnTo ?? this.document.activeElement;
    this.trigger = active instanceof HTMLElement ? active : null;
    this.question.set(words);
    this.pending = new Promise<boolean>((resolve) => {
      this.resolve = resolve;
    });
    return this.pending;
  }

  /** The person answered: `false` keeps editing, with the focus back where it was. */
  answer(leave: boolean): void {
    const resolve = this.resolve;
    if (!resolve) {
      return;
    }
    const trigger = this.trigger;
    this.resolve = null;
    this.pending = null;
    this.trigger = null;
    this.question.set(null);
    resolve(leave);
    if (!leave) {
      // After the dialog is gone: while it is modal, the page behind it takes no focus.
      afterNextRender(() => trigger?.focus(), { injector: this.injector });
    }
  }
}
