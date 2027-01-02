import { nextTurn } from '../../../test-settle';
import { SheetReread } from './sheet-reread';

/** Two reads of one sheet, answered by hand, and what the sheet took. */
function twoReads() {
  const reread = new SheetReread();
  const answers: ((res: string) => void)[] = [];
  const taken: string[] = [];
  const read = () =>
    void reread.read(
      () => new Promise<string>((resolve) => answers.push(resolve)),
      (res) => taken.push(res),
    );
  read();
  read();
  const answer = async (call: number, res: string) => {
    answers[call](res);
    await nextTurn();
  };
  return { reread, answer, taken };
}

describe('SheetReread', () => {
  it('takes the first answer while a newer read hangs', async () => {
    const { answer, taken } = twoReads();
    await answer(0, 'first');
    expect(taken).toEqual(['first']);
  });

  it('takes a newer answer after an older one', async () => {
    const { answer, taken } = twoReads();
    await answer(0, 'first');
    await answer(1, 'second');
    expect(taken).toEqual(['first', 'second']);
  });

  it('drops an answer older than the one taken', async () => {
    const { answer, taken } = twoReads();
    await answer(1, 'second');
    await answer(0, 'first');
    expect(taken).toEqual(['second']);
  });

  it('takes nothing once cleared', async () => {
    const { reread, answer, taken } = twoReads();
    reread.clear();
    await answer(0, 'first');
    await answer(1, 'second');
    expect(taken).toEqual([]);
  });
});
