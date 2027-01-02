import {
  ChangeDetectionStrategy,
  Component,
  DestroyRef,
  ElementRef,
  Injector,
  computed,
  effect,
  inject,
  untracked,
  viewChild,
  viewChildren,
} from '@angular/core';
import { FightSheets } from '../../../../shared/sheet/fight-sheets';
import { MatButtonModule } from '@angular/material/button';
import { MatIconModule } from '@angular/material/icon';

import { DiceMode, DicePreference } from '../../../../../gen/meurpg/campaigns/v1/campaigns_pb';
import { AreaPlacement } from '../../../../../gen/meurpg/play/v1/combat_pb';
import { RollMode } from '../../../../../gen/meurpg/play/v1/combat_rolls_pb';
import type { SpellGrantOption } from '../../../../../gen/meurpg/rules/v1/rules_pb';
import { effectivePreference } from '../../../../core/campaigns/dice-labels';
import type { SlotRow } from '../../../../core/combat/cast-flow';
import { CastDoneParts } from '../../../../shared/cast-wait/cast-done-parts';
import { CastWaitRegion } from '../../../../shared/cast-wait/cast-wait-card';
import { CombatClient } from '../../../../core/combat/combat-client';
import { SpellCatalog } from '../../../../core/combat/spell-catalog';
import { grantLine } from '../../../../core/combat/combat-options';
import { ON_MAP_TEXT } from '../../../../core/combat/readied-wait';
import { ReleaseMark } from '../../../../core/combat/release-mark';
import {
  RELEASE_BACK,
  RELEASE_LEAD,
  masterFoot,
  releaseBand,
} from '../../../../core/combat/release-text';
import { focusSafeWhenGone } from '../release-focus';
import { ReleaseWatch } from '../../../../core/combat/release-watch';
import { castLabel } from '../../../../core/resources/metamagic';
import { ResourceClient } from '../../../../core/resources/resources-client';
import { AreaList } from '../../../../shared/area-picker/area-list';
import { AreaCastNote } from '../../../../shared/area-picker/area-cast-note';
import { AreaNotice } from '../../../../shared/area-picker/area-notice';
import { AreaRefusal } from '../../../../shared/area-picker/area-refusal';
import { AreaMap } from '../../../../shared/area-picker/area-map';
import { AreaStep } from '../../../../shared/area-picker/area-step';
import { WallControls } from '../../../../shared/area-picker/wall-controls';
import { TeleportMap } from '../../../../shared/area-picker/teleport-map';
import { HeldFollow } from '../../../../core/held-rolls/held-follow';
import { heldOfferOf } from '../../../../core/held-rolls/held-roll-offer';
import { HeldRollPrompt } from '../../../../shared/held-roll-prompt/held-roll-prompt';
import { MasterWarning } from '../../../../shared/rule-warning/master-warning';
import { RollPicker } from '../../../../shared/roll-picker/roll-picker';
import { SheetFrame } from '../../../../shared/sheet/sheet-frame/sheet-frame';
import { injectSheet } from '../../../../shared/sheet/sheet-host';
import { SlotPicker } from '../../../../shared/slot-picker/slot-picker';
import { SpellHelp } from '../../../../shared/spell-details/spell-help';
import { ConditionPicker } from '../../casting/condition-picker/condition-picker';
import { AbilityPicker } from '../../effects/ability-picker/ability-picker';
import { ReleaseBandView } from '../release-band/release-band';
import { CheckRow } from '../../../../shared/form-fields/check-row';
import { MultiRoll } from '../../../../shared/multi-roll/multi-roll';
import { HiddenReminder } from '../hidden-reminder/hidden-reminder';
import { RollModePicker } from '../roll-mode/roll-mode-picker';
import { WeaponLine } from '../../casting/weapon-line';
import { WeaponPicker } from '../../casting/weapon-picker';
import { isPlayer } from '../../../../core/combat/combat-view';
import {
  type FavorCircumstances,
  FavorSpend,
  circumstancesOfSources,
} from '../../../../core/play/favor-spend';
import { FavorState } from '../../../../core/play/favor-state';
import { FavorSpendBox } from '../../../../shared/favor-spend/favor-spend';
import { CastArea } from './cast-area';
import { CastCaller } from './cast-caller';
import { CastChoices } from './cast-choices';
import { CastDamage } from './cast-damage';
import { CastDamageRoll } from './cast-damage-roll';
import { describeSpell, spellTextOf } from './cast-describe';
import { CastDuplicates } from './cast-duplicates';
import { followCast } from './cast-follow';
import { UNDONE_PIECES } from '../undone-notice/undone-notice';
import { focusAreaSteps } from './cast-focus';
import { DuplicateDie } from '../duplicates/duplicate-die';
import { D20_FIELDS, CastMode } from './cast-mode';
import { CastQuestions } from './cast-questions';
import { CastRays } from './cast-rays';
import { CastFoot } from './cast-foot';
import { CastRayView } from './cast-ray-view';
import { CastReading } from './cast-reading';
import { RayCountLine } from './ray-count-line';
import { CastResult, CastSlots } from './cast-result';
import type { CastSheetData } from './cast-sheet-types';
import { CastState } from './cast-state';
import { CastWaiting } from './cast-waiting';
import { casterView } from './cast-npc';
import { OverLimitLine } from '../../../../shared/rule-warning/outside-rule-note';
import { CastTargets } from './cast-targets';
import { CastTexts } from './cast-texts';
import { DamageTypePicker } from './damage-type-picker';
import { MetamagicPicker } from './metamagic-picker';
import { SculptPicker } from './sculpt-picker';
import { TableOptionPicker } from './table-option-picker';

