import {
  type WritableSignal,
  afterNextRender,
  computed,
  DestroyRef,
  effect,
  inject,
  Injector,
  runInInjectionContext,
  signal,
  untracked,
} from '@angular/core';

import {
  type HeldRollOffer,
  type PendingDamage,
} from '../../../../../gen/meurpg/play/v1/combat_pb';
import type { AnswerHeldRollResponse } from '../../../../../gen/meurpg/play/v1/resources_pb';
import type { CombatClient } from '../../../../core/combat/combat-client';
import { attackResult } from '../../../../core/combat/combat-client-wire';
import { HeldFollow } from '../../../../core/held-rolls/held-follow';
import {
  HeldRollController,
  wasAnsweredHere,
} from '../../../../core/held-rolls/held-roll-controller';
import { heldOfferOf } from '../../../../core/held-rolls/held-roll-offer';
import { ReleaseAsking } from '../../../../core/combat/release-question';
import { CastBefore } from '../../../../core/combat/cast-wait';
import type { RuleCancelled } from '../../../../core/combat/rule-warning';
import { ResourceClient } from '../../../../core/resources/resources-client';
import type { SheetHandle } from '../../../../shared/sheet/sheet-host';
import { watchGroupSum } from '../attack-sheet/group-sum-follow';
import { givesReleaseWayToDie, givesWayWhenSettled } from '../settled-sheet';
import { waitingNow } from '../reaction-queue/master-release-reads';
import type { ReadiedWindowSheetData } from './readied-window-data';
import type { ReadiedWindowWait } from './readied-window-wait';
import { ReleaseResult, type ReleaseRolled, stillToRoll } from './release-result';
import { FightSheets } from '../../../../shared/sheet/fight-sheets';

export type ReadiedStage = 'ask' | 'roll' | 'held' | 'question' | 'result';

/** What `ReadiedAfter` reads of the sheet it works for. */
export interface ReadiedAfterHost {
  readonly data: ReadiedWindowSheetData;
  readonly api: CombatClient;
  readonly wait: ReadiedWindowWait;
  readonly stage: WritableSignal<ReadiedStage>;
  readonly sheet: Pick<SheetHandle<unknown, void>, 'close' | 'allowDismiss' | 'restoreDismiss'>;
  readonly host: HTMLElement;
  /** The answer of the window is on its way. */
  readonly busy: WritableSignal<boolean>;
  readonly canApp: boolean;
  /** The held action is released ray by ray. */
  readonly rays: () => boolean;
  /** The creature the release is aimed at; `''` when it is aimed at more than one. */
  readonly target: () => string | undefined;
  /** The server dropped the roll it held: the window takes an answer again, and so does the sheet. */
  readonly giveBack: () => void;
  /** The window left the combat before any use was sent. */
  readonly gone: () => boolean;
}

/** What was known when the use was sent. */
export interface ReadiedSent {
  readonly use: boolean;
  /** The held action rolls here. */
  readonly rolls: boolean;
  /** The damages already owed. */
  readonly owed: readonly string[];
}

/**
 * What became of the release of a readied action (#938): the question of a held roll (the attack sheet's and the cast sheet's own
 * pieces), the wait for other reactions and the result. While the sheet is open it follows its release from the combat, not only
 * from its own answer: a question may come after another's reaction, from the stream before the answer, or be answered elsewhere.
 * Build it in an injection context.
 */
export class ReadiedAfter {
  private readonly injector = inject(Injector);
  private readonly animator = inject(FightSheets).rollDice();

  readonly question = new HeldRollController({
    send: (holdId, answer, key) =>
      this.injector.get(ResourceClient).answerHeldRoll(this.h.data.campaignId, holdId, answer, key),
    settle: (res) => this.settled(res),
  });
  /** The master answered for the player: the question goes and a line takes its place. */
  readonly follow = new HeldFollow(this.question);
  /** What the release rolled: the attack with its damage, or the cast. */
  readonly result = signal<ReleaseResult | null>(null);
  /** The question this sheet asked was answered elsewhere and left nothing: only the line that says so is in it. */
  private readonly leftEmpty = signal(false);
  /** Nothing of the release is left to answer or roll: the result with no damage to come, or a question gone for good. */
  private readonly spent = computed(() => {
    const r = this.result();
    if (this.busy()) {
      return false;
    }
    if (this.h.stage() === 'result') {
      return !!r && r.finished() && !r.waiting() && !r.castWaits();
    }
    return this.leftEmpty() && !this.question.offer();
  });
  /** The use was sent and its roll is held for other windows: the window leaving the combat is then the use. */
  readonly useHeld = signal(false);
  /** The roll is out (it waits for other reactions) or its damage is owed: the sheet can be closed. */
  readonly dismissable = computed(() => this.h.stage() === 'held' || !!this.result()?.asksDamage());
  /** A question is on screen: it is answered, not dismissed. */
  readonly asking = computed(() => this.h.stage() === 'question' && !!this.question.offer());
  readonly busy = computed(() => this.question.busy() || !!this.result()?.state.busy());
  /** The sheet's foot holds something once the use was sent: "Voltar à sessão", or the note of a damage owed with no clock. */
  readonly footed = computed(() => {
    if (this.h.stage() === 'question') {
      return !this.question.offer();
    }
    const r = this.h.stage() === 'result' ? this.result() : null;
    return !!r && (!r.asksDamage() || !r.nextRoll()?.pending?.healing);
  });
  private readonly release: ReleaseAsking;
  private sent: ReadiedSent | null = null;
  /** The combat from before the cast: what a player's new conditions are read against. */
  private readonly before = new CastBefore();
  /** The creature a question of this release names; the only one a sheet that sent nothing knows. */
  private askedTarget = '';
  private owed = false;
  private recovering = false;
  /** The sheet is gone: a read that comes back late shows nothing. */
  private destroyed = false;

