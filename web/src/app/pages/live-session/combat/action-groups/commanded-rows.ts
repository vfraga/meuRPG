import { ChangeDetectionStrategy, Component, input, output } from '@angular/core';

import { type OwnerRow } from '../../../../core/combat/commanded';
import { ActionRow } from './action-row';

/**
 * In the class tab of a character with creatures it commands (#874): one row each, which spends nothing and only opens
 * the creature's tab, where it walks and attacks. Dashed, with the reason, when the block of that tab is off.
 */
@Component({
  selector: 'app-commanded-rows',
  imports: [ActionRow],
  template: `
    @for (row of rows(); track row.tabId) {
      <app-action-row
        [name]="row.name"
        economy="bonus"
        [detail]="row.detail"
        button="Abrir"
        icon="arrow_forward"
        [buttonLabel]="'Abrir a aba do ' + row.name"
        [off]="row.off || !!locked()"
        [reason]="locked() || row.reason"
        (press)="openTab.emit(row.tabId)"
      />
    }
  `,
  styles: `
    :host {
      display: contents;
    }
  `,
  changeDetection: ChangeDetectionStrategy.OnPush,
})
export class CommandedRows {
  readonly rows = input.required<readonly OwnerRow[]>();
  readonly locked = input('');
  readonly openTab = output<string>();
}
