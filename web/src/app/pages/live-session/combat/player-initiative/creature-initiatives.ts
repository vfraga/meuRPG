import { ChangeDetectionStrategy, Component, computed, input, output, signal } from '@angular/core';
import { MatButtonModule } from '@angular/material/button';
import { MatIconModule } from '@angular/material/icon';

import { signed } from '../../../../core/combat/combat-view';
import { faceOf } from './face';

/** One initiative to roll for the player's creatures: a casting rolls once for its group (RN-18). */
export interface CreatureInitiative {
  /** The group (or the creature alone). */
  readonly key: string;
  /** The combatant the roll is sent for: any member sets the whole group. */
  readonly id: string;
  /** "Lobos atrozes (2)" or the creature's name. */
  readonly label: string;
  readonly bonus: number;
  readonly total: number | undefined;
}

/** "Suas criaturas" under the player's initiative: a row for each casting, with its total or the ways to roll it. */
@Component({
  selector: 'app-creature-initiatives',
  imports: [MatButtonModule, MatIconModule],
  templateUrl: './creature-initiatives.html',
  styleUrl: './player-initiative.scss',
  changeDetection: ChangeDetectionStrategy.OnPush,
})
export class CreatureInitiatives {
  readonly creatures = input.required<readonly CreatureInitiative[]>();
  readonly busy = input(false);
  readonly error = input('');
  /** In a running fight every button is outlined: the filled one is the character's. */
  readonly late = input(false);
  readonly canApp = input.required<boolean>();
  readonly canType = input.required<boolean>();
  readonly inApp = input.required<boolean>();

  /** "Rolar no app": the combatant id. */
  readonly rollInApp = output<string>();
  /** "Confirmar": the combatant id and the typed face. */
  readonly typeFace = output<{ id: string; face: number }>();

  /** The key of the creature whose result is being typed, if any. */
  protected readonly typingCreature = signal<string | null>(null);
  protected readonly typedCreature = signal('');
  protected readonly creatureFace = computed(() => faceOf(this.typedCreature()));
  protected readonly creatureInvalid = computed(
    () => this.typedCreature().trim() !== '' && this.creatureFace() === null,
  );
  /** Which buttons are outlined: all of them in a running fight, else the one that is not the player's way. */
  protected readonly quiet = computed(() => ({
    roll: this.late() || (!this.inApp() && this.canType()),
    type: this.late() || this.inApp(),
  }));

  protected signed(n: number): string {
    return signed(n);
  }

  protected startTyping(key: string): void {
    this.typedCreature.set('');
    this.typingCreature.set(key);
  }

  protected onTypeCreature(event: Event): void {
    this.typedCreature.set((event.target as HTMLInputElement).value);
  }

  protected confirmCreature(id: string): void {
    const face = this.creatureFace();
    if (face !== null && !this.busy()) {
      this.typeFace.emit({ id, face });
      this.typingCreature.set(null);
    }
  }
}
