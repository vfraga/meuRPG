import { ChangeDetectionStrategy, Component, input } from '@angular/core';
import { MatIconModule } from '@angular/material/icon';

import { DuplicatesLine } from '../duplicates/duplicates-line';
import type { resultOf } from './npc-card-view';

/** The d20 just rolled with what it was compared to; the damage it owes comes as content. */
@Component({
  selector: 'app-npc-result',
  imports: [DuplicatesLine, MatIconModule],
  changeDetection: ChangeDetectionStrategy.OnPush,
  templateUrl: './npc-result.html',
  styleUrl: './npc-result.scss',
})
export class NpcResult {
  readonly result = input.required<NonNullable<ReturnType<typeof resultOf>>>();
}
