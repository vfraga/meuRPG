import { ChangeDetectionStrategy, Component, input } from '@angular/core';
import { MatIconModule } from '@angular/material/icon';

import { type AdvantageSource, RollMode } from '../../../../../gen/meurpg/play/v1/combat_rolls_pb';
import { sourceWord } from '../../../../core/combat/roll-mode';

/**
 * The circumstances behind a d20, one line each: the tag "Vantagem" or
 * "Desvantagem", with its arrow ("Sem efeito" for what does not count), and the server's sentence. "Como rolar o d20"
 * and the death save cards draw them.
 */
@Component({
  selector: 'app-source-rows',
  changeDetection: ChangeDetectionStrategy.OnPush,
  imports: [MatIconModule],
  template: `
    <ul class="sources" [attr.aria-label]="label() || null">
      @for (s of sources(); track $index) {
        <li class="source">
          <span class="tag" [class.tag--adv]="s.effect === Mode.ADVANTAGE" [class.tag--dis]="s.effect === Mode.DISADVANTAGE">
            <mat-icon aria-hidden="true">{{ icon(s) }}</mat-icon>{{ word(s) }}
          </span>
          <span class="source__text">{{ s.textPt }}</span>
        </li>
      }
    </ul>
  `,
  styleUrl: './source-rows.scss',
})
export class SourceRows {
  readonly sources = input.required<readonly AdvantageSource[]>();
  /** The name a screen reader gives the list, when the screen around it does not already say what it is. */
  readonly label = input('');

  protected readonly Mode = RollMode;
  protected readonly word = sourceWord;

  protected icon(s: AdvantageSource): string {
    if (s.effect === RollMode.NORMAL) {
      return 'remove';
    }
    return s.effect === RollMode.ADVANTAGE ? 'arrow_upward' : 'arrow_downward';
  }
}
