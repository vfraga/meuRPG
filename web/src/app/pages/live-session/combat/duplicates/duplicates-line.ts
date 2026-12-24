import { ChangeDetectionStrategy, Component, input } from '@angular/core';

/** A line of the duplicates in a result: "d20 dos reflexos: 14." in bold and what follows; nothing without words. */
@Component({
  selector: 'app-duplicates-line',
  changeDetection: ChangeDetectionStrategy.OnPush,
  host: { '[hidden]': '!text()' },
  template: `<b>{{ lead() }}</b> {{ text() }}`,
  styles: `
    :host {
      display: block;
    }

    :host([hidden]) {
      display: none;
    }
  `,
})
export class DuplicatesLine {
  readonly lead = input<string>();
  readonly text = input<string>();
}
