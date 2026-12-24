import { ChangeDetectionStrategy, Component, computed, input, model, output } from '@angular/core';

import type { RayDie } from '../../../../core/combat/combat-client-types';
import type { RayDiceAsk } from '../../../../core/combat/ray-dice';
import { RayRoll, type RayDice, type RayRow } from '../../../../shared/ray-roll/ray-roll';
import { RollPicker } from '../../../../shared/roll-picker/roll-picker';

/**
 * The d20 of a cast of several attack rolls, typed one ray at a time (RN-18). Where the player chooses, the two buttons
 * come first ("Conjurar e rolar no app", "Digitar o resultado") and typing opens the rows, with a link back.
 */
@Component({
  changeDetection: ChangeDetectionStrategy.OnPush,
  selector: 'app-cast-rays',
  imports: [RayRoll, RollPicker],
  template: `
    @if (canApp() && !typing()) {
      <app-roll-picker
        [compact]="true"
        [preferApp]="preferApp()"
        [label]="'Role o d20 de cada raio para ' + spellName()"
        [busy]="busy() || notReady()"
        [describedBy]="describedBy()"
        [appLabel]="appLabel()"
        [sticky]="true"
        [typing]="typing()"
        (typingChange)="type($event)"
        (app)="app.emit()"
      />
    } @else {
      <app-ray-roll
        [rays]="rays()"
        [total]="total()"
        [modifier]="modifier()"
        [dice]="dice()"
        [spellName]="spellName()"
        [confirmLabel]="confirmLabel()"
        [blocked]="blocked()"
        [busy]="busy()"
        [focusFirst]="asked"
        [asked]="refused()"
        (confirmed)="confirmed.emit($event)"
      >
        @if (canApp()) {
          <button rayLink type="button" class="applink" [disabled]="busy()" (click)="typing.set(false)">
            {{ appLabel() }}
          </button>
        }
      </app-ray-roll>
    }
  `,
  styles: `
    :host {
      display: block;
    }

    // Back from the typed rays to the app's button.
    .applink {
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
export class CastRays {
  readonly canApp = input.required<boolean>();
  readonly preferApp = input.required<boolean>();
  readonly rays = input.required<readonly RayRow[]>();
  readonly total = input.required<number>();
  readonly modifier = input.required<number>();
  readonly dice = input.required<RayDice>();
  readonly spellName = input.required<string>();
  /** "Conjurar e rolar no app", or the label that says what Metamagic costs. */
  readonly appLabel = input.required<string>();
  /** Why the typed rays cannot be sent yet. */
  readonly blocked = input.required<string>();
  /** The cast still misses a choice: the app's button waits. */
  readonly notReady = input.required<boolean>();
  /** The ids of the notices the roll buttons are described by, or `''`. */
  readonly describedBy = input('');
  readonly busy = input.required<boolean>();
  /** The server's answer to the last typed rays, when it was about the number of d20 of one. */
  readonly refused = input.required<RayDiceAsk | null>();
  readonly typing = model.required<boolean>();

  readonly app = output<void>();
  readonly confirmed = output<RayDie>();

  protected readonly confirmLabel = computed(() => `Confirmar os ${this.total()} raios`);

  /** The person pressed "Digitar o resultado" here: only then do the rows take the focus as they open. */
  protected asked = false;

  protected type(typing: boolean): void {
    this.asked = typing;
    this.typing.set(typing);
  }
}
