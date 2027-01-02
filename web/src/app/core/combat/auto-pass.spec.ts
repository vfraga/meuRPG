import { signal } from '@angular/core';
import { TestBed } from '@angular/core/testing';
import { timestampFromMs } from '@bufbuild/protobuf/wkt';
import { vi } from 'vitest';

import {
  CombatantKind,
  type Encounter,
  HeldRollKind,
  ReactionBusy,
  ReactionKind,
  ReactionRollKind,
  ReactionWindowStatus,
  ReadiedKind,
} from '../../../gen/meurpg/play/v1/combat_pb';
import { MasterAutoPass, autoPassOffers, masterWaitNote } from './auto-pass';
import { CombatState } from './combat-state';
import { combatant, encounter, reactionWindow } from './combat-testing';
import { AUTO_PASS_SECONDS } from './reaction-autopass';
import { beginReleaseWait } from './release-mark';
import { masterRowWait } from './readied-wait';

/** A start the server gave: the window passes by itself. */
const opened = { openedAt: timestampFromMs(1000), openMs: 0n };
const toren = combatant({ id: 't', label: 'Toren', kind: CombatantKind.PLAYER, mine: true });
const goblin = combatant({ id: 'g', label: 'Goblin' });
const shield = (id = 'w1') =>
  reactionWindow({
    id,
    kind: ReactionKind.SHIELD,
    reactorId: 't',
    reactorLabel: 'Toren',
    reactorIsPlayer: true,
    answerNow: true,
    ...opened,
  } as never);
const offer = (id: string, reactorId: string) =>
  ({ id, reactorId, moverId: 'g', forYou: true }) as never;
/** The entry of an offer in the reaction windows, which carries its start. */
const offerWindow = (o: { id: string }, startMs = 1000) =>
  reactionWindow({
    id: o.id,
    kind: ReactionKind.OPPORTUNITY,
    ...opened,
    openedAt: timestampFromMs(startMs),
  } as never);
const withOffers = (
  windows: ReturnType<typeof reactionWindow>[],
  offers: readonly { id: string }[],
  startMs?: number,
) => [...windows, ...offers.map((o) => offerWindow(o, startMs))];
const withWindows = (over: Partial<Encounter> = {}) =>
  encounter({
    revision: 2,
    combatants: [toren, goblin],
    ...over,
    reactionWindows: withOffers(over.reactionWindows ?? [shield()], over.opportunityOffers ?? []),
  });

function setup(opts: { master?: boolean; enc?: Encounter } = {}) {
  vi.useFakeTimers({ now: new Date('2026-10-16T12:00:00Z') });
  const state = new CombatState();
  state.apply(opts.enc ?? withWindows());
  const master = signal(opts.master ?? true);
  const pass = TestBed.runInInjectionContext(
    () =>
      new MasterAutoPass({
        encounter: () => state.shown(),
        isMaster: () => master(),
      }),
  );
  TestBed.tick();
  return { pass, state, master };
}

