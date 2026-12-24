import { ChangeDetectionStrategy, Component, input } from '@angular/core';
import { MatIconModule } from '@angular/material/icon';

/** How many rays have a target, as one line; nothing while there is none to say. */
@Component({
  changeDetection: ChangeDetectionStrategy.OnPush,
  selector: 'app-ray-count-line',
  imports: [MatIconModule],
  template: `
    @if (line()) {
      <p class="missing" role="status">
        <mat-icon aria-hidden="true">{{ icon() }}</mat-icon
        >{{ line() }}
      </p>
    }
  `,
  styles: `
    .missing {
      display: flex;
      align-items: center;
      gap: 6px;
      margin: 0;
      font-size: var(--mr-font-14);
      font-weight: 500;
      line-height: 19px;

      .mat-icon {
        flex: none;
        width: 16px;
        height: 16px;
        font-size: var(--mr-font-16);
      }
    }
  `,
})
export class RayCountLine {
  readonly line = input.required<string>();
  readonly icon = input.required<'check_circle' | 'block'>();
}