export type { CastMapData, CastRelease, CastSheetData } from './cast-sheet-types';

/**
 * "Conjurar Mísseis Mágicos" (MR-014, E6-09): the player's cast in a bottom
 * sheet on a phone and a dialog from a tablet up. The slot (a radio group of
 * circles), the targets (one, several, or Magic Missile's darts), the last-slot
 * warning, and then one filled button, "Conjurar X": the slot and the action
 * are spent when it is pressed, not when the damage is rolled (MR-014). A spell
 * with an attack roll asks for the d20 there instead (RN-18, one for each
 * target). The result lists each target (the roll, the save, the dice) and the
 * damage still to roll comes right under it, in the same two ways of rolling as
 * an attack's. The slot count, the Escudo that lost its slot, the concentration
 * and "Sua ação foi usada" close it. The cast's key follows the request (and
 * each damage has its own), so the same request sent again after a lost answer
 * is the same cast. Focus: the title opens first; after the result it goes to "Voltar à
 * sua vez".
 */
@Component({
  changeDetection: ChangeDetectionStrategy.OnPush,
  selector: 'app-cast-sheet',
  imports: [
    ConditionPicker,
    AreaList,
    AreaCastNote,
    AreaNotice,
    AreaRefusal,
    AreaMap,
    AreaStep,
    CastDoneParts,
    CastWaitRegion,
    WallControls,
    DuplicateDie,
    CastResult,
    CastSlots,
    CastTargets,
    OverLimitLine,
    AbilityPicker,
    CheckRow,
    DamageTypePicker,
    FavorSpendBox,
    HeldRollPrompt,
    MatButtonModule,
    MetamagicPicker,
    MatIconModule,
    CastDamageRoll,
    MultiRoll,
    CastRays,
    RayCountLine,
    RollModePicker,
    HiddenReminder,
    ReleaseBandView,
    RollPicker,
    SculptPicker,
    SheetFrame,
    SlotPicker,
    SpellHelp,
    TableOptionPicker,
    TeleportMap,
    WeaponLine,
    WeaponPicker,
    ...UNDONE_PIECES,
  ],
  templateUrl: './cast-sheet.html',
  styleUrl: './cast-sheet.scss',
})
export class CastSheet {
  private readonly api = inject(CombatClient);
  private readonly destroyRef = inject(DestroyRef);
  /** Read when the player answers about the die: a sheet that never asks does not build the client. */
  private readonly lazyInjector = inject(Injector);
  private readonly animator = inject(FightSheets).rollDice();
  private readonly catalog = inject(SpellCatalog);
  private readonly dialog = inject(FightSheets).dialog;
  private readonly bottomSheet = inject(FightSheets).bottomSheet;
  private readonly sheet = injectSheet<CastSheetData, boolean>();
  protected readonly data = this.sheet.data;
  protected readonly inSheet = this.sheet.inSheet;
  protected readonly canApp = this.data.diceMode !== DiceMode.PHYSICAL;
  /** The damage may be typed unless the master made everybody roll in the app. */
  protected readonly canTypeDamage = this.data.diceMode !== DiceMode.APP;
  protected readonly preferApp =
    effectivePreference(this.data.diceMode, this.data.preference) === DicePreference.APP;
  protected readonly Placement = AreaPlacement;
  protected readonly Mode = RollMode;
  protected readonly grantLine = (g: SpellGrantOption) => grantLine(g, this.data.level);
  protected readonly d20Fields = D20_FIELDS;
  /** A readied spell released on the map (#857): its band, its words and what became of its window. */
  protected readonly release = this.data.release;
  protected readonly releaseBand = this.release
    ? releaseBand(this.release.trigger, this.release.slotLevel, this.data.spellKey)
    : null;
  protected readonly backLabel = RELEASE_BACK;
  protected readonly releaseLead = RELEASE_LEAD;
  /** The quiet line above the buttons: the table waits (the master reads that the player may still answer). */
  protected readonly waitLine = this.data.master
    ? masterFoot(this.release?.reactorLabel ?? '')
    : ON_MAP_TEXT;
  private readonly watch = this.release
    ? new ReleaseWatch(
        () => this.data.state.encounter(),
        (id) => this.data.state.passedAlone(id),
        {
          windowId: this.release.windowId,
          readiedId: this.release.readiedId,
          reactorId: this.data.casterId,
          spellName: this.data.name,
          move: false,
          masterOf: this.data.master ? this.release.reactorLabel : undefined,
        },
        (w) => this.mark?.observe(w),
      )
    : null;
  /** The player marks the window while on the map (the master never does): the server dates the one wait of 120 s from it. */
  private readonly mark =
    this.release && !this.data.master
      ? new ReleaseMark(
          this.api.attacks,
          {
            campaignId: this.data.campaignId,
            encounterId: this.data.encounterId,
            windowId: this.release.windowId,
          },
          (e) => this.data.state.apply(e),
        )
      : null;

