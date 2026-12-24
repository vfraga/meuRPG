import {
  type Combatant,
  type Encounter,
  EncounterBlockedReason,
} from '../../../gen/meurpg/play/v1/combat_pb';
import { encounterBlocked, tooFarText } from './combat-errors';
import { actedReason, ofCreature, onCreature, theCreature, toCreature } from './commanded';
import { ownerOf } from './creature-names';
import { inline } from './move-plan';

/**
 * What a commanded creature (#874) spent, moved and was refused, said of the creature: its order spends the owner's bonus
 * action once. Pure functions.
 */

/** "O Canhão" for a commanded creature, the one a sentence about its movement is about; `''` for anyone else. */
export const creatureSubject = (
  c: Partial<Pick<Combatant, 'actsOnOwnerBonus' | 'label'>> | null | undefined,
): string => (c?.actsOnOwnerBonus ? theCreature(c as Combatant) : '');

/** "O salto do Canhão" for a commanded creature; `''` for anyone else. */
export const creatureJump = (
  c: Partial<Pick<Combatant, 'actsOnOwnerBonus' | 'label'>> | null | undefined,
): string => (c?.actsOnOwnerBonus ? `O salto ${ofCreature(c as Combatant)}` : '');

/**
 * What an attack spends, as it stood when its sheet opened: the `first` order spends the owner's bonus action; a `later`
 * one, and one the master confirmed over a bonus action `spent` elsewhere, cost nothing more; a sheet `reopened` for the
 * damage cannot know which it was.
 */
export type OrderKind = 'first' | 'later' | 'spent' | 'reopened';

/** What an attack of a commanded creature spends. */
export interface OrderSpend {
  readonly creature: Combatant;
  /** The owner's name for the master; `''` on the owner's page. */
  readonly owner: string;
  readonly kind: OrderKind;
}

function kindOf(c: Combatant, bonusUsed: boolean, reopened: boolean): OrderKind {
  if (reopened) {
    return 'reopened';
  }
  if (c.commanded) {
    return 'later';
  }
  return bonusUsed ? 'spent' : 'first';
}

/** `reopened` is a sheet read again for the damage of an attack already paid; a held roll paid nothing yet. */
export function orderSpendOf(
  e: Encounter,
  c: Combatant,
  master: boolean,
  reopened: boolean,
): OrderSpend | undefined {
  if (!c.actsOnOwnerBonus) {
    return undefined;
  }
  const owner = ownerOf(e, c);
  return {
    creature: c,
    owner: master ? (owner?.label ?? 'quem comanda') : '',
    kind: kindOf(c, !!owner?.bonusActionUsed, reopened),
  };
}

/** The word of the sheet's kicker line. */
export const orderKicker = (s: OrderSpend): string =>
  s.kind === 'first' ? 'Ação bônus' : 'Sem novo custo';

function orderSentence(s: OrderSpend): string {
  const bonus = s.owner ? `A ação bônus de ${s.owner}` : 'Sua ação bônus';
  switch (s.kind) {
    case 'first':
      return `${bonus} foi gasta ${onCreature(s.creature)}.`;
    case 'later':
      return `${theCreature(s.creature)} já tinha recebido a ordem: nada mais foi gasto.`;
    case 'spent':
      return `${bonus} já tinha sido gasta: nada mais foi gasto.`;
    case 'reopened':
      return `Este ataque já faz parte da ordem ${toCreature(s.creature)}: nada mais foi gasto.`;
  }
}

/** The sentence once the attack is made; `attacksLeft` counts this one. */
export function orderSpentText(s: OrderSpend, attacksLeft = 1, attacksPerAction = 1): string {
  const spent = orderSentence(s);
  const left = attacksLeft - 1;
  if (attacksPerAction <= 1 || left <= 0) {
    return spent;
  }
  const attacks = left === 1 ? 'ataque' : 'ataques';
  return `${spent} ${theCreature(s.creature)} ainda tem ${left} ${attacks} nesta ação.`;
}

/** The server's refusals that would say "você" or "sua" of the creature, said of it; `''` for any other. */
export function creatureRefusal(err: unknown, creature: Combatant | null | undefined): string {
  if (!creature?.actsOnOwnerBonus) {
    return '';
  }
  const blocked = encounterBlocked(err);
  const subject = theCreature(creature);
  switch (blocked?.reason) {
    case EncounterBlockedReason.ACTION_USED:
      return actedReason(creature, false);
    case EncounterBlockedReason.NOT_PRONE:
      return `${subject} já está de pé. A tela foi atualizada.`;
    case EncounterBlockedReason.DOOR_LOCKED:
      return `A porta está trancada: ${inline(subject)} não saiu do lugar. Só o mestre a destranca.`;
    case EncounterBlockedReason.TOO_FAR:
      return blocked.jumpLimitDft > 0 ? tooFarText(blocked, inline(creatureJump(creature))) : '';
    default:
      return '';
  }
}

/** `creatureRefusal` as a call's refusal words, for whoever of the combat has this id. */
export const creatureRefusalFor =
  (e: Encounter | null | undefined, id: string | undefined) =>
  (err: unknown): string =>
    creatureRefusal(
      err,
      e?.combatants.find((c) => c.id === id),
    );
