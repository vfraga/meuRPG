import { ChangeDetectionStrategy, Component, input } from '@angular/core';
import { MatButtonModule } from '@angular/material/button';

import type { masterSpellRead } from './master-spell-read';

/** What the master's map dialog says when a release could not read its spell, with "Tentar de novo". */
@Component({
  selector: 'app-spell-unread',
  imports: [MatButtonModule],
  changeDetection: ChangeDetectionStrategy.OnPush,
  template: `
    @if (listed() && spell().unread()) {
      <div class="unread">
        <!-- The words change while it reads, so a second failure is said again. -->
        <p role="status">{{ spell().reading() ? 'Lendo a magia…' : 'Não deu para ler a magia.' }}</p>
        <button matButton="outlined" type="button" class="btn" [disabled]="spell().reading()" disabledInteractive (click)="spell().retry()">
          Tentar de novo
        </button>
      </div>
    }
  `,
  styleUrl: './spell-unread.scss',
})
export class SpellUnread {
  readonly spell = input.required<ReturnType<typeof masterSpellRead>>();
  /** The dialog is on the step of who is inside, which sends the cast. */
  readonly listed = input(false);
}
