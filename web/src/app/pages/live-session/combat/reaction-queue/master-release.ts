import {
  computed,
  effect,
  type EffectRef,
  runInInjectionContext,
  signal,
  untracked,
  type WritableSignal,
} from '@angular/core';

import {
  type Encounter,
  EncounterStatus,
  type ReactionWindow,
} from '../../../../../gen/meurpg/play/v1/combat_pb';
import { EffectRollKind } from '../../../../../gen/meurpg/play/v1/lasting_effects_pb';
import type { RayDie, ReactionAnswer } from '../../../../core/combat/combat-client-types';
import { aimedUse } from '../../../../core/combat/readied-release';
import type { MasterReleaseHost } from './master-release-host';
import type { MasterReleasePicked } from './master-release-picked';
import { masterResult } from './master-release-result';
import { heldWaitText } from './reaction-queue-text';
import {
  damageIdsNow,
  damagesLeft,
  othersText,
  readAgain,
  type ReleaseOf,
  waitingNow,
} from './master-release-reads';
import { MasterReleaseGone } from './master-release-gone';
import { readiedRefusalText } from '../../../../core/combat/readied-refusal';
import {
  type ReleaseRoll,
  releaseAnswerOf,
  releaseRollOf,
  singleDiceRefusal,
} from '../../../../core/combat/release-roll';
import { ReleaseWatch } from '../../../../core/combat/release-watch';
import { RULE_CANCELLED } from '../../../../core/combat/rule-warning';
import { ActionKey } from '../../../../core/connect/idempotency';
import { dieFields, rollDiceOf } from '../../../../core/effects/effects';
import { ExtraDiceState } from '../../../../core/effects/extra-dice-state';
import { answerWarned } from '../answer-warned';
import { watchGroupSum } from '../attack-sheet/group-sum-follow';
import { askDice } from '../readied-window-sheet/readied-ask-dice';
import { ReadiedImages } from '../readied-window-sheet/readied-images';
import { readiedRays } from '../readied-window-sheet/readied-rays';
import type { ReleaseResult, ReleaseRolled } from '../readied-window-sheet/release-result';

/** What did not load when the step opened: the turn options of the readier, or the details of the held spell. */
export type ReleaseUnread = 'options' | 'spell';

/** The roll is out and has no result yet: held for the roller's question, or for other reactions. */
interface ReleaseWaiting {
  readonly kind: 'held' | 'reactions';
  readonly text: string;
}

/**
 * The roll step of a readied action the master releases for its player, inside the row of the queue (#938, board 938-05): the same
 * dice as the player's window (`releaseRollOf`, the rays, the effect's die), the answer with the master's warning and the result
 * with the damage a hit asks. The window leaves the queue once answered, so this state outlives the row that opened it. What was
 * picked in the row is kept as it was when the step opened.
 */
export class MasterRelease {
  readonly extra = new ExtraDiceState();
  readonly images: ReadiedImages;
  /** The d20 the server said the one attack takes, once it refused the number sent. */
  private readonly asked = signal<1 | 2 | null>(null);
  /** What the row had picked when the step opened; "Tentar de novo" fills in what did not load. */
  private readonly chosen: WritableSignal<MasterReleasePicked>;
  /** What did not load; while set, nothing is typed and only the master's tap rolls in the app. */
  readonly unread: WritableSignal<ReleaseUnread | null>;
  readonly roll = computed(() => releaseRollOf({ ...this.chosen(), faces: this.asked() }));
  readonly rays;
  readonly busy = signal(false);
  readonly error = signal('');
  readonly result = signal<ReleaseResult | null>(null);
  /** The fields are open ("Digitar por X"), and the numbers typed in them: kept here, so a step drawn again has them. */
  readonly typing = signal(false);
  readonly castTyping = signal(false);
  readonly drafts = new Map<string, readonly string[]>();
  /** The typed field the master is in, by its place in the step: a step drawn again takes the focus back to it. */
  field: number | null = null;
  /** Where the focus goes the next time the step is drawn. */
  readonly focusWanted = signal<'first' | 'result' | 'close' | null>('first');
  private readonly waiting = signal<ReleaseWaiting | null>(null);
  /** The roll that waited left nothing this screen can read: it was resolved elsewhere, or the window left with no roll. */
  private readonly lost = signal(false);
  private readonly left: MasterReleaseGone;
  /** This step sent an answer the server took. */
  private sent = false;
  private readonly watch: ReleaseWatch;
  private readonly key = new ActionKey();
  private readonly encounterId: string;
  private readonly first: Encounter;
  /** The damages owed before this release; `null` when they could not be read, and then none found is taken for its own. */
  private owed: readonly string[] | null = [];
  /** The combat as the answer left it: only a later one says what became of the roller's own question. */
  private heldSince: Encounter | null = null;
  private reading = false;

