import type { Encounter } from '../../../../gen/meurpg/play/v1/combat_pb';
import type { TurnOptions } from '../../../../gen/meurpg/rules/v1/rules_pb';
import { type CombatTurnCalls, pastRulesArgs } from '../../../core/combat/combat-client-turn';
import {
  combatSubject,
  RULE_CANCELLED,
  type RuleCancelled,
} from '../../../core/combat/rule-warning';
import type { MasterWarning } from '../../../shared/rule-warning/master-warning';

/** "Disparada": the name of an action of a turn's options; empty when they are not read. */
export function actionName(turn: TurnOptions | undefined, key: string): string {
  const all = [...(turn?.standardActions ?? []), ...(turn?.featureActions ?? [])];
  return all.find((a) => a.action?.key === key)?.action?.namePt ?? '';
}

/** `TakeAction`; a call of the master's past a rule asks first. `args` are the client's own, up to the rules. */
export async function takeWarned(
  warning: MasterWarning,
  turn: Pick<CombatTurnCalls, 'takeAction'>,
  encounter: Encounter,
  name: string,
  args: Parameters<CombatTurnCalls['takeAction']>,
): Promise<Encounter | RuleCancelled> {
  const res = await warning.send(
    () => combatSubject(encounter, args[2], name),
    '',
    (rules) => turn.takeAction(...pastRulesArgs(args, rules)),
  );
  return res === RULE_CANCELLED ? res : res.encounter;
}
