import {
  Component,
  DestroyRef,
  ElementRef,
  Injector,
  afterNextRender,
  inject,
  computed,
  effect,
  input,
  output,
  signal,
  untracked,
  viewChild,
} from '@angular/core';
import { MatButtonModule } from '@angular/material/button';
import { MatIconModule } from '@angular/material/icon';

import type { Combatant } from '../../../../../gen/meurpg/play/v1/combat_pb';
import { attacksLeftWords } from '../../../../core/combat/combat-options';

/**
 * "Encerrar a minha parte" of a joint turn (E8-01, states 5 and 6): the
 * member's own button, an outline 48px and full width, never filled (the turn
 * does not end with it: the group's does, when the last part ends). A part
 * that ended cannot be reopened, so the button asks in place first,
 * "Encerrar a sua parte?", with what is still to make and still left, and
 * "Voltar" takes the focus; "Encerrar a minha parte" under it ends it. It stands in the pinned
 * bar on a phone and in the turn card from the tablet up. As with `EndTurn`, a tap while the turn's options are being
 * read again (`settling`) is kept and asks once that read is over, so the question does not open on what was left before
 * the action just spent; a question already open confirms nothing meanwhile.
 */
@Component({
  selector: 'app-end-part',
  imports: [MatButtonModule, MatIconModule],
  template: `
    @if (asking()) {
      <div #question class="ask" role="alertdialog" aria-labelledby="part-title" aria-describedby="part-text">
        <h3 class="ask__title" id="part-title">{{ heading() }}</h3>
        <p class="ask__text" id="part-text">
          {{ toMake() }}
          @if (detail()) {
            {{ detail() }}
          } @else if (left()) {
            Ainda sobram {{ left() }}.
          }
          {{ warning() }}
        </p>
        <!-- "Voltar" outlined, the answer filled: not the same button twice. -->
        <div class="ask__buttons">
          <button #safe matButton="outlined" type="button" class="btn btn--back" (click)="back()">Voltar</button>
          <button
            matButton="filled"
            type="button"
            class="btn btn--go"
            [disabled]="busy() || settling()"
            disabledInteractive
            [attr.aria-busy]="settling() || null"
            (click)="confirm()"
          >
            {{ confirmLabel() }}
          </button>
        </div>
      </div>
    } @else {
      @if (note()) {
        <p class="note">{{ note() }}</p>
      }
      <button
        #open
        matButton="outlined"
        type="button"
        class="btn"
        [disabled]="busy() || queued()"
        disabledInteractive
        [attr.aria-busy]="queued() || null"
        (click)="press()"
      >
        <mat-icon aria-hidden="true">flag</mat-icon>{{ label() }}
      </button>
    }
  `,
  styles: `
    :host {
      display: block;
    }

    // The button that opens the question is the same as "Encerrar turno": an outline in the ink (the accent is the filled button's).
    .btn {
      --mat-button-outlined-label-text-color: var(--mr-ink);
      --mat-button-outlined-outline-color: var(--mr-control-line);
      height: auto;
      min-height: 48px;
      width: 100%;
      white-space: nowrap;
    }

    .btn--back {
      --mat-button-outlined-label-text-color: var(--mr-ink);
    }

    // Words with a long name ("Encerrar a parte do …") wrap inside the box instead of sticking out of it.
    .btn:not(.btn--back) {
      padding-block: 6px;
      white-space: normal;
      overflow-wrap: anywhere;
    }

    // The two answers follow the box's width, not the screen's: side by side (both as tall as the taller one, 240px each at most) when each
    // gets 200px, else stacked at full width.
    .ask__buttons {
      display: grid;
      grid-template-columns: repeat(auto-fit, minmax(min(100%, 200px), 1fr));
      gap: 10px;
      max-width: 490px;
    }

    .ask {
      display: flex;
      flex-direction: column;
      gap: 10px;
      // Scrolled into view below the sticky app bar.
      scroll-margin-top: 72px;
      scroll-margin-bottom: 12px;
    }

    .note {
      margin: 0 0 8px;
      font-size: var(--mr-font-14);
      line-height: 19px;
      color: var(--mr-ink-muted);
    }

    .ask__title {
      margin: 0;
      font-family: var(--mr-font-display);
      font-weight: 700;
      font-size: var(--mr-font-22);
      line-height: 27px;
    }

    .ask__text {
      margin: 0;
      font-size: var(--mr-font-15);
      line-height: 20px;
      color: var(--mr-ink-muted);
    }
  `,
})
export class EndPart {
  private readonly injector = inject(Injector);

