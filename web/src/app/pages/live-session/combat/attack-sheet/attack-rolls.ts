import type { DamageFigureKind } from '../../../../../gen/meurpg/rules/v1/rules_pb';
import { computed, signal } from '@angular/core';

import {
  AttackOutcome,
  type AttackRoll,
  type HeldRollOffer,
  type ManeuverDieOption,
  type PendingDamage,
} from '../../../../../gen/meurpg/play/v1/combat_pb';
import type { AnswerHeldRollResponse } from '../../../../../gen/meurpg/play/v1/resources_pb';
import { EffectRollKind } from '../../../../../gen/meurpg/play/v1/lasting_effects_pb';
import type {
  Attack,
  PowerAttackOption,
  RollDie,
} from '../../../../../gen/meurpg/rules/v1/rules_pb';
import {
  awaitsReaction,
  openPendingDamages,
  stageAfterRoll,
  stageOfAnswer,
} from '../../../../core/combat/attack-flow';
import type { CombatClient } from '../../../../core/combat/combat-client';
import { attackResult } from '../../../../core/combat/combat-client-wire';
import type {
  AttackDie,
  AttackEffects,
  DamageDie,
  ModeChoice,
  PairDie,
} from '../../../../core/combat/combat-client-types';
import { type TypedEntry, typedEntries } from '../../../../core/combat/typed-fields';
import { ExtraDiceState } from '../../../../core/effects/extra-dice-state';
import { ActionKey } from '../../../../core/connect/idempotency';
import type { FavorSpend } from '../../../../core/play/favor-spend';
import type { HeldRollController } from '../../../../core/held-rolls/held-roll-controller';
import { type HeldAnswer, asksLucky } from '../../../../core/held-rolls/held-roll-offer';
import { dieFields, genericDieFields, rollDiceOf } from '../../../../core/effects/effects';
import { poolShortMessage, tradesOf } from '../../../../core/combat/power-attack-trade';
import { resourceBlocked } from '../../../../core/resources/resources-errors';
import { ResourceBlockedReason } from '../../../../../gen/meurpg/play/v1/resources_pb';
import { rerollShow } from '../../../../shared/held-roll-prompt/held-roll-shows';
import { combatSubject, RULE_CANCELLED } from '../../../../core/combat/rule-warning';
import type { MasterWarning } from '../../../../shared/rule-warning/master-warning';
import {
  type RollAnimator,
  type RollShow,
  withDuplicates,
} from '../../../../shared/roll-overlay/roll-animator';
import { runBusy } from '../../../../shared/sheet/run-busy';
import { DUPLICATE_REFUSAL, isDuplicateRefusal } from '../../../../core/combat/duplicates';
import { type DuplicatesState, targetsNow } from '../duplicates/duplicates-state';
import type { AttackDamage } from './attack-damage';
import {
  EFFECT_DIE_FACES,
  attackShow,
  damageShow,
  extraDiceProblem,
  inspirationShow,
  rollRefusal,
} from './attack-sheet-view';
import type { AttackState } from './attack-state';
import type { PowerTrade } from './power-trade';

/** The figure among what rides on the roll, only when there is one. */
const figureOf = (figure: DamageFigureKind | undefined) => (figure === undefined ? {} : { figure });

/** The requests of the sheet that roll: the d20, the damage, and the follow-up of a hit that waited for a reaction.
 * Plain class the attack sheet builds. */
export class AttackRolls {
  /** The d4 the effects add (Bênção, Perdição) and the table die ticked (always the last), typed when the roll is from physical dice. */
  private readonly extra = new ExtraDiceState();
  /** The d4 the effects on the attacker add to the roll, typed when the roll is from physical dice. */
  readonly extraFields = this.extra.asked;
  /** What the sheet asks the player to type: the effects' d4, then the table die ticked. */
  readonly typedFields = this.extra.fields;
  readonly extraFaces = this.extra.faces;
  /** The table die ticked (Golpe Certeiro): `null` for none. */
  readonly maneuver = this.extra.maneuver;
  /** The weapon-attack table dice with the uses left; read again when a roll finds none left. */
  readonly maneuverDice = signal<readonly ManeuverDieOption[]>([]);
  /** The same by key, for the offer. */
  readonly maneuverUses = computed(() =>
    Object.fromEntries(
      this.maneuverDice().flatMap((o) =>
        o.die
          ? [
              [
                o.die.key,
                { resource: o.die.resource, left: o.usesLeft, resourceNamePt: o.resourceNamePt },
              ],
            ]
          : [],
      ),
    ),
  );
  /** One key per attack roll (target and die): the same values again are a retry, others a new attack. */
  private readonly attackKeys = new ActionKey();
  /** One key per damage roll: the same die again is a retry, another die (typed after an app roll was lost) is a new request. */
  private readonly damageKeys = new ActionKey();

