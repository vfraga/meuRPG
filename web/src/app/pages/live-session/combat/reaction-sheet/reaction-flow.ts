import { type WritableSignal, signal } from '@angular/core';

import {
  type ConcentrationSaveResult,
  EncounterBlockedReason,
  type ReactionResult,
  type ReactionWindow,
} from '../../../../../gen/meurpg/play/v1/combat_pb';
import type { AnswerHeldRollResponse } from '../../../../../gen/meurpg/play/v1/resources_pb';
import type { SlotRow } from '../../../../core/combat/cast-flow';
import { type CombatClient } from '../../../../core/combat/combat-client';
import {
  type ConcentrationAnswer,
  type ReactionAnswer,
} from '../../../../core/combat/combat-client-types';
import { combatErrorMessage, encounterBlocked } from '../../../../core/combat/combat-errors';
import { isOptionalReaction } from '../../../../core/combat/reaction-autopass';
import type { SlotAfter } from '../../../../core/combat/reactions';
import { ActionKey } from '../../../../core/connect/idempotency';
import { ExtraDiceState } from '../../../../core/effects/extra-dice-state';
import { HeldRollController } from '../../../../core/held-rolls/held-roll-controller';
import type { HeldAnswer } from '../../../../core/held-rolls/held-roll-offer';
import type { ResourceClient } from '../../../../core/resources/resources-client';
import { rerollShow } from '../../../../shared/held-roll-prompt/held-roll-shows';
import {
  type RollAnimator,
  type RollShow,
  showOfConcentration,
  showOfReaction,
} from '../../../../shared/roll-overlay/roll-animator';
import { runBusy } from '../../../../shared/sheet/run-busy';
import type { ReactionSheetData, ReactionSheetResult } from './reaction-sheet-data';
import { slotAfter } from './reaction-sheet-view';
import type { FavorSpend } from '../../../../core/play/favor-spend';
import { RULE_CANCELLED } from '../../../../core/combat/rule-warning';
import { MasterWarning } from '../../../../shared/rule-warning/master-warning';
import { inject } from '@angular/core';
import { answerWarned } from '../answer-warned';

/** The three steps of the sheet: the question, the die, the answer. */
export type Step = 'ask' | 'roll' | 'result';

/** What the answer did, once the server told it. */
export type Answered =
  | { readonly kind: 'reaction'; readonly result: ReactionResult }
  | { readonly kind: 'concentration'; readonly result: ConcentrationSaveResult };

/** What the flow reads from the sheet that builds it. */
export interface ReactionFlowHost {
  readonly data: ReactionSheetData;
  readonly api: CombatClient;
  /** Read when the player answers about the die: a sheet that never asks does not build the client. */
  readonly resources: () => ResourceClient;
  readonly animator: RollAnimator;
  readonly close: (result?: ReactionSheetResult) => void;
  /** The window being asked: the first one, then the second step the answer opened. */
  readonly asked: () => ReactionWindow;
  readonly chosen: () => SlotRow | null;
  /** The box of the master's Inspiração for the concentration save: ticked, the save spends it. */
  readonly fav?: FavorSpend;
}

/**
 * The calls of the reaction sheet and what they leave: the answer, the concentration save, the questions about the
 * Lucky and the Bardic Inspiration die, the monk's second step. The sheet keeps what the question collects and draws;
 * this keeps the step it is on, what is in the air and what came back.
 */
export class ReactionFlow {
  /** The sheet opened on the monk's second step (after a reload): it starts at "Devolver?". */
  readonly secondStep: boolean;
  readonly step: WritableSignal<Step>;
  readonly busy = signal(false);
  readonly error = signal('');
  readonly typingSave = signal(false);
  /** The concentration save's d20 was rolled and kept and the save waits for a question: the halfling's Lucky ("Tirou 1:
   * rolar de novo?") first, then the Bardic Inspiration die's. The window stays open. */
  readonly held: HeldRollController;
  /** The answer whose Counterspell check waits on the question, to show its result once the question is answered. */
  private heldAnswer: ReactionAnswer | null = null;
  /** The d4 an effect adds to the typed saving throw (Bênção, Perdição): asked when the server says the roll takes them. */
  readonly extra = new ExtraDiceState();
  /** What the answer did, once the server told it. */
  readonly answered = signal<Answered | null>(null);
  readonly afterSlot = signal<SlotAfter | null>(null);
  /** The monk's second step: the window that asks "Devolver?". */
  readonly nextWindowId: WritableSignal<string>;
  /** When the player moved to the die (ms), after the server was told; `null` before. */
  readonly rollingAt = signal<number | null>(null);
  /** One key per answer (its slot, its die): a repeated tap is a retry, another answer is a new request. */
  private readonly keys = new ActionKey();

