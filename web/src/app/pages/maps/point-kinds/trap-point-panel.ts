import {
  ChangeDetectionStrategy,
  Component,
  ElementRef,
  Injector,
  afterNextRender,
  computed,
  effect,
  inject,
  input,
  output,
  signal,
  untracked,
  viewChild,
} from '@angular/core';
import { MatButtonModule } from '@angular/material/button';
import { MatFormFieldModule } from '@angular/material/form-field';
import { MatIconModule } from '@angular/material/icon';
import { MatInputModule } from '@angular/material/input';

import {
  type GetTrapNoticersResponse,
  type MapPoint,
  TrapState,
} from '../../../../gen/meurpg/maps/v1/maps_pb';
import {
  type TrapPreset,
  type TrapSeverity,
  TrapPassOutcome as Outcome,
  TrapSaveApplies as Applies,
  TrapTargets,
  TrapTrigger,
} from '../../../../gen/meurpg/rules/v1/rules_pb';
import { CONDITIONS } from '../../../core/combat/conditions';
import type { PointChanges } from '../../../core/maps/maps-client';
import { MapsClient } from '../../../core/maps/maps-client';
import { type CheckOption, SceneChecks } from '../../../core/maps/scene-actions';
import { TrapPresets } from '../../../core/traps/trap-presets';
import { TrapNoticers } from '../../../shared/trap-noticers/trap-noticers';
import {
  ABILITIES,
  ARCANA_KEY,
  type AttackDraft,
  type ConditionDraft,
  DAMAGE_TYPES,
  type DamageDraft,
  MAX_CONDITION_PARTS,
  MAX_DAMAGE_PARTS,
  type SaveDraft,
  type TrapDraft,
  alsoFindOptions,
  blankTrapDraft,
  hasTrapErrors,
  isTrapDirty,
  newAttack,
  newCondition,
  newDamage,
  newSave,
  presetSummary,
  trapChangesOf,
  trapDraftFromPreset,
  trapDraftOf,
  toggleAlsoFind,
  trapErrors,
} from './trap-draft';
import { alsoKeyMove, changeAt, severityLine } from './trap-edits';
import { PointFoot } from './point-foot';
import { radioArrows } from './radio-arrows';
import { takeSaved } from '../point-panel/take-saved';
import { RelayEvents } from '../../../shared/relay-events/relay-events';

/**
 * The panel of an Armadilha point (E9-02 3 and 4, MR-035): "Predefinições do SRD" (the eight sample traps, as radios, and
 * "Começar do zero"), the form they fill and "Quem notaria". The form: name, "Descrição para você", "CD para notar
 * (Percepção)" (optional: empty means nobody notices it alone) and "CD para achar (Investigação)", the warning that the
 * image is visible to the players, "Área de disparo" (1×1 to 4×4), "Gatilho", "Efeito" in parts the master adds and removes
 * as text actions (an attack, damage that always lands, a condition, a saving throw with what a failure and a pass do),
 * who is caught, and the state (Armada, Disparada, Desarmada). The hint under a save's DC and an attack's bonus is the SRD's
 * severity table as the server sends it, and the browser judges nothing; the DC to notice and the numbers of "Quem notaria"
 * are the server's (`GetTrapNoticers`). Nothing is saved until "Salvar ponto". Same contract as the other point panels.
 */
@Component({
  selector: 'app-trap-point-panel',
  imports: [
    RelayEvents,
    MatButtonModule,
    MatFormFieldModule,
    MatIconModule,
    MatInputModule,
    PointFoot,
    TrapNoticers,
  ],
  changeDetection: ChangeDetectionStrategy.OnPush,
  templateUrl: './trap-point-panel.html',
  styleUrls: ['./point-panel-kinds.scss', './trap-point-panel.scss'],
})
export class TrapPointPanel {
  private readonly api = inject(MapsClient);
  private readonly presetsApi = inject(TrapPresets);
  private readonly checks = inject(SceneChecks);
  private readonly injector = inject(Injector);

  readonly point = input.required<MapPoint>();
  readonly campaignId = input.required<string>();
  readonly saving = input(false);
  readonly error = input<string | null>(null);
  readonly focusName = input(false);

