import type { DiceMode, DicePreference } from '../../../../../gen/meurpg/campaigns/v1/campaigns_pb';
import type {
  HeldRollOffer,
  ManeuverDieOption,
  PendingDamage,
  TargetInReach,
} from '../../../../../gen/meurpg/play/v1/combat_pb';
import type {
  Attack,
  BonusAttackRule,
  PowerAttackOption,
} from '../../../../../gen/meurpg/rules/v1/rules_pb';
import type { CombatState } from '../../../../core/combat/combat-state';
import type { OrderSpend } from '../../../../core/combat/commanded-words';

/** What the page hands the attack sheet. */
export interface AttackSheetData {
  readonly campaignId: string;
  readonly encounterId: string;
  readonly attackerId: string;
  /** The attacker left the fight: the sheet, opened at its damage, has no numbers of its attack to show. */
  readonly attackerGone?: boolean;
  readonly round: number;
  readonly attack: Attack;
  /** The magic bonus of the player's weapon the attack numbers include now; absent for none. */
  readonly bonus?: number;
  /** The attack's targets from `GetTurnOptions`, in turn order. */
  readonly targets: readonly TargetInReach[];
  /** The weapon attack of the extra action an effect gives (Velocidade): it spends that action, not the Attack action. */
  readonly useExtraAction?: boolean;
  readonly diceMode: DiceMode;
  readonly preference: DicePreference;
  /** Where each answer's combat goes (the page's copy of the combat). */
  readonly state: CombatState;
  /** An opportunity attack: a melee attack off turn that spends the reaction
   * instead of the action (`RollAttack.as_reaction`). */
  readonly asReaction?: boolean;
  /** The attack of a commanded creature: what it spends, decided as the sheet opens. */
  readonly order?: OrderSpend;
  /** The attack of the chain's familiar, given up by its warlock: it spends the familiar's reaction and is no
   * opportunity attack, so it keeps its own reach and range and the server's word on each target. */
  readonly givenUpAttack?: boolean;
  /** The master rolls it (for an NPC): any roll mode, with no need to ask. */
  readonly master?: boolean;
  /** Extra Attack: how many attacks of the Attack action remain before this
   * one, and how many it makes. */
  readonly attacksLeft?: number;
  readonly attacksPerAction?: number;
  /** A bonus action attack (off hand, Artes Marciais, Rajada de Golpes): it
   * spends the bonus action, not the action; a Rajada de Golpes strike counts
   * down the `bonusAttacksLeft` the options had. */
  readonly bonusRule?: BonusAttackRule;
  readonly bonusAttacksLeft?: number;
  /** A cantrip with several beams (Eldritch Blast): how many were still to fire before this one. */
  readonly beamsLeft?: number;
  /** The master's legendary attack: the option it is made with (`RollAttack.legendary_option`) and the words the
   * sheet wears: "Cauda · ação lendária" over "Dragão vermelho adulto · custa 1 de 2 restantes". The attack spends the
   * option's cost in legendary actions and nothing of the creature's own turn. */
  readonly legendary?: {
    readonly option: string;
    readonly title: string;
    readonly subtitle: string;
    /** What the option costs, in legendary actions, and who it is spent for: the done note says it. */
    readonly cost: number;
    readonly label: string;
  };
  /** The creature the player tapped on the map (C7-04): the sheet opens at the roll, with it named and "Trocar" to go back to the list. */
  readonly target?: string;
  /** The answer to an opportunity offer (E9-13): the target is the mover (so the
   * sheet starts at "Rolar"), the reach is not checked (the attack comes right
   * before it leaves), and the roll names the offer. `byMaster` when the master
   * rolls it for an NPC. */
  readonly opportunity?: {
    readonly offerId: string;
    readonly targetId: string;
    readonly targetLabel: string;
    readonly byMaster: boolean;
  };
  /** A hit whose damage was never rolled (the sheet was closed): the sheet
   * opens at "Dano" with it. */
  readonly resume?: { readonly pending: PendingDamage; readonly targetLabel: string };
  /** A roll held for a question (the player left the sheet, or read the screen again): the sheet opens at the question,
   * the halfling's Lucky ("Tirou 1: rolar de novo?") or the Bardic Inspiration die, with the d20 that was rolled. */
  readonly held?: { readonly offer: HeldRollOffer; readonly targetLabel: string };
  /** A roll of this sheet was held for a question (Lucky or Bardic Inspiration): the page learns the hold, so it does not
   * open the question a second time. */
  readonly onHeld?: (holdId: string) => void;
  /** The weapon-attack table dice (Golpe Certeiro) a player's character may add to this roll, with the uses left. Set only
   * for a weapon attack made by the player (never the master's roll, a spell attack or the monk's throw back); which dice
   * exist, and none for an NPC or a creature, is the server's list in `GetTurnOptions`. */
  readonly maneuverDice?: readonly ManeuverDieOption[];
  /** The power attack trades the weapon line lists (`AttackOption.power_attacks`): the "Troca do talento" of the roll step.
   * None for a spell, an NPC or the monk's throw back; which trades exist is the server's list. */
  readonly powerAttacks?: readonly PowerAttackOption[];
  /** The monk's throw back after Defletir Projéteis: the reaction window that caught the missile
   * (`RollAttack.catch_window_id`). It is part of the same reaction, so it asks nothing more. */
  readonly catchWindowId?: string;
}