  private readonly warning = inject(MasterWarning);

  constructor(private readonly host: ReactionFlowHost) {
    this.held = new HeldRollController({
      send: (holdId, answer, key) =>
        host.resources().answerHeldRoll(host.data.campaignId, holdId, answer, key),
      settle: (res, done) => this.answeredHeld(res, done.answer),
      busy: this.busy,
      error: this.error,
    });
    this.secondStep = host.data.window.prompt.case === 'deflectThrow';
    this.step = signal<Step>(this.secondStep ? 'result' : 'ask');
    this.nextWindowId = signal(this.secondStep ? host.data.window.id : '');
  }

  /**
   * The player moves to the die: the server is told (the master's clock would pass this reaction at 30 s, in the
   * middle of the roll) and the longer wait counts from now. Telling is best effort: if it fails, the roll goes on
   * with the 30 s clock, as before.
   */
  goRoll(): void {
    this.step.set('roll');
    const w = this.host.asked();
    if (this.rollingAt() !== null || !isOptionalReaction(w)) {
      return;
    }
    this.rollingAt.set(Date.now());
    void this.tellRolling(w.id);
  }

  private async tellRolling(windowId: string): Promise<void> {
    try {
      const e = await this.host.api.attacks.markReactionRolling(
        this.host.data.campaignId,
        this.host.data.encounterId,
        windowId,
      );
      this.host.data.state.apply(e);
    } catch {
      // The window may have been answered meanwhile; the stream shows the truth.
      this.rollingAt.set(null);
    }
  }

  async send(answer: ReactionAnswer): Promise<void> {
    const w = this.host.asked();
    await runBusy(
      this.busy,
      this.error,
      async () => {
        const res = await answerWarned(
          this.warning,
          this.host.api.attacks,
          () => this.host.data.state.encounter(),
          'Reação',
          {
            campaignId: this.host.data.campaignId,
            encounterId: this.host.data.encounterId,
            window: w,
            answer,
            key: this.keys.keyFor({ window: w.id, answer }),
          },
        );
        if (res === RULE_CANCELLED) {
          return;
        }
        this.host.data.state.apply(res.encounter);
        if (!answer.use) {
          this.host.close();
          return;
        }
        if (res.held) {
          // The Counterspell's check is kept for a question: the window stays open and nothing is spent (Lucky's first).
          this.heldAnswer = answer;
          this.held.ask(res.held);
          this.step.set('ask');
          return;
        }
        this.showReaction(answer, res.result);
      },
      async (err) => {
        await this.failed(err, answer, 'usar a reação');
      },
    );
  }

  /** The reaction was answered: what it did, and the dice of its result sheet, tumbling (a physical die is never animated). */
  private showReaction(answer: ReactionAnswer, result: ReactionResult | undefined): void {
    if (result) {
      this.afterSlot.set(slotAfter(answer, this.host.chosen()));
      this.nextWindowId.set(result.nextWindowId);
      this.answered.set({ kind: 'reaction', result });
      this.play(() => showOfReaction(result));
    }
    this.step.set('result');
    this.typingSave.set(false);
  }

