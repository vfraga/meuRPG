import { LiveSessionEvents } from './live-session-events';

/** The handlers of the page's stream, with the rest of the page faked: only what a re-read touches. */
function setup(readSnapshot: () => Promise<boolean>, openCombat: boolean) {
  const touchLog = vi.fn();
  const calls: string[] = [];
  const services = {
    xpChanges: { bump: () => calls.push('xp') },
    spellCatalog: { forget: () => calls.push('catalog') },
    favor: { follow: () => calls.push('favor'), refresh: () => calls.push('favor-refresh') },
  };
  const parts = {
    scene: { refresh: () => undefined },
    trapBoard: { refresh: () => calls.push('traps'), refreshDamages: () => undefined },
    conversation: { sync: () => calls.push('conversation') },
    combat: { touchLog, encounter: () => (openCombat ? { id: 'e1', revision: 3 } : null) },
    mapState: { refresh: () => undefined },
  };
  const ticks = { held: 0, recheck: 0 };
  const state = {
    heldRollsTick: { update: () => (ticks.held += 100) },
    heldRollsRecheck: { update: (f: (n: number) => number) => (ticks.recheck = f(ticks.recheck)) },
    currentMapId: () => 'm1',
    isMaster: () => false,
    vitals: Object.assign(() => [], { update: () => undefined }),
  };
  const loader = {
    loadMageArmor: vi.fn(),
    readSnapshot: vi.fn(readSnapshot),
    scheduleVision: vi.fn(),
    loadCombat: vi.fn(),
  };
  const view = { inTheatre: () => false };
  const events = new LiveSessionEvents(
    services as never,
    state as never,
    parts as never,
    view as never,
    loader as never,
  );
  const priv = events as unknown as {
    sessionHandlers(
      c: string,
      g: number,
    ): {
      onBehind(): Promise<boolean>;
      onReady(): void;
      onVitals(v: unknown): void;
      onHeldRollsChanged(): void;
      onSpellCastsChanged(): void;
    };
    mapHandlers(g: number): {
      onVisionChanged(mapId: string): void;
      onMapChanged(mapId: string): void;
    };
    tableHandlers(): { onSceneChanged(): void; onStageChanged(): void };
    combatHandlers(g: number): {
      onEncounterChanged(c: { encounterId: string; revision: number }): void;
    };
  };
  return { priv, loader, touchLog, calls, ticks };
}

describe('LiveSessionEvents: a heartbeat ahead of the stream', () => {
  it('reads what a `ready` reads and answers with whether the snapshot worked', async () => {
    for (const worked of [true, false]) {
      const { priv, loader, calls } = setup(() => Promise.resolve(worked), true);
      expect(await priv.sessionHandlers('c1', 1).onBehind()).toBe(worked);
      expect(loader.readSnapshot).toHaveBeenCalledTimes(1);
      expect(calls).toEqual(['xp', 'catalog', 'traps', 'favor', 'conversation']);
    }
  });
});

describe('LiveSessionEvents: reading the whole combat log', () => {
  it('asks for it on a vision hint and a hint with no revision while a combat is open', () => {
    const { priv, touchLog } = setup(() => Promise.resolve(true), true);
    priv.mapHandlers(1).onVisionChanged('m1');
    priv.combatHandlers(1).onEncounterChanged({ encounterId: 'e1', revision: 0 });
    expect(touchLog).toHaveBeenCalledTimes(2);
    expect(touchLog).toHaveBeenCalledWith(true);
  });

  it('leaves the flag alone when no combat is open', () => {
    const { priv, touchLog } = setup(() => Promise.resolve(true), false);
    priv.mapHandlers(1).onVisionChanged('m1');
    priv.combatHandlers(1).onEncounterChanged({ encounterId: 'e1', revision: 0 });
    expect(touchLog).not.toHaveBeenCalled();
  });
});

