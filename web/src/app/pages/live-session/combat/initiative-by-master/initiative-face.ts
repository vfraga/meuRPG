import {
  ChangeDetectionStrategy,
  booleanAttribute,
  Component,
  type ElementRef,
  type OnInit,
  computed,
  effect,
  input,
  output,
  signal,
  viewChild,
} from '@angular/core';
import { MatButtonModule } from '@angular/material/button';

import type { Combatant } from '../../../../../gen/meurpg/play/v1/combat_pb';
import { signed } from '../../../../core/combat/combat-view';

/** The faces of the d20. */
const D20 = 20;

/**
 * The typed d20 of an initiative, inside the formula: `1d20 ( 7 ) +2 = 9`, which updates as the number does, with
 * "Cancelar" and "Salvar". The host draws nothing of its own, so the three pieces sit in the parent's layout; `stacked`
 * is the narrow row of the order of a running fight.
 */
@Component({
  selector: 'app-initiative-face',
  changeDetection: ChangeDetectionStrategy.OnPush,
  imports: [MatButtonModule],
  host: { '[class.stacked]': 'stacked()' },
  templateUrl: './initiative-face.html',
  styleUrl: './initiative-face.scss',
})
export class InitiativeFace implements OnInit {
  readonly combatant = input.required<Combatant>();
  readonly busy = input(false);
  readonly stacked = input(false, { transform: booleanAttribute });

  /** The d20 face typed (1 to 20). */
  readonly saved = output<number>();
  readonly cancelled = output<void>();

  protected readonly typed = signal('');
  private readonly field = viewChild<ElementRef<HTMLInputElement>>('field');

  protected readonly face = computed(() => {
    const value = this.typed().trim();
    return /^\d{1,2}$/.test(value) && +value >= 1 && +value <= D20 ? +value : null;
  });
  protected readonly invalid = computed(() => this.typed().trim() !== '' && this.face() === null);
  protected readonly errorId = computed(() => `init-err-${this.combatant().id}`);

  constructor() {
    // Opening the edit puts the cursor in the field.
    effect(() => this.field()?.nativeElement.focus());
  }

  ngOnInit(): void {
    const face = this.combatant().initiativeFace;
    this.typed.set(face === undefined ? '' : String(face));
  }

  protected bonus(): string {
    return signed(this.combatant().initiativeBonus ?? 0);
  }

  /** The total the typed face would make: `2 + 7`. */
  protected total(): string {
    const face = this.face();
    return face === null ? '—' : String(face + (this.combatant().initiativeBonus ?? 0));
  }

  protected onType(event: Event): void {
    this.typed.set((event.target as HTMLInputElement).value);
  }

  protected save(): void {
    const face = this.face();
    if (face !== null && !this.busy()) {
      this.saved.emit(face);
    }
  }
}
