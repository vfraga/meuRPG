import { ChangeDetectionStrategy, Component, computed, input, signal } from '@angular/core';
import { MatButtonModule } from '@angular/material/button';
import { MatIconModule } from '@angular/material/icon';

import { textSource } from '../../core/creatures/creature-format';
import { SpellBody } from './spell-body';
import type { SpellDetailsVm } from './spell-details.types';

/** A spell's text in a fold: which spell, and how it is read when the fold opens. */
export interface SpellTextData {
  readonly key: string;
  readonly name: string;
  /** Fails when the spell could not be read. */
  readonly load: () => Promise<SpellDetailsVm>;
}

let panels = 0;

/**
 * The spell's text, the one its "?" opens, folded in place (#1568): an outlined button with the document icon, as
 * `app-attack-text` has it. The spell is read when the fold opens; a failed read is said with "Tentar de novo".
 */
@Component({
  changeDetection: ChangeDetectionStrategy.OnPush,
  selector: 'app-spell-text',
  imports: [MatButtonModule, MatIconModule, SpellBody],
  template: `
    <button
      matButton="outlined"
      type="button"
      class="stxt__btn"
      [attr.aria-expanded]="open()"
      [attr.aria-controls]="panelId"
      [attr.aria-label]="label() + ' de ' + spell().name"
      (click)="toggle()"
    >
      <mat-icon aria-hidden="true">description</mat-icon>{{ label() }}
    </button>
    <div class="stxt__panel" [id]="panelId" [hidden]="!open()">
      @if (failed()) {
        <div class="mr-notice mr-notice--danger" role="alert">
          <mat-icon aria-hidden="true">error</mat-icon>
          <p>Não deu para carregar a descrição. Confira a conexão e tente de novo.</p>
        </div>
        <button matButton="outlined" type="button" class="stxt__btn" (click)="read()">
          Tentar de novo
        </button>
      } @else if (details(); as d) {
        <app-spell-body [details]="d" />
      } @else if (open()) {
        <p role="status">Carregando a descrição…</p>
      }
    </div>
  `,
  styles: `
    :host,
    .stxt__panel {
      display: flex;
      flex-direction: column;
      align-items: flex-start;
      gap: var(--mr-space-2);
      min-width: 0;
    }

    .stxt__panel {
      align-self: stretch;
    }

    .stxt__panel[hidden] {
      display: none;
    }

    .stxt__btn {
      min-height: 44px;
    }

    @media (max-width: 599px) {
      .stxt__btn {
        min-height: 48px;
      }
    }
  `,
})
export class SpellText {
  readonly spell = input.required<SpellTextData>();
  protected readonly panelId = `spell-text-${++panels}`;
  protected readonly label = computed(() =>
    textSource(this.spell().key) === 'table' ? 'Texto da ficha' : 'Texto do SRD',
  );
  protected readonly open = signal(false);
  protected readonly failed = signal(false);
  protected readonly details = signal<SpellDetailsVm | null>(null);

  protected toggle(): void {
    this.open.update((o) => !o);
    if (this.open() && !this.details()) {
      void this.read();
    }
  }

  protected async read(): Promise<void> {
    this.failed.set(false);
    try {
      this.details.set(await this.spell().load());
    } catch {
      this.failed.set(true);
    }
  }
}
