import {
  ReactionBusy,
  ReactionChoice,
  type Encounter,
} from '../../../gen/meurpg/play/v1/combat_pb';
import { spendFavorOf } from '../play/favor-errors';
import { heldOfferOf } from '../held-rolls/held-roll-offer';
import { type RollMode, type RollModeRequest } from '../../../gen/meurpg/play/v1/combat_rolls_pb';
import {
  type AttackDie,
  type PairDie,
  type ModeChoice,
  type DamageChoice,
  type DamageDie,
  type AttackResult,
  type DamageResult,
  type ReactionAnswer,
  type AnswerResult,
  type AttackEffects,
  type ConcentrationAnswer,
  type ConcentrationOutcome,
  type LegendaryResistanceAnswer,
} from './combat-client-types';
import { attackResult, confirmedBody, need, rayRollsBody } from './combat-client-wire';
import { type CombatClientBase } from './combat-client-base';

/** What a concentration answer rolled in the app or typed adds: the table die, the legendary resistance and the Inspiração. */
function rolledBy(how: Extract<ConcentrationAnswer, { kind: 'app' | 'typed' }>) {
  return {
    maneuverKey: how.maneuverKey ?? '',
    useLegendaryResistance: how.useLegendaryResistance ?? false,
    ...spendFavorOf(how),
  };
}

/** How the d20 of an attack comes: rolled in the app, typed from a physical die, or not yet. */
function attackRollOf(die: AttackDie | PairDie) {
  if ('inApp' in die) return { case: 'rollInApp', value: true } as const;
  if ('face' in die) return { case: 'd20Face', value: die.face } as const;
  return { case: undefined } as const;
}

/** The die of a reaction answer: rolled in the app, one typed face, a pool's sum; the d20 pair travels in `d20_faces`, not in the oneof. */
function reactionRollOf(die: ReactionAnswer['die']) {
  if (!die || 'd20Faces' in die || 'rays' in die) return { case: undefined } as const;
  if ('inApp' in die) return { case: 'rollInApp', value: true } as const;
  if ('poolSum' in die) return { case: 'poolSum', value: die.poolSum } as const;
  return { case: 'typed', value: die.typed } as const;
}

/** The calls of attacks, damage, roll modes, reactions and concentration. */
export class CombatAttackCalls {
  constructor(private readonly base: CombatClientBase) {}

  /** The attack roll. `key` is made once per attack by the caller, so a retry
   * after a lost answer never rolls twice. */
  async rollAttack(
    campaignId: string,
    encounterId: string,
    attackerId: string,
    attackKey: string,
    targetId: string,
    die: AttackDie | PairDie,
    key: string,
    asReaction = false,
    opportunityOfferId = '',
    mode?: ModeChoice,
    catchWindowId = '',
    effects: AttackEffects = {},
  ): Promise<AttackResult> {
    const res = await this.base.client.rollAttack({
      campaignId,
      encounterId,
      attackerId,
      attackKey,
      targetId,
      idempotencyKey: key,
      roll: attackRollOf(die),
      d20Faces: 'faces' in die ? [...die.faces] : [],
      asReaction,
      opportunityOfferId,
      ...(mode
        ? {
            rollMode: mode.mode,
            modeReason: mode.reason,
            rollModeRequestId: mode.requestId ?? '',
          }
        : {}),
      catchWindowId,
      // The dice effects add to the roll (Bênção, Perdição) typed from a physical die, and the weapon attack of
      // the extra action an effect gives (Velocidade).
      extraDieFaces: [...(effects.extraDieFaces ?? [])],
      useExtraAction: effects.useExtraAction ?? false,
      ...(effects.duplicateD20Face ? { duplicateD20Face: effects.duplicateD20Face } : {}),
      // The table die ticked on a weapon attack (Golpe Certeiro): its face is the last of `extraDieFaces`.
      ...(effects.maneuverKey ? { maneuverKey: effects.maneuverKey } : {}),
      // The power attack trade ticked: the server checks it again. Its pin (`power_attack_pin`) is the server's alone, never sent.
      ...(effects.powerAttackKey ? { powerAttackKey: effects.powerAttackKey } : {}),
      legendaryOption: effects.legendaryOption ?? '',
      spendFavor: effects.spendFavor ?? false,
      figure: effects.figure,
      ...confirmedBody(effects.confirmedRules),
    });
    return attackResult(res);
  }

