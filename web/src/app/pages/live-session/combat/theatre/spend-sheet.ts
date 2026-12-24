import { Component, computed, effect, inject, signal } from '@angular/core';
import { ConnectError } from '@connectrpc/connect';
import { MatButtonModule } from '@angular/material/button';
import { MatCheckboxModule } from '@angular/material/checkbox';
import { MatIconModule } from '@angular/material/icon';

import { EncounterBlockedReason } from '../../../../../gen/meurpg/play/v1/combat_pb';
import { STALE_CODES } from '../../../../core/combat/combat-calls';
import { CombatClient } from '../../../../core/combat/combat-client';
import { RULE_CANCELLED } from '../../../../core/combat/rule-warning';
import { MasterWarning } from '../../../../shared/rule-warning/master-warning';
import { creatureRefusal, creatureSubject } from '../../../../core/combat/commanded-words';
import { spendWarned } from '../commanded-warned';
import { combatErrorMessage, encounterBlocked } from '../../../../core/combat/combat-errors';
import type { CombatState } from '../../../../core/combat/combat-state';
import { spendPlan, turnHas } from '../../../../core/combat/theatre';
import { spendGoLabel } from '../../../../core/combat/theatre-jump';
import { metersFixed } from '../../../../core/units';
import { SheetFrame } from '../../../../shared/sheet/sheet-frame/sheet-frame';
import { injectSheet } from '../../../../shared/sheet/sheet-host';
import { SpendChoice } from './spend-choice';
import { SpendRows } from './spend-rows';
import { SpendStepper } from './spend-stepper';
import type { JumpLimits } from '../../../../../gen/meurpg/rules/v1/rules_pb';

let nextId = 0;

/** What the page hands the movement sheet. */
export interface SpendSheetData {
  readonly campaignId: string;
  readonly encounterId: string;
  /** Who spends: the player's character or one of their creatures. */
  readonly combatantId: string;
  /** The master spends for a character or its creature: the words name them. */
  readonly master?: boolean;
  /** The page's copy of the combat: the sheet reads what is left from it, and hands each answer back. */
  readonly state: CombatState;
  /** The combatant's jumps as the page last read them (`GetTurnOptions`): a live read, so a creature that falls prone loses "Saltar". */
  readonly jumps?: () => JumpLimits | null | undefined;
}

/**
 * "Gastar movimento" (RN-25, E10-04 states 5 to 8): a combat without a map has no "Mover" page, so the player says how far they went. A
 * number in meters, from 1,5 m to 1,5 m, and what is left after it. A creature with jump limits may also "Saltar" (#1170), and a prone one
 * crawls at double cost and does not jump (#1164). The app does not check the path or the reach (the master does): the
 * server only holds the sum to the movement the turn has (`SpendMovement`, `TOO_FAR`). A bottom sheet on a phone and a dialog from a tablet
 * up (`openSheet`); the plus stops at what is left, "Depois restam" follows the amount in a live region, and "Cancelar" and the filled
 * "Gastar 6,0 m" are the same width side by side, even at 320 px. The idempotency key is made once per amount, so a double tap never spends twice.
 */
@Component({
  selector: 'app-spend-sheet',
  imports: [MatButtonModule, MatCheckboxModule, MatIconModule, SheetFrame, SpendRows, SpendStepper],
  template: `
    <app-sheet-frame title="Gastar movimento" [subtitle]="subtitle()" [phone]="inSheet" (closed)="cancel()">
      @if (error()) {
        <div class="mr-notice mr-notice--danger" role="alert">
          <mat-icon aria-hidden="true">error</mat-icon>
          <p>{{ error() }}</p>
        </div>
      }
      @if (who()) {
        <app-spend-rows [choice]="choice" [busy]="busy()" />
        <div class="amount">
          <span class="amount__cap" role="status" [id]="capId">{{ view().caption }}</span>
          <app-spend-stepper [view]="view()" [busy]="busy()" [label]="stepperLabel()" [describedBy]="capId" (step)="choice.step($event)" />
        </div>
        <div>
          <dl class="sum" aria-live="polite">
            <div class="sum__row"><dt>Já gastou</dt><dd>{{ plan().spent }}</dd></div>
            <div class="sum__row"><dt>Vai gastar</dt><dd>{{ sum().amount }}</dd></div>
            <div class="sum__row sum__row--after"><dt>Depois restam</dt><dd>{{ sum().after }}</dd></div>
            <span class="bar" aria-hidden="true"><span class="bar__fill" [style.width.%]="sum().percent"></span></span>
          </dl>
          <div role="status">
            @if (view().stopLine) {
              <p class="limit">{{ view().stopLine }}</p>
            }
          </div>
        </div>
        @if (view().jumping && view().kind === 'long') {
          <mat-checkbox class="landing" [checked]="choice.landingDifficult()" [disabled]="busy()" (change)="choice.setLanding($event.checked)">Cai em terreno difícil</mat-checkbox>
        }
        <p class="note">
          <mat-icon aria-hidden="true">info</mat-icon>
          <span>O app não confere o caminho nem o alcance.{{ settleWith() }}</span>
        </p>
      } @else {
        <p class="note" role="status">Esse combatente não está mais no combate.</p>
      }
      <div foot class="actions">
        <button matButton="outlined" type="button" class="btn" (click)="cancel()">Cancelar</button>
        <button matButton="filled" type="button" class="btn btn--go" [disabled]="!view().can || busy()" disabledInteractive [class.btn--off]="!view().can" (click)="spend()">
          {{ label() }}
        </button>
      </div>
    </app-sheet-frame>
  `,
  styleUrl: './spend-sheet.scss',
})
export class SpendSheet {
  private readonly api = inject(CombatClient);
  private readonly warning = inject(MasterWarning);
  private readonly sheet = injectSheet<SpendSheetData, boolean>();
  protected readonly data = this.sheet.data;
  protected readonly inSheet = this.sheet.inSheet;
  protected readonly busy = signal(false);
  /** A request in the air: Esc and the backdrop do not close the sheet under it. */
  protected readonly lockWhileBusy = effect(() => this.sheet.lock(this.busy()));
  protected readonly error = signal('');

