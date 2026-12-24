import {
  ChangeDetectionStrategy,
  Component,
  computed,
  input,
  linkedSignal,
  signal,
} from '@angular/core';
import { MatIconModule } from '@angular/material/icon';
import { MatTooltip } from '@angular/material/tooltip';

import { type Combatant, ReadiedKind } from '../../../../../gen/meurpg/play/v1/combat_pb';
import { combatErrorMessage } from '../../../../core/combat/combat-errors';
import { isPlayer } from '../../../../core/combat/combat-view';
import { answerLost } from '../../../../core/connect/idempotency';

/** Sends the master's choice and applies the server's answer; rejects when it is refused. */
export type SendNameSeen = (combatantId: string, seen: boolean) => Promise<void>;

const NO_ANSWER = 'O que os jogadores veem não mudou. O servidor não respondeu: tente de novo.';

/**
 * The master's line of a concentration in an opened row: the spell's name, the eye that says whether the players read it (with
 * its hint and tooltip), what the caster holds, and the warning when a change was refused. A hidden combatant and a readied
 * spell have the line with no eye and no hint.
 */
@Component({
  selector: 'app-row-concentration',
  changeDetection: ChangeDetectionStrategy.OnPush,
  imports: [MatIconModule, MatTooltip],
  styleUrl: './row-concentration.scss',
  template: `
    <p class="row__conc" [class.row__conc--seen]="eye() && seen()">
      <mat-icon class="row__glass" aria-hidden="true">hourglass_empty</mat-icon>
      <span class="words"
        >Concentração: <b [class.name--eye]="eye()">{{ c().concentrationSpellNamePt }}</b
        >@if (eye()) {<button
            type="button"
            class="eye"
            [class.eye--busy]="waits()"
            [attr.aria-label]="label()"
            [attr.aria-disabled]="waits()"
            [matTooltip]="label()"
            matTooltipPosition="above"
            matTooltipTouchGestures="off"
            (click)="press()"
          >
            <mat-icon aria-hidden="true">{{ seen() ? 'visibility' : 'visibility_off' }}</mat-icon>
          </button>}{{ held() }}</span
      >
    </p>
    @if (eye()) {
      <span class="hint" role="status">{{ hint() }}</span>
      @if (refused()) {
        <div class="mr-notice mr-notice--warning" role="alert">{{ refused() }}</div>
      }
    }
  `,
})
export class RowConcentration {
  readonly c = input.required<Combatant>();
  /** " · 2 Lobos atrozes": what the spell keeps, after the name. */
  readonly held = input('');
  /** The screen is busy with another change. */
  readonly busy = input(false);
  readonly send = input.required<SendNameSeen>();

  protected readonly pending = signal(false);
  /** Its own call, or another change of the screen: the eye is dimmed and a press does nothing. */
  protected readonly waits = computed(() => this.pending() || this.busy());

  protected readonly eye = computed(
    () => !this.c().hidden && this.c().readied?.kind !== ReadiedKind.SPELL,
  );
  /** Whether the players read the name now, as the server says. */
  protected readonly seen = computed(() => this.c().concentrationNameSeen ?? false);
  private readonly subject = computed(() => `${this.seen()} ${this.c().concentrationSpell}`);
  /** The warning of a refused change, gone once what is read or the spell changes. */
  protected readonly refused = linkedSignal({ source: this.subject, computation: () => '' });
  protected readonly label = computed(() => {
    const spell = this.c().concentrationSpellNamePt;
    return this.seen() ? `Esconder ${spell} dos jogadores` : `Mostrar ${spell} aos jogadores`;
  });
  protected readonly hint = computed(() => {
    if (this.seen()) {
      return 'Os jogadores veem o nome da magia.';
    }
    // A player's character, and a creature of one: its player reads the name whatever the choice.
    return isPlayer(this.c()) || this.c().ownerCharacterId
      ? 'Só você e quem conjura veem o nome da magia.'
      : 'Só você vê o nome da magia.';
  });

  protected async press(): Promise<void> {
    if (this.waits()) {
      return;
    }
    this.pending.set(true);
    this.refused.set('');
    const asked = !this.seen();
    try {
      await this.send()(this.c().id, asked);
    } catch (err) {
      // An answer can be lost after the change was made: the combat read again then already says it.
      if (this.seen() !== asked) {
        this.refused.set(answerLost(err) ? NO_ANSWER : combatErrorMessage(err));
      }
    } finally {
      this.pending.set(false);
    }
  }
}
