import {
  ChangeDetectionStrategy,
  Component,
  ElementRef,
  computed,
  effect,
  inject,
  untracked,
  viewChild,
} from '@angular/core';
import { SideMark } from '../../../../shared/side-mark/side-mark';
import { MatButtonModule } from '@angular/material/button';
import { MatIconModule } from '@angular/material/icon';

import { DiceMode, DicePreference } from '../../../../../gen/meurpg/campaigns/v1/campaigns_pb';
import { effectivePreference } from '../../../../core/campaigns/dice-labels';
import { awaitsReaction, steps } from '../../../../core/combat/attack-flow';
import { CombatClient } from '../../../../core/combat/combat-client';
import { type AttackDie, type PairDie } from '../../../../core/combat/combat-client-types';
import {
  attackMarksOf,
  attackName,
  takesWholeAction,
} from '../../../../core/combat/combat-options';
import { combatantInitial, isPlayer } from '../../../../core/combat/combat-view';
import { isCreature } from '../../../../core/combat/creature-names';
import { isTheatre } from '../../../../core/combat/theatre';
import { initialPicks } from '../../../../core/combat/damage-parts';
import { HeldRollController } from '../../../../core/held-rolls/held-roll-controller';
import { heldOfferOf } from '../../../../core/held-rolls/held-roll-offer';
import { HeldVanishWatch } from '../../../../core/held-rolls/held-vanish';
import { ResourceClient } from '../../../../core/resources/resources-client';
import { FavorSpendBox } from '../../../../shared/favor-spend/favor-spend';
import { ChosenRow } from '../../../../shared/chosen-row/chosen-row';
import { CombatantToken } from '../../../../shared/combatant-token/combatant-token';
import { HeldRollPrompt } from '../../../../shared/held-roll-prompt/held-roll-prompt';
import { RollDieOffer } from '../../../../shared/roll-die-offer/roll-die-offer';
import { MasterWarning } from '../../../../shared/rule-warning/master-warning';
import { OutsideRuleNote, RowReason } from '../../../../shared/rule-warning/outside-rule-note';
import { RollPicker } from '../../../../shared/roll-picker/roll-picker';
import { injectSheet } from '../../../../shared/sheet/sheet-host';
import { ExtraDice } from '../../effects/extra-dice/extra-dice';
import { DistanceRowView } from '../distance-row/distance-row';
import { AttackDamageStep } from './attack-damage-step';
import { attackGivesWay } from './attack-give-way';
import { DuplicatesLabel } from '../duplicates/duplicates-label';
import { DuplicateDie } from '../duplicates/duplicate-die';
import { DuplicatesState } from '../duplicates/duplicates-state';
import { followServer } from './attack-follow';
import { UNDONE_PIECES } from '../undone-notice/undone-notice';
import { headingSubtitle, headingTitle } from './attack-heading';
import { holdSecondTap } from './hold-second-tap';
import { MultiRoll, type RollField } from '../../../../shared/multi-roll/multi-roll';
import { SourceRows } from '../roll-mode/source-rows';
import { RollModePicker } from '../roll-mode/roll-mode-picker';
import { AttackDamage } from './attack-damage';
import { AttackDistanceChoice } from './attack-distance';
import { attackFavor } from './attack-favor';
import { AttackMode } from './attack-mode';
import { BonusChip } from '../../../../shared/bonus-chip/bonus-chip';
import { WeaponTags } from '../../../../shared/weapon-tags/weapon-tags';
import { SpellLines } from './spell-lines';
import { ATTACK_RESULT } from './attack-result';
import { AttackFigure } from '../attack-figure/attack-figure';
import { SheetFigure } from './attack-figure-state';
import * as follow from './attack-reading';
import { AttackRolls } from './attack-rolls';
import type { AttackSheetData } from './attack-sheet-types';
import {
  D20_PAIR_FIELDS,
  rangeTextOf,
  heldWait,
  outcomeOf,
  signedBonus,
  besideLine,
} from './attack-sheet-view';
import { AttackState } from './attack-state';
import { AttackSteps } from './attack-steps';
import { askedDice } from './offer-dice';
import { ModeRequests } from './mode-requests';
import { PowerTrade, dieLegend } from './power-trade';
import { PowerTradeOffer } from './power-trade-offer';
import { type TypedExtra, extrasSum, typedExtrasOf, typedFormulaOf } from './typed-extras';
import { waitingLinesOf } from './waiting-effects';
import { SqueezedMark } from '../squeezed-mark/squeezed-mark';
import { FightSheets } from '../../../../shared/sheet/fight-sheets';

