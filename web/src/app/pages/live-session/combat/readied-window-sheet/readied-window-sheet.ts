import {
  afterNextRender,
  ChangeDetectionStrategy,
  Component,
  computed,
  effect,
  ElementRef,
  inject,
  Injector,
  linkedSignal,
  signal,
  untracked,
  viewChild,
} from '@angular/core';
import { MatButtonModule } from '@angular/material/button';
import { MatIconModule } from '@angular/material/icon';

import { DiceMode, DicePreference } from '../../../../../gen/meurpg/campaigns/v1/campaigns_pb';
import type { GetTurnOptionsResponse } from '../../../../../gen/meurpg/play/v1/combat_pb';
import { ReadiedKind } from '../../../../../gen/meurpg/play/v1/combat_pb';
import { EffectRollKind } from '../../../../../gen/meurpg/play/v1/lasting_effects_pb';
import { effectivePreference } from '../../../../core/campaigns/dice-labels';
import { CombatClient } from '../../../../core/combat/combat-client';
import {
  releaseAnswerOf,
  releaseChosenIn,
  releaseRollAsks,
  releaseRollOf,
  singleDiceRefusal,
} from '../../../../core/combat/release-roll';
import { releaseTarget } from '../../../../core/combat/release-question';
import { SpellCatalog } from '../../../../core/combat/spell-catalog';
import { dieFields, rollDiceOf } from '../../../../core/effects/effects';
import { ExtraDiceState } from '../../../../core/effects/extra-dice-state';
import { readiedRefusalText } from '../../../../core/combat/readied-refusal';
import type { AimNeed } from '../../../../core/combat/readied-aim';
import type { RayDie, ReactionAnswer } from '../../../../core/combat/combat-client-types';
import {
  NO_PICK,
  type ReleasePick,
  type ReleasePlan,
  releaseComplete,
  releaseMapNotice,
} from '../../../../core/combat/readied-release';
import { readiedPrompt, useLabelAt } from '../../../../core/combat/reaction-readied';
import { ActionKey } from '../../../../core/connect/idempotency';
import { SheetFrame } from '../../../../shared/sheet/sheet-frame/sheet-frame';
import { injectSheet } from '../../../../shared/sheet/sheet-host';
import { ReadiedAimList } from '../readied-aim/readied-aim';
import type { ReadiedWindowSheetData } from './readied-window-data';
import { readiedRays } from './readied-rays';
import { ReadiedReach } from './readied-reach';
import { ReadiedReleaseView } from './readied-release-view';
import { ReadiedRollStep } from './readied-roll-step';
import { ReadiedMove } from './readied-move';
import { ReadiedAfter } from './readied-after';
import { askDice } from './readied-ask-dice';
import { ReadiedImages } from './readied-images';
import { ReadiedDetails } from './readied-details';
import { ReadiedHeldView } from './readied-held-view';
import { ReadiedWindowWait } from './readied-window-wait';
import { ReadiedGiveBack } from './readied-give-back';
import { RULE_CANCELLED } from '../../../../core/combat/rule-warning';
import { MasterWarning } from '../../../../shared/rule-warning/master-warning';
import { answerWarned } from '../answer-warned';

export type { ReadiedWindowSheetData };

/**
 * The `alertdialog` of a readied action's window (#582, boards 582-06 to 582-08), opened by itself for its readier and answered with
 * `AnswerReaction`. "Deixar passar" comes first and has the focus. An attack picks its target from the server's list; a held spell
 * picks with the cast screens' own list (#857); a spell that needs the map and a move go there (`toMap`). The server passes
 * the window after 30 s, or after the one wait of 120 s once the player is choosing, so the footer counts the seconds.
 */
@Component({
  selector: 'app-readied-window-sheet',
  changeDetection: ChangeDetectionStrategy.OnPush,
  imports: [
    ReadiedHeldView,
    MatButtonModule,
    MatIconModule,
    ReadiedAimList,
    ReadiedReleaseView,
    ReadiedRollStep,
    SheetFrame,
  ],
  templateUrl: './readied-window-sheet.html',
  styleUrls: [
    '../resource-pick/resource-sheet.scss',
    '../feature-window-sheet/feature-window-sheet.scss',
    './readied-window-sheet.scss',
  ],
})
export class ReadiedWindowSheet {
  private readonly api = inject(CombatClient);
  private readonly warning = inject(MasterWarning);
  private readonly injector = inject(Injector);
  private readonly host = inject<ElementRef<HTMLElement>>(ElementRef);
  protected readonly sheet = injectSheet<ReadiedWindowSheetData, void>();
  protected readonly data = this.sheet.data;
  protected readonly inSheet = this.sheet.inSheet;

