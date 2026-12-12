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

/** The panel sits this far under the row. */
const PANEL_GAP = 4;
/** The radio list shows at least this many whole options when it has to scroll. */
const MIN_OPTIONS = 2;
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
  host: { style: 'display: block; scroll-margin-top: var(--mr-app-bar-height)' },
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

  /** From 768 px: a panel under the whole row, its left and right edges the row's. */
  private openPanel(): void {
    const gear = this.row()?.gear()?.nativeElement;
    if (!gear) {
      return;
    }
    const anchor = this.host.nativeElement;
    const ref = this.overlay.create({
      positionStrategy: this.overlay
        .position()
        .flexibleConnectedTo(anchor)
        .withPositions([
          {
            originX: 'start',
            originY: 'bottom',
            overlayX: 'start',
            overlayY: 'top',
            offsetY: PANEL_GAP,
          },
        ])
        .withPush(false)
        .withFlexibleDimensions(true)
        .withViewportMargin(VIEWPORT_MARGIN),
      scrollStrategy: this.overlay.scrollStrategies.reposition(),
      hasBackdrop: true,
      backdropClass: 'cdk-overlay-transparent-backdrop',
      width: anchor.getBoundingClientRect().width,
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
   * The row and the whole panel are in view. When the row is under the app bar, or the room under it is less than the panel needs,
   * the row scrolls to just under the bar (`scroll-margin-top`); when the page cannot give more room (a sticky rail), the radio list
   * takes the room that is left (down to `MIN_OPTIONS` whole options) and scrolls inside. When even that leaves the panel taller than
   * the room under the row (a short screen), the panel is capped to the room (`--cw-panel-height`): its header stays and the rest
   * scrolls inside it. The panel always opens under the row, never over it.
   */
  private showWithRow(pane: HTMLElement, row: HTMLElement, update: () => void): void {
    // The app bar's height has one source, the token that sizes the bar and sets this row's `scroll-margin-top`.
    const bar = parseFloat(getComputedStyle(row).getPropertyValue('--mr-app-bar-height')) || 0;
    const sheet = pane.firstElementChild as HTMLElement | null;
    const room = () =>
      window.innerHeight - VIEWPORT_MARGIN - row.getBoundingClientRect().bottom - PANEL_GAP;
    if (row.getBoundingClientRect().top < bar || (sheet?.offsetHeight ?? 0) > room()) {
      row.scrollIntoView({ block: 'start', behavior: 'instant' });
      update();
    }
    const list = sheet?.querySelector<HTMLElement>('.cw__group');
    const over = (sheet?.offsetHeight ?? 0) - room();
    if (list && over > 0) {
      list.style.setProperty(
        '--cw-list-max',
        `${Math.max(list.offsetHeight - over, this.minList(list))}px`,
      );
      update();
    }
    // `scrollHeight`: the pane may cut the sheet to the room it has, and its content then overflows.
    if (sheet && sheet.scrollHeight > room()) {
      sheet.style.setProperty('--cw-panel-height', `${Math.max(room(), 0)}px`);
      update();
    }
  }

  /** The height that shows the caption and `MIN_OPTIONS` whole options. */
  private minList(list: HTMLElement): number {
    const options = list.querySelectorAll<HTMLElement>('.cw__option');
    const last = options[Math.min(MIN_OPTIONS, options.length) - 1];
    return last ? last.offsetTop - list.offsetTop + last.offsetHeight : 0;
  }

  private opened(open: boolean): void {
    this.open.set(open);
    if (!open) {
      this.closeSheet = null;
    }
  }
}