export type { AttackSheetData } from './attack-sheet-types';

/**
 * "Atacar com Raio de Fogo" (MR-012, MR-014, E6-07, E6-08): the player's
 * attack in three steps, Alvo, Rolar and Dano, in a bottom sheet on a phone
 * and a dialog from a tablet up. It calls `RollAttack` and `RollDamage`
 * itself and hands each answer's combat to the page's `CombatState`. A
 * player never sees an armor class: the result says only "Acertou",
 * "Crítico" or "Errou". The two keys (one for the d20, one for the damage)
 * are made once, so a tap repeated after a lost answer never rolls twice.
 * The damage of a hit that closed before its roll comes back as `resume`.
 * Focus: the title opens first; after the result it goes to "Voltar à sua vez".
 */
@Component({
  changeDetection: ChangeDetectionStrategy.OnPush,
  selector: 'app-attack-sheet',
  imports: [
    AttackFigure,
    SideMark,
    SqueezedMark,
    OutsideRuleNote,
    RowReason,
    ATTACK_RESULT,
    SpellLines,
    WeaponTags,
    BonusChip,
    AttackSteps,
    ChosenRow,
    CombatantToken,
    DistanceRowView,
    AttackDamageStep,
    DuplicatesLabel,
    DuplicateDie,
    ExtraDice,
    FavorSpendBox,
    MatButtonModule,
    MatIconModule,
    MultiRoll,
    RollDieOffer,
    RollModePicker,
    HeldRollPrompt,
    PowerTradeOffer,
    follow.OptionsReading,
    RollPicker,
    SourceRows,
    ...UNDONE_PIECES,
  ],
  templateUrl: './attack-sheet.html',
  styleUrl: './attack-sheet.scss',
})
export class AttackSheet {
  private readonly api = inject(CombatClient);
  private readonly animator = inject(FightSheets).rollDice();
  private readonly resources = inject(ResourceClient);
  private readonly sheet = injectSheet<AttackSheetData, boolean>();
  protected readonly data = this.sheet.data;
  protected readonly inSheet = this.sheet.inSheet;
  protected readonly attack = this.data.attack;
  protected readonly s = new AttackState(this.data);
  protected readonly figure = new SheetFigure(this.s, () => this.far.row()?.value);
  protected readonly name = attackName(this.attack);

