import type { Encounter, SpellCast } from '../../../../../gen/meurpg/play/v1/combat_pb';
import { type CombatClient } from '../../../../core/combat/combat-client';
import {
  type AttackDie,
  type PairDie,
  type PoolDie,
  type RayDie,
} from '../../../../core/combat/combat-client-types';
import { castConditions } from '../../../../core/combat/cast-conditions';
import { CastBefore, CastHeld } from '../../../../core/combat/cast-wait';
import { ActionKey, answerLost } from '../../../../core/connect/idempotency';
import { HeldRollAsked } from '../../../../core/held-rolls/held-roll-offer';
import { combatSubject, RULE_CANCELLED } from '../../../../core/combat/rule-warning';
import { releaseRefusal } from '../../../../core/combat/release-text';
import { windowClosedRefusal } from '../../../../core/combat/release-watch';
import type { MasterRule } from '../../../../../gen/meurpg/play/v1/rule_warning_pb';
import { metamagicChoices } from '../../../../core/resources/metamagic';
import type { MasterWarning } from '../../../../shared/rule-warning/master-warning';
import type { RollAnimator } from '../../../../shared/roll-overlay/roll-animator';
import { runBusy } from '../../../../shared/sheet/run-busy';
import { DUPLICATE_REFUSAL, isDuplicateRefusal } from '../../../../core/combat/duplicates';
import type { CastArea } from './cast-area';
import type { CastDuplicates } from './cast-duplicates';
import type { CastChoices } from './cast-choices';
import type { CastDamage } from './cast-damage';
import type { CastMode } from './cast-mode';
import type { CastQuestions } from './cast-questions';
import { castShow, castTargetsOf } from './cast-sheet-view';
import type { CastState } from './cast-state';
import type { CastExtras } from '../../../../core/combat/combat-client-types';
import type { Square } from '../../../../core/combat/combat-grid';

/** The request that casts the spell, and what the sheet does with its answer. Plain class the cast sheet builds. */
export class CastCaller {
  /** The key follows the whole request: the same one again is a retry, any other is another cast. */
  private readonly keys = new ActionKey();
  private readonly before = new CastBefore();

  constructor(
    private readonly s: CastState,
    private readonly choices: CastChoices,
    private readonly area: CastArea,
    private readonly questions: CastQuestions,
    private readonly damage: CastDamage,
    private readonly host: {
      readonly api: CombatClient;
      readonly animator: Pick<RollAnimator, 'play'>;
      /** The catch of the master's warning. */
      readonly warning: MasterWarning;
      /** The roll mode of a spell attack and the box of the master's Inspiração: ticked, the cast spends it and sends no mode
       * of its own. */
      readonly md: Pick<CastMode, 'sent' | 'fav'>;
      /** Typed rays refused for the number of d20 of one: true when the rows now ask it (nothing was spent). */
      readonly raysRefused?: (err: unknown) => boolean;
      /** The duplicates (Reflexos) of the targets of a spell attack. */
      readonly duplicates: CastDuplicates;
      /** A release the server refused as a closed window: the sheet shows the gone state instead of the refusal. */
      readonly windowClosed?: () => void;
      /** The reactor's name when the master releases the spell: the refusals he reads name the reactor. */
      readonly reactor?: string;
      /** The server held the cast: the sheet keeps what was chosen, and `reply` says whether it still waits. `before` is the
       * page's combat at the first request of the key. */
      readonly held: (reply: Encounter, before: Encounter) => void;
    },
  ) {}

  /** "Conjurar X" (a spell with no attack roll). A list that may hit nobody, with nobody ticked, asks in place first. */
  castNow(): Promise<void> {
    const r = this.choices.rule();
    if (
      !this.area.flow &&
      r.kind === 'multi' &&
      r.min === 0 &&
      this.s.chosen().length === 0 &&
      !this.s.listAsking()
    ) {
      this.s.listAsking.set(true);
      return Promise.resolve();
    }
    return this.cast(null);
  }

  /** "Conjurar mesmo assim" over an area with nobody the caster sees: a spell that rolls a pool goes on to its roll. */
  castAnyway(): Promise<void> {
    if (this.area.flow) {
      this.area.flow.nobodyAccepted.set(true);
      return this.choices.usesPicker() ? Promise.resolve() : this.cast(null);
    }
    return this.cast(null);
  }

