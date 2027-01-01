import { sided, targetSide } from '../../../../core/combat/target-side';
import {
  ChangeDetectionStrategy,
  Component,
  computed,
  ElementRef,
  effect,
  inject,
  input,
  linkedSignal,
  output,
  signal,
  untracked,
  viewChild,
} from '@angular/core';
import { MatButtonModule } from '@angular/material/button';
import { MatIconModule } from '@angular/material/icon';

import {
  AreaPlacement,
  type Combatant,
  type CreatureActionTargets,
  type Encounter,
  type PendingDamage,
} from '../../../../../gen/meurpg/play/v1/combat_pb';
import {
  type Creature,
  type CreatureAction,
  SpellSaveSuccess,
  type TurnOptions,
} from '../../../../../gen/meurpg/rules/v1/rules_pb';
import { isFallen, isHostile, targetOrder } from '../../../../core/combat/attack-flow';
import { CombatUndone } from '../../../../core/combat/combat-undone';
import { CombatClient } from '../../../../core/combat/combat-client';
import { combatErrorMessage } from '../../../../core/combat/combat-errors';
import type { CombatState } from '../../../../core/combat/combat-state';
import { downWord } from '../../../../core/combat/combat-view';
import {
  actionLines,
  actionName,
  areaPlacementOf,
  asksSave,
  classNote,
  limitView,
  resultNotes,
  showsText,
  usableActions,
  targetLines,
  usageText,
} from '../../../../core/combat/creature-action';
import { textSource } from '../../../../core/creatures/creature-format';
import { joinDots } from '../../../../core/format/text';
import { ActionTargetRows } from './action-target-rows';
import { squeezedLabel } from '../../../../core/combat/squeezed-label';
import type { CreatureActionOutcome } from '../area-cast/master-creature-area';
import { PendingDamages } from './pending-damages';
import { freeStep } from './multiattack';
import { coverNoteOf, distanceText } from './npc-card-view';
import { combatSubject, RULE_CANCELLED } from '../../../../core/combat/rule-warning';
import { MasterWarning } from '../../../../shared/rule-warning/master-warning';

/** "Usar" on an action placed on the map: the page opens the picker and answers with what the action did (or `null`: nothing was used). */
export interface CreatureAreaRequest {
  readonly action: CreatureAction;
  readonly placement: AreaPlacement;
  readonly done: (outcome: CreatureActionOutcome | null) => void;
}

/**
 * The actions of the NPC's stat block that are no attack roll (W7-M): a breath weapon, a gaze, a presence, or an action with
 * no roll. Each shows what the app reads of it in Portuguese (the saving throw and its DC, the damage, the area, the
 * condition) and, when the text says more than the app computes, the SRD text as a reminder. "Usar" has the server roll each
 * target's save; on a map an action with a shape asks the master where to place it, in a theatre combat the master names the
 * targets. The result stays under the list, and the damage it opened is applied right there (`PendingDamages`).
 */
@Component({
  changeDetection: ChangeDetectionStrategy.OnPush,
  selector: 'app-creature-actions',
  imports: [ActionTargetRows, MatButtonModule, MatIconModule, PendingDamages],
  templateUrl: './creature-actions.html',
  styleUrl: './creature-actions.scss',
})
export class CreatureActions {
  private readonly api = inject(CombatClient);

  readonly campaignId = input.required<string>();
  readonly encounter = input.required<Encounter>();
  readonly subject = input.required<Combatant>();
  readonly state = input.required<CombatState>();
  /** The NPC's stat block (`null` until read): its actions with a saving throw or no roll are listed. */
  readonly creature = input<Creature | null>(null);
  /** The damage waiting for the master, from the turn's options: the part the last use opened shows under its result. */
  readonly pendings = input<readonly PendingDamage[]>([]);
  /** Where the stat block is: `loading` shows a skeleton, `failed` the notice with "Tentar de novo". */
  readonly blockState = input<'idle' | 'loading' | 'failed' | 'ready'>('ready');
  /** "Tentar de novo" on the stat block that could not be read. */
  readonly retry = output<void>();
  private readonly title = viewChild<ElementRef<HTMLElement>>('title');
  /** The combat has no map: the master names the targets, even for an area. */
  readonly theatre = input(false);
  /** Who each action that has a distance can pick, from the turn's options: the ones beyond it are `too_far`. */
  readonly targetLists = input<readonly CreatureActionTargets[] | undefined>(undefined);
  /** The turn's options, for what took the action (a step of a Multiattack is no rule broken). */
  readonly turn = input<TurnOptions | undefined>(undefined);
  /** The page's own call (the turn passing) is in flight, or the turn's options are being read. */
  readonly turnBusy = input(false);

