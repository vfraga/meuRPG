import { Component, computed, input, output } from '@angular/core';
import { MatIconModule } from '@angular/material/icon';

import { DiceMode, DicePreference } from '../../../../../gen/meurpg/campaigns/v1/campaigns_pb';
import {
  type Combatant,
  CombatantState,
  type HeldRollOffer,
  type DeathSave,
} from '../../../../../gen/meurpg/play/v1/combat_pb';
import { effectivePreference } from '../../../../core/campaigns/dice-labels';
import type { DeathSaveDie } from '../../../../core/combat/combat-client-types';
import { article } from '../../../../core/combat/combat-log';
import {
  countText,
  isNaturalTwentySuccess,
  pairOf,
  SAVE_PAIR_FIELDS,
  savePairHint,
} from '../../../../core/combat/death-saves';
import type { HeldAnswer } from '../../../../core/held-rolls/held-roll-offer';
import { HeldRollPrompt } from '../../../../shared/held-roll-prompt/held-roll-prompt';
import { MultiRoll } from '../../../../shared/multi-roll/multi-roll';
import { D20Faces } from '../roll-mode/d20-faces';
import { SourceRows } from '../roll-mode/source-rows';
import { EndTurn } from '../turn-panel/end-turn';
import { RollPicker } from '../../../../shared/roll-picker/roll-picker';
import { DeathMarks } from './death-marks';

/**
 * What a player does while down (E6-13, RN-03): the death saves on their turn.
 * "Testes contra a morte" has the two rows of marks ("Sucessos 0 de 3",
 * "Falhas 1 de 3"), the one filled button "Rolar teste contra a morte" (the
 * d20 in the app or typed, RN-18) with "10 ou mais é um sucesso" under it, and
 * the small print; "Enquanto estiver caída" lists what they cannot do and the
 * one thing that brings them back. Once the save of the turn is rolled the
 * button gives way to the result, announced in a live region ("Teste contra a
 * morte: 1d20 (14) = 14. Sucesso."), and "Encerrar turno" stands in its place;
 * a stable character has nothing to roll. The master is the only one told a
 * character is dying: here the counts are all there is.
 */
