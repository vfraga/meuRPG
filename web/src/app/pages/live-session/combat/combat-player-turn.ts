import { ChangeDetectionStrategy, Component, computed, input } from '@angular/core';
import type { Encounter } from '../../../../gen/meurpg/play/v1/combat_pb';
import { ownCombatant } from '../../../core/combat/combat-view';
import { owedDamages } from '../../../core/combat/owed-damage';
import { HitRiderCard } from './hit-rider/hit-rider-card';
import { CreatureHero } from './creature-turn/creature-hero';
import type { CombatViewReads } from './combat-view-reads';
import { MineTabs } from './mine-tabs/mine-tabs';
import { RageQuestion } from './rage-end/rage-question';
import { OwedDamages } from './turn-panel/owed-damages';
import { TurnPanel } from './turn-panel/turn-panel';

/** What `CombatPlayerTurn` reads of the view and the actions it calls. */
export type CombatPlayerTurnReads = Pick<
  CombatViewReads,
  | 'answerRider'
  | 'featureRiders'
  | 'armorClass'
  | 'attacksLeft'
  | 'attacksPerAction'
  | 'busy'
  | 'campaignId'
  | 'contestFacts'
  | 'creatureLocked'
  | 'creaturePending'
  | 'creatureOptions'
  | 'creatureTab'
  | 'cuttingWindow'
  | 'endTab'
  | 'laptop'
  | 'moves'
  | 'nextTurn'
  | 'ownDown'
  | 'own'
  | 'myTurn'
  | 'jointOthers'
  | 'notices'
  | 'openOpportunity'
  | 'opportunities'
  | 'options'
  | 'orderBelow'
  | 'ownConcentration'
  | 'ownHitPoints'
  | 'ownMaxHp'
  | 'ownSlots'
  | 'ownVitals'
  | 'partAsking'
  | 'rage'
  | 'state'
  | 'rollOwed'
  | 'showTabs'
  | 'stickyTurn'
  | 'stillToMake'
  | 'tab'
  | 'tabId'
  | 'tabs'
  | 'theatre'
  | 'trapNote'
  | 'turn'
  | 'turnAlert'
  | 'waiting'
  | 'turnKey'
  | 'creatureAttacksLeft'
  | 'surprisedCreatures'
>;

/** The player's turn: the rage question, the hit riders, and the card (the tabs, a creature's page or the turn panel). */
@Component({
  selector: 'app-combat-player-turn',
  imports: [CreatureHero, HitRiderCard, MineTabs, OwedDamages, RageQuestion, TurnPanel],
  templateUrl: './combat-player-turn.html',
  styleUrl: './combat-player-turn.scss',
  changeDetection: ChangeDetectionStrategy.OnPush,
})
export class CombatPlayerTurn {
  readonly reads = input.required<CombatPlayerTurnReads>();
  readonly encounter = input.required<Encounter>();

  protected readonly own = computed(() => ownCombatant(this.encounter()));
  /** The damages the open creature tab's own banners already say. */
  private readonly said = computed(() => {
    const r = this.reads();
    return (r.creatureTab()?.members ?? []).flatMap((m) => {
      const damage = r.creaturePending(m.id);
      return damage ? [{ damage, creature: m.label }] : [];
    });
  });
  protected readonly bannered = computed(() => this.said().map((s) => s.creature));
  /** With a creature's tab open: every other damage of the player's that waits. */
  protected readonly tabOwed = computed(() => {
    const r = this.reads();
    const said = new Set(this.said().map((s) => s.damage.id));
    return owedDamages(this.encounter(), r.options(), r.creatureOptions.data(), said);
  });
}