  /** The ids of the damage the last use opened (none once the turn moves on): the card leaves it out of its own list. */
  readonly damageOpened = output<readonly string[]>();
  /** "Usar" on an action with a shape on a map. */
  readonly pickArea = output<CreatureAreaRequest>();
  /** The damage was applied or discarded under the result. */
  readonly settledNote = output<void>();

  protected readonly actions = computed(() => usableActions(this.creature()?.actions));
  private readonly undone = inject(CombatUndone);
  private readonly warning = inject(MasterWarning);
  /** What the last use did: its result stays under the list until the turn changes or the use is undone. */
  protected readonly outcome = signal<CreatureActionOutcome | null>(null);
  /** The actions used here this turn, one entry a use. */
  private readonly used = signal<readonly string[]>([]);
  protected readonly busy = signal(false);
  protected readonly error = signal('');
  /** The creatures the actions that name targets go to: the hostile ones to start with, the master changes them. */
  protected readonly chosen = signal<ReadonlySet<string>>(new Set());
  private pickedByHand = false;
  /** The master's own picks of the actions with a list of their own, by action key. */
  private readonly picks = signal<ReadonlyMap<string, ReadonlySet<string>>>(new Map());
  /** What the master ticked or unticked in the shared rows before the list of an action came, by action key and combatant. */
  private readonly early = signal<ReadonlyMap<string, boolean>>(new Map());

  /** Everyone who can be named but the creature itself. The shared rows are of actions that ask a save: they harm. */
  protected readonly candidates = computed(() =>
    targetOrder(this.encounter().combatants, this.subject().id, true),
  );
  /** Who the boxes start ticked on: the hostile ones that stand. */
  private readonly foes = computed(() =>
    this.candidates()
      .filter((c) => isHostile(this.subject().side, c.side) && !isFallen(c))
      .map((c) => c.id),
  );
  protected readonly labels = computed(
    () => new Map(this.encounter().combatants.map((c) => [c.id, c.label])),
  );
  /** Some action with no list of its own needs the master to name targets: the rows they share. */
  protected readonly needsTargets = computed(() =>
    this.actions().some((a) => this.takesTargets(a) && !this.listOf(a)),
  );
  /** The rows the actions with no list of their own share. */
  protected readonly sharedRows = computed(() =>
    this.told(
      this.candidates().map((c) => ({
        id: c.id,
        label: c.label,
        note: downWord(c),
        far: false,
        checked: this.chosen().has(c.id),
        squeezed: squeezedLabel(c.effectLabels),
      })),
    ),
  );

  /** The rows with the acting creature's own side last, under its heading. */
  private told<T extends { readonly id: string }>(rows: readonly T[]) {
    const ids = rows.map((r) => r.id);
    const all = this.encounter().combatants;
    return sided(rows, targetSide(all, this.subject().id, ids, true, true));
  }
  protected readonly targetsTitle = computed(() =>
    this.theatre() ? 'Quem a ação atinge (você decide quem está ao alcance)' : 'Quem a ação atinge',
  );
  /** The creature keeps what it spent after the combat (a persistent NPC's uses a day or rest action). */
  protected readonly keeps = computed(() => this.subject().limitedActions.some((l) => l.kept));
  protected readonly spent = computed(() => this.subject().actionUsed);
  protected readonly cards = computed(() =>
    this.actions().map((a) => ({
      action: a,
      name: actionName(a),
      lines: actionLines(a),
      note: classNote(a),
      text: showsText(a) ? a.text : '',
      table: textSource(a.key) === 'table',
      usage: usageText(a.usage),
      limit: this.limitOf(a),
      why: this.whyNot(a),
      rows: this.rowsOf(a),
      // A spent action is a rule the master may go past: the button stays on and says so (`gavel`).
      warn: this.warnOf(a),
    })),
  );
  protected readonly shown = computed(() => {
    const o = this.outcome();
    if (!o) {
      return null;
    }
    const half = o.action.save?.onSuccess === SpellSaveSuccess.HALF;
    const ids = new Set(o.result.pendingDamages.map((p) => p.id));
    return {
      name: actionName(o.action),
      reminder: o.result.reminder,
      lines: targetLines(o.result, this.labels(), half),
      notes: resultNotes(o.result),
      pendings: this.pendings().filter((p) => ids.has(p.id)),
    };
  });

