import type { CastingSpell, CastingTarget } from '../../../gen/meurpg/play/v1/casting_pb';
import { MENDING, type TargetRow } from './cast-out-flow';

/** The creatures of the caster's that Mending mends, as rows: a full one is off, with the server's reason. No other spell has them. */
export function creatureRows(spell: CastingSpell, targets: readonly CastingTarget[]): TargetRow[] {
  if (spell.spell?.key !== MENDING) {
    return [];
  }
  return targets
    .filter((t) => t.creatureId)
    .map((t) => ({
      id: t.creatureId,
      name: t.name,
      npc: false,
      detail: 'Sua criatura',
      enabled: !t.disabledReasonPt,
      reason: t.disabledReasonPt,
      self: false,
    }));
}
