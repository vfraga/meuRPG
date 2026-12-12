import { Overlay } from '@angular/cdk/overlay';
import { ComponentPortal } from '@angular/cdk/portal';
import {
  ChangeDetectionStrategy,
  Component,
  ElementRef,
  DestroyRef,
  Injector,
  computed,
  effect,
  inject,
  input,
  signal,
  untracked,
  viewChild,
} from '@angular/core';
import { MatBottomSheet } from '@angular/material/bottom-sheet';
import { filter } from 'rxjs';

import type { Combatant } from '../../../../../gen/meurpg/play/v1/combat_pb';
import {
  CUTTING_WORDS_NAME,
  CuttingWordsClient,
  cuttingWordsDeadReason,
} from '../../../../core/characters/cutting-words';
import { isDead, isDown } from '../../../../core/combat/combat-view';
import { CombatReread } from '../../../../core/combat/combat-reread';
import { CuttingWordsControl } from '../../../../core/combat/cutting-words-control';
import { PHONE_QUERY, mediaQuery } from '../../../../shared/map-view/media-query';
import { openBottomSheet } from '../../../../shared/sheet/sheet-host';
import { ActionRow } from '../action-groups/action-row';
import {
  CUTTING_WORDS_SHEET,
  CuttingWordsSheet,
  type CuttingWordsSheetData,
} from './cutting-words-sheet';

/** The widest the anchored panel is. */
const PANEL_WIDTH = 360;
/** The app bar's height: the row never sits under it when the panel opens. */
const APP_BAR = 72;
/** The panel keeps this far from the viewport's edge. */
const VIEWPORT_MARGIN = 8;

/**
 * The bard's row of Palavras de Interrupção (#1524), read from the own combatant's `cuttingWords` (never the turn options): the
 * sentence of what it is set to and the button of the settings sheet. There is no action button: the window opens by itself.
 */
@Component({
  selector: 'app-cutting-words-row',
  imports: [ActionRow],
  changeDetection: ChangeDetectionStrategy.OnPush,
  template: `
    @if (show() && own().cuttingWords) {
    <app-action-row
      [name]="name"
      economy="reaction"
      [detail]="detail()"
      [sentence]="control.sentence()"
      [off]="!!reason()"
      [reason]="reason()"
      settings="Ajustes de Palavras de Interrupção"
      [settingsOpen]="open()"
      [settingsDead]="dead()"
      (settingsPress)="toggle()"
    />
    <!-- On the page from the start for the one row that shows (a bard's), so a screen reader announces what the master changed. -->
    <span class="mr-visually-hidden" role="status">{{ control.masterNote() }}</span>
    }
  `,
  host: { style: 'display: block; scroll-margin-top: 72px' },
})
export class CuttingWordsRow {
  /** The player's own combatant: its `cuttingWords` is the row's value. */
  readonly own = input.required<Combatant>();
  readonly campaignId = input.required<string>();
  /** A Cutting Words window of this bard is open now (the view's open reaction windows). */
  readonly windowOpen = input(false);
  /** The place is the row's now (a phone's turn card or the rail from 1024 px): one place at a time. */
  readonly show = input(true);

  protected readonly name = CUTTING_WORDS_NAME;
  private readonly client = inject(CuttingWordsClient);
  private readonly reread = inject(CombatReread);
  private readonly overlay = inject(Overlay);
  private readonly bottomSheet = inject(MatBottomSheet);
  private readonly injector = inject(Injector);
  private readonly phone = mediaQuery(PHONE_QUERY);
  private readonly host = inject<ElementRef<HTMLElement>>(ElementRef);
  private readonly row = viewChild(ActionRow);
  private closeSheet: (() => void) | null = null;

  protected readonly open = signal(false);
  protected readonly control = new CuttingWordsControl(
    () => this.own().cuttingWords,
    (change) => this.client.set(this.campaignId(), this.own().characterId, change),
    () => this.windowOpen(),
    () => this.reread.run(),
  );
  protected readonly dead = computed(() => isDead(this.own()));
  protected readonly detail = computed(() => {
    const n = this.own().cuttingWords?.usesLeft ?? 0;
    // The board draws no uses line for a dead bard or one with none left: the reason says it.
    if (n <= 0 || this.dead()) {
      return '';
    }
    return `${n} ${n === 1 ? 'uso' : 'usos'}`;
  });
  /** Why no window can open now, or `''`: the row goes to its unavailable look, the settings button stays live. */
  protected readonly reason = computed(() => {
    const me = this.own();
    if (isDead(me)) {
      return cuttingWordsDeadReason(me.label);
    }
    if ((me.cuttingWords?.usesLeft ?? 0) <= 0) {
      return 'Sem usos de Inspiração de Bardo: nenhuma janela abre até um descanso.';
    }
    if (me.reactionUsed) {
      return 'Reação usada: nenhuma janela abre até a sua próxima vez.';
    }
    return isDown(me) ? `${me.label} está a 0 PV: nenhuma janela abre agora.` : '';
  });

