import {
  afterNextRender,
  Component,
  computed,
  DestroyRef,
  effect,
  ElementRef,
  inject,
  Injector,
  signal,
  untracked,
} from '@angular/core';
import { MatButtonModule } from '@angular/material/button';
import { MatIconModule } from '@angular/material/icon';

import type {
  GetTurnOptionsResponse,
  OpportunityOffer,
} from '../../../../../gen/meurpg/play/v1/combat_pb';
import { CombatClient } from '../../../../core/combat/combat-client';
import { ownCombatant } from '../../../../core/combat/combat-view';
import type { CombatState } from '../../../../core/combat/combat-state';
import {
  type ReactorAttack,
  attackLabel,
  playerQuestion,
  reactorIsOwn,
  spendText,
} from '../../../../core/combat/opportunity';
import { playerAutoPassText } from '../../../../core/combat/reaction-autopass';
import { waitSecondsLeft } from '../../../../core/combat/wait-age';
import { maneuverLine } from '../../../../core/effects/roll-die';
import { tieNumbers } from '../../../../core/format/text';
import { SheetFrame } from '../../../../shared/sheet/sheet-frame/sheet-frame';
import { injectSheet } from '../../../../shared/sheet/sheet-host';
import { givesWayToDie, givesWayWhenSettled } from '../settled-sheet';
import { ownDie } from '../../../../core/combat/die-first';
import { goneError } from '../../../../core/combat/gone-errors';

/** How often the prompt's countdown redraws, in ms. */
const CLOCK_TICK_MS = 1000;
/** How long the prompt waits for the reactor's attacks before it says they did not come. */
const OPPORTUNITY_READ_MS = 10_000;

/** What the page hands the opportunity prompt. */
export interface OpportunitySheetData {
  readonly campaignId: string;
  readonly encounterId: string;
  readonly offer: OpportunityOffer;
  readonly round: number;
  /** Reads the reactor's melee attacks with their numbers (its own `GetTurnOptions`) and the options they came from. */
  readonly load: () => Promise<{
    readonly attacks: readonly ReactorAttack[];
    readonly options: GetTurnOptionsResponse;
  }>;
  readonly state: CombatState;
}

/** What the prompt closes with: the attack the player chose (with the options it comes from), or nothing for "Não atacar". */
export type OpportunityAnswer = {
  readonly attackKey: string;
  readonly options: GetTurnOptionsResponse;
} | null;

/**
 * "O Goblin 2 está saindo do seu alcance. Ataque de oportunidade?" (E9-13): the
 * player's `alertdialog`, like Escudo's. The server detected the exit and made
 * the offer (`Encounter.opportunity_offers`); the page opens this by itself and it
 * cannot be closed without an answer. Focus starts on the safe "Não atacar" (with
 * its ring: it is a keyboard-style focus); the answers are stacked at the same width,
 * the first weapon's "Atacar com <arma>" the one filled button, with a line of numbers per
 * weapon above them ("Espada longa +5 · 1d8 + 3 cortante"). The weapons are read when the
 * prompt opens, and again on a reconnection or a change of the combat log with none listed: until they are in the attack buttons are
 * off and say why, and if a read fails or 10 s pass the prompt says so and offers "Tentar de novo" ("Não atacar" always works, so the offer is
 * never stuck). A chosen attack closes the prompt and hands over to the attack sheet, with
 * the mover as its target. It says what is spent (the reaction), never the target's armor
 * class. If the master answered or skipped meanwhile, it says so and only closes.
 */
