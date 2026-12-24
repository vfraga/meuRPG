// What a row says of Ajuda: the bonus, the bar's pieces and the question that ends it.
import type { Combatant } from '../../../../../gen/meurpg/play/v1/combat_pb';
import { aidBar, endAidText } from '../../../../core/combat/combat-effects';
import { article } from '../../../../core/combat/combat-log';

/** Ajuda's bonus on the combatant's maximum (0 without it). */
export function rowAid(c: Combatant): number {
  // The bonus is on the character's own maximum: in a form the bar is the beast's pool, which Ajuda does not touch.
  return c.wildShapeBeastKey || c.hitPointsMax === undefined ? 0 : Math.max(0, c.hitPointsMaxBonus);
}

/** The bar's solid and striped pieces for a combatant under Ajuda. */
export function rowAidBar(c: Combatant): { readonly solid: number; readonly striped: number } {
  return aidBar(c.hitPointsCurrent ?? 0, c.hitPointsMax ?? 0, rowAid(c));
}

/** "Encerrar a Ajuda de Sálvia?". */
export function endAidQuestion(c: Combatant): string {
  return `Encerrar a Ajuda ${article(c.label) === 'a' ? 'da' : 'do'} ${c.label}?`;
}

/** What ending it does to the combatant's hit points. */
export function rowEndAidText(c: Combatant): string {
  return endAidText(c.hitPointsCurrent ?? 0, c.hitPointsMax ?? 0, rowAid(c));
}
