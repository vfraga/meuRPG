import {
  type Choice,
  type ChoiceGroup,
  ChoiceKind,
} from '../../../gen/meurpg/characters/v1/characters_pb';

/**
 * The pure half of the Ability Score Improvement a class level gives (#1704). The server says which increases are
 * owed, what each ability scores and takes, and what the manual bonuses already pay: nothing here knows a rule.
 */

/** One whole answer to an increase: which increase and the abilities picked. How many points each takes is never kept: it
 * comes from the server's answer about the form as it is (`pointsOf`). */
export interface IncreasePick {
  /** `Choice.key`. */
  readonly choiceKey: string;
  /** `ChoiceOption.key` of the abilities ("ability:wis"); empty says the pick was undone. */
  readonly options: readonly string[];
}

/** One increase with the class and level that give it. */
export interface IncreaseBlock {
  readonly choice: Choice;
  readonly className: string;
  readonly level: number;
}

export type IncreaseAbility = 'str' | 'dex' | 'con' | 'int' | 'wis' | 'cha';

export function isIncrease(choice: Choice): boolean {
  return choice.kind === ChoiceKind.ABILITY_SCORE_IMPROVEMENT;
}

/** The increases of the groups, in order, and the groups without them (a group left empty goes). */
export function splitIncreases(groups: readonly ChoiceGroup[]): {
  increases: IncreaseBlock[];
  others: ChoiceGroup[];
} {
  const increases: IncreaseBlock[] = [];
  const others: ChoiceGroup[] = [];
  for (const g of groups) {
    const rest = g.choices.filter((c) => !isIncrease(c));
    for (const choice of g.choices.filter(isIncrease)) {
      increases.push({
        choice,
        className: g.classNamePt || g.sourceNamePt,
        level: choice.level || g.level,
      });
    }
    if (rest.length === g.choices.length) {
      others.push(g);
    } else if (rest.length > 0) {
      others.push({ ...g, choices: rest });
    }
  }
  return { increases, others };
}

/** The "Escolhas feitas" count of the answer, without the increases' points: they are not on that list. */
export function countsWithoutIncreases(
  groups: readonly ChoiceGroup[],
  done: number,
  total: number,
): { done: number; total: number } {
  let d = done;
  let t = total;
  for (const { choice } of splitIncreases(groups).increases) {
    d -= choice.picks - choice.missing;
    t -= choice.picks;
  }
  return { done: d, total: t };
}

/** The points a choice of the answer asks the person to place: all that is open, or all that the pick it laid took. */
export function pointsOf(choice: Choice): number {
  return choice.picked.length > 0 ? choice.picks - choice.missing : choice.picks;
}

/** What each of `count` abilities takes of a choice: all the points of one, half each of two. */
export function pointsEach(choice: Choice, count: number): number {
  return pointsOf(choice) / count;
}

/**
 * The points the picks add to each ability: the block shows them, the save writes them in the manual bonuses and the
 * hit points are counted with them. The abilities are the pick's, the numbers the answer's: one ability takes all the
 * points, two take half each. A pick of an increase the answer does not have, or that no longer splits, adds nothing.
 */
export function increasePoints(
  picks: ReadonlyMap<string, IncreasePick>,
  groups: readonly ChoiceGroup[],
): Record<IncreaseAbility, number> {
  const out = { str: 0, dex: 0, con: 0, int: 0, wis: 0, cha: 0 };
  for (const { choice } of splitIncreases(groups).increases) {
    const options = picks.get(choice.key)?.options ?? [];
    const each = pointsEach(choice, options.length);
    if (options.length === 0 || !Number.isInteger(each)) {
      continue;
    }
    for (const option of options) {
      const ability = option.replace('ability:', '') as IncreaseAbility;
      if (ability in out) {
        out[ability] += each;
      }
    }
  }
  return out;
}

/**
 * The picks the answer laid; `null` when all of them were (so nothing is set). A pick the server left out (the draft
 * changed under it: the level went down, the ability reached 20) goes.
 */
export function keepLaidPicks(
  picks: ReadonlyMap<string, IncreasePick>,
  groups: readonly ChoiceGroup[],
): Map<string, IncreasePick> | null {
  const laid = new Set(
    splitIncreases(groups)
      .increases.filter((b) => b.choice.picked.length > 0)
      .map((b) => b.choice.key),
  );
  const kept = new Map([...picks].filter(([key]) => laid.has(key)));
  return kept.size === picks.size ? null : kept;
}

function joinAnd(parts: readonly string[]): string {
  return parts.length < 2
    ? (parts[0] ?? '')
    : `${parts.slice(0, -1).join(', ')} e ${parts[parts.length - 1]}`;
}

/** "do nível 4", "dos níveis 4 e 8", or with two classes "de Guerreiro 4 e Druida 4". */
function whichOnes(blocks: readonly IncreaseBlock[], all: readonly IncreaseBlock[]): string {
  if (new Set(all.map((b) => b.className)).size > 1) {
    return `de ${joinAnd(blocks.map((b) => `${b.className} ${b.level}`))}`;
  }
  const levels = blocks.map((b) => String(b.level));
  return levels.length === 1 ? `do nível ${levels[0]}` : `dos níveis ${joinAnd(levels)}`;
}

/** The sentence under the waiting "Criar personagem"; `''` when no increase is missing. */
export function missingIncreaseSentence(groups: readonly ChoiceGroup[]): string {
  const all = splitIncreases(groups).increases;
  const open = all.filter((b) => b.choice.missing > 0);
  if (open.length === 0) {
    return '';
  }
  const start = open.length === 1 ? 'falta o incremento' : 'faltam os incrementos';
  return `Habilidades: ${start} ${whichOnes(open, all)}.`;
}

/** What the master reads: the sheet is saved with the increases open; `''` when none is. */
export function openIncreaseSentence(
  groups: readonly ChoiceGroup[],
  verb: 'criar' | 'salvar',
): string {
  const all = splitIncreases(groups).increases;
  const open = all.filter((b) => b.choice.missing > 0);
  if (open.length === 0) {
    return '';
  }
  const start =
    open.length === 1
      ? `O incremento ${whichOnes(open, all)} ficou`
      : `Os incrementos ${whichOnes(open, all)} ficaram`;
  return `${start} sem escolha: dá para ${verb} assim e completar depois.`;
}
