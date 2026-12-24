import { Component, computed, input } from '@angular/core';
import { MatIconModule } from '@angular/material/icon';

import type { Combatant } from '../../../../../gen/meurpg/play/v1/combat_pb';
import type {
  CombatantEffect,
  ConditionSource,
} from '../../../../../gen/meurpg/play/v1/combat_rolls_pb';
import { DUPLICATE_ICON, isDuplicatesLabel } from '../../../../core/combat/duplicates';
import { squeezedLabel } from '../../../../core/combat/squeezed-label';
import { conditionSourceText, stateChip } from './state-text';

let nextId = 0;

/**
 * What a player's order says of a combatant's concentration: `null` when it does not concentrate, the spell's name when the
 * name came, and empty when only the fact did.
 */
export function concentrationMark(
  c: Pick<Combatant, 'concentrating' | 'concentrationSpell' | 'concentrationSpellNamePt'>,
): string | null {
  if (!c.concentrating) {
    return null;
  }
  return c.concentrationSpell ? c.concentrationSpellNamePt : '';
}

/**
 * The condition tags under a combatant's name (E6-29): each condition as a
 * pill with its name written out. In the players' order the concentration comes first (a pill in the column, a line with no
 * frame in the strip). They are
 * labels the master marked (RN-22); the app applies no effect. A condition that
 * comes from someone (a monk's Stunning Strike) says by whom and until when. The
 * states the server sends (a rage, a mark, a dodge) come first,
 * as plain text with an icon: what the state does is its tooltip and the description
 * a screen reader reads. In the strip of chips (`compact`) there
 * is room for one: the first and "+2" for the rest, so a chip keeps its height.
 * A list with a name for screen readers; nothing is drawn for a combatant with
 * no condition and no state.
 */
