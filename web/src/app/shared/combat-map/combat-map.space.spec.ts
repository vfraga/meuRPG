import { TestBed } from '@angular/core/testing';
import { describe, expect, it } from 'vitest';

import { combatant } from '../../core/combat/combat-testing';
import { CombatMap, type SpaceHeld, type TokenDrop } from './combat-map';

/** The space of a big creature on the map: the outline and the ghost while it is held, the square grabbed, the edge, and the squeezed look. */
describe('CombatMap, the space of a big creature', () => {
  const troll = combatant({ id: 't', label: 'Troll', col: 4, row: 4, spaceSquares: 2 });
  const lia = combatant({ id: 'a', label: 'Lia', col: 10, row: 4 });

  function setup(inputs: Record<string, unknown> = {}, tokens = [troll, lia]) {
    const fixture = TestBed.createComponent(CombatMap);
    const ref = fixture.componentRef;
    ref.setInput('image', { url: '/images/x', width: 2000, height: 1400 });
    ref.setInput('columns', 20);
    ref.setInput('rows', 14);
    ref.setInput('combatants', tokens);
    ref.setInput('masterMoves', true);
    ref.setInput('isMaster', true);
    for (const [k, v] of Object.entries(inputs)) {
      ref.setInput(k, v);
    }
    const drops: TokenDrop[] = [];
    const held: (SpaceHeld | null)[] = [];
    let touched = 0;
    fixture.componentInstance.tokenDrop.subscribe((d) => drops.push(d));
    fixture.componentInstance.held.subscribe((h) => held.push(h));
    fixture.componentInstance.touched.subscribe(() => touched++);
    fixture.detectChanges();
    const root = fixture.nativeElement as HTMLElement;
    const surface = root.querySelector<HTMLElement>('.cm__surface')!;
    // 100 px a square.
    surface.getBoundingClientRect = () =>
      ({ left: 0, top: 0, width: 2000, height: 1400 }) as DOMRect;
    const token = (id: string) => root.querySelector<HTMLElement>(`[data-id="${id}"]`)!;
    const last = () => held.at(-1) ?? null;
    const send = (target: HTMLElement, type: string, x = 0, y = 0) => {
      const event = new MouseEvent(type, { bubbles: true, clientX: x, clientY: y });
      Object.defineProperty(event, 'pointerId', { value: 1 });
      target.dispatchEvent(event);
      fixture.detectChanges();
    };
    const key = (k: string) => {
      surface.dispatchEvent(new KeyboardEvent('keydown', { key: k, bubbles: true }));
      fixture.detectChanges();
    };
    const hasOutline = () => !!root.querySelector('app-space-outline.space');
    return { fixture, root, token, send, key, drops, last, hasOutline, touched: () => touched };
  }

  /** Grabs the troll by the middle of the given square and takes the pointer to another. */
  function drag(
    s: ReturnType<typeof setup>,
    grab: [number, number],
    to: [number, number],
    release = true,
  ): void {
    const at = ([c, r]: [number, number]) => [c * 100 + 50, r * 100 + 50] as const;
    s.send(s.token('t'), 'pointerdown', ...at(grab));
    s.send(s.token('t'), 'pointermove', ...at(to));
    if (release) {
      s.send(s.token('t'), 'pointerup', ...at(to));
    }
  }

  it('keeps the grabbed square under the pointer, whichever of the four it is', () => {
    for (const [dc, dr] of [
      [0, 0],
      [1, 0],
      [0, 1],
      [1, 1],
    ]) {
      const s = setup();
      drag(s, [4 + dc, 4 + dr], [8 + dc, 9 + dr]);
      expect(s.drops).toEqual([{ id: 't', col: 8, row: 9 }]);
    }
  });

  it('stops the space at the edge, and reports no drop when let go where it stands', () => {
    const s = setup();
    drag(s, [4, 4], [19, 13]);
    expect(s.drops).toEqual([{ id: 't', col: 18, row: 12 }]);
    const still = setup();
    drag(still, [5, 5], [5, 5]);
    expect(still.drops).toEqual([]);
  });

  it('draws the outline and the ghost while the token is held, and tells the judged state', () => {
    const s = setup();
    expect(s.hasOutline()).toBe(false);
    drag(s, [4, 4], [9, 4], false);
    expect(s.hasOutline()).toBe(true);
    expect(s.root.querySelector('app-space-layer .ghost')?.textContent).toBe('T');
    expect(s.token('t').classList).toContain('cm__tk--held');
    expect(s.last()).toMatchObject({ state: 'taken', name: 'Troll', who: ['Lia'] });
    s.key('Escape');
    expect(s.hasOutline()).toBe(false);
    expect(s.last()).toBeNull();
    s.send(s.token('t'), 'pointerup');
    expect(s.drops).toEqual([]);
  });

  it('shows nothing new for a creature of one square', () => {
    const s = setup();
    s.send(s.token('a'), 'pointerdown', 1050, 450);
    s.send(s.token('a'), 'pointermove', 1250, 450);
    expect(s.hasOutline()).toBe(false);
    expect(s.root.querySelector('.ghost')).toBeNull();
    expect(s.last()).toBeNull();
  });

  it('moves the outline with the arrows, stops it at the edge, drops with Enter and gives up with Esc', () => {
    const s = setup({ currentId: 't' });
    s.key('ArrowRight');
    expect(s.hasOutline()).toBe(true);
    expect(s.root.querySelector('.cm__frame')).toBeNull();
    expect(s.last()?.at).toEqual({ col: 5, row: 4 });
    s.key('Enter');
    expect(s.drops).toEqual([{ id: 't', col: 5, row: 4 }]);
    for (let i = 0; i < 30; i++) {
      s.key('ArrowRight');
    }
    expect(s.last()?.at).toEqual({ col: 18, row: 4 });
    s.key('Escape');
    expect(s.hasOutline()).toBe(false);
    s.key('ArrowRight');
    s.key('ArrowLeft');
    s.key('Enter');
    expect(s.drops).toHaveLength(1);
  });

  it('keeps the outline of a refused drop, with no ghost, and says when the map is touched', () => {
    const s = setup({ refused: { id: 't', at: { col: 9, row: 4 }, state: 'taken' } });
    expect(s.hasOutline()).toBe(true);
    expect(s.root.querySelector('.ghost')).toBeNull();
    s.send(s.root.querySelector('.cm__surface')!, 'pointerdown');
    expect(s.touched()).toBe(1);
  });

  it('draws nothing where the server said the space passes the edge', () => {
    const s = setup({ refused: { id: 't', at: { col: 19, row: 4 }, state: 'offMap' } });
    expect(s.hasOutline()).toBe(false);
  });

  const arrowsThenPointer = (refused?: unknown) => {
    const s = setup({ currentId: 't' });
    s.key('ArrowRight');
    expect(s.hasOutline()).toBe(true);
    if (refused) {
      s.fixture.componentRef.setInput('refused', refused);
    }
    return s;
  };

  it('ends the arrows’ cursor with a pointer press, so a click on another token shows no ghost', () => {
    const s = arrowsThenPointer();
    s.send(s.token('a'), 'pointerdown', 1050, 450);
    s.send(s.token('a'), 'pointerup', 1050, 450);
    expect(s.root.querySelector('.ghost')).toBeNull();
    expect(s.hasOutline()).toBe(false);
    expect(s.last()).toBeNull();
  });

  it('shows the refusal of a drop made with the pointer after the arrows, and Enter moves nothing', () => {
    const s = arrowsThenPointer();
    drag(s, [4, 4], [9, 9]);
    s.fixture.componentRef.setInput('refused', { id: 't', at: { col: 9, row: 9 }, state: 'taken' });
    s.fixture.detectChanges();
    expect(s.last()).toBeNull();
    expect(s.hasOutline()).toBe(true);
    expect(s.root.querySelector('.ghost')).toBeNull();
    s.key('Enter');
    expect(s.drops).toEqual([{ id: 't', col: 9, row: 9 }]);
  });

  it('shows no outline, ghost or hatching on a player’s map', () => {
    const s = setup({
      isMaster: false,
      masterMoves: false,
      ownMoveId: 't',
    });
    drag(s, [4, 4], [9, 4], false);
    expect(s.hasOutline()).toBe(false);
    expect(s.root.querySelector('.ghost')).toBeNull();
    expect(s.token('t').classList).not.toContain('cm__tk--held');
    expect(s.last()).toBeNull();
  });

  it('draws no plate or mark for a squeezed creature the player does not see', () => {
    const squeezed = combatant({
      id: 'h',
      label: 'Troll',
      col: 4,
      row: 4,
      spaceSquares: 2,
      squeezed: true,
      hidden: true,
      squeezedSquares: [
        { col: 4, row: 4 },
        { col: 5, row: 4 },
      ] as never,
    });
    const player = setup({ isMaster: false, masterMoves: false }, [squeezed]);
    expect(player.root.querySelector('app-space-outline.plate')).toBeNull();
    expect(player.root.querySelector('.badge')).toBeNull();
    const master = setup({}, [squeezed]);
    expect(master.root.querySelector('app-space-outline.plate')).not.toBeNull();
    expect(master.root.querySelector('.badge')).not.toBeNull();
  });

  it('keeps Esc to the keyboard for a creature of one square: its drag still drops', () => {
    const s = setup();
    s.send(s.token('a'), 'pointerdown', 1050, 450);
    s.send(s.token('a'), 'pointermove', 1250, 450);
    s.key('Escape');
    s.send(s.token('a'), 'pointerup', 1250, 450);
    expect(s.drops).toEqual([{ id: 'a', col: 12, row: 4 }]);
  });

  it('does not count the held creature for a walk, and does for a placement', () => {
    const grapples = [{ grapplerId: 't', grappledId: 'a' }];
    const walk = setup({ dragRules: { walks: true, grapples } });
    drag(walk, [4, 4], [9, 4], false);
    expect(walk.last()?.state).toBe('free');
    const place = setup({ dragRules: { walks: false, grapples } });
    drag(place, [4, 4], [9, 4], false);
    expect(place.last()?.state).toBe('taken');
  });

  it('draws a squeezed creature one size smaller on a plate over its squares, with its mark and its word', () => {
    const squeezed = combatant({
      id: 't',
      label: 'Troll',
      col: 4,
      row: 4,
      spaceSquares: 2,
      squeezed: true,
      squeezedSquares: [
        { col: 4, row: 4 },
        { col: 5, row: 4 },
      ] as never,
    });
    const s = setup({}, [squeezed]);
    expect(s.token('t').style.getPropertyValue('--span')).toBe('1');
    expect(s.token('t').style.left).toBe(`${(5 / 20) * 100}%`);
    expect(s.root.querySelector('app-space-outline.plate')).not.toBeNull();
    expect(s.root.querySelector('.badge mat-icon')?.textContent).toBe('compress');
    expect(s.root.querySelector('li')?.textContent).toContain('Espremido');
  });
});