  protected readonly view = readiedPrompt(
    this.data.readied,
    this.data.round,
    this.data.reactorLabel,
  );
  /** An attack or a spell of the window is aimed at a creature of the list. */
  protected readonly aims =
    this.data.readied?.kind === ReadiedKind.ATTACK || this.data.readied?.kind === ReadiedKind.SPELL;
  protected readonly need = signal<AimNeed>('loading');
  protected readonly target = signal<string | null>(null);
  /** A held spell's pick (the darts dealt, the creatures ticked) and what the options say it asks. */
  protected readonly release = signal<ReleasePick>(NO_PICK);
  protected readonly plan = signal<ReleasePlan | null>(null);
  protected readonly reach = new ReadiedReach(this.plan, this.release, this.target, this.data);
  /** The readier's own turn options as the list of creatures read them: the roll step reads the attack bonus and the mode the server suggests from them. */
  protected readonly options = signal<GetTurnOptionsResponse | null>(null);
  /** The held spell's details, read when its release may roll (a pool, a spell attack). */
  private readonly spell = new ReadiedDetails(inject(SpellCatalog), this.data.campaignId);
  protected readonly aimList = viewChild(ReadiedAimList);
  /** At a table that may type its dice, nothing rolls in the app for want of a read: the use waits for "Tentar de novo". */
  protected readonly loadFailed = computed(
    () => this.canType && (this.need() === 'failed' || this.spell.failed()),
  );
  protected readonly spellUnread = computed(() => this.canType && this.spell.failed());

  // ---- the roll step (#938) ----
  protected readonly canApp = this.data.diceMode !== DiceMode.PHYSICAL;
  protected readonly canType = this.data.diceMode !== DiceMode.APP;
  protected readonly preferApp =
    effectivePreference(this.data.diceMode, this.data.preference) === DicePreference.APP;
  /**
   * Step 1 is the window as it was; step 2 is where the dice are typed; `held` waits for other reactions; `question` asks the
   * held roll's own question (Lucky, the Inspiration die); the result is what the release rolled.
   */
  protected readonly stage = signal<'ask' | 'roll' | 'held' | 'question' | 'result'>('ask');
  /** The number of d20 the server said, for this aim only: another creature, or another mode on it, asks anew. */
  private readonly asked = linkedSignal<string, 1 | 2 | null>({
    source: () => this.aimKey(),
    computation: () => null,
  });
  /** What the step asks for the held action; `null` for an action that rolls nothing here. */
  protected readonly roll = computed(() =>
    releaseRollOf({
      readied: this.data.readied,
      options: this.options(),
      plan: this.plan(),
      pick: this.release(),
      target: this.target(),
      details: this.spell.details(),
      distances: this.reach.distances(),
      faces: this.asked(),
    }),
  );
  /** The use of the held action has a second step: the table types its dice and the action rolls. */
  protected readonly asksRoll = computed(
    () => releaseRollAsks(this.data.diceMode) && !!this.roll(),
  );
  /** The dice an effect adds to the attack roll, typed beside the d20. */
  protected readonly extra = new ExtraDiceState();
  protected readonly images = new ReadiedImages({
    ...this.data,
    api: this.api,
    reactorId: this.data.window.reactorId,
    injector: this.injector,
    options: (now) => this.options.set(now),
    error: (text) => this.error.set(text),
  });
  /** The d20 the rays take when the server says it is not the number asked. */
  protected readonly rays = readiedRays(this.data.window.id, this.roll);

  protected readonly chosen = computed(() => {
    const roll = this.roll();
    return roll
      ? releaseChosenIn({
          roll,
          readied: this.data.readied,
          combatants: this.data.state.encounter()?.combatants ?? [],
          options: this.options(),
          target: this.target(),
          pick: this.release(),
        })
      : null;
  });

  /** "Atacar o Zumbi 1" once a creature is chosen; "Atacar" before it. */
  protected readonly useLabel = computed(() =>
    useLabelAt(
      this.view.useLabel,
      this.data.readied,
      this.data.state.encounter()?.combatants.find((c) => c.id === this.target())?.label,
    ),
  );
  protected readonly ready = computed(() => {
    if (this.loadFailed()) {
      return false;
    }
    switch (this.need()) {
      case 'required':
        return this.target() !== null;
      case 'optional': {
        const plan = this.plan();
        return (!plan || releaseComplete(plan, this.release())) && !this.spell.pending();
      }
      case 'failed':
        return (this.data.readied?.targetCombatantId ?? '') !== '';
      default:
        return !this.aims;
    }
  });

