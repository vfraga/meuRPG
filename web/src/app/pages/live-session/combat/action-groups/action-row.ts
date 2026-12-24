import { Component, ElementRef, computed, input, output, viewChild } from '@angular/core';
import { MatButtonModule } from '@angular/material/button';
import { MatIconModule } from '@angular/material/icon';

import { MASTER_WAIT_NOTE_ID, isMasterWait } from '../../../../core/combat/reactions';
import type { MarksVm } from '../../../../core/characters/gear';
import type { AmmunitionTag } from '../../../../core/combat/ammunition-line';
import { BonusChip } from '../../../../shared/bonus-chip/bonus-chip';
import { WeaponTags } from '../../../../shared/weapon-tags/weapon-tags';
import { EconomyMark } from '../../../../shared/economy-shapes/economy-shapes';
import { SpellHelp } from '../../../../shared/spell-details/spell-help';

/** The economy a row spends, as its mark and word read: the shape of the Action, the Bonus action, the Reaction, or a bolt for what costs nothing. */
export type RowEconomy = 'action' | 'bonus' | 'reaction' | 'free';

const ECONOMY_WORD: Readonly<Record<RowEconomy, string>> = {
  action: 'Ação',
  bonus: 'Bônus',
  reaction: 'Reação',
  // The word of the economy, not of the price: a free action takes no Action, Bonus action or Reaction (a use may still be spent).
  free: 'Sem ação',
};

let nextId = 0;

/**
 * One option of "Sua vez" (E6-06): the name, its tags on a line of their own
 * ("Truque", "1º nível", "Reação": the name column is narrow beside the "?"
 * and the button), the detail and, when the option can be used, its button. A
 * spell has the "?" (E8-02) between its text and the button, 44 px, never
 * disabled: the description of a spell that cannot be cast now is still worth
 * reading. A
 * disabled option keeps its place and its focus stop (`aria-disabled`, not
 * `disabled`): the name goes muted, the button dashed, and a block icon with
 * the reason sits on its own line, wired with `aria-describedby`. A row
 * with no `button` (Escudo, a feature waiting for 6.5c) has no button by
 * design: its detail says when it is used.
 */