describe('MasterAutoPass', () => {
  afterEach(() => vi.useRealTimers());

  it('counts down the optional reaction of a player to 0: the server passes it', async () => {
    const { pass } = setup();
    expect(pass.windowsLeft()).toEqual({ w1: AUTO_PASS_SECONDS });
    await vi.advanceTimersByTimeAsync(10_000);
    expect(pass.windowsLeft()).toEqual({ w1: AUTO_PASS_SECONDS - 10 });
    await vi.advanceTimersByTimeAsync(30_000);
    expect(pass.windowsLeft()).toEqual({ w1: 0 });
  });

  it('runs no clock on a player’s screen', async () => {
    const { pass } = setup({ master: false });
    expect(pass.windowsLeft()).toEqual({});
    await vi.advanceTimersByTimeAsync(40_000);
    expect(vi.getTimerCount()).toBe(0);
  });

  it('stops the timer when nothing waits any more', async () => {
    const { state } = setup();
    expect(vi.getTimerCount()).toBe(1);
    state.apply(withWindows({ revision: 3, reactionWindows: [] }));
    TestBed.tick();
    expect(vi.getTimerCount()).toBe(0);
  });

  it('counts down the opportunity attacks of a player’s character, never the master’s own', async () => {
    const enc = withWindows({
      reactionWindows: [],
      opportunityOffers: [offer('o1', 't'), offer('o2', 'g')],
    });
    expect(autoPassOffers(enc).map((o) => o.id)).toEqual(['o1']);
    const { pass } = setup({ enc });
    expect(pass.offersLeft()).toEqual({ o1: AUTO_PASS_SECONDS });
    await vi.advanceTimersByTimeAsync(40_000);
    expect(pass.offersLeft()).toEqual({ o1: 0 });
  });

  it('counts the readied 120 s on a monotonic clock: a wall-clock jump of +1 h mid-wait does not pass the window', async () => {
    const t0 = Date.parse('2026-10-16T12:00:00Z');
    const held = reactionWindow({
      id: 'r1',
      kind: ReactionKind.READIED,
      reactorId: 't',
      reactorIsPlayer: true,
      answerNow: true,
      rolling: true,
      openedAt: timestampFromMs(t0),
      openMs: 10_000n,
      waitBeganAt: timestampFromMs(t0),
      waitedMs: 10_000n,
    } as never);
    const { pass } = setup({ enc: withWindows({ reactionWindows: [held] }) });
    expect(pass.windowsLeft()).toEqual({ r1: 110 });
    await vi.advanceTimersByTimeAsync(5000);
    vi.setSystemTime(t0 + 3_600_000);
    await vi.advanceTimersByTimeAsync(5000);
    expect(pass.windowsLeft()).toEqual({ r1: 100 });
  });

  describe("the master's release beginning a readied window's wait (#857)", () => {
    const T0 = Date.parse('2026-10-16T12:00:00Z');
    const readied = (over: object = {}) =>
      reactionWindow({
        id: 'r1',
        kind: ReactionKind.READIED,
        reactorId: 't',
        reactorLabel: 'Toren',
        reactorIsPlayer: true,
        answerNow: true,
        ...opened,
        ...over,
      } as never);
    const began = (ms: number) => ({
      waitBeganAt: timestampFromMs(T0 + 29_000 - ms),
      waitedMs: BigInt(ms),
      openMs: BigInt(ms),
    });
    const ids = { campaignId: 'c', encounterId: 'enc', windowId: 'r1' };

    it('follows the wait the server began with his call: 120 s, not 30 s', async () => {
      const { pass, state } = setup({ enc: withWindows({ reactionWindows: [readied()] }) });
      await vi.advanceTimersByTimeAsync(29_000);
      await beginReleaseWait(
        {
          markReactionRolling: async () =>
            withWindows({
              revision: 9,
              reactionWindows: [readied({ rolling: false, ...began(29_000) })],
            }),
        } as never,
        ids,
        (e) => state.apply(e),
      );
      TestBed.tick();
      await vi.advanceTimersByTimeAsync(5000);
      expect(pass.windowsLeft()['r1']).toBeGreaterThan(80);
      await vi.advanceTimersByTimeAsync(90_000);
      expect(pass.windowsLeft()['r1']).toBe(0);
    });

    it('a second master screen reading the wait the first began counts 120 s, not 30 s, and its row is "Esperando", never "No mapa"', async () => {
      const w = readied({ rolling: false, waitBeganAt: timestampFromMs(T0), waitedMs: 0n });
      const { pass } = setup({ enc: withWindows({ reactionWindows: [w] }) });
      await vi.advanceTimersByTimeAsync(31_000);
      expect(masterRowWait('Toren', false, pass.windowsLeft()['r1']).text).toBe(
        'Esperando Toren · passa sozinho em 1 min 29 s',
      );
      await vi.advanceTimersByTimeAsync(90_000);
      expect(pass.windowsLeft()['r1']).toBe(0);
    });
  });

  it('holds the window the master is answering, that window only, and counts him 30 s once he goes back (#938)', async () => {
    const held = signal<ReadonlySet<string>>(new Set());
    vi.useFakeTimers();
    TestBed.resetTestingModule();
    const state = new CombatState();
    state.apply(
      withWindows({
        reactionWindows: ['w1', 'w2'].map((id) =>
          reactionWindow({
            id,
            kind: ReactionKind.SHIELD,
            reactorIsPlayer: true,
            answerNow: true,
            ...opened,
          } as never),
        ),
      }),
    );
    const pass = TestBed.runInInjectionContext(
      () =>
        new MasterAutoPass({
          encounter: () => state.encounter(),
          isMaster: () => true,
          held: () => held(),
        }),
    );
    TestBed.tick();
    await vi.advanceTimersByTimeAsync(20_000);
    held.set(new Set(['w1']));
    TestBed.tick();
    await vi.advanceTimersByTimeAsync(30_000);
    held.set(new Set());
    TestBed.tick();
    expect(pass.windowsLeft()['w1']).toBe(30);
    await vi.advanceTimersByTimeAsync(1000);
    expect(pass.windowsLeft()).toEqual({ w1: 29, w2: 0 });
    await vi.advanceTimersByTimeAsync(29_000);
    expect(pass.windowsLeft()['w1']).toBe(0);
  });

  it('stops the timer with the screen', () => {
    setup();
    expect(vi.getTimerCount()).toBe(1);
    TestBed.resetTestingModule();
    expect(vi.getTimerCount()).toBe(0);
  });
});