  readonly saveRequested = output<void>();
  readonly removeConfirmed = output<void>();
  readonly dirtyChange = output<boolean>();

  protected readonly Armed = TrapState.ARMED;
  protected readonly Triggered = TrapState.TRIGGERED;
  protected readonly Disarmed = TrapState.DISARMED;
  protected readonly Enter = TrapTrigger.ENTER;
  protected readonly Manual = TrapTrigger.MANUAL;
  protected readonly Area = TrapTargets.AREA;
  protected readonly ManualTargets = TrapTargets.MANUAL;
  protected readonly Half = Outcome.HALF;
  protected readonly NoneOutcome = Outcome.NONE;
  protected readonly Caught = Applies.CAUGHT;
  protected readonly Hit = Applies.HIT;
  protected readonly sizes = [1, 2, 3, 4] as const;
  protected readonly abilities = ABILITIES;
  protected readonly damageTypes = DAMAGE_TYPES;
  protected readonly conditions = CONDITIONS;
  protected readonly maxDamage = MAX_DAMAGE_PARTS;
  protected readonly maxConditions = MAX_CONDITION_PARTS;

  protected readonly presets = signal<readonly TrapPreset[]>([]);
  protected readonly severities = signal<readonly TrapSeverity[]>([]);
  protected readonly presetsFailed = signal(false);
  protected readonly draft = signal<TrapDraft>(blankTrapDraft());
  protected readonly show = signal(false);
  protected readonly noticers = signal<GetTrapNoticersResponse | undefined>(undefined);
  protected readonly noticersFailed = signal(false);

  /** The skills "Também acham com" offers (the SRD's 18 less Percepção and Investigação), in the list's alphabetical order. */
  protected readonly skills = signal<readonly CheckOption[]>([]);
  protected readonly alsoOpen = signal(false);
  /** The option the listbox's cursor is on (its index): the arrows move it, Space picks it. */
  protected readonly alsoCursor = signal(0);
  protected readonly alsoNames = computed(
    () => new Map(this.skills().map((s) => [s.key, s.label])),
  );
  /** The reminder about Arcanismo is only for a magic preset, and goes away when Arcanismo is already picked. */
  protected readonly arcanaReminder = computed(() => {
    const d = this.draft();
    const preset = this.presets().find((p) => p.key === d.presetKey);
    return preset?.kind === 'magic' && !d.alsoFind.includes(ARCANA_KEY);
  });
  private readonly alsoButton = viewChild('alsoButton', { read: ElementRef<HTMLButtonElement> });
  private readonly alsoList = viewChild('alsoList', { read: ElementRef<HTMLElement> });

  protected readonly errors = computed(() => trapErrors(this.draft()));
  protected readonly shown = computed(() =>
    this.show() ? this.errors() : { parts: {} as Record<string, string> },
  );
  /** The state the form opened with: what the master has not touched is left to the server. */
  private readonly openedState = signal(TrapState.ARMED);
  protected readonly dirty = computed(() =>
    isTrapDirty(this.draft(), this.point(), this.openedState()),
  );
  protected readonly saved = computed(() => this.point().trap !== undefined);
  protected readonly saveSeverity = computed(() =>
    severityLine(this.severities(), (s) => `${s.saveDcMin} a ${s.saveDcMax}`),
  );
  protected readonly attackSeverity = computed(() =>
    severityLine(this.severities(), (s) => `+${s.attackBonusMin} a +${s.attackBonusMax}`),
  );
  protected readonly areaWords = computed(() => {
    const n = this.draft().areaSize;
    return n === 1
      ? 'Só o quadrado do ponto.'
      : `Um bloco de ${n} × ${n} quadrados em volta do ponto. Quem entra na área para no primeiro quadrado dela.`;
  });

  private readonly nameField = viewChild('nameField', { read: ElementRef<HTMLInputElement> });
  private currentId = '';
  /** The draft the last `changes()` read. */
  private sent: TrapDraft | null = null;
  private noticersAsked = 0;

