import { ChangeDetectionStrategy, Component, computed, input } from '@angular/core';
import { MatIconModule } from '@angular/material/icon';

/** The wait of a readied row (857-08, 938-06 card 12), bold in warning ink: the hourglass, the pin (on the map) or the die (rolling). */
@Component({
  selector: 'app-readied-wait-line',
  changeDetection: ChangeDetectionStrategy.OnPush,
  imports: [MatIconModule],
  template: `<mat-icon aria-hidden="true">{{ icon() }}</mat-icon> {{ wait().text }}`,
  styles: `
    .mat-icon {
      flex: none;
      width: 16px;
      height: 16px;
      font-size: 16px;
    }
  `,
})
export class ReadiedWaitLine {
  readonly wait = input.required<{
    readonly text: string;
    readonly onMap?: boolean;
    readonly dice?: boolean;
  }>();
  protected readonly icon = computed(() => {
    const w = this.wait();
    if (w.dice) {
      return 'casino';
    }
    return w.onMap ? 'location_on' : 'hourglass_top';
  });
}
