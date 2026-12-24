import type { BonusAttackRule } from '../../../../../gen/meurpg/rules/v1/rules_pb';
import { beamSpentText, bonusSpentText } from '../../../../core/combat/combat-options';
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

/** What the attack of the sheet spent; nothing to say for an attacker that left the fight. */
export function spentOf(data: AttackSheetData, name: string, cantrip: boolean): string {
  if (data.attackerGone) {
    return '';
  }
  if (data.legendary) {
    return legendarySpentText(data.legendary);
  }
  return (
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
