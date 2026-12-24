import { NgTemplateOutlet } from '@angular/common';
import {
  ChangeDetectionStrategy,
  Component,
  ElementRef,
  Injector,
  afterNextRender,
  computed,
  inject,
  input,
  model,
  output,
  signal,
  viewChildren,
  TemplateRef,
} from '@angular/core';
import { MatButtonModule } from '@angular/material/button';
import { MatIconModule } from '@angular/material/icon';

import { parseSum } from '../../core/combat/combat-dice';

let nextId = 0;

/** One number of physical dice: the field's name, and the least and most it can be. */
export interface RollField {
  readonly key: string;
  readonly label: string;
  /** "De 2 a 12.": read under the field instead of the bare range. */
  readonly hint?: string;
  readonly min: number;
  readonly max: number;
}

/**
 * Rolling more than one number at once: the two d20 of advantage or
 * disadvantage, or the damage's several groups of dice. "Rolar no app" or
 * "Digitar o resultado"; typing opens one labelled field for each number, in
 * the order the dice are rolled, a live total and "Confirmar" once every one is
 * valid. The same two ways as the single-die picker, for more than one die.
 */
@Component({
  changeDetection: ChangeDetectionStrategy.OnPush,
  selector: 'app-multi-roll',
  imports: [NgTemplateOutlet, MatButtonModule, MatIconModule],
  templateUrl: './multi-roll.html',
  styleUrl: './multi-roll.scss',
})
export class MultiRoll {
  /** A line drawn over the buttons (the clock of the window of a readied action). */
  readonly actionsNote = input<TemplateRef<unknown> | null>(null);
  readonly fields = input.required<readonly RollField[]>();
  /** The fields' names in the size of the single-die picker's compact label. */
  readonly compact = input(false);
  readonly canApp = input(true);
  readonly canType = input(true);
  /** A title over the typed fields and their hint. Empty: none drawn. */
  readonly title = input('');
  readonly preferApp = input(true);
  /** Added to the typed numbers for the live total (the attack bonus, or the damage's fixed part). */
  readonly modifier = input(0);
  /** "Total do ataque". Without it the live total is not drawn (a field alone is the answer). */
  readonly totalNote = input('');
  /** How the numbers make the total: added up (damage), or the higher or lower one counts (the d20 pair). */
  readonly combine = input<'sum' | 'higher' | 'lower'>('sum');
  /** Something typed beside these numbers is still missing (an extra die's face): no total until it is there. */
  readonly waiting = input(false);
  readonly appLabel = input('Rolar no app');
  /** With the app preferred, "Digitar o resultado" is the underlined link under the app's button, as the single-die picker draws it. */
  readonly typeLink = input(false);
  /** A line with the sum written out ("Dano: 4 + 3 + 6 de frio = 13"), instead of the big number, once every number is typed. */
  readonly formula = input<((sum: number) => { text: string; total: number }) | null>(null);
  readonly hint = input('');
  /** The button that sends the numbers, from the total (`null` until every number is valid): "Aplicar 14 de dano". */
  readonly confirmLabel = input<((total: number | null) => string) | null>(null);
  /** A line under the fields: what the app adds that is not typed ("Sem o + 3: o app soma o bônus."). */
  readonly note = input('');
  /** Fields that fill the row side by side (a phone stacks them) and the buttons side by side, for fields with a hint. */
  readonly wide = input(false);
  readonly busy = input(false);
  /** No filled button of its own (the master's cards: "Próximo turno" owns it). */
  readonly outlined = input(false);
  /** A step that can be left (the window's roll step, #938): "Voltar", under the two buttons and before the confirm button. Empty: no way back drawn. */
  readonly backLabel = input('');
  /** The ids of the lines the roll buttons are described by (the master's warning, the duplicates' notice), or `''`. */
  readonly describedBy = input('');
  readonly typing = model(false);
  /** What "Digitar o resultado" brings into view and focuses instead of the first field. */
  readonly leadIn = input<(() => void) | null>(null);

  readonly app = output<void>();
  readonly typed = output<number[]>();
  /** "Voltar" was pressed: nothing was sent. */
  readonly back = output<void>();

  private readonly injector = inject(Injector);
  private readonly inputs = viewChildren<ElementRef<HTMLInputElement>>('field');
  protected readonly id = `multi-roll-${nextId++}`;
  protected readonly texts = signal<Partial<Record<string, string>>>({});
  protected readonly showTyping = computed(() => this.typing() || !this.canApp());
  protected readonly values = computed(() =>
    this.fields().map((f) => parseSum(this.texts()[f.key] ?? '', f.min, f.max)),
  );
  protected readonly complete = computed(() => this.values().every((v) => v !== null));
  protected readonly invalid = computed(() =>
    this.fields().map(
      (f, i) => (this.texts()[f.key] ?? '').trim() !== '' && this.values()[i] === null,
    ),
  );
  protected readonly anyInvalid = computed(() => this.invalid().some(Boolean));
  protected readonly total = computed(() => {
    if (!this.complete() || this.waiting()) {
      return null;
    }
    const v = this.values() as number[];
    const base =
      this.combine() === 'higher'
        ? Math.max(...v)
        : this.combine() === 'lower'
          ? Math.min(...v)
          : v.reduce((a, n) => a + n, 0);
    return base + this.modifier();
  });
  /** The typed numbers added up, and the line the formula writes for them. */
  protected readonly formulaText = computed(() => {
    const make = this.formula();
    if (!make || !this.complete() || this.waiting()) {
      return '';
    }
    return make((this.values() as number[]).reduce((a, n) => a + n, 0)).text;
  });
  protected readonly confirmText = computed(
    () => this.confirmLabel()?.(this.total()) ?? 'Confirmar',
  );

  /** Back to the buttons with the fields empty (the roll went through). */
  reset(): void {
    this.typing.set(false);
    this.texts.set({});
  }

  protected startTyping(): void {
    this.typing.set(true);
    afterNextRender(
      () => {
        const lead = this.leadIn();
        if (lead) {
          lead();
          return;
        }
        this.inputs()[0]?.nativeElement.focus();
      },
      { injector: this.injector },
    );
  }

  protected onType(key: string, event: Event): void {
    this.texts.update((t) => ({ ...t, [key]: (event.target as HTMLInputElement).value }));
  }

  protected rangeText(f: RollField): string {
    return f.min === f.max ? `${f.min}` : `${f.min} a ${f.max}`;
  }

  protected confirm(): void {
    if (this.complete() && !this.busy()) {
      this.typed.emit(this.values() as number[]);
    }
  }
}
