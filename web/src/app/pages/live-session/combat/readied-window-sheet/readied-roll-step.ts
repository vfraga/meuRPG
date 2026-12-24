import {
  afterNextRender,
  ChangeDetectionStrategy,
  Component,
  computed,
  ElementRef,
  inject,
  Injector,
  input,
  model,
  output,
} from '@angular/core';
import { MatButtonModule } from '@angular/material/button';
import { MatIconModule } from '@angular/material/icon';

import { isPlayer } from '../../../../core/combat/combat-view';
import { isCreature } from '../../../../core/combat/creature-names';
import type { RayDie } from '../../../../core/combat/combat-client-types';
import { duplicateField } from '../../../../core/combat/duplicates';
import type { RayDiceAsk } from '../../../../core/combat/ray-dice';
import type { ReleasePlan } from '../../../../core/combat/readied-release';
import { modeWord, orNormal } from '../../../../core/combat/roll-mode';
import type { ReleaseChosen, ReleaseRoll } from '../../../../core/combat/release-roll';
import type { Combatant } from '../../../../../gen/meurpg/play/v1/combat_pb';
import type { ExtraDiceState } from '../../../../core/effects/extra-dice-state';
import { ChosenRow } from '../../../../shared/chosen-row/chosen-row';
import { MultiRoll } from '../../../../shared/multi-roll/multi-roll';
import { RayRoll } from '../../../../shared/ray-roll/ray-roll';
import { RollPicker } from '../../../../shared/roll-picker/roll-picker';
import { rayRowsOf, withImages } from '../cast-sheet/cast-sheet-view';
import { DuplicatesNotice } from '../duplicates/duplicates-notice';
import { ExtraDice } from '../../effects/extra-dice/extra-dice';
import { D20_PAIR_FIELDS } from '../attack-sheet/attack-sheet-view';
import { extrasSum, typedExtrasOf, typedFormulaOf } from '../attack-sheet/typed-extras';
import { SourceRows } from '../roll-mode/source-rows';

let nextId = 0;

/**
 * Step 2 of the window of a readied action (#938, boards 938-01 to 938-03): the line of what is released and the dice, typed or rolled
 * in the app, with "Voltar" beside the confirm button. It sends nothing itself.
 */
@Component({
  selector: 'app-readied-roll-step',
  changeDetection: ChangeDetectionStrategy.OnPush,
  imports: [
    ChosenRow,
    DuplicatesNotice,
    ExtraDice,
    MatButtonModule,
    MatIconModule,
    MultiRoll,
    RayRoll,
    RollPicker,
    SourceRows,
  ],
  templateUrl: './readied-roll-step.html',
  styles: `
    :host {
      display: flex;
      flex-direction: column;
      gap: var(--mr-space-3);
    }

    .title {
      margin: 0;
      font-size: var(--mr-font-17);
      font-weight: 700;
      line-height: 22px;
    }

    .clock {
      margin: 0;
    }

    /* The master's two ways, side by side over "Voltar" (card 938-06 5). */
    .ways {
      display: grid;
      /* Stacked where half the column would break a way's words in more than two lines. */
      grid-template-columns: repeat(auto-fit, minmax(150px, 1fr));
      gap: 10px;

      button {
        --mat-button-outlined-container-height: 48px;
        height: auto;
        min-height: 48px;
      }

      .ways__back {
        grid-column: 1 / -1;
      }
    }

    /* "Voltar" the same height as the confirm button beside it. */
    button[rayBack] {
      --mat-button-outlined-container-height: 48px;
    }

    .link {
      min-height: 44px;
      padding: 0;
      border: 0;
      background: none;
      color: var(--mr-accent-text);
      font: inherit;
      font-weight: 700;
      text-decoration: underline;
      text-underline-offset: 3px;
      cursor: pointer;
    }
  `,
})
export class ReadiedRollStep {
  readonly roll = input.required<ReleaseRoll>();
  readonly chosen = input<ReleaseChosen | null>(null);
  /** The dice an effect adds to the attack roll; the window holds them, as its refusal fills them. */
  readonly extra = input.required<ExtraDiceState>();
  readonly canApp = input(false);
  readonly canType = input(false);
  readonly preferApp = input(false);
  readonly busy = input(false);
  /** The wait line, drawn over "Voltar" and the confirm button. */
  readonly clock = input('');
  /**
   * The player the master rolls for, in his queue row (board 938-05): the two ways side by side over a wide "Voltar", his words for
   * the typed field, outlined buttons only and no box repeating the number. Empty on the player's own window.
   */
  readonly master = input('');
  /** A screen whose own footer already has "Voltar" (the master's map) takes the pool's step without one. */
  readonly ownBack = input(true);

  /** "Rolar no app". */
  readonly app = output<void>();
  /** The d20, its pair or the pool's sum, as typed. */
  readonly typed = output<readonly number[]>();
  readonly back = output<void>();
  /** The d20 of each ray, typed. */
  readonly rays = output<RayDie>();
  /** What the server said the rays take, once it refused them. */
  readonly refused = input<RayDiceAsk | null>(null);
  readonly combatants = input<readonly Combatant[]>([]);
  readonly plan = input<ReleasePlan | null>(null);

