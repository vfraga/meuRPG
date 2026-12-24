import { ChangeDetectionStrategy, Component, computed, input } from '@angular/core';

import type { Met } from '../../../../core/combat/duplicates';
import { ExtraDice } from '../../effects/extra-dice/extra-dice';
import { DuplicatesNotice } from './duplicates-notice';
import type { DuplicatesState } from './duplicates-state';

/** A notice and the id the roll buttons point to. */
export type Noted = Met & { readonly noteId: string };

/** What stands above the attack's dice when the target has duplicates: the notice (one for each such target of rays),
 * and, with physical dice, the field of the duplicates' d20, the first die typed. */
@Component({
  selector: 'app-duplicate-die',
  changeDetection: ChangeDetectionStrategy.OnPush,
  imports: [DuplicatesNotice, ExtraDice],
  host: { style: 'display: contents' },
  template: `
    @for (n of shown(); track n.id) {
      <app-duplicates-notice [id]="n.noteId" [label]="n.label" [count]="n.count" [from]="n.from" />
    }
    @if (state().asks() && state().typing()) {
      <app-extra-dice
        data-duplicate
        class="sheet__extra"
        legend="d20 dos reflexos"
        [describedBy]="describedBy()"
        [fields]="state().fields()"
        [(faces)]="state().faces"
      />
    }
  `,
})
export class DuplicateDie {
  readonly state = input.required<DuplicatesState>();
  /** The notices, when the screen has more than the one of its state (the rays of a spell). */
  readonly notes = input<readonly Noted[] | null>(null);
  protected readonly shown = computed<readonly Noted[]>(() => {
    const met = this.state().met();
    return this.notes() ?? (met ? [{ ...met, noteId: this.state().noteId }] : []);
  });
  protected readonly describedBy = computed(() =>
    this.shown()
      .map((n) => n.noteId)
      .join(' '),
  );
}
