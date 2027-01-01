import { Component, computed, input, output } from '@angular/core';
import { MatIconModule } from '@angular/material/icon';

import type { AttackDistance } from '../../../../../gen/meurpg/play/v1/combat_pb';

import {
  type CastTargetRow,
  type Dealt,
  type TargetRule,
  dartsPlaced,
  overLimitText,
  pickLimit,
} from '../../../../core/combat/cast-flow';
import type { Combatant } from '../../../../../gen/meurpg/play/v1/combat_pb';
import { SqueezedMark } from '../squeezed-mark/squeezed-mark';
import { combatantInitial } from '../../../../core/combat/combat-view';
import {
  type DistanceRow,
  type ReachAsk,
  distanceLineId,
  reachChoices,
  reachLabel,
} from '../../../../core/combat/reach-mark';
import { ChoiceRow } from '../../../../shared/choice-row/choice-row';
import { CombatantToken } from '../../../../shared/combatant-token/combatant-token';
import type { RayMode } from './ray-mode';
import type { Sided } from '../../../../core/combat/target-side';
import { SideMark } from '../../../../shared/side-mark/side-mark';
import { TargetDistance } from './target-distance';
import { CastNoMapNote } from './cast-no-map-note';
import { DuplicatesLabel } from '../duplicates/duplicates-label';
import { OutsideRuleNote, OverLimitLine } from '../../../../shared/rule-warning/outside-rule-note';

let nextId = 0;

/** The count's line of a target list: darts or rays placed, else creatures ticked, past what the slot takes; else `''`. */
export function listOverLimit(
  rule: TargetRule,
  chosen: readonly string[],
  dealt: Dealt,
  total: number,
): string {
  return rule.kind === 'darts'
    ? overLimitText(rule, dartsPlaced(dealt), total)
    : overLimitText(rule, chosen.length);
}

/**
 * The target step of the cast sheet (E6-09): who the spell touches. One
 * creature is a radio group, several (an area) a group of checkboxes with the
 * limit said, and Magic Missile hands out its darts, and Raio Ardente its rays
 * (several to one target if the caster wants), with 44px steppers and a live
 * counter ("3 de 3 dardos distribuídos"). A target the spell cannot reach is
 * dashed and disabled, with the reason on its own line.
 */
