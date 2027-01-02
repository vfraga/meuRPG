import { create } from '@bufbuild/protobuf';
import { landingAmount } from '../../../../core/combat/amount-ignoring';
import { type Signal, computed, signal } from '@angular/core';

import type { DiceMode, DicePreference } from '../../../../../gen/meurpg/campaigns/v1/campaigns_pb';
import {
  AttackOutcome,
  type AttackRoll,
  type CombatantState,
  type Encounter,
  EncounterStatus,
  type PendingDamage,
  PendingDamageStatus,
  ReadiedKind,
  type SpellCast,
} from '../../../../../gen/meurpg/play/v1/combat_pb';
import { AttackSchema } from '../../../../../gen/meurpg/rules/v1/rules_pb';
import {
  awaitsReaction,
  openPendingDamages,
  stageAfterRoll,
  waitsForSomething,
} from '../../../../core/combat/attack-flow';
import { castConditions, withCondition } from '../../../../core/combat/cast-conditions';
import { castRows, effectSentence } from '../../../../core/combat/cast-flow';
import { awaitedLine } from '../../../../core/combat/reaction-master';
import type { CombatClient } from '../../../../core/combat/combat-client';
import type { CombatState } from '../../../../core/combat/combat-state';
import { isPlayer } from '../../../../core/combat/combat-view';
import { initialPicks } from '../../../../core/combat/damage-parts';
import { poolRollText } from '../../../../core/combat/hp-effects';
import { d20Formula } from '../../../../core/combat/roll-mode';
import type { RollAnimator } from '../../../../shared/roll-overlay/roll-animator';
import { CastDamage } from '../cast-sheet/cast-damage';
import { nextRollOf } from '../cast-sheet/cast-result-view';
import { AttackDamage } from '../attack-sheet/attack-damage';
import { AttackState } from '../attack-sheet/attack-state';
import { DamageRolls } from '../attack-sheet/damage-rolls';
import { outcomeOf, rollRefusal } from '../attack-sheet/attack-sheet-view';
import { followReaction } from '../attack-sheet/follow-reaction';

/** What the release of a readied action rolled, as `AnswerReaction` answers it (#938). */
export interface ReleaseRolled {
  readonly attackRoll: AttackRoll | undefined;
  readonly pendingDamage: PendingDamage | undefined;
  readonly cast: SpellCast | undefined;
  /** The damages still to roll of a cast whose result came after the answer (held for reactions): only they can be had. */
  readonly castResume?: readonly PendingDamage[];
}

/** What the result of a release is made from. */
export interface ReleaseResultInput {
  readonly campaignId: string;
  readonly encounterId: string;
  readonly round: number;
  /** The readier. */
  readonly attackerId: string;
  /** The key and the name of the held attack or spell. */
  readonly actionKey: string;
  readonly name: string;
  readonly targetLabel: string;
  readonly rolled: ReleaseRolled;
  /** The page's combat before the use was sent: a player's new conditions are read against it. */
  readonly before?: Encounter | null;
  readonly master?: boolean;
  readonly kind: ReadiedKind | undefined;
  readonly diceMode: DiceMode;
  readonly preference: DicePreference;
  readonly state: CombatState;
  readonly canApp: boolean;
  readonly api: Pick<CombatClient, 'attacks' | 'moves'>;
  readonly animator: Pick<RollAnimator, 'play'>;
}

const missedAll = (cast: SpellCast | undefined) =>
  !!cast?.targets.length && cast.targets.every((t) => t.outcome === AttackOutcome.MISS);

/** The damages that are still the readier's to roll: the ones that wait, but not one rolled that only waits for the master. */
export function stillToRoll(pendings: readonly PendingDamage[]): PendingDamage[] {
  return openPendingDamages(pendings).filter((p) => p.status !== PendingDamageStatus.ROLLED);
}

function conditionsOf(input: ReleaseResultInput): ReadonlyMap<string, string> {
  const { cast } = input.rolled;
  const now = input.state.encounter();
  return cast && now
    ? castConditions(cast, input.before ?? null, now, input.attackerId, !!input.master)
    : new Map();
}

const onlyDamages = (r: ReleaseRolled) => !r.cast && !r.attackRoll && !!r.castResume?.length;