  async rollDamage(
    campaignId: string,
    encounterId: string,
    pendingDamageId: string,
    die: DamageDie | { readonly parts: true },
    key: string,
    choice?: DamageChoice,
  ): Promise<DamageResult> {
    const res = await this.base.client.rollDamage({
      campaignId,
      encounterId,
      pendingDamageId,
      idempotencyKey: key,
      roll:
        'inApp' in die
          ? { case: 'rollInApp', value: true }
          : 'sum' in die
            ? { case: 'typedSum', value: die.sum }
            : { case: undefined },
      ...(choice?.extras
        ? {
            selectedExtras: choice.extras.map((x) => ({
              key: x.key,
              slotLevel: x.slotLevel,
              pact: x.pact,
            })),
            extrasChosen: true,
          }
        : {}),
      ...(choice
        ? {
            // One of the two keys on each entry: the server refuses both, and an empty one reads as no key.
            typedParts: (choice.typedParts ?? []).map((t) =>
              'damageType' in t
                ? { damageType: t.damageType, sum: t.sum }
                : { partKey: t.partKey, sum: t.sum },
            ),
          }
        : {}),
    });
    return {
      encounter: need(res.encounter, 'RollDamage'),
      pending: need(res.pendingDamage, 'RollDamage'),
      cast: res.castPendingDamages,
    };
  }

  /** `amount` is the master's last word: the damage to apply instead of the
   * rolled one (0 to 9,999). `key` is made once per apply, so a retry never
   * applies twice. */
  async applyDamage(
    campaignId: string,
    encounterId: string,
    pendingDamageId: string,
    amount?: number,
    key?: string,
    ignoreModifiers: readonly string[] = [],
  ): Promise<DamageResult> {
    const res = await this.base.keyed(
      ['applyPendingDamage', campaignId, encounterId, pendingDamageId, amount, ignoreModifiers],
      (sent) =>
        this.base.client.applyPendingDamage({
          campaignId,
          encounterId,
          pendingDamageId,
          idempotencyKey: sent,
          amount,
          ignoreModifiers: [...ignoreModifiers],
        }),
      key,
    );
    return {
      encounter: need(res.encounter, 'ApplyPendingDamage'),
      pending: need(res.pendingDamage, 'ApplyPendingDamage'),
      cast: [],
    };
  }

  /** The player asks the master for a mode better than the suggestion (1 to 120 characters of reason). `key` is the caller's, kept across retries. */
  async requestRollMode(
    campaignId: string,
    encounterId: string,
    attackerId: string,
    attackKey: string,
    targetId: string,
    rollMode: RollMode,
    reason: string,
    key: string,
  ): Promise<{ readonly encounter: Encounter; readonly request: RollModeRequest }> {
    const res = await this.base.client.requestRollMode({
      campaignId,
      encounterId,
      attackerId,
      attackKey,
      targetId,
      rollMode,
      reason,
      idempotencyKey: key,
    });
    return {
      encounter: need(res.encounter, 'RequestRollMode'),
      request: need(res.request, 'RequestRollMode'),
    };
  }

  /** The master's answer: the mode the attack rolls with (the requested one, the suggested one, or disadvantage). */
  async answerRollModeRequest(
    campaignId: string,
    encounterId: string,
    requestId: string,
    decidedMode: RollMode,
    key: string,
  ): Promise<Encounter> {
    const res = await this.base.client.answerRollModeRequest({
      campaignId,
      encounterId,
      requestId,
      decidedMode,
      idempotencyKey: key,
    });
    return need(res.encounter, 'AnswerRollModeRequest');
  }

  async cancelRollModeRequest(
    campaignId: string,
    encounterId: string,
    requestId: string,
    key: string,
  ): Promise<Encounter> {
    const res = await this.base.client.cancelRollModeRequest({
      campaignId,
      encounterId,
      requestId,
      idempotencyKey: key,
    });
    return need(res.encounter, 'CancelRollModeRequest');
  }

  /** The master takes an extra out of a rolled damage, with the reason (1 to 120 characters). */
  async removeDamagePart(
    campaignId: string,
    encounterId: string,
    pendingDamageId: string,
    partKey: string,
    reason: string,
    key: string,
  ): Promise<DamageResult> {
    const res = await this.base.client.removeDamagePart({
      campaignId,
      encounterId,
      pendingDamageId,
      partKey,
      reason,
      idempotencyKey: key,
    });
    return {
      encounter: need(res.encounter, 'RemoveDamagePart'),
      pending: need(res.pendingDamage, 'RemoveDamagePart'),
      cast: [],
    };
  }

  async discardDamage(
    campaignId: string,
    encounterId: string,
    pendingDamageId: string,
  ): Promise<DamageResult> {
    const res = await this.base.keyed(
      ['discardPendingDamage', campaignId, encounterId, pendingDamageId],
      (sent) =>
        this.base.client.discardPendingDamage({
          campaignId,
          encounterId,
          pendingDamageId,
          idempotencyKey: sent,
        }),
    );
    return {
      encounter: need(res.encounter, 'DiscardPendingDamage'),
      pending: need(res.pendingDamage, 'DiscardPendingDamage'),
      cast: [],
    };
  }