  /** The question of a held roll, Lucky's about a 1 and then the Bardic Inspiration die's (`HeldRollController`). */
  protected readonly question = new HeldRollController({
    send: (holdId, answer, key) =>
      this.resources.answerHeldRoll(this.data.campaignId, holdId, answer, key),
    settle: (res, done) => this.rolls.answered(res, done),
    busy: this.s.busy,
    error: this.s.error,
  });
  /** Tells the roller that the master answered the question for them: the question goes and this line takes its place. */
  protected readonly vanish = new HeldVanishWatch();
  /** The mode the player asks the master for (`ModeRequests`): the pick, why, and the request as the combat shows it. */
  protected readonly modes: ModeRequests = new ModeRequests({
    api: this.api,
    campaignId: this.data.campaignId,
    encounterId: this.data.encounterId,
    attackerId: this.data.attackerId,
    attackKey: this.attack.key,
    state: this.data.state,
    targetId: () => this.s.targetId(),
    far: () => this.far.row(),
    chosen: () => this.mode.chosen(),
    busy: this.s.busy,
    error: this.s.error,
  });
  protected readonly fav = attackFavor(
    this.s,
    () => this.mode,
    () => this.modes,
  );
  protected readonly mode: AttackMode = new AttackMode(
    this.s,
    this.modes,
    this.fav,
    () => this.far.row()?.value,
  );
  /** Without a map: the chips and the line of the chosen target. */
  protected readonly far: AttackDistanceChoice = new AttackDistanceChoice(this.figure, () =>
    this.modes.drop(),
  );
  /** The d20 fields drawn: one or the pair. */
  protected readonly faces = askedDice(this.s, () => this.mode.faceCount());
  protected readonly outcome = computed(() => outcomeOf(this.s.roll(), this.s.asking()));
  protected readonly waitingLines = computed(() =>
    waitingLinesOf(this.s.secondWaits(), this.data, this.outcome()?.hit),
  );
  protected readonly dmg = new AttackDamage(
    this.s,
    this.name,
    this.data.diceMode !== DiceMode.PHYSICAL,
    computed(() => this.outcome()?.crit),
    computed(() => this.targetLabel()),
  );
  /** "Troca do talento": the power attack trades the weapon lists, off at the start of every attack. */
  protected readonly trade = new PowerTrade(this.attack, this.data.powerAttacks ?? []);
  /** The target's duplicates (Reflexos): the notice, and the d20 typed before the attack's. */
  protected readonly dups = new DuplicatesState({
    target: () => this.s.targetId(),
    row: () => this.s.far().targets.find((t) => t.combatantId === this.s.targetId()),
    typing: () => this.s.typing() || !this.canApp,
    pair: () => this.mode.faceCount() === 2,
    alsoWaits: () => this.extrasPending(),
  });
  protected readonly rolls: AttackRolls = new AttackRolls(this.s, this.dmg, this.question, {
    api: this.api,
    trade: this.trade,
    animator: this.animator,
    warning: inject(MasterWarning),
    attack: this.attack,
    name: this.name,
    modeChoice: () => this.mode.choice(),
    distance: () => this.far.row(),
    figure: () => this.figure.sent(),
    fav: this.fav,
    duplicates: this.dups,
  });
  protected readonly extraFields = this.rolls.extraFields;
  /** What the player types with physical dice besides the d20: the effects' d4, then the table die ticked. */
  protected readonly typedFields = this.rolls.typedFields;
  protected readonly extraFaces = this.rolls.extraFaces;
  /** The weapon-attack table dice (Golpe Certeiro) the offer lists; none for a spell attack or an NPC. */
  protected readonly maneuverDice = computed(() =>
    this.rolls.maneuverDice().flatMap((o) => (o.die ? [o.die] : [])),
  );
  protected readonly maneuverUses = this.rolls.maneuverUses;
  protected readonly maneuverKey = computed(() => this.rolls.maneuver()?.key ?? '');
  /** With a trade of the talent beside it the die has no heading of its own (586-05 #4): the group is read from its checks. */
  protected readonly maneuverLegend = computed(() =>
    dieLegend(this.maneuverDice().length, this.trade.options().length > 0),
  );
  /** The extra dice typed beside the d20 (the effects' d4, then the table die), each with its sign. */
  private typedExtras(): readonly TypedExtra[] | null {
    return typedExtrasOf(this.typedFields(), this.extraFaces());
  }
  /** With extra dice typed and all their faces there, the total adds them: "12 + 6 + 5 = 23". */
  protected readonly typedFormula = (d20: number): { text: string; total: number } | null => {
    const extras = this.typedExtras();
    return extras ? typedFormulaOf(d20, this.trade.bonus(), extras) : null;
  };
  /** Any extra die is asked beside the d20: the total and the confirm button read it. */
  protected readonly hasExtras = computed(() => this.typedFields().length > 0);
  /** An extra die is asked and its face is not typed yet: the total and "Confirmar" wait for it. */
  protected readonly extrasPending = computed(
    () => this.hasExtras() && this.typedExtras() === null,
  );
  /** The attack bonus with the typed extra dice, for the total of the two d20. */
  protected readonly pairModifier = computed(
    () => this.trade.bonus() + extrasSum(this.typedExtras()),
  );
  private readonly body = viewChild<ElementRef<HTMLElement>>('body');
  private readonly back = viewChild('back', { read: ElementRef<HTMLButtonElement> });