/**
 * What the window of a readied action shows once its answer rolled something (#938, boards 938-04 and 938-06): the done steps of the
 * attack sheet ("Alvo", "Rolar" with its pill) and, for a hit, the damage it asks right there with the attack sheet's own damage step,
 * rolled with `RollDamage` on the pending damage the hit opened; or the cast of a pool spell with the cast sheet's own result. The
 * attack sheet's state and damage parts are reused as they are: this only builds them from the answer, which is what the sheet that
 * made the attack would have had in hand.
 */
export class ReleaseResult {
  readonly state: AttackState;
  readonly damage: AttackDamage;
  readonly rolls: DamageRolls;
  /** The held attack or spell, beside the target. */
  readonly actionName: string;
  readonly cast: SpellCast | undefined;
  /** The damage a cast left to roll, rolled one ray at a time with the cast sheet's own piece. */
  readonly castDamage: CastDamage;
  readonly targetLabel: Signal<string>;
  /** A roll with no outcome yet is neither a hit nor a miss. */
  readonly unsettled = computed(() => this.state.roll()?.outcome === AttackOutcome.UNSPECIFIED);
  readonly outcome = computed(() =>
    this.unsettled() ? null : outcomeOf(this.state.roll(), false),
  );
  /** Rolled to hit and told: no saving throw alone, no held d20 (#1916). */
  readonly told = computed(() => {
    const aimed = this.cast?.targets.some((t) => t.outcome !== AttackOutcome.UNSPECIFIED);
    return this.state.roll() ? !!this.outcome() : !!aimed || this.input.kind === ReadiedKind.ATTACK;
  });
  readonly d20Formula = computed(() => {
    const d20 = this.state.roll()?.d20;
    return d20 ? d20Formula(d20, true) : '';
  });
  /** The hit's damage waits for the target's reaction (Escudo): it is not a miss. */
  readonly waiting = computed(() => awaitsReaction(this.state.pending()));
  private readonly labels = computed(() => {
    const out = new Map<string, { label: string; state: CombatantState }>();
    for (const c of this.input.state.encounter()?.combatants ?? []) {
      out.set(c.id, { label: c.label, state: c.state });
    }
    return out;
  });
  /** The line of the condition each failed save gave, by combatant id (`castConditions`). */
  private readonly conditions: ReadonlyMap<string, string>;
  readonly castRows = computed(() =>
    this.cast
      ? castRows(this.cast, this.castDamage.pendings(), this.labels()).map((r) =>
          withCondition(r, this.conditions),
        )
      : [],
  );
  readonly nextRoll = computed(() => nextRollOf(this.castDamage.groups(), this.labels()));
  readonly castSentence = computed(() => {
    const e = this.input.state.encounter();
    return this.cast
      ? effectSentence(this.cast, this.labels(), (id) => {
          const c = e?.combatants.find((x) => x.id === id);
          return !!c && !isPlayer(c);
        })
      : '';
  });
  /** The cast missed every creature it was aimed at. */
  readonly castMissed: boolean;
  /** Only the damages a held release left are in hand (no roll, no cast): they are listed and asked, one at a time. */
  readonly fromDamages: boolean;
  /** A damage of the cast waits for its target's reaction. */
  readonly castWaits = computed(() =>
    [...this.castDamage.pendings().values()].some(awaitsReaction),
  );
  readonly found = computed(() =>
    [...this.castDamage.pendings().values()].map((p) => {
      const label = this.labels().get(p.targetId)?.label ?? '';
      const rolled =
        p.status === PendingDamageStatus.APPLIED || p.status === PendingDamageStatus.ROLLED;
      return {
        id: p.id,
        line: `${label} · ${this.actionName}${rolled ? `: dano ${landingAmount(p)}` : ''}`,
      };
    }),
  );
  readonly castPool = computed(() => (this.cast?.poolRoll ? poolRollText(this.cast.poolRoll) : ''));

