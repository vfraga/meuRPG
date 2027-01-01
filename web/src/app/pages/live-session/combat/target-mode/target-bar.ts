import {
  ChangeDetectionStrategy,
  Component,
  ElementRef,
  Injector,
  afterNextRender,
  computed,
  effect,
  inject,
  input,
  untracked,
  viewChild,
} from '@angular/core';
import { MatButtonModule } from '@angular/material/button';
import { MatIconModule } from '@angular/material/icon';

import { OptionsReading } from '../../../../shared/sheet/options-reading';
import { OverLimitLine } from '../../../../shared/rule-warning/outside-rule-note';
import { clearBelowBar, keepClear } from '../../../../shared/scroll-clearance/scroll-clearance';
import type { TargetRule } from '../../../../core/combat/cast-flow';
import type { PickNote } from '../../../../shared/combat-map/combat-map';
import type { TargetMode } from './target-mode';

let nextId = 0;

/** A choice of one: the slot takes a single target (the master may still go past it). */
function takesOne(rule: TargetRule | undefined): boolean {
  return !!rule && rule.kind !== 'darts' && rule.max === 1;
}

/**
 * Why a tapped creature cannot be the target: in the bar's own line, since a chip over a narrow map would cover a token.
 * A rule the master may go past is said on the laptop's card too, where the chip only says "Alvo".
 */
function tappedWhy(variant: 'bar' | 'card', note: PickNote | null): string | undefined {
  return variant === 'bar' || note?.warn ? note?.text : undefined;
}

/**
 * What waits for a tap on the map (C7-04 on a phone, C7-05 from 1024px): the ask ("Escolha o alvo · Raio de Fogo", "Mísseis
 * Mágicos · 2 de 3 dardos"), then the target named before the roll, "Escolher na lista" (the sheet's own list: the keyboard and
 * screen-reader path, and the fallback), "Desfazer" for the darts, and "Cancelar" | "Confirmar". "Confirmar" is the one filled
 * button once the target is chosen (every dart placed). On a phone it is the bar above the pinned nav, in the place of the
 * turn's bar; on a laptop a card under the rail's action tabs. A region with a polite status ("2 de 3 dardos"); the focus
 * comes to it when the choice starts.
 */
