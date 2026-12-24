import { computed, signal } from '@angular/core';

import type { DamageFigureKind } from '../../../../../gen/meurpg/rules/v1/rules_pb';
import {
  asThrown,
  choosable,
  inForce,
  isFlatDamage,
  withFigure,
} from '../../../../core/combat/attack-figures';
import { attackDetail } from '../../../../core/combat/combat-options';
import { isPlayer } from '../../../../core/combat/combat-view';
import type { AttackState } from './attack-state';

/** An opportunity attack, and any reaction, reaches 5 ft: whatever range the weapon has when thrown. */
const REACTION_REACH_FT = 5;

/** The damage figure of the sheet's attack (#1034), the master's alone (an attack of a player has none), and what a
 * flat damage asks. Without a tap nothing is sent, so the server keeps its own choice. */
export class SheetFigure {
  private readonly tapped = signal<DamageFigureKind | null>(null);
  readonly kind = computed(() => this.tapped() ?? inForce(this.s.data.attack));
  /** The chosen target is past the melee reach of a thrown attack. */
  readonly thrown = computed(
    () =>
      this.s.data.targets.find((t) => t.combatantId === this.s.targetId())?.thrownFigure ?? false,
  );
  /** A damage with no die to roll of the master's creature (a stat block's flat figure): the number, else `null`. */
  readonly flat = computed(() => {
    const p = this.s.pending();
    const asked = this.s.stage() === 'damage' && this.mastered();
    return p && asked && isFlatDamage(p) ? p.bonus + p.criticalMax : null;
  });

  constructor(private readonly s: AttackState) {}

  /** The attacker's label, for the strip's name. */
  get who(): string {
    return this.attacker()?.label ?? '';
  }

  /** The attacker's stat block, `''` when it has none. */
  get creatureKey(): string {
    return this.attacker()?.bestiaryCreatureKey ?? '';
  }

  pick(kind: DamageFigureKind): void {
    this.tapped.set(kind);
  }

  /** What rides on the roll; `undefined` for an attack with no figure to choose, or none tapped. */
  sent(): DamageFigureKind | undefined {
    return choosable(this.s.data.attack).length ? (this.tapped() ?? undefined) : undefined;
  }

  /** "Ação · +4 para acertar · 1d10 + 2 cortante · corpo a corpo", with the dice the roll will have. */
  detail(): string {
    const { data } = this.s;
    const attack = asThrown(withFigure(data.attack, this.kind()), this.thrown());
    const none = this.mastered() ? 'sem dano' : '';
    if (data.catchWindowId) {
      return `Reação · ${attackDetail(attack, false, none)}`;
    }
    return data.asReaction
      ? `Reação · ${attackDetail({ ...attack, rangeFt: REACTION_REACH_FT, longRangeFt: 0 }, false, none)}`
      : `${data.useExtraAction ? 'Ação extra' : 'Ação'} · ${attackDetail(attack, false, none)}`;
  }

  /** The master rolls for a creature that is not a player's character, whose screens stay as they are. */
  private mastered(): boolean {
    const attacker = this.attacker();
    return !!this.s.data.master && !(attacker && isPlayer(attacker));
  }

  private attacker() {
    const { data } = this.s;
    return data.state.encounter()?.combatants.find((c) => c.id === data.attackerId);
  }
}

/** The figure among what rides on the roll, only when there is one. */
export const figureOf = (figure: DamageFigureKind | undefined) =>
  figure === undefined ? {} : { figure };
