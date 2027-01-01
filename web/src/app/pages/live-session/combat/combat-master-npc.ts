import { ChangeDetectionStrategy, Component, computed, input, viewChild } from '@angular/core';
import type { Encounter } from '../../../../gen/meurpg/play/v1/combat_pb';
import type { CombatViewReads } from './combat-view-reads';
import { LegendaryNote } from './legendary-card/legendary-note';
import { NpcCard } from './npc-card/npc-card';
import { MasterOfferForm } from './theatre/master-offer-form';

/** What `CombatMasterNpc` reads of the view and the actions it calls. */
export type CombatMasterNpcReads = Pick<
  CombatViewReads,
  | 'attacksLogged'
  | 'busy'
  | 'campaignId'
  | 'contest'
  | 'laptop'
  | 'mapAim'
  | 'npcCardOn'
  | 'turn'
  | 'offers'
  | 'options'
  | 'rage'
  | 'reactionStopped'
  | 'rechargeRolls'
  | 'settled'
  | 'sheets'
  | 'state'
  | 'theatre'
  | 'wideLayout'
>;

/** The card of the NPC on turn on the master's screen, with the offer's form and the legendary note in its slots. */
@Component({
  selector: 'app-combat-master-npc',
  imports: [NpcCard, LegendaryNote, MasterOfferForm],
  templateUrl: './combat-master-npc.html',
  styleUrl: './combat-master-npc.scss',
  changeDetection: ChangeDetectionStrategy.OnPush,
})
export class CombatMasterNpc {
  readonly reads = input.required<CombatMasterNpcReads>();
  readonly encounter = input.required<Encounter>();

  private readonly card = viewChild(NpcCard);
  /** What of the card the rail draws (`NpcCard.aside`), or `null` while the card draws everything itself. */
  readonly aside = computed(() => {
    const card = this.card();
    return (card?.railed() && card.aside()) || null;
  });

  /** "Ajudar" and "Esconder-se" of the card: the players' sheets, with the NPC (`id`) as the actor. */
  protected standardSheet(key: string, id: string): void {
    const { contest } = this.reads();
    if (key === 'standard:help') {
      contest.openHelpFor(id, false);
    } else {
      contest.openHideFor(id, key, false);
    }
  }
}