  /** `AnswerReaction`: "Usar ..." or "Deixar passar" on a reaction window. The caller makes the key from the request. */
  async answerReaction(
    campaignId: string,
    encounterId: string,
    windowId: string,
    answer: ReactionAnswer,
    key: string,
  ): Promise<AnswerResult> {
    const res = await this.base.client.answerReaction({
      ...confirmedBody(answer.confirmedRules),
      campaignId,
      encounterId,
      windowId,
      answer: answer.use ? ReactionChoice.USE : ReactionChoice.PASS,
      slot: answer.slot
        ? { level: answer.slot.level, pact: answer.slot.pact, resource: answer.slot.resource ?? '' }
        : undefined,
      useRacial: answer.useRacial ?? false,
      creatureIds: [...(answer.creatureIds ?? [])],
      targets: (answer.targets ?? []).map((t) => ({ combatantId: t.combatantId, darts: t.darts })),
      maneuverKey: answer.maneuverKey ?? '',
      roll: reactionRollOf(answer.die),
      d20Faces: answer.die && 'd20Faces' in answer.die ? [...answer.die.d20Faces] : [],
      rayRolls: answer.die && 'rays' in answer.die ? rayRollsBody(answer.die) : [],
      extraDieFaces: [...(answer.extraDieFaces ?? [])],
      ...(answer.duplicateD20Face ? { duplicateD20Face: answer.duplicateD20Face } : {}),
      idempotencyKey: key,
    });
    return {
      encounter: need(res.encounter, 'AnswerReaction'),
      result: res.result,
      held: res.heldRollOffer,
      attackRoll: res.attackRoll,
      pendingDamage: res.pendingDamage,
      cast: res.cast,
    };
  }

  /** The master's answer to a Legendary Resistance window: the ticked creatures win their save; none leaves every save as rolled. */
  answerLegendaryResistance(
    campaignId: string,
    encounterId: string,
    windowId: string,
    answer: LegendaryResistanceAnswer,
    key: string,
  ): Promise<AnswerResult> {
    return this.answerReaction(
      campaignId,
      encounterId,
      windowId,
      answer.creatureIds.length > 0
        ? { use: true, creatureIds: answer.creatureIds }
        : { use: false },
      key,
    );
  }

  /** The master's answer to a Parry window: "Aparar" (`true`) or "Deixar passar" (`false`). */
  answerParry(
    campaignId: string,
    encounterId: string,
    windowId: string,
    parry: boolean,
    key: string,
  ): Promise<AnswerResult> {
    return this.answerReaction(campaignId, encounterId, windowId, { use: parry }, key);
  }

  /**
   * `MarkReactionRolling`: the player says they are using an optional reaction and rolling now, so the master's
   * clock waits longer before it passes the window. With `clear` it takes the mark off (the player came back from the
   * map of a readied spell or move). `busy` says what the player is busy with (the dice of a readied release; nothing is the map).
   * Idempotent either way, so it needs no key.
   */
  async markReactionRolling(
    campaignId: string,
    encounterId: string,
    windowId: string,
    clear = false,
    busy: ReactionBusy = ReactionBusy.UNSPECIFIED,
  ): Promise<Encounter> {
    const res = await this.base.client.markReactionRolling({
      campaignId,
      encounterId,
      windowId,
      clear,
      busy,
    });
    return need(res.encounter, 'MarkReactionRolling');
  }

  /** `ResolveConcentrationSave`: the Constitution saving throw of a concentration window. */
  async resolveConcentrationSave(
    campaignId: string,
    encounterId: string,
    windowId: string,
    how: ConcentrationAnswer,
    key: string,
  ): Promise<ConcentrationOutcome> {
    const res = await this.base.client.resolveConcentrationSave({
      campaignId,
      encounterId,
      windowId,
      roll:
        how.kind === 'app'
          ? { case: 'rollInApp', value: true }
          : how.kind === 'typed'
            ? { case: 'd20Face', value: how.face }
            : how.kind === 'hand'
              ? { case: 'handToMaster', value: true }
              : { case: 'keep', value: true },
      extraDieFaces: how.kind === 'typed' ? [...(how.extra ?? [])] : [],
      ...(how.kind === 'typed' && how.second !== undefined ? { secondD20Face: how.second } : {}),
      ...(how.kind === 'app' || how.kind === 'typed' ? rolledBy(how) : {}),
      idempotencyKey: key,
    });
    return {
      encounter: need(res.encounter, 'ResolveConcentrationSave'),
      result: res.result,
      held: heldOfferOf(res),
    };
  }
}