describe('LiveSessionEvents: the questions of the held rolls', () => {
  it('moves the recheck, never the held-rolls tick, when a map, a vision, a scene or a stage changed', () => {
    const { priv, ticks } = setup(() => Promise.resolve(true), false);
    priv.mapHandlers(1).onMapChanged('m2');
    priv.mapHandlers(1).onVisionChanged('m2');
    priv.tableHandlers().onSceneChanged();
    priv.tableHandlers().onStageChanged();
    expect(ticks.recheck).toBe(4);
    expect(ticks.held).toBe(0);
  });

  it('moves the held-rolls tick for the hint that says the questions changed', () => {
    const { priv, ticks } = setup(() => Promise.resolve(true), false);
    priv.sessionHandlers('c1', 1).onHeldRollsChanged();
    expect(ticks.held).toBe(100);
    expect(ticks.recheck).toBe(0);
  });
});

describe("LiveSessionEvents: the master's Inspiração (RN-43)", () => {
  it('follows the session on a ready, and again after a lost hint', async () => {
    const { priv, calls } = setup(() => Promise.resolve(true), false);
    priv.sessionHandlers('c1', 1).onReady();
    await priv.sessionHandlers('c1', 1).onBehind();
    expect(calls.filter((c) => c === 'favor')).toHaveLength(2);
  });

  it('reads who has it again on the vitals hint, the only one a grant tells', () => {
    const { priv, calls } = setup(() => Promise.resolve(true), false);
    priv.sessionHandlers('c1', 1).onVitals({ characterId: 'a' });
    expect(calls).toContain('favor-refresh');
  });
});

describe('LiveSessionEvents: a save that starts or stops failing with no die', () => {
  /** The stream handlers over real vitals, with what the two reads move. */
  function page() {
    const scene = vi.fn();
    let checks = 0;
    let casts = 0;
    let vitals: readonly { characterId: string; hitPointsCurrent: number; revision: number }[] = [
      { characterId: 't', hitPointsCurrent: 8, revision: 1 },
    ];
    const state = {
      vitals: Object.assign(() => vitals, {
        update: (f: (v: typeof vitals) => typeof vitals) => (vitals = f(vitals)),
      }),
      groupCheckTick: { update: () => checks++ },
      castsTick: { update: () => casts++ },
    };
    const events = new LiveSessionEvents(
      { favor: { refresh: () => undefined } } as never,
      state as never,
      { scene: { refresh: scene } } as never,
      {} as never,
      { loadMageArmor: () => undefined, scheduleVision: () => undefined } as never,
    );
    const handlers = (
      events as unknown as {
        sessionHandlers(
          c: string,
          g: number,
        ): { onVitals(v: unknown): void; onSpellCastsChanged(): void };
      }
    ).sessionHandlers('c1', 1);
    const hp = (hitPointsCurrent: number, revision: number) =>
      handlers.onVitals({ characterId: 't', hitPointsCurrent, revision });
    return { handlers, hp, scene, checks: () => checks, casts: () => casts };
  }

  it('reads the scene and the group check again when a character goes to 0 and when it comes up', () => {
    const { hp, scene, checks } = page();
    hp(0, 2);
    expect(scene).toHaveBeenCalledTimes(1);
    expect(checks()).toBe(1);
    hp(5, 3);
    expect(scene).toHaveBeenCalledTimes(2);
    expect(checks()).toBe(2);
  });

  it('reads nothing for hit points that change above 0, an old copy or a character new to the page', () => {
    const { handlers, hp, scene, checks } = page();
    hp(3, 2);
    hp(0, 1);
    handlers.onVitals({ characterId: 'x', hitPointsCurrent: 0, revision: 1 });
    expect(scene).not.toHaveBeenCalled();
    expect(checks()).toBe(0);
  });

  it('reads both again on the hint of the effects, the one a condition put on or off outside a combat gives', () => {
    const { handlers, scene, checks, casts } = page();
    handlers.onSpellCastsChanged();
    expect(casts()).toBe(1);
    expect(scene).toHaveBeenCalledTimes(1);
    expect(checks()).toBe(1);
  });
});