describe('MasterAutoPass with an offer whose attack was rolled and waits (#1580)', () => {
  afterEach(() => vi.useRealTimers());

  const held = (kind: HeldRollKind, targetId: string) => ({ kind, targetId }) as never;
  const attackWindow = (
    kind: ReactionKind,
    rollKind = ReactionRollKind.ATTACK,
    over: object = {},
  ) =>
    reactionWindow({
      id: 'hw',
      kind,
      trigger: { actorId: 't', targetId: 'g', rollKind },
      ...over,
    } as never);
  const wolf = combatant({ id: 'w', label: 'Lobo', kind: CombatantKind.CREATURE });
  const facing = (
    over: {
      offers?: never[];
      held?: unknown;
      wolfHeld?: unknown;
      windows?: ReturnType<typeof reactionWindow>[];
      revision?: number;
      /** The start of the offers' wait: the server restarts it when it drops the held attack or its die. */
      startMs?: number;
    } = {},
  ) =>
    encounter({
      revision: over.revision ?? 2,
      combatants: [
        { ...toren, heldRollOffer: over.held } as typeof toren,
        goblin,
        { ...wolf, heldRollOffer: over.wolfHeld } as typeof wolf,
      ],
      reactionWindows: withOffers(
        over.windows ?? [],
        (over.offers ?? [offer('o1', 't')]) as never,
        over.startMs,
      ),
      opportunityOffers: over.offers ?? [offer('o1', 't')],
    });
  const weaponOnGoblin = held(HeldRollKind.WEAPON_ATTACK, 'g');

  it.each([
    ['the reactor\u2019s own question', { held: weaponOnGoblin }],
    ['a Cutting Words window', { windows: [attackWindow(ReactionKind.CUTTING_WORDS)] }],
    ['a Protection window', { windows: [attackWindow(ReactionKind.PROTECTION)] }],
    ['the master\u2019s check', { windows: [attackWindow(ReactionKind.MASTER_CHECK)] }],
  ])('leaves it off the clock while it waits on %s', async (_, over) => {
    const enc = facing(over);
    expect(autoPassOffers(enc)).toEqual([]);
    const { pass } = setup({ enc });
    expect(pass.offersLeft()).toEqual({});
  });

  it.each([
    ['a held save', { held: held(HeldRollKind.EFFECT_SAVE, 'g') }],
    ['a weapon attack on another target', { held: held(HeldRollKind.WEAPON_ATTACK, 'w') }],
    ['another reactor\u2019s held attack', { wolfHeld: weaponOnGoblin }],
    [
      'a window of another actor\u2019s attack',
      {
        windows: [
          attackWindow(ReactionKind.CUTTING_WORDS, ReactionRollKind.ATTACK, {
            trigger: { actorId: 'w', targetId: 'g', rollKind: ReactionRollKind.ATTACK },
          }),
        ],
      },
    ],
    [
      'a window of an attack on another target',
      {
        windows: [
          attackWindow(ReactionKind.CUTTING_WORDS, ReactionRollKind.ATTACK, {
            trigger: { actorId: 't', targetId: 'w', rollKind: ReactionRollKind.ATTACK },
          }),
        ],
      },
    ],
    [
      'a window of a test',
      { windows: [attackWindow(ReactionKind.CUTTING_WORDS, ReactionRollKind.TEST)] },
    ],
    [
      'a window of a damage',
      { windows: [attackWindow(ReactionKind.CUTTING_WORDS, ReactionRollKind.DAMAGE)] },
    ],
    [
      'a closed window',
      {
        windows: [
          attackWindow(ReactionKind.CUTTING_WORDS, ReactionRollKind.ATTACK, {
            status: ReactionWindowStatus.ANSWERED,
          }),
        ],
      },
    ],
  ])('keeps it on the clock beside %s', (_, over) => {
    const { pass } = setup({ enc: facing(over) });
    expect(pass.offersLeft()).toEqual({ o1: AUTO_PASS_SECONDS });
  });

  it('counts again from the read that brings the start back once the attack stops waiting', async () => {
    const { pass, state } = setup({ enc: facing() });
    await vi.advanceTimersByTimeAsync(20_000);
    state.apply(facing({ revision: 3, held: weaponOnGoblin }));
    TestBed.tick();
    expect(pass.offersLeft()).toEqual({});
    await vi.advanceTimersByTimeAsync(40_000);

    // The server dropped the held attack or its die: the offer's wait starts again.
    state.apply(facing({ revision: 4, startMs: 61_000 }));
    TestBed.tick();
    expect(pass.offersLeft()).toEqual({ o1: AUTO_PASS_SECONDS });
    await vi.advanceTimersByTimeAsync(30_000);
    expect(pass.offersLeft()).toEqual({ o1: 0 });
  });

  it('counts the offer of a player’s creature to 0', async () => {
    const enc = facing({ offers: [offer('o3', 'w')] });
    const { pass } = setup({ enc });
    expect(pass.offersLeft()).toEqual({ o3: AUTO_PASS_SECONDS });
    await vi.advanceTimersByTimeAsync(40_000);
    expect(pass.offersLeft()).toEqual({ o3: 0 });
  });

  it('counts only the offer whose attack does not wait', async () => {
    const enc = facing({ offers: [offer('o1', 't'), offer('o3', 'w')], held: weaponOnGoblin });
    const { pass } = setup({ enc });
    expect(pass.offersLeft()).toEqual({ o3: AUTO_PASS_SECONDS });
    await vi.advanceTimersByTimeAsync(40_000);
    expect(pass.offersLeft()).toEqual({ o3: 0 });
  });
});

