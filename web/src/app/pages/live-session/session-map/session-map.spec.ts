import { TestBed } from '@angular/core/testing';
import { MatBottomSheet } from '@angular/material/bottom-sheet';
import { MatDialog } from '@angular/material/dialog';
import { By } from '@angular/platform-browser';
import { provideRouter } from '@angular/router';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

import { MapState, tokenKey } from '../../../core/maps/map-state';
import { MapsClient } from '../../../core/maps/maps-client';
import { LightPresets } from '../../../core/maps/light-presets';
import { SceneClient } from '../../../core/play/scene-client';
import { mapMessage, mapPoint, mapResponse, mapToken } from '../../../core/maps/maps-testing';
import { create } from '@bufbuild/protobuf';

import { MapPointKind, MapRefSchema } from '../../../../gen/meurpg/maps/v1/maps_pb';
import { MapView } from '../../../shared/map-view/map-view';
import { LiveSessionSource } from '../../../core/play/live-session.types';
import { SessionMap } from './session-map';
import { TokenMover } from '../../../core/maps/token-mover';
import { MapMoveStop } from '../../../../gen/meurpg/maps/v1/maps_pb';
import { NOTICE_MS } from '../player-move/player-move';
import { Subject } from 'rxjs';

describe('SessionMap moving tokens outside combat (B2)', () => {
  async function mount() {
    const tor = mapToken('tor', 'Tor', { xBp: 2000, yBp: 2000 });
    const brisa = mapToken('brisa', 'Brisa', { xBp: 3000, yBp: 2000 });
    const state = new MapState(async () =>
      mapResponse(
        mapMessage('map-1', 'Torre', { revealed: true, gridColumns: 20, gridRows: 20 }),
        [],
        [tor, brisa],
      ),
    );
    await state.open('map-1');
    const moveTokens = vi.fn(
      async (_c: string, _m: string, ids: readonly string[], xBp: number, yBp: number) => ({
        moved: true,
        blocked: '',
        results: ids.map((id) => ({
          characterId: id,
          name: id,
          xBp,
          yBp,
          asked: 4,
          moved: 2,
          stopped: MapMoveStop.NO_PASS,
        })),
      }),
    );
    const mover = new TokenMover({ moveTokens }, state, () => 'camp-1');
    TestBed.configureTestingModule({
      providers: [
        provideRouter([]),
        { provide: MapsClient, useValue: { placeToken: vi.fn() } },
        { provide: LiveSessionSource, useValue: {} },
        { provide: SceneClient, useValue: {} },
      ],
    });
    const fixture = TestBed.createComponent(SessionMap);
    fixture.componentRef.setInput('campaignId', 'camp-1');
    fixture.componentRef.setInput('state', state);
    fixture.componentRef.setInput('mapId', 'map-1');
    fixture.componentRef.setInput('isMaster', true);
    fixture.componentRef.setInput('mover', mover);
    fixture.detectChanges();
    const view = fixture.debugElement.query(By.directive(MapView)).componentInstance as MapView;
    return { state, view, fixture, mover, moveTokens };
  }

  it('asks the server to walk a dragged character token instead of putting it where it was dropped', async () => {
    const { view, moveTokens, mover, state } = await mount();
    view.moved.emit({ kind: 'token', id: 'tor', xBp: 5000, yBp: 2000 });
    await Promise.resolve();
    await Promise.resolve();
    expect(moveTokens).toHaveBeenCalledWith('camp-1', 'map-1', ['tor'], 5000, 2000);
    expect(state.tokens().find((t) => t.characterId === 'tor')).toMatchObject({ xBp: 5000 });
    expect(mover.last()?.notice.lead).toBe('O movimento parou antes.');
  });

  it('chooses a token on a click, adds one on Shift, and a click on a square is the destination', async () => {
    const { view, mover, fixture } = await mount();
    view.tokenPick.emit({ id: 'tor', additive: false });
    view.tokenPick.emit({ id: 'brisa', additive: true });
    expect(mover.selected()).toEqual(['tor', 'brisa']);
    view.emptyClick.emit({ xBp: 7000, yBp: 7000 });
    expect(mover.target()).not.toBeNull();
    fixture.detectChanges();
    expect(fixture.nativeElement.querySelector('app-move-overlay')).not.toBeNull();
    expect(fixture.nativeElement.querySelectorAll('app-move-overlay .ring')).toHaveLength(3);
  });
});

