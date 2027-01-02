import { Component, ElementRef, computed, effect, input, output, viewChild } from '@angular/core';
import { MatIconModule } from '@angular/material/icon';

import type { Combatant, Encounter } from '../../../../../gen/meurpg/play/v1/combat_pb';
import {
  creatureTurnTitle,
  endLabel as endLabelOf,
  groupFeminine,
  groupName,
  partLeftSentence,
} from '../../../../core/combat/creature-names';
import { roundLabel, turnBanner } from '../../../../core/combat/combat-view';
import { type MineTab } from '../../../../core/combat/mine';
import { partLeftOf } from '../../../../core/combat/joint-turn';
import { tieNumbers } from '../../../../core/format/text';
import { mediaQuery } from '../../../../shared/map-view/media-query';
import { EndPart } from '../joint-turn/end-part';
import { EndTurn } from '../turn-panel/end-turn';

/**
 * The card on top of the page of a creature's turn (MR-037, E9-12 states 3 and 6): "Vez dos seus Lobos atrozes",
 * "Depois de vocês: Nanquim" and, from 1024px, the end button (on a phone it is in the pinned bar, with the tabs).
 * It is a live region, so a turn change is heard once, and the title takes the focus when the turn arrives.
 * Off its turn it says where the creatures stand ("esperam a vez deles", "já agiram"). Like the character's card, it
 * has a 2px accent frame while it acts. The end button is "Encerrar a parte dos Lobos" for a group (a joint
 * turn: it ends the part of each member who still acts) and "Encerrar a vez do Nanquim" for one creature.
 */
@Component({
  selector: 'app-creature-hero',
  imports: [EndPart, EndTurn, MatIconModule],
  template: `
    <section
      class="hero"
      [class.hero--turn]="framed()"
      [class.hero--command]="command()"
      [attr.aria-label]="region()"
    >
      @if (!command() || !desktop()) {
        <span class="mr-label hero__kicker">{{ round() }} · {{ encounter().name }}</span>
      }
      <div class="hero__banner" role="status" aria-live="polite">
        <h2 #hero class="hero__title" tabindex="-1">{{ title() }}</h2>
      </div>
      @if (command() && desktop()) {
        <p class="hero__next hero__line">{{ commandLine() }}</p>
        @if (ownerTurn(); as own) {
          <div class="hero__end hero__end--side">
            @if (joint()) {
              <app-end-part [left]="partLeft()" [own]="own" [attacksLeft]="attacksLeft()" [stillToMake]="stillToMake()" [settling]="settling()" [turn]="turn()" [busy]="busy()" (asked)="asked.emit($event)" (endPart)="endOwnTurn.emit()" />
            } @else {
              <app-end-turn
                [own]="own"
                [label]="ownerLabel()"
                [filled]="true"
                [attacksLeft]="attacksLeft()"
                [stillToMake]="stillToMake()"
                [surprised]="surprised()"
                [settling]="settling()"
                [unread]="unread()"
                [busy]="busy()"
                [waiting]="waiting()"
                (endTurn)="endOwnTurn.emit()"
              />
            }
          </div>
        }
      }
      @if (after(); as a) {
        <p class="hero__next">{{ a }}</p>
      }
      @if (note()) {
        <div class="mr-notice mr-notice--warning hero__notice" role="status">
          <mat-icon aria-hidden="true">hourglass_top</mat-icon>
          <p>{{ note() }}</p>
        </div>
      }
      @if (desktop() && acting() && !command()) {
        <div class="hero__end">
          @if (group()) {
            <app-end-part
              [label]="endLabel()"
              [heading]="endLabel() + '?'"
              [confirmLabel]="endLabel()"
              warning="Não dá para reabrir esta parte depois."
              [detail]="left()"
              [busy]="busy()"
              (asked)="asked.emit($event)"
              (endPart)="endPart.emit()"
            />
          } @else {
            <app-end-turn [own]="tab().members[0]" [surprised]="surprisedIds().includes(tab().members[0].id)" [attacksLeft]="creatureAttacksLeft()" [settling]="creatureSettling()" [unread]="creatureUnread()" [label]="endLabel()" [busy]="busy()" [waiting]="waiting()" (endTurn)="endPart.emit()" />
          }
        </div>
      }
    </section>
  `,
  styleUrl: './creature-hero.scss',
})
export class CreatureHero {
  readonly encounter = input.required<Encounter>();
  readonly tab = input.required<MineTab>();
  readonly busy = input(false);
  /** The turn waits for an answer ("Esperando a reação do mestre"): the end button is off. */
  readonly waiting = input('');
  /** What the turn waits for, and what the last move said: lines under the title. */
  readonly note = input('');