  // The Deflect Missiles throw back is a ranged attack of its own (20 ft, long range 60 ft).
  private readonly thrown = !!this.data.catchWindowId;
  /** A reaction that reaches 5 ft. The familiar's attack is a reaction too, with its own reach and range. */
  private readonly opportunityReach = !!this.data.asReaction && !this.data.givenUpAttack;
  protected get detail(): string {
    return this.figure.detail(this.opportunityReach);
  }
  protected readonly cantrip = takesWholeAction(this.attack);
  protected readonly rangeText = rangeTextOf(this.attack, this.thrown, this.opportunityReach);
  /** An opportunity attack reaches 5 ft, whatever range the weapon has when thrown. */
  protected readonly rows = follow.rowsOf(this.s, this.thrown, this.attack);
  /** The options are being read again: no roll is offered, and the sheet says why. An opportunity attack reads its offer, not them. */
  protected readonly reading = follow.readingOf(this.s);
  protected readonly rollBlocked = computed(() => this.far.blocked() || !!this.reading());
  protected readonly rollDescribedBy = follow.rollLinesOf(this.dups, this.far, this.reading);
  protected readonly d20Fields: readonly RollField[] = D20_PAIR_FIELDS;
  protected readonly stepList = computed(() => steps(this.s.stage()));
  protected readonly target = computed(() => {
    const id = this.s.targetId();
    return this.rows().find((r) => r.id === id) ?? null;
  });
  protected readonly targetLabel = computed(
    () =>
      this.target()?.label ?? this.data.resume?.targetLabel ?? this.s.reopened?.targetLabel ?? '',
  );
  protected readonly doneLabel = this.data.opportunity ? 'Fechar' : 'Voltar à sua vez';
  protected readonly canApp = this.data.diceMode !== DiceMode.PHYSICAL;
  protected readonly canType = this.data.diceMode !== DiceMode.APP;
  protected readonly preferApp =
    effectivePreference(this.data.diceMode, this.data.preference) === DicePreference.APP;
  protected readonly besideText = computed(() =>
    besideLine(this.data, this.s.nowBeside(), this.targetLabel()),
  );
  protected readonly d20Formula = computed(() => {
    const r = this.s.roll()?.d20;
    return r ? this.trade.formula(r, this.targetLabel()) : '';
  });
  /** "Golpe Pesado: −5 no ataque", and for a miss that the +10 does not come in; empty for an attack that made no trade. */
  protected readonly tradeLine = computed(() => {
    const o = this.outcome();
    return this.trade.rollLine(o ? (o.hit ? 'hit' : 'miss') : 'unknown');
  });
  /** The d20 is rolled but a reaction holds the result: "Esperando o mestre. O resultado do seu ataque sai quando ele responder." */
  protected readonly held = computed(() => heldWait(this.s.roll(), this.data.state.encounter()));
  /** The hit is made, but its damage waits for the target's reaction (Escudo). */
  protected readonly waiting = computed(() => awaitsReaction(this.s.pending()));
  /** What the attack spent: the reaction, one of Extra Attack's attacks (the
   * action stays open for the rest) or the action. */
  protected readonly spent = follow.spentNow(this.s, this.name, this.cantrip);
  protected readonly again = computed(() => !!this.data.resume && !!this.dmg.awaited());
  protected readonly title = computed(() => headingTitle(this.heading()));
  protected readonly subtitle = computed(() => headingSubtitle(this.heading()));
  private readonly heading = computed(() => ({
    again: this.again(),
    typing: this.s.typing(),
    name: this.name,
    detail: this.detail,
    target: this.targetLabel(),
    data: this.data,
  }));
  /** The weapon's marks, a chip after the numbers in the header (not on an opportunity attack or a typed roll: their subtitle says who and why). */
  protected readonly marks = computed(() =>
    this.s.typing() || this.data.opportunity || this.data.legendary
      ? null
      : attackMarksOf(this.attack, this.data.bonus ?? 0),
  );
  /** The counting magic bonus, a chip with its words after the marks; the same cases as the marks. */
  protected readonly bonus = computed(() =>
    this.s.typing() || this.data.opportunity || this.data.legendary ? 0 : (this.data.bonus ?? 0),
  );
  protected readonly rollLabel = computed(
    () => `Role 1d20 para ${this.name} (${signedBonus(this.trade.bonus())})`,
  );
  /** A combat without a map: the master judges the reach, and the list says so instead of "Longe demais". */
  protected readonly theatre = computed(() => isTheatre(this.data.state.encounter()));