  protected readonly s = new CastState(this.data);
  protected readonly caster = casterView(this.data);
  protected readonly ar = new CastArea(this.s, this.api);
  private readonly pickers = viewChildren(RollPicker);
  private readonly clearTyped = () => {
    for (const picker of this.pickers()) {
      picker.clear();
    }
  };
  protected readonly ch = new CastChoices(this.s, this.ar, this.clearTyped, this.canTypeDamage);
  /** The window of a release went away, or the cast waits for somebody's answer. */
  private readonly stopped = (): boolean => !!this.gone() || this.waiting.wait.held();
  protected readonly ft = new CastFoot(this.s, this.ch, this.ar, this.stopped);
  /** The master's Inspiração (RN-43): one spell attack at one target, by a player's character; the master's own cast reads
   * "O mestre agindo por …". */
  protected readonly fav: FavorSpend = new FavorSpend({
    favor: inject(FavorState),
    who: () => {
      const me = this.data.state.encounter()?.combatants.find((c) => c.id === this.data.casterId);
      return me && isPlayer(me) && this.ch.kind() === 'attack' && this.s.chosen().length === 1
        ? { characterId: me.characterId, name: me.label }
        : null;
    },
    byMaster: () => !!this.data.master,
    circumstances: (): FavorCircumstances =>
      circumstancesOfSources(this.md.suggested(), this.md.sources()),
    sent: () => this.s.sent(),
  });
  protected readonly md: CastMode = new CastMode(this.s, this.ch, this.fav);
  protected readonly rv = new CastRayView(this.s, this.ch, this.md, this.canApp);
  /** The targets' duplicates (Reflexos): the notices, and the d20 typed for a single spell attack. */
  protected readonly dups = new CastDuplicates(this.s, this.ch, () => this.md, this.canApp);
  /** Why the attack roll is off, the options being read again among it. */
  protected readonly opts = new CastReading(this.data, this.ch, this.dups, this.s, this.stopped);
  /** The cast of a spell attack held for a question (Lucky's, then the Bardic Inspiration die's): the sheet asks it before
   * the result is told (`CastQuestions`). */
  protected readonly questions = new CastQuestions({
    resources: () => this.lazyInjector.get(ResourceClient),
    campaignId: this.data.campaignId,
    name: this.data.name,
    state: this.data.state,
    animator: this.animator,
    busy: this.s.busy,
    error: this.s.error,
    typing: this.s.typing,
    showCast: (encounter, cast) => this.caller.show(encounter, cast),
  });
  /** The damage of the cast still to roll, with every damage and heal of the cast by ID (`CastDamage`). */
  protected readonly damage = new CastDamage({
    api: this.api,
    campaignId: this.data.campaignId,
    encounterId: this.data.encounterId,
    resume: this.data.resume ?? [],
    state: this.data.state,
    animator: this.animator,
    busy: this.s.busy,
    error: this.s.error,
  });
  protected readonly tx = new CastTexts(this.s, this.ch, this.ar, this.damage);
  protected readonly caller = new CastCaller(
    this.s,
    this.ch,
    this.ar,
    this.questions,
    this.damage,
    {
      api: this.api,
      animator: this.animator,
      md: this.md,
      raysRefused: (err) =>
        this.rv.dice.fromRefusal(err, this.ch.rayCount(), this.md.rayDice() === 'one' ? 1 : 2),
      warning: inject(MasterWarning),
      duplicates: this.dups,
      // Only a release has a window to lose: an ordinary cast shows every refusal's sentence.
      windowClosed: this.release ? () => this.watch?.closedByServer() : undefined,
      reactor: this.data.master ? this.release?.reactorLabel : undefined,
      held: (reply, before) => this.waiting.hold(reply, before),
    },
  );
  /** Tells the caster that the master answered the question for them: the question goes and a line takes its place. */
  protected readonly follow = new HeldFollow(this.questions.held);
  /** A cast that waits for somebody's answer (RN-31). */
  protected readonly waiting: CastWaiting = new CastWaiting(
    this.s,
    this.ch,
    this.ar,
    this.questions,
    {
      follow: this.follow,
      button: () => this.back(),
      gone: () => this.gone(),
      doneLabel: this.caster.doneLabel,
      close: () => this.sheet.close(false),
      finishRelease: () => this.mark?.finish(),
    },
  );
  /** What the player's sheet says in place of the rest once the master undid (`followCast`). */
  protected readonly notice = followCast(this.s, this.damage, this.api);
  protected readonly closable = computed(() => !this.release && !this.notice());
  // What the specs next to this one reach by name.
  protected readonly offer = this.questions.held.offer;
  protected readonly cast = this.s.cast;
  protected readonly typing = this.s.typing;
  protected readonly error = this.s.error;
  protected readonly rows = this.ch.rows;
  /** "Conjurar e gastar 1 ponto" once an option is marked, else "Conjurar X". */
  protected readonly castText = computed(() => castLabel(this.data.name, this.ch.metaCost()));

