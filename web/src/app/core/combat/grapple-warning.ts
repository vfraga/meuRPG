import type { Encounter, GetTurnOptionsResponse } from '../../../gen/meurpg/play/v1/combat_pb';
import { MasterRule, type MasterRuleBreak } from '../../../gen/meurpg/play/v1/rule_warning_pb';
import { listWithE } from '../creatures/bestiary-format';
import { CREATURE_SIZES } from '../creatures/creature-types';

// The words of the two warnings of a creature's grapple (#1476): too big for the attack, and a creature already held.

/** The line of a break of the two rules: `null` for any other rule. `name` is the target's. */
export function grappleLine(
  b: MasterRuleBreak,
  name: string,
  nameOf: (id: string) => string | undefined,
): { left: string; right: string } | null {
  switch (b.rule) {
    case MasterRule.ATTACK_GRAPPLE_SIZE:
      return { left: name, right: sizeUpTo(b.maxSize) };
    case MasterRule.ATTACK_ALREADY_HOLDS:
      return { left: heldNames(b.heldIds, nameOf), right: '' };
    default:
      return null;
  }
}

/** "só até Médio": the biggest size the attack takes (the SRD's word, "Medium"); '' for a word that is not a size. */
function sizeUpTo(maxSize: string): string {
  const size = CREATURE_SIZES.find((s) => s.value === maxSize.toLowerCase());
  return size ? `só até ${size.label}` : '';
}

/** "Vex e Brisa": who is held, by the names the screen knows. */
function heldNames(heldIds: readonly string[], nameOf: (id: string) => string | undefined): string {
  return listWithE(heldIds.map((id) => nameOf(id) ?? '').filter(Boolean));
}

/** "Já segura Vex com este ataque", when the attack takes no other creature and the target is not one it holds. */
export function holdingLine(
  options: GetTurnOptionsResponse | null,
  attackKey: string,
  targetId: string | undefined,
  encounter: Pick<Encounter, 'combatants'> | undefined,
): string {
  const held = options?.attackTargets.find((t) => t.attackKey === attackKey)?.heldIds ?? [];
  if (!targetId || held.includes(targetId)) {
    return '';
  }
  const names = heldNames(held, (id) => encounter?.combatants.find((c) => c.id === id)?.label);
  return names ? `Já segura ${names} com este ataque` : '';
}
