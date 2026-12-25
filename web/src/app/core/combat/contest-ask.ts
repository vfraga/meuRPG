import { type ContestView, ContestStatus } from '../../../gen/meurpg/play/v1/contest_types_pb';

/** What a contest asks of the caller: the defender's answer, or the winner's choice of what a shove does. */
export type ContestAsk = 'answer' | 'choose';

export function contestAsk(c: ContestView): ContestAsk | null {
  if (c.status === ContestStatus.AWAITING_DEFENDER && c.youAnswer) {
    return 'answer';
  }
  return c.status === ContestStatus.AWAITING_OUTCOME && c.youChoose ? 'choose' : null;
}

/** The first contest of the list that asks the caller and is not `skipped`: the order the session opens its sheets in, and
 * the one the strip over the character sheet says. */
export function firstContestAsk(
  contests: readonly ContestView[],
  skipped: (c: ContestView, ask: ContestAsk) => boolean = () => false,
): { readonly contest: ContestView; readonly ask: ContestAsk } | null {
  for (const contest of contests) {
    const ask = contestAsk(contest);
    if (ask && !skipped(contest, ask)) {
      return { contest, ask };
    }
  }
  return null;
}