  private readonly back = viewChild('back', { read: ElementRef<HTMLButtonElement> });
  private readonly frame = viewChild(SheetFrame);
  private readonly listTitle = viewChild<AreaStep>('listTitle');
  private readonly changePlace = viewChild('changePlace', { read: ElementRef<HTMLButtonElement> });
  private readonly backToList = viewChild('backToList', { read: ElementRef<HTMLButtonElement> });

  /** The window went away while the map was open: the map goes, and the one button left is "Voltar à sessão". */
  protected readonly gone = computed(() =>
    // A window a held cast used is not one that went away under the map.
    this.watch && this.watch.gone() && !this.s.done() && !this.s.busy() && !this.waiting.wait.held()
      ? this.watch.view()
      : null,
  );

  constructor() {
    void this.mark?.enter();
    // Esc, the backdrop or a swipe close the sheet without "Voltar": the mark still comes off, unless the window is gone or the cast was made.
    this.destroyRef.onDestroy(() => {
      if (!this.s.done() && !this.watch?.gone() && !this.waiting.wait.held()) {
        void this.mark?.leave();
      }
    });
    effect(() => {
      if (this.s.cast()) {
        this.mark?.finish();
      }
    });
    void this.catalog.details(this.data.campaignId, this.data.spellKey).then((d) => {
      if (d) {
        this.s.details.set(d);
      } else {
        this.s.detailsFailed.set(true);
      }
    });
    // The master answers the question for the caster: the sheet drops it, so it never offers an answer that is no longer open.
    effect(() => {
      const me = this.data.state.encounter()?.combatants.find((c) => c.id === this.data.casterId);
      this.questions.held.offer();
      this.questions.held.refusal(); // a click the server refused as too late: the question may be gone already
      if (me) {
        untracked(() => this.follow.see(heldOfferOf(me)));
      }
    });
    // After a result the focus goes to the one next action, as soon as it is drawn.
    focusSafeWhenGone(this.back);
    // The answer of a request in the air has to be shown: the sheet can't be dismissed meanwhile.
    effect(() => this.sheet.lock(this.s.busy()));
    // A sphere around the caster has nothing to place: its list is asked for at once.
    void this.ar.flow?.start();
    focusAreaSteps(
      { step: () => this.ar.flow?.step(), nobody: this.ar.asks, unmarked: this.s.listAsking },
      { title: this.listTitle, change: this.changePlace, back: this.backToList },
    );
    effect(() => {
      if (this.s.error()) {
        this.frame()?.scrollToTop();
      }
    });
    // A new stage (the result) opens at its top, not where the last one was
    // scrolled; so does the whole result once the last damage is typed (the
    // player scrolled down to the field).
    effect(() => {
      this.s.done();
      this.damage.owed();
      untracked(() => queueMicrotask(() => this.frame()?.scrollToTop()));
    });
  }

