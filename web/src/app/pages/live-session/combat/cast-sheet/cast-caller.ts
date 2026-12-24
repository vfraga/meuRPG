import type { Encounter, SpellCast } from '../../../../../gen/meurpg/play/v1/combat_pb';
import { dartTargets } from '../../../../core/combat/cast-flow';
import { type CombatClient } from '../../../../core/combat/combat-client';
import {
  type AttackDie,
  type PairDie,
  type PoolDie,
} from '../../../../core/combat/combat-client-types';
import { newKey } from '../../../../core/connect/idempotency';
import { combatSubject, RULE_CANCELLED } from '../../../../core/combat/rule-warning';
import { releaseRefusal } from '../../../../core/combat/release-text';
import { windowClosedRefusal } from '../../../../core/combat/release-watch';
import { metamagicChoices } from '../../../../core/resources/metamagic';
import type { MasterWarning } from '../../../../shared/rule-warning/master-warning';
import type { RollAnimator } from '../../../../shared/roll-overlay/roll-animator';
import type { FavorSpend } from '../../../../core/play/favor-spend';
import { runBusy } from '../../../../shared/sheet/run-busy';
import { DUPLICATE_REFUSAL, isDuplicateRefusal } from '../../../../core/combat/duplicates';
import type { CastArea } from './cast-area';
import type { CastDuplicates } from './cast-duplicates';
import type { CastChoices } from './cast-choices';
import type { CastDamage } from './cast-damage';
import type { CastQuestions } from './cast-questions';
import { castShow, castTargetsOf } from './cast-sheet-view';
import type { CastState } from './cast-state';
import type { CastExtras } from '../../../../core/combat/combat-client-types';
import type { Square } from '../../../../core/combat/combat-grid';

/** The request that casts the spell, and what the sheet does with its answer. Plain class the cast sheet builds. */
export class CastCaller {
  /** Made again when the choice changes: a new cast, not a retry. */
  private castKey = newKey();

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
      /** The box of the master's Inspiração: ticked, the cast spends it and sends no mode of its own. */
      readonly fav?: FavorSpend;
      /** The duplicates (Reflexos) of the targets of a spell attack. */
      readonly duplicates: CastDuplicates;
      /** A release the server refused as a closed window: the sheet shows the gone state instead of the refusal. */
      readonly windowClosed?: () => void;
      /** The reactor's name when the master releases the spell: the refusals he reads name the reactor. */
      readonly reactor?: string;
    },
  ) {}

  /** A new slot, target or dart is a new cast, not a retry. */
  newCast(): void {
    this.castKey = newKey();
  }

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

  async cast(die: AttackDie | PoolDie | PairDie | null): Promise<void> {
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
        const area = flow ? flow.choice() : null;
        const roll = die ?? (this.choices.kind() === 'pool' ? { inApp: true as const } : null);
        const sculpted = this.choices.sculptedIds();
        // A placed area's key follows its request: the same slot, place and roll again is a retry of it.
        const key = flow
          ? this.area.key.keyFor([
              slot,
              area,
              flow.wall(),
              roll,
              this.choices.damageType(),
              sculpted,
              this.s.tablePicks(),
            ])
          : this.castKey;
        const picked = this.s.picked();
        const spend = this.host.fav?.spend() ?? false;
        const destination = this.s.teleportFt > 0 ? this.s.destination() : null;
        const targets = castTargetsOf(
          !!flow,
          this.choices.rule(),
          () => dartTargets(this.s.dealt()),
          this.s.chosen(),
          this.choices.beyondIds(),
        );
        const subject = () =>
          combatSubject(data.state.encounter(), data.casterId, data.name, {
            targets: data.targets?.targets,
            picked: targets.reduce((n, t) => n + (t.darts || 1), 0),
          });
        const res = await this.host.warning.send(subject, key, (confirmedRules, sendKey) =>
          this.host.api.casts.castSpell(
            data.campaignId,
            data.encounterId,
            data.casterId,
            data.spellKey,
            slot,
            targets,
            // A pool is always rolled by someone: the server does it when the app rolls every die.
            roll,
            sendKey,
            undefined,
            this.choices.damageType(),
            this.choices.kind() === 'attack' && picked !== null && !spend
              ? { mode: picked, reason: this.s.reason().trim() }
              : undefined,
            metamagicChoices(this.s.chosenMeta(), this.s.picks(), this.choices.beyondIds()),
            {
              ...this.extras(sculpted, destination, spend),
              ...(dup ? { duplicateD20Face: dup } : {}),
              confirmedRules,
            },
          ),
        );
        if (res === RULE_CANCELLED) {
          return;
        }
        this.host.fav?.spent();
        this.host.duplicates.succeeded();
        this.show(res.encounter, res.cast);
      },
      (err) => {
        if (isDuplicateRefusal(err)) {
          void this.host.duplicates.refused(err, this.host.api);
        }
        if (this.questions.asks(err)) {
          // The d20 is rolled and kept for a question: the Inspiração is spent already.
          this.host.fav?.spent();
        } else if (this.host.windowClosed && windowClosedRefusal(err)) {
          this.host.windowClosed();
        } else {
          this.s.error.set(
            this.host.fav?.refused(err) ??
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
  show(encounter: Encounter, cast: SpellCast): void {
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
