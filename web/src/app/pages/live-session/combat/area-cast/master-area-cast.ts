import {
  ChangeDetectionStrategy,
  Component,
  ElementRef,
  Injector,
  afterNextRender,
  computed,
  effect,
  inject,
  signal,
  untracked,
  viewChild,
} from '@angular/core';
import { MatButtonModule } from '@angular/material/button';
import { MatIconModule } from '@angular/material/icon';

import { HiddenAreaHitRule } from '../../../../../gen/meurpg/campaigns/v1/campaigns_pb';
import { AreaPlacement } from '../../../../../gen/meurpg/play/v1/combat_pb';
import { TableRulesClient } from '../../../../core/campaigns/table-rules';
import { AreaFlow, ownSquareOf } from '../../../../core/combat/area-flow';
import {
  INSIDE_WORDS,
  nearWords,
  areaRows,
  confirmLabel,
  countText,
  masterAllyWarning,
  nobodyText,
  revealHint,
  shapeText,
  stepOneTitle,
} from '../../../../core/combat/area-text';
import {
  type SlotRow,
  castSubtitle,
  damageDice,
  saveAbility,
  spellKind,
} from '../../../../core/combat/cast-flow';
import { CastHeld } from '../../../../core/combat/cast-wait';
import { CombatClient } from '../../../../core/combat/combat-client';
import { type AreaChoice, type PoolDie } from '../../../../core/combat/combat-client-types';
import { circleLabel } from '../../../../core/combat/combat-grid';
import { SpellCatalog } from '../../../../core/combat/spell-catalog';
import { ActionKey } from '../../../../core/connect/idempotency';
import { type WallChoice, WALL_NEXT, laysWall } from '../../../../core/combat/spell-wall';
import { CastWaitRegion } from '../../../../shared/cast-wait/cast-wait-card';
import { AreaList } from '../../../../shared/area-picker/area-list';
import { AreaCastNote } from '../../../../shared/area-picker/area-cast-note';
import { AreaNotice } from '../../../../shared/area-picker/area-notice';
import { AreaRefusal } from '../../../../shared/area-picker/area-refusal';
import { AreaMap } from '../../../../shared/area-picker/area-map';
import { AreaStep } from '../../../../shared/area-picker/area-step';
import { WallControls } from '../../../../shared/area-picker/wall-controls';
import { HiddenSwitch } from '../../../../shared/hidden-switch/hidden-switch';
import { SlotPicker } from '../../../../shared/slot-picker/slot-picker';
import { injectSheet } from '../../../../shared/sheet/sheet-host';
import { SheetFrame } from '../../../../shared/sheet/sheet-frame/sheet-frame';
import {
  RELEASE_BACK,
  RELEASE_DONE,
  masterFoot,
  releaseBand,
  releaseRefusal,
  RELEASE_LEAD,
  releaseSubtitle,
  releaseTitle,
} from '../../../../core/combat/release-text';
import { ReleaseWatch, windowClosedRefusal } from '../../../../core/combat/release-watch';
import { focusSafeWhenGone } from '../release-focus';
import type { MasterAreaCastData } from './master-area-cast-data';
import { MasterCastWaiting } from './master-cast-waiting';
import { areaCombatants } from './master-area-combatants';
import { SpellUnread } from './spell-unread';
import { MasterCastSlot } from './master-cast-slot';
import { masterPoolStep } from './master-pool-step';
import { masterSpellRead } from './master-spell-read';
import { ReadiedRollStep } from '../readied-window-sheet/readied-roll-step';
import { ReleaseBandView } from '../release-band/release-band';
import { combatSubject, RULE_CANCELLED } from '../../../../core/combat/rule-warning';
import { MasterWarning } from '../../../../shared/rule-warning/master-warning';

/**
 * "Zuk conjura Bola de Fogo" (PM-02d state 11): the master casts an NPC's area spell with the same picker as the player,
 * in a dialog (the map on the left, who is inside on the right from a laptop up; one column on a phone). The master sees
 * everyone, the hidden ones marked "Escondido", and is held to neither the range (the dimming is a hint) nor the near side
 * of a wall. When the area holds at least one hidden creature, "Revelar as escondidas atingidas" (`role="switch"`) says
 * whether they appear to the players: it starts on the table's rule (on for "Revelar" and "Perguntar a cada vez", off for
 * "Manter escondidas") and goes with the cast as `reveal_hidden`.
 */