  protected readonly headLead = computed(() =>
    this.release && !this.s.done() ? this.releaseLead : this.caster.lead,
  );
  protected readonly headIcon = computed(() => (this.release && !this.s.done() ? 'alarm' : ''));

  /** An area draws its own foot, until the cast is made, held or its window gone. */
  protected readonly areaFoot = computed(() =>
    this.s.done() || this.gone() || this.waiting.on() ? null : this.ar.flow,
  );

  /** While it waits the title is the spell's name alone. */
  protected readonly heading = computed(() =>
    this.waiting.on() || this.notice() ? this.data.name : this.tx.title(),
  );

  /** "Confirmar local" (or the second tap): the list of who is inside. */
  protected confirmArea(): Promise<boolean> {
    return this.ar.flow ? this.ar.flow.confirm() : Promise.resolve(false);
  }

  /** "Mudar o local": back to the map, the point where it was. */
  protected changeArea(): void {
    this.ar.flow?.back();
  }

  protected pickSlot(row: SlotRow): void {
    this.ch.pickSlot(row);
  }

  protected async rollTyped(sum: number): Promise<void> {
    if (await this.damage.rollTyped(sum)) {
      this.s.typing.set(false);
    }
  }

  protected async rollParts(sums: number[]): Promise<void> {
    if (await this.damage.rollParts(sums)) {
      this.s.typing.set(false);
    }
  }

  /** The same description, folded in the result of a cast the app did not apply. */
  protected readonly spellText = spellTextOf(this.catalog, this.data, this.ch);

  /** The "?" in the header: the spell's description over this sheet. */
  protected describe(): void {
    describeSpell(this.dialog, this.bottomSheet, this.catalog, this.data, this.ch);
  }

  protected async close(): Promise<void> {
    if (this.s.busy()) {
      return;
    }
    if (this.release && !this.s.done() && !this.gone() && !this.waiting.wait.held()) {
      // "Voltar": the mark comes off first, so the window shows what is true when it opens again.
      await this.mark?.leave();
    }
    this.sheet.close(this.s.done() && !this.damage.owed());
  }
}
