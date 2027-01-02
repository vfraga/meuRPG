import { CombatLogKind } from '../../../../../gen/meurpg/play/v1/combat_pb';
import type { BonusAttackRule } from '../../../../../gen/meurpg/rules/v1/rules_pb';
import { beamSpentText, bonusSpentText } from '../../../../core/combat/combat-options';
import { waitsForDamage } from '../../../../core/combat/undone-watch';
import { orderSpentOf } from './attack-heading';
import type { AttackSheetData } from './attack-sheet-types';

export function legendarySpentText(l: { readonly cost: number; readonly label: string }): string {
  return `Custou ${l.cost} ${l.cost === 1 ? 'ação lendária' : 'ações lendárias'}; a vez de ${l.label} não foi gasta.`;
}

/** What the attack spent: the reaction, one of Extra Attack's attacks (the action stays open for the rest) or the action. */
export function spentText(i: {
  readonly byMaster: boolean;
  readonly asReaction: boolean;
  /** The chain's familiar's attack, given up by its warlock. */
  readonly givenUp?: boolean;
  readonly bonusRule: BonusAttackRule | undefined;
  readonly bonusAttacksLeft: number | undefined;
  readonly cantrip: boolean;
  readonly name: string;
  readonly beamsLeft: number | undefined;
  readonly attacksLeft: number | undefined;
  readonly attacksPerAction: number | undefined;
}): string {
  if (i.byMaster) {
    return 'A reação dele foi usada.';
  }
  if (i.givenUp) {
    return 'Um ataque seu e a reação do familiar foram usados.';
  }
  if (i.asReaction) {
    return 'Sua reação foi usada.';
  }
  const bonus = bonusSpentText(i.bonusRule, i.bonusAttacksLeft);
  if (bonus) {
    return bonus;
  }
  if (i.cantrip && (i.beamsLeft ?? 0) > 1) {
    return beamSpentText(i.name, i.beamsLeft ?? 0);
  }
  const left = (i.attacksLeft ?? 1) - 1;
  if (!i.cantrip && (i.attacksPerAction ?? 1) > 1 && left > 0) {
    return `Você ainda tem ${left} ${left === 1 ? 'ataque' : 'ataques'} desta ação.`;
  }
  return 'Sua ação foi usada.';
}

/** Whether the page's log tells that the hit of the reopened damage was made with the reaction: every line that still
 * waits for the roll of that attack on that target says so. */
export function reopenedByReaction(data: AttackSheetData): boolean {
  const log = data.undo?.log;
  const p = data.resume?.pending;
  if (!log || !p || !log.loaded() || !log.holds(data.encounterId)) {
    return false;
  }
  const lines = log
    .rounds()
    .flatMap((r) => r.entries)
    .filter(
      (x) =>
        x.kind === CombatLogKind.ATTACK &&
        x.actorId === p.attackerId &&
        x.key === p.attackKey &&
        x.targetId === p.targetId &&
        waitsForDamage(x),
    );
  return lines.length > 0 && lines.every((x) => x.asReaction);
}

/**
 * Off turn: the reaction when the data, or the log (`byReaction`), says one was spent, and no sentence for a damage
 * reopened that neither tells. `null` reads as on the turn.
 */
function offTurnSpent(data: AttackSheetData, byReaction: boolean): string | null {
  if (data.opportunity?.byMaster || data.givenUpAttack) {
    return null;
  }
  // A held d20 opened again off turn is an opportunity attack's ("Responder"), unless an order gave it.
  if (data.asReaction || data.catchWindowId || (data.held && !data.order)) {
    return 'Sua reação foi usada.';
  }
  if (!data.resume || data.order) {
    return null;
  }
  return byReaction ? 'Sua reação foi usada.' : '';
}

/** What the attack of the sheet spent; nothing to say for an attacker that left the fight. */
export function spentOf(
  data: AttackSheetData,
  name: string,
  cantrip: boolean,
  off = false,
  byReaction = false,
): string {
  if (data.attackerGone) {
    return '';
  }
  if (data.legendary) {
    return legendarySpentText(data.legendary);
  }
  return (
    (off ? offTurnSpent(data, byReaction) : null) ??
    orderSpentOf(data) ??
    spentText({
      byMaster: !!data.opportunity?.byMaster,
      asReaction: !!data.asReaction,
      givenUp: data.givenUpAttack,
      bonusRule: data.bonusRule,
      bonusAttacksLeft: data.bonusAttacksLeft,
      cantrip,
      name,
      beamsLeft: data.beamsLeft,
      attacksLeft: data.attacksLeft,
      attacksPerAction: data.attacksPerAction,
    })
  );
}
