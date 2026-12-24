import { create } from '@bufbuild/protobuf';
import { TestBed } from '@angular/core/testing';

import {
  CombatantKind,
  GetMoveOptionsResponseSchema,
  ReachableSquareSchema,
} from '../../../../../gen/meurpg/play/v1/combat_pb';
import { combatant, encounter } from '../../../../core/combat/combat-testing';
import type { MapLayers } from '../../../../core/maps/layers';
import { MovePage } from './move-page';

// Invented table: Cinza in the shape of a bear (Large) by a passage one square wide.
const plain = (t: string | null | undefined) =>
  (t ?? '')
    .replace(/\u00a0/g, ' ')
    .replace(/\s+/g, ' ')
    .trim();

const layers: MapLayers = {
  columns: 12,
  rows: 8,
  walls: [
    { col: 6, row: 4 },
    { col: 7, row: 4 },
  ],
  terrain: [],
  half: [],
  threeQuarters: [],
};

const options = create(GetMoveOptionsResponseSchema, {
  movementLeftDft: 400,
  reachable: [
    create(ReachableSquareSchema, {
      col: 6,
      row: 3,
      costDft: 200,
      pathDft: 100,
      squeezeExtraDft: 100,
      endsSqueezed: true,
      leftAfterDft: 200,
    }),
    create(ReachableSquareSchema, { col: 2, row: 2, costDft: 50, pathDft: 50, leftAfterDft: 350 }),
  ],
});

function setup(side: number, dragged = false) {
  const mover = combatant({
    id: 'c',
    label: 'Cinza',
    kind: CombatantKind.PLAYER,
    mine: true,
    col: 1,
    row: 1,
    spaceSquares: side,
    movementLeftDft: 400,
    speedDft: 400,
  });
  const goblin = combatant({ id: 'g', label: 'Goblin', col: 6, row: 3 });
  const fixture = TestBed.createComponent(MovePage);
  const ref = fixture.componentRef;
  ref.setInput(
    'encounter',
    encounter({
      combatants: dragged ? [mover, goblin] : [mover],
      currentCombatantId: 'c',
      turnGroupIds: ['c'],
      gridColumns: 12,
      gridRows: 8,
    }),
  );
  ref.setInput('image', { url: '/images/x', width: 1200, height: 800 });
  ref.setInput('options', dragged ? { ...options, draggingCombatantId: 'g' } : options);
  ref.setInput('layers', layers);
  fixture.detectChanges();
  const el = fixture.nativeElement as HTMLElement;
  const choose = (col: number, row: number) => {
    const surface = el.querySelector<HTMLElement>('.cm__surface')!;
    surface.getBoundingClientRect = () => ({ left: 0, top: 0, width: 120, height: 80 }) as DOMRect;
    surface.dispatchEvent(
      new MouseEvent('click', { clientX: col * 10 + 5, clientY: row * 10 + 5, bubbles: true }),
    );
    fixture.detectChanges();
  };
  const press = (key: string) => {
    el.querySelector('.cm__surface')!.dispatchEvent(
      new KeyboardEvent('keydown', { key, bubbles: true }),
    );
    fixture.detectChanges();
  };
  const legend = () =>
    Array.from(el.querySelectorAll('.mr-legend li'), (li) => plain(li.textContent));
  const path = (line: 'solid' | 'dashed') =>
    el.querySelector(`app-space-outline.space path.line.${line}`)?.getAttribute('d') ?? '';
  return { fixture, el, choose, press, legend, path };
}