@Component({
  selector: 'app-master-area-cast',
  imports: [
    AreaCastNote,
    AreaList,
    AreaNotice,
    AreaRefusal,
    AreaMap,
    AreaStep,
    CastWaitRegion,
    HiddenSwitch,
    MatButtonModule,
    MatIconModule,
    ReadiedRollStep,
    ReleaseBandView,
    SheetFrame,
    SlotPicker,
    SpellUnread,
    WallControls,
  ],
  changeDetection: ChangeDetectionStrategy.OnPush,
  templateUrl: './master-area-cast.html',
  styleUrl: './master-area-cast.scss',
})
export class MasterAreaCast {
  private readonly api = inject(CombatClient);
  private readonly masterWarning = inject(MasterWarning);
  private readonly rules = inject(TableRulesClient);
  private readonly catalog = inject(SpellCatalog);
  private readonly injector = inject(Injector);
  private readonly sheet = injectSheet<MasterAreaCastData, boolean>();
  protected readonly data = this.sheet.data;
  protected readonly inSheet = this.sheet.inSheet;
  /** The slot of the cast, which the master may change, and the area at its level. */
  protected readonly slots = new MasterCastSlot(this.data);
  private readonly slot = this.slots.chosen;

  /** A readied spell released for the player (#857): its words, its band and the footer that says the player may still answer. */
  protected readonly release = this.data.release;
  protected readonly title = this.release
    ? releaseTitle(this.data.name, true, this.release.reactorLabel)
    : `${this.data.caster.label} conjura ${this.data.name}`;
  protected readonly band = this.release
    ? releaseBand(this.release.trigger, this.release.slotLevel)
    : null;
  protected readonly foot = this.release ? masterFoot(this.release.reactorLabel) : '';
  protected readonly backLabel = RELEASE_BACK;
  protected readonly lead = this.release ? RELEASE_LEAD : '';
  protected readonly doneLabel = RELEASE_DONE;
  private readonly watch = this.release
    ? new ReleaseWatch(
        () => this.data.state.encounter(),
        (id) => this.data.state.passedAlone(id),
        {
          windowId: this.release.windowId,
          readiedId: this.release.readiedId,
          reactorId: this.data.caster.id,
          spellName: this.data.name,
          move: false,
          masterOf: this.release.reactorLabel,
        },
      )
    : null;
  protected readonly waiting: MasterCastWaiting = new MasterCastWaiting(this.data, {
    watch: this.watch,
    busy: () => this.busy(),
    doneLabel: this.doneLabel,
    close: () => this.sheet.close(true),
    button: () => this.doneButton(),
  });

  protected readonly placement = this.data.targets.placement;
  protected readonly Placement = AreaPlacement;
  protected readonly flow = new AreaFlow(
    this.placement,
    (area, wall) => this.preview(area, wall),
    laysWall(this.data.spellKey),
    ownSquareOf(this.data.targets, this.data.caster),
    (id) => this.combatants().find((c) => c.id === id)?.label,
  );
  /** How far from the area a creature is near it (Flaming Sphere): its own words, and nothing hit by the cast. */
  protected readonly nearFt = this.data.targets.nearFt;
  private readonly near = nearWords(this.nearFt);
  protected readonly words = this.near ?? {
    ...INSIDE_WORDS,
    stepTwo: 'Quem está na área (você vê todos)',
    heading: 'Na área',
  };
  /** The spell lays a wall (Muralha de Fogo): "Onde fica", with its shape, length and burning side. */
  protected readonly lays = !!this.flow.wall();
  protected readonly stepOne = this.lays
    ? 'Onde fica'
    : stepOneTitle(this.placement, this.data.targets.keepsArea);
  protected readonly confirmText = this.lays ? WALL_NEXT : confirmLabel(this.placement);

  /** `PreviewSpellArea` for the placed area; a wall (Muralha de Fogo) goes as the last argument. */
  private preview(area: AreaChoice | null, wall: WallChoice | null) {
    const { data } = this;
    const args = [
      data.campaignId,
      data.encounterId,
      data.caster.id,
      data.spellKey,
      this.slot(),
    ] as const;
    return wall
      ? this.api.casts.previewSpellArea(...args, area, data.grantedBy ?? '', wall)
      : this.api.casts.previewSpellArea(...args, area, data.grantedBy ?? '');
  }

