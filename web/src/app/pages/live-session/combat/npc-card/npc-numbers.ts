import { ChangeDetectionStrategy, Component, computed, input } from '@angular/core';
import { MatIconModule } from '@angular/material/icon';

import type { Combatant } from '../../../../../gen/meurpg/play/v1/combat_pb';
import type { Creature } from '../../../../../gen/meurpg/rules/v1/rules_pb';
import { statsOf } from './npc-card-view';

/** The card's numbers: hit points, armor class and speed, what was used of the turn, and an NPC's concentration. */
@Component({
  selector: 'app-npc-numbers',
  imports: [MatIconModule],
  changeDetection: ChangeDetectionStrategy.OnPush,
  templateUrl: './npc-numbers.html',
  styleUrl: './npc-numbers.scss',
})
export class NpcNumbers {
  readonly subject = input.required<Combatant>();
  readonly theatre = input(false);
  readonly block = input<Pick<Creature, 'hover'> | null>(null);
  /** The "Ação" chip, which a Multiattack words. */
  readonly actionChip = input.required<{ readonly used: boolean; readonly word: string }>();
  readonly npc = input(false);
  /** The offer form is open under the stats: screen readers keep them, the eye does not. */
  readonly covered = input(false);

  protected readonly stats = computed(() => statsOf(this.subject(), this.theatre(), this.block()));
}
