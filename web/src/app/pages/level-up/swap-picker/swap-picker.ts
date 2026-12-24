import { ChangeDetectionStrategy, Component, computed, input } from '@angular/core';
import { MatIconModule } from '@angular/material/icon';

import type { LevelUpSwap } from '../../../core/levelup/levelup-swap';
import { ChoiceList } from '../../../shared/choice-list/choice-list';

function keySet(key: string): ReadonlySet<string> {
  return new Set(key ? [key] : []);
}

/**
 * "Trocar escolhas" (MR-025, RN-12): one panel, in the Ability Score Improvement step or, at a level without it, in the
 * "Escolhas" step. Its groups are the table rule's "Trocar uma escolha no aumento de atributo" (at an Ability Score
 * Improvement level, only where the table plays with it), the table features that allow a swap at the level, and the
 * class's own "Invocação mística" and "Magia conhecida". Optional ("Não trocar" is the start): a group, the pick to give
 * up and the pick to take in its place; the choice of each group stays when another is opened. The two lists are the
 * shared choice-list's rows. What cannot be taken is off with its reason: the server says which invocations are
 * blocked; the other pools may hold options the sheet does not qualify for, which the server judges when the level is
 * confirmed.
 */
@Component({
  selector: 'app-swap-picker',
  changeDetection: ChangeDetectionStrategy.OnPush,
  imports: [MatIconModule, ChoiceList],
  template: `
    <section class="mr-panel" id="pick-swap" [attr.data-missing]="swap().halfGroups().length > 0 ? '' : null" aria-labelledby="swap-title">
      <h2 class="mr-panel__title" id="swap-title">Trocar escolhas</h2>
      <p class="lead">Neste nível você pode trocar uma escolha de cada conjunto por outra do mesmo conjunto. É opcional.</p>
      <div class="opts" role="radiogroup" aria-labelledby="swap-title">
        <label class="opt opt--none" [class.opt--open]="swap().groupKey() === ''" [class.opt--done]="swap().groupKey() === ''">
          <input type="radio" name="swap-group" class="opt__input" [checked]="swap().groupKey() === ''" (change)="swap().clear()" />
          Não trocar
        </label>
        <div class="groups">
          @for (g of swap().groups(); track g.group) {
            <label
              class="opt"
              [class.opt--open]="swap().groupKey() === g.group"
              [class.opt--done]="swap().isWhole(g.group)"
              [attr.data-half]="swap().halfGroups().includes(g) ? '' : null"
            >
              <input type="radio" name="swap-group" class="opt__input" [checked]="swap().groupKey() === g.group" (change)="swap().setGroup(g.group)" />
              {{ g.namePt }}
              @if (swap().isWhole(g.group)) {
                <span class="opt__hidden"> (troca escolhida)</span>
              } @else if (swap().halfGroups().includes(g)) {
                <span class="opt__hidden"> (troca pela metade)</span>
              }
            </label>
          }
        </div>
      </div>
      @let rows = swap().rows();
      @if (rows.length > 0) {
        <h3 class="sub" id="swap-chosen">Trocas escolhidas</h3>
        <ul class="chosen" aria-labelledby="swap-chosen">
          @for (r of rows; track r.key) {
            <li class="chosen__row">
              <strong>{{ r.label }}:</strong> {{ r.before }} → {{ r.after }}
            </li>
          }
        </ul>
        <p class="chosen__note">Vale ao confirmar o nível.</p>
      }
      @for (g of openGroups(); track g.group) {
        <div class="lists">
          <div class="list">
            <h3 class="sub" id="swap-from">Abrir mão de</h3>
            <app-choice-list
              pickId="swap-from"
              headingId="swap-from"
              [noun]="swap().spellGroup() ? 'magia' : 'opção'"
              [nounMany]="swap().spellGroup() ? 'magias' : 'opções'"
              [items]="swap().fromItems()"
              [picked]="fromPicked()"
              [count]="1"
              [describable]="swap().spellGroup()"
              (pick)="swap().setFrom($event)"
              (describe)="swap().describe($event.key, $event.name)"
            />
          </div>
          <div class="list">
            <h3 class="sub" id="swap-to">Pegar no lugar</h3>
            <app-choice-list
              pickId="swap-to"
              headingId="swap-to"
              [noun]="swap().spellGroup() ? 'magia' : 'opção'"
              [nounMany]="swap().spellGroup() ? 'magias' : 'opções'"
              [searchLabel]="swap().spellGroup() ? 'Buscar magia' : ''"
              [items]="swap().toItems()"
              [picked]="toPicked()"
              [count]="1"
              [describable]="swap().spellGroup()"
              (pick)="swap().setTo($event)"
              (describe)="swap().describe($event.key, $event.name)"
            />
          </div>
        </div>
      }
      <div class="status" role="status">
        @let half = swap().halfGroups()[0];
        @if (swap().summary(); as line) {
          <p class="line">{{ line }}</p>
        }
        @if (half) {
          <p class="hint">
            <mat-icon aria-hidden="true">warning</mat-icon>
            <span><strong>Falta escolher.</strong> {{ half.namePt }}: escolha de que abrir mão e o que pegar no lugar. Sem os dois, a troca não vale.</span>
          </p>
        } @else if (swap().group() && !swap().summary()) {
          <p class="hint">
            <mat-icon aria-hidden="true">warning</mat-icon>
            <span><strong>Falta escolher.</strong> Escolha de que abrir mão e o que pegar no lugar. Sem os dois, a troca não vale.</span>
          </p>
        }
      </div>
    </section>
  `,
  styles: `
    // The first missing choice, after a tap on the dashed "Próximo".
    :host section[data-attn] {
      border-color: var(--mr-warning-ink);
      box-shadow: 0 0 0 1px var(--mr-warning-ink);
    }

    .lead {
      margin: 0 0 var(--mr-space-3);
      font-size: var(--mr-font-15);
      line-height: 20px;
      color: var(--mr-ink-muted);
    }

    .sub {
      margin: var(--mr-space-3) 0 var(--mr-space-2);
      font-family: var(--mr-font-sans);
      font-size: var(--mr-font-15);
      font-weight: 700;
    }

    // "Não trocar" has a row of its own; the groups wrap below it, a long name taking the whole row.
    .opts {
      display: flex;
      flex-direction: column;
      gap: var(--mr-space-2);
    }

    .groups {
      display: flex;
      flex-wrap: wrap;
      gap: var(--mr-space-2);

      .opt {
        flex: 1 1 auto;
        min-width: min(150px, 100%);
        max-width: 100%;
      }
    }

    .lists {
      display: grid;
      grid-template-columns: 1fr;
      column-gap: var(--mr-space-4);

      @media (min-width: 768px) {
        grid-template-columns: 1fr 1fr;
        align-items: start;
      }
    }

    .list {
      min-width: 0;
    }

    .opt {
      position: relative;
      display: flex;
      align-items: center;
      gap: var(--mr-space-2);
      box-sizing: border-box;
      min-height: 44px;
      padding: var(--mr-space-1) var(--mr-space-3);
      border: 1px solid var(--mr-control-line);
      border-radius: var(--mr-radius-sm);
      font-family: var(--mr-font-sans);
      font-weight: 700;
      overflow-wrap: anywhere;
      cursor: pointer;

      // The check says one thing: this group has a swap (or "Não trocar" is the choice). It is decoration:
      // the empty alternative keeps it from being read aloud.
      &--done::before {
        content: '✓' / '';
        flex: none;
      }

      // An open group: the border and the fill alone.
      &--open {
        padding: calc(var(--mr-space-1) - 1px) calc(var(--mr-space-3) - 1px);
        border: 2px solid var(--mr-accent);
        background: var(--mr-accent-soft);
      }

      &:has(:focus-visible) {
        outline: 2px solid var(--mr-focus);
        outline-offset: 2px;
      }
    }

    .opt__hidden {
      position: absolute;
      width: 1px;
      height: 1px;
      overflow: hidden;
      clip-path: inset(50%);
      white-space: nowrap;
    }

    .opt__input {
      position: absolute;
      opacity: 0;
      width: 1px;
      height: 1px;
    }

    .chosen {
      margin: 0;
      padding: 0;
      list-style: none;

      &__row {
        padding: var(--mr-space-1) 0;
        font-size: var(--mr-font-17);
      }

      &__note {
        margin: var(--mr-space-1) 0 0;
        font-size: var(--mr-font-15);
        color: var(--mr-ink-muted);
      }
    }

    .line,
    .hint {
      margin: var(--mr-space-3) 0 0;
    }

    .line {
      font-weight: 700;
    }

    .hint {
      display: flex;
      align-items: flex-start;
      gap: var(--mr-space-2);
      font-size: var(--mr-font-15);
      line-height: 20px;
      color: var(--mr-warning-ink);

      .mat-icon {
        flex: none;
        width: 20px;
        height: 20px;
        font-size: var(--mr-font-20);
      }
    }
  `,
})
export class SwapPicker {
  readonly swap = input.required<LevelUpSwap>();

  /** The open group, as a list of one: its rows (with their search) start afresh with each group. */
  protected readonly openGroups = computed(() => {
    const g = this.swap().group();
    return g ? [g] : [];
  });
  protected readonly fromPicked = computed(() => keySet(this.swap().fromKey()));
  protected readonly toPicked = computed(() => keySet(this.swap().toKey()));
}