@Component({
  selector: 'app-death-saves',
  imports: [
    D20Faces,
    DeathMarks,
    EndTurn,
    HeldRollPrompt,
    MatIconModule,
    MultiRoll,
    RollPicker,
    SourceRows,
  ],
  template: `
    <section class="card" aria-labelledby="ds-title">
      <h3 class="card__title" id="ds-title">Testes contra a morte</h3>
      @if (ownerOnly()) {
        <!-- The table hides the death saves (RN-24): only the owner and the master see these marks. -->
        <p class="private" data-testid="death-private"><mat-icon aria-hidden="true">visibility_off</mat-icon>Só você e o mestre</p>
      }
      <div class="row">
        <span class="row__name"><b>Sucessos</b><small>{{ count(own().deathSuccesses) }}</small></span>
        <app-death-marks kind="success" [count]="own().deathSuccesses" />
      </div>
      <div class="row">
        <span class="row__name"><b>Falhas</b><small>{{ count(own().deathFailures) }}</small></span>
        <app-death-marks kind="failure" [count]="own().deathFailures" />
      </div>

      @if (held(); as question) {
        <!-- The d20 is rolled and kept: a halfling's 1 asks Lucky first, then a Bardic Inspiration die; nothing is written until the player answers (SRD 5.1). -->
        <app-held-roll-prompt
          [offer]="question"
          look="card"
          [canApp]="canApp()"
          [canType]="canType()"
          [preferApp]="preferApp()"
          [busy]="busy()"
          (answer)="answer.emit($event)"
        />
      } @else if (own().deathSaveDue) {
        @if (pair(); as p) {
          <app-source-rows [sources]="own().deathSaveSources" />
          <app-multi-roll
            [fields]="fields"
            [combine]="p.combine"
            [canApp]="canApp()"
            [canType]="canType()"
            [preferApp]="preferApp()"
            [typeLink]="true"
            [hint]="hint(p)"
            totalNote="Teste contra a morte"
            [busy]="busy()"
            appLabel="Rolar teste contra a morte"
            (app)="roll.emit({ inApp: true })"
            (typed)="roll.emit({ faces: $event })"
          />
          <p class="rule"><b>Role 2d20: vale o {{ p.word }}. 10 ou mais é um sucesso</b></p>
        } @else {
          <app-roll-picker
            [compact]="true"
            [canApp]="canApp()"
            [canType]="canType()"
            [preferApp]="preferApp()"
            label="Role 1d20 para o teste contra a morte"
            hint="Role o seu dado e digite o número que saiu (1 a 20)."
            totalNote="Teste contra a morte"
            [busy]="busy()"
            appLabel="Rolar teste contra a morte"
            (app)="roll.emit({ inApp: true })"
            (typed)="roll.emit({ face: $event })"
          />
          <p class="rule"><b>Role 1d20: 10 ou mais é um sucesso</b></p>
        }
      } @else {
        @if (result()) {
          <p class="result" role="status" aria-live="polite">{{ result() }}</p>
        }
        @if (pairSave(); as s) {
          <app-d20-faces [roll]="s.roll" [mode]="s.mode" [sources]="s.sources" />
        }
        @if (stable()) {
          <p class="result">Estável: não rola mais testes contra a morte. Fica {{ down() }} até receber cura.</p>
        }
        <app-end-turn [own]="spent" [busy]="busy()" [block]="true" (endTurn)="endTurn.emit()" />
      }

      <ul class="print">
        <li>3 sucessos: você se estabiliza.</li>
        <li>3 falhas: o mestre confirma a morte.</li>
        <li>{{ twentyOnly() ? '' : '20 no dado: você volta com 1 PV. ' }}1 no dado: conta duas falhas.</li>
        <li>Dano em quem está {{ down() }} conta como uma falha.</li>
      </ul>
    </section>

    <section class="card" aria-labelledby="ds-down">
      <h3 class="card__title" id="ds-down">Enquanto estiver {{ down() }}</h3>
      <ul class="cannot">
        @for (t of cannot; track t) {
          <li>
            <mat-icon aria-hidden="true">block</mat-icon><span>{{ t }}</span><span class="tag">Não pode</span>
          </li>
        }
        <li>
          <mat-icon aria-hidden="true">check</mat-icon><span>Receber cura de um aliado: você volta a agir</span><span class="tag">Pode</span>
        </li>
      </ul>
    </section>
  `,
  styleUrl: './death-saves.scss',
  host: { style: 'display: flex; flex-direction: column; gap: var(--mr-space-4)' },
})
export class DeathSaves {
  /** The player's own combatant, down. */
  readonly own = input.required<Combatant>();
  readonly busy = input(false);
  readonly diceMode = input.required<DiceMode>();
  readonly dicePreference = input.required<DicePreference>();
  /** The sentence of the save just rolled this turn ("Teste contra a morte: ..."). */
  readonly result = input('');
  /** That save, to draw the pair of d20 under its sentence. */
  readonly save = input<DeathSave | null>(null);
  /** The table hides the death saves from the other players (RN-24): the card says who sees them. */
  readonly ownerOnly = input(false);
  /** The question the death save of this turn waits for, when its d20 was kept for one. */
  readonly held = input<HeldRollOffer | null>(null);

  readonly roll = output<DeathSaveDie>();
  /** The player's answer to the question that waits. */
  readonly answer = output<HeldAnswer>();
  readonly endTurn = output<void>();

  /** Nothing left to do while down: "Encerrar turno" is the one filled button and never asks. */
  protected readonly spent = { actionUsed: true, bonusActionUsed: true };
  protected readonly cannot = ['Atacar ou conjurar magias', 'Mover-se', 'Usar a reação'];
  protected readonly canApp = computed(() => this.diceMode() !== DiceMode.PHYSICAL);
  protected readonly canType = computed(() => this.diceMode() !== DiceMode.APP);
  protected readonly preferApp = computed(
    () => effectivePreference(this.diceMode(), this.dicePreference()) === DicePreference.APP,
  );
  protected readonly stable = computed(() => this.own().state === CombatantState.STABLE);
  /** "caída" or "caído", by the name (as the order's word is). */
  protected readonly down = computed(() => (article(this.own().label) === 'a' ? 'caída' : 'caído'));

  /** The two d20 of the save that is due, when it has advantage or disadvantage. */
  protected readonly pair = computed(() => pairOf(this.own().deathSaveMode));
  /** The save just rolled, when it took two d20: a save of one d20 is its sentence alone. */
  protected readonly pairSave = computed(() => {
    const save = this.save();
    return save?.roll && pairOf(save.mode) ? save : null;
  });
  /** The save just rolled was a 20 that gave no hit point: the card does not promise one. */
  protected readonly twentyOnly = computed(() => {
    const save = this.save();
    return !!save && isNaturalTwentySuccess(save);
  });
  protected readonly fields = SAVE_PAIR_FIELDS;
  protected readonly hint = savePairHint;

  protected count(n: number): string {
    return countText(n);
  }
}
