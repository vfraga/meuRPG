import { ChangeDetectionStrategy, Component, input, output } from '@angular/core';
import { MatIconModule } from '@angular/material/icon';

import type { MasterRelease } from './master-release';
import { MasterReleaseStep } from './master-release-step';

/**
 * Under the queue's cards (#938, boards 938-05 and 938-06): the steps whose window already closed, each a card with what it rolled,
 * and the line that says the player may still answer.
 */
@Component({
  selector: 'app-master-release-cards',
  changeDetection: ChangeDetectionStrategy.OnPush,
  imports: [MatIconModule, MasterReleaseStep],
  template: `
    @for (release of cards(); track release.window.id) {
      <section class="card" [attr.aria-label]="'Ação preparada de ' + release.window.reactorLabel">
        <h2 class="card__title" tabindex="-1">Ação preparada</h2>
        <p class="card__text">
          <b>{{ release.window.reactorLabel }}</b> · {{ release.picked.readied.actionNamePt }}
        </p>
        <app-master-release-step
          data-testid="master-step"
          [attr.data-release]="release.window.id"
          [release]="release"
          (back)="closed.emit(release.window.id)"
          (closed)="closed.emit(release.window.id)"
          (reread)="reread.emit(release.window.id)"
        />
      </section>
    }
    @if (emptied()) {
      <h2 class="mr-visually-hidden" tabindex="-1" data-queue-heading>Reações</h2>
    }
    @for (note of notes(); track $index) {
      <p class="foot-note"><mat-icon aria-hidden="true">info</mat-icon><span>{{ note }}</span></p>
    }
  `,
  styles: `
    :host {
      display: contents;
    }

    p,
    h2 {
      margin: 0;
    }

    .card {
      display: flex;
      flex-direction: column;
      gap: var(--mr-space-3);
      box-sizing: border-box;
      padding: 16px;
      border: 1px solid var(--mr-line);
      border-radius: var(--mr-radius-lg);
      background: var(--mr-surface);
    }

    .card__title {
      font-family: var(--mr-font-display);
      font-size: var(--mr-font-22);
      font-weight: 700;
      line-height: 27px;
    }

    .foot-note {
      display: flex;
      gap: 6px;
      font-size: var(--mr-font-13);
      line-height: 18px;
      color: var(--mr-ink-muted);

      .mat-icon {
        flex: none;
        width: 16px;
        height: 16px;
        font-size: 16px;
        margin-top: 1px; /* with the 18px line: the middle of the icon on the middle of the capitals */
      }
    }
  `,
})
export class MasterReleaseCards {
  readonly cards = input.required<readonly MasterRelease[]>();
  readonly notes = input.required<readonly string[]>();
  readonly emptied = input(false);
  readonly closed = output<string>();
  readonly reread = output<string>();
}
