import { ChangeDetectionStrategy, Component, input } from '@angular/core';
import { MatIconModule } from '@angular/material/icon';

import { type Combatant, CombatantState } from '../../../../../gen/meurpg/play/v1/combat_pb';
import { isPlayer } from '../../../../core/combat/combat-view';
import { sideTags } from '../../../../core/combat/cover';
import { downText, isDown, isDying, stateWordOf } from './row-words';

/** The state line of an opened row: "Derrotado", the death-save state, "Escondido" and "Aliado". */
@Component({
  selector: 'app-row-state-line',
  changeDetection: ChangeDetectionStrategy.OnPush,
  imports: [MatIconModule],
  styleUrl: './row-state-line.scss',
  template: `
    @if (c().defeated || down() || c().hidden || ally()) {
      <span class="row__state-line">
        @if (c().defeated && player()) {
          <span class="row__state row__state--out"
            ><mat-icon aria-hidden="true">close</mat-icon>{{ word() }}</span
          >
        } @else if (c().defeated) {
          <span class="row__state row__state--out"
            ><mat-icon aria-hidden="true">close</mat-icon>Derrotado</span
          >
        } @else if (down()) {
          <span class="row__state" [class.row__state--out]="c().state !== Stable">
            <mat-icon aria-hidden="true">{{ dying() ? 'skull' : 'favorite_border' }}</mat-icon
            >{{ downWord() }}
          </span>
        } @else if (c().hidden) {
          <span class="row__state"
            ><mat-icon aria-hidden="true">visibility_off</mat-icon>Escondido</span
          >
        }
        @if (ally()) {
          <span class="row__state"><mat-icon aria-hidden="true">handshake</mat-icon>Aliado</span>
        }
      </span>
    }
  `,
})
export class RowStateLine {
  readonly c = input.required<Combatant>();
  protected readonly Stable = CombatantState.STABLE;

  protected player(): boolean {
    return isPlayer(this.c());
  }
  protected word(): string {
    return stateWordOf(this.c());
  }
  protected down(): boolean {
    return isDown(this.c());
  }
  protected dying(): boolean {
    return isDying(this.c());
  }
  protected downWord(): string {
    return downText(this.c());
  }
  protected ally(): boolean {
    return sideTags(this.c()).length > 0;
  }
}