  protected readonly spell = masterSpellRead({
    release: !!this.release,
    read: () => this.catalog.details(this.data.campaignId, this.data.spellKey),
    injector: this.injector,
    next: () =>
      this.firstWay()?.nativeElement.querySelector('button') ?? this.sendButton()?.nativeElement,
  });
  protected readonly details = this.spell.details;
  protected readonly poolStep = masterPoolStep({
    release: this.release,
    spellKey: this.data.spellKey,
    name: this.data.name,
    details: this.details,
    listed: computed(() => this.flow.step() === 'list' && !this.nobody()),
  });
  /** The dice of the wall's burning side at the NPC's slot ("5d8"). */
  protected readonly dice = computed(() =>
    damageDice(this.details(), this.slot()?.level ?? this.data.level),
  );
  /** The table's rule on hidden creatures an area hits, read when the dialog opens (it may change mid-session). */
  protected readonly rule = signal<HiddenAreaHitRule | null>(null);
  /** The master's own choice on the switch; `null` until he touches it. */
  private readonly chosen = signal<boolean | null>(null);
  protected readonly busy = signal(false);
  protected readonly error = signal('');
  /** Nothing is cast before the answer for the slot and the point in use, and the spell's page, are on the screen. */
  protected readonly sendOff = computed(
    () => this.busy() || this.spell.waits() || !this.flow.preview(),
  );
  private readonly key = new ActionKey();
  private readonly listTitle = viewChild<AreaStep>('listTitle');
  private readonly frame = viewChild(SheetFrame);
  private readonly firstWay = viewChild('dice', { read: ElementRef<HTMLElement> });
  private readonly sendButton = viewChild('send', { read: ElementRef<HTMLButtonElement> });
  private readonly doneButton = viewChild('doneButton', { read: ElementRef<HTMLButtonElement> });
  /** The window going away takes the focus to "Voltar à sessão", so it does not fall to the page behind. */
  protected readonly focusDone = focusSafeWhenGone(this.doneButton);

  private readonly marks = areaCombatants(this.data.state, this.data.caster.id);
  protected readonly combatants = this.marks.combatants;
  protected readonly seen = this.marks.seen;
  protected readonly npcs = this.marks.npcs;
  protected readonly creatures = this.marks.creatures;
  protected readonly subtitle = computed(() => {
    if (this.release) {
      return releaseSubtitle(this.release.reactorLabel, true);
    }
    const parts = [
      'NPC',
      castSubtitle(
        this.data.economy,
        spellKind(this.data.spellKey, this.details()),
        this.details(),
        this.slot()?.level ?? this.data.level,
        0,
        '',
        '',
        shapeText(this.slots.area(), !!this.near),
      ),
    ];
    const slot = this.slot();
    if (slot) {
      parts.push(`espaço de ${circleLabel(slot.level)}`);
    }
    return parts.join(' · ');
  });
  /** The cast lays a zone and hits nobody: a neutral note, and no warning or cover. */
  protected readonly hitsNobody = this.data.targets.castHitsNobody;
  protected readonly rows = computed(() => {
    const p = this.flow.preview();
    return p
      ? areaRows(
          p.targets,
          p.coverCounts,
          saveAbility(this.details()),
          this.placement,
          this.hitsNobody,
          this.nearFt,
        )
      : [];
  });
  protected readonly count = computed(() => countText(this.flow.preview()?.targets ?? []));
  protected readonly warning = computed(() => {
    const p = this.flow.preview();
    return p && !this.hitsNobody ? masterAllyWarning(p.targets, this.data.caster.label) : null;
  });
  /** The hidden creatures the cast hits: none for a sphere, whose cast hits nobody and only lists who is near. */
  protected readonly hidden = computed(() =>
    this.near
      ? []
      : (this.flow
          .preview()
          ?.targets.filter((t) => t.hidden)
          .map((t) => t.label) ?? []),
  );
  /** The switch's value: the master's choice, else the table's rule (on unless it keeps them hidden). */
  protected readonly reveal = computed(
    () => this.chosen() ?? this.rule() !== HiddenAreaHitRule.KEEP_HIDDEN,
  );
  protected readonly switchHint = computed(() =>
    revealHint(this.hidden(), this.rule(), this.reveal()),
  );
  protected readonly nobody = computed(() =>
    !this.near && this.flow.nobody() && !this.flow.nobodyAccepted()
      ? nobodyText(true, this.slot()?.level ?? 0, false, !!this.release)
      : null,
  );
  constructor() {
    void this.spell.read();
    void this.rules.get(this.data.campaignId).then(
      (vm) => this.rule.set(vm.saved.hiddenAreaHits),
      () => this.rule.set(HiddenAreaHitRule.REVEAL),
    );
    void this.flow.start();
    effect(() => this.sheet.lock(this.busy()));
    effect(() => {
      if (this.flow.step() === 'list') {
        untracked(() =>
          afterNextRender(
            () => {
              this.listTitle()?.focus(true);
              // The picking may have scrolled the body: the list opens at the top, with the band under the header.
              this.frame()?.scrollToTop();
            },
            { injector: this.injector },
          ),
        );
      }
    });
  }

