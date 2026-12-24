import {
  ApplicationRef,
  ChangeDetectionStrategy,
  Component,
  DestroyRef,
  ElementRef,
  afterNextRender,
  booleanAttribute,
  computed,
  effect,
  inject,
  input,
  signal,
  untracked,
} from '@angular/core';
import { MatBottomSheet } from '@angular/material/bottom-sheet';
import { MatDialog } from '@angular/material/dialog';
import { MatIconModule } from '@angular/material/icon';
import { NgTemplateOutlet } from '@angular/common';

import { focusWithRing } from '../../../core/creatures/focus-ring';
import type { MapState } from '../../../core/maps/map-state';
import type { TokenMover } from '../../../core/maps/token-mover';
import { PHONE_QUERY, mediaQuery } from '../../../shared/map-view/media-query';
import { openSheet } from '../../../shared/sheet/sheet-host';
import { TokenMovePanel } from '../session-tokens/token-move-panel';
import { PlayerMoveSheet, type PlayerMoveSheetData } from './player-move-sheet';

/** How long the line that says the master freed or locked the moving stays, before the usual line comes back (C9-03). */
export const NOTICE_MS = 8000;

/**
 * Under the player's map (C9-01, C9-02, C9-03): one line that says who moves the tokens. With "Os jogadores movem os próprios
 * personagens" off (the map's default) it is "O mestre move os tokens agora." and there is no control; on, it says "Arraste Brisa no mapa
 * ou use “Mover Brisa”. Os outros ficam com o mestre." with the button "Mover Brisa", only for the player's own character. The button
 * opens the master's panel (direction pad, steps, the plan, the button that sends it): in the card on a computer, in a sheet on a phone.
 * When the sheet closes the focus goes back to "Mover Duda"; with no button, to the card's heading (in the scene's "Mapa" tab,
 * which has none, to the line, or, with the token gone and this component with it, to the map's section). Something else that holds
 * the focus by then, such as another sheet, keeps it.
 * When the master frees or locks the moving while the player looks, the line is a polite one-line notice for 8 s ("O mestre liberou:
 * agora você move Brisa." / "O mestre voltou a mover os tokens."), the focus stays where it was, and locking closes the panel without moving.
 * The server decides every move; there is no warning before sending a path across a marked square, only the result says it.
 */
@Component({
  changeDetection: ChangeDetectionStrategy.OnPush,
  selector: 'app-player-move',
  imports: [MatIconModule, NgTemplateOutlet, TokenMovePanel],
  template: `
    @if (state().map()) {
      <div class="pm" [class.pm--paired]="paired()">
        <!-- One element for the three lines: the focus it may get when the sheet closes stays when the notice gives way. -->
        <p
          class="pm__line"
          tabindex="-1"
          [class.pm__line--notice]="notice()"
          [class.pm__line--free]="notice()?.free"
        >
          @if (notice(); as n) {
            <mat-icon aria-hidden="true">{{ n.free ? 'open_with' : 'lock' }}</mat-icon>{{ n.text }}
          } @else if (canMove()) {
            <mat-icon aria-hidden="true">open_with</mat-icon>{{ freeLine() }}
          } @else {
            <mat-icon aria-hidden="true">lock</mat-icon>O mestre move os tokens agora.
          }
        </p>
        @if (paired()) {
          <div class="pm__two">
            <ng-container *ngTemplateOutlet="go" />
            <div class="pm__neighbour"><ng-content /></div>
          </div>
        } @else {
          <ng-container *ngTemplateOutlet="go" />
        }
        @if (canMove() && open() && !phone()) {
          <app-token-move-panel [mover]="mover()" (closed)="stop()" />
        }
        <p class="mr-visually-hidden" role="status" aria-live="polite">{{ announced() }}</p>
      </div>
    }
    <ng-template #go>
      @if (canMove() && !open()) {
        <button type="button" class="pm__go" (click)="start()">
          <mat-icon aria-hidden="true">open_with</mat-icon
          ><span class="pm__label">Mover {{ name() }}</span>
        </button>
      }
    </ng-template>
  `,
  styleUrl: './player-move.scss',
})
export class PlayerMove {
  private readonly dialog = inject(MatDialog);
  private readonly bottomSheet = inject(MatBottomSheet);
  private readonly host = inject<ElementRef<HTMLElement>>(ElementRef).nativeElement;
  /** Outlives this component: it is gone when the sheet closes because the token left the map. */
  private readonly appInjector = inject(ApplicationRef).injector;

