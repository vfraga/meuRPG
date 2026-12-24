import { attackDetail } from '../../../../core/combat/combat-options';
import { orderKicker, orderSpentText } from '../../../../core/combat/commanded-words';
import type { AttackSheetData } from './attack-sheet-types';

/** What the head of the attack sheet is made from. */
export interface Heading {
  /** The sheet was opened at the sum the master's take-out asks again (#835): it says so instead of "Atacar com". */
  readonly again: boolean;
  readonly typing: boolean;
  readonly name: string;
  readonly detail: string;
  readonly target: string;
  readonly data: AttackSheetData;
}

export function headingTitle(h: Heading): string {
  if (h.again) {
    return 'Digitar o dano de novo';
  }
  if (h.typing) {
    return 'Digite o resultado do dado';
  }
  if (h.data.opportunity) {
    return `Ataque de oportunidade\u00a0· ${h.name}`;
  }
  return h.data.legendary?.title ?? `Atacar com ${h.name}`;
}

/** An opportunity attack names who attacks and what it costs; the numbers of the weapon are on the list. */
export function headingSubtitle(h: Heading): string {
  const who = h.data.state.encounter()?.combatants.find((c) => c.id === h.data.attackerId)?.label;
  if (h.again) {
    return [who, `${h.name} no ${h.target}`].filter(Boolean).join(' · ');
  }
  if (h.typing) {
    return `${h.name} contra ${h.target} · Rodada ${h.data.round}`;
  }
  if (h.data.opportunity) {
    return who ? `${who} · gasta a sua reação` : 'Gasta a sua reação';
  }
  if (h.data.attackerGone) {
    return `Em ${h.target}`;
  }
  return h.data.legendary?.subtitle ?? h.detail;
}

/** The kicker line: what the attack costs and its numbers; `reachFt` is the reach of an opportunity attack, else 0, and `none` is said of an attack with no damage. */
export function headingDetail(
  data: AttackSheetData,
  thrown: boolean,
  reachFt: number,
  none = '',
): string {
  const attack = data.attack;
  if (thrown || data.givenUpAttack) {
    return `Reação · ${attackDetail(attack, false, none)}`;
  }
  if (reachFt > 0) {
    return `Reação · ${attackDetail({ ...attack, rangeFt: reachFt, longRangeFt: 0 }, false, none)}`;
  }
  const word = data.order ? orderKicker(data.order) : data.useExtraAction ? 'Ação extra' : 'Ação';
  return `${word} · ${attackDetail(attack, false, none)}`;
}

/** What a commanded creature's attack says it spent; `null` for any other attack. */
export function orderSpentOf(data: AttackSheetData): string | null {
  return data.order ? orderSpentText(data.order, data.attacksLeft, data.attacksPerAction) : null;
}