  constructor() {
    const { s } = this;
    attackGivesWay({
      close: () => this.close(),
      data: this.data,
      s,
      question: this.question,
      vanish: this.vanish,
    });
    this.question.ask(this.data.held?.offer);
    followServer(s, this.api);
    follow.watchTarget(s, this.target, this.reading, () => this.change());
    // The master answers the question for the roller: the sheet drops it (or shows the next one), so it never offers an answer that is no longer open.
    effect(() => {
      const me = this.data.state.encounter()?.combatants.find((c) => c.id === this.data.attackerId);
      if (!me) {
        return;
      }
      const offer = heldOfferOf(me);
      untracked(() => {
        this.vanish.observe(offer);
        if (this.vanish.notice()) {
          this.question.ask(offer);
        }
      });
    });
    // After a result the focus goes to the one next action, as soon as it is drawn.
    effect(() => this.back()?.nativeElement.focus());
    // The extras that come marked are the starting choice of each damage.
    effect(() => {
      const parts = s.offered();
      untracked(() => s.picks.set(initialPicks(parts)));
    });
    // The answer of a request in the air has to be shown: the sheet can't be dismissed meanwhile.
    effect(() => this.sheet.lock(s.busy()));
    // An error opens at the top of the scrolling body, where it is seen.
    effect(() => {
      if (s.error()) {
        this.body()?.nativeElement.scrollTo({ top: 0 });
      }
    });
    // A hit whose damage waits for the target's reaction (Escudo, answered by the master): the sheet follows the server
    // when the combat changes, so the hit turns into the miss, or into the damage to roll, instead of waiting for good.
    effect(() => {
      this.data.state.encounter();
      if (this.waiting()) {
        untracked(() => void this.rolls.followReaction());
      }
    });
    // A roll a reaction window held (Palavras de Interrupção) and a question for the attacker (a d20 of 1 of a halfling,
    // a Bardic Inspiration die it holds): once the window is answered the d20 is kept for the question, and the sheet that
    // waited for the window shows it.
    effect(() => {
      const waiting = s.roll()?.heldForReaction === true;
      const me = this.data.state.encounter()?.combatants.find((c) => c.id === this.data.attackerId);
      if (waiting && s.stage() === 'done') {
        untracked(() => this.rolls.askAfterWindow(me && heldOfferOf(me)));
      }
    });
  }

  protected initial(label: string): string {
    return combatantInitial(label);
  }

  protected npcTarget(id: string): boolean {
    const c = this.data.state.encounter()?.combatants.find((x) => x.id === id);
    return !!c && !isPlayer(c) && !isCreature(c);
  }

  protected creatureTarget(id: string): boolean {
    const c = this.data.state.encounter()?.combatants.find((x) => x.id === id);
    return !!c && isCreature(c);
  }

  /** A mouse or a finger went down on a row of the list (and no key since): its click goes on to the roll. */
  protected readonly press = holdSecondTap(() => this.s.stage());

  /**
   * The click on a row's radio: choose the target and go on to the roll at once, when a mouse or a touch pressed the row. Its
   * `detail` does not say so in every browser (the one re-sent from the label carries the tap's count in some, a script's none),
   * so the pointer press before it does. A key (Space) only selects, and Enter goes on by its own handler. The handler returns
   * nothing: one that returns `false` cancels the click.
   */
  protected clicked(row: { readonly id: string; readonly blocked?: string }): void {
    if (this.press.pointed && !row.blocked) {
      this.pick(row.id);
      this.advance();
    }
    this.press.pointed = false;
  }

  protected pick(id: string): void {
    this.s.targetId.set(id);
    this.s.distance.set(null);
    this.s.error.set('');
    this.modes.drop();
  }

  /** The target is chosen: on to the roll (a click, or Enter). */
  protected advance(): void {
    if (this.s.stage() === 'target' && this.s.targetId() !== null) {
      this.s.stage.set('roll');
    }
  }

  protected change(): void {
    this.s.toTargets();
    this.modes.drop();
  }

  protected busy(): boolean {
    return this.s.busy();
  }

  protected rollAttack(die: AttackDie | PairDie): Promise<void> {
    return this.rolls.rollAttack(die);
  }

  protected useDie(key: string): void {
    this.rolls.useDie(key);
  }

  /** The check of a trade: ticks it, or takes it off; the refusal of the last roll no longer holds. */
  protected pickTrade(key: string): void {
    this.trade.choose(key);
    this.s.clearRefusals();
  }

  protected rollAttackTyped(face: number): Promise<void> {
    return this.rolls.rollAttack({ face });
  }

  /** Two physical d20, in the order they were rolled. */
  protected rollAttackPair(faces: number[]): Promise<void> {
    return this.rolls.rollAttack({ faces });
  }

  protected close(): void {
    if (this.s.busy()) {
      return;
    }
    this.sheet.close(this.s.stage() === 'done');
  }
}