describe("SessionMap, the player's side of moving tokens (C9)", () => {
  async function mount(playersMove: boolean) {
    const brisa = mapToken('brisa', 'Brisa', { mine: true, xBp: 2000, yBp: 2000 });
    const pens = mapToken('pens', 'Pensantus', { xBp: 3000, yBp: 2000 });
    const state = new MapState(async () =>
      mapResponse(
        mapMessage('map-1', 'Estrada', {
          revealed: true,
          gridColumns: 20,
          gridRows: 20,
          playersMoveTokens: playersMove,
        }),
        [],
        [brisa, pens],
      ),
    );
    await state.open('map-1');
    const moveTokens = vi.fn(
      async (_c: string, _m: string, ids: readonly string[], xBp: number, yBp: number) => ({
        moved: true,
        blocked: '',
        results: ids.map((id) => ({
          characterId: id,
          name: 'Brisa',
          xBp,
          yBp,
          asked: 3,
          moved: 3,
          stopped: MapMoveStop.UNSPECIFIED,
        })),
      }),
    );
    const mover = new TokenMover(
      { moveTokens },
      state,
      () => 'camp-1',
      () => false,
    );
    TestBed.configureTestingModule({
      providers: [
        provideRouter([]),
        { provide: MapsClient, useValue: { placeToken: vi.fn() } },
        { provide: LiveSessionSource, useValue: {} },
        { provide: SceneClient, useValue: {} },
      ],
    });
    const fixture = TestBed.createComponent(SessionMap);
    fixture.componentRef.setInput('campaignId', 'camp-1');
    fixture.componentRef.setInput('state', state);
    fixture.componentRef.setInput('mapId', 'map-1');
    fixture.componentRef.setInput('isMaster', false);
    fixture.componentRef.setInput('mover', mover);
    fixture.detectChanges();
    const view = fixture.debugElement.query(By.directive(MapView)).componentInstance as MapView;
    return { fixture, view, moveTokens, el: fixture.nativeElement as HTMLElement };
  }

  it('with the switch off says "O mestre move os tokens agora." and has no way to move', async () => {
    const { el, fixture } = await mount(false);
    expect(el.querySelector('app-player-move')?.textContent).toContain(
      'O mestre move os tokens agora.',
    );
    expect(el.querySelector('.pm__go')).toBeNull();
    expect(
      fixture.debugElement.query(By.directive(MapView)).componentInstance.onlyToken(),
    ).toBeNull();
  });

  it('with the switch on offers "Mover Brisa" and lets her drag her own token only: the server walks it', async () => {
    const { el, view, moveTokens } = await mount(true);
    expect(el.querySelector('.pm__go')?.textContent).toContain('Mover Brisa');
    expect(view.onlyToken()).toBe('brisa');
    view.moved.emit({ kind: 'token', id: 'brisa', xBp: 5000, yBp: 2000 });
    await Promise.resolve();
    await Promise.resolve();
    expect(moveTokens).toHaveBeenCalledWith('camp-1', 'map-1', ['brisa'], 5000, 2000);
    view.moved.emit({ kind: 'token', id: 'pens', xBp: 5000, yBp: 5000 });
    await Promise.resolve();
    expect(moveTokens).toHaveBeenCalledTimes(1);
  });

  it('puts no cover over the map that would steal the drag', async () => {
    const withSwitch = await mount(true);
    expect(withSwitch.el.querySelector('.map__cover')).toBeNull();
  });
});

