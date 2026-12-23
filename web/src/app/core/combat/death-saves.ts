import {
  DeathSaveOutcome,
  type DeathSave,
  type DiceRoll,
} from '../../../gen/meurpg/play/v1/combat_pb';
import { RollMode } from '../../../gen/meurpg/play/v1/combat_rolls_pb';
import { extraDiceText, modifierText, rollText, treatedSourceName } from './combat-dice';
import { hookEffects } from './hook-text';

/**
 * The death saves as the screens write them (E6-13, E6-30, RN-03): the
 * marks, the counts and the sentence a roll announces. Pure functions.
 */

/** One mark of a row of three: filled (a try that happened) or empty. */
export function marks(count: number): boolean[] {
  return [0, 1, 2].map((i) => i < count);
}

/** "0 de 3", the words under "Sucessos" and "Falhas". */
export function countText(count: number): string {
  return `${count} de 3`;
}

/** "1 sucesso, 1 falha", for the log and the summary. */
export function countsSentence(successes: number, failures: number): string {
  const s = `${successes} ${successes === 1 ? 'sucesso' : 'sucessos'}`;
  const f = `${failures} ${failures === 1 ? 'falha' : 'falhas'}`;
  return `${s}, ${f}`;
}

/** How a death save with advantage or disadvantage takes its two d20: which one counts, for the sum and for the words. */
export interface SavePair {
  readonly combine: 'higher' | 'lower';
  readonly word: 'maior' | 'menor';
}

/** The pair of a mode, or `null` for a save of one d20. */
export function pairOf(mode: RollMode): SavePair | null {
  switch (mode) {
    case RollMode.ADVANTAGE:
      return { combine: 'higher', word: 'maior' };
    case RollMode.DISADVANTAGE:
      return { combine: 'lower', word: 'menor' };
    default:
      return null;
  }
}

/** The two fields of a pair of physical d20, in the order they were rolled. */
export const SAVE_PAIR_FIELDS = [
  { key: 'd20-1', label: 'Primeiro d20', min: 1, max: 20 },
  { key: 'd20-2', label: 'Segundo d20', min: 1, max: 20 },
] as const;

/** The line over the two fields. */
export function savePairHint(pair: SavePair): string {
  return `Role os dois d20 e digite os dois números, na ordem em que saíram (1 a 20 cada). Conta o ${pair.word}.`;
}

/** The d20 of a death save for a sentence: a pair reads both faces and the one that counts ("2d20 (17, 8), vale o menor: 8",
 * with an added die "8 + 3 = 11"; a die a feature raised "5 → 10 (Olho Aguçado) = 10"), marked "dado físico" when typed; a
 * single d20 reads as any roll. */
export function saveRollText(roll: DiceRoll, mode: RollMode): string {
  const pair = pairOf(mode);
  if (!pair || roll.faces.length < 2) {
    return rollText(roll);
  }
  const kept = roll.faces[roll.countedIndex] ?? roll.faces[0];
  const raised =
    roll.treatedAs === undefined || kept >= roll.treatedAs
      ? ''
      : ` → ${roll.treatedAs} (${treatedSourceName(roll.treatedAsSource, roll.treatedAsSourceName)})`;
  const added = raised + modifierText(roll.modifier) + extraDiceText(roll).text;
  const sum = added ? `${kept}${added} = ${roll.total}` : `${kept}`;
  const typed = roll.physical ? ' · dado físico' : '';
  return `2d20 (${roll.faces.join(', ')}), vale o ${pair.word}: ${sum}${typed}`;
}

/** A hook that stood the character up (a table feature, MR-025): the save's word, who acted, and that no failure counts. */
function standUpText(save: DeathSave): string {
  const hook = save.hook;
  if (!hook || !(hook.healed > 0) || save.outcome === DeathSaveOutcome.REVIVED) {
    return '';
  }
  const word = save.outcome === DeathSaveOutcome.SUCCESS ? 'Sucesso' : 'Falha';
  return `${word}, mas o traço ${hook.sourceNamePt || 'uma característica'} entrou em ação: você volta com ${hook.healed} PV. Nenhuma falha entra na conta.`;
}

/** What a hook that did not stand the character up gave: " O traço X entrou em ação: ganha 3 PV temporários." */
function hookTail(hook: DeathSave['hook']): string {
  const effects = hook ? hookEffects(hook) : [];
  return hook && effects.length > 0
    ? ` O traço ${hook.sourceNamePt || 'uma característica'} entrou em ação: ${effects.join(', ')}.`
    : '';
}

/** What a natural 20 that counts as one success says: it gives no hit point (an effect stops the healing). The reader
 * may not be allowed to know of the effect, so the sentence names no reason. */
export const NATURAL_20_SUCCESS = '20 natural: conta como 1 sucesso, sem recuperar PV';

const NATURAL_20 = 20;

/** Whether the save is a 20 on the d20 that counts, taken as a success instead of bringing the character back. */
export function isNaturalTwentySuccess(save: Pick<DeathSave, 'outcome' | 'roll'>): boolean {
  const roll = save.roll;
  return (
    save.outcome === DeathSaveOutcome.SUCCESS &&
    !!roll &&
    (roll.faces[roll.countedIndex] ?? roll.faces[0]) === NATURAL_20
  );
}

/** The result a death save announces, in a live region: "Teste contra a
 * morte: 1d20 (14) = 14. Sucesso." A natural 20 brings the character back
 * ("Brisa volta com 1 PV"); three successes make it stable. */
export function saveAnnouncement(save: DeathSave, name: string): string {
  const roll = save.roll
    ? `Teste contra a morte: ${saveRollText(save.roll, save.mode)}.`
    : 'Teste contra a morte.';
  const stoodUp = standUpText(save);
  if (stoodUp) {
    return `${roll} ${stoodUp}`;
  }
  const tail = hookTail(save.hook);
  switch (save.outcome) {
    case DeathSaveOutcome.REVIVED:
      return `${roll} ${name} volta com 1 PV.${tail}`;
    case DeathSaveOutcome.CRITICAL_FAILURE:
      return `${roll} Falha: um 1 conta duas falhas.${save.failures >= 3 ? ' Três falhas.' : ''}${tail}`;
    case DeathSaveOutcome.FAILURE:
      return `${roll} Falha.${save.failures >= 3 ? ' Três falhas.' : ''}${tail}`;
    default: {
      const word = isNaturalTwentySuccess(save) ? NATURAL_20_SUCCESS : 'Sucesso';
      return `${roll} ${word}.${save.stable ? ' Estável: não rola mais.' : ''}${tail}`;
    }
  }
}

/** The word of an outcome: "Sucesso", "Falha", "Falha crítica", "Volta com 1 PV". */
export function outcomeText(outcome: DeathSaveOutcome): string {
  switch (outcome) {
    case DeathSaveOutcome.REVIVED:
      return 'Volta com 1 PV';
    case DeathSaveOutcome.CRITICAL_FAILURE:
      return 'Falha crítica';
    case DeathSaveOutcome.FAILURE:
      return 'Falha';
    default:
      return 'Sucesso';
  }
}