  constructor() {
    // Read as they come, so that none is missed before its action is spent.
    effect(() => this.lists());
    // The targets start on the standing hostile creatures until the master picks his own.
    let fallen: readonly Combatant[] = [];
    effect(() => {
      const ids = this.foes();
      untracked(() => {
        const down = this.candidates().filter(isFallen);
        const fell = down.filter((c) => !fallen.some((b) => b.id === c.id));
        fallen = down;
        if (this.pickedByHand) {
          // Keep his picks, drop who left the list and who has fallen since.
          const alive = new Set(this.candidates().map((c) => c.id));
          fell.forEach((c) => alive.delete(c.id));
          this.chosen.update((s) => new Set([...s].filter((id) => alive.has(id))));
          return;
        }
        this.chosen.set(new Set(ids));
      });
    });
    // A result belongs to its turn: a new creature or round starts clean, and "Desfazer última ação" takes it back.
    let turnOf = '';
    let undoneSeen = this.undone.count();
    effect(() => {
      const turn = `${this.subject().id}:${this.encounter().round}`;
      const undone = this.undone.count();
      if (turn !== turnOf || undone !== undoneSeen) {
        const newTurn = turn !== turnOf;
        turnOf = turn;
        undoneSeen = undone;
        untracked(() => {
          if (newTurn) {
            this.pickedByHand = false;
            this.picks.set(new Map());
            this.early.set(new Map());
          }
          this.error.set('');
          this.outcome.set(null);
          this.used.set([]);
        });
      }
    });
    effect(() => {
      const ids = this.outcome()?.result.pendingDamages.map((p) => p.id) ?? [];
      this.damageOpened.emit(ids);
    });
  }

  /** An action whose targets the master names: one with a save that has no shape on a map. */
  protected takesTargets(a: CreatureAction): boolean {
    if (!asksSave(a)) {
      return false;
    }
    return this.theatre() || areaPlacementOf(a) === null;
  }

  /** The last list each creature's action was sent: the server sends none for one that is spent or recharging. */
  private readonly lists = linkedSignal<
    { id: string; lists: readonly CreatureActionTargets[] },
    ReadonlyMap<string, CreatureActionTargets>
  >({
    source: () => ({ id: this.subject().id, lists: this.targetLists() ?? [] }),
    computation: ({ id, lists }, previous) =>
      new Map([
        ...(previous?.value ?? []),
        ...lists.map((l) => [`${id}:${l.actionKey}`, l] as const),
      ]),
  });

  /** The list of an action that picks its targets within a distance, or `null`. A spent one keeps the last it had. */
  private listOf(a: CreatureAction) {
    if (!this.takesTargets(a)) {
      return null;
    }
    const sent = this.targetLists()?.find((l) => l.actionKey === a.key);
    const kept = this.limitOf(a).why
      ? this.lists().get(`${this.subject().id}:${a.key}`)
      : undefined;
    return (sent ?? kept)?.targets ?? null;
  }

  /** Who the action goes to: with a list, the hostile ones within the distance until the master picks his own. */
  private chosenFor(a: CreatureAction): ReadonlySet<string> {
    const list = this.listOf(a);
    if (!list) {
      return this.chosen();
    }
    const picked = this.picks().get(a.key);
    const foes = new Set(this.foes());
    return new Set(
      list
        .filter((t) =>
          picked
            ? picked.has(t.combatantId)
            : (this.early().get(`${a.key}:${t.combatantId}`) ??
              (!t.tooFar && foes.has(t.combatantId))),
        )
        .map((t) => t.combatantId),
    );
  }

  /** The action's own target rows: the distance, what is too far, and the cover (told, it stops no such action). */
  private rowsOf(a: CreatureAction) {
    const chosen = this.chosenFor(a);
    const rows =
      this.listOf(a)?.map((t) => ({
        id: t.combatantId,
        label: t.label,
        note: `${joinDots([downWord(t), distanceText(t.distanceFt, t.tooFar)].filter(Boolean))}${coverNoteOf(t)}`.replace(
          /^ · /,
          '',
        ),
        far: t.tooFar,
        checked: chosen.has(t.combatantId),
        squeezed: squeezedLabel(
          this.encounter().combatants.find((c) => c.id === t.combatantId)?.effectLabels,
        ),
      })) ?? null;
    return rows && this.told(rows);
  }

