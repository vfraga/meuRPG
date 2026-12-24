import type { Encounter } from '../../../../gen/meurpg/play/v1/combat_pb';
import type { MasterRule } from '../../../../gen/meurpg/play/v1/rule_warning_pb';
import type { CombatClient } from '../../../core/combat/combat-client';
import type { SpendJump, SpendResult } from '../../../core/combat/combat-client-types';
import type { CombatState } from '../../../core/combat/combat-state';
import {
  combatSubject,
  RULE_CANCELLED,
  type RuleCancelled,
} from '../../../core/combat/rule-warning';
import type { MasterWarning } from '../../../shared/rule-warning/master-warning';

/**
 * The master's calls on a creature that acts with its owner's bonus action (#874): a spent bonus action or a distance
 * past the command's comes back as a warning, and "Fazer mesmo assim" sends the call again with its rules. Any other
 * combatant's call goes as it always did.
 */

const commanded = (e: Encounter | null, id: string): boolean =>
  !!e?.combatants.find((c) => c.id === id)?.actsOnOwnerBonus;

export function standUpWarned(
  warning: MasterWarning,
  moves: Pick<CombatClient['moves'], 'standUp'>,
  campaignId: string,
  e: Encounter,
  id: string,
): Promise<Encounter | RuleCancelled> {
  if (!commanded(e, id)) {
    return moves.standUp(campaignId, e.id, id);
  }
  return warning.send(
    () => combatSubject(e, id, 'Levantar-se'),
    '',
    (rules) => moves.standUp(campaignId, e.id, id, rules),
  );
}

export async function textActionWarned(
  warning: MasterWarning,
  casts: Pick<CombatClient['casts'], 'useCreatureAction'>,
  campaignId: string,
  e: Encounter,
  id: string,
  key: string,
  name: string,
): Promise<Encounter | RuleCancelled> {
  const send = (rules: MasterRule[] | undefined) =>
    casts.useCreatureAction(campaignId, e.id, id, key, [], null, rules);
  const res = await warning.send(() => combatSubject(e, id, name), '', send);
  return res === RULE_CANCELLED ? res : res.encounter;
}

export function spendWarned(
  warning: MasterWarning,
  moves: Pick<CombatClient['moves'], 'spendMovement'>,
  at: {
    readonly campaignId: string;
    readonly encounterId: string;
    readonly combatantId: string;
    readonly state: CombatState;
  },
  spend: { readonly distanceFt: number; readonly key: string; readonly jump?: SpendJump },
): Promise<SpendResult | RuleCancelled> {
  const send = (rules: MasterRule[] | undefined, key: string) =>
    moves.spendMovement(
      at.campaignId,
      at.encounterId,
      at.combatantId,
      spend.distanceFt,
      key,
      spend.jump,
      ...(rules ? [rules] : []),
    );
  const e = at.state.encounter();
  if (!commanded(e, at.combatantId)) {
    return send(undefined, spend.key);
  }
  return warning.send(() => combatSubject(e, at.combatantId, 'Gastar movimento'), spend.key, send);
}
