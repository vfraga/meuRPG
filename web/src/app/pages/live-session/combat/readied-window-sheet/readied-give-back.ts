import {
  afterNextRender,
  effect,
  inject,
  Injector,
  type Signal,
  signal,
  untracked,
  type WritableSignal,
} from '@angular/core';

import type { ReadiedStage } from './readied-after';

/** What the give-back reads of the sheet. */
export interface GiveBackScreen {
  readonly host: HTMLElement;
  readonly stage: WritableSignal<ReadiedStage>;
  /** The step has something to ask with what is picked now. */
  readonly roll: Signal<unknown>;
  /** The list of creatures is still being read. */
  readonly loading: Signal<boolean>;
  readonly error: WritableSignal<string>;
  readonly wait: { reopen(): void; enterRoll(): void; leaveRoll(): void };
  readonly focusAsk: () => void;
}

/**
 * The window after the server took a roll and then dropped it (the target fell meanwhile, #938): the step it was sent from comes
 * back with what was typed and a line that says it did not happen. Build it in an injection context.
 */
export class ReadiedGiveBack {
  /** "Digitar o resultado" is open: a step drawn again keeps it open. */
  readonly typing = signal(false);
  /** How many rolls were given back: each time the list of creatures reads again and keeps what was picked. */
  readonly given = signal(0);
  /** What was typed when the roll was sent, and whether it has to be written back into the step. */
  private typed: readonly string[] = [];
  private fromStep = false;
  private readonly refill = signal(false);
  private readonly injector = inject(Injector);

  constructor(private readonly screen: GiveBackScreen) {
    effect(() => {
      if (this.refill() && screen.stage() === 'roll' && screen.roll()) {
        untracked(() => this.fill());
      }
    });
    // The creature aimed at may be out of reach by now: step 1 again, to pick another.
    effect(() => {
      if (this.given() && screen.stage() === 'roll' && !screen.loading() && !screen.roll()) {
        untracked(() => {
          screen.stage.set('ask');
          screen.wait.leaveRoll();
        });
      }
    });
  }

  /** The answer is about to be sent: what the step holds now. */
  sending(): void {
    this.fromStep = this.screen.stage() === 'roll';
    this.typed = this.fields().map((f) => f.value);
  }

  /** "Voltar": the step starts clean the next time. */
  left(): void {
    this.typing.set(false);
    this.refill.set(false);
  }

  take(): void {
    const { screen } = this;
    screen.wait.reopen();
    this.given.update((n) => n + 1);
    screen.error.set('A sua jogada não aconteceu. Dá para enviar de novo.');
    if (!this.fromStep) {
      screen.stage.set('ask');
      afterNextRender(() => screen.focusAsk(), { injector: this.injector });
      return;
    }
    screen.stage.set('roll');
    screen.wait.enterRoll();
    if (this.typed.length) {
      this.refill.set(true);
    } else {
      this.focusStep();
    }
  }

  /** Step 2 opens on its field (or on the first button where the player chooses how to roll). */
  focusStep(): void {
    afterNextRender(
      () => this.screen.host.querySelector<HTMLElement>('[data-roll] :is(input, button)')?.focus(),
      { injector: this.injector },
    );
  }

  private fields(): HTMLInputElement[] {
    return Array.from(
      this.screen.host.querySelectorAll<HTMLInputElement>(
        '[data-roll] input:not([type=checkbox], [type=radio])',
      ),
    );
  }

  private fill(): void {
    afterNextRender(
      () => {
        const fields = this.fields();
        if (!fields.length) {
          return;
        }
        fields.forEach((field, i) => {
          if (this.typed[i]) {
            field.value = this.typed[i];
            field.dispatchEvent(new Event('input'));
          }
        });
        this.refill.set(false);
        this.focusStep();
      },
      { injector: this.injector },
    );
  }
}
