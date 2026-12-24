import type { DuplicateRoll } from '../../../gen/meurpg/play/v1/combat_rolls_pb';
import { EncounterBlockedReason, type TargetInReach } from '../../../gen/meurpg/play/v1/combat_pb';
import type { ExtraDieField } from '../effects/effects';
import { encounterBlocked } from './combat-errors';

/** The words of the duplicates of Reflexos (Mirror Image), as the board says them. The counts and the number needed are
 * the server's: nothing here works them out. */

/** The duplicates a target has, as its row says them. */
export interface Met {
  readonly id: string;
  readonly label: string;
  readonly count: number;
  readonly from: number;
}

/** The duplicates of the row of a target; `null` when it has none, or the caller may not read the effect. */
export function metOf(t: TargetInReach | undefined): Met | null {
  return t && t.duplicates > 0
    ? { id: t.combatantId, label: t.label, count: t.duplicates, from: t.duplicateFrom }
    : null;
}

/** "3 reflexos", "2 reflexos", "1 reflexo". */
export function duplicatesCountText(n: number): string {
  return `${n} ${n === 1 ? 'reflexo' : 'reflexos'}`;
}

/** Whether an effect's label is the count the server writes on the bearer (`effect_labels`). */
export function isDuplicatesLabel(text: string): boolean {
  return /^(1 reflexo|\d+ reflexos)$/.test(text);
}

export function noticeLead(label: string, count: number): string {
  return `${label} tem ${duplicatesCountText(count)}.`;
}

export function noticeRest(from: number): string {
  return `O d20 dos reflexos vem antes do ataque: com ${from} ou mais, o ataque vai num reflexo.`;
}

/** "d20 dos reflexos: 14."; `''` for a reader who may not read the face. */
export function dieLead(face: number): string {
  return face > 0 ? `d20 dos reflexos: ${face}.` : '';
}

export function struckText(struck: boolean): string {
  return struck ? 'O ataque foi num reflexo.' : 'O ataque foi no alvo.';
}

/** What became of the duplicates; `''` when the attack did not go to one. */
export function afterText(d: Pick<DuplicateRoll, 'struck' | 'destroyed' | 'left'>): string {
  if (!d.struck) {
    return '';
  }
  if (d.destroyed && d.left === 0) {
    return 'Era o último reflexo: a magia acabou.';
  }
  const rest = `${d.left === 1 ? 'Resta' : 'Restam'} ${d.left}.`;
  return d.destroyed ? `O reflexo se desfez. ${rest}` : `Nenhum reflexo se desfez. ${rest}`;
}

/** The first line of a ray: "d20 dos reflexos: 14, foi num reflexo". */
export function rayDieText(d: Pick<DuplicateRoll, 'face' | 'struck'>): string {
  const where = d.struck ? 'foi num reflexo' : 'foi no alvo';
  return d.face > 0 ? `d20 dos reflexos: ${d.face}, ${where}` : where;
}

/** The second line of a ray: its formula and what it did; `outcome` is the word of an ordinary ray. */
export function rayResultText(
  formula: string,
  d: Pick<DuplicateRoll, 'destroyed'> | undefined,
  outcome: string,
): string {
  return `${formula} · ${d?.destroyed ? 'acertou o reflexo, que se desfez' : outcome}`;
}

export const DUPLICATE_PILL = 'Acertou um reflexo';
export const DUPLICATE_ICON = 'group';
export const DUPLICATE_NO_DAMAGE = 'Sem dano: o ataque foi num reflexo.';
export const DUPLICATE_REFUSAL =
  'O alvo tem reflexos: digite também o d20 dos reflexos. Nada foi gasto.';

/** The duplicates' d20 typed before the attack's d20, or before the two of advantage. */
export function duplicateField(pair: boolean): ExtraDieField {
  return {
    label: 'd20 dos reflexos',
    name: '',
    faces: 20,
    sign: 1,
    hint: `Role este d20 antes ${pair ? 'dos d20' : 'do d20'} do ataque.`,
  };
}

/** A roll refused because the target has duplicates and their d20 was not typed. */
export function isDuplicateRefusal(err: unknown): boolean {
  return encounterBlocked(err)?.reason === EncounterBlockedReason.DUPLICATE_ROLL_NEEDED;
}