  constructor(
    private readonly s: AttackState,
    private readonly damage: AttackDamage,
    private readonly question: HeldRollController,
    private readonly host: {
      readonly api: CombatClient;
      readonly animator: Pick<RollAnimator, 'play'>;
      /** The catch of the master's warning. */
      readonly warning: MasterWarning;
      readonly attack: Attack;
      readonly name: string;
      readonly modeChoice: () => ModeChoice | undefined;
      /** The damage figure chosen; `undefined` for an attack with none to choose. */
      readonly figure?: () => DamageFigureKind | undefined;
      /** The power attack trade ticked on this roll. */
      readonly trade: PowerTrade;
      /** The box of the master's Inspiração: ticked, the roll spends it and sends no mode of its own. */
      readonly fav?: FavorSpend;
      /** The duplicates' d20 of the target (Reflexos). */
      readonly duplicates?: DuplicatesState;
    },
  ) {
    this.maneuverDice.set(s.data.maneuverDice ?? []);
    this.extraFields.set(
      dieFields(
        rollDiceOf(
          s.data.state.encounter()?.combatants.find((c) => c.id === s.data.attackerId)?.effects,
          EffectRollKind.ATTACK,
        ),
      ),
    );
  }

  async rollAttack(die: AttackDie | PairDie): Promise<void> {
    const id = this.s.targetId();
    if (id === null || this.s.busy()) {
      return;
    }
    const extra = this.typedExtra(die);
    const maneuverKey = this.extra.maneuverKey();
    const trade = this.host.trade.picked();
    const dup = this.typedDuplicate(die);
    if (extra === null || dup === null) {
      return;
    }
    const { data } = this.s;
    await runBusy(
      this.s.busy,
      this.s.error,
      async () => {
        const spend = this.host.fav?.spend() ?? false;
        const mode = spend ? undefined : this.host.modeChoice();
        const key = this.attackKeys.keyFor({
          id,
          die,
          mode,
          extra,
          spend: data.useExtraAction,
          maneuver: maneuverKey,
          power: trade?.key ?? '',
          favor: spend,
          figure: this.host.figure?.(),
          dup,
        });
        const res = await this.host.warning.send(
          () =>
            combatSubject(data.state.encounter(), data.attackerId, this.host.name, {
              targets: data.targets,
            }),
          key,
          (confirmedRules, sendKey) =>
            this.host.api.attacks.rollAttack(
              data.campaignId,
              data.encounterId,
              data.attackerId,
              this.host.attack.key,
              id,
              die,
              sendKey,
              data.asReaction ?? false,
              data.opportunity?.offerId ?? '',
              mode,
              data.catchWindowId ?? '',
              {
                ...this.effectsOf(extra, maneuverKey, trade, spend),
                ...(dup ? { duplicateD20Face: dup } : {}),
                confirmedRules,
              },
            ),
        );
        if (res === RULE_CANCELLED) {
          return;
        }
        this.host.duplicates?.succeeded(id);
        data.state.apply(res.encounter);
        this.host.trade.made.set(trade ?? null);
        // The roll is made (or held for a question): the Inspiração is spent, so the box unticks and who has it is read again.
        this.host.fav?.spent();
        this.settle(res);
        this.play(attackShow(this.host.name, res));
      },
      (err) => this.fail(err),
    );
  }

  /** What rides on the attack besides the d20: the effects' dice, the table die, the power attack trade and the Inspiração. */
  private effectsOf(
    extra: readonly number[],
    maneuverKey: string,
    trade: ReturnType<PowerTrade['picked']>,
    spend: boolean,
  ): AttackEffects {
    const { data } = this.s;
    return {
      extraDieFaces: extra,
      useExtraAction: data.useExtraAction ?? false,
      ...(maneuverKey ? { maneuverKey } : {}),
      ...(trade ? { powerAttackKey: trade.key } : {}),
      legendaryOption: data.legendary?.option ?? '',
      ...(spend ? { spendFavor: true } : {}),
      ...figureOf(this.host.figure?.()),
    };
  }