  /** The window went away before the step was answered: the player answered, the wait ran out, or the trigger was undone. */
  private readonly gone = computed(
    () => !this.result() && !this.waiting() && !this.lost() && !this.busy() && this.watch.gone(),
  );
  /** The sentence that stands in the place of the dice: what the roll waits for, or why there is nothing to roll. */
  readonly note = computed(() => {
    if (this.lost()) {
      return this.left.text();
    }
    return this.waiting()?.text ?? (this.gone() ? this.left.text() : '');
  });
  /** "Fechar" is offered: nothing more comes to this step, and no damage is owed to it. */
  readonly closable = computed(() => {
    const result = this.result();
    if (result) {
      return !result.asksDamage() && !result.waiting() && !result.castWaits();
    }
    return this.lost() || this.gone();
  });
  /** The step is on screen and not answered yet: the server is told it is open, and does not pass the window. */
  readonly rolling = computed(
    () => !this.result() && !this.waiting() && !this.lost() && !this.watch.gone(),
  );

  /** The master is in a typed field of a step with something still to send. */
  beingTyped(): boolean {
    return this.field !== null && !this.closable();
  }

  constructor(
    readonly window: ReactionWindow,
    picked: MasterReleasePicked,
    unread: ReleaseUnread | null,
    private readonly host: MasterReleaseHost,
  ) {
    this.chosen = signal(picked);
    this.unread = signal(unread);
    this.first = host.state.shown()!;
    this.encounterId = this.first.id;
    this.rays = readiedRays(window.id, this.roll);
    this.images = new ReadiedImages({
      ...this.readsOf(),
      injector: host.injector,
      options: (options) => this.chosen.update((c) => ({ ...c, options })),
      error: (text) => this.error.set(text),
    });
    const { readied } = picked;
    runInInjectionContext(host.injector, () => {
      this.watching = [effect(() => this.follow()), effect(() => this.focusClose())];
    });
    this.watch = runInInjectionContext(
      host.injector,
      () =>
        new ReleaseWatch(
          () => this.combat(),
          (id) => host.state.passedAlone(id),
          {
            windowId: window.id,
            readiedId: readied.id,
            reactorId: window.reactorId,
            spellName: readied.actionNamePt,
            move: false,
            masterOf: window.reactorLabel,
          },
        ),
    );
    this.left = new MasterReleaseGone(
      window,
      host,
      this.encounterId,
      this.chosen,
      () => this.watch,
    );
    runInInjectionContext(host.injector, () => {
      this.watching = [
        ...this.watching,
        effect(() => {
          if (this.watch.gone()) {
            untracked(() => this.left.see(this.combat(), this.sent));
          }
        }),
      ];
    });
    this.askExtraDice();
  }

  private watching: readonly EffectRef[] = [];
  private owes = false;

  get picked(): MasterReleasePicked {
    return this.chosen();
  }

  private askExtraDice(): void {
    const roll = this.roll();
    if (roll?.kind === 'attack' && !roll.cast) {
      const reactor = this.combat().combatants.find((c) => c.id === this.window.reactorId);
      this.extra.asked.set(dieFields(rollDiceOf(reactor?.effects, EffectRollKind.ATTACK)));
    }
  }

  /** The result follows the combat (a hit waiting for a reaction, a damage rolled elsewhere), and so does a roll that waits. */
  private follow(): void {
    const encounter = this.host.state.shown();
    const result = this.result();
    const waiting = this.waiting();
    untracked(() => {
      if (result) {
        void result.follow();
      } else if (waiting && encounter && encounter !== this.heldSince) {
        this.reconcile(encounter, waiting);
      }
    });
  }