  protected readonly busy = signal(false);
  protected readonly lockWhileBusy = effect(() =>
    this.sheet.lock(this.busy() || this.after.busy() || this.after.asking()),
  );
  protected readonly error = signal('');
  private readonly key = new ActionKey();

  protected readonly isMove = this.data.readied?.kind === ReadiedKind.MOVE;
  /** The release opens the map: a spell the options place on it, or a move. */
  protected readonly mapRelease = computed(
    () => !!this.data.toMap && (this.isMove || this.plan()?.onMap === true),
  );
  protected readonly mapNotice = computed(() =>
    this.mapRelease() && this.data.readied
      ? releaseMapNotice(this.plan(), this.data.readied.kind)
      : null,
  );
  protected readonly move = new ReadiedMove(this.data);
  /** The window's mark, its one wait and what became of it. */
  protected readonly wait = new ReadiedWindowWait(this.api.attacks, this.data, {
    rollStep: computed(() => this.stage() === 'roll'),
    mapRelease: this.mapRelease,
  });
  /** The window is no longer in the combat: the time ran out, or the master answered for the player. */
  protected readonly gone = computed(
    () =>
      (this.stage() === 'ask' || this.stage() === 'roll') &&
      !this.after.useHeld() &&
      !this.busy() &&
      this.wait.gone(),
  );
  /** What becomes of the use once it was sent: a question, a wait for other reactions, or the result. */
  protected readonly after: ReadiedAfter = new ReadiedAfter({
    data: this.data,
    api: this.api,
    wait: this.wait,
    stage: this.stage,
    sheet: this.sheet,
    host: this.host.nativeElement,
    busy: this.busy,
    canApp: this.canApp,
    rays: () => this.roll()?.kind === 'rays',
    target: () => releaseTarget(this.target(), this.release().chosen),
    giveBack: () => this.givenBack.take(),
    gone: () => this.gone(),
  });
  /** A roll the server dropped after holding it gives its step back. */
  protected readonly givenBack: ReadiedGiveBack = new ReadiedGiveBack({
    host: this.host.nativeElement,
    stage: this.stage,
    roll: this.roll,
    loading: computed(() => this.need() === 'loading'),
    error: this.error,
    wait: this.wait,
    focusAsk: () => this.focusInitial(),
  });
  /** No foot is drawn when it would hold nothing: no rule or room is left under the body. */
  protected readonly footed = computed(
    () => this.gone() || this.stage() === 'ask' || this.after.footed(),
  );
  /** The window going away takes the focus to "Fechar", so it does not fall to the page behind. */
  protected readonly focusClose = effect(() => {
    if (this.gone()) {
      untracked(() => afterNextRender(() => this.focusInitial(true), { injector: this.injector }));
    }
  });

  constructor() {
    if (this.isMove && this.data.toMap) {
      void this.move.read(this.api.moves);
    }
    // A held spell that may roll a pool of dice: its details say how many (Sono, Leque Cromático).
    effect(() => {
      const plan = this.plan();
      const readied = this.data.readied;
      if (!plan || plan.onMap || readied?.kind !== ReadiedKind.SPELL) {
        return;
      }
      untracked(() => void this.spell.read(readied.actionKey));
    });
    // The safe answer has the focus; the browser draws a ring only when the last input was a key.
    afterNextRender(() => this.focusInitial(), { injector: this.injector });
  }

  /** The creatures aimed at and the mode the server suggests on them. */
  private aimKey(): string {
    const options = this.options();
    const id = this.target() ?? '';
    const modes = [...(options?.attackTargets ?? []), ...(options?.spellTargets ?? [])]
      .flatMap((t) => t.targets)
      .filter((t) => t.combatantId === id)
      .map((t) => t.rollMode);
    const far = [...this.reach.distances()].map(([of, row]) => `${of}:${row.value}`);
    return `${id}|${this.release().chosen.join()}|${modes.join()}|${far.join()}`;
  }

  /** "Tentar de novo": the list of creatures or the spell's details, whichever did not load. */
  protected retry(): void {
    if (this.need() === 'failed' || this.aimList()?.unread()) {
      this.aimList()?.retry();
    } else {
      void this.spell.retry(this.data.readied?.actionKey ?? '');
    }
  }

  /** "Soltar no mapa" and "Mover agora": the sheet closes and the map opens for the release. */
  protected goToMap(): void {
    const toMap = this.data.toMap;
    if (!toMap || this.busy() || !this.ready() || this.move.off()) {
      return;
    }
    this.sheet.close();
    toMap(this.plan());
  }

