import { readFileSync } from 'node:fs';
import { resolve } from 'node:path';
import { TestBed } from '@angular/core/testing';
import { create } from '@bufbuild/protobuf';

import {
  AreaPlacement,
  type Combatant,
  PreviewSpellAreaResponseSchema,
  TargetInReachSchema,
} from '../../../gen/meurpg/play/v1/combat_pb';
import { SpellAreaShape } from '../../../gen/meurpg/rules/v1/rules_pb';
import type { AreaPick } from '../../core/combat/area-flow';
import { combatant } from '../../core/combat/combat-testing';
import { type MapLayers, NO_LAYERS } from '../../core/maps/layers';
import { metersFixed } from '../../core/units';
import { AreaMap } from './area-map';

/**
 * What the picker shows before the server answers, for a caster of one square, a Large and a Huge one, squeezed or not,
 * held to the file the server's own rule writes (`grid`'s TestTheAreaOriginsTheWebReadsAreTheRules).
 */
interface Table {
  columns: number;
  rows: number;
  casters: {
    name: string;
    at: [number, number];
    side: number;
    held: string;
    rangesFt: string[];
    areas: {
      shape: 'cone' | 'line' | 'cube';
      sizeFt: number;
      widthFt: number;
      direction: [number, number];
      origin: [number, number];
      squares: string;
    }[];
  }[];
}

const table = JSON.parse(
  readFileSync(
    resolve(process.cwd(), '../backend/internal/rules/grid/testdata/area_origins.json'),
    'utf8',
  ),
) as Table;

const SHAPES = {
  cone: SpellAreaShape.CONE,
  line: SpellAreaShape.LINE,
  cube: SpellAreaShape.CUBE,
};
/** Each square is 20 px on the stubbed map. */
const SQ = 20;

const parse = (text: string) =>
  text
    .split(' ')
    .filter(Boolean)
    .map((s) => s.split(',').map(Number) as [number, number]);

function casterOf(c: Table['casters'][number]): Combatant {
  const held = parse(c.held).map(([col, row]) => ({ col, row }));
  return combatant({
    id: 'w',
    label: 'Lobo',
    col: c.at[0],
    row: c.at[1],
    spaceSquares: c.side,
    squeezed: held.length < c.side * c.side,
    squeezedSquares: (held.length < c.side * c.side ? held : []) as never,
  });
}

function open(who: readonly Combatant[], inputs: Record<string, unknown>) {
  const fixture = TestBed.createComponent(AreaMap);
  const ref = fixture.componentRef;
  const all = {
    image: { url: 'map.png', width: 1400, height: 1200 },
    columns: table.columns,
    rows: table.rows,
    combatants: who,
    casterId: 'w',
    spell: 'Sopro',
    placement: AreaPlacement.POINT,
    area: { shape: SpellAreaShape.SPHERE, sizeFt: 5, widthFt: 0 },
    ...inputs,
  };
  Object.entries(all).forEach(([k, v]) => ref.setInput(k, v));
  const places: (AreaPick | null)[] = [];
  fixture.componentInstance.place.subscribe((p) => places.push(p));
  fixture.detectChanges();
  const el = fixture.nativeElement as HTMLElement;
  const app = el.querySelector<HTMLElement>('[role="application"]')!;
  const [width, height] = [table.columns * SQ, table.rows * SQ];
  app.getBoundingClientRect = () => ({ left: 0, top: 0, width, height }) as DOMRect;
  const tap = (col: number, row: number) => {
    const ev = new MouseEvent('pointerup', {
      bubbles: true,
      clientX: (col + 0.5) * SQ,
      clientY: (row + 0.5) * SQ,
    });
    Object.defineProperty(ev, 'pointerType', { value: 'mouse' });
    app.dispatchEvent(ev);
    fixture.detectChanges();
  };
  const set = (name: string, value: unknown) => {
    ref.setInput(name, value);
    fixture.detectChanges();
  };
  /** The squares a path of unit rectangles draws. */
  const drawn = (path: string) =>
    Array.from(
      (el.querySelector(path)?.getAttribute('d') ?? '').matchAll(/M(\d+) (\d+)h1v1h-1z/g),
      (m) => `${m[1]},${m[2]}`,
    ).join(' ');
  const mark = () => {
    const at = el.querySelector<HTMLElement>('.am__diamond')!.style;
    return [
      (parseFloat(at.left) / 100) * table.columns,
      (parseFloat(at.top) / 100) * table.rows,
    ].map((n) => Math.round(n * 10) / 10);
  };
  return { el, tap, set, drawn, mark, places };
}