  /** The area may grow with the slot: the server is asked again who is inside. */
  protected pickSlot(row: SlotRow): void {
    if (this.busy()) {
      return;
    }
    this.slots.pick(row);
    this.error.set('');
    this.flow.refresh();
  }

  protected toggle(on: boolean): void {
    this.chosen.set(on);
  }

  protected confirm(): Promise<boolean> {
    return this.flow.confirm();
  }

  protected back(): void {
    this.error.set('');
    this.flow.back();
  }

  /** "Conjurar mesmo assim" of a pool only accepts the empty area: the dice ways that follow send the cast. */
  protected confirmCast(): void {
    if (this.nobody() && this.poolStep.pool()) {
      this.flow.nobodyAccepted.set(true);
      afterNextRender(
        () => {
          const step = this.firstWay()?.nativeElement;
          (step?.querySelector('input') ?? step?.querySelector('button'))?.focus();
        },
        { injector: this.injector },
      );
      return;
    }
    void this.cast();
  }

  /** `die` is the master's: the sum he typed or the app's roll; without one the app rolls a pool. */
  protected async cast(die?: PoolDie): Promise<void> {
    if (this.flow.step() !== 'list' || this.sendOff() || this.waiting.wait.held()) {
      return;
    }
    if (this.nobody()) {
      this.flow.nobodyAccepted.set(true);
    }
    this.busy.set(true);
    this.error.set('');
    try {
      const slot = this.slot();
      const area = this.flow.choice();
      // The choice goes with the cast only when there is someone hidden to decide on; otherwise the rule stands.
      const revealHidden = this.hidden().length > 0 ? this.reveal() : undefined;
      const roll =
        die ??
        (spellKind(this.data.spellKey, this.details()) === 'pool'
          ? { inApp: true as const }
          : null);
      const res = await this.masterWarning.send(
        () => combatSubject(this.data.state.encounter(), this.data.caster.id, this.data.name),
        this.waiting.sending(this.key.keyFor([slot, area, this.flow.wall(), revealHidden, roll])),
        (confirmedRules, key) =>
          this.api.casts.castSpell(
            this.data.campaignId,
            this.data.encounterId,
            this.data.caster.id,
            this.data.spellKey,
            slot,
            [],
            roll,
            key,
            undefined,
            '',
            undefined,
            [],
            {
              area,
              revealHidden,
              confirmedRules,
              ...(this.flow.wall() ? { wall: this.flow.wall() } : {}),
              ...(this.data.grantedBy ? { grantedBy: this.data.grantedBy } : {}),
            },
          ),
      );
      if (res === RULE_CANCELLED) {
        return;
      }
      this.data.state.apply(res.encounter);
      this.sheet.close(true);
    } catch (err) {
      if (err instanceof CastHeld) {
        this.waiting.hold(err.encounter);
      } else if (this.watch && windowClosedRefusal(err)) {
        this.watch.closedByServer();
      } else if (!this.flow.refuseCast(err)) {
        this.error.set(releaseRefusal(err, 'conjurar a magia', this.release?.reactorLabel));
      }
    } finally {
      this.busy.set(false);
    }
  }

  protected close(): void {
    if (!this.busy()) {
      this.sheet.close(false);
    }
  }
}
