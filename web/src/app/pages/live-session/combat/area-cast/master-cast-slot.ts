import { computed, signal } from '@angular/core';

import type { SpellTargets } from '../../../../../gen/meurpg/play/v1/combat_pb';
import { SpellAreaShape } from '../../../../../gen/meurpg/rules/v1/rules_pb';
import type { SlotRow } from '../../../../core/combat/cast-flow';
import type { SlotRef } from '../../../../core/combat/combat-client-types';
import type { AreaShape } from '../../../../core/combat/spell-area';

/** The SRD areas that grow with the slot (the server's `zonedef` catalog): the turn's options give the size at the spell's
 * own level, and the preview answers with squares, not with the size. */
const GROWING_AREAS: Readonly<Record<string, { level: number; ftPerLevel: number }>> = {
  'spell:fog-cloud': { level: 1, ftPerLevel: 20 },
};

/** What the slot needs of the dialog's data. */
interface CastSlotData {
  readonly spellKey: string;
  readonly level: number;
  readonly slot: SlotRef | null;
  readonly slotRows?: readonly SlotRow[];
  readonly targets: Pick<SpellTargets, 'areaShape' | 'areaSizeFt' | 'areaWidthFt'>;
}

/** The slot an NPC's area spell is cast with, among the NPC's own, and the area at its level. */
export class MasterCastSlot {
  readonly rows: readonly SlotRow[];
  readonly chosen;
  readonly row = computed(() => {
    const s = this.chosen();
    return this.rows.find((r) => r.enabled && r.level === s?.level && r.pact === s?.pact) ?? null;
  });
  readonly area = computed<AreaShape>(() => {
    const { spellKey, level, targets } = this.data;
    const grows = GROWING_AREAS[spellKey];
    const above = grows ? Math.max((this.chosen()?.level ?? level) - grows.level, 0) : 0;
    return {
      shape: targets.areaShape ?? SpellAreaShape.UNSPECIFIED,
      sizeFt: targets.areaSizeFt + (grows?.ftPerLevel ?? 0) * above,
      widthFt: targets.areaWidthFt,
    };
  });

  constructor(private readonly data: CastSlotData) {
    this.rows = data.slotRows ?? [];
    this.chosen = signal(data.slot);
  }

  pick(row: SlotRow): void {
    this.chosen.set({ level: row.level, pact: row.pact });
  }
}