  constructor() {
    // The question goes away with the card (the turn moved on): whoever froze their tabs for it lets them go.
    inject(DestroyRef).onDestroy(() => {
      if (this.asking()) {
        this.asked.emit(false);
      }
    });
    effect(() => {
      if (this.queued() && !this.settling()) {
        untracked(() => {
          this.queued.set(false);
          this.ask();
        });
      }
    });
  }

  /** The button's words, and the question's: "Encerrar a parte dos Lobos" asks "Encerrar a parte dos Lobos?" (E9-12). */
  readonly label = input('Encerrar a minha parte');
  readonly heading = input('Encerrar a sua parte?');
  readonly confirmLabel = input('Encerrar a minha parte');
  readonly warning = input('Não dá para reabrir a sua parte depois.');
  /**
   * What is still to make, said before what is left; `''` when there is none. The beams or strikes (`stillToMakeWords`); the
   * master's card, which gives no `own`, puts the attacks sentence here too.
   */
  readonly stillToMake = input('');
  /** The one who ends the part, to say its attacks still to make; `null` for a part that names none. */
  readonly own = input<
    | (Pick<Combatant, 'actionUsed' | 'bonusActionUsed'> & Partial<Pick<Combatant, 'conditions'>>)
    | null
  >(null);
  /** Extra Attack: the attacks left once the first spent the action, said when there is no beam or strike to say. */
  readonly attacksLeft = input(0);
  protected readonly toMake = computed(() => {
    const own = this.own();
    return this.stillToMake() || (own ? attacksLeftWords(own, this.attacksLeft()) : '');
  });
  /** What is still left, "Ação, Ação bônus, Reação e 9 m · 6 quadrados"; empty when nothing. */
  readonly left = input('');
  /** The whole sentence of what is left, when the caller has it better than a list ("Os 2 Lobos ainda têm ação e movimento."). */
  readonly detail = input('');
  /** The line above the button: "O turno passa quando você e a Brisa encerrarem." */
  readonly note = input('');
  /** A call is running: a tap asks nothing and ends nothing meanwhile. The master's card counts its options being read again here. */
  readonly busy = input(false);
  /** The turn's options are being read again after a change of the combat (`TurnOptionsState.settling`): `attacksLeft` and `stillToMake` may be old. */
  readonly settling = input(false);
  readonly endPart = output<void>();
  /** The question is open: the footer leaves its list out while it asks. */
  readonly asked = output<boolean>();

  protected readonly asking = signal(false);
  /** A tap that came while the options were settling: the question opens as soon as they are fresh. */
  protected readonly queued = signal(false);
  private readonly safe = viewChild('safe', { read: ElementRef<HTMLButtonElement> });
  private readonly question = viewChild('question', { read: ElementRef<HTMLElement> });
  private readonly open = viewChild('open', { read: ElementRef<HTMLButtonElement> });

  protected press(): void {
    // `disabledInteractive` keeps the button focusable, so a tap still comes.
    if (this.busy()) {
      return;
    }
    if (this.settling()) {
      this.queued.set(true);
      return;
    }
    this.ask();
  }

  private ask(): void {
    this.asking.set(true);
    this.asked.emit(true);
    afterNextRender(
      () => {
        // The whole question in view, then the focus on the safe button.
        this.question()?.nativeElement.scrollIntoView({ block: 'nearest' });
        this.safe()?.nativeElement.focus({ preventScroll: true });
      },
      { injector: this.injector },
    );
  }

  protected back(): void {
    this.asking.set(false);
    this.asked.emit(false);
    afterNextRender(() => this.open()?.nativeElement.focus(), { injector: this.injector });
  }

  protected confirm(): void {
    if (this.busy() || this.settling()) {
      return;
    }
    this.asking.set(false);
    this.asked.emit(false);
    this.endPart.emit();
  }
}