  constructor() {
    effect(() => this.control.sync());
    // Three copies of the row exist, one shown: a hidden one saw the user's own change as the master's.
    effect(() => {
      if (this.show()) {
        untracked(() => this.control.rebase());
      }
    });
    inject(DestroyRef).onDestroy(() => this.closeSheet?.());
  }

  protected toggle(): void {
    if (this.dead()) {
      return;
    }
    if (this.closeSheet) {
      this.closeSheet();
    } else if (this.phone()) {
      this.openBottomSheet();
    } else {
      this.openPanel();
    }
  }

  private openBottomSheet(): void {
    const ref = openBottomSheet<CuttingWordsSheet, CuttingWordsSheetData, void>(
      this.bottomSheet,
      CuttingWordsSheet,
      {
        data: { control: this.control, close: () => ref.dismiss(), panel: false },
        ariaLabel: this.name,
        labelledBy: 'cw-title',
      },
    );
    this.closeSheet = () => ref.dismiss();
    this.open.set(true);
    ref.afterDismissed().subscribe(() => this.opened(false));
  }

  /** From 768 px: a panel under the whole row, anchored on its bottom edge, never wider than the rail's column it sits in. */
  private openPanel(): void {
    const gear = this.row()?.gear()?.nativeElement;
    if (!gear) {
      return;
    }
    const anchor = this.host.nativeElement;
    const column = gear.closest('.player__blocks')?.getBoundingClientRect().width ?? PANEL_WIDTH;
    const ref = this.overlay.create({
      positionStrategy: this.overlay
        .position()
        .flexibleConnectedTo(anchor)
        .withPositions([
          { originX: 'end', originY: 'bottom', overlayX: 'end', overlayY: 'top', offsetY: 4 },
        ])
        .withPush(false)
        .withFlexibleDimensions(true)
        .withViewportMargin(VIEWPORT_MARGIN),
      scrollStrategy: this.overlay.scrollStrategies.reposition(),
      hasBackdrop: true,
      backdropClass: 'cdk-overlay-transparent-backdrop',
      width: Math.min(PANEL_WIDTH, column),
    });
    const close = () => {
      ref.dispose();
      this.opened(false);
      gear.focus();
    };
    const data: CuttingWordsSheetData = { control: this.control, close, panel: true };
    const sheet = ref.attach(
      new ComponentPortal(
        CuttingWordsSheet,
        null,
        Injector.create({
          parent: this.injector,
          providers: [{ provide: CUTTING_WORDS_SHEET, useValue: data }],
        }),
      ),
    );
    sheet.changeDetectorRef.detectChanges();
    this.showWithRow(ref.overlayElement, anchor, () => ref.updatePosition());
    ref.backdropClick().subscribe(close);
    ref
      .keydownEvents()
      .pipe(filter((e) => e.key === 'Escape'))
      .subscribe((e) => {
        e.preventDefault();
        close();
      });
    this.closeSheet = close;
    this.open.set(true);
    ref.overlayElement.querySelector<HTMLElement>('h2')?.focus();
  }

  /**
   * The row and the panel are both in view: when the row is under the app bar, or the room under the row is less than the panel
   * needs (the panel shrinks to the room, so its own height cannot say it), the row scrolls to just under the bar (`scroll-margin-top`).
   */
  private showWithRow(panel: HTMLElement, row: HTMLElement, update: () => void): void {
    const rect = row.getBoundingClientRect();
    const needed = panel.firstElementChild?.scrollHeight ?? 0;
    const room = window.innerHeight - VIEWPORT_MARGIN - rect.bottom;
    if (rect.top >= APP_BAR && needed <= room) {
      return;
    }
    row.scrollIntoView({ block: 'start', behavior: 'instant' });
    update();
  }

  private opened(open: boolean): void {
    this.open.set(open);
    if (!open) {
      this.closeSheet = null;
    }
  }
}
