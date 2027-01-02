import { type Encounter, SaveOutcome, type SpellCast } from '../../../gen/meurpg/play/v1/combat_pb';
import { LastingEffectOutcome } from '../../../gen/meurpg/play/v1/lasting_effects_pb';
import { conditionTags, listNames } from './conditions';

/**
 * The condition each failed save of a cast gave, as the line of its result (#1934), by combatant id. The master reads it
 * from the target's effects of this spell and caster; a player from the conditions the target has now and had not before
 * the cast, so what the player cannot read is not named.
 */
export function castConditions(
  cast: SpellCast,
  before: Encounter | null,
  after: Encounter,
  casterId: string,
  master: boolean,
): ReadonlyMap<string, string> {
  const out = new Map<string, string>();
  for (const t of cast.targets) {
    const now = after.combatants.find((c) => c.id === t.combatantId);
    if (
      !now ||
      t.save?.outcome !== SaveOutcome.FAILED ||
      t.lastingEffect !== LastingEffectOutcome.APPLIED
    ) {
      continue;
    }
    const then = before?.combatants.find((c) => c.id === t.combatantId);
    const had = then && conditionTags(then);
    const names = master
      ? now.effects
          .filter((e) => e.sourceKey === cast.spellKey && e.casterId === casterId)
          .flatMap((e) => e.conditionNamesPt)
      : had
        ? conditionTags(now).filter((n) => !had.includes(n))
        : [];
    const unique = [...new Set(names)];
    if (unique.length > 0) {
      const word = unique.length === 1 ? 'Condição' : 'Condições';
      out.set(t.combatantId, `${word} ${listNames(unique)}.`);
    }
  }
  return out;
}

/** A row of a cast's result with the line of the condition its failed save gave, when there is one. */
export function withCondition<R extends { readonly id: string; readonly lines: readonly string[] }>(
  row: R,
  conditions: ReadonlyMap<string, string>,
): R {
  const line = conditions.get(row.id);
  return line ? { ...row, lines: [...row.lines, line] } : row;
}