@Component({
  changeDetection: ChangeDetectionStrategy.OnPush,
  selector: 'app-target-bar',
  imports: [MatButtonModule, MatIconModule, OptionsReading, OverLimitLine],
  template: `
    @if (mode().session(); as s) {
      <section class="box" [class.box--card]="variant() === 'card'" aria-label="Escolha do alvo" [attr.aria-describedby]="mode().over() ? overId : null" tabindex="-1" (keydown.escape)="mode().cancel()">
        <div class="head">
          <mat-icon class="head__icon" aria-hidden="true">{{ s.rule.kind === 'darts' ? 'auto_fix_high' : 'my_location' }}</mat-icon>
          <div class="head__text">
            <b #head class="head__title" tabindex="-1">{{ title() }}</b>
            <div class="head__hint">
              <span class="head__words" [class.head__words--under]="s.reading">
                @if (warned()) {
                  <mat-icon class="head__gavel" aria-hidden="true">gavel</mat-icon>
                }
                @if (lead(); as side) {
                <mat-icon class="head__gavel head__side" aria-hidden="true">handshake</mat-icon>
                <b>{{ side }}</b>
              }
              {{ mode().said() || hint() }}
              </span>
              <app-options-reading [reading]="s.reading" [lineId]="readingId" [announces]="false" />
            </div>
          </div>
        </div>
        <app-over-limit [id]="overId" [text]="mode().over()" />
        <div class="links">
          @if (mode().several() && mode().picks().length > 0) {
            <button type="button" class="link" (click)="mode().undo()">
              <mat-icon aria-hidden="true">history</mat-icon>Desfazer
            </button>
          }
          @if (confirms()) {
            <button type="button" class="link" (click)="mode().list()">
              <mat-icon aria-hidden="true">checklist</mat-icon>Escolher na lista
            </button>
          }
        </div>
        <div class="pair">
          <button matButton="outlined" type="button" class="pair__btn" (click)="mode().cancel()">
            <mat-icon aria-hidden="true">close</mat-icon>Cancelar
          </button>
          @if (confirms()) {
            <button
              [matButton]="mode().ready() ? 'filled' : 'outlined'"
              type="button"
              class="pair__btn"
              [class.mr-button--off]="!mode().ready()"
              disabledInteractive
              [disabled]="!mode().ready()"
              [attr.aria-describedby]="s.reading ? readingId : null"
              (click)="mode().confirm()"
            >
              <mat-icon aria-hidden="true">check</mat-icon>Confirmar
            </button>
          } @else {
            <button type="button" class="link link--inline" (click)="mode().list()">
              <mat-icon aria-hidden="true">checklist</mat-icon>Escolher na lista
            </button>
          }
        </div>
        <span class="mr-visually-hidden" role="status" aria-live="polite">{{ s.reading || mode().said() || mode().status() }}</span>
      </section>
    }
  `,
  styles: `
    :host {
      display: block;
    }

    :host(.bar) {
      position: sticky;
      bottom: var(--mr-session-nav, 0px);
      z-index: 5;
      margin: 0 calc(var(--mr-gutter) * -1);
      padding: 10px var(--mr-gutter);
      border-top: 2px solid var(--mr-accent);
      background: var(--mr-surface);

      @media (min-width: 1024px) {
        display: none;
      }
    }

    .box {
      display: flex;
      flex-direction: column;
      gap: 2px;
    }

    // The rail's card: bordered in the accent, under the tabs.
    .box--card {
      gap: 8px;
      margin-block: 12px;
      padding: 12px 16px;
      border: 2px solid var(--mr-accent);
      border-radius: var(--mr-radius-lg, 12px);
    }

    .head {
      display: flex;
      align-items: center;
      gap: 10px;
    }

    .head__icon {
      flex: none;
      color: var(--mr-accent-text);
    }

    .head__text {
      display: flex;
      flex: 1;
      flex-direction: column;
      min-width: 0;
    }

    .head__title {
      font-size: var(--mr-font-16);
      line-height: 21px;
      outline-offset: 2px;
    }

    .head__gavel {
      width: 16px;
      height: 16px;
      font-size: var(--mr-font-16);
      vertical-align: text-bottom;
      color: var(--mr-warning-ink);
    }

    // As many lines as the words take: a cantrip made with a weapon says all it adds, four or five on a phone (#868), and
    // the server's words are read whole.
    .head__side {
      color: var(--mr-ink);
    }

    .head__hint {
      position: relative;
      font-size: var(--mr-font-14);
      line-height: 19px;
      color: var(--mr-ink);
    }

    // Under the line that says the options are being read, keeping the room it had.
    .head__words--under {
      visibility: hidden;
    }

    .links {
      display: flex;
      flex-wrap: wrap;
      align-items: center;
      gap: 0 12px;
    }

    .links:empty {
      display: none;
    }

    .link {
      display: inline-flex;
      align-items: center;
      gap: 6px;
      min-height: 44px;
      padding: 0 4px;
      border: 0;
      background: transparent;
      color: var(--mr-accent-text);
      font: inherit;
      font-weight: 700;
      cursor: pointer;
    }

    .link:focus-visible {
      outline: 2px solid var(--mr-focus);
      outline-offset: 2px;
    }

    .pair {
      display: grid;
      grid-template-columns: 1fr 1fr;
      gap: 8px;
    }

    .pair__btn {
      --mat-button-outlined-container-height: 48px;
      --mat-button-filled-container-height: 48px;
      --mat-button-outlined-outline-color: var(--mr-control-line);
      --mat-button-outlined-label-text-color: var(--mr-ink);
      --mat-button-outlined-disabled-label-text-color: var(--mr-ink-muted);
      --mat-button-outlined-disabled-outline-color: var(--mr-control-line);
      width: 100%;
      min-width: 0;
    }

    .pair__btn.mr-button--off {
      border-style: dashed;
      cursor: default;
    }
  `,
  host: {
    '[class.bar]': "variant() === 'bar'",
    '(document:focusin)': 'keepFocusClear($event)',
  },
})
export class TargetBar {
  readonly mode = input.required<TargetMode>();
  /** "bar": above the phone's nav; "card": under the action tabs of the rail. */
  readonly variant = input<'bar' | 'card'>('bar');
  /** The master acts for this character (C8-01): the ask says "por Pensantus". */
  readonly by = input('');

