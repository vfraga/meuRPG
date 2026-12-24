import type {
  Combatant,
  Encounter,
  GetTurnOptionsResponse,
} from '../../../../gen/meurpg/play/v1/combat_pb';
import type { CombatCalls } from '../../../core/combat/combat-calls';
import type { CombatClient } from '../../../core/combat/combat-client';
import type { CombatState } from '../../../core/combat/combat-state';

/** What `MoveFlow` reads from the screen it serves. */
export interface MoveFlowContext {
  readonly api: Pick<CombatClient, 'moves'> & Partial<Pick<CombatClient, 'attacks'>>;
  readonly calls: Pick<CombatCalls, 'busy' | 'error' | 'refreshAfter'>;
  readonly campaignId: () => string;
  readonly encounter: () => Encounter | null;
  readonly state: () => CombatState;
  readonly own: () => Combatant | null;
  readonly isMaster: () => boolean;
  readonly active: () => boolean;
  /** The combat is played without a map: moving is "Gastar movimento", a sheet that asks how far. */
  readonly theatre: () => boolean;
  /** The player's `GetTurnOptions` and each creature's, for the jumps a mover has. */
  readonly options: () => GetTurnOptionsResponse | null;
  readonly creatureOptions: () => ReadonlyMap<string, GetTurnOptionsResponse>;
  /** Spends a standard action of a combatant of the player's (the "Mover" page's Disengage). */
  readonly takeAction: (id: string, key: string) => Promise<boolean>;
  /** "Gastar movimento": the sheet for the player's character (no id) or one of their creatures. */
  readonly openSpend: (id?: string) => void;
  /** Shows the readied window again (the player went back from the map of a release). */
  readonly reopenWindow?: (windowId: string) => void;
}
