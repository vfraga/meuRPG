import { ChangeDetectionStrategy, Component, computed, input } from '@angular/core';
import { MatIconModule } from '@angular/material/icon';

import { DUPLICATE_ICON, duplicatesCountText } from '../../../../core/combat/duplicates';

/** "2 reflexos" with its icon, beside the state of a target that has duplicates. */
@Component({
  selector: 'app-duplicates-label',
  changeDetection: ChangeDetectionStrategy.OnPush,
  imports: [MatIconModule],
  host: { '[hidden]': '!count()' },
  template: `<mat-icon aria-hidden="true">{{ icon }}</mat-icon>{{ text() }}`,
  styles: `
    :host {
      display: inline-flex;
      align-items: center;
      gap: 3px;
      box-sizing: border-box;
      padding: 1px 9px 1px 7px;
      border: 1px solid var(--mr-ink);
      border-radius: 12px;
      color: var(--mr-ink);
      font-size: var(--mr-font-13);
      font-weight: 700;
      line-height: 18px;
    }

    :host([hidden]) {
      display: none;
    }

    .mat-icon {
      flex: none;
      width: 14px;
      height: 14px;
      font-size: var(--mr-font-14);
    }
  `,
})
export class DuplicatesLabel {
  readonly count = input<number>();
  protected readonly icon = DUPLICATE_ICON;
  protected readonly text = computed(() => duplicatesCountText(this.count() ?? 0));
}
