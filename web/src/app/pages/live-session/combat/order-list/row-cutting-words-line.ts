import { ChangeDetectionStrategy, Component, input } from '@angular/core';
import { MatIconModule } from '@angular/material/icon';

/** The master's line of a bard's Palavras de Interrupção in an opened row, and the warning when a change was refused. */
@Component({
  selector: 'app-row-cutting-words',
  changeDetection: ChangeDetectionStrategy.OnPush,
  imports: [MatIconModule],
  styleUrl: './row-cutting-words-line.scss',
  template: `
    @if (text()) {
      <span class="line" data-testid="order-cutting-words"
        ><mat-icon aria-hidden="true">record_voice_over</mat-icon>{{ text() }}</span
      >
      @if (refused()) {
        <div class="mr-notice mr-notice--warning" role="alert">
          {{ name() }} não mudou. O servidor não respondeu: tente de novo.
        </div>
      }
    }
  `,
})
export class RowCuttingWordsLine {
  /** The sentence of the line; empty for a combatant without the feature. */
  readonly text = input('');
  readonly name = input('');
  readonly refused = input(false);
}