describe.each(table.casters)('the area picker of a caster: $name', (c) => {
  it('draws each shape in each direction on the squares the server takes, and marks where it leaves from', () => {
    for (const a of c.areas) {
      const [dx, dy] = a.direction;
      const { drawn, mark } = open([casterOf(c)], {
        placement: AreaPlacement.DIRECTION,
        area: { shape: SHAPES[a.shape], sizeFt: a.sizeFt, widthFt: a.widthFt },
        placed: { kind: 'direction', direction: { dx, dy } },
      });
      const what = `${a.shape} ${a.sizeFt}x${a.widthFt} toward ${dx},${dy}`;
      expect(drawn('.am__fill'), what).toBe(a.squares);
      expect(mark(), what).toEqual([a.origin[0] + 0.5 + dx / 2, a.origin[1] + 0.5 + dy / 2]);
    }
  });

  it('dims, refuses and measures every square from the nearest one it holds', () => {
    const range = 15;
    const { el, tap, set, drawn, places } = open([casterOf(c)], { rangeFt: range });
    const ranges = c.rangesFt.map((line) => line.split(' ').map(Number));
    const beyond = ranges.flatMap((line, row) =>
      line.flatMap((ft, col) => (ft > range ? [`${col},${row}`] : [])),
    );
    expect(drawn('.am__dim')).toBe(beyond.join(' '));
    ranges.forEach((line, row) =>
      line.forEach((ft, col) => {
        tap(col, row);
        const pick = places.at(-1);
        expect(pick === null, `${col},${row} at ${ft} ft`).toBe(ft > range);
        if (pick) {
          set('placed', pick);
          expect(el.querySelector('.am__length')?.textContent).toBe(metersFixed(ft));
          set('placed', null);
        } else {
          expect(el.querySelector('[role="alert"]')?.textContent).toContain(metersFixed(ft));
        }
      }),
    );
  });

  it('points straight at a square in line with one it holds', () => {
    const { tap, places } = open([casterOf(c)], {
      placement: AreaPlacement.DIRECTION,
      area: { shape: SpellAreaShape.CONE, sizeFt: 15, widthFt: 0 },
    });
    for (const [col, row] of parse(c.held)) {
      tap(table.columns - 1, row);
      expect(places.at(-1)).toEqual({ kind: 'direction', direction: { dx: 1, dy: 0 } });
      tap(col, table.rows - 1);
      expect(places.at(-1)).toEqual({ kind: 'direction', direction: { dx: 0, dy: 1 } });
    }
    const count = places.length;
    // Its own squares have no direction.
    parse(c.held).forEach(([col, row]) => tap(col, row));
    expect(places).toHaveLength(count);
  });
});

describe('the area picker of a big caster', () => {
  const large = table.casters.find((c) => c.name === 'Large')!;
  const cone = { shape: SpellAreaShape.CONE, sizeFt: 15, widthFt: 0 };
  const east = { kind: 'direction', direction: { dx: 1, dy: 0 } };
  const layersWith = (over: Partial<MapLayers>): MapLayers => ({
    ...NO_LAYERS,
    columns: table.columns,
    rows: table.rows,
    ...over,
  });

  it('leaves from the free square of the side when a wall or a shut door is on the middle one', () => {
    const at = { col: 6, row: 4 };
    for (const layers of [
      layersWith({ walls: [at] }),
      layersWith({ doors: [{ ...at, state: 2, axis: 'h' }] }),
    ]) {
      const { mark } = open([casterOf(large)], {
        placement: AreaPlacement.DIRECTION,
        area: cone,
        placed: east,
        layers,
      });
      expect(mark()).toEqual([7, 5.5]);
    }
    const { mark } = open([casterOf(large)], {
      placement: AreaPlacement.DIRECTION,
      area: cone,
      placed: east,
      layers: layersWith({ doors: [{ ...at, state: 1, axis: 'h' }] }),
    });
    expect(mark()).toEqual([7, 4.5]);
  });

  it("marks the server's point of origin once it answered for the direction", () => {
    const { mark } = open([casterOf(large)], {
      placement: AreaPlacement.DIRECTION,
      area: cone,
      placed: east,
      preview: create(PreviewSpellAreaResponseSchema, { origin: { col: 6, row: 5 } }),
    });
    expect(mark()).toEqual([7, 5.5]);
  });

  it('measures from the mount for a rider', () => {
    const horse = combatant({ id: 'h', label: 'Cavalo', col: 5, row: 4, spaceSquares: 2 });
    const rider = combatant({ id: 'w', label: 'Lia', col: 5, row: 4, mountedOnId: 'h' });
    const { el } = open([horse, rider], {
      rangeFt: 150,
      placed: { kind: 'point', square: { col: 9, row: 5 } },
    });
    expect(el.querySelector('.am__length')?.textContent).toBe(metersFixed(15));
  });

  it('centres on the nearest square of a big creature, at the distance the list says', () => {
    const ogre = combatant({ id: 'o', label: 'Ogro', col: 1, row: 4, spaceSquares: 2 });
    const { el, set, places } = open([casterOf(large), ogre], {
      rangeFt: 15,
      seen: [create(TargetInReachSchema, { combatantId: 'o', label: 'Ogro', distanceFt: 15 })],
    });
    el.querySelector<HTMLButtonElement>('.center__btn')!.click();
    set('spell', 'Sopro');
    el.querySelector('[role="listbox"]')!.dispatchEvent(
      new KeyboardEvent('keydown', { key: 'Enter', bubbles: true }),
    );
    expect(places).toEqual([{ kind: 'point', square: { col: 2, row: 4 } }]);
  });
});
