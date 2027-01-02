import { afterNextRender, computed, inject, Injector, signal, type Signal } from '@angular/core';

import type { ReactionCard } from '../../../../core/combat/reaction-master';
import type { ReadiedAimList } from '../readied-aim/readied-aim';
import { MasterReleases } from './master-releases';

/** What makes the first card a new one to focus: the master's roll of a save keeps the id of the window the player answered. */
export function focusKey(card: ReactionCard | undefined): string {
  return card ? `${card.id}${card.type === 'rebukeSave' ? ' save' : ''}` : '';
}

/** The focus goes to the first button of the first card; the roll of a save is the picker's button, which has no mark. */
export function focusFirst(queue: HTMLElement): void {
  const ready = '[data-initial]:not([disabled])';
  const first = queue
    .querySelector('.card, .offer')
    ?.querySelector<HTMLElement>(`${ready}, app-roll-picker button:not([disabled])`);
  (first ?? queue.querySelector<HTMLElement>(ready))?.focus();
}

/** What the queue hands over about itself. */
export interface QueueStepsContext {
  /** `late` draws nothing of the steps: the queue below does, once. */
  readonly part: () => 'all' | 'late' | 'rest';
  /** The ids of the windows the queue lists now. */
  readonly listed: Signal<ReadonlySet<string>>;
  readonly headed: () => boolean;
  readonly aimLists: () => readonly ReadiedAimList[];
  readonly element: HTMLElement;
}

/**
 * The master's open roll steps (#938) as one queue draws them: the combat view holds them (`MasterReleases`), so they outlive this
 * queue. Build it in an injection context.
 */
export class QueueSteps {
  readonly releases = inject(MasterReleases);
  private readonly injector = inject(Injector);
  /** The last step was closed with nothing else to head the queue: a heading takes the focus. */
  readonly emptied = signal(false);
  /** The steps whose window left the queue: a card of its own, below the others. */
  readonly leftOver = computed(() =>
    this.queue.part() === 'late'
      ? []
      : this.releases.all().filter((r) => !this.queue.listed().has(r.window.id)),
  );
  readonly footNotes = computed(() =>
    this.queue.part() === 'late' ? [] : this.releases.footNotes(),
  );
  readonly said = computed(() => (this.queue.part() === 'late' ? '' : this.releases.said()));

  constructor(private readonly queue: QueueStepsContext) {}

  /** "Voltar" or "Fechar": the step goes, and the focus goes to the row's use, or to the queue's heading once the row is gone. */
  end(windowId: string): void {
    this.releases.end(windowId);
    const row = this.queue.listed().has(windowId);
    this.emptied.set(!row && !this.queue.headed());
    const selector = row ? `[data-use="${windowId}"]` : '.qhead__title, [data-queue-heading]';
    afterNextRender(() => this.queue.element.querySelector<HTMLElement>(selector)?.focus(), {
      injector: this.injector,
    });
  }

  /** The list of the row of the window's step. */
  aimListOf(windowId: string): ReadiedAimList | undefined {
    const reactor = this.releases.of(windowId)?.window.reactorId;
    return this.queue.aimLists().find((list) => list.reactorId() === reactor);
  }

  /** A step's retry left a pick to make: the step goes and the row's list reads again. */
  reread(windowId: string): void {
    const list = this.aimListOf(windowId);
    this.end(windowId);
    list?.retry();
  }
}
