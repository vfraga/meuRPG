import { NgTemplateOutlet } from '@angular/common';
import { ChangeDetectionStrategy, Component, computed, input, viewChild } from '@angular/core';
import { MatButtonModule } from '@angular/material/button';
import { MatIconModule } from '@angular/material/icon';
import { type Encounter, EncounterStatus } from '../../../../gen/meurpg/play/v1/combat_pb';
import { SessionRail, RailPanel } from '../../../shared/session-rail/session-rail';
import { TrapDamages } from '../traps/trap-damages/trap-damages';
import { AreaTurnNotice } from './area-turn-notice/area-turn-notice';
import { CombatBar } from './combat-bar/combat-bar';
import { CombatMapCard } from './combat-map-card/combat-map-card';
import { CombatMasterMap, type CombatMasterMapReads } from './combat-master-map';
import { CombatMasterNpc, type CombatMasterNpcReads } from './combat-master-npc';
import { CombatMasterTabbed, type CombatMasterTabbedReads } from './combat-master-tabbed';
import { CombatMasterTurn, type CombatMasterTurnReads } from './combat-master-turn';
import { CombatMore, type CombatMapTabs, type CombatMoreReads } from './combat-more';
import { CombatOrderBlock, type CombatOrderBlockReads } from './combat-order-block';
import { CombatSummary } from './combat-summary/combat-summary';
import type { CombatViewReads } from './combat-view-reads';
import { InitiativeSetup } from './initiative-setup/initiative-setup';
import { InitiativeSide } from './initiative-side/initiative-side';
import type { MasterLayout } from './master-layout';
import { MovePage } from './move-page/move-page';
import { SurpriseCard } from './surprise-card/surprise-card';
import { CoverPanel } from './theatre/cover-panel';

/** What `CombatMasterPage` reads of the view and the actions it calls. */
export type CombatMasterPageReads = Pick<
  CombatViewReads,
  | 'acting'
  | 'begin'
  | 'busy'
  | 'campaignId'
  | 'chat'
  | 'coverRequest'
  | 'coverTargets'
  | 'endCombat'
  | 'everyone'
  | 'held'
  | 'heldCanRoll'
  | 'heldCanType'
  | 'image'
  | 'info'
  | 'initiative'
  | 'laptop'
  | 'layers'
  | 'leave'
  | 'legendaryLeft'
  | 'mapName'
  | 'moves'
  | 'nextTurn'
  | 'actingSettling'
  | 'actingStillToMake'
  | 'offers'
  | 'otherOwed'
  | 'endLoss'
  | 'owed'
  | 'place'
  | 'refreshed'
  | 'sessionNumber'
  | 'setCover'
  | 'setSunlight'
  | 'state'
  | 'sunFlow'
  | 'sunPainting'
  | 'theatre'
  | 'traps'
  | 'unplaced'
  | 'vitals'
  | 'waitNote'
  | 'waitWhy'
  | 'wideLayout'
> &
  CombatMasterTabbedReads &
  CombatMasterTurnReads &
  CombatOrderBlockReads &
  CombatMasterMapReads &
  CombatMasterNpcReads &
  CombatMoreReads;

/** The master's side of the combat by its status: the initiative (SETUP), the running combat (ACTIVE) and the summary (ENDED). */
@Component({
  selector: 'app-combat-master-page',
  imports: [
    AreaTurnNotice,
    CombatBar,
    CombatMapCard,
    CombatMasterMap,
    CombatMasterNpc,
    CombatMasterTabbed,
    CombatMasterTurn,
    CombatMore,
    CombatOrderBlock,
    CombatSummary,
    CoverPanel,
    InitiativeSetup,
    InitiativeSide,
    MatButtonModule,
    MatIconModule,
    MovePage,
    NgTemplateOutlet,
    RailPanel,
    SessionRail,
    SurpriseCard,
    TrapDamages,
  ],
  templateUrl: './combat-master-page.html',
  styleUrl: './combat-master-page.scss',
  changeDetection: ChangeDetectionStrategy.OnPush,
})
export class CombatMasterPage {
  protected readonly Status = EncounterStatus;
  /** The NPC's card of the middle column; what of it goes to the rail. */
  private readonly npc = viewChild(CombatMasterNpc);
  protected readonly npcAside = computed(() => this.npc()?.aside() ?? null);

  readonly reads = input.required<CombatMasterPageReads>();
  readonly encounter = input.required<Encounter>();
  readonly layout = input.required<MasterLayout>();
  readonly mapTabs = input.required<CombatMapTabs>();
}
