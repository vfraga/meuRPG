import { ChangeDetectionStrategy, Component, input } from '@angular/core';
import { MatIconModule } from '@angular/material/icon';
import type { Encounter } from '../../../../gen/meurpg/play/v1/combat_pb';
import { Fold } from '../../../shared/fold/fold';
import { TabList } from '../../../shared/tab-list/tab-list';
import { CombatBar } from './combat-bar/combat-bar';
import { NextTurn } from './combat-bar/next-turn';
import { SunSwitch } from './combat-bar/sun-switch';
import { CombatMasterMap, type CombatMasterMapReads } from './combat-master-map';
import { CombatMasterTurn, type CombatMasterTurnReads } from './combat-master-turn';
import { CombatMore, type CombatMapTabs, type CombatMoreReads } from './combat-more';
import { CombatOrderBlock, type CombatOrderBlockReads } from './combat-order-block';
import type { CombatViewReads } from './combat-view-reads';
import type { MasterLayout } from './master-layout';
import { TargetBar } from './target-mode/target-bar';
import { CoverPanel } from './theatre/cover-panel';
import { waitIcon } from '../../../core/combat/readied-wait';

/** What `CombatMasterTabbed` reads of the view and the actions it calls. */
export type CombatMasterTabbedReads = Pick<
  CombatViewReads,
  | 'actCard'
  | 'acting'
  | 'busy'
  | 'coverRequest'
  | 'coverTargets'
  | 'endCombat'
  | 'everyone'
  | 'idleOnTurn'
  | 'joint'
  | 'legendaryLeft'
  | 'nextTurn'
  | 'offers'
  | 'otherOwed'
  | 'owed'
  | 'phone'
  | 'setCover'
  | 'setSunlight'
  | 'targeting'
  | 'theatre'
  | 'turnKey'
  | 'waitNote'
  | 'waitWhy'
> &
  CombatMasterTurnReads &
  CombatOrderBlockReads &
  CombatMasterMapReads &
  CombatMoreReads;

/** Under 1024 px: "Turno · Ordem · Mapa", the other panels in "Mais" at the end of "Turno", and the fixed bar with "Próximo turno". */
@Component({
  selector: 'app-combat-master-tabbed',
  imports: [
    CombatBar,
    CombatMasterMap,
    CombatMasterTurn,
    CombatMore,
    CombatOrderBlock,
    CoverPanel,
    Fold,
    MatIconModule,
    NextTurn,
    SunSwitch,
    TabList,
    TargetBar,
  ],
  templateUrl: './combat-master-tabbed.html',
  styleUrl: './combat-master-tabbed.scss',
  changeDetection: ChangeDetectionStrategy.OnPush,
})
export class CombatMasterTabbed {
  protected readonly waitIcon = waitIcon;
  readonly reads = input.required<CombatMasterTabbedReads>();
  readonly encounter = input.required<Encounter>();
  readonly layout = input.required<MasterLayout>();
  readonly mapTabs = input.required<CombatMapTabs>();
}
