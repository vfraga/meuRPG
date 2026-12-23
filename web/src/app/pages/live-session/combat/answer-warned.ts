import type { CombatClient } from '../../../core/combat/combat-client';
import type { AnswerResult, ReactionAnswer } from '../../../core/combat/combat-client-types';
import type { CombatState } from '../../../core/combat/combat-state';
import { combatSubject, type RuleCancelled } from '../../../core/combat/rule-warning';
import type { SlotOption } from '../../../core/combat/reaction-master';
import type { Encounter, ReactionWindow } from '../../../../gen/meurpg/play/v1/combat_pb';
import type { MasterWarning } from '../../../shared/rule-warning/master-warning';

/** What the four screens of a reaction window send: who reacts, in which combat, and the answer with its key. */
export interface WindowAnswer {
  readonly campaignId: string;
  readonly encounterId: string;
  readonly window: ReactionWindow;
  readonly answer: ReactionAnswer;
  readonly key: string;
}

/**
 * `AnswerReaction`; an answer of the master's that goes past a rule (a held action out of reach, a reaction spent) asks
 * first. "Cancelar" leaves the window open and answers `RULE_CANCELLED`.
 */
export function answerWarned(
  warning: MasterWarning,
  attacks: CombatClient['attacks'],
  encounter: CombatState['encounter'] | (() => Encounter | null | undefined),
  what: string,
  sent: WindowAnswer,
): Promise<AnswerResult | RuleCancelled> {
  const { campaignId, encounterId, window, answer } = sent;
  return warning.send(
    () => combatSubject(encounter(), window.reactorId, what),
    sent.key,
    (rules, key) =>
      attacks.answerReaction(
        campaignId,
        encounterId,
        window.id,
        rules ? { ...answer, confirmedRules: rules } : answer,
        key,
      ),
  );
}

/** "Usar": with the slot chosen, else, for a Shield, the lowest one that is free. */
export function spentSlotAnswer(w: ReactionWindow, chosen: SlotOption | null): ReactionAnswer {
  const shield = w.prompt.case === 'shield' ? w.prompt.value.slots : [];
  const slot =
    chosen?.slot ?? [...shield].filter((s) => s.free > 0).sort((a, b) => a.level - b.level)[0];
  return {
    use: true,
    ...(slot ? { slot: { level: slot.level, pact: slot.pact, resource: slot.resource } } : {}),
  };
}
