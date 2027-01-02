import { NgTemplateOutlet } from '@angular/common';
import { ChangeDetectionStrategy, Component, type TemplateRef, input } from '@angular/core';
import type { Encounter } from '../../../../gen/meurpg/play/v1/combat_pb';
import { CheckRow } from '../../../shared/form-fields/check-row';
import { RailPanel, SessionRail } from '../../../shared/session-rail/session-rail';
import { CombatActions, type CombatActionsReads } from './combat-actions';
import { CombatLogPanel } from './combat-log/combat-log-panel';
import { CombatMapCard } from './combat-map-card/combat-map-card';
import type { CombatViewReads } from './combat-view-reads';
import { CreatureBar } from './creature-turn/creature-bar';
import { MoveRow } from './move-row/move-row';
import { NoMapPanel, TheatreReaction } from './theatre/no-map-panel';
import { TargetBar } from './target-mode/target-bar';
import { OrderColumn } from './turn-panel/order-column';
import { OrderStrip } from './turn-panel/order-strip';
import { TurnBar } from './turn-panel/turn-bar';
import { ZonesPanel } from './zones-panel/zones-panel';

/** What `CombatPlayerBoard` reads of the view and the actions it calls. */
export type CombatPlayerBoardReads = Pick<
  CombatViewReads,
  | 'attacksLeft'
  | 'attacksPerAction'
  | 'busy'
  | 'campaignId'
  | 'chat'
  | 'contestFacts'
  | 'creatureLocked'
  | 'creatureTab'
  | 'deathNote'
  | 'endTab'
  | 'fogVision'
  | 'image'
  | 'jointOthers'
  | 'laptop'
  | 'layers'
  | 'log'
  | 'mapName'
  | 'moveRowOn'
  | 'moves'
  | 'myTurn'
  | 'nextTurn'
  | 'offRail'
  | 'offerMarks'
  | 'orderBelow'
  | 'own'
  | 'ownDown'
  | 'ownHitPoints'
  | 'phone'
  | 'railOn'
  | 'railTab'
  | 'railTabItems'
  | 'showTabs'
  | 'state'
  | 'stickyTurn'
  | 'stillToMake'
  | 'tab'
  | 'tabId'
  | 'tabs'
  | 'targeting'
  | 'theatre'
  | 'turn'
  | 'turnAlert'
  | 'waiting'
  | 'wideLayout'
  | 'zoneFlow'
  | 'turnKey'
  | 'creatureAttacksLeft'
  | 'surprisedCreatures'
  | 'creatureOptions'
> &
  CombatActionsReads;

/** The player's board: the order, the actions rail, the map, the log, the side and the turn bar, in the grid of the page. */
@Component({
  selector: 'app-combat-player-board',
  imports: [
    CheckRow,
    CombatActions,
    CombatLogPanel,
    CombatMapCard,
    CreatureBar,
    MoveRow,
    NgTemplateOutlet,
    NoMapPanel,
    OrderColumn,
    OrderStrip,
    RailPanel,
    SessionRail,
    TargetBar,
    TheatreReaction,
    TurnBar,
    ZonesPanel,
  ],
  templateUrl: './combat-player-board.html',
  styleUrl: './combat-player-board.scss',
  changeDetection: ChangeDetectionStrategy.OnPush,
})
export class CombatPlayerBoard {
  readonly reads = input.required<CombatPlayerBoardReads>();
  readonly encounter = input.required<Encounter>();
  /** From 1024 px, the roll card of a character without initiative: first in the actions rail, above its tab panels. */
  readonly lateCard = input<TemplateRef<unknown> | null>(null);
}
