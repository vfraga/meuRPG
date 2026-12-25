import type { CombatClient } from '../../core/combat/combat-client';
import type { SlotRef } from '../../core/combat/combat-client-types';
import { combatSubject, RULE_CANCELLED, type RuleCancelled } from '../../core/combat/rule-warning';
import { summonResult } from '../../core/combat/summon-result';
import { resultTitleOf } from './summon-views';
import type { SummonSpellOptions } from '../../../gen/meurpg/characters/v1/characters_pb';
import type { CombatState } from '../../core/combat/combat-state';
import type { MasterWarning } from '../rule-warning/master-warning';

/** What the summon sheet sends to `CastSpell` in a combat. */
export interface SummonCombatCast {
  readonly campaignId: string;
  readonly combat: {
    readonly encounterId: string;
    readonly casterId: string;
    readonly state: CombatState;
  };
  readonly spell: SummonSpellOptions;
  readonly slot: SlotRef | null;
  /** The typed face of the group's initiative die; `null` for the app's roll. */
  readonly face: number | null;
  readonly summon: {
    readonly option: number;
    readonly creatureKeys: readonly string[];
    readonly names: readonly string[];
  };
  readonly key: string;
  /** Wraps the request: the sheet keeps the combat from before it (`SummonWaiting.send`). */
  readonly send: <T>(
    key: string,
    send: () => Promise<T | RuleCancelled>,
  ) => Promise<T | RuleCancelled>;
}

/**
 * `CastSpell` of a summoning spell; a cast of the master's past a rule asks first. The page's combat takes the answer's,
 * and what entered comes back; `null` when the master gave up at the warning.
 */
export async function castSummonInCombat(
  warning: MasterWarning,
  casts: CombatClient['casts'],
  cast: SummonCombatCast,
): Promise<(ReturnType<typeof summonResult> & { readonly title: string }) | null> {
  const { spell, combat, face, slot } = cast;
  const res = await cast.send(cast.key, () =>
    warning.send(
      () => combatSubject(combat.state.encounter(), combat.casterId, spell.namePt),
      cast.key,
      (confirmedRules, key) =>
        casts.castSpell(
          cast.campaignId,
          combat.encounterId,
          combat.casterId,
          spell.spellKey,
          slot ? { level: slot.level, pact: slot.pact } : null,
          [],
          face === null ? { inApp: true } : { face },
          key,
          cast.summon,
          '',
          undefined,
          [],
          {
            ...(spell.grantedBy ? { grantedBy: spell.grantedBy } : {}),
            ...(confirmedRules ? { confirmedRules } : {}),
          },
        ),
    ),
  );
  if (res === RULE_CANCELLED) {
    return null;
  }
  combat.state.apply(res.encounter);
  const made = summonResult(res.encounter, res.summoned);
  return { ...made, title: resultTitleOf(made.creatures) };
}