  protected readonly overId = `target-over-${nextId++}`;
  protected readonly readingId = `target-reading-${nextId++}`;
  private readonly host = inject<ElementRef<HTMLElement>>(ElementRef);
  private readonly injector = inject(Injector);
  private readonly heading = viewChild<ElementRef<HTMLElement>>('head');

  /** "Confirmar" stands in the pair: always on the phone, on the card once enough is picked, on or off. */
  protected readonly confirms = computed(() => this.variant() === 'bar' || this.mode().picked());

  protected readonly title = computed(() => {
    const m = this.mode();
    const words = m.words();
    const single = takesOne(m.session()?.rule);
    return this.variant() === 'card' && single && m.picks().length === 0
      ? 'Escolha o alvo no mapa'
      : (words?.title ?? '');
  });
  /** The line says a rule the master may go past. */
  protected readonly warned = computed(() => !!this.mode().note()?.warn);
  /** The side of the one picked; not while the line says something else. */
  protected readonly lead = computed(() => {
    const m = this.mode();
    return m.said() || m.note() ? '' : m.words()?.lead;
  });
  protected readonly hint = computed(() => {
    const m = this.mode();
    const words = m.words();
    const single = takesOne(m.session()?.rule);
    const why = tappedWhy(this.variant(), m.note());
    if (why) {
      return why;
    }
    if (single && m.picks().length === 0 && words) {
      const hint = `${words.hint.charAt(0).toLowerCase()}${words.hint.slice(1)}`;
      const by = this.by();
      if (this.variant() === 'card') {
        return `${m.session()?.name}${by ? `, por ${by}` : ''} · ${hint}`;
      }
      if (by) {
        return `Por ${by} · ${hint}`;
      }
    }
    return words?.hint ?? '';
  });

  /** Keyboard focus on a row under the open bar moves the page up to it (the bar's measured top, plus a gap). */
  protected keepFocusClear(event: FocusEvent): void {
    if (this.variant() === 'bar' && this.mode().session() && event.target instanceof Element) {
      clearBelowBar(this.host.nativeElement, event.target);
    }
  }

  /** The focus to the heading once the bar is drawn, when `still` holds then. */
  private focusHeading(still: () => boolean = () => true): void {
    afterNextRender(
      () => {
        if (still()) {
          this.heading()?.nativeElement.focus({ preventScroll: true });
        }
      },
      { injector: this.injector },
    );
  }

  constructor() {
    // The bar covers the foot of the page: what is focused or scrolled into view stops above it.
    keepClear(() => (this.variant() === 'bar' ? this.host.nativeElement : undefined), 'bottom');
    // The focus comes to the bar when a choice starts, or another action takes its place (the keyboard and the screen
    // reader are told where they are). It follows the action's key: an answer that changes the session takes no focus.
    const action = computed(() => this.mode().session()?.key);
    effect(() => {
      if (action() !== undefined) {
        untracked(() => this.focusHeading());
      }
    });
    // A button that had the focus and went with a pick leaves it on the heading. This runs before the bar is drawn again.
    effect(() => {
      this.mode().picks();
      const bar = this.host.nativeElement;
      if (bar.contains(document.activeElement)) {
        untracked(() => this.focusHeading(() => !bar.contains(document.activeElement)));
      }
    });
  }
}