  async cast(die: AttackDie | PoolDie | PairDie | RayDie | null): Promise<void> {
    if (this.s.busy() || !this.choices.ready()) {
      return;
    }
    const dup = this.host.duplicates.state.take(!!die && ('face' in die || 'faces' in die));
    if (dup === null) {
      this.s.error.set(DUPLICATE_REFUSAL);
      return;
    }
    const { data } = this.s;
    await runBusy(
      this.s.busy,
      this.s.error,
      async () => {
        const slot = this.area.slotRef();
        const flow = this.area.flow;
        const roll = die ?? (this.choices.kind() === 'pool' ? { inApp: true as const } : null);
        const sculpted = this.choices.sculptedIds();
        const spend = this.host.md.fav.spend();
        const destination = this.s.teleportFt > 0 ? this.s.destination() : null;
        const rows = this.choices.distanceRows();
        const targets = castTargetsOf(
          !!flow,
          this.choices.rule(),
          () => this.choices.dartShares(),
          this.s.chosen(),
          this.choices.beyondIds(),
        ).map((t) => {
          const distance = rows.get(t.combatantId)?.value;
          return distance ? { ...t, distance } : t;
        });
        const subject = () =>
          combatSubject(data.state.encounter(), data.casterId, data.name, {
            targets: data.targets?.targets,
            picked: targets.reduce((n, t) => n + (t.darts || 1), 0),
            beyondFt: (id) => rows.get(id)?.beyondFt,
          });
        // A pool is always rolled by someone: the server does it when the app rolls every die.
        const damageType = this.choices.damageType();
        const mode = this.choices.kind() === 'attack' && !spend ? this.host.md.sent() : undefined;
        const meta = metamagicChoices(
          this.s.chosenMeta(),
          this.s.picks(),
          this.choices.beyondIds(),
        );
        const extras = {
          ...this.extras(sculpted, destination, spend),
          ...(dup ? { duplicateD20Face: dup } : {}),
        };
        const key = this.keys.keyFor([slot, targets, roll, damageType, mode, meta, extras]);
        const send = (confirmedRules: MasterRule[] | undefined, sendKey: string) =>
          this.host.api.casts.castSpell(
            data.campaignId,
            data.encounterId,
            data.casterId,
            data.spellKey,
            slot,
            targets,
            roll,
            sendKey,
            undefined,
            damageType,
            mode,
            meta,
            { ...extras, confirmedRules },
          );
        this.s.sent.set(true);
        const res = await this.before.send(key, data.state.encounter(), () =>
          this.host.warning.send(subject, key, send),
        );
        if (res === RULE_CANCELLED) {
          this.s.sent.set(false);
          return;
        }
        this.host.md.fav.spent();
        this.host.duplicates.succeeded();
        this.show(res.encounter, res.cast, this.before.of(res.encounter));
      },
      (err) => {
        // A lost answer keeps the sheet as it was sent: sent again, it is the same cast. A held one was sent.
        this.s.sent.set(answerLost(err) || err instanceof HeldRollAsked);
        if (isDuplicateRefusal(err)) {
          void this.host.duplicates.refused(err, this.host.api);
        }
        if (err instanceof CastHeld) {
          // The key stays: nothing is left to tap, and the same cast would get the same answer.
          this.host.held(err.encounter, this.before.of(err.encounter));
        } else if (this.questions.asks(err)) {
          // The d20 is rolled and kept for a question: the Inspiração is spent already.
          this.host.md.fav.spent();
        } else if (this.host.windowClosed && windowClosedRefusal(err)) {
          this.host.windowClosed();
        } else if (
          !(die && 'rays' in die && this.host.raysRefused?.(err)) &&
          !this.area.flow?.refuseCast(err)
        ) {
          this.s.error.set(
            this.host.md.fav.refused(err) ??
              releaseRefusal(err, 'conjurar a magia', this.host.reactor),
          );
        }
      },
    );
  }

  /** What a cast adds to the request beyond the spell, the slot and the targets. */
  private extras(
    sculpted: readonly string[],
    destination: Square | null,
    spend: boolean,
  ): CastExtras {
    const { data } = this.s;
    return {
      ...this.area.extras(),
      ...(this.choices.asksAbility ? { abilityKey: this.s.ability() } : {}),
      ...(this.choices.asksCondition ? { conditionKey: this.s.condition() } : {}),
      ...(sculpted.length ? { sculptedIds: sculpted } : {}),
      ...(this.s.tablePicks().length ? { spellOptions: this.s.tablePicks() } : {}),
      ...(destination ? { destination } : {}),
      ...(data.grant ? { grantedBy: data.grant.sourceKey } : {}),
      ...(spend ? { spendFavor: true } : {}),
      ...(this.choices.weapon.key() ? { weaponKey: this.choices.weapon.key() } : {}),
    };
  }

  /** The cast as the result step shows it. */
  show(encounter: Encounter, cast: SpellCast, before = this.s.data.state.encounter()): void {
    const { casterId, master } = this.s.data;
    this.s.conditions.set(castConditions(cast, before, encounter, casterId, !!master));
    this.s.data.state.apply(encounter);
    this.s.cast.set(cast);
    const shown = castShow(this.s.data.name, cast);
    if (shown) {
      this.host.animator.play(shown);
    }
    this.damage.set(cast.pendingDamages);
    this.s.typing.set(false);
  }
}