@Component({
  selector: 'app-cast-targets',
  imports: [
    CastNoMapNote,
    ChoiceRow,
    CombatantToken,
    DuplicatesLabel,
    MatIconModule,
    TargetDistance,
    OutsideRuleNote,
    OverLimitLine,
    SideMark,
    SqueezedMark,
  ],
  template: `
    <span class="cap" [id]="id + '-l'">{{ heading() || caption() }}</span>
    @if (rule().kind === 'darts') {
      <ul class="darts" [attr.aria-labelledby]="id + '-l'" [attr.aria-describedby]="describedBy()">
        @for (t of rows(); track t.id) {
          @if (t.head) {
            <li><app-side-mark [head]="t.head" /></li>
          }
          <li class="dart" [class.dart--off]="t.blocked">
            <app-combatant-token [initial]="initial(t.label)" [npc]="isNpc(t.id) && !isCreature(t.id)" [creature]="isCreature(t.id)" [hidden]="hidden().has(t.id)" [size]="30" />
            <span class="dart__text">
              <span class="target__top">
                <b class="dart__name">{{ t.label }}</b>
                @if (hidden().has(t.id)) {
                  <span class="mr-tag"><mat-icon aria-hidden="true">visibility_off</mat-icon>Escondido</span>
                }
              </span>
              <span class="dart__sub">{{ t.sub }}@if (t.duplicates) { <app-duplicates-label [count]="t.duplicates" />}</span>
              <app-squeezed-mark [combatants]="combatants()" [who]="t.id" />
              @if (t.blocked) {
                <span class="why"><mat-icon aria-hidden="true">block</mat-icon>{{ t.blocked }}</span>
              }
              @if (t.warn) {
                <span class="why why--warn" [id]="id + '-w-' + t.id"><mat-icon aria-hidden="true">gavel</mat-icon>{{ t.warn }}</span>
              }
            </span>
            <app-side-mark [said]="t.ofSide" />
            <span class="step" role="group" [attr.aria-label]="(rays() ? 'Raios em ' : 'Dardos em ') + t.label">
              <button
                type="button"
                class="step__btn"
                [attr.aria-label]="(rays() ? 'Tirar um raio de ' : 'Tirar um dardo de ') + t.label"
                [attr.aria-describedby]="t.warn ? id + '-w-' + t.id : null"
                [disabled]="!!t.blocked"
                [attr.aria-disabled]="!t.blocked && (dealt().get(t.id) ?? 0) === 0 ? 'true' : null"
                (click)="step(t.id, -1)"
              >
                <mat-icon aria-hidden="true">remove</mat-icon>
              </button>
              <span class="step__n" aria-hidden="true">{{ dealt().get(t.id) ?? 0 }}</span>
              <button
                type="button"
                class="step__btn"
                [attr.aria-label]="(rays() ? 'Pôr um raio em ' : 'Pôr um dardo em ') + t.label"
                [attr.aria-describedby]="t.warn ? id + '-w-' + t.id : null"
                [disabled]="!!t.blocked"
                [attr.aria-disabled]="!t.blocked && placed() >= limit() ? 'true' : null"
                (click)="step(t.id, 1)"
              >
                <mat-icon aria-hidden="true">add</mat-icon>
              </button>
            </span>
          </li>
          @if ((dealt().get(t.id) ?? 0) > 0 && distances().get(t.id); as row) {
            <li class="dart-reach">
              <app-target-distance [row]="row" [name]="t.label" [lineId]="lineId(t.id, linePrefix())" [mode]="modes().get(t.id)" [disabled]="busy()" (picked)="distancePick.emit({ id: t.id, distance: $event })" />
            </li>
          }
          @if (reachAsk() && reachRows().has(t.id) && (dealt().get(t.id) ?? 0) > 0) {
            <li class="dart-reach">
              <app-choice-row
                class="reach"
                [label]="reachLabel(t.label)"
                [choices]="reachChoices()"
                [value]="beyond().includes(t.id)"
                (valueChange)="mark.emit({ id: t.id, beyond: $event })"
              />
            </li>
          }
        } @empty {
          <li class="note">{{ emptyText() }}</li>
        }
      </ul>
    } @else {
      <div
        class="targets"
        [attr.role]="rule().kind === 'single' ? 'radiogroup' : 'group'"
        [attr.aria-labelledby]="id + '-l'"
        [attr.aria-describedby]="describedBy()"
      >
        <!-- Drawn again when the list turns into a choice of one: a box that becomes a radio in place loses its tick. -->
        @for (o of options(); track o.key) {
          @let t = o.row;
          <app-side-mark [head]="t.head" />
          <label class="target" [class.target--off]="t.blocked || (!chosen().includes(t.id) && full())">
            <input
              [type]="rule().kind === 'single' ? 'radio' : 'checkbox'"
              class="mr-visually-hidden"
              [name]="id"
              [checked]="ticked().includes(t.id)"
              [disabled]="!!t.blocked || (!chosen().includes(t.id) && full())"
              [attr.aria-describedby]="t.warn ? id + '-w-' + t.id : null"
              (change)="toggle.emit(t.id)"
            />
            @if (t.id) {
              <app-combatant-token [initial]="initial(t.label)" [npc]="isNpc(t.id) && !isCreature(t.id)" [creature]="isCreature(t.id)" [hidden]="hidden().has(t.id)" [size]="30" />
            } @else {
              <span class="nobody" aria-hidden="true">–</span>
            }
            <span class="target__text">
              <span class="target__top">
                <b class="target__name">{{ t.label }}</b>
                @if (hidden().has(t.id)) {
                  <span class="mr-tag"><mat-icon aria-hidden="true">visibility_off</mat-icon>Escondido</span>
                }
              </span>
              <span class="target__sub">{{ t.sub }}@if (t.duplicates) { <app-duplicates-label [count]="t.duplicates" />}</span>
              <app-squeezed-mark [combatants]="combatants()" [who]="t.id" />
              @if (t.cover) {
                <span class="cover">
                  @if (t.coverMark) {
                    <span class="mr-swatch mr-swatch--sm" [class.mr-swatch--half]="t.coverMark === 'half'" [class.mr-swatch--three]="t.coverMark === 'three'" aria-hidden="true"></span>
                  }
                  {{ t.cover }}
                </span>
              }
              @if (t.blocked) {
                <span class="why"><mat-icon aria-hidden="true">block</mat-icon>{{ t.blocked }}</span>
              }
              @if (t.warn) {
                <span class="why why--warn" [id]="id + '-w-' + t.id"><mat-icon aria-hidden="true">gavel</mat-icon>{{ t.warn }}</span>
              }
            </span>
            <app-side-mark [said]="t.ofSide" />
            <!-- The same mark as the slot cards: a check circle when chosen, an empty one when not. -->
            @if (!t.blocked) {
              <mat-icon class="mark" [class.mark--on]="chosen().includes(t.id)" aria-hidden="true">{{ chosen().includes(t.id) ? 'check_circle' : 'radio_button_unchecked' }}</mat-icon>
            }
          </label>
          <app-target-distance [row]="chosenRow(t.id)" [name]="t.label" [lineId]="lineId(t.id, linePrefix())" [mode]="modes().get(t.id)" [disabled]="busy()" (picked)="distancePick.emit({ id: t.id, distance: $event })" />
          @if (asksReach(t.id)) {
            <app-choice-row
              class="reach"
              [label]="reachLabel(t.label)"
              [choices]="reachChoices()"
              [value]="beyond().includes(t.id)"
              (valueChange)="mark.emit({ id: t.id, beyond: $event })"
            />
          }
        } @empty {
          <p class="note">{{ emptyText() }}</p>
        }
      </div>
      @if (area() && !seesAll()) {
        <p class="note">O mestre confere quem está na área. Você não vê os pontos de vida dos inimigos.</p>
      }
    }
    <app-outside-rule-note [id]="id + '-out'" [rows]="rows()" />
    <app-cast-no-map-note [on]="noMap()" />
    @if (!footLine()) {
      <app-over-limit [id]="id + '-over'" [text]="overLimit()" />
    }
  `,
  styleUrl: './cast-targets.scss',
})
export class CastTargets {
  readonly rows = input.required<readonly (CastTargetRow & Sided)[]>();
  readonly rule = input.required<TargetRule>();
  /** Why the list is empty, when it is not that nobody is in reach. */
  readonly empty = input('');
  readonly chosen = input<readonly string[]>([]);
  /** Words for the list's caption where the screen has its own question; empty: the rule's. */
  readonly heading = input('');
  readonly dealt = input<Dealt>(new Map());
  /** Magic Missile: how many darts the slot makes. */
  readonly total = input(0);
  /** The id of the count's line when the sheet draws it at its foot; empty: the list draws it under its rows. */
  readonly footLine = input('');
  /** The ids of the NPCs, drawn as squares. */
  readonly npcs = input<ReadonlySet<string>>(new Set());
  /** The targets that are a player's creatures: the round dashed token, not the NPC's rounded square. */
  readonly creatures = input<ReadonlySet<string>>(new Set());
  /** The creatures of the combat, to say which target squeezes. */
  readonly combatants = input<readonly Combatant[]>([]);
  /** A spell that reads hit points over an area (Sono): the caster says who is in it, by name, and
   * is told why there is no hit point on the list. */
  readonly area = input(false);