  constructor(private readonly input: ReleaseResultInput) {
    const { rolled } = input;
    this.cast = rolled.cast;
    this.castMissed = missedAll(rolled.cast);
    this.fromDamages = onlyDamages(rolled);
    this.actionName = input.name;
    this.revision = input.state.encounter()?.revision ?? 0;
    this.conditions = conditionsOf(input);
    this.targetLabel = computed(() => input.targetLabel);
    this.state = new AttackState({
      campaignId: input.campaignId,
      encounterId: input.encounterId,
      attackerId: input.attackerId,
      round: input.round,
      attack: create(AttackSchema, { key: input.actionKey, namePt: input.name }),
      targets: [],
      diceMode: input.diceMode,
      preference: input.preference,
      state: input.state,
    });
    this.castDamage = new CastDamage({
      api: input.api,
      campaignId: input.campaignId,
      encounterId: input.encounterId,
      resume: rolled.cast?.pendingDamages ?? rolled.castResume ?? [],
      state: input.state,
      animator: input.animator,
      busy: this.state.busy,
      error: this.state.error,
    });
    this.state.roll.set(rolled.attackRoll ?? null);
    this.state.pending.set(rolled.pendingDamage ?? null);
    this.state.stage.set(
      rolled.attackRoll || rolled.pendingDamage
        ? stageAfterRoll(rolled.attackRoll?.outcome ?? AttackOutcome.HIT, rolled.pendingDamage)
        : 'done',
    );
    // The extras that come marked are the starting choice of the damage.
    this.state.picks.set(initialPicks(rolled.pendingDamage?.parts ?? []));
    this.damage = new AttackDamage(
      this.state,
      input.name,
      input.canApp,
      computed(() => this.outcome()?.crit),
      this.targetLabel,
    );
    this.rolls = new DamageRolls(this.state, this.damage, {
      api: input.api,
      animator: input.animator,
      fail: (err) => this.state.error.set(rollRefusal(err).message),
    });
  }

  /** The damage owed went away (rolled by the master, the combat over, the attack undone): nothing to ask, and no miss. */
  readonly gone = signal(false);
  /** The combat's revision when the result came: only a later one can take the damage away. */
  private readonly revision: number;

  /** What the combat changed since the result: a hit that waited for a reaction, or a damage owed that is no more. */
  async follow(): Promise<void> {
    if (this.waiting()) {
      return followReaction(this.state, this.input.api);
    }
    const e = this.input.state.encounter();
    const tracks = this.asksDamage() || this.castWaits();
    if (!tracks || this.state.busy() || e?.revision === this.revision) {
      return;
    }
    if (!e || e.status !== EncounterStatus.ACTIVE) {
      return this.settle([]);
    }
    return this.state.reread.read(
      () =>
        this.input.api.moves.turnOptions(
          this.input.campaignId,
          this.input.encounterId,
          this.input.attackerId,
        ),
      (res) => this.settle(res.pendingDamages),
    );
  }

  /** Who is waited for, while a hit or a cast waits. */
  awaited(master: boolean): string {
    return awaitedLine(this.input.state.encounter(), master);
  }

  /** The damages still to roll, as the server has them now: one rolled (it waits for the master) or gone is no longer owed, one
   * that waited for a reaction is asked once it is open. */
  private settle(pendings: readonly PendingDamage[]): void {
    const open = new Map(stillToRoll(pendings).map((p) => [p.id, p]));
    const next = new Map(this.castDamage.pendings());
    let lost = false;
    let changed = false;
    for (const p of next.values()) {
      if (!waitsForSomething(p) || p.status === PendingDamageStatus.ROLLED) {
        continue;
      }
      const now = open.get(p.id);
      if (!now) {
        next.delete(p.id);
        lost = true;
      } else if (now.status !== p.status) {
        next.set(p.id, now);
        changed = true;
      }
    }
    if (lost || changed) {
      this.castDamage.pendings.set(next);
    }
    if (lost) {
      this.gone.set(!this.castDamage.owed() && !this.castWaits());
    }
    const p = this.state.pending();
    if (this.state.stage() === 'damage' && p && !open.has(p.id)) {
      this.state.pending.set(null);
      this.state.stage.set('done');
      this.gone.set(true);
    }
  }

  /** The hit asks its damage right here. */
  readonly asksDamage = computed(
    () => this.castDamage.owed() || (this.state.stage() === 'damage' && !!this.damage.dice()),
  );
  /** Nothing more to roll: a miss, a damage rolled, a hit waiting for a reaction or a cast. */
  readonly finished = computed(() => !this.asksDamage());
}
