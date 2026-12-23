import { ChangeDetectionStrategy, Component, input } from '@angular/core';
import { MatIconModule } from '@angular/material/icon';

import type { RulesPast } from '../../core/combat/rules-past';

/** "O mestre seguiu mesmo assim: …" under a record, with who reads it (the combat log and the casts outside a combat). */
@Component({
  selector: 'app-rules-past-line',
  changeDetection: ChangeDetectionStrategy.OnPush,
  imports: [MatIconModule],
  template: `
    <mat-icon class="past__gavel" aria-hidden="true">gavel</mat-icon>
    <span class="past__text">
      &ngsp;<span class="past__rule">{{ past().text }}</span>&ngsp;
      @if (past().audience) {
        <span class="past__who">
          <mat-icon aria-hidden="true">{{ past().shared ? 'visibility' : 'visibility_off' }}</mat-icon>{{ past().audience }}
        </span>
      }
    </span>
  `,
  styles: `
    :host {
      display: flex;
      align-items: flex-start;
      gap: 6px;
      margin-top: 4px;
      font-size: var(--mr-font-14);
      font-weight: 700;
      line-height: 20px;
      color: var(--mr-ink-muted);
    }

    mat-icon {
      flex: none;
      width: 16px;
      height: 16px;
      font-size: var(--mr-font-16);
    }

    .past__gavel {
      margin-top: 2px;
    }

    .past__text {
      min-width: 0;
      overflow-wrap: anywhere;
    }

    // The gap is the rule's, so a reader's line that wraps starts where the rule does.
    .past__rule {
      margin-right: 4px;
    }

    .past__who {
      display: inline-flex;
      align-items: center;
      gap: 4px;
    }
  `,
})
export class RulesPastLine {
  readonly past = input.required<RulesPast>();
}
