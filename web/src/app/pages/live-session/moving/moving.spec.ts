import { ApplicationRef, ElementRef, Injector, signal } from '@angular/core';
import { TestBed } from '@angular/core/testing';

import type { GetMapResponse } from '../../../../gen/meurpg/maps/v1/maps_pb';
import { MapState } from '../../../core/maps/map-state';
import { mapMessage, mapToken } from '../../../core/maps/maps-testing';
import { centerOf } from '../../../core/maps/token-move';
import { FakeTokenMoveClient } from '../../../core/maps/token-move-testing';
import { TokenMover } from '../../../core/maps/token-mover';
import { Moving, focusBackFromMoving } from './moving';

const GRID = { columns: 24, rows: 16 };

describe('Moving (the view of "Mover <nome>" on a phone)', () => {
  async function setup() {
    let playersMove = true;
    let tokens = [mapToken('brisa', 'Brisa', { mapId: 'm1', mine: true, ...centerOf(5, 5, GRID) })];
    const state = new MapState(
      async () =>
        ({
          map: mapMessage('m1', 'Estrada', {
            gridColumns: 24,
            gridRows: 16,
            playersMoveTokens: playersMove,
          }),
          points: [],
          tokens,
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
    const inputs = {
      phone: signal(true),
      live: signal(true),
      combatOnScreen: signal(false),
      currentMapId: signal<string | null>('m1'),
      shownImage: signal<{ id: string } | null>(null),
      session: signal<object | null>({}),
    };
    const injector = TestBed.inject(Injector);
    const moving = TestBed.runInInjectionContext(
      () =>
        new Moving(
          { ...inputs, mapState: state, mover },
          new ElementRef(document.createElement('div')),
          injector,
        ),
    );
    const tick = () => TestBed.inject(ApplicationRef).tick();
    const start = () => {
      mover.pick('brisa');
      moving.start();
      tick();
    };
    const change = async (patch: { playersMove?: boolean; tokens?: [] }) => {
      playersMove = patch.playersMove ?? playersMove;
      tokens = patch.tokens ?? tokens;
      await state.refresh();
      tick();
    };
    return { moving, mover, inputs, state, api, tick, start, change };
  }

  it('opens on the token it moves', async () => {
    const { moving, start } = await setup();
    start();
    expect(moving.open()).toBe(true);
    expect(moving.spot()).toEqual(centerOf(5, 5, GRID));
  });

  it('"Voltar à sessão" closes it and drops the choice', async () => {
    const { moving, mover, start } = await setup();
    start();
    mover.tap(centerOf(8, 5, GRID));
    moving.back();
    expect(moving.open()).toBe(false);
    expect(mover.selected()).toEqual([]);
    expect(mover.target()).toBeNull();
  });

  const reasons: [string, (p: Awaited<ReturnType<typeof setup>>) => unknown][] = [
    ['a fight comes on screen', (p) => p.inputs.combatOnScreen.set(true)],
    ["the session's map changes", (p) => p.inputs.currentMapId.set('m2')],
    ['the session ends', (p) => p.inputs.live.set(false)],
    ['the token leaves the map', (p) => p.change({ tokens: [] })],
    ["the master's switch is taken back", (p) => p.change({ playersMove: false })],
    [
      'the map on screen is being read from nothing',
      (p) => {
        void p.state.open('m2');
        p.tick();
      },
    ],
  ];
  for (const [what, happens] of reasons) {
    it(`closes for good, the choice dropped, when ${what}`, async () => {
      const page = await setup();
      page.start();
      page.mover.tap(centerOf(8, 5, GRID));
      await happens(page);
      page.tick();
      expect(page.moving.open()).toBe(false);
      expect(page.mover.selected()).toEqual([]);
      expect(page.mover.target()).toBeNull();
      expect(page.api.calls).toEqual([]);
    });
  }

  it('keeps the choice when the screen grows past a phone', async () => {
    const { moving, mover, inputs, tick, start } = await setup();
    start();
    mover.tap(centerOf(8, 5, GRID));
    inputs.phone.set(false);
    tick();
    expect(moving.open()).toBe(false);
    expect(mover.selected()).toEqual(['brisa']);
    expect(mover.target()).toEqual(centerOf(8, 5, GRID));
  });

  it('a move on its way when it closes is said by the card', async () => {
    const { mover, inputs, tick, start } = await setup();
    start();
    mover.tap(centerOf(8, 5, GRID));
    const going = mover.move();
    inputs.combatOnScreen.set(true);
    tick();
    await going;
    expect(mover.late()).toBe(true);
    expect(mover.last()).not.toBeNull();
  });

  const later: [string, (p: Awaited<ReturnType<typeof setup>>) => void][] = [
    ["the session's map changes", (p) => p.inputs.currentMapId.set('m2')],
    ['the session is read again', (p) => p.inputs.session.set({})],
  ];
  for (const [what, happens] of later) {
    it(`the card stops saying how the move ended when ${what}`, async () => {
      const page = await setup();
      page.start();
      page.mover.tap(centerOf(8, 5, GRID));
      const going = page.mover.move();
      page.inputs.combatOnScreen.set(true);
      page.tick();
      await going;
      expect(page.mover.late()).toBe(true);
      happens(page);
      page.tick();
      expect(page.mover.late()).toBe(false);
    });
  }

  it('a screen grown past a phone with a move on its way leaves it to the panel alone', async () => {
    const { mover, inputs, tick, start } = await setup();
    start();
    mover.tap(centerOf(8, 5, GRID));
    const going = mover.move();
    inputs.phone.set(false);
    tick();
    await going;
    expect(mover.late()).toBe(false);
    expect(mover.selected()).toEqual(['brisa']);
  });

  describe('the focus after it closes', () => {
    let board: HTMLElement;
    let other: HTMLElement;
    beforeEach(() => {
      board = document.createElement('div');
      board.innerHTML = `
        <div role="tablist"><button role="tab" aria-selected="true">Ações</button></div>
        <div role="tabpanel" id="map-panel"><app-player-move><button class="pm__go">Mover Brisa</button></app-player-move></div>`;
      other = document.createElement('button');
      document.body.append(board, other);
    });
    afterEach(() => {
      board.remove();
      other.remove();
      document.querySelector('mat-dialog-container')?.remove();
    });
    const go = () => board.querySelector('.pm__go');

    it('is "Mover Brisa"', () => {
      focusBackFromMoving(board);
      expect(document.activeElement).toBe(go());
    });

    it('stays on what holds it by then', () => {
      other.focus();
      focusBackFromMoving(board);
      expect(document.activeElement).toBe(other);
    });

    it('is not moved while a dialog is open', () => {
      document.body.append(document.createElement('mat-dialog-container'));
      focusBackFromMoving(board);
      expect(document.activeElement).toBe(document.body);
    });

    it("is the board's selected tab when the button is in a hidden tab", () => {
      board.querySelector('#map-panel')!.setAttribute('hidden', '');
      focusBackFromMoving(board);
      expect(document.activeElement).toBe(board.querySelector('[role="tab"]'));
    });
  });

  it('has a row for an image shown after it opened, until it is seen or stopped', async () => {
    const { moving, inputs, tick, start } = await setup();
    inputs.shownImage.set({ id: 'old' });
    start();
    expect(moving.imageNews()).toBe(false);
    inputs.shownImage.set({ id: 'new' });
    tick();
    expect(moving.imageNews()).toBe(true);
    moving.imageSeen();
    expect(moving.imageNews()).toBe(false);
    inputs.shownImage.set(null);
    tick();
    inputs.shownImage.set({ id: 'new' });
    tick();
    expect(moving.imageNews()).toBe(true);
    inputs.shownImage.set(null);
    tick();
    expect(moving.imageNews()).toBe(false);
  });
});
