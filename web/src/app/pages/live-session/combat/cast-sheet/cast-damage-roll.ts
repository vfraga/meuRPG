import { ChangeDetectionStrategy, Component, computed, input, model, output } from '@angular/core';

import { type TypedField, typedBonusLine } from '../../../../core/combat/typed-fields';
import { MultiRoll } from '../../../../shared/multi-roll/multi-roll';
import { RollPicker } from '../../../../shared/roll-picker/roll-picker';
import type { nextRollOf } from './cast-result-view';

/** The damage step of the cast sheet: what is rolled next and how, "Rolar no app" or the physical dice typed. A damage
 * with a dice part beside its own asks a sum for each field (`typed_parts`), any other one sum (`typed_sum`). */
@Component({
  changeDetection: ChangeDetectionStrategy.OnPush,
  selector: 'app-cast-damage-roll',
  imports: [MultiRoll, RollPicker],
  templateUrl: './cast-damage-roll.html',
  styleUrl: './cast-damage-roll.scss',
})
export class CastDamageRoll {
  readonly roll = input.required<NonNullable<ReturnType<typeof nextRollOf>>>();
  /** The fields of the parts; empty when one sum is typed. */
  readonly fields = input.required<readonly TypedField[]>();
  /** The fixed numbers of the parts, which are not typed. */
  readonly flat = input.required<number>();
  readonly canApp = input.required<boolean>();
  readonly canType = input.required<boolean>();
  readonly preferApp = input.required<boolean>();
  readonly busy = input.required<boolean>();
  readonly typing = model(false);

  readonly app = output<void>();
  readonly typed = output<number>();
  readonly typedParts = output<number[]>();

  /** "Sem o + 1: o app soma o bônus.", beside the fields of the parts. */
  protected readonly note = computed(() => typedBonusLine(this.flat()));
  protected readonly appLabel = computed(() => {
    const r = this.roll();
    return r.count > 1 ? 'Rolar o dano no app' : `Rolar ${r.name} no app`;
  });
}
