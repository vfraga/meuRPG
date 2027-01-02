import { timestampFromMs } from '@bufbuild/protobuf/wkt';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

import { ReactionKind, ReactionWindowStatus } from '../../../gen/meurpg/play/v1/combat_pb';
import { combatant, encounter, reactionWindow } from './combat-testing';
import {
  AUTO_PASS_SECONDS,
  AutoPassClock,
  autoPassText,
  playerAutoPassText,
  playerChoosingText,
  playerRollingText,
  ROLLING_WAIT_SECONDS,
  rollingText,
} from './reaction-autopass';
import { tableWaits } from './reaction-master';
import { passesAlone } from './wait-age';

const MS = 1000;

function win(id: string, kind: ReactionKind, over: object = {}) {
  return reactionWindow({
    id,
    kind,
    reactorId: 'pen',
    reactorLabel: 'Pensantus',
    reactorIsPlayer: true,
    answerNow: true,
    openedAt: timestampFromMs(1000),
    openMs: 0n,
    ...over,
  } as never);
}

describe("the automatic pass of a player's optional reaction", () => {
  beforeEach(() => {
    vi.useFakeTimers();
    vi.setSystemTime(new Date('2026-10-10T12:00:00Z'));
  });
  afterEach(() => {
    vi.useRealTimers();
  });

  it('passes what the server gave a start to, also a window that came to the master', () => {
    expect(passesAlone(win('w', ReactionKind.SHIELD))).toBe(true);
    expect(passesAlone(win('w', ReactionKind.SHIELD, { unanswered: true }))).toBe(true);
    expect(passesAlone(win('w', ReactionKind.SHIELD, { openedAt: undefined }))).toBe(false);
    expect(
      passesAlone(win('w', ReactionKind.SHIELD, { status: ReactionWindowStatus.ANSWERED })),
    ).toBe(false);
  });

  it("counts 30 s on a player's fired readied action, never on an NPC's", () => {
    const clock = new AutoPassClock();
    const mine = win('w1', ReactionKind.READIED);
    const npc = win('w2', ReactionKind.READIED, { reactorIsPlayer: false, openedAt: undefined });
    expect(passesAlone(mine)).toBe(true);
    expect(passesAlone(npc)).toBe(false);
    clock.sync([mine, npc], Date.now());
    vi.advanceTimersByTime(AUTO_PASS_SECONDS * MS);
    clock.sync([mine, npc], Date.now());
    expect(clock.secondsLeft('w1', Date.now(), Date.now())).toBe(0);
    expect(clock.secondsLeft('w2', Date.now(), Date.now())).toBeNull();
  });

  it("counts 30 s on a player's reaction feature, never on a hidden creature's window (the master's from the start)", () => {
    const clock = new AutoPassClock();
    const mine = win('w1', ReactionKind.FEATURE);
    const hidden = win('w2', ReactionKind.FEATURE, { unanswered: true, openedAt: undefined });
    expect(passesAlone(mine)).toBe(true);
    expect(passesAlone(hidden)).toBe(false);
    clock.sync([mine, hidden], Date.now());
    vi.advanceTimersByTime(AUTO_PASS_SECONDS * MS);
    clock.sync([mine, hidden], Date.now());
    expect(clock.secondsLeft('w1', Date.now(), Date.now())).toBe(0);
    expect(clock.secondsLeft('w2', Date.now(), Date.now())).toBeNull();
  });

  it('runs no clock on a readied attack whose roll is held for other reactions (answerNow false)', () => {
    const clock = new AutoPassClock();
    const held = win('w1', ReactionKind.READIED, { answerNow: false, openedAt: undefined });
    expect(passesAlone(held)).toBe(false);
    clock.sync([held], Date.now());
    vi.advanceTimersByTime(ROLLING_WAIT_SECONDS * MS);
    clock.sync([held], Date.now());
    expect(clock.secondsLeft('w1', Date.now(), Date.now())).toBeNull();
  });

  it('counts an optional player window from 30 s down to 0', () => {
    const clock = new AutoPassClock();
    const w = win('w1', ReactionKind.CUTTING_WORDS);
    clock.sync([w], Date.now());
    expect(clock.secondsLeft('w1', Date.now(), Date.now())).toBe(AUTO_PASS_SECONDS);
    vi.advanceTimersByTime((AUTO_PASS_SECONDS - 1) * MS);
    clock.sync([w], Date.now());
    expect(clock.secondsLeft('w1', Date.now(), Date.now())).toBe(1);
    vi.advanceTimersByTime(MS);
    clock.sync([w], Date.now());
    expect(clock.secondsLeft('w1', Date.now(), Date.now())).toBe(0);
  });

  it('counts a Proteção window too: using it is a choice', () => {
    const clock = new AutoPassClock();
    const w = win('w1', ReactionKind.PROTECTION);
    clock.sync([w], Date.now());
    vi.advanceTimersByTime(AUTO_PASS_SECONDS * MS);
    clock.sync([w], Date.now());
    expect(clock.secondsLeft('w1', Date.now(), Date.now())).toBe(0);
  });

  it('counts 30 s again on a window that left the list and came back', () => {
    const clock = new AutoPassClock();
    const w = win('w1', ReactionKind.SHIELD);
    clock.sync([w], Date.now());
    vi.advanceTimersByTime(AUTO_PASS_SECONDS * MS);
    expect(clock.secondsLeft('w1', Date.now(), Date.now())).toBe(0);
    clock.sync([], Date.now());
    clock.sync([win('w1', ReactionKind.SHIELD)], Date.now());
    expect(clock.secondsLeft('w1', Date.now(), Date.now())).toBe(AUTO_PASS_SECONDS);
  });

  it('drops the clock of a window answered before 30 s', () => {
    const clock = new AutoPassClock();
    const w = win('w1', ReactionKind.UNCANNY_DODGE);
    clock.sync([w], Date.now());
    vi.advanceTimersByTime(10 * MS);
    const answered = win('w1', ReactionKind.UNCANNY_DODGE, {
      status: ReactionWindowStatus.ANSWERED,
    });
    clock.sync([answered], Date.now());
    expect(clock.secondsLeft('w1', Date.now(), Date.now())).toBeNull();
    expect(clock.running()).toBe(false);
  });

  it('runs no clock on a window that is not asked yet, and takes the server’s when it is', () => {
    const clock = new AutoPassClock();
    clock.sync([win('w1', ReactionKind.COUNTERSPELL, { openedAt: undefined })], Date.now());
    vi.advanceTimersByTime(20 * MS);
    expect(clock.secondsLeft('w1', Date.now(), Date.now())).toBeNull();
    clock.sync([win('w1', ReactionKind.COUNTERSPELL, { openMs: 4000n })], Date.now());
    expect(clock.secondsLeft('w1', Date.now(), Date.now())).toBe(26);
  });

  it('counts the seconds down, and writes them for the master and for the player', () => {
    const clock = new AutoPassClock();
    clock.sync([win('w1', ReactionKind.CUTTING_WORDS)], Date.now());
    vi.advanceTimersByTime(6 * MS);
    expect(clock.secondsLeft('w1', Date.now(), Date.now())).toBe(24);
    expect(autoPassText(24)).toBe('Passa sozinho em 24 s');
    expect(playerAutoPassText(24)).toBe('Se você não responder, passa sozinho em 24 s.');
  });

  it("keeps the bar's words for a readied action flagged as unanswered: the table waits for the player, not for the master (#857)", () => {
    const e = encounter({
      combatants: [combatant({ id: 'pen', label: 'Pensantus' })],
      reactionWindows: [win('w1', ReactionKind.READIED, { unanswered: true })],
    } as never);
    expect(tableWaits(e).text).toBe('Esperando a reação de Pensantus');
  });

  it("goes with the master's bar text", () => {
    const e = encounter({
      combatants: [combatant({ id: 'pen', label: 'Pensantus' })],
      reactionWindows: [win('w1', ReactionKind.CUTTING_WORDS)],
    } as never);
    expect(tableWaits(e).text).toBe('Esperando a reação de Pensantus');
  });
});

