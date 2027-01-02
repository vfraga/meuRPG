import { NgTemplateOutlet } from '@angular/common';
import { ChangeDetectionStrategy, Component, input, TemplateRef } from '@angular/core';
import { MatButtonModule } from '@angular/material/button';
import { MatIconModule } from '@angular/material/icon';
import type { Encounter } from '../../../../gen/meurpg/play/v1/combat_pb';
import { EconomyShapes } from '../../../shared/economy-shapes/economy-shapes';
import { HeldQuestion } from '../held-questions/held-question';
import { CombatActions, type CombatActionsReads } from './combat-actions';
import { CombatMasterNpc, type CombatMasterNpcReads } from './combat-master-npc';
import { CombatOrderBlock, type CombatOrderBlockReads } from './combat-order-block';
import { CreatureHero } from './creature-turn/creature-hero';
import { MineTabs } from './mine-tabs/mine-tabs';
import type { CombatViewReads } from './combat-view-reads';
import { ContestMaster } from './contest-master/contest-master';
import { DeathQuestion } from './death-question/death-question';
import { DeathSaveDue } from './death-save-due/death-save-due';
import { DeathsBlock } from './deaths-block/deaths-block';
import { HiddenRevealCard } from './hidden-reveal/hidden-reveal-card';
import { HitRiderCard } from './hit-rider/hit-rider-card';
import { JointCard } from './joint-turn/joint-card';
import { LegendaryOffers } from './legendary-card/legendary-offers';
import { PlayerTurnOffer } from './theatre/player-turn-offer';
import { ActAsCard } from './master-acts/act-as-card';
import { ActingBand } from './master-acts/acting-band';
import type { MasterLayout } from './master-layout';
import { PendingDamages } from './npc-card/pending-damages';
import { OpportunityCard } from './opportunity/opportunity-card';
import { RageQuestion } from './rage-end/rage-question';
import { ReactionQueue } from './reaction-queue/reaction-queue';
import { ReadiedFold } from './readied-fold/readied-fold';
import { RollModeQueue } from './roll-mode/roll-mode-queue';
import { MasterSpend } from './theatre/master-spend';
import { OwnNumbers } from './turn-panel/own-numbers';
import { ZonesPanel } from './zones-panel/zones-panel';

/** What `CombatMasterTurn` reads of the view and the actions it calls. */
export type CombatMasterTurnReads = Pick<
  CombatViewReads,
  | 'actCard'
  | 'actCardHitPoints'
  | 'actCardTitle'
  | 'actFor'
  | 'acting'
  | 'actingSettling'
  | 'actingStillToMake'
  | 'actingShapes'
  | 'answerReveal'
  | 'answerRider'
  | 'featureRiders'
  | 'autoLeft'
  | 'busy'
  | 'campaignId'
  | 'canUndoMove'
  | 'deathDue'
  | 'deaths'
  | 'diceMode'
  | 'dicePreference'
  | 'dying'
  | 'endPart'
  | 'focusOrder'
  | 'formTimes'
  | 'held'
  | 'heldCanType'
  | 'info'
  | 'laptop'
  | 'legendary'
  | 'log'
  | 'moves'
  | 'offerLeft'
  | 'offturnDamages'
  | 'offers'
  | 'options'
  | 'ownHitPoints'
  | 'ownSlots'
  | 'queueFirst'
  | 'rage'
  | 'revealSpellNames'
  | 'sheets'
  | 'state'
  | 'theatre'
  | 'turn'
  | 'undoMove'
  | 'vitals'
  | 'wideLayout'
  | 'zoneFlow'
  | 'creatureLocked'
  | 'creatureTab'
  | 'endTab'
  | 'nextTurn'
  | 'notices'
  | 'partAsking'
  | 'showTabs'
  | 'tab'
  | 'tabId'
  | 'tabs'
  | 'turn'
  | 'turnKey'
  | 'creatureAttacksLeft'
  | 'surprisedCreatures'
  | 'creatureOptions'
> &
  CombatActionsReads &
  CombatOrderBlockReads &
  CombatMasterNpcReads;

/** "Turno": the answers that wait first (the held questions of the rolls too), then the card, the zones, the order when it is not a column, the deaths. */
@Component({
  selector: 'app-combat-master-turn',
  imports: [
    ActAsCard,
    ActingBand,
    CombatActions,
    CombatMasterNpc,
    CombatOrderBlock,
    ContestMaster,
    CreatureHero,
    DeathQuestion,
    DeathSaveDue,
    DeathsBlock,
    EconomyShapes,
    HeldQuestion,
    HiddenRevealCard,
    HitRiderCard,
    JointCard,
    LegendaryOffers,
    MasterSpend,
    MatButtonModule,
    MatIconModule,
    MineTabs,
    NgTemplateOutlet,
    OpportunityCard,
    OwnNumbers,
    PlayerTurnOffer,
    PendingDamages,
    RageQuestion,
    ReactionQueue,
    ReadiedFold,
    RollModeQueue,
    ZonesPanel,
  ],
  templateUrl: './combat-master-turn.html',
  styleUrl: './combat-master-turn.scss',
  changeDetection: ChangeDetectionStrategy.OnPush,
})
export class CombatMasterTurn {
  readonly reads = input.required<CombatMasterTurnReads>();
  readonly encounter = input.required<Encounter>();
  readonly layout = input.required<MasterLayout>();
  /** The numbers and "Movimento" of the NPC's card, when the card does not draw them (`CombatMasterNpc.aside`). */
  readonly npcAside = input<TemplateRef<unknown> | null>(null);
}
