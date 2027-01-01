import { sided, targetSide } from '../../../../core/combat/target-side';
import {
  ChangeDetectionStrategy,
  Component,
  computed,
  effect,
  inject,
  input,
  model,
  type OnChanges,
  type OnInit,
  output,
  signal,
  untracked,
  type SimpleChanges,
} from '@angular/core';

import type {
  AttackDistance,
  Encounter,
  GetTurnOptionsResponse,
  ReadiedAction,
} from '../../../../../gen/meurpg/play/v1/combat_pb';
import { dealOne, pickLimit } from '../../../../core/combat/cast-flow';
import { CombatClient } from '../../../../core/combat/combat-client';
import { isPlayer } from '../../../../core/combat/combat-view';
import { isCreature } from '../../../../core/combat/creature-names';
import { type DistanceRow, distanceLineId } from '../../../../core/combat/reach-mark';
import { RevisionRead } from '../../../../core/combat/revision-read';
import {
  type AimNeed,
  type AimPicks,
  type ReadiedAim,
  readiedAim,
  readiedDistances,
} from '../../../../core/combat/readied-aim';
import {
  NO_PICK,
  type ReleasePick,
  releaseKept,
  releaseStart,
  releaseStatus,
  releaseToggled,
} from '../../../../core/combat/readied-release';
import { CastTargets } from '../cast-sheet/cast-targets';
import { DistanceRowView } from '../distance-row/distance-row';
import { ResourcePick } from '../resource-pick/resource-pick';

/**
 * Who a readied attack or spell is aimed at (#582, #857): the list of creatures the readier's own turn options give, with the one named
 * at Ready chosen when it can be aimed at now. A held spell the server lists targets for is released as the cast screens cast it: the
 * darts split with steppers, the creatures ticked. The same on the readier's prompt and in the master's queue. `need` tells the parent
 * what the list asks (`required` for an attack, `optional` for a spell, `failed` when it could not be read); `target` is the choice of an
 * attack and `release` the pick of a spell, whose `aim` the parent reads to build the answer.
 */