  /** "Tentar de novo": the button goes with the error, so the focus moves to the section's heading first and stays there. */
  protected tryAgain(): void {
    this.title()?.nativeElement.focus();
    this.retry.emit();
  }

  /** The actions whose SRD text is open: it is a reminder, folded behind the document icon beside the name. */
  protected readonly textOpen = signal<ReadonlySet<string>>(new Set());

  protected toggleText(key: string): void {
    this.textOpen.update((s) => {
      const next = new Set(s);
      if (!next.delete(key)) {
        next.add(key);
      }
      return next;
    });
  }

  /** One filled dot for each use left, one empty for each spent. */
  protected dotsOf(u: { allowed: number; left: number }): boolean[] {
    return Array.from({ length: u.allowed }, (_, i) => i < u.left);
  }

  /** The state of the action's limit, from the server's copy for the master and the controller (`''` tag and no uses: no limit). */
  private limitOf(a: CreatureAction) {
    const copy = this.subject().limitedActions.find((l) => l.actionKey === a.key);
    return limitView(copy, this.subject().label);
  }

  /** What the server will warn about on "Usar", or `''`. */
  private warnOf(a: CreatureAction): string {
    const times = this.used().filter((key) => key === a.key).length;
    return this.spent() && !freeStep(this.creature(), a.key, this.turn(), times)
      ? 'A ação deste turno já foi usada.'
      : '';
  }

  /** What a use did: its result stays under the list, and it counts against the routine's steps. */
  private record(outcome: CreatureActionOutcome): void {
    this.used.update((keys) => [...keys, outcome.action.key]);
    this.outcome.set(outcome);
  }

  /** Why "Usar" cannot be pressed now, or `''`. */
  private whyNot(a: CreatureAction): string {
    const limit = this.limitOf(a).why;
    if (limit) {
      return limit;
    }
    if (this.takesTargets(a) && this.chosenFor(a).size === 0) {
      return 'Escolha ao menos um alvo.';
    }
    return '';
  }

  /** Ticks or unticks a row: of the action's own list, or of the shared rows. */
  protected toggle(id: string, a?: CreatureAction): void {
    const next = new Set(a ? this.chosenFor(a) : this.chosen());
    if (!next.delete(id)) {
      next.add(id);
    }
    if (a) {
      this.picks.update((m) => new Map(m).set(a.key, next));
      return;
    }
    this.pickedByHand = true;
    this.chosen.set(next);
    const unlisted = this.actions().filter((x) => this.takesTargets(x) && !this.listOf(x));
    this.early.update(
      (m) => new Map([...m, ...unlisted.map((x) => [`${x.key}:${id}`, next.has(id)] as const)]),
    );
  }

  protected async use(a: CreatureAction): Promise<void> {
    if (this.busy() || this.turnBusy() || this.whyNot(a)) {
      return;
    }
    this.error.set('');
    // The turn may move before the answer: it is the creature's that was asked about.
    const actorId = this.subject().id;
    const placement = areaPlacementOf(a);
    if (
      !this.theatre() &&
      asksSave(a) &&
      placement !== null &&
      placement !== AreaPlacement.CASTER
    ) {
      this.busy.set(true);
      this.pickArea.emit({
        action: a,
        placement,
        done: (outcome) => {
          this.busy.set(false);
          if (outcome && this.subject().id === actorId) {
            this.record(outcome);
          }
        },
      });
      return;
    }
    this.busy.set(true);
    // The turn may move while the warning is open: the yes is for the request that was asked about.
    const encounter = this.encounter();
    const targetIds = this.takesTargets(a) ? [...this.chosenFor(a)] : [];
    const base = [this.campaignId(), encounter.id, actorId, a.key, targetIds] as const;
    try {
      const res = await this.warning.send(
        () => combatSubject(encounter, actorId, actionName(a)),
        '',
        (confirmedRules) =>
          confirmedRules
            ? this.api.casts.useCreatureAction(...base, null, confirmedRules)
            : this.api.casts.useCreatureAction(...base),
      );
      if (res === RULE_CANCELLED) {
        return;
      }
      this.state().apply(res.encounter);
      if (this.subject().id === actorId) {
        this.record({ action: a, result: res.result });
      }
    } catch (err) {
      this.error.set(combatErrorMessage(err, 'usar a ação'));
    } finally {
      this.busy.set(false);
    }
  }
}