  constructor() {
    effect(() => {
      const campaignId = this.campaignId();
      void untracked(() =>
        this.presetsApi.list(campaignId).then(
          (res) => {
            this.presets.set(res.presets);
            this.severities.set(res.severities);
          },
          () => this.presetsFailed.set(true),
        ),
      );
    });
    effect(() => {
      const campaignId = this.campaignId();
      void untracked(() =>
        this.checks.skills(campaignId).then(
          (all) => this.skills.set(alsoFindOptions(all)),
          () => this.skills.set([]),
        ),
      );
    });
    effect(() => {
      const point = this.point();
      untracked(() => {
        if (point.id !== this.currentId) {
          this.currentId = point.id;
          this.reset();
          if (this.focusName()) {
            afterNextRender(() => this.nameField()?.nativeElement.focus(), {
              injector: this.injector,
            });
          }
        }
      });
    });
    effect(() => this.dirtyChange.emit(this.dirty()));
    // "Quem notaria": read when the trap is opened and again when it changes (its DC, its area, its place).
    effect(() => {
      const p = this.point();
      const t = p.trap;
      // Read again when the trap changes: its DC, its area, its state, its place.
      void [p.id, p.xBp, p.yBp, t?.noticeDc, t?.areaSize, t?.state];
      untracked(() => void this.readNoticers(p));
    });
  }

  private reset(): void {
    this.alsoOpen.set(false);
    const draft = trapDraftOf(this.point());
    this.openedState.set(draft.state);
    this.draft.set(draft);
    this.show.set(false);
  }

  protected async readNoticers(point: MapPoint = this.point()): Promise<void> {
    const mine = ++this.noticersAsked;
    this.noticersFailed.set(false);
    try {
      const res = await this.api.getTrapNoticers(this.campaignId(), point.mapId, point.id);
      if (mine === this.noticersAsked) {
        this.noticers.set(res);
      }
    } catch {
      if (mine === this.noticersAsked) {
        this.noticersFailed.set(true);
      }
    }
  }

  // ---- the form ----

  protected patch(change: Partial<TrapDraft>): void {
    this.draft.update((d) => ({ ...d, ...change }));
  }

  protected text(field: 'name' | 'description' | 'noticeDc' | 'findDc', event: Event): void {
    this.patch({ [field]: (event.target as HTMLInputElement).value });
  }

  protected choosePreset(preset: TrapPreset): void {
    this.draft.set(trapDraftFromPreset(preset));
    this.show.set(false);
  }

  protected fromScratch(): void {
    this.draft.set(blankTrapDraft(this.draft().name));
    this.show.set(false);
  }

  // ---- "Também acham com": the skills that find it besides Percepção and Investigação ----

  protected alsoName(key: string): string {
    return this.alsoNames().get(key) ?? key;
  }

  protected toggleSkill(key: string): void {
    this.patch({
      alsoFind: toggleAlsoFind(
        this.draft().alsoFind,
        key,
        this.skills().map((s) => s.key),
      ),
    });
  }

  protected removeSkill(key: string): void {
    this.patch({ alsoFind: this.draft().alsoFind.filter((k) => k !== key) });
  }

  /** "Acrescentar perícia": opens the list right under the button, with the cursor on the first option. */
  protected openAlso(): void {
    if (this.alsoOpen()) {
      this.closeAlso(false);
      return;
    }
    this.alsoOpen.set(true);
    this.alsoCursor.set(0);
    afterNextRender(() => this.alsoList()?.nativeElement.focus(), { injector: this.injector });
  }

  protected closeAlso(focusButton = true): void {
    this.alsoOpen.set(false);
    if (focusButton) {
      this.alsoButton()?.nativeElement.focus();
    }
  }

  /** A tap on an option (the list answers for its options, so the keys and the pointer meet in one place). */
  protected onAlsoClick(event: MouseEvent): void {
    const row = (event.target as HTMLElement).closest<HTMLElement>('[role="option"]');
    const skill = this.skills()[Number(row?.dataset['index'])];
    if (skill) {
      this.alsoCursor.set(Number(row?.dataset['index']));
      this.toggleSkill(skill.key);
    }
  }

  /** The listbox's keys: the arrows move the cursor, Space or Enter picks, Escape closes and gives the focus back to the button. */
  protected onAlsoKey(event: KeyboardEvent): void {
    const move = alsoKeyMove(event.key, this.alsoCursor(), this.skills().length - 1);
    if (move === null) {
      return;
    }
    if (move === 'pick') {
      const skill = this.skills()[this.alsoCursor()];
      if (skill) {
        this.toggleSkill(skill.key);
      }
    } else if (move === 'close') {
      this.closeAlso();
    } else {
      this.alsoCursor.set(move);
    }
    event.preventDefault();
    event.stopPropagation();
  }