  /** #1475: without a map, a ranged or touch spell with no attack roll asks, for each target chosen, whether it is beyond reach. */
  readonly reachAsk = input<ReachAsk>(null);
  /** Distant Spell is chosen: the mark says the doubled reach. */
  readonly distant = input(false);
  /** The targets that get the mark. */
  readonly reachRows = input<ReadonlySet<string>>(new Set());
  /** The targets marked beyond reach. */
  readonly beyond = input<readonly string[]>([]);

  /** Without a map, a spell that rolls to hit: each target's distance row, drawn under it once it is chosen. */
  readonly distances = input<ReadonlyMap<string, DistanceRow>>(new Map());

  /** How each target of a spell attack at several is rolled, drawn under its distance. */
  readonly modes = input<ReadonlyMap<string, RayMode>>(new Map());
  /** Set when a screen draws more than one of these lists: the ids of their lines do not repeat. */
  readonly linePrefix = input('');
  /** A call that sends the choice is on its way. */
  readonly busy = input(false);

  readonly distancePick = output<{ id: string; distance: AttackDistance }>();
  /** The NPC's list: the master sees all, so the caption does not say "quem você vê". */
  readonly seesAll = input(false);
  /** The hidden creatures of the list, tagged for the master. */
  readonly hidden = input<ReadonlySet<string>>(new Set());

