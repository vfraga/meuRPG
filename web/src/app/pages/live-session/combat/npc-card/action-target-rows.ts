import { ChangeDetectionStrategy, Component, input, output } from '@angular/core';
import { MatIconModule } from '@angular/material/icon';

import { SideMark } from '../../../../shared/side-mark/side-mark';
import { CheckBox } from '../../../../shared/check-box/check-box';

/** One creature an action can go to: how far it is (`''` when not said) and whether that is beyond the action's distance. */
export interface ActionTargetRow {
  readonly id: string;
  readonly label: string;
  readonly note: string;
  readonly far: boolean;
  readonly checked: boolean;
  /** "Espremido", for a creature that squeezes. */
  readonly squeezed?: string;
  /** "do lado do Goblin 1" and, on the first of that side, the heading. */
  readonly ofSide?: string;
  readonly head?: string;
}

/** "Quem a ação atinge": a check row for each creature. One beyond the distance says so with the gavel and can be ticked. */
@Component({
  changeDetection: ChangeDetectionStrategy.OnPush,
  selector: 'app-action-target-rows',
  imports: [CheckBox, MatIconModule, SideMark],
  template: `
    <div class="targets" role="group" [attr.aria-labelledby]="headingId()">
      <p class="acts__sub" [id]="headingId()">{{ heading() }}</p>
      <ul class="targets__list">
        @for (r of rows(); track r.id) {
          @if (r.head) {
            <li><app-side-mark [head]="r.head" /></li>
          }
          <li class="targets__row">
            <app-check-box
              [checked]="r.checked"
              [label]="boxName(r)"
              (toggle)="picked.emit(r.id)"
            />
            <span class="targets__who" aria-hidden="true">
              <span>{{ r.label }}</span>
              @if (r.note) {
                <span class="targets__note" [class.targets__note--warn]="r.far">
                  @if (r.far) {
                    <mat-icon>gavel</mat-icon>
                  }
                  {{ r.note }}
                </span>
              }
              @if (r.squeezed) {
                <span class="squeezed"><mat-icon>compress</mat-icon>{{ r.squeezed }}</span>
              }
            </span>
            <app-side-mark [said]="r.ofSide" aria-hidden="true" />
          </li>
        }
      </ul>
    </div>
  `,
  styles: `
    .squeezed {
      display: inline-flex;
      align-items: center;
      gap: 3px;
      font-size: var(--mr-font-13);
      font-weight: 700;

      .mat-icon {
        width: 14px;
        height: 14px;
        font-size: var(--mr-font-14);
      }
    }

    .targets {
      display: flex;
      flex-direction: column;
      gap: var(--mr-space-1);
    }

    .acts__sub {
      margin: 0;
      font-size: var(--mr-font-14);
      color: var(--mr-ink-muted);
    }

    .targets__list {
      display: flex;
      flex-direction: column;
      gap: var(--mr-space-2);
      margin: 0;
      padding: 0;
      list-style: none;
    }

    .targets__row {
      display: flex;
      align-items: center;
      gap: var(--mr-space-2);
      min-height: 44px;
      font-size: var(--mr-font-15);
    }

    .targets__who {
      display: flex;
      flex-direction: column;
    }

    .targets__note {
      display: flex;
      align-items: center;
      gap: 6px;
      font-size: var(--mr-font-14);
      color: var(--mr-ink-muted);

      .mat-icon {
        flex: none;
        width: 16px;
        height: 16px;
        font-size: var(--mr-font-16);
      }
    }

    .targets__note--warn {
      color: var(--mr-warning-ink);
    }
  `,
})
export class ActionTargetRows {
  readonly headingId = input.required<string>();
  readonly heading = input.required<string>();
  readonly rows = input.required<readonly ActionTargetRow[]>();
  readonly picked = output<string>();

  protected boxName(r: ActionTargetRow): string {
    return ['Alvo: ' + r.label, r.ofSide, r.note, r.squeezed].filter(Boolean).join(', ');
  }
}
