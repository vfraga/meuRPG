import { computed } from '@angular/core';

import type { CastTargetRow } from '../../../../core/combat/cast-flow';
import {
  NO_WEAPON,
  NO_WEAPON_NEAR,
  WEAPON_MISSING,
  pickedWeapon,
  weaponLine,
  weaponWhy,
} from '../../../../core/combat/weapon-choice';
import type { CastState } from './cast-state';

/** What the cast sheet asks of a spell cast on a weapon; nothing changes for any other spell. */
export class CastWeapon {
  /** The server lists a bonus at each slot only for a spell cast on a weapon. */
  readonly asks: boolean;
  private readonly bearer = computed(() =>
    this.s.data.targets?.targets.find((t) => t.combatantId === this.s.chosen()[0]),
  );
  readonly bearerId = computed(() => this.bearer()?.combatantId ?? '');
  readonly choices = computed(() => (this.asks ? (this.bearer()?.weaponChoices ?? []) : []));
  private readonly weapon = computed(() => pickedWeapon(this.choices(), this.s.weapon()));
  /** The weapon the cast sends; `''` when none is chosen. */
  readonly key = computed(() => this.weapon()?.key ?? '');
  readonly line = computed(() =>
    weaponLine(
      this.weapon(),
      this.bearer()?.label ?? '',
      this.s.data.targets?.weaponBonuses ?? [],
      this.s.slotLevel(),
    ),
  );
  readonly missing = computed(() => (this.asks && !this.key() ? WEAPON_MISSING : ''));
  constructor(private readonly s: CastState) {
    this.asks = !!s.data.targets?.weaponBonuses.length;
  }

  /** The rows with the ones that cannot bear the spell off, after today's reasons (too far, cover); none at all, with its
   * sentence, when somebody is in reach and no weapon of theirs can take it. */
  list(rows: readonly CastTargetRow[]): { rows: readonly CastTargetRow[]; empty: string } {
    if (!this.asks) {
      return { rows, empty: '' };
    }
    const { data } = this.s;
    const why = weaponWhy(
      data.targets,
      () => data.state.encounter()?.combatants ?? [],
      !!data.master,
    );
    const reach = rows.filter((r) => !r.blocked);
    if (reach.length > 0 && reach.every((r) => why(r.id) === NO_WEAPON)) {
      return { rows: [], empty: NO_WEAPON_NEAR };
    }
    // What the server refuses to the master too is no warning.
    const off = (r: CastTargetRow) => {
      const blocked = r.blocked || why(r.id);
      return blocked ? { ...r, blocked, warn: undefined } : r;
    };
    return { rows: rows.map(off), empty: '' };
  }
}