@Component({
  selector: 'app-action-row',
  imports: [BonusChip, EconomyMark, MatButtonModule, MatIconModule, SpellHelp, WeaponTags],
  template: `
    <div class="row__text">
      @if (name()) {
        <span class="row__head" [class.row__head--one]="oneLine()" data-chip-row [attr.data-one-line]="oneLine() ? '' : null">
          <span class="row__name" data-chip-ref>{{ name() }}</span>
          @if (times() > 1) {
            <span class="row__times"><span aria-hidden="true">×{{ times() }}</span><span class="mr-visually-hidden">, {{ times() }} unidades</span></span>
          }
          @if (ammo(); as a) {
            <span class="row__ammo" [class.row__ammo--warning]="a.level === 'warning'" [class.row__ammo--empty]="a.level === 'empty'" data-testid="ammo-tag" data-wrap-group>
              @if (a.level === 'warning') {
                <mat-icon aria-hidden="true">warning</mat-icon>
              }
              {{ a.text }}
            </span>
          }
          <span class="row__marks-group" data-wrap-group>
            <app-weapon-tags class="row__marks" [marks]="marks()" [compact]="oneLine()" />
            @if (bonus() > 0) {
              <app-bonus-chip data-chip [bonus]="bonus()" />
            }
          </span>
          @if (tags().length || economy()) {
            <span class="row__tags" data-wrap-group>
              @for (tag of tags(); track tag) {
                <span class="row__pill">{{ tag }}</span>
              }
              @if (economy(); as e) {
                <span class="row__econ"><app-economy-mark [kind]="e" [spent]="off()" />{{ word(e) }}</span>
              }
            </span>
          }
        </span>
      }
      @if (detail()) {
        <span class="row__detail">{{ detail() }}</span>
      }
      @if (versatile()) {
        <span class="row__detail row__versatile" data-testid="versatile-line">{{ versatile() }}</span>
      }
      @if (sentence()) {
        <span class="row__detail row__sentence" data-testid="row-sentence"><mat-icon aria-hidden="true">record_voice_over</mat-icon><span>{{ sentence() }}</span></span>
      }
      @if (note()) {
        <span class="row__detail row__note">{{ note() }}</span>
      }
      @for (line of power(); track line) {
        <span class="row__detail row__power"><mat-icon aria-hidden="true">fitness_center</mat-icon>{{ line }}</span>
      }
      @if (rider()) {
        <span class="row__rider" lang="en">{{ rider() }}</span>
      }
      @if (off() && reason() && !masterWait()) {
        <span class="row__why" [class.row__why--warn]="warned()" [id]="whyId"><mat-icon aria-hidden="true">{{ warned() ? 'gavel' : 'block' }}</mat-icon>{{ reason() }}</span>
      }
    </div>
    @if (helpName()) {
      <app-spell-help [name]="helpName()" (press)="help.emit()" />
    }
    @if (choosing()) {
      <span class="row__choosing">Escolhendo o alvo</span>
    }
    @if (button()) {
      <button
        [matButton]="filled() && !dashed() ? 'filled' : 'outlined'"
        type="button"
        class="row__btn"
        [style.display]="choosing() ? 'none' : null"
        [class.row__btn--off]="dashed()"
        [class.mr-button--off]="dashed()"
        [disabled]="(dashed() && !overridable()) || busy()"
        disabledInteractive
        [attr.aria-label]="buttonLabel()"
        [attr.aria-describedby]="describedBy()"
        (click)="pressed()"
      >
        @if (icon()) {
          <mat-icon aria-hidden="true">{{ icon() }}</mat-icon>
        }
        {{ button() }}
      </button>
    }
    @if (settings()) {
      <button
        #gear
        matButton="outlined"
        type="button"
        class="row__gear"
        [class.mr-button--off]="settingsDead()"
        [disabled]="settingsDead()"
        disabledInteractive
        aria-haspopup="dialog"
        [attr.aria-label]="settings()"
        [attr.aria-expanded]="settingsOpen()"
        [attr.aria-describedby]="settingsDead() ? whyId : null"
        (click)="settingsPressed()"
      >
        <mat-icon aria-hidden="true">tune</mat-icon>
      </button>
    }
  `,
  styleUrl: './action-row.scss',
  host: {
    '[class.row--off]': 'dashed()',
    '[class.row--help]': '!!helpName()',
    '[class.row--choose]': 'choosing()',
    '[class.row--settings]': '!!settings()',
  },
})
export class ActionRow {
  readonly name = input.required<string>();
  /** How many identical units the row stands for ("×2" beside the name, read as "2 unidades"); 1 for a row of one. */
  readonly times = input(1);
  /** The small tags under the name: the circle, and "Reação" or "Ação bônus" for a spell of another economy. */
  readonly tags = input<readonly string[]>([]);
  /** The spell's name, when the row has the "?": it names the button ("Detalhes de Sono"). */
  readonly helpName = input('');
  /** A weapon's marks: a chip beside the name, an icon and its word each. */
  readonly marks = input<MarksVm | null>(null);
  /** The magic bonus the weapon's numbers include now (a counting +N); 0 for none. */
  readonly bonus = input(0);
  /** The name line is one line while the name keeps 96px: the name ellipsizes first, then the marks, the chip and the economy tag drop under it together. */
  readonly oneLine = input(false);
  /** The count of a weapon's ammunition beside the name ("3 flechas"): warning at 3 or fewer, dashed red at 0; `null` for a row with no count. */
  readonly ammo = input<AmmunitionTag | null>(null);
  /** The economy the row spends (a mark and its word beside the name's tags); `null` for a row that spends none, or says it elsewhere. */
  readonly economy = input<RowEconomy | null>(null);
  readonly detail = input('');
  /** A versatile weapon's second line under the stats: "Com duas mãos: 1d8 + 3" (board 580-14). */
  readonly versatile = input('');
  /** A short line of why under the detail ("Golpe desarmado das Artes Marciais"). */
  readonly note = input('');
  /** The power attack trades the weapon accepts ("Golpe Pesado: −5 no ataque, +10 no dano"), each a line of its own with an icon. */
  readonly power = input<readonly string[]>([]);
  /** The SRD's own text of a creature's attack (its rider), under the detail; English, as the book has it, and never translated here. */
  readonly rider = input('');
  /** "Atacar", "Conjurar"; empty for a row with no button. */
  readonly button = input('');
  /** The icon beside the button's word (a wand for "Conjurar", swords for "Atacar"); none for a button without one. */
  readonly icon = input('');
  /** A filled button while the row is on; off, it is the dashed outline of any row. */
  readonly filled = input(false);
  /** The button's accessible name: "Atacar com Raio de Fogo". */
  readonly buttonLabel = input<string | null>(null);
  readonly off = input(false);
  /** The row is off for the economy of the turn alone and the master may press it anyway (`ActionOption.master_may_override`): it stays dashed, with its reason, and its button works. */
  readonly overridable = input(false);
  /** The master's: what turns the row off is a rule the server warns about. The button stays on, the reason has the gavel. */
  readonly warned = input(false);
  readonly reason = input('');
  /** The id of a line outside the row that the button is described by while the row is on. */
  readonly hint = input('');
  readonly busy = input(false);
  /** The player is choosing this action's target on the map (C7-05): the pill takes the button's place. */
  readonly choosing = input(false);

  /** A line of its own under the detail, with the voice icon: what the feature is set to ("Pergunta só em ataques"). */
  readonly sentence = input('');
  /** The accessible name of the outlined 44 px icon button at the right end that opens the row's settings; empty for a row with none. */
  readonly settings = input('');
  /** The settings sheet is open: `aria-expanded`. */
  readonly settingsOpen = input(false);
  /** The settings cannot change (a dead character): the button is dashed, `aria-disabled`, and points to the row's reason. */
  readonly settingsDead = input(false);
  readonly settingsPress = output<void>();
  /** The settings button: the sheet anchors under it and the focus returns to it. */
  readonly gear = viewChild('gear', { read: ElementRef<HTMLButtonElement> });

  readonly press = output<void>();
  /** The "?": open the spell's details. */
  readonly help = output<void>();

  /** Drawn off: not a row the master may go past with a warning. */
  protected readonly dashed = computed(() => this.off() && !this.warned());
  protected readonly whyId = `row-why-${nextId++}`;
  /** The wait is the master's: the turn card says it once, and the row points to it instead of repeating it. */
  protected readonly masterWait = computed(() => this.off() && isMasterWait(this.reason()));
  protected readonly describedBy = computed(() => {
    if (!this.off() || !this.reason()) {
      return this.hint() || null;
    }
    return this.masterWait() ? MASTER_WAIT_NOTE_ID : this.whyId;
  });

  protected word(e: RowEconomy): string {
    return ECONOMY_WORD[e];
  }

  protected settingsPressed(): void {
    if (!this.settingsDead()) {
      this.settingsPress.emit();
    }
  }

  /** A disabled option keeps its focus stop but does nothing. */
  protected pressed(): void {
    if ((!this.dashed() || this.overridable()) && !this.busy()) {
      this.press.emit();
    }
  }
}
