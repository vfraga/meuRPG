import {
  ChangeDetectionStrategy,
  Component,
  ElementRef,
  computed,
  effect,
  Injector,
  inject,
  signal,
  viewChild,
} from '@angular/core';
import { SideMark } from '../../../../shared/side-mark/side-mark';
import { MatBottomSheet } from '@angular/material/bottom-sheet';
import { MatButtonModule } from '@angular/material/button';
import { MatDialog } from '@angular/material/dialog';
import { MatIconModule } from '@angular/material/icon';
import type { Observable } from 'rxjs';

import { contestHeld, waysOf } from '../contest-held';
import { ResourceClient } from '../../../../core/resources/resources-client';
import { HeldRollPrompt } from '../../../../shared/held-roll-prompt/held-roll-prompt';
import {
  type ContestView,
  type ManeuverGrappleOption,
  ContestKind,
  ContestPurpose,
  ContestSkill,
  ShoveOutcome,
} from '../../../../../gen/meurpg/play/v1/contest_types_pb';
import { ActionKey, answerLost } from '../../../../core/connect/idempotency';
import { showOfCheck } from '../../../../shared/roll-overlay/roll-animator';
import { combatErrorMessage } from '../../../../core/combat/combat-errors';
import { type CheckDie, ContestClient } from '../../../../core/combat/contest-client';
import {
  type Who,
  contestSteps,
  escapeIntro,
  holdLine,
  initiatorVerdict,
  ofNamed,
  sheetTitle,
  signed,
  sizeWord,
  skillLine,
  skillName,
  waitDetail,
  waitTitle,
  whoIs,
} from '../../../../core/combat/contest-view';
import {
  ESCAPE_AT,
  ESCAPE_STEPS,
  GRAPPLE_AT,
  GRAPPLE_STEPS,
  type Stage,
  checkOf,
  shoveTextOf,
  warningSubjectOf,
  startInputOf,
  limitTextOf,
  maneuverWarned,
  maneuverWhy,
  stageOf,
  subtitleOf,
  titleOf,
  whyOf,
} from './contest-sheet-view';
import { ContestFollow } from './contest-sheet-follow';
import { CheckRollForm } from '../check-roll-form/check-roll-form';
import { ContestRoll } from '../contest-roll/contest-roll';
import { AttackSteps } from '../attack-sheet/attack-steps';
import { SheetFrame } from '../../../../shared/sheet/sheet-frame/sheet-frame';
import { injectSheet, openSheet } from '../../../../shared/sheet/sheet-host';
import { givesWayWhenSettled, holdsQuestionWhile } from '../settled-sheet';
import { upFirst } from '../../../../core/format/text';
import { FavorSpend, circumstancesOfNotes, favorWho } from '../../../../core/play/favor-spend';
import { FavorState } from '../../../../core/play/favor-state';
import { RULE_CANCELLED } from '../../../../core/combat/rule-warning';
import { MasterWarning } from '../../../../shared/rule-warning/master-warning';
import { OutsideRuleNote, RowReason } from '../../../../shared/rule-warning/outside-rule-note';
import type { ContestSheetData } from './contest-sheet-view';
import { FightSheets } from '../../../../shared/sheet/fight-sheets';

export type { ContestSheetData };

/** What the sheet answers when it closes: the contest it started or follows, so the page can bring it back with the result. */
export interface ContestSheetResult {
  readonly contestId: string;
}

export function openContestSheet(
  dialog: MatDialog,
  bottomSheet: MatBottomSheet,
  data: ContestSheetData,
): Observable<ContestSheetResult | undefined> {
  return openSheet<ContestSheet, ContestSheetData, ContestSheetResult>(
    dialog,
    bottomSheet,
    ContestSheet,
    { data, ariaLabel: sheetTitle(data.purpose), labelledBy: 'contest-t' },
  );
}

/**
 * "Agarrar", "Empurrar" and "Escapar" (W7-X, boards W7-Xa 2 and 3, W7-Xb 5 and 7): the one that starts a contest. A grapple or a
 * shove is chosen from the attack list and replaces one attack: the target (a creature at reach, no more than one size above
 * the player's; "Tenho uma mão livre" is a reminder the server trusts), then the Strength (Athletics) roll, then the wait. An escape
 * spends the action: the player picks Athletics or Acrobacia and rolls against the one that holds them. The defender answers on
 * their own sheet; this one reads the contest the page keeps (`GetContestState`), so it shows "Esperando o mestre" or
 * "Esperando Brisa" (the combat's own wait, from `reaction_wait`) and then the result, or the choice of a won shove. "Fechar a
 * folha" only hides it: the page brings it back with the result. A player reads only their own total and who won (RN-20).
 */