describe('SessionMap dragging a token', () => {
  const placeToken = vi.fn();
  const raven = mapToken('pens', 'Nanquim', { creatureId: 'raven', xBp: 2000, yBp: 2000 });
  const owner = mapToken('pens', 'Pensantus', { mine: true, xBp: 6000, yBp: 6000 });

  async function mount(tokens = [raven, owner]) {
    const state = new MapState(async () =>
      mapResponse(mapMessage('map-1', 'Torre', { revealed: true }), [], tokens),
    );
    await state.open('map-1');
    const fixture = TestBed.createComponent(SessionMap);
    fixture.componentRef.setInput('campaignId', 'camp-1');
    fixture.componentRef.setInput('state', state);
    fixture.componentRef.setInput('mapId', 'map-1');
    fixture.componentRef.setInput('isMaster', true);
    fixture.detectChanges();
    const view = fixture.debugElement.query(By.directive(MapView)).componentInstance as MapView;
    return { state, view, fixture };
  }

  const at = (state: MapState, key: string) =>
    state
      .tokens()
      .filter((t) => tokenKey(t) === key)
      .map((t) => [t.xBp, t.yBp]);

  beforeEach(() => {
    placeToken.mockReset();
    placeToken.mockImplementation(async (_c, _m, id, xBp, yBp) => mapToken(id, 'x', { xBp, yBp }));
    TestBed.configureTestingModule({
      providers: [
        provideRouter([]),
        { provide: MapsClient, useValue: { placeToken } },
        { provide: LiveSessionSource, useValue: {} },
        { provide: SceneClient, useValue: {} },
      ],
    });
  });

  it('saves the move of a character token by its character id', async () => {
    const { state, view } = await mount([owner]);
    view.moved.emit({ kind: 'token', id: 'pens', xBp: 7000, yBp: 7000 });
    await Promise.resolve();
    expect(placeToken).toHaveBeenCalledWith('camp-1', 'map-1', 'pens', 7000, 7000);
    expect(at(state, 'pens')).toEqual([[7000, 7000]]);
  });

  it('saves the move of a creature token by its creature id', async () => {
    const { view } = await mount();
    view.moved.emit({ kind: 'token', id: 'raven', xBp: 3000, yBp: 3000 });
    await Promise.resolve();
    expect(placeToken).toHaveBeenCalledTimes(1);
    expect(placeToken).toHaveBeenCalledWith('camp-1', 'map-1', '', 3000, 3000, 'raven');
  });

  it("moves the owner's token, not its creature's, when the owner is dragged", async () => {
    const { state, view } = await mount();
    view.moved.emit({ kind: 'token', id: 'pens', xBp: 7000, yBp: 7000 });
    await Promise.resolve();
    expect(at(state, 'raven')).toEqual([[2000, 2000]]);
    expect(at(state, 'pens')).toEqual([[7000, 7000]]);
  });

  it('drops the banner of a refused move once a later move is saved', async () => {
    placeToken.mockRejectedValueOnce(new Error('refused'));
    const { view, fixture } = await mount([owner]);
    const banner = () => (fixture.nativeElement as HTMLElement).querySelector('[role="alert"]');
    view.moved.emit({ kind: 'token', id: 'pens', xBp: 7000, yBp: 7000 });
    await fixture.whenStable();
    fixture.detectChanges();
    expect(banner()).not.toBeNull();
    view.moved.emit({ kind: 'token', id: 'pens', xBp: 7100, yBp: 7100 });
    await fixture.whenStable();
    fixture.detectChanges();
    expect(banner()).toBeNull();
  });
});

