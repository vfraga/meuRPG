import { create } from '@bufbuild/protobuf';
import { TestBed } from '@angular/core/testing';

import type { GetMapResponse } from '../../../../gen/meurpg/maps/v1/maps_pb';
import { MapMoveStop } from '../../../../gen/meurpg/maps/v1/maps_pb';
import { TrapActivitySchema } from '../../../../gen/meurpg/play/v1/traps_pb';
import { FogView } from '../../../core/maps/fog-view';
import { MapState } from '../../../core/maps/map-state';
import { mapMessage, mapPoint, mapToken } from '../../../core/maps/maps-testing';
import { centerOf } from '../../../core/maps/token-move';
import { FakeTokenMoveClient } from '../../../core/maps/token-move-testing';
import { TokenMover } from '../../../core/maps/token-mover';
import { visionResponse } from '../../../core/maps/vision-testing';
import { FogMap } from '../../../shared/fog-map/fog-map';
import { MovingView } from './moving-view';

const flat = (e: Element | null | undefined) => {
  if (!e) {
    return undefined;
  }
  const copy = e.cloneNode(true) as Element;
  copy.querySelectorAll('mat-icon').forEach((i) => i.remove());
  return copy.textContent
    ?.replace(/\u00a0/g, ' ')
    .replace(/\s+/g, ' ')
    .trim();
};