@Component({
  changeDetection: ChangeDetectionStrategy.OnPush,
  selector: 'app-contest-sheet',
  imports: [
    SideMark,
    OutsideRuleNote,
    RowReason,
    AttackSteps,
    CheckRollForm,
    ContestRoll,
    HeldRollPrompt,
    MatButtonModule,
    MatIconModule,
    SheetFrame,
  ],
  templateUrl: './contest-sheet.html',
  styleUrl: './contest-sheet.scss',
})
export class ContestSheet {
  private readonly api = inject(ContestClient);
  private readonly animator = inject(FightSheets).rollDice();
  private readonly sheet = injectSheet<ContestSheetData, ContestSheetResult>();
  protected readonly data = this.sheet.data;
  protected readonly inSheet = this.sheet.inSheet;
  protected readonly escape = this.data.purpose === ContestPurpose.ESCAPE;
  protected readonly Outcome = ShoveOutcome;
  protected readonly skillLabel = skillLine;
  protected readonly signedText = signed;

  protected readonly busy = signal(false);
  protected readonly error = signal('');
  /** The reminder of the board: the server trusts it, so it has to be marked before the roll. */
  protected readonly free = signal(false);
  /** SRD 5.1: only a grapple needs a free hand; a shove is an Athletics contest with no such requirement. */
  protected readonly needsHand = this.data.purpose !== ContestPurpose.SHOVE;
  protected readonly targetId = signal<string | null>(null);
  /** The skill of an escape (Atletismo or Acrobacia). */
  protected readonly skill = signal<ContestSkill>(ContestSkill.ATHLETICS);
  /** The roll form is open (the player chose the target and tapped "Rolar a disputa"). */
  private readonly rolling = signal(this.escape);
  private readonly started = signal(this.data.contestId ?? '');
  /** What a won shove will do. */
  protected readonly outcome = signal<ShoveOutcome | null>(null);

  private readonly warning = inject(MasterWarning);
  private readonly injector = inject(Injector);
  /** The question of the initiator's roll when the d20 was kept for one: Lucky's 1, then the Bardic Inspiration die. */
  protected readonly held = contestHeld({
    // Built when a question is answered: the sheet needs the client for no other call.
    resources: () => this.injector.get(ResourceClient),
    campaignId: this.data.campaignId,
    busy: this.busy,
    error: this.error,
    side: 'contest',
    settled: (encounter, contest) => {
      this.data.state.apply(encounter);
      this.opened(contest, this.escape ? this.skill() : ContestSkill.ATHLETICS);
      this.startKeys.renew();
    },
    asked: (encounter) => this.data.state.apply(encounter),
  });
  /** The maneuver picked ("" is a plain grapple, which replaces an attack). */
  protected readonly maneuverKey = signal('');
  protected readonly follow = new ContestFollow(this.data, {
    busy: this.busy,
    started: this.started,
    held: () => this.held.offer(),
    targetId: this.targetId,
    maneuverKey: this.maneuverKey,
    skill: this.skill,
    rolling: this.rolling,
    error: this.error,
  });
  protected readonly ways = waysOf(this.data);

  private readonly startKeys = new ActionKey();
  private readonly shoveKeys = new ActionKey();
  private readonly frame = viewChild(SheetFrame);
  private readonly done = viewChild('done', { read: ElementRef<HTMLButtonElement> });

  protected readonly encounter = computed(() => this.data.state.encounter());
  protected readonly initiator = computed(() =>
    this.encounter()?.combatants.find((c) => c.id === this.data.initiatorId),
  );
  /** The contest this sheet follows, as the page last read it. */
  protected readonly contest = computed(() => {
    const id = this.started();
    return id ? this.data.contests.contest(id) : undefined;
  });
  protected readonly stage = computed<Stage>(() => {
    const c = this.contest();
    if (c) {
      return stageOf(c);
    }
    return this.rolling() ? 'roll' : 'target';
  });
  /** What the body shows: the stage, or an escape with nobody holding the character any more (no roll). */
  protected readonly view = computed(() =>
    this.stage() === 'roll' && this.follow.unheld() ? 'unheld' : this.stage(),
  );
  protected readonly stepNames = this.escape ? ESCAPE_STEPS : GRAPPLE_STEPS;
  protected readonly stepList = computed(() =>
    contestSteps(this.stepNames, (this.escape ? ESCAPE_AT : GRAPPLE_AT)[this.stage()]),
  );

  // ---- the target ----

