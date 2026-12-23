import { ChangeDetectionStrategy, Component, input } from '@angular/core';
import { MatIconModule } from '@angular/material/icon';

/** The result of a save that failed with no die. The host is the live region: it is on the sheet from the start, empty and out of the
 * layout, and only its content appears. */
@Component({
  changeDetection: ChangeDetectionStrategy.OnPush,
  selector: 'app-auto-fail-result',
  imports: [MatIconModule],
  host: { role: 'status', 'aria-live': 'polite' },
  template: `@if (failed()) {
    <span class="mr-tag mr-tag--danger"><mat-icon aria-hidden="true">close</mat-icon>Falhou</span>
    <p>Sem rolagem.</p>
  }`,
  styles: `
    :host {
      display: flex;
      flex-direction: column;
      align-items: flex-start;
      gap: var(--mr-space-2);
    }

    :host:empty {
      position: absolute;
    }

    .mr-tag {
      font-weight: 700;
    }

    p {
      margin: 0;
      font-size: var(--mr-font-16);
      line-height: 22px;
    }
  `,
})
export class AutoFailResult {
  readonly failed = input.required<boolean>();
}