@Component({
  selector: 'app-readied-aim',
  changeDetection: ChangeDetectionStrategy.OnPush,
  imports: [ResourcePick, CastTargets, DistanceRowView],
  styleUrls: ['../resource-pick/resource-sheet.scss'],
  // The distance stands off the chosen target's box as on the attack sheet; on a map it takes no room.
  styles: 'app-distance-row:not(.empty) { margin-top: 14px; }',
  template: `
    @if (need() === 'failed' || unread()) {
      <p class="small" role="status">Não deu para ler quem está ao alcance. {{ failedText() }}</p>
    }
    @if (need() === 'loading') {
      <p class="small" role="status">Lendo quem está ao alcance…</p>
    } @else if (need() !== 'failed' && aim().plan; as plan) {
      @if (plan.rule.kind !== 'none' && !plan.onMap) {
        <app-cast-targets
          [rows]="held()"
          [rule]="plan.rule"
          [heading]="plan.heading"
          [chosen]="release().chosen"
          [dealt]="release().dealt"
          [total]="plan.total"
          [npcs]="npcs()"
          [creatures]="creatures()"
          [combatants]="encounter()?.combatants ?? []"
          (toggle)="touch(); release.set(toggled(release(), $event))"
          (deal)="touch(); release.set(dealt(release(), $event.id, $event.delta))"
          [distances]="distances()"
          [linePrefix]="readied().id"
          [busy]="busy()"
          (distancePick)="pickDistance($event.id, $event.distance)"
        />
        @if (status()) {
          <p class="small" role="status">{{ status() }}</p>
        }
      }
    } @else if (need() !== 'failed' && (aim().rows.length > 0 || need() === 'required')) {
      <app-resource-pick
        [label]="aim().legend"
        [rows]="picks()"
        [chosen]="target()"
        empty="Não há ninguém para escolher."
        (pick)="touch(); choose($event)"
      />
      <app-distance-row [row]="targetRow()" [name]="targetName()" [lineId]="lineId(target() ?? '', readied().id)" [disabled]="busy()" (picked)="pickDistance(target() ?? '', $event)" />
    }
  `,
})
export class ReadiedAimList implements OnChanges, OnInit {
  readonly campaignId = input.required<string>();
  readonly encounterId = input.required<string>();
  readonly readied = input.required<ReadiedAction>();
  readonly encounter = input.required<Encounter | null>();
  readonly reactorId = input.required<string>();
  /** The master answers: a target out of the rules stays pickable, and the server warns. */
  readonly master = input(false);
  /** What the sentence after "Não deu para ler quem está ao alcance." says the one answering can still do. */
  readonly failedText = input('Dá para deixar passar.');
  /** The parent already holds a pick from an earlier read: it is kept, and what can no longer be picked falls to none. */
  readonly keep = input(false);
  /** Counts up when the combat may have changed under a pick while the list stays on screen: it is read again. */
  readonly again = input(0);
  readonly need = model<AimNeed>('loading');
  readonly target = model<string | null>(null);
  /** What the list of a held spell holds: the creatures ticked and the darts dealt. */
  readonly release = model<ReleasePick>(NO_PICK);
  /** What the options say of the held spell, once read: the parent builds the answer with it. */
  readonly plan = model<ReadiedAim['plan']>(null);
  /** Without a map: how far each target of the list is, as the screen shows it; the parent sends it with the answer. */
  readonly distances = model<ReadonlyMap<string, DistanceRow>>(new Map());
  /** The answer is on its way: the chips are off. */
  readonly busy = input(false);
  /** The readier's own turn options as they were read: the roll step of a released attack or spell reads its bonus, its dice and the mode the server suggests from them (#938). */
  readonly options = model<GetTurnOptionsResponse | null>(null);
  /** The one answering touched the list (a creature, a dart): the parent tells the table they are choosing, once. */
  readonly touched = output<void>();

  private readonly api = inject(CombatClient);
  private readonly result = signal<GetTurnOptionsResponse | null>(null);
  private readonly stale = signal(false);
  /** A read after the first one failed: the list read before stays on screen, unpicked, and `retry` asks again. */
  readonly unread = this.stale.asReadonly();
  protected readonly aim = computed<ReadiedAim>(() => {
    const res = this.result();
    return res
      ? readiedAim(res, this.readied(), this.encounter(), this.reactorId(), this.master())
      : { need: 'loading', rows: [], legend: '', chosen: null, plan: null };
  });
  private readonly picked = signal<AimPicks>({});
  /** The options read again since the fight changed, for who is beside whom alone. */
  private readonly moved = new RevisionRead<GetTurnOptionsResponse>(
    () => this.ask(),
    (res) => readiedDistances(res, this.readied(), this.master(), {}).size > 0,
  );
  private readonly rows = computed<ReadonlyMap<string, DistanceRow>>(() => {
    const res = this.moved.value() ?? this.result();
    return res ? readiedDistances(res, this.readied(), this.master(), this.picked()) : new Map();
  });
  protected readonly targetRow = computed(() => this.rows().get(this.target() ?? '') ?? null);
  protected readonly targetName = computed(
    () => this.encounter()?.combatants.find((c) => c.id === this.target())?.label ?? '',
  );
  protected readonly lineId = distanceLineId;

  /** Another creature opens its own choice anew. */
  protected choose(id: string): void {
    this.picked.set({});
    this.target.set(id);
  }

  protected pickDistance(id: string, distance: AttackDistance): void {
    this.touch();
    this.picked.update((m) => ({ ...m, [id]: distance }));
  }

  constructor() {
    effect(() => {
      const rows = this.rows();
      untracked(() => {
        this.forgetGone(rows);
        this.distances.set(rows);
      });
    });
    effect(() => {
      const revision = this.encounter()?.revision ?? 0;
      untracked(() => this.readAgain(revision));
    });
  }

