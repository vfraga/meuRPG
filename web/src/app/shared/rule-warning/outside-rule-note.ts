import { ChangeDetectionStrategy, Component, computed, input } from '@angular/core';
import { MatIconModule } from '@angular/material/icon';

/** The sentence at the foot of one of the master's lists, while a row in it breaks a rule. The list points to it with
 * `aria-describedby`. With `rows` it decides by itself; without, the list puts it in only when a row is marked. */
@Component({
  selector: 'app-outside-rule-note',
  changeDetection: ChangeDetectionStrategy.OnPush,
  imports: [MatIconModule],
  template: `@if (shown()) {
    <mat-icon aria-hidden="true">gavel</mat-icon>
    <span><b>Fora da regra:</b> como mestre, você pode escolher mesmo assim. O app avisa antes de seguir.</span>
  }`,
  host: { '[style.display]': "shown() ? null : 'none'" },
  styles: `
    :host {
      display: flex;
      gap: 8px;
      font-size: var(--mr-font-14);
      line-height: 19px;
      color: var(--mr-ink);
    }

    .mat-icon {
      flex: none;
      width: 18px;
      height: 18px;
      font-size: var(--mr-font-18);
      color: var(--mr-warning-ink);
    }
  `,
})
export class OutsideRuleNote {
  readonly rows = input<readonly { readonly warn?: string }[] | null>(null);
  readonly shown = computed(() => this.rows()?.some((r) => !!r.warn) ?? true);
}

/** A row's marked reason: the gavel and the rule. Always in the row, so the input can point to it; empty within the rules. */
@Component({
  selector: 'app-row-reason',
  changeDetection: ChangeDetectionStrategy.OnPush,
  imports: [MatIconModule],
  template: `@if (warn()) {
    <mat-icon aria-hidden="true">gavel</mat-icon>{{ warn() }}
  }`,
  host: { '[style.display]': "warn() ? null : 'none'" },
  styles: `
    :host {
      display: flex;
      align-items: center;
      gap: 6px;
      margin-top: 2px;
      font-size: var(--mr-font-14);
      font-weight: 500;
      line-height: 19px;
      color: var(--mr-ink);
    }

    .mat-icon {
      flex: none;
      width: 16px;
      height: 16px;
      font-size: var(--mr-font-16);
      color: var(--mr-warning-ink);
    }
  `,
})
export class RowReason {
  readonly warn = input<string>();
}

/** The status line at the foot once the master picked more than the slot takes. */
@Component({
  selector: 'app-over-limit',
  changeDetection: ChangeDetectionStrategy.OnPush,
  imports: [MatIconModule],
  template: `@if (text()) {
    <p role="status"><mat-icon aria-hidden="true">gavel</mat-icon>{{ text() }}</p>
  }`,
  host: { '[style.display]': "text() ? null : 'none'" },
  styles: `
    p {
      display: flex;
      align-items: center;
      gap: 6px;
      margin: 0 0 8px;
      font-size: var(--mr-font-14);
      line-height: 19px;
      color: var(--mr-ink);
    }

    .mat-icon {
      flex: none;
      width: 16px;
      height: 16px;
      font-size: var(--mr-font-16);
      color: var(--mr-warning-ink);
    }
  `,
})
export class OverLimitLine {
  readonly text = input('');
}
