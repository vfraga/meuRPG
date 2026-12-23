import { ChangeDetectionStrategy, Component, input } from '@angular/core';
import { MatIconModule } from '@angular/material/icon';

/** What the chosen roll breaks, with the gavel, before it is sent; nothing in legal play. */
@Component({
  changeDetection: ChangeDetectionStrategy.OnPush,
  selector: 'app-rule-line',
  imports: [MatIconModule],
  template: `
    @if (text()) {
      <p class="warn" [id]="lineId()"><mat-icon aria-hidden="true">gavel</mat-icon>{{ text() }}</p>
    }
  `,
  styles: `
    .warn {
      display: flex;
      align-items: flex-start;
      gap: 6px;
      margin: 0;
      font-size: var(--mr-font-14);
      line-height: 20px;
      color: var(--mr-warning-ink);
    }

    .mat-icon {
      flex: none;
      width: 16px;
      height: 20px;
      font-size: var(--mr-font-16);
      line-height: 20px;
    }
  `,
})
export class RuleLine {
  readonly lineId = input.required<string>();
  readonly text = input.required<string>();
}