  constructor(private readonly h: ReadiedAfterHost) {
    this.release = h.data.asking ?? new ReleaseAsking(h.data.readied, h.data.window);
    givesWayWhenSettled(h.sheet, h.data.state, () => h.gone() || this.spent());
    givesReleaseWayToDie(h.sheet, h.data, this.release, h.stage, h.busy);
    inject(DestroyRef).onDestroy(() => {
      this.destroyed = true;
      this.result()?.state.reread.clear();
    });
    effect(() => this.release.inAir.set(h.busy() || this.question.busy()));
    effect(() => {
      if (this.dismissable()) {
        h.sheet.allowDismiss();
      }
    });
    effect(() => {
      h.data.state.encounter();
      const result = this.result();
      if (result) {
        untracked(() => void result.follow());
      }
    });
    effect(() => {
      const me = this.reactor();
      const shown = this.question.offer();
      const gone = h.wait.gone();
      const stage = h.stage();
      // A later read of the combat is what tells a dropped roll.
      h.data.state.encounter();
      // While a call is in the air its answer says what comes.
      if (!h.busy() && !this.question.busy() && stage !== 'result') {
        untracked(() => this.reconcile(me ? heldOfferOf(me) : undefined, shown, gone, stage));
      }
    });
    // After the damage the focus goes to "Voltar à sessão", once it is drawn.
    effect(() => {
      const owes = !!this.result()?.asksDamage();
      if (this.owed && !owes) {
        untracked(() => this.focus('[data-testid=release-done]'));
      }
      this.owed = owes;
    });
  }

  /** Sends the use of `key`, and keeps the combat from before it for as long as the server may have it. */
  sending<T>(key: string, send: () => Promise<T | RuleCancelled>): Promise<T | RuleCancelled> {
    this.release.sending(this.h.target());
    return this.before.send(key, this.h.data.state.encounter(), send);
  }

  /** The answer of the window: what the sheet does next. */
  answered(
    res: ReleaseRolled & {
      readonly held?: HeldRollOffer;
      readonly result?: { readonly used: boolean };
    },
    sent: ReadiedSent,
  ): void {
    this.sent = sent;
    if (sent.use && res.held) {
      // No outcome yet: this sheet asks the question, and shows the result once it is answered.
      this.release.answeredWith(res.held.holdId);
      this.ask(res.held);
    } else if (sent.use && res.result?.used === false) {
      // The roll waits for other reactions: the window stays open, and so does this prompt.
      if (this.h.stage() === 'roll') {
        this.h.wait.finish();
        this.h.stage.set('held');
      }
      this.useHeld.set(true);
    } else if (
      sent.use &&
      (res.attackRoll ||
        (res.cast && (sent.rolls || stillToRoll(res.cast.pendingDamages).length > 0)))
    ) {
      // Darts and a saving throw roll nothing to answer, yet leave a damage: it is asked here too.
      this.show(res);
    } else {
      this.h.sheet.close();
    }
  }

  private reactor() {
    const { data } = this.h;
    return data.state.encounter()?.combatants.find((c) => c.id === data.window.reactorId);
  }

  /** `open` is the question the combat has on the reactor now, `shown` the one on screen. */
  private reconcile(
    open: HeldRollOffer | undefined,
    shown: HeldRollOffer | null,
    gone: boolean,
    stage: ReadiedStage,
  ): void {
    if (shown) {
      this.follow.see(open);
      // Answered somewhere else, by whoever: the combat no longer asks it, so neither does the sheet.
      if (this.question.offer() === shown && open?.holdId !== shown.holdId) {
        this.question.ask(null);
      }
      return;
    }
    const mine = !!open && this.release.owns(open, this.h.data.state.encounter());
    if (open && mine && !wasAnsweredHere(open)) {
      this.ask(open);
    } else if (stage === 'question' || this.useHeld()) {
      if (gone) {
        void this.recover();
      } else if (!open && this.dropped()) {
        this.takeBack();
      }
    }
  }

  /** The window is listed, no question of this release is open and nothing else is waited for: the server dropped the roll. */
  private dropped(): boolean {
    const { data } = this.h;
    const encounter = data.state.encounter();
    if (!encounter || !data.readied) {
      return false;
    }
    const takes = () => !encounter.reactionWait;
    return waitingNow(encounter, data.window, data.readied, takes) === 'back';
  }

