import { ChangeDetectionStrategy, Component, computed, input } from '@angular/core';
import { MatIconModule } from '@angular/material/icon';

import { attackSpellLines } from '../../../../core/combat/attack-spell-lines';

/** The lines of a spell attack on the attack sheet, as the sheet's other notes. */
@Component({
  selector: 'app-spell-lines',
  imports: [MatIconModule],
  template: `
    @for (line of lines(); track line) {
      <p class="sheet__spell">
        <mat-icon aria-hidden="true">info</mat-icon>
        <span>{{ line }}</span>
      </p>
    }
  `,
  styles: `
    .sheet__spell {
      display: flex;
      align-items: flex-start;
      gap: var(--mr-space-2);
      margin: 0;
      font-size: var(--mr-font-14);
      line-height: 19px;
      color: var(--mr-ink-muted);

      .mat-icon {
        flex: none;
        width: 18px;
        height: 18px;
        font-size: var(--mr-font-18);
      }
    }
  `,
  host: { style: 'display: contents' },
  changeDetection: ChangeDetectionStrategy.OnPush,
})
export class SpellLines {
  readonly attackKey = input.required<string>();
  protected readonly lines = computed(() => attackSpellLines(this.attackKey()));
}