  protected readonly status = computed(() => {
    const plan = this.aim().plan;
    return plan ? releaseStatus(plan, this.release()) : '';
  });
  /** The held spell's rows and the attack's, the reactor's own side last. */
  protected readonly held = computed(() => this.told(this.aim().plan?.rows ?? [], false));
  protected readonly picks = computed(() =>
    this.told(this.aim().rows, this.aim().need === 'required'),
  );

  private told<T extends { readonly id: string }>(rows: readonly T[], attacks: boolean) {
    const all = this.encounter()?.combatants ?? [];
    const ids = rows.map((r) => r.id);
    return sided(rows, targetSide(all, this.reactorId(), ids, this.master(), attacks));
  }

  protected readonly npcs = computed(
    () =>
      new Set((this.encounter()?.combatants ?? []).filter((c) => !isPlayer(c)).map((c) => c.id)),
  );
  protected readonly creatures = computed(
    () => new Set((this.encounter()?.combatants ?? []).filter(isCreature).map((c) => c.id)),
  );
  protected touch(): void {
    this.touched.emit();
  }
  protected toggled(pick: ReleasePick, id: string): ReleasePick {
    const plan = this.aim().plan;
    return plan ? releaseToggled(plan, pick, id) : pick;
  }
  protected readonly dealt = (pick: ReleasePick, id: string, delta: 1 | -1): ReleasePick => {
    const plan = this.aim().plan;
    const total = plan?.total ?? 0;
    return {
      ...pick,
      dealt: dealOne(pick.dealt, id, delta, plan ? pickLimit(plan.rule, total) : total),
    };
  };

  /** A pick whose entry went is forgotten: it does not come back with the entry. */
  private forgetGone(rows: ReadonlyMap<string, DistanceRow>): void {
    const picked = Object.entries(this.picked());
    const kept = picked.filter(([id, value]) => (rows.get(id)?.value ?? value) === value);
    if (kept.length !== picked.length) {
      this.picked.set(Object.fromEntries(kept));
    }
  }

  /** The fight moved on: without a map who is beside whom may have changed. On a map nothing is read again. */
  private readAgain(revision: number): void {
    if (this.rows().size > 0) {
      void this.moved.at(revision);
    }
  }

  private ask(): Promise<GetTurnOptionsResponse> {
    return this.api.moves.turnOptions(this.campaignId(), this.encounterId(), this.reactorId());
  }

  ngOnInit(): void {
    void this.read();
  }

  ngOnChanges(changes: SimpleChanges): void {
    // A list drawn anew reads on init.
    if (changes['again'] && !changes['again'].firstChange) {
      this.retry();
    }
  }

  /** Reads the list again after a failed load. */
  retry(): void {
    this.stale.set(false);
    this.need.set('loading');
    void this.read();
  }

  private async read(): Promise<void> {
    this.moved.seen(this.encounter()?.revision ?? 0);
    try {
      const res = await this.ask();
      this.result.set(res);
      this.moved.forget();
      this.options.set(res);
      const aim = this.aim();
      if (this.keep()) {
        const open = new Set(aim.rows.filter((r) => !r.blocked).map((r) => r.id));
        const target = this.target();
        this.target.set(target !== null && open.has(target) ? target : null);
        if (aim.plan) {
          this.release.set(releaseKept(aim.plan, this.release()));
        }
      } else {
        this.target.set(aim.chosen);
        if (aim.plan) {
          this.release.set(releaseStart(aim.plan, this.readied().targetCombatantId));
        }
      }
      this.plan.set(aim.plan);
      this.need.set(aim.need);
      // A revision that arrived while this read was on its way is read after it.
      this.readAgain(this.encounter()?.revision ?? 0);
    } catch {
      if (!this.result()) {
        this.need.set('failed');
        return;
      }
      this.target.set(null);
      this.release.set(NO_PICK);
      this.stale.set(true);
      this.need.set(this.aim().need);
    }
  }
}
