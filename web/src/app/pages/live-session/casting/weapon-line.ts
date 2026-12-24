import { ChangeDetectionStrategy, Component, input } from '@angular/core';
import { MatIconModule } from '@angular/material/icon';

/**
 * The footer line of a spell cast on a weapon, over the cast button: there from the start, it says what is still missing
 * and then what the spell gives ("Espada longa de Toren: +1 no ataque e no dano"). Nothing for any other spell.
 */
@Component({
  selector: 'app-weapon-line',
  changeDetection: ChangeDetectionStrategy.OnPush,
  imports: [MatIconModule],
  template: `
    @if (asks()) {
      <p class="missing" role="status"><mat-icon aria-hidden="true">{{ missing() ? 'block' : 'auto_awesome' }}</mat-icon>{{ missing() || text() }}</p>
    }
  `,
  styles: `
    :host {
      display: contents;
    }

    .missing {
      display: flex;
      align-items: center;
      gap: 6px;
      margin: 0 0 var(--mr-weapon-line-gap, 0);
      font-size: var(--mr-font-14);
      font-weight: 500;
      line-height: 19px;
    }

    .mat-icon {
      flex: none;
      width: 16px;
      height: 16px;
      font-size: var(--mr-font-16);
    }
  `,
})
export class WeaponLine {
  readonly asks = input.required<boolean>();
  readonly missing = input('');
  readonly text = input('');
}