  protected readonly who = computed(
    () =>
      this.data.state.encounter()?.combatants.find((c) => c.id === this.data.combatantId) ?? null,
  );
  protected readonly choice = new SpendChoice(
    () => this.who(),
    () => this.data.jumps?.(),
    false,
    () => this.error.set(''),
  );
  protected readonly view = this.choice.view;
  protected readonly capId = `spend-cap-${nextId++}`;
  protected readonly plan = computed(() =>
    spendPlan(this.who() ?? { speedDft: 1, movementLeftDft: 0, movementUsedDft: 0 }),
  );
  /** The sum's rows: what this spend costs and what is left after it. */
  protected readonly sum = computed(() => {
    const c = this.who();
    const after = Math.max(0, (c?.movementLeftDft ?? 0) - this.view().costDft);
    return {
      amount: metersFixed(this.view().costDft / 10),
      after: metersFixed(after / 10),
      percent: Math.min(100, (after / Math.max(1, c?.speedDft ?? 1)) * 100),
    };
  });
  protected readonly subtitle = computed(() =>
    turnHas(this.plan().total, this.theCreature() || undefined),
  );
  protected readonly label = computed(() => spendGoLabel(this.view()));
  /** "O Canhão" for a commanded creature (#874), whose movement is not the player's; else empty, and they read "você". */
  protected readonly theCreature = computed(() => creatureSubject(this.who()));
  /** Where the player ended up, for the master to hear. */
  protected readonly settleWith = computed(() => {
    const who = this.theCreature();
    if (!who) {
      return ' Combine com o mestre onde você ficou.';
    }
    const name = `${who.charAt(0).toLowerCase()}${who.slice(1)}`;
    return this.data.master ? '' : ` Combine com o mestre onde ${name} ficou.`;
  });
  protected readonly stepperLabel = computed(() => {
    const v = this.view();
    if (!v.jumping) {
      const who = this.theCreature();
      return `Quanto ${who ? `${who.charAt(0).toLowerCase()}${who.slice(1)}` : 'você'} gastou`;
    }
    return v.kind === 'high' ? 'Altura do salto' : 'Distância do salto';
  });

  protected cancel(): void {
    this.sheet.close(false);
  }

  private async reread(err: unknown): Promise<void> {
    // A lost answer (Unavailable, DeadlineExceeded) too: the server may have spent it, and the next press reads first.
    if (STALE_CODES.has(ConnectError.from(err).code)) {
      try {
        this.data.state.apply(await this.api.turn.get(this.data.campaignId));
      } catch {
        // The stream's next read brings it.
      }
    }
  }

  protected async spend(): Promise<void> {
    if (!this.view().can || this.busy()) {
      return;
    }
    this.busy.set(true);
    this.error.set('');
    try {
      const { distanceFt, jump } = this.choice.request();
      const res = await spendWarned(this.warning, this.api.moves, this.data, {
        distanceFt,
        key: this.choice.key,
        jump,
      });
      if (res === RULE_CANCELLED) {
        return;
      }
      this.data.state.apply(res.encounter);
      this.sheet.close(true);
    } catch (err) {
      // A refusal that means the screen is stale reads the combat again first, so "a tela foi atualizada" is true and the numbers are the server's.
      await this.reread(err);
      const blocked = encounterBlocked(err);
      this.error.set(
        // A jump past its limit has its own sentence, the map's; anything else that is too far is the movement.
        blocked?.reason === EncounterBlockedReason.TOO_FAR && !blocked.jumpLimitDft
          ? `${this.theCreature() || 'Você'} só tem ${this.plan().left} neste turno. Escolha menos.`
          : creatureRefusal(err, this.who()) || combatErrorMessage(err, 'gastar o movimento'),
      );
    } finally {
      this.busy.set(false);
    }
  }
}
