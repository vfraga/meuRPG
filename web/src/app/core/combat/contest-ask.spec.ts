import { ContestStatus } from '../../../gen/meurpg/play/v1/contest_types_pb';
import { firstContestAsk } from './contest-ask';
import { contestView } from './contest-testing';

describe('firstContestAsk', () => {
  const answer = contestView({ id: 'a', youAnswer: true });
  const choose = contestView({ id: 'c', status: ContestStatus.AWAITING_OUTCOME, youChoose: true });

  it('takes the first of the list that asks the caller, and which of the two it is', () => {
    const theirs = contestView({ id: 'x', status: ContestStatus.AWAITING_OUTCOME });
    expect(firstContestAsk([theirs, choose, answer])).toEqual({ contest: choose, ask: 'choose' });
    expect(firstContestAsk([answer, choose])).toEqual({ contest: answer, ask: 'answer' });
    expect(firstContestAsk([theirs])).toBeNull();
  });

  it('passes over the ones it is told to skip', () => {
    expect(firstContestAsk([answer, choose], (c) => c.id === 'a')?.contest).toBe(choose);
  });
});