describe('masterWaitNote', () => {
  it('says what the master waits for on a reaction of a player, with the time left of its automatic pass', () => {
    const e = withWindows();
    const plain = masterWaitNote(e, {});
    expect(plain).not.toBe('');
    expect(plain).not.toContain('Passa sozinho');
    expect(masterWaitNote(e, { w1: 12 })).toBe(`${plain} \u00b7 passa sozinho em 12 s`);
  });

  it('says nothing when nothing waits', () => {
    expect(masterWaitNote(encounter({ combatants: [toren, goblin] }), {})).toBe('');
  });

  it('names the player an opportunity attack waits for, before any reaction', () => {
    const theirs = { id: 'o1', reactorId: 't', reactorLabel: 'Toren', moverId: 'g', forYou: true };
    const e = withWindows({ opportunityOffers: [theirs as never] });
    expect(masterWaitNote(e, { w1: 5 })).toBe('Esperando a reação de Toren · passa sozinho em 5 s');
  });
});

describe("masterWaitNote of a readied window's wait (#857, 857-08 card 7)", () => {
  const readied = (over: object = {}) =>
    reactionWindow({
      id: 'r1',
      kind: ReactionKind.READIED,
      reactorId: 'p',
      reactorLabel: 'Pensantus',
      reactorIsPlayer: true,
      answerNow: true,
      ...over,
    } as never);
  const pen = combatant({ id: 'p', label: 'Pensantus', kind: CombatantKind.PLAYER });

  it('says "Esperando a reação de Pensantus" and the time left before the player is on the map', () => {
    const e = encounter({ combatants: [pen, goblin], reactionWindows: [readied()] });
    expect(masterWaitNote(e, { r1: 24 })).toBe(
      'Esperando a reação de Pensantus · passa sozinho em 24 s',
    );
  });

  it('says no time while the master has the roll step open, before and after the 2 minutes', () => {
    const e = encounter({ combatants: [pen, goblin], reactionWindows: [readied()] });
    for (const left of [24, 0]) {
      expect(masterWaitNote(e, { r1: left }, undefined, new Set(['r1']))).toBe(
        'Você responde por Pensantus',
      );
    }
  });

  it("asks the master's roll of Repreensão Infernal without a clock", () => {
    const save = readied({
      kind: ReactionKind.HELLISH_REBUKE,
      secondStep: true,
      prompt: { case: 'hellishRebukeSave', value: { aggressorLabel: 'Ogro' } },
    });
    const e = encounter({ combatants: [pen, goblin], reactionWindows: [save] });
    expect(masterWaitNote(e, { r1: 8 })).toBe('Falta o teste do Ogro');
  });

  it("keeps the master's missing roll while a readied window counts", () => {
    const save = readied({
      id: 'hr',
      kind: ReactionKind.HELLISH_REBUKE,
      secondStep: true,
      prompt: { case: 'hellishRebukeSave', value: { aggressorLabel: 'Ogro' } },
    });
    const e = encounter({ combatants: [pen, goblin], reactionWindows: [readied(), save] });
    expect(masterWaitNote(e, { r1: 108 })).toBe('Falta o teste do Ogro e a reação de Pensantus');
  });

  const holding = (kind: ReadiedKind) =>
    combatant({
      id: 'p',
      label: 'Pensantus',
      kind: CombatantKind.PLAYER,
      readied: { id: 'h1', kind } as never,
    });

  it('says the player is on the map, with the 2 minutes counted as minutes, for a held move', () => {
    const e = encounter({
      combatants: [holding(ReadiedKind.MOVE), goblin],
      reactionWindows: [readied({ rolling: true })],
    });
    expect(masterWaitNote(e, { r1: 108 })).toBe(
      'Pensantus está no mapa · passa sozinho em 1 min 48 s',
    );
  });

  it('does not say "no mapa" for the mark of a player who only chooses targets in the window', () => {
    const e = encounter({
      combatants: [holding(ReadiedKind.ATTACK), goblin],
      reactionWindows: [readied({ rolling: true })],
    });
    expect(masterWaitNote(e, { r1: 108 })).toBe(
      'Esperando a reação de Pensantus · passa sozinho em 1 min 48 s',
    );
  });

  it('says who rolls while the player types the dice (#938)', () => {
    const e = withWindows({
      reactionWindows: [
        reactionWindow({
          id: 'r1',
          kind: ReactionKind.READIED,
          reactorLabel: 'Pensantus',
          reactorIsPlayer: true,
          answerNow: true,
          rolling: true,
          busy: ReactionBusy.DICE,
        } as never),
      ],
    });
    expect(masterWaitNote(e, { r1: 91 }, () => true)).toBe(
      'Pensantus rola o dado · passa sozinho em 1 min 31 s',
    );
  });

  it('says it for a held spell the caller knows is placed on the map', () => {
    const e = encounter({
      combatants: [holding(ReadiedKind.SPELL), goblin],
      reactionWindows: [readied({ rolling: true })],
    });
    expect(masterWaitNote(e, { r1: 108 }, () => true)).toBe(
      'Pensantus está no mapa · passa sozinho em 1 min 48 s',
    );
  });

  it('says it again as the same wait once the player is back from the map', () => {
    const e = encounter({
      combatants: [pen, goblin],
      reactionWindows: [readied({ rolling: false })],
    });
    expect(masterWaitNote(e, { r1: 72 })).toBe(
      'Esperando a reação de Pensantus · passa sozinho em 1 min 12 s',
    );
  });
});