  readonly mover = input.required<TokenMover>();
  readonly state = input.required<MapState>();
  readonly characterId = input.required<string>();
  /** The player's character, in "Mover Brisa". */
  readonly name = input.required<string>();
  /** The map takes a drag of the player's own token (a computer: the phone moves with the button). */
  readonly drag = input(false);
  /**
   * The phone's map card (#1645): no rule above the line, and the button takes the left half of a row whose right half is what is
   * projected into this component. Each half keeps its place and size when the other is absent.
   */
  readonly paired = input(false, { transform: booleanAttribute });

  protected readonly phone = mediaQuery(PHONE_QUERY);
  protected readonly open = signal(false);
  protected readonly notice = signal<{ readonly text: string; readonly free: boolean } | null>(
    null,
  );
  protected readonly announced = signal('');
  /** The master's switch for this map. */
  protected readonly canMove = computed(() => this.state().map()?.playersMoveTokens === true);
  protected readonly freeLine = computed(() =>
    this.drag()
      ? `Arraste ${this.name()} no mapa ou use “Mover ${this.name()}”. Os outros ficam com o mestre.`
      : `Use “Mover ${this.name()}”. Os outros ficam com o mestre.`,
  );

  private seen: boolean | null = null;
  private timer: ReturnType<typeof setTimeout> | null = null;

  constructor() {
    const destroyRef = inject(DestroyRef);
    destroyRef.onDestroy(() => this.forgetTimer());
    // The switch changes under the player's eyes: the one-line notice for 8 s, and a locked map puts the panel away.
    effect(() => {
      const now = this.canMove();
      untracked(() => {
        const before = this.seen;
        this.seen = now;
        if (before === null || before === now) {
          return;
        }
        if (!now) {
          this.open.set(false);
          this.mover().clear();
        }
        const text = now
          ? `O mestre liberou: agora você move ${this.name()}.`
          : 'O mestre voltou a mover os tokens.';
        this.announced.set(text);
        this.notice.set({ text, free: now });
        this.forgetTimer();
        this.timer = setTimeout(() => {
          this.notice.set(null);
          this.announced.set('');
        }, NOTICE_MS);
      });
    });
  }

  private forgetTimer(): void {
    if (this.timer !== null) {
      clearTimeout(this.timer);
      this.timer = null;
    }
  }

  /** "Mover Brisa": the panel, with the player's own token as the one chosen. */
  protected start(): void {
    const mover = this.mover();
    mover.clear();
    mover.pick(this.characterId());
    if (!this.phone()) {
      this.open.set(true);
      return;
    }
    const characterId = this.characterId();
    const data: PlayerMoveSheetData = {
      mover,
      name: this.name(),
      // A token the master hid or took off the map closes the sheet like the switch turned off.
      canMove: () =>
        this.canMove() &&
        this.state()
          .tokens()
          .some((t) => t.characterId === characterId && !t.creatureId),
    };
    this.open.set(true);
    const region = this.host.closest('section');
    openSheet<PlayerMoveSheet, PlayerMoveSheetData, undefined>(
      this.dialog,
      this.bottomSheet,
      PlayerMoveSheet,
      // The opener leaves the DOM while the sheet is up: the focus is put back here, not by the sheet.
      { data, ariaLabel: `Mover ${this.name()}`, labelledBy: 'move-title', restoreFocus: false },
    ).subscribe(() => {
      this.stop();
      this.focusAfterSheet(region);
    });
  }

  private focusAfterSheet(region: HTMLElement | null): void {
    afterNextRender(
      () => {
        if (this.focusIsHeld()) {
          return;
        }
        const own = this.host.isConnected ? this.host : null;
        const target =
          own?.querySelector<HTMLElement>('.pm__go') ??
          region?.querySelector<HTMLElement>('h2[tabindex="-1"]') ??
          own?.querySelector<HTMLElement>('.pm__line') ??
          region;
        if (region && target === region) {
          target.tabIndex = -1;
        }
        focusWithRing(target);
      },
      { injector: this.appInjector },
    );
  }

  /** True when the focus is on something still in the page, or another sheet or dialog is up (the group check's opens by itself and
   * takes this one's place): it is theirs. */
  private focusIsHeld(): boolean {
    const page = this.host.ownerDocument;
    const active = page.activeElement;
    return (
      (active !== null && active !== page.body && active.isConnected) ||
      page.querySelector('mat-dialog-container, mat-bottom-sheet-container') !== null
    );
  }

  protected stop(): void {
    this.open.set(false);
    this.mover().clear();
  }
}