describe('a reaction its player is rolling', () => {
  beforeEach(() => {
    vi.useFakeTimers();
    vi.setSystemTime(new Date('2026-10-10T12:00:00Z'));
  });
  afterEach(() => {
    vi.useRealTimers();
  });

  it('does not end at 30 s but counts the longer, bounded time the server dates from the mark', () => {
    const clock = new AutoPassClock();
    clock.sync([win('w1', ReactionKind.CUTTING_WORDS)], Date.now());
    vi.advanceTimersByTime(20 * MS);
    const rolling = win('w1', ReactionKind.CUTTING_WORDS, {
      rolling: true,
      openMs: 20_000n,
      waitBeganAt: timestampFromMs(Date.now()),
      waitedMs: 0n,
    });
    clock.sync([rolling], Date.now());
    expect(clock.secondsLeft('w1', Date.now(), Date.now())).toBe(ROLLING_WAIT_SECONDS);
    vi.advanceTimersByTime(AUTO_PASS_SECONDS * MS);
    clock.sync([rolling], Date.now());
    expect(clock.secondsLeft('w1', Date.now(), Date.now())).toBe(
      ROLLING_WAIT_SECONDS - AUTO_PASS_SECONDS,
    );
    vi.advanceTimersByTime((ROLLING_WAIT_SECONDS - AUTO_PASS_SECONDS) * MS);
    clock.sync([rolling], Date.now());
    // Bounded: a player who walked away does not hold the table forever.
    expect(clock.secondsLeft('w1', Date.now(), Date.now())).toBe(0);
  });

  it('waits the longer time for a readied action too: the master reads the same mark of a READIED window (#857)', () => {
    const clock = new AutoPassClock();
    // The server's mark dates the one wait (`wait_began_at`) along with `rolling`: the clock reads that date, not its own sight of the mark.
    const held = win('w1', ReactionKind.READIED, {
      rolling: true,
      waitBeganAt: timestampFromMs(Date.now()),
      waitedMs: 0n,
    });
    clock.sync([held], Date.now());
    expect(clock.secondsLeft('w1', Date.now(), Date.now())).toBe(ROLLING_WAIT_SECONDS);
    vi.advanceTimersByTime(AUTO_PASS_SECONDS * MS);
    clock.sync([held], Date.now());
    expect(clock.secondsLeft('w1', Date.now(), Date.now())).toBe(
      ROLLING_WAIT_SECONDS - AUTO_PASS_SECONDS,
    );
  });

  it("counts a marked readied window from the server's waited_ms and the time since it was read, not from this device's clock (#857)", () => {
    const clock = new AutoPassClock();
    // This device's clock is an hour behind the server's: wait_began_at is an hour ahead of it.
    const held = win('w1', ReactionKind.READIED, {
      rolling: true,
      waitBeganAt: timestampFromMs(Date.now() + 3_600_000),
      openMs: 30_000n,
      waitedMs: 30_000n,
    });
    clock.sync([held], Date.now());
    expect(clock.secondsLeft('w1', Date.now(), Date.now())).toBe(ROLLING_WAIT_SECONDS - 30);
    vi.advanceTimersByTime(10 * MS);
    clock.sync([held], Date.now());
    expect(clock.secondsLeft('w1', Date.now(), Date.now())).toBe(ROLLING_WAIT_SECONDS - 40);
    vi.advanceTimersByTime(5 * MS);
    expect(clock.secondsLeft('w1', Date.now(), Date.now())).toBe(ROLLING_WAIT_SECONDS - 45);
  });

  it('tells the player who is choosing the targets how long the table waits', () => {
    expect(playerChoosingText(120)).toBe(
      'Você está escolhendo: a mesa espera 2 min. Depois disso, passa sozinho.',
    );
  });

  it('says it to the master and to the player, with minutes', () => {
    expect(rollingText(112)).toBe('Rolando… passa sozinho em 112 s');
    expect(playerRollingText(112)).toContain('a mesa espera 1 min 52 s');
    expect(playerRollingText(120)).toContain('a mesa espera 2 min.');
    expect(playerRollingText(45)).toContain('a mesa espera 45 s.');
  });
});
