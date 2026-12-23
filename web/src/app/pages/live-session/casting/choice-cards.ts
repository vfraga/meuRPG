import { NgTemplateOutlet } from '@angular/common';
import {
  ChangeDetectionStrategy,
  Component,
  computed,
  input,
  output,
  type TemplateRef,
} from '@angular/core';
import { MatIconModule } from '@angular/material/icon';

import { OutsideRuleNote } from '../../../shared/rule-warning/outside-rule-note';

let nextId = 0;

/** One card of a choice list: what it is, a line under it and, when it cannot be picked, why. */
export interface ChoiceRow {
  readonly id: string;
  readonly title: string;
  /** The line under the title ("1º nível · 1 ação · toque", "a 1,5 m"). */
  readonly detail: string;
  readonly enabled: boolean;
  /** Why a disabled card cannot be picked ("Fora do alcance do toque (1,5 m)."). */
  readonly reason: string;
  /** The rule an enabled card breaks (the master's lists): written with the gavel. */
  readonly warn?: string;
}

/**
 * A list of cards that is a radio group (one choice) or a group of check boxes (up to a number), as the casting boards
 * draw them: the chosen card has the accent frame and a check, one that cannot be picked is dashed with its reason on its
 * own line. Native inputs under the cards, so the arrows, the space bar and a screen reader work as in any group.
 */
@Component({
  selector: 'app-choice-cards',
  changeDetection: ChangeDetectionStrategy.OnPush,
  imports: [MatIconModule, NgTemplateOutlet, OutsideRuleNote],
  template: `
    @if (label()) {
      <span class="cap" [id]="id + '-l'">{{ label() }}</span>
    }
    <div
      class="rows"
      [attr.role]="mode() === 'radio' ? 'radiogroup' : 'group'"
      [attr.aria-labelledby]="label() ? id + '-l' : null"
      [attr.aria-describedby]="describedBy()"
    >
      @for (r of rows(); track r.id) {
        <label class="row" [class.row--off]="!r.enabled">
          <input
            class="mr-visually-hidden"
            [type]="mode() === 'radio' ? 'radio' : 'checkbox'"
            [name]="id"
            [checked]="chosen().includes(r.id)"
            [disabled]="!r.enabled"
            [attr.aria-describedby]="r.warn ? id + '-w-' + r.id : null"
            (change)="choose.emit(r.id)"
          />
          <span class="row__text">
            <b class="row__title">{{ r.title }}</b>
            @if (r.detail) {
              <span class="row__detail">{{ r.detail }}</span>
            }
            @if (!r.enabled && r.reason) {
              <span class="row__why"><mat-icon aria-hidden="true">block</mat-icon>{{ r.reason }}</span>
            }
            @if (r.warn) {
              <span class="row__why row__why--warn" [id]="id + '-w-' + r.id"><mat-icon aria-hidden="true">gavel</mat-icon>{{ r.warn }}</span>
            }
          </span>
          @if (chosen().includes(r.id)) {
            <mat-icon class="row__mark row__mark--on" aria-hidden="true">{{ mode() === 'radio' ? 'check_circle' : 'check_box' }}</mat-icon>
          } @else if (r.enabled) {
            <mat-icon class="row__mark" aria-hidden="true">{{ mode() === 'radio' ? 'radio_button_unchecked' : 'check_box_outline_blank' }}</mat-icon>
          }
        </label>
        @if (under() && chosen().includes(r.id)) {
          <ng-container [ngTemplateOutlet]="under()" [ngTemplateOutletContext]="{ $implicit: r.id }" />
        }
      }
    </div>
    @if (outside()) {
      <app-outside-rule-note [id]="id + '-out'" />
    }
  `,
  styleUrl: './choice-cards.scss',
})
export class ChoiceCards {
  readonly rows = input.required<readonly ChoiceRow[]>();
  readonly chosen = input<readonly string[]>([]);
  readonly mode = input<'radio' | 'check'>('radio');
  readonly label = input('');
  /** What goes under a chosen card, in its row (the reach mark of the target); gets the card's id. */
  readonly under = input<TemplateRef<{ $implicit: string }> | null>(null);
  /** The id of the line, at the sheet's foot, that says the choice is past its number (the master's); empty: none. */
  readonly overLine = input('');
  readonly choose = output<string>();

  protected readonly id = `choice-cards-${nextId++}`;
  protected readonly outside = computed(() => this.rows().some((r) => !!r.warn));
  protected readonly describedBy = computed(
    () =>
      [this.outside() ? `${this.id}-out` : '', this.overLine()].filter(Boolean).join(' ') || null,
  );
}
