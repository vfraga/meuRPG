import { ChangeDetectionStrategy, Component, input } from '@angular/core';
import { MatIconModule } from '@angular/material/icon';

import type { SpaceHold } from './space-hold';
import { SpaceOutline } from './space-outline/space-outline';

/**
 * What the battle map draws of big creatures, over its own tokens: the plate and the mark of each one that stands squeezed,
 * the outline of the space held and the ghost of the token in the hand. Never read aloud: the map's list and the line
 * beside it say it.
 */
@Component({
  selector: 'app-space-layer',
  imports: [MatIconModule, SpaceOutline],
  templateUrl: './space-layer.html',
  styleUrl: './space-layer.scss',
  changeDetection: ChangeDetectionStrategy.OnPush,
})
export class SpaceLayer {
  readonly space = input.required<SpaceHold>();
  readonly columns = input.required<number>();
  readonly rows = input.required<number>();
}