@Component({
  selector: 'app-opportunity-sheet',
  imports: [MatButtonModule, MatIconModule, SheetFrame],
  template: `
    <app-sheet-frame title="Ataque de oportunidade" [subtitle]="subtitle()" icon="swords" [phone]="inSheet" [closable]="false" [focusableBody]="true">
      @if (error()) {
        <div class="mr-notice mr-notice--danger" role="alert">
          <mat-icon aria-hidden="true">error</mat-icon>
          <p>{{ error() }}</p>
        </div>
      }
      @if (gone()) {
        <p class="what" role="status">O mestre respondeu por você ou retirou a oferta: esse ataque de oportunidade não espera mais a sua resposta.</p>
      } @else {
        <p class="what">{{ question() }}</p>
        <p class="small">{{ spend() }}</p>
        <p class="small" role="status">{{ autoPass() }}</p>
        @if (attacks(); as list) {
          <ul class="weapons" aria-label="Seus ataques corpo a corpo">
            @for (a of list; track a.key) {
              <li><b>{{ a.name }}</b> {{ a.numbers }}</li>
            }
          </ul>
          @if (dieLine()) {
            <p class="mr-die-note"><mat-icon aria-hidden="true">casino</mat-icon><span>{{ dieLine() }}</span></p>
          }
        } @else if (readFailed()) {
          <p class="small" role="status">Não deu para ler os seus ataques. Dá para tentar de novo, ou não atacar.</p>
        } @else {
          <p class="small" role="status">Lendo os seus ataques…</p>
        }
      }
      <div foot>
        @if (gone()) {
          <button matButton="outlined" type="button" class="btn" data-initial-focus (click)="sheet.close(null)">Fechar</button>
        } @else {
          <div class="stack">
            <button #safe matButton="outlined" type="button" class="btn" data-initial-focus [disabled]="busy()" (click)="decline()">
              Não atacar
            </button>
            @if (attacks(); as list) {
              @for (a of list; track a.key; let first = $first) {
                @if (first) {
                  <button matButton="filled" type="button" class="btn" [disabled]="busy()" (click)="attack(a)">{{ label(a) }}</button>
                } @else {
                  <button matButton="outlined" type="button" class="btn" [disabled]="busy()" (click)="attack(a)">{{ label(a) }}</button>
                }
              }
            } @else if (readFailed()) {
              <button matButton="outlined" type="button" class="btn" data-retry (click)="read()">Tentar de novo</button>
            } @else {
              <button matButton="filled" type="button" class="btn btn--off" disabled disabledInteractive>Atacar</button>
            }
          </div>
        }
      </div>
    </app-sheet-frame>
  `,
  styleUrl: './opportunity-sheet.scss',
})
export class OpportunitySheet {
  private readonly api = inject(CombatClient);
  private readonly injector = inject(Injector);
  private readonly host = inject<ElementRef<HTMLElement>>(ElementRef);
  protected readonly sheet = injectSheet<OpportunitySheetData, OpportunityAnswer>();
  protected readonly data = this.sheet.data;
  protected readonly inSheet = this.sheet.inSheet;
  protected readonly busy = signal(false);
  /** A request in the air: Esc and the backdrop do not close the sheet under it. */
  protected readonly lockWhileBusy = effect(() => this.sheet.lock(this.busy()));
  protected readonly error = signal('');
  /** The attacks, once read; `null` while they come or when the read failed. */
  protected readonly attacks = signal<readonly (ReactorAttack & { numbers: string })[] | null>(
    null,
  );
  protected readonly readFailed = signal(false);
  private options: GetTurnOptionsResponse | null = null;
  /** The number of the newest read, and the clock of its wait. */
  private reads = 0;
  private readTimer: ReturnType<typeof setTimeout> | undefined;
  /** The reactor's table dice (Golpe Certeiro) for this attack, once read; none for an NPC (the server lists none). */
  protected readonly dieLine = signal('');
  /** The server passes the offer 30 s after its turn: the start of the offer's own entry, on the monotonic clock. */
  private readonly mono = signal(performance.now());
  private readonly clockTimer = setInterval(() => this.mono.set(performance.now()), CLOCK_TICK_MS);
  protected readonly autoPass = computed(() => {
    const w = this.data.state.encounter()?.reactionWindows.find((x) => x.id === this.data.offer.id);
    const seconds = w ? waitSecondsLeft(w, this.mono()) : null;
    return seconds === null ? '' : playerAutoPassText(seconds);
  });