  protected readonly rows = this.follow.rows;
  protected readonly target = computed(
    () => this.rows().find((r) => r.id === this.targetId()) ?? null,
  );
  protected readonly ownSize = computed(() => sizeWord(this.initiator()?.size ?? 0));
  protected readonly limitText = computed(() => limitTextOf(this.ownSize()));
  protected readonly canRoll = computed(
    () => (!this.needsHand || this.free()) && this.target() !== null && !this.follow.reading(),
  );
  /** Why "Rolar a disputa" is off, in words: the missing reminder first. */
  protected readonly why = computed(() =>
    whyOf(this.needsHand, this.free(), this.target() !== null),
  );
  /** The lines that say why "Rolar a disputa" is off. */
  protected readonly describedBy = computed(
    () => [this.why() ? 'contest-why' : '', this.follow.offBy()].filter(Boolean).join(' ') || null,
  );

  // ---- the table maneuver that starts a grapple ----

  protected readonly maneuvers = computed(() =>
    this.data.purpose === ContestPurpose.GRAPPLE ? (this.follow.attack()?.maneuvers ?? []) : [],
  );
  /** The face of the maneuver's die, typed when the d20 is rolled with physical dice. */
  protected readonly maneuverFace = signal(0);
  protected readonly maneuver = computed(() =>
    this.maneuvers().find((o) => o.key === this.maneuverKey()),
  );

  protected readonly maneuverWhy = maneuverWhy;

  protected readonly maneuverWarned = (o: ManeuverGrappleOption) =>
    maneuverWarned(o, this.data.master);

  protected pickManeuver(key: string): void {
    this.maneuverKey.set(key);
    this.error.set('');
  }

  protected typeManeuverFace(value: string): void {
    this.maneuverFace.set(Number.parseInt(value, 10) || 0);
  }

  // ---- the roll ----

  protected readonly options = this.follow.options;
  /** What the chosen check rolls: the Strength (Athletics) option of the attack, or the escape's skill. */
  protected readonly check = computed(() =>
    checkOf(
      this.escape
        ? (this.options().find((x) => x.skill === this.skill()) ?? this.options()[0])
        : this.follow.attack()?.rollOption,
    ),
  );
  protected readonly checkLine = computed(() =>
    skillLine(this.escape ? this.skill() : ContestSkill.ATHLETICS),
  );
  protected readonly modifierText = computed(() => signed(this.check().modifier));
  /** The master's Inspiração (RN-43) for the initiator's d20 of a grapple, a shove or an escape. */
  protected readonly fav = new FavorSpend({
    favor: inject(FavorState),
    who: () => favorWho(this.initiator()),
    circumstances: () => circumstancesOfNotes(this.check().mode, this.check().notes),
    sent: () => this.follow.sent(),
  });
  protected readonly rollSkill = computed(() => {
    const roll = this.contest()?.initiatorRoll;
    return roll ? skillName(roll.skill) : '';
  });

  // ---- what the sheet says ----

  /** The one grappled or shoved, or (for an escape) the one that holds. */
  protected readonly other = computed<Who>(() => {
    const enc = this.encounter();
    const c = this.contest();
    const id = c?.defenderId ?? (this.escape ? this.follow.holderId() : this.targetId());
    return whoIs(enc?.combatants.find((x) => x.id === id));
  });
  protected readonly title = computed(() =>
    titleOf(this.escape, this.data.purpose, this.stage(), this.other()),
  );
  protected readonly subtitle = computed(() => subtitleOf(this.escape, this.stage()));
  protected readonly intro = computed(() => {
    if (this.view() === 'unheld') {
      return 'Ninguém está segurando você agora.';
    }
    const c = this.contest();
    return escapeIntro(this.other(), c?.kind === ContestKind.ESCAPE_DC);
  });
  protected readonly waitTitle = computed(() => waitTitle(this.encounter(), this.contest()));
  protected readonly waitDetail = computed(() => waitDetail(this.encounter(), this.contest()));
  /** The footnote of the board: only said when the master is the one the contest waits for. */
  protected readonly waitingForMaster = computed(() => this.waitTitle() === 'Esperando o mestre');
  protected readonly verdict = computed(() => {
    const c = this.contest();
    return c ? initiatorVerdict(c, this.other(), this.initiator()?.label ?? '') : null;
  });
  protected readonly holds = computed(
    () =>
      !this.escape && this.data.purpose === ContestPurpose.GRAPPLE && this.verdict()?.won === true,
  );
  protected readonly hold = computed(() => holdLine(this.other().label));

  // ---- the shove's choice ----

  /** What the won shove's choice says: the lead, the two cards' sentences and whether the push is out. */
  protected readonly shove = computed(() => shoveTextOf(this.contest(), this.other()));
  protected readonly upFirst = upFirst;
  protected readonly ofNamed = ofNamed;

