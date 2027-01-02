import { DiceMode, DicePreference } from '../../../../../gen/meurpg/campaigns/v1/campaigns_pb';
import type { Encounter, ReactionWindow } from '../../../../../gen/meurpg/play/v1/combat_pb';
import type { CombatClient } from '../../../../core/combat/combat-client';
import type { CombatState } from '../../../../core/combat/combat-state';
import type { RollAnimator } from '../../../../shared/roll-overlay/roll-animator';
import { ReleaseResult, type ReleaseRolled } from '../readied-window-sheet/release-result';
import type { MasterReleasePicked } from './master-release-picked';

/** What the result of a step is made from: the window, what was picked, the combat now and what was rolled. */
export function masterResult(of: {
  readonly window: ReactionWindow;
  readonly picked: MasterReleasePicked;
  readonly encounter: Encounter;
  readonly rolled: ReleaseRolled;
  readonly campaignId: string;
  readonly state: CombatState;
  readonly api: CombatClient;
  readonly animator: RollAnimator;
}): ReleaseResult {
  const { window, picked, encounter, rolled, campaignId, state, api, animator } = of;
  // A spell at more than one creature has no single name.
  const aimed = [...new Set(rolled.cast?.targets.map((t) => t.combatantId))];
  const chosen = [...new Set(picked.pick.chosen)];
  const named =
    aimed.length > 1 ? '' : (aimed[0] ?? picked.target ?? (chosen.length === 1 ? chosen[0] : ''));
  return new ReleaseResult({
    campaignId,
    encounterId: encounter.id,
    round: encounter.round,
    attackerId: window.reactorId,
    actionKey: picked.readied.actionKey,
    name: picked.readied.actionNamePt,
    targetLabel: encounter.combatants.find((c) => c.id === named)?.label ?? '',
    rolled,
    master: true,
    kind: picked.readied.kind,
    diceMode: DiceMode.PLAYERS_CHOOSE,
    preference: DicePreference.APP,
    state,
    canApp: true,
    api,
    animator,
  });
}
