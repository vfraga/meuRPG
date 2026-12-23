import { ChangeDetectionStrategy, Component, input, output } from '@angular/core';

import { CONDITION_CHOICES } from '../../../../core/effects/condition-choice';
import { ChoiceCards } from '../choice-cards';

/** "Cego ou Surdo" for Cegueira/Surdez, in the cast sheets and the Ready sheet; nothing when the spell does not ask. */
@Component({
  selector: 'app-condition-picker',
  changeDetection: ChangeDetectionStrategy.OnPush,
  imports: [ChoiceCards],
  template: `
    @if (asks()) {
      <app-choice-cards label="Cego ou Surdo" [rows]="rows" [chosen]="[chosen()]" (choose)="pick.emit($event)" />
    }
  `,
})
export class ConditionPicker {
  readonly asks = input.required<boolean>();
  /** The condition picked, `''` until one is. */
  readonly chosen = input.required<string>();
  readonly pick = output<string>();

  protected readonly rows = CONDITION_CHOICES;
}
