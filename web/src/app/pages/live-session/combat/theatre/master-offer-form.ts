import { ChangeDetectionStrategy, Component, computed, input } from '@angular/core';

import { CombatantKind } from '../../../../../gen/meurpg/play/v1/combat_pb';
import { type CombatOffers } from '../combat-offers';
import { OfferPanel } from './offer-panel';

/** What the form reads of the master's screen. */
export interface MasterOfferReads {
  readonly offers: CombatOffers;
  readonly busy: () => boolean;
  readonly laptop: () => boolean;
  readonly theatre: () => boolean;
}

/** The master's offer form, bound to `CombatOffers`: the NPC's card and the door of a player's turn draw the same one. */
@Component({
  selector: 'app-master-offer-form',
  imports: [OfferPanel],
  template: `
    @let r = reads();
    <app-offer-panel
      [rows]="r.offers.rows()"
      [movers]="movers()"
      [mover]="r.offers.chosenMover()"
      (moverChange)="r.offers.chosenMover.set($event)"
      [grid]="!r.theatre()"
      [mapBeside]="r.laptop()"
      [focusAsk]="r.offers.focusAsk()"
      [hints]="r.offers.hints()"
      [(picked)]="r.offers.picked"
      [busy]="r.busy()"
      [error]="r.offers.error()"
      (offer)="r.offers.make($event)"
      (cancel)="r.offers.offering.set(false)"
    />
  `,
  styles: ':host { display: block; }',
  changeDetection: ChangeDetectionStrategy.OnPush,
})
export class MasterOfferForm {
  readonly reads = input.required<MasterOfferReads>();

  /** The choices of "Quem saiu do alcance?"; none when the form does not ask. */
  protected readonly movers = computed(() => {
    const offers = this.reads().offers;
    return offers.asksMover()
      ? offers
          .movers()
          .map((c) => ({ id: c.id, label: c.label, npc: c.kind !== CombatantKind.PLAYER }))
      : [];
  });
}