  constructor() {
    // A request in the air: Esc and the backdrop do not close the sheet under it.
    effect(() => this.sheet.lock(this.busy()));
    // Choosing and rolling are the player's own action: the sheet takes the screen only with a call on its way or a roll
    // held for a question. Once started it holds the screen, asking the winner's choice; the wait and the result ask
    // nothing, and give way.
    const own = () => this.stage() === 'target' || this.stage() === 'roll';
    const asks = () => this.busy() || !!this.held.offer() || this.stage() === 'choice';
    holdsQuestionWhile(this.data.state, () => !own() || asks());
    givesWayWhenSettled({ close: () => this.close() }, this.data.state, () => !own() && !asks());
    // A won shove starts on the choice it can make: "Derrubar", or the push when it is free.
    effect(() => {
      if (this.stage() === 'choice' && this.outcome() === null) {
        this.outcome.set(ShoveOutcome.PRONE);
      }
    });
    // An error opens at the top of the scrolling body, where it is seen.
    effect(() => {
      if (this.error()) {
        this.frame()?.scrollToTop();
      }
    });
    // After the result, or when the roll goes with the escape, the focus goes to the one action.
    effect(() => this.view() && this.done()?.nativeElement.focus());
  }

  protected setFree(value: boolean): void {
    this.free.set(value);
    this.error.set('');
  }

  protected pick(id: string): void {
    this.targetId.set(id);
    this.error.set('');
  }

  protected pickSkill(skill: ContestSkill): void {
    this.skill.set(skill);
  }

  protected advance(): void {
    if (this.canRoll()) {
      this.rolling.set(true);
    }
  }

  protected async roll(die: CheckDie): Promise<void> {
    if (this.busy()) {
      return;
    }
    const target = this.escape ? '' : (this.targetId() ?? '');
    if (!this.escape && target === '') {
      return;
    }
    this.busy.set(true);
    this.error.set('');
    try {
      const skill = this.escape ? this.skill() : ContestSkill.ATHLETICS;
      const input = startInputOf(
        this.data,
        target,
        skill,
        die,
        this.maneuverKey(),
        this.maneuverFace(),
        this.fav.spend(),
      );
      const res = await this.warning.send(
        () => warningSubjectOf(this.encounter(), this.data.initiatorId, this.data.purpose, target),
        this.startKeys.keyFor(input),
        (confirmedRules, key) => this.api.start({ ...input, confirmedRules }, key),
      );
      this.follow.lost.set(false);
      if (res === RULE_CANCELLED) {
        return;
      }
      this.fav.spent();
      this.data.state.apply(res.encounter);
      if (!res.contest) {
        // The d20 is kept for a question (a halfling's 1, a Bardic Inspiration die): the player decides before the contest opens.
        this.held.ask(res.held);
        return;
      }
      this.opened(res.contest, skill);
      this.startKeys.renew();
    } catch (err) {
      this.follow.lost.set(answerLost(err));
      this.error.set(this.fav.refused(err) ?? combatErrorMessage(err, 'rolar a disputa'));
    } finally {
      this.busy.set(false);
    }
  }

  /** The contest is open: the initiator's own d20, as the sheet shows it; who wins is told when the other side has answered. */
  private opened(contest: ContestView, skill: ContestSkill): void {
    this.data.contests.applyContest(contest);
    const show = showOfCheck(
      `${sheetTitle(this.data.purpose)}: teste de ${skillName(skill)}`,
      contest.initiatorRoll,
      { withTotal: true },
    );
    if (show) {
      this.animator.play(show);
    }
    this.started.set(contest.id);
  }

  protected setOutcome(outcome: ShoveOutcome): void {
    this.outcome.set(outcome);
    this.error.set('');
  }

  /** "Confirmar": the shove's outcome, chosen by whoever won. */
  protected async confirm(): Promise<void> {
    const c = this.contest();
    const outcome = this.outcome();
    if (!c || outcome === null || this.busy()) {
      return;
    }
    this.busy.set(true);
    this.error.set('');
    try {
      const res = await this.api.resolveShove(
        this.data.campaignId,
        this.data.encounterId,
        c.id,
        outcome,
        this.shoveKeys.keyFor({ contest: c.id, outcome }),
      );
      this.data.state.apply(res.encounter);
      this.data.contests.applyContest(res.contest);
    } catch (err) {
      this.error.set(combatErrorMessage(err, 'escolher o que fazer'));
    } finally {
      this.busy.set(false);
    }
  }

  protected close(): void {
    if (this.busy()) {
      return;
    }
    const id = this.started();
    this.sheet.close(id ? { contestId: id } : undefined);
  }
}