describe('SessionMap: "Ir para <mapa>" on a Submapa point', () => {
  const setCurrentMap = vi.fn();

  async function mount() {
    const stairs = mapPoint('p-sub', 'Torre', {
      kind: MapPointKind.SUBMAP,
      revealed: true,
      targetMap: create(MapRefSchema, { id: 'map-2', name: 'Interior da torre' }),
    });
    const noTarget = mapPoint('p-none', 'Escada', { kind: MapPointKind.SUBMAP, revealed: true });
    const state = new MapState(async () =>
      mapResponse(mapMessage('map-1', 'Torre', { revealed: true }), [stairs, noTarget], []),
    );
    await state.open('map-1');
    const fixture = TestBed.createComponent(SessionMap);
    fixture.componentRef.setInput('campaignId', 'camp-1');
    fixture.componentRef.setInput('state', state);
    fixture.componentRef.setInput('mapId', 'map-1');
    fixture.componentRef.setInput('isMaster', true);
    const changed: (string | null)[] = [];
    fixture.componentInstance.currentChanged.subscribe((m) => changed.push(m));
    fixture.detectChanges();
    return { fixture, changed, el: fixture.nativeElement as HTMLElement };
  }

  beforeEach(() => {
    setCurrentMap.mockReset();
    TestBed.configureTestingModule({
      providers: [
        provideRouter([]),
        { provide: MapsClient, useValue: {} },
        { provide: LiveSessionSource, useValue: { setCurrentMap } },
        { provide: SceneClient, useValue: {} },
      ],
    });
  });

  const goButtons = (el: HTMLElement) =>
    Array.from(el.querySelectorAll<HTMLButtonElement>('.row__go'));

  it('offers it only on a Submapa point that has a destination', async () => {
    const { el } = await mount();
    expect(goButtons(el)).toHaveLength(1);
    expect(goButtons(el)[0].textContent).toContain('Ir para Interior da torre');
    expect(goButtons(el)[0].getAttribute('aria-label')).toBe(
      'Ir para Interior da torre, levando a sessão',
    );
  });

  it("changes the session's current map to the destination", async () => {
    setCurrentMap.mockResolvedValue('map-2');
    const { fixture, changed, el } = await mount();
    goButtons(el)[0].click();
    await fixture.whenStable();
    expect(setCurrentMap).toHaveBeenCalledWith('camp-1', 'map-2');
    expect(changed).toEqual(['map-2']);
  });

  it('says so when the session is over', async () => {
    const { ConnectError, Code } = await import('@connectrpc/connect');
    setCurrentMap.mockRejectedValue(new ConnectError('no', Code.FailedPrecondition));
    const { fixture, changed, el } = await mount();
    goButtons(el)[0].click();
    await fixture.whenStable();
    fixture.detectChanges();
    expect(changed).toEqual([]);
    expect(el.textContent).toContain('A sessão acabou: o mapa só muda durante a sessão.');
  });
});

describe("SessionMap: the master's tool tabs (C6-05)", () => {
  async function mount(tools: boolean) {
    const state = new MapState(async () =>
      mapResponse(mapMessage('map-1', 'Torre', { revealed: true }), [], []),
    );
    await state.open('map-1');
    const fixture = TestBed.createComponent(SessionMap);
    fixture.componentRef.setInput('campaignId', 'camp-1');
    fixture.componentRef.setInput('state', state);
    fixture.componentRef.setInput('mapId', 'map-1');
    fixture.componentRef.setInput('isMaster', true);
    fixture.componentRef.setInput('tools', tools);
    fixture.componentRef.setInput('counts', { tokens: 3, traps: 0, treasure: 2, encounters: 1 });
    fixture.detectChanges();
    return fixture.nativeElement as HTMLElement;
  }

  beforeEach(() => {
    TestBed.configureTestingModule({
      providers: [
        provideRouter([]),
        { provide: MapsClient, useValue: {} },
        { provide: LiveSessionSource, useValue: {} },
        { provide: SceneClient, useValue: {} },
      ],
    });
  });

  it('draws no tabs unless asked', async () => {
    expect((await mount(false)).querySelector('[role="tablist"]')).toBeNull();
  });

  it('names the tools, with their counts, and keeps every panel mounted', async () => {
    const el = await mount(true);
    const list = el.querySelector('[role="tablist"]')!;
    expect(list.getAttribute('aria-label')).toBe('Ferramentas do mapa');
    const names = Array.from(list.querySelectorAll('[role="tab"]'), (t) =>
      (t.querySelector('span')?.textContent ?? '').trim(),
    );
    expect(names).toEqual(
      expect.arrayContaining(['Pontos', 'Tokens', 'Armadilhas', 'Tesouro', 'Encontros']),
    );
    expect(el.querySelector('#map-tool-panel-pontos')?.hasAttribute('hidden')).toBe(false);
    expect(el.querySelector('#map-tool-panel-tokens')?.hasAttribute('hidden')).toBe(true);
  });
});

