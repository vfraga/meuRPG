import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

import type { ChoicesPreviewVm } from './character-editor.types';
import { ServerChoices } from './server-choices';

const answerOf = (done: number) =>
  ({ groups: [], notOffered: [], done, total: 2 }) as unknown as ChoicesPreviewVm;

describe('ServerChoices', () => {
  beforeEach(() => vi.useFakeTimers());
  afterEach(() => vi.useRealTimers());

  it('keeps the same answer object when the server says the same again, so nothing downstream asks again', async () => {
    let done = 1;
    const choices = new ServerChoices(() => Promise.resolve(answerOf(done)));
    choices.draftChanged(true);
    await vi.advanceTimersByTimeAsync(400);
    const first = choices.answer();
    expect(first?.done).toBe(1);

    choices.draftChanged(true);
    await vi.advanceTimersByTimeAsync(400);
    expect(choices.answer()).toBe(first);

    done = 2;
    choices.draftChanged(true);
    await vi.advanceTimersByTimeAsync(400);
    expect(choices.answer()).not.toBe(first);
    expect(choices.answer()?.done).toBe(2);
  });

  it('says whether an answer was asked for the input of the answer before it', async () => {
    let key = 'a';
    const choices = new ServerChoices(
      () => Promise.resolve(answerOf(1)),
      () => key,
    );
    const land = async () => {
      choices.draftChanged(true);
      await vi.advanceTimersByTimeAsync(400);
    };
    await land();
    expect(choices.sameInput).toBe(true);
    await land();
    expect(choices.sameInput).toBe(true);
    key = 'b';
    await land();
    expect(choices.sameInput).toBe(false);
    choices.stop();
    key = 'c';
    await land();
    expect(choices.sameInput).toBe(true);
  });

  /** A server that answers when told. */
  function held() {
    const calls: { resolve: (v: ChoicesPreviewVm) => void; reject: (e: unknown) => void }[] = [];
    const ask = () =>
      new Promise<ChoicesPreviewVm>((resolve, reject) => calls.push({ resolve, reject }));
    return { calls, ask };
  }
  const flush = () => vi.advanceTimersByTimeAsync(0);

  it('answers at once, with no call, when the answer about the draft has landed', async () => {
    const { calls, ask } = held();
    const choices = new ServerChoices(ask);
    choices.draftChanged(true);
    await vi.advanceTimersByTimeAsync(400);
    calls[0].resolve(answerOf(1));
    await flush();

    expect((await choices.fresh()).done).toBe(1);
    expect(calls).toHaveLength(1);
  });

  it('gives two callers the one request that travels', async () => {
    const { calls, ask } = held();
    const choices = new ServerChoices(ask);
    choices.draftChanged(true);
    const first = choices.fresh();
    const second = choices.fresh();
    await flush();
    expect(calls).toHaveLength(1);

    calls[0].resolve(answerOf(2));
    expect([(await first).done, (await second).done]).toEqual([2, 2]);
    await vi.advanceTimersByTimeAsync(400);
    expect(calls).toHaveLength(1);
  });

  it('waits for the new draft when it changes under the request, and drops the old answer untold', async () => {
    const { calls, ask } = held();
    const landed: number[] = [];
    let key = 'a';
    const choices = new ServerChoices(ask, undefined, {
      requestKey: () => key,
      landed: (res) => landed.push(res.done),
    });
    choices.draftChanged(true);
    const waiting = choices.fresh();
    await flush();
    key = 'b';
    calls[0].resolve(answerOf(1));
    await flush();
    expect(landed).toEqual([]);
    expect(choices.answer()).toBeNull();
    expect(calls).toHaveLength(2);

    calls[1].resolve(answerOf(2));
    expect((await waiting).done).toBe(2);
    expect(landed).toEqual([2]);
  });

  it('does not ask again for the change it saw before it was said', async () => {
    const { calls, ask } = held();
    let key = 'a';
    const choices = new ServerChoices(ask, undefined, { requestKey: () => key });
    choices.draftChanged(true);
    await vi.advanceTimersByTimeAsync(400);
    calls[0].resolve(answerOf(1));
    await flush();
    key = 'b';
    const waiting = choices.fresh();
    await flush();
    choices.draftChanged(true);
    await vi.advanceTimersByTimeAsync(400);
    expect(calls).toHaveLength(2);
    calls[1].resolve(answerOf(2));
    expect((await waiting).done).toBe(2);
  });

  it("rejects with the server's error, and asks again the next time", async () => {
    const { calls, ask } = held();
    const choices = new ServerChoices(ask);
    choices.draftChanged(true);
    const refused = choices.fresh();
    const boom = new Error('refused');
    await flush();
    calls[0].reject(boom);
    await expect(refused).rejects.toBe(boom);

    const again = choices.fresh();
    await flush();
    calls[1].resolve(answerOf(1));
    expect((await again).done).toBe(1);
  });
});
