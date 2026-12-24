import { ChangeDetectionStrategy, Component, computed, input } from '@angular/core';

import type { Square } from '../../../core/combat/combat-grid';
import { edgesPath, hatchPath } from './space-paths';

/**
 * The squares of a creature's space over the map, in the map's own squares: solid where it will stand, dashed for what does
 * not fit and hatched for what is in the way, each line the map's accent over a white edge, inside the squares, so it is
 * whole at the map's edge. `kind="plate"` is the pale plate under a squeezed token. Never read aloud: the words beside the
 * map say it.
 */
@Component({
  selector: 'app-space-outline',
  template: `
    <svg aria-hidden="true" preserveAspectRatio="none" [attr.viewBox]="viewBox()">
      @if (kind() === 'plate') {
        @for (s of solid(); track s.row * 1000 + s.col) {
          <rect class="plate" [attr.x]="s.col" [attr.y]="s.row" width="1" height="1" />
        }
        <path class="plate-edge" [attr.d]="solidPath()" />
      } @else {
        @if (hatched().length) {
          <path class="under hatch" [attr.d]="hatchPath()" />
          <path class="line hatch" [attr.d]="hatchPath()" />
        }
        @if (solid().length) {
          <path class="under solid" [attr.d]="solidPath()" />
          <path class="line solid" [attr.d]="solidPath()" />
        }
        @if (dashed().length) {
          <path class="under dashed" [attr.d]="dashedPath()" />
          <path class="line dashed" [attr.d]="dashedPath()" />
        }
      }
    </svg>
  `,
  styleUrl: './space-outline.scss',
  changeDetection: ChangeDetectionStrategy.OnPush,
})
export class SpaceOutline {
  readonly columns = input.required<number>();
  readonly rows = input.required<number>();
  readonly kind = input<'outline' | 'plate'>('outline');
  readonly solid = input<readonly Square[]>([]);
  readonly dashed = input<readonly Square[]>([]);
  readonly hatched = input<readonly Square[]>([]);

  protected readonly viewBox = computed(() => `0 0 ${this.columns()} ${this.rows()}`);
  protected readonly solidPath = computed(() => edgesPath(this.solid()));
  protected readonly dashedPath = computed(() => edgesPath(this.dashed()));
  protected readonly hatchPath = computed(() => hatchPath(this.hatched()));
}
