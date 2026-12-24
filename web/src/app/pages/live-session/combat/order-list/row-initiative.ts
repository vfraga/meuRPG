// What the master's order adds to the row of a combatant that has no initiative in a running fight. Each part draws nothing
// for any other row.
import {
  ChangeDetectionStrategy,
  Component,
  ElementRef,
  Injector,
  afterNextRender,
  computed,
  inject,
  input,
  linkedSignal,
  output,
} from '@angular/core';
import { MatIconModule } from '@angular/material/icon';

import {
  type Combatant,
  type Encounter,
  EncounterStatus,
} from '../../../../../gen/meurpg/play/v1/combat_pb';
import { rollsInitiative } from '../../../../core/combat/combat-view';
import type { HeldQuestions } from '../../../../core/held-rolls/held-questions';
import { HeldQuestion } from '../../held-questions/held-question';
import { InitiativeButtons } from '../initiative-by-master/initiative-buttons';
import { InitiativeFace } from '../initiative-by-master/initiative-face';

/** In a running fight, a combatant the master sees with no initiative: it is missing, not masked. */
export function lacksInitiative(e: Encounter, c: Combatant): boolean {
  return e.status === EncounterStatus.ACTIVE && rollsInitiative(c) && c.initiative === undefined;
}

/** "Falta a iniciativa", where the initiative and the armor class are: bold in the warning ink. */
@Component({
  selector: 'app-row-waiting',
  changeDetection: ChangeDetectionStrategy.OnPush,
  imports: [MatIconModule],
  template: `
    @if (waiting()) {
      @if (lead()) {
        ·
      }
      <span class="row__wait"
        ><mat-icon aria-hidden="true">hourglass_empty</mat-icon>Falta a iniciativa</span
      >
    }
  `,
  styles: `
    .row__wait {
      font-weight: 700;
      color: var(--mr-warning-ink);

      .mat-icon {
        width: 14px;
        height: 14px;
        margin-inline-end: 4px;
        font-size: var(--mr-font-14);
        vertical-align: -2px;
      }
    }
  `,
})
export class RowWaiting {
  readonly c = input.required<Combatant>();
  readonly encounter = input.required<Encounter>();
  /** What stands before it in the line (a state word), so a dot separates them. */
  readonly lead = input('');
  protected readonly waiting = computed(() => lacksInitiative(this.encounter(), this.c()));
}

/** The question of a d20 kept for its die, in the row, open or closed, as in the setup's list. */
@Component({
  selector: 'app-row-held',
  changeDetection: ChangeDetectionStrategy.OnPush,
  imports: [HeldQuestion],
  template: `
    @if (question(); as q) {
      <app-held-question layout="row" [question]="q" [canType]="canType()" />
    }
  `,
  styles: `
    :host {
      display: block;
    }

    app-held-question {
      display: block;
      padding: 0 10px 8px 50px;
    }
  `,
})
export class RowHeld {
  readonly c = input.required<Combatant>();
  readonly encounter = input.required<Encounter>();
  readonly questions = input<HeldQuestions | null>(null);
  readonly canType = input(true);
  protected readonly question = computed(() =>
    lacksInitiative(this.encounter(), this.c())
      ? (this.questions()?.forCombatant(this.c().id) ?? null)
      : null,
  );
}

/** The first of an opened row: the setup's two buttons, or its typed field, until the initiative exists. */
@Component({
  selector: 'app-row-initiative',
  changeDetection: ChangeDetectionStrategy.OnPush,
  imports: [InitiativeButtons, InitiativeFace],
  template: `
    @if (waiting()) {
      @if (typing()) {
        <app-initiative-face
          stacked
          [combatant]="c()"
          [busy]="busy()"
          (saved)="save($event)"
          (cancelled)="cancel()"
        />
      } @else {
        <app-initiative-buttons
          stacked
          [combatant]="c()"
          [canRoll]="canRoll()"
          [busy]="busy()"
          (roll)="roll.emit()"
          (type)="typing.set(true)"
        />
      }
    }
  `,
  styles: `
    :host:empty {
      display: none;
    }
  `,
})
export class RowInitiative {
  readonly c = input.required<Combatant>();
  readonly encounter = input.required<Encounter>();
  readonly canRoll = input(false);
  readonly busy = input(false);
  /** "Rolar por Brisa". */
  readonly roll = output<void>();
  /** The d20 face typed. */
  readonly face = output<number>();

  protected readonly waiting = computed(() => lacksInitiative(this.encounter(), this.c()));
  /** The field is open; it closes once the initiative exists. */
  protected readonly typing = linkedSignal({ source: this.waiting, computation: () => false });

  private readonly host = inject<ElementRef<HTMLElement>>(ElementRef).nativeElement;
  private readonly injector = inject(Injector);

  /** Cancelar or Escape: back to "Digitar pelo jogador", the last of the two buttons, once it is drawn again. */
  protected cancel(): void {
    this.typing.set(false);
    afterNextRender(
      () =>
        this.host.querySelector<HTMLElement>('app-initiative-buttons button:last-of-type')?.focus(),
      { injector: this.injector },
    );
  }

  protected save(face: number): void {
    this.typing.set(false);
    this.face.emit(face);
  }
}
