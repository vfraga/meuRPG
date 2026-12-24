import {
  ChangeDetectionStrategy,
  Component,
  ElementRef,
  afterRenderEffect,
  computed,
  inject,
  input,
  output,
} from '@angular/core';

import type { WeaponChoice } from '../../../../gen/meurpg/play/v1/combat_pb';
import { WEAPON_LABEL, weaponCardRows } from '../../../core/combat/weapon-choice';
import { ChoiceCards } from './choice-cards';

/** "Qual arma?" under the targets of a cast sheet, and nothing while there is no weapon to ask about. It comes into view
 * when a bearer is chosen (a short phone); the focus stays on the bearer's card. */
@Component({
  selector: 'app-weapon-picker',
  changeDetection: ChangeDetectionStrategy.OnPush,
  imports: [ChoiceCards],
  template: `
    @if (choices().length) {
      <app-choice-cards [label]="label" [rows]="rows()" [chosen]="[chosen()]" (choose)="choose.emit($event)" />
    }
  `,
  styles: ':host { display: block; } :host:empty { display: none; }',
})
export class WeaponPicker {
  readonly bearer = input.required<string>();
  readonly choices = input.required<readonly WeaponChoice[]>();
  readonly chosen = input('');
  readonly choose = output<string>();

  protected readonly label = WEAPON_LABEL;
  protected readonly rows = computed(() => weaponCardRows(this.choices()));
  private readonly host = inject<ElementRef<HTMLElement>>(ElementRef);

  constructor() {
    // No `behavior`: the scroll is instant, so there is no motion to reduce.
    afterRenderEffect(() => {
      this.bearer();
      if (this.choices().length) {
        this.host.nativeElement.scrollIntoView?.({ block: 'nearest' });
      }
    });
  }
}
