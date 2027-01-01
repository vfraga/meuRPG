import { ChangeDetectionStrategy, Component, computed, input } from '@angular/core';
import { MatButtonModule } from '@angular/material/button';
import { MatIconModule } from '@angular/material/icon';
import { CombatantKind, type Encounter } from '../../../../gen/meurpg/play/v1/combat_pb';
import { Fold } from '../../../shared/fold/fold';
import { TabList } from '../../../shared/tab-list/tab-list';
import { AreaTurnNotice } from './area-turn-notice/area-turn-notice';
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
import { combatantInitial, turnBanner } from '../../../core/combat/combat-view';
import { CombatantToken } from '../../../shared/combatant-token/combatant-token';

/** What `CombatMasterTabbed` reads of the view and the actions it calls. */
export type CombatMasterTabbedReads = Pick<
  CombatViewReads,
  | 'actCard'
  | 'acting'
  | 'actingSettling'
  | 'actingStillToMake'
  | 'busy'
  | 'dismissArea'
  | 'campaignId'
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
  | 'owesReactionOnly'
  | 'phone'
  | 'setCover'
  | 'setSunlight'
  | 'state'
  | 'targeting'
  | 'theatre'
  | 'turnKey'
  | 'waitNote'
  | 'waitWhy'
  | 'zoneFlow'
> &
  CombatMasterTurnReads &
  CombatOrderBlockReads &
  CombatMasterMapReads &
  CombatMoreReads;

/** Under 1024 px: "Turno · Ordem · Mapa", the other panels in "Mais" at the end of "Turno", and the fixed bar with "Próximo turno". */
@Component({
  selector: 'app-combat-master-tabbed',
  imports: [
    AreaTurnNotice,
    CombatBar,
    CombatMasterMap,
    CombatMasterTurn,
    CombatMore,
    CombatOrderBlock,
    CombatantToken,
    CoverPanel,
    Fold,
    MatButtonModule,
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
  protected readonly Kind = CombatantKind;
  protected readonly initial = combatantInitial;
  readonly reads = input.required<CombatMasterTabbedReads>();
  readonly encounter = input.required<Encounter>();
  readonly layout = input.required<MasterLayout>();
  readonly mapTabs = input.required<CombatMapTabs>();

  /** "Vez do Ogro" and who wears its token, for the head of "Ver mapa". */
  protected readonly turn = computed(() => turnBanner(this.encounter()));

  /** The tag's owed line: with only the target's reaction owed, the wait says it instead, with its clock. */
  protected readonly owedTag = computed(() => {
    const r = this.reads();
    return r.owesReactionOnly() && r.waitNote() ? null : r.owed();
  });
}
