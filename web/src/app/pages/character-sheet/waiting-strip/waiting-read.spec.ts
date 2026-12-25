import {
  type Encounter,
  OpportunityOfferSchema,
  ReactionKind,
} from '../../../../gen/meurpg/play/v1/combat_pb';
import { create } from '@bufbuild/protobuf';
import { TestBed } from '@angular/core/testing';

import { combatant, encounter, reactionWindow } from '../../../core/combat/combat-testing';
import { contestView } from '../../../core/combat/contest-testing';
import { ContestPurpose, ContestStatus } from '../../../../gen/meurpg/play/v1/contest_types_pb';
import { nextTurn } from '../../../../test-settle';
import { CombatClient } from '../../../core/combat/combat-client';
import { ContestClient } from '../../../core/combat/contest-client';
import { WaitingRead, injectWaitingRead } from './waiting-read';

const fight = (mover: string): Encounter =>
  encounter({
    opportunityOffers: [
      create(OpportunityOfferSchema, { id: mover, moverLabel: mover, forYou: true }),
    ],
  });

/** Reads that the test answers by hand. */
function held() {
  const calls: { resolve: (e: Encounter | null) => void; reject: (e: unknown) => void }[] = [];
  const read = vi.fn(
    () => new Promise<Encounter | null>((resolve, reject) => calls.push({ resolve, reject })),
  );
  return { calls, read };
}

describe('WaitingRead', () => {
  const line = (w: WaitingRead) => w.question()?.line.split(' está')[0];

  it('reads once per burst: events during a read cause one more', async () => {
    const { calls, read } = held();
    const w = new WaitingRead(read, vi.fn());
    void w.refresh('c');
    void w.refresh('c');
    void w.refresh('c');
    expect(read).toHaveBeenCalledTimes(1);
    calls[0].resolve(fight('Bram'));
    await nextTurn();
    expect(read).toHaveBeenCalledTimes(2);
    expect(line(w)).toBe('O Bram');
    calls[1].resolve(fight('Lyra'));
    await nextTurn();
    expect(read).toHaveBeenCalledTimes(2);
    expect(line(w)).toBe('A Lyra');
  });

  it('keeps what is shown when a read fails, and reads again for an event that came meanwhile', async () => {
    const { calls, read } = held();
    const w = new WaitingRead(read, vi.fn());
    void w.refresh('c');
    calls[0].resolve(fight('Bram'));
    await nextTurn();
    void w.refresh('c');
    void w.refresh('c');
    calls[1].reject(new Error('down'));
    await nextTurn();
    expect(line(w)).toBe('O Bram');
    expect(read).toHaveBeenCalledTimes(3);
  });

  it('says whether the read worked', async () => {
    const { calls, read } = held();
    const w = new WaitingRead(read, vi.fn());
    const first = w.refresh('c');
    calls[0].resolve(fight('Bram'));
    await expect(first).resolves.toBe(true);
    const second = w.refresh('c');
    calls[1].reject(new Error('down'));
    await expect(second).resolves.toBe(false);
  });

  it('reads no more after the page is gone, not even for a burst in flight', async () => {
    const { calls, read } = held();
    TestBed.configureTestingModule({
      providers: [
        { provide: CombatClient, useValue: { turn: { get: read } } },
        { provide: ContestClient, useValue: {} },
      ],
    });
    const w = TestBed.runInInjectionContext(() => injectWaitingRead());
    void w.refresh('c');
    void w.refresh('c');
    TestBed.resetTestingModule();
    calls[0].resolve(fight('Bram'));
    await nextTurn();
    expect(read).toHaveBeenCalledTimes(1);
  });

  it('empties when the fight is over', async () => {
    const { calls, read } = held();
    const w = new WaitingRead(read, vi.fn());
    void w.refresh('c');
    calls[0].resolve(fight('Bram'));
    await nextTurn();
    void w.refresh('c');
    calls[1].resolve(null);
    await nextTurn();
    expect(w.question()).toBeNull();
  });

  it('drops the answer of a read made before it was cleared, after a newer one arrived', async () => {
    const { calls, read } = held();
    const w = new WaitingRead(read, vi.fn());
    void w.refresh('c');
    w.clear();
    expect(w.question()).toBeNull();
    void w.refresh('c');
    calls[1].resolve(fight('Lyra'));
    await nextTurn();
    calls[0].resolve(fight('Bram'));
    await nextTurn();
    expect(line(w)).toBe('A Lyra');
    expect(read).toHaveBeenCalledTimes(2);
  });
});

