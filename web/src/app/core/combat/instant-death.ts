import type { InstantDeath } from '../../../gen/meurpg/play/v1/combat_pb';

/** What the "Morte instantânea" mark says: the damage left over and the hit point maximum it reaches. */
export interface InstantDeathMark {
  readonly left: number;
  readonly max: number;
}

/**
 * The mark of a damage about to be applied (RN-03), from what the server says of it (`instant_death`, the master's
 * only): `amount` is what "Aplicar" will apply. `null` when the server sent nothing or the amount stays under the
 * one that kills outright.
 */
export function instantDeathMark(
  death: Pick<InstantDeath, 'fromAmount' | 'hitPointsMax'> | undefined,
  amount: number,
): InstantDeathMark | null {
  if (!death || amount < death.fromAmount) {
    return null;
  }
  return { left: amount - death.fromAmount + death.hitPointsMax, max: death.hitPointsMax };
}
