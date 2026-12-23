import { ChangeDetectionStrategy, Component, computed, input } from '@angular/core';
import { MatIconModule } from '@angular/material/icon';

import { autoFailSentence } from '../../core/play/auto-fail';

/** What a sheet shows in place of the dice for a save that fails by itself: the notice and, under it, the reason. */
@Component({
  changeDetection: ChangeDetectionStrategy.OnPush,
  selector: 'app-auto-fail-notice',
  imports: [MatIconModule],
  template: `
    <div class="mr-notice mr-notice--danger" data-testid="auto-fail">
      <mat-icon aria-hidden="true">error_outline</mat-icon>
      <p><strong>Falha automática.</strong> Não há d20 a rolar neste teste de resistência de {{ ability() }}.</p>
    </div>
    <p class="why" data-testid="auto-fail-reason">
      <mat-icon aria-hidden="true">block</mat-icon>
      <span><b>{{ sentence().lead }}</b> {{ sentence().rest }}</span>
    </p>
  `,
  styles: `
    :host {
      display: flex;
      flex-direction: column;
      gap: 14px;
    }

    .why {
      display: flex;
      align-items: flex-start;
      gap: 6px;
      margin: 0;
      font-size: var(--mr-font-15);
      line-height: 20px;

      .mat-icon {
        flex: none;
        width: 18px;
        height: 18px;
        margin-top: 1px;
        font-size: var(--mr-font-18);
      }
    }
  `,
})
export class AutoFailNotice {
  /** "Força" or "Destreza". */
  readonly ability = input.required<string>();
  readonly reason = input.required<string>();
  protected readonly sentence = computed(() => autoFailSentence(this.reason()));
}
