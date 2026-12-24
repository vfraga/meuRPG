import { ChangeDetectionStrategy, Component, input } from '@angular/core';
import type { Combatant, Encounter } from '../../../../gen/meurpg/play/v1/combat_pb';
import { commandView, ownerRows } from '../../../core/combat/commanded';
import { warlockOf } from '../../../core/combat/mine';
import { BeastTraits } from '../../../shared/wild-shape/beast-traits';
import { EconomyMark } from '../../../shared/economy-shapes/economy-shapes';
import { ActionGroups } from './action-groups/action-groups';
import type { CombatViewReads } from './combat-view-reads';
import { CommandedRows } from './action-groups/commanded-rows';
import { CreatureBlock } from './creature-turn/creature-block';
import { CuttingWordsRow } from './cutting-words/cutting-words-row';
import { DeathSaves } from './death-saves/death-saves';
import { TargetBar } from './target-mode/target-bar';

/** What `CombatActions` reads of the view and the actions it calls. */
export type CombatActionsReads = Pick<
  CombatViewReads,
  | 'acting'
  | 'actionNote'
  | 'askFamiliarEyes'
  | 'useTextAction'
  | 'tabs'
  | 'tabId'
  | 'notices'
  | 'creatureAttacked'
  | 'attacksLeft'
  | 'attacksPerAction'
  | 'beastBlock'
  | 'busy'
  | 'campaignId'
  | 'contest'
  | 'contestAttacks'
  | 'contestFacts'
  | 'creatureAction'
  | 'creatureLocked'
  | 'creatureOptions'
  | 'creaturePending'
  | 'creatureTab'
  | 'creatureTrapNotes'
  | 'cuttingWindow'
  | 'deaths'
  | 'deathsHidden'
  | 'diceMode'
  | 'dicePreference'
  | 'familiar'
  | 'gearFlow'
  | 'items'
  | 'laptop'
  | 'leaveForm'
  | 'moves'
  | 'myTurn'
  | 'nextTurn'
  | 'offRail'
  | 'offReaction'
  | 'openAttack'
  | 'openCreatureAttack'
  | 'openCreatureReaction'
  | 'openExtraAttack'
  | 'options'
  | 'own'
  | 'ownDown'
  | 'ownPendingRoll'
  | 'ownSlots'
  | 'ownVitals'
  | 'rollCreatureDamage'
  | 'rollPendingDamage'
  | 'sheets'
  | 'spellDetails'
  | 'standUp'
  | 'standUpCreature'
  | 'standardAction'
  | 'stay'
  | 'stayForm'
  | 'takeExtra'
  | 'targeting'
  | 'theatre'
  | 'useFeature'
  | 'useRage'
  | 'waiting'
  | 'wild'
>;

/** What the actions rail holds: a creature's blocks, the death saves, the action tabs, or off turn the reaction. */
@Component({
  selector: 'app-combat-actions',
  imports: [
    ActionGroups,
    BeastTraits,
    CommandedRows,
    CreatureBlock,
    CuttingWordsRow,
    DeathSaves,
    EconomyMark,
    TargetBar,
  ],
  templateUrl: './combat-actions.html',
  styleUrl: './combat-actions.scss',
  changeDetection: ChangeDetectionStrategy.OnPush,
})
export class CombatActions {
  readonly reads = input.required<CombatActionsReads>();
  readonly encounter = input.required<Encounter>();
  protected readonly warlockOf = warlockOf;
  protected readonly ownerRows = ownerRows;

  /** The words of a creature that acts with its owner's bonus action (#874), `null` for any other. */
  protected commandOf(e: Encounter, c: Combatant, locked: string) {
    return c.actsOnOwnerBonus ? commandView(e, c, locked, !!this.reads().acting()) : null;
  }
}
