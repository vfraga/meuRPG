import { A11yModule } from '@angular/cdk/a11y';
import {
  ChangeDetectionStrategy,
  Component,
  ElementRef,
  InjectionToken,
  effect,
  inject,
} from '@angular/core';
import { MAT_BOTTOM_SHEET_DATA } from '@angular/material/bottom-sheet';
import { MatIconModule } from '@angular/material/icon';

import { CUTTING_WORDS_ASKS, CUTTING_WORDS_NAME } from '../../../../core/characters/cutting-words';
import type { CuttingWordsControl } from '../../../../core/combat/cutting-words-control';
import { SwitchField } from '../../../../shared/form-fields/switch-field';
import { SheetFrame } from '../../../../shared/sheet/sheet-frame/sheet-frame';

/** What the settings sheet reads: the control, how to close it and whether it is the anchored panel or the phone's bottom sheet. */
export interface CuttingWordsSheetData {
  readonly control: CuttingWordsControl;
  readonly close: () => void;
  /** The anchored panel from 768 px (the sheet is its own dialog); the phone's bottom sheet has the container's. */
  readonly panel: boolean;
}

/** The panel's data (the bottom sheet gets it as `MAT_BOTTOM_SHEET_DATA`). */
export const CUTTING_WORDS_SHEET = new InjectionToken<CuttingWordsSheetData>('CUTTING_WORDS_SHEET');

/**
 * The settings of Palavras de Interrupção (#1524): "Perguntar" in three rows, the allies switch and one status line. No
 * "Salvar": each change calls the server and shows at once, and a refusal puts the control back with the notice at the top.
 */
@Component({
  selector: 'app-cutting-words-sheet',
  imports: [A11yModule, MatIconModule, SheetFrame, SwitchField],
  changeDetection: ChangeDetectionStrategy.OnPush,
  template: `
    <div cdkTrapFocus [cdkTrapFocusAutoCapture]="false" class="cw" [attr.aria-busy]="control.busy()">
      <app-sheet-frame
        [title]="name"
        subtitle="Quando o combate pergunta a você"
        titleId="cw-title"
        [phone]="!data.panel"
        [small]="data.panel"
        [height]="data.panel ? 'var(--cw-panel-height, auto)' : ''"
        (closed)="data.close()"
      >
        <div class="cw__stack">
        <div class="cw__alert" role="alert">
          @if (control.error(); as message) {
            <div class="mr-notice mr-notice--danger">
              <mat-icon aria-hidden="true">error</mat-icon>
              <p>{{ message }}</p>
            </div>
          }
        </div>
        <div class="cw__group" role="radiogroup" aria-labelledby="cw-ask">
          <span class="cw__caption" id="cw-ask">Perguntar</span>
          @for (o of asks; track o.value) {
            <label class="cw__option" [class.cw__option--on]="control.ask() === o.value">
              <input type="radio" class="mr-check-input" name="cw-ask" [value]="o.value" [checked]="control.ask() === o.value" (change)="control.change({ ask: o.value })" />
              <span>{{ o.label }}</span>
            </label>
          }
        </div>
        <app-switch-field
          label="Também nas jogadas de aliados"
          describedby="cw-allies-hint"
          [checked]="control.allies()"
          (toggled)="control.change({ allies: $event })"
        />
        <p class="cw__hint" id="cw-allies-hint">Um aliado dominado, por exemplo. Vale só para este combate.</p>
        <p class="cw__status" role="status">{{ control.status() }}</p>
        </div>
      </app-sheet-frame>
    </div>
  `,
  styleUrl: './cutting-words-sheet.scss',
  host: {
    '[class.cw-panel]': 'data.panel',
    '[attr.role]': "data.panel ? 'dialog' : null",
    '[attr.aria-modal]': "data.panel ? 'true' : null",
    '[attr.aria-labelledby]': "data.panel ? 'cw-title' : null",
  },
})
export class CuttingWordsSheet {
  protected readonly data =
    inject(CUTTING_WORDS_SHEET, { optional: true }) ??
    inject<CuttingWordsSheetData>(MAT_BOTTOM_SHEET_DATA);
  protected readonly control = this.data.control;
  protected readonly asks = CUTTING_WORDS_ASKS;
  protected readonly name = CUTTING_WORDS_NAME;
  private readonly host = inject<ElementRef<HTMLElement>>(ElementRef);

  constructor() {
    // A panel capped to a short screen scrolls inside: a status or a refusal that appears is brought into its view.
    let first = true;
    effect(() => {
      const shown = this.control.error() || this.control.status();
      const el = this.host.nativeElement.querySelector<HTMLElement>(
        this.control.error() ? '.cw__alert' : '.cw__status',
      );
      if (first) {
        first = false;
        return;
      }
      if (shown && this.data.panel && el) {
        el.scrollIntoView({ block: 'nearest' });
      }
    });
  }
}