  private takeBack(): void {
    this.useHeld.set(false);
    this.question.ask(null);
    // The question it was refused on is gone with the roll: its error would come back over the next send.
    this.question.error.set('');
    this.askedTarget = '';
    // The window is a question again: the leave the wait gave to close the sheet goes with it.
    this.h.sheet.restoreDismiss();
    this.h.giveBack();
  }

  private ask(offer: HeldRollOffer): void {
    this.h.data.onHeld?.(offer.holdId);
    this.h.wait.finish();
    this.askedTarget = offer.targetId;
    this.question.ask(offer);
    this.h.stage.set('question');
  }

  /** The answer to the held question: another question follows it, or the attack or the cast it held. */
  private settled(res: AnswerHeldRollResponse): void {
    if (res.result.case === 'attack') {
      const attack = attackResult(res.result.value);
      this.h.data.state.apply(attack.encounter);
      if (res.next) {
        this.release.answeredWith(res.next.holdId);
      } else {
        this.show({ attackRoll: attack.roll, pendingDamage: attack.pending, cast: undefined });
      }
      return;
    }
    const held = res.result.case === 'spellCast' ? res.result.value : null;
    if (held?.encounter) {
      this.h.data.state.apply(held.encounter);
    }
    if (res.next) {
      this.release.answeredWith(res.next.holdId);
      return;
    }
    if (held?.cast) {
      this.show({ attackRoll: undefined, pendingDamage: undefined, cast: held.cast });
    } else {
      this.h.sheet.close();
    }
  }

  /** The roll is out and the sheet has no answer of it: the damage it left, else it closes (or keeps the line that says who
   * answered its question). */
  private async recover(): Promise<void> {
    if (this.recovering) {
      return;
    }
    const asked = this.h.stage() === 'question';
    this.recovering = true;
    const made = await this.damagesMade(this.sent?.owed ?? []);
    this.recovering = false;
    if (this.destroyed || this.question.offer() || this.h.stage() === 'result') {
      return;
    }
    if (made.length === 0) {
      if (asked) {
        this.leftEmpty.set(true);
      } else {
        this.h.sheet.close();
      }
      return;
    }
    // Without dice of its own (darts, a saving throw) there is no attack to head the damage with: it is listed, as the rays are.
    const listed = this.h.rays() || made.length > 1 || this.sent?.rolls === false;
    const one = listed ? undefined : made[0];
    this.show(
      { attackRoll: undefined, pendingDamage: one, cast: undefined, castResume: one ? [] : made },
      this.namedBy(made),
    );
  }

  /** The one creature the damages found are of; `''` when the release was at more than one. */
  private namedBy(made: readonly PendingDamage[]): string {
    const several = this.h.target() === '' || new Set(made.map((p) => p.targetId)).size > 1;
    return several ? '' : made[0].targetId;
  }

  /** The damages the held release left, read from the readier's turn options; none when they cannot be read. */
  private async damagesMade(owed: readonly string[]): Promise<readonly PendingDamage[]> {
    const { data, api } = this.h;
    try {
      const res = await api.moves.turnOptions(
        data.campaignId,
        data.encounterId,
        data.window.reactorId,
      );
      return stillToRoll(res.pendingDamages).filter(
        (p) =>
          p.attackerId === data.window.reactorId &&
          p.attackKey === data.readied?.actionKey &&
          !owed.includes(p.id),
      );
    } catch {
      return [];
    }
  }

  /** The same sheet shows what was rolled and, for a hit, asks the damage right there. */
  private show(rolled: ReleaseRolled, targetId = this.askedTarget || this.h.target()): void {
    const { data } = this.h;
    // A spell's result says who it was aimed at; with more than one creature there is no single name.
    const aimed = [...new Set(rolled.cast?.targets.map((t) => t.combatantId))];
    const named = aimed.length > 1 ? '' : (aimed[0] ?? targetId);
    const combatants = data.state.encounter()?.combatants ?? [];
    this.h.wait.finish();
    const result = new ReleaseResult({
      campaignId: data.campaignId,
      encounterId: data.encounterId,
      round: data.round,
      attackerId: data.window.reactorId,
      actionKey: data.readied?.actionKey ?? '',
      name: data.readied?.actionNamePt ?? '',
      targetLabel: combatants.find((c) => c.id === named)?.label ?? '',
      rolled,
      before: this.before.of(null),
      kind: data.readied?.kind,
      diceMode: data.diceMode,
      preference: data.preference,
      state: data.state,
      canApp: this.h.canApp,
      api: this.h.api,
      animator: this.animator,
    });
    runInInjectionContext(this.injector, () => watchGroupSum(result.state, this.h.api));
    this.result.set(result);
    this.h.stage.set('result');
    this.focus('h2');
  }

  private focus(selector: string): void {
    afterNextRender(() => (this.h.host.querySelector(selector) as HTMLElement | null)?.focus(), {
      injector: this.injector,
    });
  }
}