@Component({
  selector: 'app-combatant-tags',
  imports: [MatIconModule],
  template: `
    @if (shown().length || concentrating()) {
      <ul class="tags" [class.tags--line]="compact() && concentrating()" [attr.aria-label]="'Condições de ' + label()">
        @if (concentrating()) {
          <li class="tag tag--conc" [class.tag--plain]="compact()">
            <mat-icon aria-hidden="true">hourglass_empty</mat-icon>
            @if (compact()) {
              <span class="tag__text" aria-hidden="true">{{ concentration() || 'Concentração' }}</span>
              <span class="sr">{{ spoken() }}</span>
            } @else {
              <span class="tag__text">{{ spoken() }}</span>
            }
          </li>
        }
        @for (t of shown(); track t.key) {
          @if (t.state; as chip) {
            <li class="tag tag--state" [attr.title]="chip.description" [attr.aria-describedby]="uid + chip.id">
              <mat-icon aria-hidden="true">bolt</mat-icon><span class="tag__text">{{ chip.text }}</span>
              <span class="sr" [id]="uid + chip.id">{{ chip.description }}</span>
            </li>
          } @else {
            <li class="tag" [class.tag--dup]="t.duplicates">
              @if (t.duplicates) {
                <mat-icon aria-hidden="true">{{ duplicateIcon }}</mat-icon>
              } @else if (t.icon) {
                <mat-icon aria-hidden="true">{{ t.icon }}</mat-icon>
              }
              {{ t.text }}
              @if (t.by) {
                <span class="tag__by">, {{ t.by }}</span>
              }
            </li>
          }
        }
        @if (more() > 0) {
          <li class="tag tag--more">+{{ more() }}</li>
        }
      </ul>
    }
  `,
  styles: `
    :host {
      position: relative;
      display: block;
    }

    .tags {
      display: flex;
      flex-wrap: wrap;
      gap: 4px 6px;
      margin: 0;
      padding: 0;
      list-style: none;
    }

    .tag {
      box-sizing: border-box;
      padding: 1px 9px;
      border: 1px solid var(--mr-ink);
      border-radius: 12px;
      font-size: var(--mr-font-13);
      font-weight: 700;
      line-height: 18px;
      // A long tag ("Três quartos · marcada pelo mestre") wraps in a narrow chip instead of being cut.
      overflow-wrap: anywhere;
    }

    .tag .mat-icon {
      width: 13px;
      height: 13px;
      margin-right: 3px;
      font-size: var(--mr-font-13);
      vertical-align: -2px;
    }

    // "2 reflexos" (Reflexos): the two heads in line with the words.
    .tag--dup {
      display: inline-flex;
      align-items: center;
      gap: 3px;
      padding-left: 7px;

      .mat-icon {
        flex: none;
        width: 14px;
        height: 14px;
        margin-right: 0;
        font-size: var(--mr-font-14);
      }
    }

    .tag--more {
      border-color: var(--mr-control-line);
      color: var(--mr-ink-muted);
    }

    .tag__by {
      font-weight: 400;
    }

    // A state the server sends (a rage, a dodge): plain text with its icon, no border and never a button; its text is the tooltip and the screen reader's description.
    .tag--state {
      display: inline-flex;
      align-items: center;
      gap: 3px;
      padding: 0;
      border: 0;
      border-radius: 0;
      color: var(--mr-ink);

      .mat-icon {
        flex: none;
        width: 14px;
        height: 14px;
        font-size: var(--mr-font-14);
      }
    }

    .tag--conc {
      display: flex;
      align-items: flex-start;
      gap: 4px;
      min-width: 0;
      padding: 1px 8px 1px 6px;

      .mat-icon {
        flex: none;
        width: 14px;
        height: 14px;
        margin-top: 2px;
        margin-right: 0;
        font-size: var(--mr-font-14);
      }
    }

    // The strip's chip has room for one line: no frame, the name cut with an ellipsis, "+N" beside it.
    .tags--line {
      flex-wrap: nowrap;
      align-items: center;
    }

    .tag--plain {
      flex: 0 1 auto;
      padding: 0;
      border: 0;

      .tag__text {
        overflow: hidden;
        white-space: nowrap;
        text-overflow: ellipsis;
      }
    }

    .tags--line .tag--more {
      flex: none;
    }

    .sr {
      position: absolute;
      width: 1px;
      height: 1px;
      overflow: hidden;
      clip-path: inset(50%);
      white-space: nowrap;
    }
  `,
})
export class CombatantTags {
  readonly names = input<readonly string[]>([]);
  readonly label = input('');
  /** See `concentrationMark`: `null` for none. */
  readonly concentration = input<string | null>(null);
  /** One tag only, with "+N" for the rest. */
  readonly compact = input(false);
  /** The states of the combatant (`Combatant.states`). */
  readonly states = input<readonly CombatantEffect[]>([]);
  /** Where its conditions come from (`Combatant.condition_sources`). */
  readonly sources = input<readonly ConditionSource[]>([]);
  /** The combatants of the combat, to name whose turn ends a state. */
  readonly people = input<readonly Pick<Combatant, 'id' | 'label'>[]>([]);
  /** The server's labels (`Combatant.effect_labels`): only "Espremido" is read here, for its icon, and added where the names
   * are the conditions alone. */
  readonly effectLabels = input<Combatant['effectLabels']>([]);

  protected readonly uid = `state-${nextId++}-`;
  protected readonly duplicateIcon = DUPLICATE_ICON;

  private readonly all = computed(() => {
    const squeezed = squeezedLabel(this.effectLabels());
    const names = this.names();
    return [
      ...this.states().map((s) => {
        const chip = stateChip(s, this.people());
        return {
          key: `state:${s.id}`,
          text: chip.text,
          by: '',
          icon: '',
          state: chip,
          duplicates: false,
        };
      }),
      ...(squeezed && !names.includes(squeezed) ? [...names, squeezed] : names).map((n) => ({
        key: `tag:${n}`,
        text: n,
        by: conditionSourceText(n, this.sources(), this.people()),
        icon: n === squeezed ? 'compress' : '',
        state: null,
        duplicates: isDuplicatesLabel(n),
      })),
    ];
  });
  protected readonly concentrating = computed(() => this.concentration() !== null);
  protected readonly spoken = computed(() => {
    const name = this.concentration();
    return name ? `Concentração: ${name}` : 'Concentração';
  });
  /** In the strip the concentration takes the one place there is, and every other tag counts in "+N". */
  private readonly room = computed(() => (this.concentrating() ? 0 : 1));
  protected readonly shown = computed(() =>
    this.compact() ? this.all().slice(0, this.room()) : this.all(),
  );
  protected readonly more = computed(() =>
    this.compact() ? Math.max(0, this.all().length - this.room()) : 0,
  );
}