  /** The focus goes to the first answer, with no ring unless `ring` asks for it ("Fechar" of a gone window). */
  private focusInitial(ring = false): void {
    (
      this.host.nativeElement.querySelector('[data-initial-focus]') as HTMLButtonElement | null
    )?.focus(ring ? ({ focusVisible: true } as FocusOptions) : undefined);
  }

  /** "Atacar o Zumbi 1" or "Deixar passar": the answer to the window. A held attack or pool spell at a table that types its dice has a second step first. */
  protected async answer(use: boolean): Promise<void> {
    if (this.busy() || (use && (!this.ready() || this.reach.unreached()))) {
      return;
    }
    if (use && this.asksRoll()) {
      this.enterRoll();
      return;
    }
    const answer: ReactionAnswer | null = !use ? { use } : this.aims ? this.reach.use() : { use };
    if (answer) {
      await this.send(answer, use);
    }
  }

  /** Step 2: the window is marked as the dice being typed, and nothing is sent until its last button. */
  private enterRoll(): void {
    this.error.set('');
    const roll = this.roll();
    if (roll?.kind === 'attack' && !roll.cast) {
      this.extra.asked.set(
        dieFields(
          rollDiceOf(
            this.data.state.encounter()?.combatants.find((c) => c.id === this.data.window.reactorId)
              ?.effects,
            EffectRollKind.ATTACK,
          ),
        ),
      );
    }
    this.stage.set('roll');
    this.wait.enterRoll();
    this.givenBack.focusStep();
  }

  /** "Voltar": step 1 again with what was picked there; nothing was sent, and the mark comes off. */
  protected back(): void {
    if (this.busy()) {
      return;
    }
    this.error.set('');
    this.givenBack.left();
    this.stage.set('ask');
    this.wait.leaveRoll();
    afterNextRender(
      () =>
        (this.host.nativeElement.querySelector('[data-use]') as HTMLButtonElement | null)?.focus(),
      { injector: this.injector },
    );
  }

  /** The last button of step 2: the use with the dice the player rolled in the app or typed. */
  protected async answerRoll(how: 'app' | readonly number[]): Promise<void> {
    const roll = this.roll();
    const base = this.aims ? this.reach.use() : { use: true };
    if (!roll || !base || this.busy()) {
      return;
    }
    const typed = this.images.take(how, roll, this.extra);
    if (typed) {
      await this.send(releaseAnswerOf(base, roll, typed), true);
    }
  }

  /** The d20 of each ray, typed: the pairs or faces go in the order of the rays. */
  protected async answerRays(die: RayDie): Promise<void> {
    const roll = this.roll();
    const base = this.reach.use();
    if (roll?.kind === 'rays' && base && !this.busy()) {
      await this.send({ ...base, die }, true);
    }
  }

  private async send(answer: ReactionAnswer, use: boolean): Promise<void> {
    this.givenBack.sending();
    this.busy.set(true);
    this.error.set('');
    // Read before the answer: the combat that comes back no longer has what it is read from.
    const rolls = use && !!this.roll();
    const owed = (this.options()?.pendingDamages ?? []).map((p) => p.id);
    const key = this.key.keyFor({ window: this.data.window.id, answer });
    const answering = () =>
      answerWarned(
        this.warning,
        this.api.attacks,
        () => this.data.state.encounter(),
        'Ação preparada',
        {
          campaignId: this.data.campaignId,
          encounterId: this.data.encounterId,
          window: this.data.window,
          answer,
          key,
          beyondFt: (id) => this.reach.distances().get(id)?.beyondFt,
        },
      );
    try {
      const res = await (use ? this.after.sending(key, answering) : answering());
      if (res === RULE_CANCELLED) {
        this.busy.set(false);
        return;
      }
      this.key.renew();
      this.data.state.apply(res.encounter);
      this.busy.set(false);
      this.after.answered(res, { use, rolls, owed });
    } catch (err) {
      if (!(await this.images.refused(err, this.host.nativeElement))) {
        this.refused(err);
      }
      this.busy.set(false);
    }
  }

  /** A refusal: the number of d20 changes the fields, the rows say theirs, anything else is a sentence at the top. */
  private refused(err: unknown): void {
    const count = this.roll()?.kind === 'attack' ? singleDiceRefusal(err) : null;
    if (count) {
      this.asked.set(count);
      this.error.set(askDice(count, this.host.nativeElement, this.injector));
    } else if (!this.rays.refused(err)) {
      this.error.set(
        this.extra.fromRefusal(err) ||
          readiedRefusalText(err, this.data.readied, 'responder à reação', this.plan()),
      );
    }
  }
}
