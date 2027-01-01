import { ChangeDetectionStrategy, Component, input } from '@angular/core';
import { MatIconModule } from '@angular/material/icon';

/**
 * The attacker's own side in a list of targets: its heading (`head`), or the handshake at the end of one of its rows, which
 * says `said` to a screen reader. Nothing for a row of the other side.
 */
@Component({
  changeDetection: ChangeDetectionStrategy.OnPush,
  selector: 'app-side-mark',
  imports: [MatIconModule],
  template: `
    @if (head() || said()) {
      <mat-icon aria-hidden="true">handshake</mat-icon>
      <span [class.mr-visually-hidden]="!head()">{{ head() || said() }}</span>
    }
  `,
  styles: `
    :host {
      display: flex;
      align-items: center;
      gap: 6px;
      font-size: var(--mr-font-14);
      font-weight: 700;
    }

    :host(:not(.side, .side--end)) {
      display: none;
    }

    :host(.side--end) {
      flex: none;
      margin-left: auto;
    }

    mat-icon {
      flex: none;
      width: 18px;
      height: 18px;
      font-size: var(--mr-font-18, 18px);
    }
  `,
  host: { '[class.side]': '!!head()', '[class.side--end]': '!head() && !!said()' },
})
export class SideMark {
  readonly head = input<string | undefined>('');
  readonly said = input<string | undefined>('');
}
