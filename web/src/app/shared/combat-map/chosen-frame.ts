import { ChangeDetectionStrategy, Component, computed, input } from '@angular/core';
import { MatIconModule } from '@angular/material/icon';

import type { Square } from '../../core/combat/combat-grid';
import type { ChosenSpace } from '../../core/combat/space-choice';

/** A square the person chose; `refused` when the server said it cannot be
 * moved to, and `label` the cost ("2,1 m") written beside it. */
export interface Chosen {
  readonly square: Square;
  readonly refused: boolean;
  readonly label?: string;
  /** A second label under the square ("Cai fora do alcance"): the cost then goes above it. */
  readonly note?: string;
  /** The space of a big creature from this square: its outline stands in place of the frame of one square. */
  readonly space?: ChosenSpace;
}

/**
 * The frame on the chosen square of the battle map, with its cost and its note. For a big creature the outline of its space
 * says where it goes, so the frame only carries the words, which clear the whole space.
 */
@Component({
  selector: 'app-chosen-frame',
  imports: [MatIconModule],
  template: `
    @let f = frame();
    <span
      class="cm__frame"
      aria-hidden="true"
      [class.cm__frame--refused]="f.refused"
      [class.cm__frame--space]="!!f.space"
      [style.--cm-side]="side()"
      [style.left.%]="(f.square.col / columns()) * 100"
      [style.top.%]="(f.square.row / rows()) * 100"
      [style.--cm-room-right]="'calc(' + (columns() - f.square.col - 0.5) + ' * var(--cm-sq))'"
      [style.--cm-room-left]="'calc(' + (f.square.col + 0.5) + ' * var(--cm-sq))'"
    >
      @if (!f.space) {
        <mat-icon>{{ f.refused ? 'block' : 'check' }}</mat-icon>
      }
      @if (f.label) {
        <span class="cm__cost" [class.cm__cost--above]="above()">{{ f.label }}</span>
      }
      @if (f.note) {
        <span class="cm__note">{{ f.note }}</span>
      }
    </span>
  `,
  styleUrl: './chosen-frame.scss',
  changeDetection: ChangeDetectionStrategy.OnPush,
})
export class ChosenFrame {
  readonly frame = input.required<Chosen>();
  readonly columns = input.required<number>();
  readonly rows = input.required<number>();
  /** There is room for the cost under a square of one (no door there, not the bottom edge). */
  readonly roomBelow = input(true);

  protected readonly side = computed(() => this.frame().space?.side ?? 1);
  /** A note goes under, so the cost goes over; a big space has the cost over it unless it starts on the first row. */
  protected readonly above = computed(() => {
    const f = this.frame();
    return !!f.note || (f.space ? f.square.row > 0 : !this.roomBelow());
  });
}
