import {
  ChangeDetectionStrategy,
  Component,
  ElementRef,
  DestroyRef,
  Injector,
  afterNextRender,
  effect,
  inject,
  input,
  output,
  untracked,
} from '@angular/core';
import { MatButtonModule } from '@angular/material/button';
import { MatIconModule } from '@angular/material/icon';

import type { RayDie } from '../../../../core/combat/combat-client-types';
import { ReadiedReleaseView } from '../readied-window-sheet/readied-release-view';
import { ReadiedRollStep } from '../readied-window-sheet/readied-roll-step';
import type { MasterRelease } from './master-release';

/**
 * The master's step inside the row of a readied window (#938, boards 938-05 and 938-06): the dice, then what they rolled with the
 * damage of a hit, or the sentence of a window that went away. No dialog, and no filled button.
 */
@Component({
  selector: 'app-master-release-step',
  changeDetection: ChangeDetectionStrategy.OnPush,
  imports: [MatButtonModule, MatIconModule, ReadiedReleaseView, ReadiedRollStep],
  templateUrl: './master-release-step.html',
  styles: `
    :host {
      display: flex;
      flex-direction: column;
      gap: var(--mr-space-3);
      padding-top: 8px;
      border-top: 1px solid var(--mr-warning-line);
    }

    p {
      margin: 0;
    }

    .close {
      --mat-button-outlined-container-height: 48px;
      align-self: stretch;
    }
  `,
})
export class MasterReleaseStep {
  private readonly host = inject<ElementRef<HTMLElement>>(ElementRef);
  readonly release = input.required<MasterRelease>();
  /** "Voltar": nothing was sent. */
  readonly back = output<void>();
  /** "Fechar": the step leaves the queue. */
  readonly closed = output<void>();
  /** "Tentar de novo" worked and there is a pick to make: the row takes over and reads again. */
  readonly reread = output<void>();
  /** "Tentar de novo" worked: the row reads again what failed there. */
  readonly recovered = output<void>();
  private readonly injector = inject(Injector);

  constructor() {
    const host = this.host.nativeElement;
    const fields = () =>
      Array.from(
        host.querySelectorAll<HTMLInputElement>('input:not([type=checkbox], [type=radio])'),
      );
    // The draft of a damage is its own: the next one starts empty.
    const phase = () => {
      const result = this.release().result();
      return result ? `damage:${result.nextRoll()?.pending.id ?? ''}` : 'roll';
    };
    // Capture: the typed numbers are kept as they are typed, so a step drawn again somewhere else has them.
    const keep = () =>
      this.release().drafts.set(
        phase(),
        fields().map((f) => f.value),
      );
    host.addEventListener('input', keep, true);
    const entered = (e: Event) => {
      const at = fields().indexOf(e.target as HTMLInputElement);
      this.release().field = at < 0 ? null : at;
    };
    // Only the focus leaving for another control, or a press on one, forgets the field: a step taken off the screen leaves
    // neither, and a press on anything else (a finger that scrolls) leaves the field as it is.
    const left = (e: Event) => {
      if (!host.contains(e.target as Node)) {
        this.release().field = null;
      }
    };
    // iOS does not focus a tapped button or radio, so the press is what says the master left the field.
    const pressed = (e: Event) => {
      const control = (e.target as Element).closest(
        'button, a[href], input, select, textarea, label, mat-radio-button',
      );
      const own = control instanceof HTMLLabelElement ? control.control : control;
      if (control && !fields().includes(own as HTMLInputElement)) {
        this.release().field = null;
      }
    };
    host.addEventListener('focusin', entered);
    document.addEventListener('focusin', left, true);
    document.addEventListener('pointerdown', pressed, true);
    inject(DestroyRef).onDestroy(() => {
      host.removeEventListener('input', keep, true);
      host.removeEventListener('focusin', entered);
      document.removeEventListener('focusin', left, true);
      document.removeEventListener('pointerdown', pressed, true);
    });
    // The fields come and go (a step drawn again, a roll given back): each time they are filled from what was typed.
    const restore = () => {
      const draft = this.release().drafts.get(phase()) ?? [];
      fields().forEach((field, i) => {
        if (!field.value && draft[i]) {
          field.value = draft[i];
          field.dispatchEvent(new Event('input'));
        }
      });
      const at = this.release().field;
      if (at !== null) {
        fields()[at]?.focus();
      }
    };
    effect(() => {
      const release = this.release();
      release.note();
      release.unread();
      release.typing();
      release.castTyping();
      release.result()?.state.typing();
      release.result()?.nextRoll();
      untracked(() => afterNextRender(restore, { injector: this.injector }));
    });
    effect(() => {
      const release = this.release();
      const wanted = release.focusWanted();
      if (wanted) {
        untracked(() => this.focus(release, wanted));
      }
    });
  }

  private focus(release: MasterRelease, wanted: 'first' | 'result' | 'close'): void {
    afterNextRender(
      () => {
        const host = this.host.nativeElement;
        const target =
          wanted === 'result'
            ? host.closest('.card')?.querySelector<HTMLElement>('h2')
            : host.querySelector<HTMLElement>(wanted === 'close' ? '.close' : 'button');
        if (host.isConnected && target) {
          target.focus();
          release.focusWanted.set(null);
        }
      },
      { injector: this.injector },
    );
  }

  protected retry(): void {
    void this.release()
      .retry()
      .then((done) => {
        if (!done) {
          this.reread.emit();
        } else if (!this.release().unread()) {
          this.recovered.emit();
        }
      });
  }

  protected answer(how: 'app' | readonly number[]): void {
    void this.release().answer(how, this.host.nativeElement);
  }

  protected answerRays(die: RayDie): void {
    void this.release().answerRays(die, this.host.nativeElement);
  }
}
