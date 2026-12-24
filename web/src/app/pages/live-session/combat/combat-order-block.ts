import { ChangeDetectionStrategy, Component, input } from '@angular/core';
import type { Encounter } from '../../../../gen/meurpg/play/v1/combat_pb';
import type { CombatViewReads } from './combat-view-reads';
import type { MasterLayout } from './master-layout';
import { OrderList } from './order-list/order-list';

/** What `CombatOrderBlock` reads of the view and the actions it calls. */
export type CombatOrderBlockReads = Pick<
  CombatViewReads,
  | 'addCombatants'
  | 'adjustFor'
  | 'adjustable'
  | 'busy'
  | 'campaignId'
  | 'coverAgainst'
  | 'coverRequest'
  | 'deaths'
  | 'deathsHidden'
  | 'endAid'
  | 'formTimes'
  | 'held'
  | 'heldCanRoll'
  | 'heldCanType'
  | 'info'
  | 'initiative'
  | 'laptop'
  | 'loseConcentration'
  | 'remove'
  | 'reveal'
  | 'setConcentrationNameSeen'
  | 'setCover'
  | 'setParryAsk'
  | 'setSide'
  | 'sheets'
  | 'theatre'
  | 'turnLabel'
  | 'turnSide'
  | 'wideLayout'
>;

/** The order of the combat (the master's column, tab or fold): the list, with the master's calls on it. */
@Component({
  selector: 'app-combat-order-block',
  imports: [OrderList],
  templateUrl: './combat-order-block.html',
  styleUrl: './combat-order-block.scss',
  changeDetection: ChangeDetectionStrategy.OnPush,
})
export class CombatOrderBlock {
  readonly reads = input.required<CombatOrderBlockReads>();
  readonly encounter = input.required<Encounter>();
  readonly layout = input.required<MasterLayout>();
}