describe('WaitingRead: a grapple or a shove', () => {
  const window = (forYou = true) =>
    reactionWindow({
      id: 'wc',
      kind: ReactionKind.CONTEST,
      forYou,
      prompt: { case: 'contest', value: { contestId: 'ct1' } } as never,
    });
  const wrestle = (over: object = {}) =>
    encounter({
      combatants: [combatant({ id: 'g1', label: 'Goblin 1' })],
      reactionWindows: [window()],
      ...over,
    } as never);
  const contest = (purpose: ContestPurpose) =>
    contestView({ initiatorId: 'g1', purpose, youAnswer: true } as never);

  async function read(e: Encounter, contests = vi.fn()) {
    const w = new WaitingRead(() => Promise.resolve(e), contests);
    void w.refresh('c');
    await nextTurn();
    return w;
  }

  it.each([
    [ContestPurpose.GRAPPLE, 'Goblin 1 tenta agarrar você'],
    [ContestPurpose.SHOVE, 'Goblin 1 tenta empurrar você'],
  ])('reads the contests and says it (%s)', async (purpose, title) => {
    const contests = vi.fn(() => Promise.resolve([contest(purpose)]));
    const w = await read(wrestle(), contests);
    expect(contests).toHaveBeenCalledExactlyOnceWith('c', 'enc');
    expect(w.question()?.title).toBe(title);
  });

  it('says the reaction first, and reads no contest then', async () => {
    const contests = vi.fn();
    const shield = reactionWindow({
      id: 's',
      prompt: { case: 'shield', value: { slots: [] } } as never,
    });
    const w = await read(wrestle({ reactionWindows: [window(), shield] }), contests);
    expect(w.question()?.title).toBe('Você foi atingido');
    expect(contests).not.toHaveBeenCalled();
  });

  it("reads nothing for somebody else's contest", async () => {
    const contests = vi.fn();
    const w = await read(wrestle({ reactionWindows: [window(false)] }), contests);
    expect(w.question()).toBeNull();
    expect(contests).not.toHaveBeenCalled();
  });

  it('keeps what is shown when the contests cannot be read, and drops an answer after it was cleared', async () => {
    const contests = vi.fn(() => Promise.resolve([contest(ContestPurpose.GRAPPLE)]));
    const w = await read(wrestle(), contests);
    contests.mockRejectedValue(new Error('down'));
    void w.refresh('c');
    await nextTurn();
    expect(w.question()?.title).toBe('Goblin 1 tenta agarrar você');
    let answer: (list: ReturnType<typeof contest>[]) => void = () => undefined;
    contests.mockImplementation(() => new Promise((resolve) => (answer = resolve)));
    void w.refresh('c');
    await nextTurn();
    w.clear();
    answer([contest(ContestPurpose.SHOVE)]);
    await nextTurn();
    expect(w.question()).toBeNull();
  });

  const won = (over: object = {}) =>
    contestView({
      purpose: ContestPurpose.SHOVE,
      status: ContestStatus.AWAITING_OUTCOME,
      initiatorId: 'me',
      defenderId: 'g1',
      youChoose: true,
      ...over,
    } as never);
  const plain = (q: { icon: string; title: string; line: string } | null) =>
    q && { ...q, line: q.line.replace(/\u00a0/g, ' ') };

  it("says the choice of a won shove with the sheet's title and first line", async () => {
    const w = await read(
      wrestle(),
      vi.fn(() => Promise.resolve([won()])),
    );
    expect(plain(w.question())).toEqual({
      icon: 'sports_kabaddi',
      title: 'Empurrar o Goblin 1',
      line: 'Você venceu a disputa. Escolha o que fazer com o Goblin 1.',
    });
  });

  it('takes the first contest of the list that asks, as the session does', async () => {
    const answer = contestView({ id: 'ct1', initiatorId: 'g1', youAnswer: true } as never);
    const w = await read(
      wrestle(),
      vi.fn(() => Promise.resolve([won({ id: 'ct0' }), answer])),
    );
    expect(w.question()?.title).toBe('Empurrar o Goblin 1');
  });

  it('says nothing to a player for whom the choice does not wait, as when nothing waits', async () => {
    const theirs = vi.fn(() => Promise.resolve([won({ youChoose: false })]));
    const other = await read(wrestle(), theirs);
    const nothing = await read(wrestle({ reactionWindows: [] }), theirs);
    expect(other.question()).toBeNull();
    expect(nothing.question()).toBeNull();
  });

  describe("a contest of the player's creature, which no window names", () => {
    const waits = { titlePt: 'Esperando o mestre', detailPt: '' };
    const beast = combatant({ id: 'b1', label: 'Lobo', controlledByMe: true } as never);
    const goblin = combatant({ id: 'g1', label: 'Goblin 1' });
    const fight = (over: object = {}) =>
      wrestle({
        combatants: [beast, goblin],
        reactionWindows: [],
        reactionWait: waits,
        ...over,
      });

    it('says the choice when the creature won, and the answer when it is the target', async () => {
      const chosen = await read(
        fight(),
        vi.fn(() => Promise.resolve([won({ initiatorId: 'b1' })])),
      );
      expect(chosen.question()?.title).toBe('Empurrar o Goblin 1');
      const answered = await read(
        fight(),
        vi.fn(() => Promise.resolve([contest(ContestPurpose.GRAPPLE)])),
      );
      expect(answered.question()?.title).toBe('Goblin 1 tenta agarrar você');
    });

    it('reads no contest while nothing waits, nor for a player with no creature', async () => {
      const contests = vi.fn(() => Promise.resolve([]));
      await read(fight({ reactionWait: undefined }), contests);
      await read(fight({ combatants: [goblin] }), contests);
      await read(
        fight({
          combatants: [combatant({ id: 'me', mine: true, controlledByMe: true } as never), goblin],
        }),
        contests,
      );
      expect(contests).not.toHaveBeenCalled();
    });

    it('says nothing when the wait is for somebody else, as when nothing waits', async () => {
      const theirs = await read(
        fight(),
        vi.fn(() => Promise.resolve([won({ youChoose: false })])),
      );
      expect(theirs.question()).toBeNull();
    });
  });
});