describe('SessionMap, the player on a phone (C5-01)', () => {
  afterEach(() => {
    vi.unstubAllGlobals();
  });
  const asPhone = (matches: boolean) => {
    vi.stubGlobal('matchMedia', () => ({
      matches,
      addEventListener: () => undefined,
      removeEventListener: () => undefined,
    }));
  };

  async function mount(searchable: boolean) {
    const state = new MapState(async () =>
      mapResponse(mapMessage('map-1', 'Cripta do Corvo', { revealed: true }), [], []),
    );
    await state.open('map-1');
    const fixture = TestBed.createComponent(SessionMap);
    fixture.componentRef.setInput('campaignId', 'camp-1');
    fixture.componentRef.setInput('state', state);
    fixture.componentRef.setInput('mapId', 'map-1');
    fixture.componentRef.setInput('searchable', searchable);
    fixture.detectChanges();
    return fixture.nativeElement as HTMLElement;
  }

  beforeEach(() =>
    TestBed.configureTestingModule({
      providers: [
        provideRouter([]),
        { provide: MapsClient, useValue: {} },
        { provide: LiveSessionSource, useValue: {} },
        { provide: SceneClient, useValue: {} },
      ],
    }),
  );

  it('is one row, "Mapa · Cripta do Corvo" with "Ver mapa" to the whole map, and no preview', async () => {
    asPhone(true);
    const el = await mount(false);
    expect(el.querySelector('.map-row__title')?.textContent?.trim()).toBe('Mapa · Cripta do Corvo');
    const open = el.querySelector('a.map-row__open') as HTMLAnchorElement;
    expect(open.textContent).toContain('Ver mapa');
    expect(open.getAttribute('href')).toBe('/campaigns/camp-1/maps/map-1?from=session');
    expect(el.querySelector('app-map-view')).toBeNull();
    expect(el.querySelector('.map__search')).toBeNull();
  });

  it('keeps "Procurar armadilhas" under the row', async () => {
    asPhone(true);
    const el = await mount(true);
    expect(el.querySelector('.map-row .map__search')?.textContent).toContain('Procurar armadilhas');
  });

  it('is the preview with "Ver mapa" on a computer', async () => {
    asPhone(false);
    const el = await mount(false);
    expect(el.querySelector('.map-row')).toBeNull();
    // "Mapa" and, muted, the map's name and that it is the current one; "Ver mapa" is an icon button at the right (C6-08).
    expect(el.querySelector('#session-map-heading')?.textContent?.replace(/\s+/g, ' ').trim()).toBe(
      'mapMapa · Cripta do Corvo · mapa atual',
    );
    const full = el.querySelector('a.map__full') as HTMLAnchorElement;
    expect(full.getAttribute('aria-label')).toBe('Ver mapa');
    expect(full.getAttribute('href')).toBe('/campaigns/camp-1/maps/map-1?from=session');
    expect(el.querySelector('a.map__open')).toBeNull();
  });

  it('captions the map "Mapa · <nome>" under it in the scene\'s "Mapa" tab, as the board does', async () => {
    asPhone(false);
    const state = new MapState(async () =>
      mapResponse(mapMessage('map-1', 'Cripta do Corvo', { revealed: true }), [], []),
    );
    await state.open('map-1');
    const fixture = TestBed.createComponent(SessionMap);
    fixture.componentRef.setInput('campaignId', 'camp-1');
    fixture.componentRef.setInput('state', state);
    fixture.componentRef.setInput('mapId', 'map-1');
    fixture.componentRef.setInput('inTab', true);
    fixture.detectChanges();
    const el = fixture.nativeElement as HTMLElement;
    expect(el.querySelector('.map__caption')?.textContent?.trim()).toBe('Mapa · Cripta do Corvo');
  });
});

