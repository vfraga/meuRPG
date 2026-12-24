import type { Injector } from '@angular/core';

import type { CombatClient } from '../../../../core/combat/combat-client';
import type { AnswerResult, ReactionAnswer } from '../../../../core/combat/combat-client-types';
import type { CombatState } from '../../../../core/combat/combat-state';
import type { SpellCatalog } from '../../../../core/combat/spell-catalog';
import type { RollAnimator } from '../../../../shared/roll-overlay/roll-animator';
import type { MasterWarning } from '../../../../shared/rule-warning/master-warning';

/** What one step needs of the screen that opened it. */
export interface MasterReleaseHost {
  readonly campaignId: string;
  readonly state: CombatState;
  readonly api: CombatClient;
  readonly catalog: SpellCatalog;
  readonly warning: MasterWarning;
  readonly animator: RollAnimator;
  readonly injector: Injector;
  /** The answer went through: what the live region says of it. */
  readonly answered: (
    answer: ReactionAnswer,
    result: NonNullable<AnswerResult['result']>['result'] | undefined,
  ) => void;
  /** The answer went through and its roll waits: what the live region says in the place of that. */
  readonly waits: (text: string) => void;
  /** The answer went through and nothing was rolled: the step has nothing to show. */
  readonly nothing: () => void;
}
