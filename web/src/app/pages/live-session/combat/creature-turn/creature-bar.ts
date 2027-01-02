import { Component, computed, input, output, signal } from '@angular/core';

import type { Combatant } from '../../../../../gen/meurpg/play/v1/combat_pb';
import { endLabel, partLeftSentence } from '../../../../core/combat/creature-names';
import { type MineTab } from '../../../../core/combat/mine';
import { partLeftOf } from '../../../../core/combat/joint-turn';
import { EndPart } from '../joint-turn/end-part';
import { MineTabs } from '../mine-tabs/mine-tabs';
import { EndTurn } from '../turn-panel/end-turn';

/**
 * The bar pinned to the bottom of the page of a creature's turn, on a phone and a tablet (MR-037, E9-12 states 3
 * and 6): the tabs of what the player plays and, when the creatures act, the one button that ends their turn
 * ("Encerrar a parte dos Lobos", "Encerrar a vez do Nanquim") or, for a commanded creature, the owner's turn
 * ("Encerrar turno"), outlined, 48 px and the full width. On a phone it
 * sits above the session's pinned tabs (`--mr-session-nav`, 0 where there are none). From 1024px
 * the tabs sit above the page and the button is in the card (`CreatureHero`), so this bar is not drawn.
 */
@Component({
  selector: 'app-creature-bar',
  imports: [EndPart, EndTurn, MineTabs],
  template: `
    <app-mine-tabs [tabs]="tabs()" [selected]="tab().id" [inert]="asking()" (select)="select.emit($event)" />
    @if (tab().command) {
      @if (ownerTurn(); as own) {
        @if (joint()) {
          <app-end-part [left]="partLeft()" [own]="own" [attacksLeft]="attacksLeft()" [stillToMake]="stillToMake()" [settling]="settling()" [turn]="turn()" [busy]="busy()" (asked)="asking.set($event)" (endPart)="endOwnTurn.emit()" />
        } @else {
        <app-end-turn
          [own]="own"
          [label]="surprised() ? 'Passar o turno' : 'Encerrar turno'"
          [attacksLeft]="attacksLeft()"
          [stillToMake]="stillToMake()"
          [surprised]="surprised()"
          [settling]="settling()"
          [unread]="unread()"
          [busy]="busy()"
          [waiting]="waiting()"
          [block]="true"
          (endTurn)="endOwnTurn.emit()"
        />
        }
      }
    } @else if (tab().state === 'turn') {
      @if (tab().members.length > 1) {
        <app-end-part
          [label]="label()"
          [heading]="label() + '?'"
          [confirmLabel]="label()"
          warning="Não dá para reabrir esta parte depois."
          [detail]="left()"
          [busy]="busy()"
          (asked)="asking.set($event)"
          (endPart)="endPart.emit()"
        />
      } @else {
        <app-end-turn [own]="tab().members[0]" [surprised]="surprisedIds().includes(tab().members[0].id)" [attacksLeft]="creatureAttacksLeft()" [settling]="creatureSettling()" [unread]="creatureUnread()" [label]="label()" [busy]="busy()" [waiting]="waiting()" [block]="true" (endTurn)="endPart.emit()" />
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
      padding: 10px var(--mr-gutter) 12px;
      border-top: 1px solid var(--mr-line);
      background: var(--mr-surface);

      @media (min-width: 1024px) {
        display: none;
      }
    }
  `,
})
export class CreatureBar {
  readonly tabs = input.required<readonly MineTab[]>();
  readonly tab = input.required<MineTab>();
  readonly busy = input(false);
  readonly waiting = input('');

  /** The owner, while their turn may be ended from a commanded creature's page (#874). */
  readonly ownerTurn = input<Combatant | null>(null);
  readonly attacksLeft = input(0);
  /** The beams or strikes still to make, `''` when there is none (`EndTurn` and `EndPart`). */
  readonly stillToMake = input('');
  readonly surprised = input(false);
  /** The creatures of the player's that are surprised, as far as this screen may know. */
  readonly surprisedIds = input<readonly string[]>([]);
  readonly settling = input(false);
  /** The attacks left in the routine of the tab's one creature, and its options being read again. */
  readonly creatureAttacksLeft = input(0);
  readonly creatureSettling = input(false);
  /** The options could not be read (`EndTurn.unread`): the owner's, and the one creature's. */
  readonly unread = input(false);
  readonly creatureUnread = input(false);
  /** The turn on screen: a confirmation that waits does not outlive it (`EndPart.turn`). */
  readonly turn = input('');
  readonly endOwnTurn = output<void>();
  /** In a joint turn, who else must end: the owner then ends only its part (asked first). */
  readonly joint = input<readonly string[] | null>(null);
  protected readonly partLeft = computed(() => {
    const own = this.ownerTurn();
    return own ? partLeftOf(own, this.surprised()) : '';
  });

  readonly select = output<string>();
  readonly endPart = output<void>();

  protected readonly label = computed(() => endLabel(this.tab().members));
  /** The question to end the part is open: the tabs are inert until it is answered. */
  protected readonly asking = signal(false);
  protected readonly left = computed(() =>
    partLeftSentence(this.tab().acting, this.surprisedIds()),
  );
}