  /** The NPC's cast with no map. */
  readonly noMap = input(false);

  readonly toggle = output<string>();
  readonly mark = output<{ id: string; beyond: boolean }>();
  readonly deal = output<{ id: string; delta: 1 | -1 }>();

  protected readonly id = `cast-targets-${nextId++}`;
  protected readonly outside = computed(() => this.rows().some((r) => !!r.warn));
  /** The master picked past the slot's number: the line under the list, or at the sheet's foot, says it. */
  protected readonly overLimit = computed(() =>
    listOverLimit(this.rule(), this.chosen(), this.dealt(), this.total()),
  );
  /** What says more about the picker: the note on the marked rows and the line past the number. */
  protected readonly describedBy = computed(
    () =>
      [
        this.outside() ? `${this.id}-out` : '',
        this.overLimit() ? this.footLine() || `${this.id}-over` : '',
      ]
        .filter(Boolean)
        .join(' ') || null,
  );
  /** What shows as ticked: never more than the list holds, or a radio of the same group would untick the one kept. */
  protected readonly ticked = computed(() => this.chosen().slice(0, pickLimit(this.rule())));
  /** The list's rows, keyed by the kind of choice too: a box that becomes a radio in place loses its tick. */
  protected readonly options = computed(() =>
    this.rows().map((row) => ({ row, key: `${this.rule().kind}:${row.id}` })),
  );
  protected readonly reachLabel = reachLabel;
  protected readonly lineId = distanceLineId;
  protected readonly reachChoices = computed(() =>
    reachChoices(this.reachAsk() ?? 'ranged', this.distant()),
  );
  protected readonly emptyText = computed(() => this.empty() || 'Não há ninguém ao alcance.');
  protected readonly rays = computed(() => this.rule().rays === true);
  protected readonly placed = computed(() => dartsPlaced(this.dealt()));
  protected readonly full = computed(
    () => this.rule().kind === 'multi' && this.chosen().length >= pickLimit(this.rule()),
  );
  /** The most darts or rays to hand out. */
  protected readonly limit = computed(() => pickLimit(this.rule(), this.total()));
  protected readonly caption = computed(() => {
    const r = this.rule();
    const who = this.seesAll() ? 'você vê todos' : 'só quem você vê';
    switch (r.kind) {
      case 'darts':
        return `Divida os ${this.total()} ${r.rays ? 'raios' : 'dardos'} entre os alvos`;
      case 'single':
        return `Escolha o alvo (${who})`;
      default:
        if (this.area()) {
          return 'Quem está na área da magia';
        }
        if (r.max === 1) {
          return `Escolha o alvo (${who})`;
        }
        return r.min === 0
          ? 'Quem a magia atinge (pode ser ninguém)'
          : `Escolha até ${r.max} alvos (${who})`;
    }
  });

  /**
   * A tap on "+" or "−". At a limit (the last dart is placed, none is left to take) the button is `aria-disabled` and does nothing,
   * as the other steppers do: a button that turned natively `disabled` under the finger would drop the keyboard focus to the page.
   * A creature the spell cannot reach has its buttons natively disabled from the start; they never change under the focus.
   */
  protected step(id: string, delta: 1 | -1): void {
    const now = this.dealt().get(id) ?? 0;
    if (delta > 0 ? this.placed() >= this.limit() : now === 0) {
      return;
    }
    this.deal.emit({ id, delta });
  }

  protected initial(label: string): string {
    return combatantInitial(label.replace(/ \(você\)$/, ''));
  }

  protected isNpc(id: string): boolean {
    return this.npcs().has(id);
  }

  protected isCreature(id: string): boolean {
    return this.creatures().has(id);
  }

  /** How far a chosen target is, for a spell that asks. */
  protected chosenRow(id: string): DistanceRow | undefined {
    return this.chosen().includes(id) ? this.distances().get(id) : undefined;
  }

  /** #1475: the chosen target's row asks whether it is beyond reach. */
  protected asksReach(id: string): boolean {
    return !!this.reachAsk() && this.reachRows().has(id) && this.chosen().includes(id);
  }
}
