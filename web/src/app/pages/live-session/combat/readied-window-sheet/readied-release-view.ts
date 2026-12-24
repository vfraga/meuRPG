import { ChangeDetectionStrategy, Component, computed, input, model } from '@angular/core';
import { MatIconModule } from '@angular/material/icon';

import { RollPicker } from '../../../../shared/roll-picker/roll-picker';
import { AttackDamageStep } from '../attack-sheet/attack-damage-step';
import { AttackResult } from '../attack-sheet/attack-result';
import { CastResult } from '../cast-sheet/cast-result';
import type { ReleaseResult } from './release-result';

/**
 * What a readied action released (#938, board 938-04): the done steps of the attack sheet with the damage a hit asks, or the cast
 * sheet's own result.
 */
@Component({
  selector: 'app-readied-release-view',
  changeDetection: ChangeDetectionStrategy.OnPush,
  imports: [AttackDamageStep, AttackResult, CastResult, MatIconModule, RollPicker],
  templateUrl: './readied-release-view.html',
  styleUrls: [
    '../resource-pick/resource-sheet.scss',
    '../feature-window-sheet/feature-window-sheet.scss',
  ],
  styles: `
    :host {
      display: flex;
      flex-direction: column;
      gap: var(--mr-space-3);
    }
  `,
})
export class ReadiedReleaseView {
  readonly result = input.required<ReleaseResult>();
  readonly canApp = input(false);
  readonly canType = input(false);
  readonly preferApp = input(false);
  /** The player the master answered for; empty for the player's own window. It also makes the pickers the master's (outlined). */
  readonly master = input('');
  /** The cast's damage is being typed: the master's step keeps it. */
  readonly typing = model(false);
  protected readonly usedText = computed(
    () =>
      `A reação foi usada; ela volta no começo da ${this.master() ? `vez de ${this.master()}` : 'sua vez'}.`,
  );

  protected async rollTyped(sum: number): Promise<void> {
    if (await this.result().castDamage.rollTyped(sum)) {
      this.typing.set(false);
    }
  }
}