  async rollDamage(
    die: DamageDie | { readonly parts: true },
    typedParts?: readonly TypedEntry[],
  ): Promise<void> {
    const p = this.s.pending();
    if (!p || this.s.busy()) {
      return;
    }
    const { data } = this.s;
    await runBusy(
      this.s.busy,
      this.s.error,
      async () => {
        // With parts the answer is the whole choice, the extras marked (even none) and the sums typed.
        const choice =
          this.damage.parts().length > 0
            ? { extras: this.s.picks(), ...(typedParts ? { typedParts } : {}) }
            : undefined;
        const res = await this.host.api.attacks.rollDamage(
          data.campaignId,
          data.encounterId,
          p.id,
          die,
          this.damageKeys.keyFor({ die, choice }),
          choice,
        );
        data.state.apply(res.encounter);
        this.s.damage.set(res.pending);
        this.play(damageShow(res.pending));
        this.s.typing.set(false);
        this.s.stage.set('done');
      },
      (err) => this.fail(err),
    );
  }

  /** The sums typed for each damage type (or part that needs its own key), in the order of the fields. */
  rollDamageParts(sums: number[]): Promise<void> {
    return this.rollDamage({ parts: true }, typedEntries(this.damage.typed(), sums));
  }

  /** What a roll answered: the result and, for a hit, the damage; or, for a held roll, the d20 and its question (Lucky
   * about a 1 first, then the Bardic Inspiration die): no result is told before the answer. */
  settle(res: {
    readonly roll: AttackRoll;
    readonly pending: PendingDamage | undefined;
    readonly held?: HeldRollOffer;
  }): void {
    this.s.roll.set(res.roll);
    this.s.pending.set(res.pending ?? null);
    this.question.ask(res.held);
    if (res.held) {
      this.s.data.onHeld?.(res.held.holdId);
    }
    this.s.typing.set(false);
    this.s.stage.set(stageOfAnswer(res));
  }

  /** The answer to the question of the held roll: the attack the path brought, resolved or still held for the next
   * question on the new roll; the d20 or the die the app rolled tumbles. */
  answered(res: AnswerHeldRollResponse, done: { readonly answer: HeldAnswer }): void {
    if (res.result.case !== 'attack') {
      throw new Error('AnswerHeldRoll answered without its attack');
    }
    const attack = attackResult(res.result.value);
    this.s.data.state.apply(attack.encounter);
    this.settle(attack);
    const { answer } = done;
    const show =
      answer.kind === 'die'
        ? inspirationShow(attack.roll, answer.use, answer.roll)
        : rerollShow(attack.roll.d20, answer.kind === 'stroke' ? null : answer.roll);
    // The duplicates' d20 comes with the answer that resolves the roll, never with the question.
    this.play(withDuplicates(show, [attack.roll.duplicateRoll]));
  }

  /** A roll a reaction window held is now a question of the combat: the sheet that waited for the window asks it. */
  askAfterWindow(held: HeldRollOffer | undefined): void {
    if (!held) {
      return;
    }
    this.question.ask(held);
    this.s.data.onHeld?.(held.holdId);
    this.s.stage.set(asksLucky(held) ? 'lucky' : 'inspire');
  }

  /** Reads the attacker's pending damages again: the hit that waited for a reaction is now a damage to roll, or gone
   * (the reaction stopped it: a miss). The player learns only that: never the armor class or the NPC's numbers (RN-10). */
  async followReaction(): Promise<void> {
    const s = this.s;
    const waiting = s.pending();
    if (!waiting) {
      return;
    }
    try {
      const res = await this.host.api.moves.turnOptions(
        s.data.campaignId,
        s.data.encounterId,
        s.data.attackerId,
      );
      const now = openPendingDamages(res.pendingDamages).find((p) => p.id === waiting.id);
      if (s.pending()?.id !== waiting.id || awaitsReaction(now)) {
        return;
      }
      if (now) {
        s.pending.set(now);
        s.stage.set(stageAfterRoll(s.roll()?.outcome ?? AttackOutcome.HIT, now));
        return;
      }
      const r = s.roll();
      if (r) {
        // A protobuf-es message is a plain object: the same roll, now a miss.
        s.roll.set({ ...r, outcome: AttackOutcome.MISS });
      }
      s.pending.set(null);
      s.stage.set('done');
    } catch {
      // The sheet keeps what it shows; the next change of the combat asks again.
    }
  }

  private play(show: RollShow | null): void {
    if (show) {
      this.host.animator.play(show);
    }
  }

  /** "Usar <dado>": the die ticked joins the roll; none ticked leaves it as it is. */
  useDie(key: string): void {
    this.s.poolNotice.set('');
    this.extra.maneuver.set(this.maneuverDice().find((o) => o.die?.key === key)?.die ?? null);
  }