  protected readonly rayRows = computed(() => {
    const roll = this.roll();
    if (roll.kind !== 'rays') {
      return [];
    }
    const of = (filter: (c: Combatant) => boolean) =>
      new Set(
        this.combatants()
          .filter(filter)
          .map((c) => c.id),
      );
    return withImages(
      rayRowsOf(
        roll.shares,
        this.plan()?.rows ?? [],
        of((c) => !isPlayer(c)),
        of(isCreature),
      ),
      new Set(roll.duplicates.map((d) => d.id)),
    );
  });

  /** The step's title as the typed fields write it: the attack's, the pool's, or the d20 count of the rays. */
  protected readonly title = computed(() => {
    const roll = this.roll();
    if (roll.kind !== 'rays') {
      return roll.label;
    }
    const each = roll.dice === 'one' ? 1 : 2;
    const asked = this.refused()?.counts ?? [];
    let n = 0;
    for (let ray = 0; ray < roll.total; ray++) {
      n += asked[ray] ?? each;
    }
    const sign = roll.bonus < 0 ? '−' : '+';
    return `Role ${n}d20 para ${roll.name} (${sign}${Math.abs(roll.bonus)})`;
  });

  /** The typed fields are open: the master's step keeps it, so it is still open when drawn again. */
  readonly typing = model(false);
  /** The pool's sum as typed: the master's map keeps it through "Rolar no app". */
  readonly draft = model('');
  private readonly host = inject<ElementRef<HTMLElement>>(ElementRef);
  private readonly injector = inject(Injector);

  /** "Digitar por Caio": the fields open with the focus on the first. */
  protected typeForMaster(): void {
    this.typing.set(true);
    afterNextRender(() => this.host.nativeElement.querySelector('input')?.focus(), {
      injector: this.injector,
    });
  }

  /** What stands under the field: the player's own words, or the master's about the player's die. */
  protected readonly hint = computed(() => {
    const roll = this.roll();
    const who = this.master();
    if (roll.kind === 'rays') {
      return '';
    }
    if (!who) {
      return roll.hint;
    }
    if (roll.kind === 'pool') {
      return `Digite a soma dos dados de ${who}, de ${roll.min} a ${roll.max}.`;
    }
    if (roll.faces === 1) {
      return `Digite o número que saiu no d20 de ${who} (1 a 20).`;
    }
    return `Digite os dois números dos d20 de ${who}, na ordem em que saíram (1 a 20 cada). Conta o ${roll.combine === 'lower' ? 'menor' : 'maior'}.`;
  });
  /** The creatures attacked that have duplicates (Reflexos): a notice for each, over the dice. */
  protected readonly met = computed(() => {
    const roll = this.roll();
    if (roll.kind === 'rays') {
      return roll.duplicates;
    }
    return roll.kind === 'attack' && roll.duplicates ? [roll.duplicates] : [];
  });
  protected readonly noteId = `readied-images-${nextId++}`;
  protected readonly noteIds = computed(() =>
    this.met()
      .map((d) => `${this.noteId}-${d.id}`)
      .join(' '),
  );
  /** The face of the duplicates' d20 of the one attack, as `ExtraDice` gives it. */
  readonly imagesFaces = model<readonly (number | null)[]>([]);
  private readonly imagesPair = computed(() => {
    const roll = this.roll();
    return roll.kind === 'attack' && roll.duplicates ? roll.faces === 2 : null;
  });
  /** The duplicates' d20 of the one attack, the first die typed; none when the creature has no duplicates. */
  protected readonly imagesFields = computed(() => {
    const pair = this.imagesPair();
    return pair === null ? [] : [duplicateField(pair)];
  });
  /** The confirm waits for a die that comes before the attack's. */
  protected readonly waits = computed(
    () =>
      this.extrasPending() ||
      (this.imagesFields().length > 0 && (this.imagesFaces()[0] ?? null) === null),
  );
  /** "Digitar o resultado" takes the focus to the duplicates' d20, when there is one. */
  protected readonly leadIn = computed(() =>
    this.imagesFields().length > 0
      ? () => this.host.nativeElement.querySelector<HTMLElement>('[data-duplicate] input')?.focus()
      : null,
  );
  protected readonly d20Fields = D20_PAIR_FIELDS;
  private readonly typedExtras = computed(() =>
    typedExtrasOf(this.extra().fields(), this.extra().faces()),
  );
  protected readonly hasExtras = computed(() => this.extra().fields().length > 0);
  protected readonly extrasPending = computed(
    () => this.hasExtras() && this.typedExtras() === null,
  );
  /** The attack bonus with the typed extra dice, for the total of the two d20. */
  protected readonly pairModifier = computed(() => {
    const roll = this.roll();
    return (roll.kind === 'attack' ? roll.bonus : 0) + extrasSum(this.typedExtras());
  });
  protected readonly typedFormula = (d20: number): { text: string; total: number } | null => {
    const roll = this.roll();
    const extras = this.typedExtras();
    return roll.kind === 'attack' && extras ? typedFormulaOf(d20, roll.bonus, extras) : null;
  };
  /** The plain suggestion, when the server lists no circumstance behind it. */
  protected readonly modeNote = computed(() => {
    const roll = this.roll();
    return roll.kind === 'attack' && roll.faces === 2 && roll.sources.length === 0
      ? `O app sugere ${modeWord(orNormal(roll.mode)).toLowerCase()}.`
      : '';
  });
  protected readonly modeLabel = computed(() => {
    const roll = this.roll();
    return roll.kind === 'attack'
      ? `Por que o app sugere ${modeWord(roll.mode).toLowerCase()}`
      : '';
  });
}
