import {
  ChangeDetectionStrategy,
  booleanAttribute,
  Component,
  computed,
  input,
  output,
} from '@angular/core';
import { MatButtonModule } from '@angular/material/button';
import { MatIconModule } from '@angular/material/icon';

import type { Combatant } from '../../../../../gen/meurpg/play/v1/combat_pb';
import { isPlayer } from '../../../../core/combat/combat-view';

/**
 * The master's two ways for a combatant without initiative: "Rolar por Brisa" (the app rolls with the character's own
 * bonus) and "Digitar pelo jogador". Used by the initiative list of the setup and by the order of a running fight, where
 * `stacked` draws them as the row's own buttons (two columns, the icon over the words).
 */
@Component({
  selector: 'app-initiative-buttons',
  changeDetection: ChangeDetectionStrategy.OnPush,
  imports: [MatButtonModule, MatIconModule],
  host: { '[class.stacked]': 'stacked()' },
  template: `
    @if (rollable()) {
      <button matButton="outlined" type="button" [disabled]="busy()" (click)="roll.emit()">
        <mat-icon aria-hidden="true">casino</mat-icon>Rolar por {{ combatant().label }}
      </button>
    }
    <button matButton="outlined" type="button" (click)="type.emit()">
      @if (stacked()) {
        <mat-icon aria-hidden="true">edit</mat-icon>
      }Digitar pelo jogador
    </button>
  `,
  styles: `
    :host {
      display: contents;
    }

    button {
      --mat-button-outlined-label-text-color: var(--mr-ink);
    }

    :host(.stacked) {
      display: grid;
      grid-template-columns: repeat(2, minmax(0, 1fr));
      gap: 6px;
      margin-left: -40px;

      button {
        --mat-button-outlined-container-height: 56px;
        flex-direction: column;
        min-width: 0;
        height: auto;
        min-height: 56px;
        padding: 4px;
        font-size: var(--mr-font-14);
        line-height: 16px;

        .mat-icon {
          display: block;
          margin: 0 auto 2px;
        }
      }
    }
  `,
})
export class InitiativeButtons {
  readonly combatant = input.required<Combatant>();
  /** The master may roll in the app for a player (the campaign did not force physical dice). */
  readonly canRoll = input(false);
  readonly busy = input(false);
  readonly stacked = input(false, { transform: booleanAttribute });

  readonly roll = output<void>();
  readonly type = output<void>();

  protected readonly rollable = computed(() => this.canRoll() && isPlayer(this.combatant()));
}