  protected readonly subtitle = computed(() =>
    tieNumbers(`${this.data.offer.moverLabel} · Rodada ${this.data.round}`),
  );
  /** The reactor is the player's character (not one of their creatures): the page's own combatant is the reactor. */
  private readonly charReacts = computed(() => {
    const e = this.data.state.encounter();
    const own = e ? ownCombatant(e) : null;
    return reactorIsOwn(own, this.data.offer);
  });
  protected readonly question = computed(() => playerQuestion(this.data.offer, this.charReacts()));
  protected readonly spend = computed(() => spendText(this.data.offer, this.charReacts()));
  /** The offer is no longer in the combat: the master (or the turn) answered it. */
  protected readonly gone = computed(
    () =>
      !this.busy() &&
      !(this.data.state.encounter()?.opportunityOffers ?? []).some(
        (o) => o.id === this.data.offer.id,
      ),
  );

  constructor() {
    inject(DestroyRef).onDestroy(() => {
      clearInterval(this.clockTimer);
      clearTimeout(this.readTimer);
    });
    givesWayWhenSettled({ close: () => this.sheet.close(null) }, this.data.state, () =>
      this.gone(),
    );
    givesWayToDie(
      { close: () => this.sheet.close(null) },
      this.data.state,
      (e) => !this.busy() && !!ownDie(e, this.data.offer.reactorId),
    );
    void this.read();
    this.readOnTick();
    // The safe answer has the focus, and its ring: the sheet opens for a keyboard-style answer.
    this.focusSafe();
  }

  private focusSafe(): void {
    afterNextRender(
      () =>
        (
          this.host.nativeElement.querySelector('[data-initial-focus]') as HTMLButtonElement | null
        )?.focus({
          focusVisible: true,
        } as FocusOptions),
      { injector: this.injector },
    );
  }

  /** A `logTick` (a reconnection, any change of the log): with no attacks listed, they are read again, quietly. */
  private readOnTick(): void {
    const opened = this.data.state.logTick();
    effect(() => {
      if (this.data.state.logTick() !== opened) {
        untracked(() => {
          if (!this.attacks() && !this.gone()) {
            // The wait, the sentence and "Tentar de novo" stay as they are: only a press starts the 10 s again.
            void this.read(false);
          }
        });
      }
    });
  }

  /** Reads the attacks; `wait` starts the 10 s again. */
  protected async read(wait = true): Promise<void> {
    const mine = ++this.reads;
    if (wait) {
      this.readFailed.set(false);
      clearTimeout(this.readTimer);
      this.readTimer = setTimeout(() => this.readFailed.set(true), OPPORTUNITY_READ_MS);
    }
    try {
      this.list(await this.data.load());
    } catch {
      if (mine === this.reads) {
        clearTimeout(this.readTimer);
        this.readFailed.set(true);
      }
    }
  }

  /** The first answer that comes, late or not, lists the attacks; any other adds nothing. */
  private list({ attacks, options }: Awaited<ReturnType<OpportunitySheetData['load']>>): void {
    if (this.attacks()) {
      return;
    }
    clearTimeout(this.readTimer);
    // The list takes "Tentar de novo" off: its focus goes to the safe answer.
    if (document.activeElement?.hasAttribute('data-retry')) {
      this.focusSafe();
    }
    this.options = options;
    this.dieLine.set(maneuverLine(options.maneuverDice, 'attack'));
    // The numbers after the name: "+5 · 1d8 + 3 cortante".
    this.attacks.set(attacks.map((a) => ({ ...a, numbers: a.detail.replace(`${a.name} `, '') })));
  }

  protected label(a: ReactorAttack): string {
    return attackLabel(a);
  }

  protected async decline(): Promise<void> {
    if (this.busy()) {
      return;
    }
    this.busy.set(true);
    this.error.set('');
    try {
      this.data.state.apply(
        await this.api.moves.declineOpportunity(
          this.data.campaignId,
          this.data.encounterId,
          this.data.offer.id,
        ),
      );
      this.sheet.close(null);
    } catch (err) {
      this.error.set(goneError('offer', err, 'responder'));
    } finally {
      this.busy.set(false);
    }
  }

  protected attack(a: ReactorAttack): void {
    if (this.options) {
      this.sheet.close({ attackKey: a.key, options: this.options });
    }
  }
}
