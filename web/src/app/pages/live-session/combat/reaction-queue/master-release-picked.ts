import type {
  GetTurnOptionsResponse,
  ReadiedAction,
} from '../../../../../gen/meurpg/play/v1/combat_pb';
import type { SpellDetails } from '../../../../../gen/meurpg/rules/v1/rules_pb';
import type { ReleasePick, ReleasePlan } from '../../../../core/combat/readied-release';

/** What the list of creatures of the row held when the master asked to use the readied action. */
export interface MasterReleasePicked {
  readonly readied: ReadiedAction;
  readonly options: GetTurnOptionsResponse | null;
  readonly plan: ReleasePlan | null;
  readonly pick: ReleasePick;
  readonly target: string | null;
  readonly details: SpellDetails | null;
}