  // ---- the effect, in parts ----

  protected addAttack(): void {
    this.patch({ attack: newAttack() });
  }

  protected removeAttack(): void {
    this.patch({ attack: null });
  }

  protected patchAttack(change: Partial<AttackDraft>): void {
    const a = this.draft().attack;
    if (a) {
      this.patch({ attack: { ...a, ...change } });
    }
  }

  protected patchAttackDamage(change: Partial<DamageDraft>): void {
    const a = this.draft().attack;
    if (a) {
      this.patchAttack({ damage: { ...a.damage, ...change } });
    }
  }

  protected addDamage(): void {
    this.patch({ damage: [...this.draft().damage, newDamage()] });
  }

  protected removeDamage(i: number): void {
    this.patch({ damage: this.draft().damage.filter((_, n) => n !== i) });
  }

  protected patchDamage(i: number, change: Partial<DamageDraft>): void {
    this.patch({ damage: changeAt(this.draft().damage, i, change) });
  }

  protected addCondition(): void {
    this.patch({ conditions: [...this.draft().conditions, newCondition()] });
  }

  protected removeCondition(i: number): void {
    this.patch({ conditions: this.draft().conditions.filter((_, n) => n !== i) });
  }

  protected patchCondition(i: number, change: Partial<ConditionDraft>): void {
    this.patch({ conditions: changeAt(this.draft().conditions, i, change) });
  }

  protected addSave(): void {
    this.patch({ save: newSave() });
  }

  protected removeSave(): void {
    this.patch({ save: null });
  }

  protected patchSave(change: Partial<SaveDraft>): void {
    this.onSave((s) => ({ ...s, ...change }));
  }

  /** Changes the save when there is one; the parts of a failure only exist inside it. */
  private onSave(edit: (s: SaveDraft) => SaveDraft): void {
    const s = this.draft().save;
    if (s) {
      this.patch({ save: edit(s) });
    }
  }

  protected addFailDamage(): void {
    this.patchSave({ failDamage: [...(this.draft().save?.failDamage ?? []), newDamage()] });
  }

  protected removeFailDamage(i: number): void {
    this.onSave((s) => ({ ...s, failDamage: s.failDamage.filter((_, n) => n !== i) }));
  }

  protected patchFailDamage(i: number, change: Partial<DamageDraft>): void {
    this.onSave((s) => ({ ...s, failDamage: changeAt(s.failDamage, i, change) }));
  }

  protected patchFailCondition(change: Partial<ConditionDraft> | null): void {
    this.onSave((s) => ({
      ...s,
      failCondition: change === null ? null : { ...(s.failCondition ?? newCondition()), ...change },
    }));
  }

  /** What a preset is, under its name: the fall of a pit, or the parts of its effect ("1 perfurante, 2d10 veneno · resistência de Constituição"). */
  protected presetSub(p: TrapPreset): string {
    return presetSummary(p);
  }

  protected val(event: Event): string {
    return (event.target as HTMLInputElement | HTMLSelectElement).value;
  }

  protected num(event: Event): number {
    return Number(this.val(event));
  }

  /** What "Salvar ponto" sends; `null` when nothing changed or the form breaks a rule (the fields say which). */
  changes(): PointChanges | null {
    this.show.set(true);
    if (hasTrapErrors(this.errors())) {
      return null;
    }
    this.sent = this.draft();
    const changes = trapChangesOf(this.sent, this.point(), this.openedState());
    if (!changes) {
      this.adopt(this.point());
    }
    return changes;
  }

  /** The save worked (or there was nothing to send): what was not typed since `changes()` is what the server kept. */
  adopt(point: MapPoint): void {
    const kept = trapDraftOf(point);
    this.openedState.set(kept.state);
    this.draft.set(takeSaved(this.draft(), this.sent ?? this.draft(), kept));
  }

  unsaved(): boolean {
    return this.dirty();
  }

  discard(): void {
    this.reset();
  }

  protected readonly onKey = radioArrows;
}
