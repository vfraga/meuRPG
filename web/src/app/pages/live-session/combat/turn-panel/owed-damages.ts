import { ChangeDetectionStrategy, Component, computed, input, output } from '@angular/core';
import { MatButtonModule } from '@angular/material/button';
import { MatIconModule } from '@angular/material/icon';

import {
  type Combatant,
  FirstTurn,
  type PendingDamage,
} from '../../../../../gen/meurpg/play/v1/combat_pb';
import { listNames } from '../../../../core/combat/joint-turn';
import type { OwedDamage } from '../../../../core/combat/owed-damage';
import { MasterWait } from '../../../../shared/master-wait/master-wait';

/**
 * "Falta rolar o dano" (or "a cura"), off the player's turn (#948, #1624): a hit of theirs or of a creature of theirs that nobody's turn
 * waits for, said in the turn card with the button that opens the sheet at it. Rolled on a character, it waits for the
 * master. The status region is in the card before anything arrives, so what arrives is read. It also says, after the damages,
 * when a character that came into the fight and rolled has its first turn (`Combatant.first_turn`, from the server).
 */
@Component({
  selector: 'app-owed-damages',
  changeDetection: ChangeDetectionStrategy.OnPush,
  imports: [MasterWait, MatButtonModule, MatIconModule],
  template: `
    <div class="mr-live owed" role="status" data-testid="owed-damages">
      @for (n of notices(); track n.damage.id) {
        @if (n.kind === 'wait') {
          <app-master-wait
            data-testid="owed-wait"
            [live]="false"
            [title]="'Esperando o mestre aplicar ' + n.amount + (n.damage.healing ? ' de cura' : ' de dano')"
            [detail]="n.lines[0]"
          />
        } @else {
          <div class="mr-notice mr-notice--warning owed__notice" data-testid="owed-damage">
            <div class="mr-notice__said">
              <mat-icon aria-hidden="true">warning</mat-icon>
              <p class="owed__text">
                <strong>{{ title(n) }}</strong>
                @for (line of n.lines; track $index) {
                  <span>{{ line }}</span>
                }
              </p>
            </div>
            <button
              matButton="outlined"
              type="button"
              disabledInteractive
              [disabled]="busy()"
              [attr.aria-label]="labels().get(n)"
              (click)="open(n)"
            >
              {{ verb(n) }}
            </button>
          </div>
        }
      }
      @if (first(); as line) {
        <div class="mr-notice mr-notice--neutral" data-testid="first-turn">
          <mat-icon aria-hidden="true">check_circle</mat-icon>
          <p><strong>Iniciativa {{ line.total }}.</strong> Você age {{ line.when }}.</p>
        </div>
      }
    </div>
  `,
  styles: `
    :host {
      display: contents;
    }

    .owed {
      gap: 8px;
    }

    .owed__notice {
      flex-wrap: wrap;
      align-items: center;
      justify-content: space-between;
    }

    .owed__text {
      display: flex;
      flex-direction: column;
      min-width: 0;
      overflow-wrap: anywhere;
    }

    button {
      min-height: 44px;
    }
  `,
})
export class OwedDamages {
  readonly notices = input.required<readonly OwedDamage[]>();
  readonly busy = input(false);
  /** The player's own combatant. */
  readonly joined = input<Combatant | null>(null);
  protected readonly first = computed(() => {
    const own = this.joined();
    const when = {
      [FirstTurn.UNSPECIFIED]: '',
      [FirstTurn.THIS_ROUND]: 'nesta rodada',
      [FirstTurn.NEXT_ROUND]: 'na próxima rodada',
    }[own?.firstTurn ?? FirstTurn.UNSPECIFIED];
    return when && own?.initiative !== undefined ? { total: own.initiative, when } : null;
  });
  /** The damage to roll. */
  readonly roll = output<PendingDamage>();

  /** The creatures whose own banner, beside these notices, already has a "Rolar o dano" (their names). */
  readonly bannered = input<readonly string[]>([]);

  /** Each button's accessible name, unique among the buttons on screen; `null` when the words on it are enough. */
  protected readonly labels = computed(() => {
    const open = this.notices().filter((n) => n.kind !== 'wait');
    const all = open.length + this.bannered().length;
    const creatures = [...open.map((n) => n.creature), ...this.bannered()];
    const seen = new Map<string, number>();
    return new Map(
      open.map((n) => {
        const label = this.labelOf(n, all, creatures);
        const times = (seen.get(label ?? '') ?? 0) + 1;
        seen.set(label ?? '', times);
        return [n, label && times > 1 ? `${label} (${times})` : label];
      }),
    );
  });

  /** A creature's button says whose it is, and what for when it has two; the character's says what for, when there are several. */
  private labelOf(n: OwedDamage, all: number, creatures: readonly string[]): string | null {
    const about = `${n.name ? `${n.name} ` : ''}em ${listNames(n.targets)}`;
    if (n.creature) {
      const alone = creatures.filter((c) => c === n.creature).length === 1;
      return `${this.verb(n)}: ${alone ? n.creature : `${n.creature}, ${about}`}`;
    }
    return all > 1 ? `${this.verb(n)}: ${about}` : null;
  }

  protected title(n: OwedDamage): string {
    const healing = n.damage.healing;
    if (n.kind === 'sum') {
      // A healing has no parts for the master to take out, so it is never summed again.
      return 'Falta digitar de novo a soma do dano';
    }
    return healing ? 'Falta rolar a cura' : 'Falta rolar o dano';
  }

  protected verb(n: OwedDamage): string {
    if (n.kind === 'sum') {
      return 'Digitar a soma';
    }
    return n.damage.healing ? 'Rolar a cura' : 'Rolar o dano';
  }

  protected open(n: OwedDamage): void {
    // `disabledInteractive` keeps the button focusable, so the click still arrives.
    if (!this.busy()) {
      this.roll.emit(n.damage);
    }
  }
}