  /** A commanded creature's header has the owner's own "Encerrar turno" (#874): the owner while its turn may be ended. */
  readonly ownerTurn = input<Combatant | null>(null);
  /** The master's page: it is the owner's turn and its end button is elsewhere; the region names the owner. */
  readonly actingFor = input('');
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

  /** "Encerrar a parte dos Lobos" / "Encerrar a vez do Nanquim": the whole tab ends. */
  readonly endPart = output<void>();
  /** The question to end the part is open (the tabs above are inert until it is answered). */
  readonly asked = output<boolean>();

  private readonly heading = viewChild<ElementRef<HTMLElement>>('hero');
  protected readonly desktop = mediaQuery('(min-width: 1024px)');

  protected readonly command = computed(() => !!this.tab().command);
  protected readonly acting = computed(() => this.tab().state === 'turn');
  protected readonly framed = computed(() =>
    this.command() ? !!this.ownerTurn() || !!this.actingFor() : this.acting(),
  );
  protected readonly region = computed(() =>
    this.actingFor() ? `Vez das criaturas de ${this.actingFor()}` : 'Vez das suas criaturas',
  );
  /** "Rodada 2 · Torre de Vidro · depois de você: Goblin 1". */
  protected readonly commandLine = computed(() => {
    const mine = this.ownerTurn() || this.actingFor();
    const after = mine ? turnBanner(this.encounter()).after : null;
    const where = `${this.round()} · ${this.encounter().name}`;
    return after ? `${where} · ${this.tab().command?.after}: ${after.name}` : where;
  });
  protected readonly ownerLabel = computed(() =>
    this.surprised() ? 'Passar o turno' : 'Encerrar turno',
  );
  protected readonly partLeft = computed(() => {
    const own = this.ownerTurn();
    return own ? partLeftOf(own, this.surprised()) : '';
  });
  protected readonly group = computed(() => this.tab().members.length > 1);
  protected readonly round = computed(() => tieNumbers(roundLabel(this.encounter().round)));
  protected readonly name = computed(() => groupName(this.tab().members));
  protected readonly title = computed(() => {
    const t = this.tab();
    if (t.command) {
      return t.command.title;
    }
    if (t.state === 'turn') {
      return creatureTurnTitle(this.encounter(), t.members, true);
    }
    const several = t.members.length > 1;
    const fem = groupFeminine(t.members);
    const who = several
      ? `${fem ? 'As suas' : 'Os seus'} ${this.name()}`
      : `${fem ? 'A sua' : 'O seu'} ${this.name()}`;
    return t.state === 'done'
      ? `${who} já ${several ? 'agiram' : 'agiu'}`
      : `${who} ${several ? 'esperam' : 'espera'} a vez ${several ? 'deles' : 'dele'}`;
  });
  /** "Depois de vocês: Nanquim": who plays after this turn. */
  protected readonly after = computed(() => {
    if (!this.acting()) {
      return '';
    }
    const after = turnBanner(this.encounter()).after;
    return after ? `${this.group() ? 'Depois de vocês' : 'Depois de você'}: ${after.name}` : '';
  });
  protected readonly endLabel = computed(() => endLabelOf(this.tab().members));
  /** What a part still has, for the question before ending it. */
  protected readonly left = computed(() =>
    partLeftSentence(this.tab().acting, this.surprisedIds()),
  );

  constructor() {
    // Focus moves to the title when the turn arrives, once, so the next Tab reaches the blocks; and when a commanded
    // creature's page opens, as the button that opened it may be gone ("Abrir" on the owner's tab).
    let was = '';
    effect(() => {
      const now = this.command() || this.acting() ? this.tab().id : '';
      if (now && now !== was) {
        queueMicrotask(() => this.heading()?.nativeElement.focus({ preventScroll: true }));
      }
      was = now;
    });
  }
}