  /** Once the damage is in, the focus goes to "Fechar". */
  private focusClose(): void {
    const owes = !!this.result()?.asksDamage();
    if (this.owes && !owes) {
      untracked(() => this.focusWanted.set('close'));
    }
    this.owes = owes;
  }

  private reconcile(encounter: Encounter, waiting: ReleaseWaiting): void {
    const next = waitingNow(encounter, this.window, this.chosen().readied);
    if (next === 'gone') {
      void this.recover();
    } else if (next === 'back') {
      this.giveBack();
    } else if (next === 'others') {
      // The question was answered and the roll still waits for others.
      if (waiting.kind === 'held') {
        this.waiting.set({ kind: 'reactions', text: othersText(this.window.reactorLabel) });
      }
    } else if (next.held !== waiting.text) {
      this.waiting.set({ kind: 'held', text: next.held });
    }
  }

  /** A retry answered late: the reply's own combat may already say that nothing waits for others. */
  private overInReply(waiting: ReleaseWaiting): boolean {
    if (waiting.kind === 'reactions') {
      this.reconcile(this.heldSince!, waiting);
    }
    // 'back' dropped the wait; 'gone' is reading what it left.
    return this.reading || !this.waiting();
  }

  /** The server took the roll and then dropped it (the target fell meanwhile): the window takes an answer again, and so does the step. */
  private giveBack(): void {
    this.waiting.set(null);
    // Nothing of this step stands: a window that goes now was not answered from here.
    this.sent = false;
    this.error.set(
      `A jogada de ${this.window.reactorLabel} não aconteceu. Dá para enviar de novo.`,
    );
    this.focusWanted.set('first');
  }

  /** The roll is out and this screen has no answer of it: the damage it left, or the sentence that it was answered. */
  private async recover(): Promise<void> {
    if (this.reading) {
      return;
    }
    this.reading = true;
    try {
      const { actionKey } = this.chosen().readied;
      const made = this.owed ? await damagesLeft(this.readsOf(), actionKey, this.owed) : [];
      if (made.length === 0) {
        this.lost.set(true);
      } else {
        const one = this.roll()?.kind === 'rays' || made.length > 1 ? undefined : made[0];
        this.show({
          attackRoll: undefined,
          pendingDamage: one,
          cast: undefined,
          castResume: one ? [] : made,
        });
      }
      this.waiting.set(null);
      this.focusWanted.set('result');
    } catch {
      // The step keeps waiting; the next change of the combat reads again.
    } finally {
      this.reading = false;
    }
  }

  private readsOf(): ReleaseOf {
    const { api, campaignId } = this.host;
    return { api, campaignId, encounterId: this.encounterId, reactorId: this.window.reactorId };
  }

  /** "Tentar de novo": what did not load is read again. `false` when the row has to take over: there is a pick to make, or
   * nothing to type. */
  async retry(): Promise<boolean> {
    if (this.busy()) {
      return true;
    }
    this.busy.set(true);
    try {
      const { campaignId, catalog } = this.host;
      const read = await readAgain({
        of: this.readsOf(),
        chosen: this.chosen,
        unread: this.unread,
        combat: this.combat(),
        details: (key) => catalog.details(campaignId, key),
      });
      if (read !== 'read') {
        return read === 'failed';
      }
      if (!this.roll()) {
        return false;
      }
      this.unread.set(null);
      this.askExtraDice();
      this.focusWanted.set('first');
      return true;
    } catch {
      return true;
    } finally {
      this.busy.set(false);
    }
  }

  /** The combat as the screen has it now; the one the step opened in once there is none. */
  combat(): Encounter {
    return this.host.state.shown() ?? this.first;
  }

  /** The combat of the step is over, or gave way to another. */
  ended(): boolean {
    const e = this.host.state.shown();
    return !e || e.id !== this.encounterId || e.status === EncounterStatus.ENDED;
  }

  /** The step is done with: its clock and its watch stop. */
  close(): void {
    this.result()?.state.reread.clear();
    this.watch.destroy();
    this.watching.forEach((e) => e.destroy());
  }

