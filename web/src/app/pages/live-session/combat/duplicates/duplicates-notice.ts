import { ChangeDetectionStrategy, Component, computed, input } from '@angular/core';
import { MatIconModule } from '@angular/material/icon';

import { DUPLICATE_ICON, noticeLead, noticeRest } from '../../../../core/combat/duplicates';

/** "Arquimago tem 2 reflexos. O d20 dos reflexos vem antes do ataque: ...": above the dice of an attack on a creature
 * with duplicates, on the attack sheet, the cast sheet and the master's NPC card. The roll buttons and the typed field
 * point to it by its id. */
@Component({
  selector: 'app-duplicates-notice',
  changeDetection: ChangeDetectionStrategy.OnPush,
  imports: [MatIconModule],
  host: { class: 'mr-notice mr-notice--neutral', role: 'note', tabindex: '-1' },
  template: `
    <mat-icon aria-hidden="true">{{ icon }}</mat-icon>
    <p><b>{{ lead() }}</b> {{ rest() }}</p>
  `,
})
export class DuplicatesNotice {
  readonly label = input.required<string>();
  readonly count = input.required<number>();
  readonly from = input.required<number>();
  protected readonly icon = DUPLICATE_ICON;
  protected readonly lead = computed(() => noticeLead(this.label(), this.count()));
  protected readonly rest = computed(() => noticeRest(this.from()));
}