describe('MovingView ("Mover Brisa" with the map, on a phone)', () => {
  async function setup(
    grid = { columns: 24, rows: 16 },
    fogEnabled = false,
    sight: 'seen' | 'loading' | 'failed' = 'seen',
  ) {
    // The squares the tokens stand on, read again on every `refresh()`.
    const places = { brisa: [5, 5], tor: [2, 2] };
    const state = new MapState(
      async () =>
        ({
          map: mapMessage('m1', 'Estrada', {
            gridColumns: grid.columns,
            gridRows: grid.rows,
            playersMoveTokens: true,
            fogEnabled,
          }),
          points: [
            mapPoint('p1', 'Taverna do Javali', { revealed: true, ...centerOf(9, 5, grid) }),
          ],
          tokens: [
            mapToken('brisa', 'Brisa', {
              mapId: 'm1',
              mine: true,
              ...centerOf(places.brisa[0], places.brisa[1], grid),
            }),
            mapToken('tor', 'Tor', {
              mapId: 'm1',
              ...centerOf(places.tor[0], places.tor[1], grid),
            }),
          ],
        }) as unknown as GetMapResponse,
    );
    await state.open('m1');
    const api = new FakeTokenMoveClient();
    const mover = new TokenMover(
      api,
      state,
      () => 'c1',
      () => false,
    );
    mover.pick('brisa');
    const fixture = TestBed.createComponent(MovingView);
    fixture.componentRef.setInput('mover', mover);
    fixture.componentRef.setInput('mapState', state);
    fixture.componentRef.setInput('name', 'Brisa');
    fixture.componentRef.setInput('sessionNumber', 6);
    if (fogEnabled) {
      const row = 'B'.repeat(grid.columns);
      const fog = new FogView(
        async () => {
          if (sight === 'loading') {
            return new Promise<never>(() => undefined);
          }
          if (sight === 'failed') {
            throw new Error('offline');
          }
          return visionResponse(Array<string>(grid.rows).fill(row));
        },
        async () => ({
          gridColumns: grid.columns,
          gridRows: grid.rows,
          difficultTerrain: new Uint8Array(),
          wall: new Uint8Array(),
          cover: new Uint8Array(),
        }),
      );
      const opened = fog.open('m1');
      if (sight !== 'loading') {
        await opened;
      }
      fixture.componentRef.setInput('fog', fog);
    }
    const el = fixture.nativeElement as HTMLElement;
    const settle = async () => {
      fixture.detectChanges();
      await fixture.whenStable();
      fixture.detectChanges();
    };
    await settle();
    const arrow = async (name: string) => {
      el.querySelector<HTMLButtonElement>(`button[aria-label="${name}"]`)!.click();
      await settle();
    };
    const go = () => el.querySelector<HTMLButtonElement>('.go')!;
    const said = () => flat(el.querySelector('.dock__said[role="status"]'));
    // A click that does not move, on an element of a map 960 x 640.
    const tapOn = async (target: Element, col: number, row: number) => {
      const viewport = el.querySelector<HTMLElement>('.mv')!;
      viewport.getBoundingClientRect = () =>
        ({ left: 0, top: 0, width: 960, height: 640 }) as DOMRect;
      for (const type of ['pointerdown', 'pointerup']) {
        const event = new MouseEvent(type, {
          bubbles: true,
          clientX: ((col + 0.5) / grid.columns) * 960,
          clientY: ((row + 0.5) / grid.rows) * 640,
        });
        Object.defineProperty(event, 'pointerId', { value: 1 });
        Object.defineProperty(event, 'pointerType', { value: 'mouse' });
        target.dispatchEvent(event);
      }
      await settle();
    };
    return { fixture, el, state, places, api, mover, arrow, go, said, settle, tapOn };
  }

  it('starts with the bar, the title focused, the map, and the button off', async () => {
    const { el, go, said, fixture } = await setup();
    expect(flat(el.querySelector('.bar__title'))).toBe('Sessão 6');
    expect(flat(el.querySelector('app-live-pill'))).toBe('Ao vivo');
    expect(flat(el.querySelector('h1'))).toBe('Mover Brisa');
    expect(document.activeElement).toBe(el.querySelector('h1'));
    expect(el.querySelector('app-map-view')).not.toBeNull();
    expect(said()).toBe(
      'Toque num quadrado do mapa Ou use as setas. Os outros ficam com o mestre.',
    );
    expect(flat(go())).toBe('Mover Brisa');
    expect(go().getAttribute('aria-disabled')).toBe('true');
    fixture.componentRef.setInput('reconnecting', true);
    fixture.detectChanges();
    expect(flat(el.querySelector('app-live-pill'))).toBe('Reconectando…');
  });

  it('a tap on a square chooses it, on a point too: its marker is no button', async () => {
    const { el, mover, tapOn } = await setup();
    const marker = el.querySelector('app-map-marker .pt__hit')!;
    expect(marker.tagName).toBe('SPAN');
    await tapOn(marker, 9, 5);
    expect(mover.target()).toEqual(centerOf(9, 5, { columns: 24, rows: 16 }));
    await tapOn(el.querySelector('.mv')!, 7, 3);
    expect(mover.target()).toEqual(centerOf(7, 3, { columns: 24, rows: 16 }));
  });

  it('on a fog map a tap and the arrows choose the square, with no chips', async () => {
    const { el, mover, tapOn, arrow, said } = await setup(undefined, true);
    expect(el.querySelector('app-fog-map .mv')).not.toBeNull();
    expect(el.querySelector('app-fog-map .fm__chips')).toBeNull();
    await tapOn(el.querySelector('.mv')!, 7, 5);
    expect(mover.target()).toEqual(centerOf(7, 5, { columns: 24, rows: 16 }));
    await arrow('Um quadrado para a direita');
    expect(mover.target()).toEqual(centerOf(8, 5, { columns: 24, rows: 16 }));
    expect(said()).toContain('Brisa vai 3 quadrados para a direita');
  });

  it('reading the same square again leaves the map where the player put it', async () => {
    const slid = vi.spyOn(FogMap.prototype, 'keepInView');
    const { state, places, settle } = await setup(undefined, true);
    slid.mockClear();
    places.tor = [3, 2];
    await state.refresh();
    await settle();
    expect(slid).not.toHaveBeenCalled();
    places.brisa = [6, 5];
    await state.refresh();
    await settle();
    expect(slid).toHaveBeenCalledTimes(1);
    expect(slid.mock.calls[0][0]).toEqual(centerOf(6, 5, { columns: 24, rows: 16 }));
    slid.mockRestore();
  });

  it('follows the token to the chosen square, when it gets there after the player moved the map away', async () => {
    const slid = vi.spyOn(FogMap.prototype, 'keepInView');
    const { mover, state, places, settle } = await setup(undefined, true);
    mover.tap(centerOf(6, 5, { columns: 24, rows: 16 }));
    await settle();
    slid.mockClear();
    places.brisa = [6, 5];
    await state.refresh();
    mover.target.set(null);
    await settle();
    expect(slid).toHaveBeenCalledTimes(1);
    expect(slid.mock.calls[0][0]).toEqual(centerOf(6, 5, { columns: 24, rows: 16 }));
    slid.mockRestore();
  });

  for (const sight of ['loading', 'failed'] as const) {
    it(`on a fog map with the view ${sight} the arrows and the button are off`, async () => {
      const { el, mover, go, settle } = await setup(undefined, true, sight);
      mover.tap(centerOf(7, 5, { columns: 24, rows: 16 }));
      await settle();
      const arrows = Array.from(el.querySelectorAll('.adj__btn'));
      expect(arrows.map((a) => a.getAttribute('aria-disabled'))).toEqual(Array(4).fill('true'));
      expect(go().getAttribute('aria-disabled')).toBe('true');
    });

    it(`on a fog map with the view ${sight} the dock asks for no square`, async () => {
      const { said } = await setup(undefined, true, sight);
      expect(said()).toBe('');
    });
  }

  it('"Registro" is the level under the title, with an id of its own', async () => {
    const activity = [create(TrapActivitySchema, { id: 'a', firing: {} })];
    const first = await setup();
    const second = await setup();
    for (const view of [first, second]) {
      view.fixture.componentRef.setInput('activity', activity);
      await view.settle();
    }
    const heading = (v: typeof first) => v.el.querySelector('app-trap-activity h2')!;
    expect(flat(heading(first))).toBe('Registro');
    expect(heading(first).id).not.toBe(heading(second).id);
    expect(
      first.el.querySelector('app-trap-activity section')!.getAttribute('aria-labelledby'),
    ).toBe(heading(first).id);
  });

  it('an arrow chooses one square, and "Tirar a escolha" takes it back', async () => {
    const { el, arrow, go, said, settle } = await setup();
    await arrow('Um quadrado para a direita');
    expect(said()).toBe('Brisa vai 1 quadrado para a direita Distância: 1,5 m');
    expect(go().getAttribute('aria-disabled')).toBeNull();
    el.querySelector<HTMLButtonElement>('button[aria-label="Tirar a escolha"]')!.click();
    await settle();
    expect(said()).toContain('Toque num quadrado do mapa');
  });

  it('while the move is on its way the arrows and the button are off, with no X', async () => {
    const { el, arrow, go, mover, settle } = await setup();
    await arrow('Um quadrado para a direita');
    mover.busy.set(true);
    await settle();
    expect(flat(go())).toBe('Movendo Brisa…');
    expect(go().getAttribute('aria-disabled')).toBe('true');
    expect(el.querySelector('.adj__btn')!.getAttribute('aria-disabled')).toBe('true');
    expect(el.querySelector('button[aria-label="Tirar a escolha"]')).toBeNull();
  });

  const results = (stopped: MapMoveStop, moved: number) => ({
    moved: true,
    blocked: '',
    results: [
      {
        characterId: 'brisa',
        name: 'Brisa',
        ...centerOf(5 + moved, 5, { columns: 24, rows: 16 }),
        asked: 3,
        moved,
        stopped,
      },
    ],
  });

  it('says where they got, or where the move stopped, in the one status region', async () => {
    for (const [stopped, moved, notice, words] of [
      [MapMoveStop.UNSPECIFIED, 3, '.mr-notice--success', 'Brisa andou 3 (4,5 m).'],
      [MapMoveStop.WALL, 2, '.mr-notice--warning', 'O movimento parou antes.'],
      [MapMoveStop.BLOCKED, 2, '.mr-notice--warning', 'O movimento parou antes.'],
    ] as const) {
      TestBed.resetTestingModule();
      const { el, arrow, go, api, said, settle } = await setup();
      api.moveOutcome = results(stopped, moved);
      await arrow('Um quadrado para a direita');
      go().click();
      await settle();
      expect(el.querySelector(`.dock__said ${notice}`)).not.toBeNull();
      expect(said()).toContain(words);
    }
  });

  it('a refused move is an alert; the choice stays and the button is on', async () => {
    const { el, arrow, go, api, settle } = await setup();
    await arrow('Um quadrado para a direita');
    api.failWith = new Error('offline');
    go().click();
    await settle();
    expect(el.querySelector('[role="alert"].mr-notice--danger')).not.toBeNull();
    expect(go().getAttribute('aria-disabled')).toBeNull();
  });

  it('on a map with no grid there are no arrows and no button', async () => {
    const { el, said } = await setup({ columns: 0, rows: 0 });
    expect(said()).toBe('Este mapa não tem grade: peça ao mestre para mover Brisa.');
    expect(el.querySelector('app-move-adjust')).toBeNull();
    expect(el.querySelector('.go')).toBeNull();
  });

  it('"Voltar à sessão" asks the page to close it', async () => {
    const { el, fixture } = await setup();
    const back = vi.fn();
    fixture.componentInstance.back.subscribe(back);
    el.querySelector<HTMLButtonElement>('button[aria-label="Voltar à sessão"]')!.click();
    expect(back).toHaveBeenCalled();
  });
});