describe('MovePage: a big mover (#973)', () => {
  beforeEach(() => {
    vi.stubGlobal('matchMedia', (query: string) => ({
      matches: false,
      media: query,
      addEventListener: () => undefined,
      removeEventListener: () => undefined,
    }));
  });
  afterEach(() => {
    vi.unstubAllGlobals();
    vi.restoreAllMocks();
  });

  it('outlines the whole space at once from the square tapped, with the cost and no frame of one square', () => {
    const { el, choose, path, legend } = setup(2);
    choose(2, 2);
    expect(path('solid')).toContain('M2.07 2.07');
    expect(path('solid')).toContain('3.93');
    expect(path('dashed')).toBe('');
    expect(el.querySelector('.cm__frame--space')).not.toBeNull();
    expect(el.querySelector('.cm__frame mat-icon')).toBeNull();
    expect(plain(el.querySelector('.cm__cost')?.textContent)).toBe('1,5 m');
    expect(legend()).toContain('Espaço escolhido');
    expect(legend()).not.toContain('Quadrado escolhido');
  });

  it('divides the outline and says the cost of squeezing, with the warning under it', () => {
    const { el, choose, path } = setup(2);
    choose(6, 3);
    expect(path('solid')).not.toBe('');
    expect(path('dashed')).not.toBe('');
    const extra = el.querySelector('.status__extra')!;
    expect(plain(extra.textContent)).toBe('compress+3,0 m espremendo-se');
    expect(plain(el.querySelector('.status__text')?.textContent)).toBe(
      '3,0 m do caminho + 3,0 m espremendo-se. Depois restam 6,0 m.',
    );
    const warning = el.querySelector('[data-testid="squeeze-warning"]')!;
    expect(warning.getAttribute('role')).toBe('status');
    expect(warning.querySelector('mat-icon')?.textContent).toBe('compress');
    expect(plain(warning.querySelector('p')?.textContent)).toBe(
      'Você só passa espremendo-se. Ali seus ataques têm desvantagem e os ataques contra você têm vantagem.',
    );
  });

  it('says nothing of squeezing for a space that holds the mover', () => {
    const { el, choose } = setup(2);
    choose(2, 2);
    expect(el.querySelector('[data-testid="squeeze-warning"]')).toBeNull();
  });

  it('stops the space at the edge for a tap on the last column and row', () => {
    const { choose, path } = setup(2);
    choose(11, 7);
    expect(path('dashed')).toContain('M10.07 6.07');
    expect(path('dashed')).toContain('L11.93 ');
    expect(path('dashed')).not.toMatch(/[ML]1[2-9]/);
  });

  it('divides the outline over the creature the mover drags, as if it were not there', () => {
    const { choose, path } = setup(2, true);
    choose(6, 3);
    expect(path('dashed')).not.toBe('');
  });

  it('stops the space at the edge with the arrows', () => {
    const { press, path } = setup(2);
    for (let i = 0; i < 20; i++) {
      press('ArrowRight');
    }
    // 12 columns: the last corner of a 2 by 2 space is column 10 (the refused square is drawn dashed).
    expect(path('dashed')).toContain('M10.07 ');
    expect(path('dashed')).toContain('L11.93 ');
    expect(path('dashed')).not.toMatch(/[ML]1[2-9]/);
  });

  it.each([
    { side: 2, by: [{ top: 18, behavior: 'smooth' }] },
    { side: 1, by: [] },
  ])('scrolls the page until all $side by $side squares show over the cost card', async (row) => {
    const scrolled = vi.spyOn(window, 'scrollBy').mockImplementation(() => undefined);
    const { fixture, el, choose } = setup(row.side);
    const at = (top: number) => () => ({ top }) as DOMRect;
    // The map starts 100px down, the dock at 240px; from row 3, one square ends at 220px and two at 250px.
    const map = el.querySelector<HTMLElement>('.move__scroll')!;
    map.getBoundingClientRect = at(100);
    // Tall enough that the map itself has nothing to scroll.
    Object.defineProperty(map, 'clientHeight', { value: 300 });
    Object.defineProperty(map, 'clientWidth', { value: 390 });
    map.scrollTop = 0;
    el.querySelector<HTMLElement>('.move__dock')!.getBoundingClientRect = at(240);
    choose(2, 3);
    await fixture.whenStable();
    expect(scrolled.mock.calls.map(([to]) => to)).toEqual(row.by);
  });

  it('leaves the page of a creature of one square as it was', () => {
    const { el, choose, legend } = setup(1);
    choose(2, 2);
    expect(el.querySelector('app-space-outline')).toBeNull();
    expect(el.querySelector('.cm__frame--space')).toBeNull();
    expect(el.querySelector('.cm__frame mat-icon')).not.toBeNull();
    expect(legend()).toContain('Quadrado escolhido');
  });
});
