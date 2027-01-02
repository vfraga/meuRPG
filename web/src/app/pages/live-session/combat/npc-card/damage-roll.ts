import { ChangeDetectionStrategy, Component, computed, input, model, output } from '@angular/core';

import type { PendingDamage } from '../../../../../gen/meurpg/play/v1/combat_pb';
import { type SecondChoice, cantripNames } from '../../../../core/combat/second-creature';
import type { TypedField } from '../../../../core/combat/typed-fields';
import { MultiRoll, type RollField } from '../../../../shared/multi-roll/multi-roll';
import { RollPicker } from '../../../../shared/roll-picker/roll-picker';
import { SecondQuestion } from '../second-question/second-question';

/** What the card says of the dice of a damage still to roll. */
export interface DamageRollForm {
  readonly p: PendingDamage;
  readonly target: string;
  readonly range: { readonly min: number; readonly max: number };
  readonly modifier: number;
  readonly fixedText: string;
  readonly label: string;
  readonly typedHint: string;
  /** A critical hit's line: what to roll under the table's rule. */
  readonly crit: string;
  /** "Dano total" and "Rolar dano", or the words of a healing. */
  readonly totalNote: string;
  readonly rollWord: string;
  /** The typed fields of the parts, none when only the damage's own dice are rolled; the fixed number beside them and its line. */
  readonly fields: readonly TypedField[];
  readonly partsFlat: number;
  readonly partsNote: string;
}

/** The roll of an NPC's damage from the master's list, typed part by part when a part beside its own has dice; with a
 * second creature to pick, the same question the attacker's sheet asks comes first (#868). */
@Component({
  selector: 'app-damage-roll',
  changeDetection: ChangeDetectionStrategy.OnPush,
  imports: [MultiRoll, RollPicker, SecondQuestion],
  template: `
    @if (it().crit && typing()) {
      <p class="dmg__crit" data-testid="critical-hint">{{ it().crit }}</p>
    }
    @if (second().asks() || it().fields.length > 0) {
      @if (second().asks()) {
        <app-second-question [second]="second()" [target]="it().target" />
      }
      <app-multi-roll
        [fields]="fields()"
        [canType]="true"
        [modifier]="flat()"
        [totalNote]="it().totalNote"
        [note]="second().note(flat(), it().target, it().fields.length ? it().partsNote : '')"
        [(typing)]="typing"
        [appLabel]="second().asks() ? 'Rolar dano no app' : it().rollWord"
        [outlined]="true"
        [typeLink]="second().asks()"
        [wide]="it().fields.length > 0"
        [busy]="busy()"
        [reason]="second().reason()"
        [reasonId]="second().lineId(whyId())"
        [blocked]="second().missing()"
        [describedBy]="second().describedBy(whyId())"
        (app)="app.emit()"
        (typed)="send($event)"
      />
    } @else {
      <app-roll-picker
        [canType]="true"
        [outlined]="true"
        [min]="it().range.min"
        [max]="it().range.max"
        [modifier]="it().modifier"
        [fixedText]="it().fixedText"
        [(typing)]="typing"
        [label]="it().label"
        [hint]="it().typedHint"
        [totalNote]="it().totalNote"
        [appLabel]="it().rollWord"
        [busy]="busy()"
        (app)="app.emit()"
        (typed)="typed.emit({ sums: [$event] })"
      />
    }
  `,
  styles: `
    :host {
      display: contents;
    }

    .dmg__crit {
      margin: 0 0 var(--mr-space-2);
      font-size: var(--mr-font-15);
      line-height: 20px;
      font-weight: 700;
    }
  `,
})
export class DamageRoll {
  readonly it = input.required<DamageRollForm>();
  readonly second = input.required<SecondChoice>();
  readonly busy = input(false);
  readonly typing = model(false);
  readonly app = output<void>();
  /** The hit's sums (one, or one for each part) and the second creature's. */
  readonly typed = output<{ sums: number[]; secondSum?: number }>();

  protected readonly whyId = computed(() => `second-why-${this.it().p.id}`);
  protected readonly flat = computed(() =>
    this.it().fields.length ? this.it().partsFlat : this.it().modifier,
  );
  /** The hit's sum or its parts', then the second creature's. */
  protected readonly fields = computed<readonly RollField[]>(() => {
    const it = this.it();
    const own: readonly RollField[] = it.fields.length
      ? it.fields
      : [{ key: 'sum', label: it.label, hint: it.typedHint, ...it.range }];
    // The weapon's row is named as the attack line is, "<spell> com <weapon>", as the sheet reads it.
    const line = (it.p.parts ?? []).find((x) => !x.auto && !x.choosable)?.labelPt;
    // The server's `action_name_pt` is the spell's whole name already: it is not cut.
    const spell = line ? cantripNames(line).spell : it.p.actionNamePt || 'Truque';
    const second = this.second().field(spell);
    return second ? [...own, second] : own;
  });

  protected send(all: number[]): void {
    const n = this.it().fields.length || 1;
    this.typed.emit({ sums: all.slice(0, n), secondSum: all[n] });
  }
}
