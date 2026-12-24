import { ChangeDetectionStrategy, Component, input } from '@angular/core';
import { MatIconModule } from '@angular/material/icon';

import { HeldRollPrompt } from '../../../../shared/held-roll-prompt/held-roll-prompt';
import type { ReadiedAfter } from './readied-after';

/** The window while its roll waits: for other reactions (nothing to confirm), or for the roller's own question. */
@Component({
  selector: 'app-readied-held-view',
  changeDetection: ChangeDetectionStrategy.OnPush,
  imports: [HeldRollPrompt, MatIconModule],
  template: `
    @if (waiting()) {
      <p class="what" role="status">
        A sua jogada espera as reações de outros. Assim que responderem, ela acontece.
      </p>
    } @else if (after().question.offer(); as o) {
      <app-held-roll-prompt
        [offer]="o"
        [canApp]="canApp()"
        [canType]="canType()"
        [preferApp]="preferApp()"
        [busy]="after().question.busy()"
        (answer)="after().question.answer($event)"
      />
    } @else if (after().follow.vanish.notice(); as notice) {
      <div class="mr-notice mr-notice--neutral" data-testid="sheet-held-vanished">
        <mat-icon aria-hidden="true">info</mat-icon>
        <p role="status">{{ notice }}</p>
      </div>
    }
  `,
  styleUrls: ['../feature-window-sheet/feature-window-sheet.scss'],
})
export class ReadiedHeldView {
  readonly after = input.required<ReadiedAfter>();
  /** Held for other reactions, not for a question of this roller. */
  readonly waiting = input(false);
  readonly canApp = input(false);
  readonly canType = input(false);
  readonly preferApp = input(false);
}