  /** "Rolar no app", or the d20, its pair or the pool's sum as typed. */
  async answer(how: 'app' | readonly number[], stepElement: HTMLElement): Promise<void> {
    const roll = this.roll();
    const base = this.base();
    if (!base || this.busy()) {
      return;
    }
    // What did not load has no fields to type in: the app rolls, on the master's tap.
    if (!roll || this.unread()) {
      if (how === 'app') {
        await this.send(base, roll, stepElement);
      }
      return;
    }
    const typed = this.images.take(how, roll, this.extra);
    if (typed) {
      await this.send(releaseAnswerOf(base, roll, typed), roll, stepElement);
    }
  }

  /** The d20 of each ray, in the order of the rays. */
  async answerRays(die: RayDie, stepElement: HTMLElement): Promise<void> {
    const roll = this.roll();
    const base = this.base();
    if (roll?.kind === 'rays' && base && !this.busy()) {
      await this.send({ ...base, die }, roll, stepElement);
    }
  }

  private base(): ReactionAnswer | null {
    const { plan, pick, target, distances } = this.chosen();
    return aimedUse(plan, pick, target, distances);
  }

  private async send(
    answer: ReactionAnswer,
    roll: ReleaseRoll | null,
    stepElement: HTMLElement,
  ): Promise<void> {
    this.busy.set(true);
    this.error.set('');
    const { host, window } = this;
    const { actionKey } = this.chosen().readied;
    const known = this.chosen().options?.pendingDamages.map((p) => p.id);
    this.owed = known ?? (await damageIdsNow(this.readsOf(), actionKey));
    try {
      const res = await answerWarned(
        host.warning,
        host.api.attacks,
        () => this.combat(),
        'Reação',
        {
          campaignId: host.campaignId,
          encounterId: this.encounterId,
          window,
          answer,
          key: this.key.keyFor({ window: window.id, answer }),
        },
      );
      if (res === RULE_CANCELLED) {
        return;
      }
      this.key.renew();
      this.sent = true;
      host.state.apply(res.encounter);
      this.heldSince = host.state.shown();
      if (res.held || res.result?.used === false) {
        const waiting: ReleaseWaiting = res.held
          ? { kind: 'held', text: heldWaitText(res.held) }
          : { kind: 'reactions', text: othersText(this.window.reactorLabel) };
        // With the options never loaded and no read before the use: what is owed now is older than the roll that waits.
        this.owed ??= await damageIdsNow(this.readsOf(), actionKey);
        this.waiting.set(waiting);
        // Over already: nothing to announce, and the focus goes where `reconcile` sends it.
        if (this.overInReply(waiting)) {
          return;
        }
        host.waits(waiting.text);
      } else {
        host.answered(answer, res.result?.result);
        if (!res.attackRoll && !res.cast) {
          host.nothing();
          return;
        }
        this.show(res);
      }
      this.focusWanted.set('result');
    } catch (err) {
      // The new field comes before the ones typed: what the step keeps of them is in new places.
      const values = () => Array.from(stepElement.querySelectorAll('input'), (f) => f.value);
      const kept = () => this.drafts.set('roll', values());
      if (!(await this.images.refused(err, stepElement, kept))) {
        this.refused(err, roll, stepElement);
      }
    } finally {
      this.busy.set(false);
    }
  }

  private refused(err: unknown, roll: ReleaseRoll | null, stepElement: HTMLElement): void {
    const count = roll?.kind === 'attack' ? singleDiceRefusal(err) : null;
    if (count) {
      this.asked.set(count);
      this.error.set(askDice(count, stepElement, this.host.injector));
    } else if (!this.rays.refused(err)) {
      this.error.set(
        this.extra.fromRefusal(err) ||
          readiedRefusalText(err, this.picked.readied, 'responder a reação', this.picked.plan),
      );
    }
  }

  private show(rolled: ReleaseRolled): void {
    const { host, window, picked } = this;
    const { campaignId, state, api, animator } = host;
    const encounter = this.combat();
    const of = { window, picked, encounter, rolled, campaignId, state, api, animator };
    const result = masterResult(of);
    runInInjectionContext(host.injector, () => watchGroupSum(result.state, api));
    this.result.set(result);
  }
}
