import type { DiceMode, DicePreference } from '../../../../../gen/meurpg/campaigns/v1/campaigns_pb';
import type { ReactionWindow, ReadiedAction } from '../../../../../gen/meurpg/play/v1/combat_pb';
import type { ReleaseAsking } from '../../../../core/combat/release-question';
import type { CombatState } from '../../../../core/combat/combat-state';
import type { ReleasePlan } from '../../../../core/combat/readied-release';

/** What the page hands the prompt of a readied action's window. */
export interface ReadiedWindowSheetData {
  readonly campaignId: string;
  readonly encounterId: string;
  readonly window: ReactionWindow;
  readonly round: number;
  /** The row the window answers (`Combatant.readied` of its reactor); `undefined` when the caller cannot read it. */
  readonly readied: ReadiedAction | undefined;
  readonly reactorLabel: string;
  readonly state: CombatState;
  /**
   * "Soltar no mapa" (a held spell that needs the map) and "Mover agora" (a held move): the sheet closes and this opens the map for
   * the release, with the plan the options gave for the spell (`null` for a move). Absent where the map cannot open.
   */
  readonly toMap?: (plan: ReleasePlan | null) => void;
  /** The table's dice and the player's own preference, as the reaction sheet has them: at a table where the dice are typed the use of a held attack (its rays too) or pool spell has a second step (#938). */
  readonly diceMode: DiceMode;
  readonly preference: DicePreference;
  /** The release's roll waits for a question this sheet asks: the page does not open the attack sheet at it. */
  readonly onHeld?: (holdId: string) => void;
  /** Shared with the page, which opens the attack sheet at a question that is not of this release. */
  readonly asking?: ReleaseAsking;
}