describe('SessionMap, "Mover" in the phone\'s map card with no scene open (#1645)', () => {
  const sheetOpen = vi.fn();
  afterEach(() => {
    vi.useRealTimers();
    vi.unstubAllGlobals();
  });

  async function mount(
    options: {
      phone?: boolean;
      inTab?: boolean;
      playersMove?: boolean;
      searchable?: boolean;
      fog?: boolean;
      tokens?: ReturnType<typeof mapToken>[];
    } = {},
  ) {
    const phone = options.phone ?? true;
    vi.stubGlobal('matchMedia', (q: string) => ({
      matches: phone && q.includes('max-width'),
      media: q,
      addEventListener: () => undefined,
      removeEventListener: () => undefined,
      addListener: () => undefined,
      removeListener: () => undefined,
    }));
    let tokens = options.tokens ?? [
      mapToken('duda', 'Duda', { mine: true, xBp: 2000, yBp: 2000 }),
      mapToken('ragna', 'Ragna', { xBp: 3000, yBp: 2000 }),
    ];
    let on = options.playersMove ?? true;
    const state = new MapState(async () =>
      mapResponse(
        mapMessage('map-1', 'Cripta do Corvo', {
          revealed: true,
          gridColumns: 20,
          gridRows: 20,
          fogEnabled: options.fog ?? false,
          playersMoveTokens: on,
        }),
        [],
        tokens,
      ),
    );
    await state.open('map-1');
    const moveTokens = vi.fn(async () => ({ moved: true, blocked: '', results: [] }));
    const mover = new TokenMover(
      { moveTokens },
      state,
      () => 'camp-1',
      () => false,
    );
    const closed = new Subject<undefined>();
    sheetOpen
      .mockReset()
      .mockReturnValue({ afterClosed: () => closed, afterDismissed: () => closed });
    TestBed.configureTestingModule({
      providers: [
        provideRouter([]),
        { provide: MapsClient, useValue: {} },
        { provide: LiveSessionSource, useValue: {} },
        { provide: SceneClient, useValue: {} },
        { provide: LightPresets, useValue: { list: async () => [] } },
        { provide: MatDialog, useValue: { open: sheetOpen } },
        { provide: MatBottomSheet, useValue: { open: sheetOpen } },
      ],
    });
    const fixture = TestBed.createComponent(SessionMap);
    fixture.componentRef.setInput('campaignId', 'camp-1');
    fixture.componentRef.setInput('state', state);
    fixture.componentRef.setInput('mapId', 'map-1');
    fixture.componentRef.setInput('isMaster', false);
    fixture.componentRef.setInput('mover', mover);
    fixture.componentRef.setInput('searchable', options.searchable ?? true);
    fixture.componentRef.setInput('inTab', options.inTab ?? false);
    fixture.detectChanges();
    const master = async (next: boolean) => {
      on = next;
      await state.refresh();
      fixture.detectChanges();
    };
    const el = fixture.nativeElement as HTMLElement;
    /** The master hides the token or takes it off the map. */
    const takeToken = async (characterId: string) => {
      tokens = tokens.filter((t) => t.characterId !== characterId);
      await state.refresh();
      fixture.detectChanges();
    };
    /** What the sheet does when it closes, and the render that follows. */
    const closeSheet = async () => {
      closed.next(undefined);
      await fixture.whenStable();
      fixture.detectChanges();
    };
    return { fixture, el, mover, master, moveTokens, closed, takeToken, closeSheet };
  }

  const text = (e: Element | null | undefined) => {
    if (!e) {
      return undefined;
    }
    const copy = e.cloneNode(true) as Element;
    copy.querySelectorAll('mat-icon').forEach((i) => i.remove());
    return copy.textContent?.replace(/\s+/g, ' ').trim();
  };
  const kinds = (e: Element | null | undefined) =>
    Array.from(e?.children ?? [], (c) => c.classList[0] ?? c.tagName.toLowerCase());
  /** The two halves of the row: the button "Mover" and the slot for its neighbour. */
  const halves = (el: HTMLElement) => ({
    row: el.querySelector('.map-row app-player-move .pm__two'),
    go: el.querySelector('.map-row .pm__two > .pm__go'),
    neighbour: el.querySelector('.map-row .pm__two > .pm__neighbour'),
  });

  it('state 1, the switch on: the line and, in one row, "Mover Duda" and "Procurar armadilhas", over the light', async () => {
    const { el } = await mount({ fog: true });
    expect(kinds(el.querySelector('.map-row'))).toEqual([
      'map-row__bar',
      'app-player-move',
      'app-fog-player-tools',
    ]);
    expect(text(el.querySelector('.map-row .pm__line'))).toBe(
      'Use “Mover Duda”. Os outros ficam com o mestre.',
    );
    const { go, neighbour } = halves(el);
    expect(text(go)).toBe('Mover Duda');
    expect(text(neighbour?.querySelector('button.map__search'))).toBe('Procurar armadilhas');
    expect(el.querySelectorAll('.map__search')).toHaveLength(1);
    expect(el.querySelectorAll('app-player-move')).toHaveLength(1);
  });

  it('state 1, with no lights and no search: "Mover Duda" keeps its half, the other stays empty', async () => {
    const { el } = await mount({ searchable: false });
    const { row, go, neighbour } = halves(el);
    expect(kinds(row)).toEqual(['pm__go', 'pm__neighbour']);
    expect(text(go)).toBe('Mover Duda');
    expect(neighbour?.childElementCount).toBe(0);
  });

  it('state 2, the switch off: the line says who moves, no "Mover", the search keeps its half', async () => {
    const { el } = await mount({ playersMove: false });
    expect(text(el.querySelector('.map-row .pm__line'))).toBe('O mestre move os tokens agora.');
    const { row, go, neighbour } = halves(el);
    expect(go).toBeNull();
    expect(kinds(row)).toEqual(['pm__neighbour']);
    expect(text(neighbour)).toBe('Procurar armadilhas');
  });

  it('state 3, no token of theirs on the map: the card of before, the search at full width', async () => {
    const { el } = await mount({ tokens: [mapToken('ragna', 'Ragna', {})] });
    expect(el.querySelector('app-player-move')).toBeNull();
    expect(kinds(el.querySelector('.map-row'))).toEqual(['map-row__bar', 'mdc-button']);
    expect(el.querySelector('.map-row > .map__search')).not.toBeNull();
  });

  it('state 4, the master frees the moving: the notice for 8 s, and the button at once', async () => {
    vi.useFakeTimers();
    const { el, fixture, master } = await mount({ playersMove: false });
    await master(true);
    expect(text(el.querySelector('.map-row .pm__line--notice'))).toBe(
      'O mestre liberou: agora você move Duda.',
    );
    expect(text(el.querySelector('.map-row [role="status"]'))).toBe(
      'O mestre liberou: agora você move Duda.',
    );
    expect(text(halves(el).go)).toBe('Mover Duda');
    vi.advanceTimersByTime(NOTICE_MS + 1);
    fixture.detectChanges();
    expect(el.querySelector('.pm__line--notice')).toBeNull();
    expect(text(el.querySelector('.map-row .pm__line'))).toContain('Use “Mover Duda”.');
  });

  it('state 5, the master takes the moving back: the notice, no "Mover", and the open sheet closes without moving', async () => {
    vi.useFakeTimers();
    const { el, fixture, master, mover, moveTokens } = await mount();
    el.querySelector<HTMLButtonElement>('.map-row .pm__go')!.click();
    fixture.detectChanges();
    const data = sheetOpen.mock.calls[0][1].data;
    await master(false);
    expect(data.canMove()).toBe(false);
    expect(mover.selected()).toEqual([]);
    expect(moveTokens).not.toHaveBeenCalled();
    expect(text(el.querySelector('.map-row .pm__line--notice'))).toBe(
      'O mestre voltou a mover os tokens.',
    );
    expect(halves(el).go).toBeNull();
    expect(text(halves(el).neighbour)).toBe('Procurar armadilhas');
    vi.advanceTimersByTime(NOTICE_MS + 1);
    fixture.detectChanges();
    expect(text(el.querySelector('.map-row .pm__line'))).toBe('O mestre move os tokens agora.');
  });

  it('state 6, a touch on "Mover Duda" opens today\'s sheet with her token chosen', async () => {
    const { el, fixture, mover } = await mount();
    el.querySelector<HTMLButtonElement>('.map-row .pm__go')!.click();
    fixture.detectChanges();
    expect(sheetOpen).toHaveBeenCalledTimes(1);
    expect(sheetOpen.mock.calls[0][1].data.name).toBe('Duda');
    expect(mover.selected()).toEqual(['duda']);
    expect(el.querySelector('app-token-move-panel')).toBeNull();
  });

  it('with two characters and a creature on the map it moves the one player-move moves today', async () => {
    const { el } = await mount({
      tokens: [
        mapToken('duda', 'Nanquim', { mine: true, creatureId: 'raven' }),
        mapToken('duda', 'Duda', { mine: true }),
        mapToken('caio', 'Caio', { mine: true }),
      ],
    });
    const buttons = el.querySelectorAll('.pm__go');
    expect(buttons).toHaveLength(1);
    expect(text(buttons[0])).toBe('Mover Duda');
  });

  it('the scene\'s "Mapa" tab and the computer draw player-move as before, with no row', async () => {
    for (const [options, line] of [
      [{ inTab: true }, 'Use “Mover Duda”. Os outros ficam com o mestre.'],
      [{ phone: false }, 'Arraste Duda no mapa ou use “Mover Duda”. Os outros ficam com o mestre.'],
    ] as const) {
      TestBed.resetTestingModule();
      const { el } = await mount(options);
      expect(el.querySelector('.map-row')).toBeNull();
      expect(el.querySelector('.pm__two')).toBeNull();
      const player = el.querySelector('section.map > .map__stage > app-player-move')!;
      expect(player).not.toBeNull();
      expect(player.previousElementSibling?.classList.contains('map__foot')).toBe(true);
      expect(player.nextElementSibling).toBeNull();
      expect(player.getAttribute('class')).toBeNull();
      const pm = player.firstElementChild!;
      expect(pm.getAttribute('class')).toBe('pm');
      expect(Array.from(pm.children, (c) => c.getAttribute('class'))).toEqual([
        'pm__line',
        'pm__go',
        'mr-visually-hidden',
      ]);
      expect(text(pm.querySelector('.pm__line'))).toBe(line);
    }
  });

  const lookOfMover = (el: HTMLElement) =>
    ['mr-button--ink', 'map__search--half'].map((c) =>
      el.querySelector('.map__search')!.classList.contains(c),
    );

  it('the search takes the look of "Mover" only when the two stand side by side', async () => {
    const { el, master } = await mount();
    expect(lookOfMover(el)).toEqual([true, true]);
    await master(false);
    expect(lookOfMover(el)).toEqual([false, false]);
  });

  it('the search alone, with no token of theirs on the map, keeps its look', async () => {
    const { el } = await mount({ tokens: [mapToken('ragna', 'Ragna', {})] });
    expect(lookOfMover(el)).toEqual([false, false]);
  });

  /** "Mover Duda" focused and touched: the sheet is up. */
  const openMoveSheet = (el: HTMLElement, fixture: { detectChanges(): void }) => {
    const go = el.querySelector<HTMLButtonElement>('.pm__go')!;
    go.focus();
    go.click();
    fixture.detectChanges();
    return sheetOpen.mock.calls[0][1].data as { canMove(): boolean };
  };

  it('when the sheet closes the focus is back on "Mover Duda"', async () => {
    const { el, fixture, closeSheet } = await mount();
    openMoveSheet(el, fixture);
    await closeSheet();
    expect(document.activeElement).toBe(el.querySelector('.pm__go'));
  });

  it("when the master takes the moving back, the focus after the sheet is on the card's heading", async () => {
    const { el, fixture, master, closeSheet } = await mount();
    openMoveSheet(el, fixture);
    await master(false);
    await closeSheet();
    expect(document.activeElement).toBe(el.querySelector('#session-map-heading'));
  });

  it('in the scene\'s "Mapa" tab, with no heading, the focus goes to the line that says who moves', async () => {
    const { el, fixture, master, closeSheet } = await mount({ inTab: true });
    openMoveSheet(el, fixture);
    await master(false);
    await closeSheet();
    expect(document.activeElement).toBe(el.querySelector('.pm__line'));
  });

  it('in the "Mapa" tab, when the token leaves the map, the focus goes to the map\'s section', async () => {
    const { el, fixture, takeToken, closeSheet } = await mount({ inTab: true });
    openMoveSheet(el, fixture);
    await takeToken('duda');
    await closeSheet();
    expect(el.querySelector('app-player-move')).toBeNull();
    expect(document.activeElement).toBe(el.querySelector('section.map'));
  });

  it('when the token leaves the map with the sheet open, the sheet closes without moving', async () => {
    const { el, fixture, takeToken, closeSheet, mover, moveTokens } = await mount();
    const data = openMoveSheet(el, fixture);
    expect(data.canMove()).toBe(true);
    await takeToken('duda');
    expect(data.canMove()).toBe(false);
    await closeSheet();
    expect(mover.selected()).toEqual([]);
    expect(moveTokens).not.toHaveBeenCalled();
    expect(document.activeElement).toBe(el.querySelector('#session-map-heading'));
  });
});
