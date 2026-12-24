import { type Signal, type WritableSignal, computed, linkedSignal } from '@angular/core';

import type { CastingSpell, CastingTarget } from '../../../../gen/meurpg/play/v1/casting_pb';
import { pickedWeapon, weaponLine } from '../../../core/combat/weapon-choice';

/** The weapon asked by the sheet outside a combat for a spell cast on one (Magic Weapon). */
export class CastOutWeapon {
  /** The weapon picked; a new spell or a new bearer asks again. */
  private readonly value: WritableSignal<string>;
  /** The server lists a bonus at each slot only for a spell cast on a weapon. */
  readonly asks = computed(() => !!this.spell()?.weaponBonuses.length);
  private readonly bearer = computed(() =>
    this.targets().find((t) => t.characterId === this.chosen()[0]),
  );
  readonly bearerId = computed(() => this.bearer()?.characterId ?? '');
  readonly choices = computed(() => (this.asks() ? (this.bearer()?.weaponChoices ?? []) : []));
  private readonly picked = computed(() => pickedWeapon(this.choices(), this.value()));
  /** The weapon the cast sends; `''` when none is chosen. */
  readonly key = computed(() => this.picked()?.key ?? '');
  readonly line = computed(() =>
    weaponLine(
      this.picked(),
      this.bearer()?.name ?? '',
      this.spell()?.weaponBonuses ?? [],
      this.level(),
    ),
  );

  constructor(
    private readonly spell: Signal<CastingSpell | null>,
    private readonly targets: Signal<readonly CastingTarget[]>,
    private readonly chosen: Signal<readonly string[]>,
    private readonly level: Signal<number>,
  ) {
    const asked = computed(() => `${this.spell()?.spell?.key} ${this.chosen()[0]}`);
    this.value = linkedSignal({ source: asked, computation: () => '' });
  }

  pick(key: string): void {
    this.value.set(key);
  }
}
