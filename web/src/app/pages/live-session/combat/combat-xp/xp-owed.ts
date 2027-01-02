import { ChangeDetectionStrategy, Component, input, output } from '@angular/core';

import type { Encounter } from '../../../../../gen/meurpg/play/v1/combat_pb';
import { CombatXp } from './combat-xp';

/** The place of a closed summary on the master's page: the quiet line of XP not given for `encounter`, nothing without one. */
@Component({
  selector: 'app-xp-owed',
  imports: [CombatXp],
  changeDetection: ChangeDetectionStrategy.OnPush,
  template: `
    @if (encounter(); as over) {
      <app-combat-xp
        [reminder]="true"
        [campaignId]="campaignId()"
        [encounter]="over"
        (openSummary)="openSummary.emit()"
      />
    }
  `,
  styles: `
    app-combat-xp {
      display: block;
      margin-top: var(--mr-space-6);
    }
  `,
})
export class XpOwed {
  readonly encounter = input.required<Encounter | null>();
  readonly campaignId = input.required<string>();
  readonly openSummary = output<void>();
}
