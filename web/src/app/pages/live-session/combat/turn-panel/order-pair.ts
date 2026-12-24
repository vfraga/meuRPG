import { NgTemplateOutlet } from '@angular/common';
import {
  ChangeDetectionStrategy,
  Component,
  computed,
  input,
  type TemplateRef,
} from '@angular/core';

import type { Combatant } from '../../../../../gen/meurpg/play/v1/combat_pb';
import { listNames } from '../../../../core/combat/joint-turn';

/**
 * One list item of "Ordem" for an owner and the creatures its bonus action commands (#874), tinted while the owner is on
 * turn: the rows are the list's own (`row`), the first the owner's and the others `under` it.
 */
@Component({
  selector: 'app-order-pair',
  changeDetection: ChangeDetectionStrategy.OnPush,
  imports: [NgTemplateOutlet],
  template: `
    <ol [attr.aria-label]="label()">
      @for (c of members(); track c.id) {
        <ng-container *ngTemplateOutlet="row(); context: { $implicit: c, under: !$first, grouped: grouped(), inGroup: grouped() }" />
      }
    </ol>
  `,
  host: { class: 'pair', '[class.pair--turn]': 'turn()' },
  styles: `
:host {
  display: block;
  border-radius: var(--mr-radius-md);
}

:host(.pair--turn) {
  background: var(--mr-accent-soft);
}

ol {
  margin: 0;
  padding: 0;
  list-style: none;
}
  `,
})
export class OrderPair {
  /** The owner first. */
  readonly members = input.required<readonly Combatant[]>();
  readonly row = input.required<TemplateRef<unknown>>();
  readonly turn = input(false);
  readonly grouped = input(false);

  protected readonly label = computed(() => listNames(this.members().map((c) => c.label)));
}
