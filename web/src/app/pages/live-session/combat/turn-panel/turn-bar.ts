import { isMasterWait } from '../../../../core/combat/reactions';
import { Component, ElementRef, computed, inject, input, output, signal } from '@angular/core';
import type { Combatant } from '../../../../../gen/meurpg/play/v1/combat_pb';
import { passNote, partLeftOf } from '../../../../core/combat/joint-turn';
import type { MineTab } from '../../../../core/combat/mine';
import { keepClear } from '../../../../shared/scroll-clearance/scroll-clearance';
import { EndPart } from '../joint-turn/end-part';
import { MineTabs } from '../mine-tabs/mine-tabs';
import { EndTurn } from './end-turn';

/**
 * The bar pinned to the bottom of a player's own turn on a phone and a tablet (C4-03, C4-04): "Encerrar turno" (the filled
 * button), the line of a wait that is not the master's, and the tabs above when there is more than one; in a joint turn, the
 * part's button and its note instead. It draws no shapes: they are in the economy row of "O que você pode fazer". It sits
 * at the end of the page's column so that it sticks to the bottom of the screen while the page scrolls, right above the phone's
 * pinned nav (`--mr-session-nav`).
 * From 1024px this bar is hidden, and "Encerrar turno" is in the turn bar at the top.
 * "Mover" is in neither bar: it is the first row of "O que você pode fazer" at every width.
 */
@Component({
  selector: 'app-turn-bar',
  imports: [EndPart, EndTurn, MineTabs],
  template: `
    @if (tabs().length > 1) {
      <app-mine-tabs [tabs]="tabs()" [selected]="selected()" (select)="select.emit($event)" />
    }
    @if (own(); as me) {
      @if (joint(); as who) {
        @if (!asking()) {
          <p class="what">{{ note(who) }}</p>
        }
        <app-end-part [left]="partLeft()" [own]="me" [attacksLeft]="attacksLeft()" [stillToMake]="stillToMake()" [settling]="optionsSettling()" [turn]="turn()" [busy]="busy()" (endPart)="endTurn.emit()" (asked)="asking.set($event)" />
      } @else {
        <div class="row">
          @if (waiting() && !masterWait()) {
            <p class="what">{{ waiting() }}: a vez continua quando responderem.</p>
          }
          <app-end-turn class="row__end" [block]="true" [filled]="true" [own]="me" [attacksLeft]="attacksLeft()" [stillToMake]="stillToMake()" [settling]="optionsSettling()" [unread]="optionsUnread()" [busy]="busy()" [waiting]="waiting()" [label]="surprised() ? 'Passar o turno' : 'Encerrar turno'" [surprised]="surprised()" (endTurn)="endTurn.emit()" />
        </div>
      }
    }
  `,
  styles: `
    :host {
      position: sticky;
      bottom: var(--mr-session-nav, 0px);
      z-index: 5;
      display: flex;
      flex-direction: column;
      gap: 8px;
      margin: 0 calc(var(--mr-gutter) * -1);
      padding: 8px var(--mr-gutter);
      border-top: 1px solid var(--mr-line);
      background: var(--mr-surface);

      @media (min-width: 1024px) {
        display: none;
      }
    }

    .what {
      margin: 0;
      font-size: var(--mr-font-14);
      color: var(--mr-ink-muted);
    }

    // One slim row: the line of a wait, when there is one, and "Encerrar turno" at the end. The
    // question "Encerrar mesmo?" takes the whole row while it is open.
    .row {
      display: flex;
      flex-wrap: wrap;
      align-items: center;
      gap: 8px 12px;

      .what {
        flex: 1 1 0;
        min-width: 0;
      }

      &:has([role='alertdialog']) .what {
        display: none;
      }
    }

    .row__end {
      flex: none;
      max-width: 100%;
      margin-left: auto;

      &:has([role='alertdialog']) {
        flex: 1 1 100%;
      }
    }
  `,
})
export class TurnBar {
  /** The player's own character while it acts; `null` when only the tabs are drawn (it is not its turn, or a creature's page is open). */
  readonly own = input<Combatant | null>(null);
  /** The tabs of what the player plays (MR-037, E9-12), drawn above when there is more than one. */
  readonly tabs = input<readonly MineTab[]>([]);
  readonly selected = input('');
  readonly busy = input(false);
  /** Extra Attack: the attacks that remain once the action is spent. */
  readonly attacksLeft = input(0);
  /** The beams or strikes still to make, `''` when there is none (`EndTurn` and `EndPart`). */
  readonly stillToMake = input('');
  /** The turn's options are being read again after a change: "Encerrar turno" and "Encerrar a minha parte" wait for them (`EndTurn.settling`, `EndPart.settling`). */
  readonly optionsSettling = input(false);
  readonly optionsUnread = input(false);
  /** The turn on screen: a confirmation that waits does not outlive it. */
  readonly turn = input('');
  /** An opportunity attack waits for an answer: the list of what is left and the end button say so instead. */
  readonly waiting = input('');
  /** The wait is the master's: the turn card says it once, so the bar does not. */
  protected readonly masterWait = computed(() => isMasterWait(this.waiting()));
  /** The character is surprised (W7-X): the button only passes the turn. */
  readonly surprised = input(false);

  /** In a joint turn, who else must end their part (labels; "o mestre" is the hidden one's). */
  readonly joint = input<readonly string[] | null>(null);

  readonly endTurn = output<void>();
  readonly select = output<string>();

  private readonly host = inject<ElementRef<HTMLElement>>(ElementRef);

  constructor() {
    // The bar covers the foot of the page: what is focused or scrolled into view stops above it.
    keepClear(() => this.host.nativeElement, 'bottom');
  }

  protected readonly asking = signal(false);
  protected readonly partLeft = computed(() => {
    const c = this.own();
    return c ? partLeftOf(c, this.surprised()) : '';
  });

  /** "O turno passa quando você e a Brisa encerrarem." */
  protected note(others: readonly string[]): string {
    return passNote(
      others.filter((o) => o !== 'o mestre'),
      others.includes('o mestre'),
    );
  }
}
