import { ChangeDetectionStrategy, Component, input, output } from '@angular/core';
import { MatButtonModule } from '@angular/material/button';
import { MatIconModule } from '@angular/material/icon';

/** The ways to answer a saving throw an effect asks, stacked in the foot of its sheet. */
@Component({
  selector: 'app-effect-save-answers',
  changeDetection: ChangeDetectionStrategy.OnPush,
  imports: [MatButtonModule, MatIconModule],
  templateUrl: './effect-save-answers.html',
  styleUrl: './effect-save-buttons.scss',
})
export class EffectSaveAnswers {
  readonly canApp = input.required<boolean>();
  /** "Digitar o resultado": the person may type and the fields are not open yet. */
  readonly offerTyping = input.required<boolean>();
  readonly skipsByRule = input.required<boolean>();
  readonly busy = input.required<boolean>();

  readonly roll = output<void>();
  readonly type = output<void>();
  readonly skip = output<void>();
  readonly hand = output<void>();
}
