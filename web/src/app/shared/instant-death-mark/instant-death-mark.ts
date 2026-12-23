import { ChangeDetectionStrategy, Component, computed, input } from '@angular/core';
import { MatIconModule } from '@angular/material/icon';

import type { InstantDeath } from '../../../gen/meurpg/play/v1/combat_pb';
import { instantDeathMark } from '../../core/combat/instant-death';

/**
 * The "Morte instantânea" mark of a damage card that waits for the master (RN-03). The element is the card's one
 * live region: it is on the page from the start and only its content changes, and while it holds no mark it takes
 * no room. An amount that takes away the mark the rolled one had is said to a screen reader.
 */
@Component({
  changeDetection: ChangeDetectionStrategy.OnPush,
  selector: 'app-instant-death-mark',
  imports: [MatIconModule],
  host: { role: 'status', '[class.mr-visually-hidden]': '!mark()' },
  template: `
    @if (mark(); as m) {
      <div class="mr-notice mr-notice--danger">
        <mat-icon aria-hidden="true">skull</mat-icon>
        <p class="said">
          <span><strong>Morte instantânea:</strong> sobram {{ m.left }} de dano, o máximo é {{ m.max }} PV.</span>
          <span class="said__then">{{ then() }}</span>
        </p>
      </div>
    } @else {
      {{ lost() }}
    }
  `,
  styles: `
    :host {
      display: block;
    }

    .said {
      display: flex;
      flex-direction: column;
    }

    .said__then {
      font-size: var(--mr-font-14);
      line-height: 19px;
    }
  `,
})
export class InstantDeathNotice {
  /** The server's mark of the damage (`instant_death`). */
  readonly death = input<InstantDeath | undefined>(undefined);
  /** What "Aplicar" will apply; `null` while the typed field holds no number. */
  readonly amount = input.required<number | null>();
  /** What "Aplicar" applies with no number typed. */
  readonly rolled = input.required<number>();
  /** The character the damage is for, and whether it is already at 0 hit points. */
  readonly name = input.required<string>();
  readonly down = input(false);

  protected readonly mark = computed(() => {
    const amount = this.amount();
    return amount === null ? null : instantDeathMark(this.death(), amount);
  });

  protected readonly then = computed(() => {
    const fica = this.down() ? 'fica com três falhas' : 'fica a 0 PV com três falhas';
    return `Ao aplicar, ${this.name()} ${fica}, e você decide a morte.`;
  });

  protected readonly lost = computed(() => {
    const amount = this.amount();
    return amount !== null && !this.mark() && instantDeathMark(this.death(), this.rolled())
      ? `Com ${amount} de dano não há morte instantânea.`
      : '';
  });
}