  private fail(err: unknown): void {
    if (isDuplicateRefusal(err)) {
      void this.askDuplicates(err);
      return;
    }
    const refused = this.host.fav?.refused(err);
    if (refused !== null && refused !== undefined) {
      this.s.error.set(refused);
      return;
    }
    this.s.poolNotice.set('');
    const die = this.extra.maneuver();
    const trade = this.host.trade.picked();
    const noUses = resourceBlocked(err)?.reason === ResourceBlockedReason.NO_USES_LEFT;
    if (trade && noUses) {
      void this.explainNoUses(die, trade);
      return;
    }
    if (die && noUses) {
      // The sheet was older than the table: nothing was spent; the offer shows the uses as they are now.
      const pool = this.maneuverDice().find((o) => o.die?.key === die.key)?.resourceNamePt;
      this.extra.maneuver.set(null);
      this.s.error.set(`${die.namePt}: não há usos de ${pool || die.resource}. Nada foi gasto.`);
      void this.refreshUses();
      return;
    }
    const refusal = rollRefusal(err);
    if (refusal.more > 0) {
      this.extraFields.set(genericDieFields(refusal.more, EFFECT_DIE_FACES));
    }
    this.s.error.set(refusal.message);
  }

  /** The screen was older than the combat: the target has duplicates. Nothing was spent; the field appears, the number
   * typed stays, and the target's row is read again for the notice. */
  private async askDuplicates(err: unknown): Promise<void> {
    const { data } = this.s;
    this.s.error.set(DUPLICATE_REFUSAL);
    await this.host.duplicates?.refuse(err, this.s.targetId() ?? '', () =>
      targetsNow(this.host.api, data, { attackKey: this.host.attack.key }),
    );
  }

  /** The duplicates' d20 typed: 0 when the roll asks none, `null` while it is missing (the sheet says so). */
  private typedDuplicate(die: AttackDie | PairDie): number | null {
    const dups = this.host.duplicates;
    const face = dups ? dups.take(!('inApp' in die)) : 0;
    if (face === null) {
      this.s.error.set(DUPLICATE_REFUSAL);
    }
    return face;
  }

  /** The roll was refused for want of uses with a trade ticked: read the uses again and say what is short. Two things that
   * spend one pool, with a use left for one, ask to take one check off and keep both ticked; a trade that has none is
   * taken off and listed as the server lists it. Nothing was spent in either case. */
  private async explainNoUses(die: RollDie | null, trade: PowerAttackOption): Promise<void> {
    await this.refreshUses();
    const listed = this.host.trade.options().find((o) => o.key === trade.key);
    const dieLeft = this.maneuverDice().find((o) => o.die?.key === die?.key)?.usesLeft ?? 0;
    if (die && !listed?.disabled && dieLeft > 0) {
      const pool = this.maneuverDice().find((o) => o.die?.key === die.key)?.resourceNamePt ?? '';
      // The trade's own read of the pool is the one the roll was refused on; the die's is the fallback.
      this.s.poolNotice.set(
        poolShortMessage(
          listed?.resourceNamePt || pool,
          listed?.resourceNamePt ? listed.usesLeft : dieLeft,
        ),
      );
      return;
    }
    this.host.trade.pickedKey.set('');
    this.s.error.set(`${trade.name}: não há usos. Nada foi gasto.`);
  }

  /** Reads the attacker's table dice and the trades of the weapon again, so the offers say how many uses are left. */
  private async refreshUses(): Promise<void> {
    const { data } = this.s;
    try {
      const res = await this.host.api.moves.turnOptions(
        data.campaignId,
        data.encounterId,
        data.attackerId,
      );
      this.maneuverDice.set(res.maneuverDice);
      const option = res.options?.attacks.find((a) => a.attack?.key === this.host.attack.key);
      if (option) {
        this.host.trade.options.set(tradesOf(option));
      }
    } catch {
      // The offer keeps what it shows; the roll without the die still works.
    }
  }

  /** The faces of the d4 typed for a roll from physical dice; none for the app's dice, `null` while one is missing (the sheet says so). */
  private typedExtra(die: AttackDie | PairDie): readonly number[] | null {
    const fields = this.typedFields();
    if ('inApp' in die || fields.length === 0) {
      return [];
    }
    const problem = extraDiceProblem(fields, this.extraFaces());
    if (problem) {
      this.s.error.set(problem);
      return null;
    }
    return this.extraFaces() as readonly number[];
  }
}