  async concentrate(how: ConcentrationAnswer): Promise<void> {
    if (this.busy()) {
      return;
    }
    const w = this.host.asked();
    const extra = this.extra.take(how.kind === 'typed');
    if (extra === null) {
      this.error.set(this.extra.missingText());
      return;
    }
    const typedMore: ConcentrationAnswer =
      how.kind === 'typed' && extra.length > 0 ? { ...how, extra } : how;
    // The table die ticked ("Usar <nome>") goes with the roll the app or the player rolls.
    const maneuverKey = this.extra.maneuverKey();
    const withDie: ConcentrationAnswer =
      maneuverKey && (typedMore.kind === 'app' || typedMore.kind === 'typed')
        ? { ...typedMore, maneuverKey }
        : typedMore;
    // The Inspiração goes with a d20 that is rolled (never with the roll left to the master, or the master's keeping it).
    const spend = (withDie.kind === 'app' || withDie.kind === 'typed') && !!this.host.fav?.spend();
    const sent: ConcentrationAnswer = spend ? { ...withDie, spendFavor: true } : withDie;
    await runBusy(
      this.busy,
      this.error,
      async () => {
        const res = await this.host.api.attacks.resolveConcentrationSave(
          this.host.data.campaignId,
          this.host.data.encounterId,
          w.id,
          sent,
          this.keys.keyFor({ window: w.id, how: sent }),
        );
        this.host.data.state.apply(res.encounter);
        this.host.fav?.spent();
        if (res.held) {
          // Nothing was written: the window stays open and the question comes (Lucky's first).
          this.held.ask(res.held);
          this.typingSave.set(false);
          return;
        }
        if (!res.result) {
          // Left to the master: nothing more to read here.
          this.host.close();
          return;
        }
        this.showSave(res.result);
      },
      async (err) => {
        const more = this.extra.fromRefusal(err);
        if (more) {
          this.error.set(more);
          return;
        }
        const favor = this.host.fav?.refused(err);
        if (favor) {
          this.error.set(favor);
          return;
        }
        await this.failed(err, null, 'resolver o teste de concentração');
      },
    );
  }

  private showSave(result: ConcentrationSaveResult): void {
    this.answered.set({ kind: 'concentration', result });
    this.play(() => showOfConcentration(result));
    this.step.set('result');
    this.typingSave.set(false);
  }

  /** What the answer to the question brought: the save settled now with the new d20 (or the 1), or, when the character
   * holds a Bardic Inspiration die, the die's question next, on the new roll (the d20 the app rolled again tumbles). */
  private answeredHeld(res: AnswerHeldRollResponse, answer: HeldAnswer): void {
    const counter = res.result.case === 'counterspellCheck' ? res.result.value : null;
    const settled = res.result.case === 'concentrationSave' ? res.result.value : counter;
    if (!settled?.encounter || (!settled.result && !res.next)) {
      throw new Error('AnswerHeldRoll answered without its result');
    }
    this.host.data.state.apply(settled.encounter);
    if (res.next) {
      const next = res.next;
      if (answer.kind === 'lucky') {
        this.play(() => rerollShow(next.d20, answer.roll));
      }
      return;
    }
    if (counter?.result && this.heldAnswer) {
      this.showReaction(this.heldAnswer, counter.result);
      return;
    }
    this.showSave(settled.result as ConcentrationSaveResult);
  }

  /** The dice tumble; whatever happens here never turns an answered reaction into an error. */
  private play(make: () => RollShow | null): void {
    try {
      const show = make();
      if (show) {
        this.host.animator.play(show);
      }
    } catch {
      // The animation is a nicety: the result is already on the sheet.
    }
  }

  /** A refusal: the die Counterspell needed asks for itself; an answer out of order reads the combat again. */
  private async failed(err: unknown, answer: ReactionAnswer | null, what: string): Promise<void> {
    const blocked = encounterBlocked(err);
    if (blocked?.reason === EncounterBlockedReason.REACTION_NEEDS_ROLL && answer && !answer.die) {
      this.goRoll();
      return;
    }
    this.error.set(combatErrorMessage(err, what));
    if (blocked?.reason === EncounterBlockedReason.NOT_YOUR_TURN_TO_ANSWER) {
      try {
        const fresh = await this.host.api.turn.get(this.host.data.campaignId);
        if (fresh) {
          this.host.data.state.apply(fresh);
        }
      } catch {
        // The stream's next event reads it again.
      }
    }
  }

  back(): void {
    this.step.set('ask');
    this.error.set('');
  }

  /** "Devolver (1 de chi)": the page opens the attack, which names this window. */
  throwBack(): void {
    const id = this.nextWindowId();
    if (id) {
      this.host.close({ throwWindowId: id });
    }
  }

  /** "Guardar a flecha": the second step is passed. */
  async keepMissile(): Promise<void> {
    const id = this.nextWindowId();
    if (!id || this.busy()) {
      this.host.close();
      return;
    }
    await runBusy(
      this.busy,
      this.error,
      async () => {
        const answer: ReactionAnswer = { use: false };
        this.host.data.state.apply(
          (
            await this.host.api.attacks.answerReaction(
              this.host.data.campaignId,
              this.host.data.encounterId,
              id,
              answer,
              this.keys.keyFor({ window: id, answer }),
            )
          ).encounter,
        );
        this.host.close();
      },
      (err) => {
        this.error.set(combatErrorMessage(err, 'guardar a flecha'));
      },
    );
  }
}
