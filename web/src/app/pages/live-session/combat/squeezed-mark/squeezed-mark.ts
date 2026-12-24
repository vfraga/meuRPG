import { ChangeDetectionStrategy, Component, computed, input } from '@angular/core';
import { MatIconModule } from '@angular/material/icon';

import type { Combatant } from '../../../../../gen/meurpg/play/v1/combat_pb';
import { squeezedLabel } from '../../../../core/combat/squeezed-label';

/** "Espremido" with its two arrows on the row of a target that squeezes (the target lists carry no labels of their own). */
@Component({
  selector: 'app-squeezed-mark',
  imports: [MatIconModule],
  template: `
    @if (word(); as text) {
      <span class="squeezed">
        @if (!plain()) {
          <mat-icon aria-hidden="true">compress</mat-icon>
        }{{ text }}</span>
    }
  `,
  styles: `
    :host:empty {
      display: none;
    }

    .squeezed {
      display: inline-flex;
      align-items: center;
      gap: 3px;
      font-size: var(--mr-font-13);
      font-weight: 700;
      line-height: 18px;
    }

    .mat-icon {
      flex: none;
      width: 14px;
      height: 14px;
      font-size: var(--mr-font-14);
    }
  `,
  changeDetection: ChangeDetectionStrategy.OnPush,
})
export class SqueezedMark {
  /** The creatures of the combat the viewer reads. */
  readonly combatants = input<readonly Combatant[]>([]);
  readonly who = input.required<string>();
  /** The word alone, where the text is read back as a value (a select's closed field): an icon's name is text there. */
  readonly plain = input(false);

  protected readonly word = computed(() =>
    squeezedLabel(this.combatants().find((c) => c.id === this.who())?.effectLabels),
  );
}
