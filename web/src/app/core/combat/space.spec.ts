import { describe, expect, it } from 'vitest';

import { EncounterBlockedReason } from '../../../gen/meurpg/play/v1/combat_pb';
import type { MapLayers } from '../maps/layers';
import { NO_LAYERS } from '../maps/layers';
import { combatant } from './combat-testing';
import type { Square } from './combat-grid';
import {
  blockSquares,
  clampCorner,
  edgeSquare,
  heldSquares,
  judgeSpace,
  refusedState,
  spaceSide,
} from './space';
import { spaceLine, squeezedLine } from './space-line';

const sq = (col: number, row: number) => ({ col, row });
const troll = combatant({ id: 't', label: 'Troll', col: 0, row: 0, spaceSquares: 2 });
const layers = (over: Partial<MapLayers>): MapLayers => ({
  ...NO_LAYERS,
  columns: 10,
  rows: 8,
  ...over,
});

function judge(
  at: { col: number; row: number },
  over: {
    layers?: Partial<MapLayers>;
    others?: ReturnType<typeof combatant>[];
    mover?: typeof troll;
    walks?: boolean;
    grapples?: { grapplerId: string; grappledId: string }[];
  } = {},
) {
  const mover = over.mover ?? troll;
  return judgeSpace({
    mover,
    at,
    columns: 10,
    rows: 8,
    layers: over.layers ? layers(over.layers) : null,
    combatants: [mover, ...(over.others ?? [])],
    walks: over.walks ?? false,
    grapples: over.grapples ?? [],
  });
}

describe('the space of a creature', () => {
  it('takes the side the server sends, and one square when it sends none', () => {
    expect(spaceSide(troll)).toBe(2);
    expect(spaceSide(combatant({ id: 'a', label: 'Lia' }))).toBe(1);
  });

  it('holds its whole block, or only the squares it squeezes on', () => {
    expect(heldSquares(troll)).toEqual([sq(0, 0), sq(1, 0), sq(0, 1), sq(1, 1)]);
    const squeezed = combatant({
      id: 's',
      label: 'Troll',
      col: 3,
      row: 3,
      spaceSquares: 2,
      squeezed: true,
      squeezedSquares: [sq(3, 3), sq(4, 3)] as never,
    });
    expect(heldSquares(squeezed)).toEqual([sq(3, 3), sq(4, 3)]);
  });

  it('is stopped at the edge of the map', () => {
    expect(clampCorner(sq(9, 7), 2, 10, 8)).toEqual(sq(8, 6));
    expect(clampCorner(sq(-1, -2), 3, 10, 8)).toEqual(sq(0, 0));
  });
});

describe('edgeSquare', () => {
  it('reads a portcullis as the server does: no wall for an area, unlike a shut door', () => {
    const body = { at: { col: 6, row: 4 }, side: 2, held: blockSquares({ col: 6, row: 4 }, 2) };
    const east = { dx: 1, dy: 0 } as const;
    const from = (state: 2 | 3 | 4 | 5) =>
      edgeSquare(body, east, layers({ doors: [{ col: 7, row: 4, state, axis: 'v' }] }));
    expect(from(4)).toEqual({ col: 7, row: 4 });
    for (const shut of [2, 3, 5] as const) {
      expect(from(shut)).toEqual({ col: 7, row: 5 });
    }
  });
});

describe('judgeSpace', () => {
  it('is free on open ground, and says when it touches the edge', () => {
    expect(judge(sq(3, 3)).state).toBe('free');
    for (const at of [sq(0, 3), sq(3, 0), sq(8, 3), sq(3, 6)]) {
      expect(judge(at).state).toBe('edge');
    }
  });

  it('names every creature on the space, in combat order, and hatches the shared squares', () => {
    const lia = combatant({ id: 'a', label: 'Lia', col: 4, row: 3 });
    const toren = combatant({ id: 'b', label: 'Toren', col: 3, row: 4 });
    const found = judge(sq(3, 3), { others: [lia, toren] });
    expect(found.state).toBe('taken');
    expect(found.who).toEqual(['Lia', 'Toren']);
    expect(found.blocked).toEqual([sq(4, 3), sq(3, 4)]);
  });

  it('passes over itself, its mount or rider, the defeated and the unplaced', () => {
    const rider = combatant({ id: 't', label: 'Troll', spaceSquares: 2, mountedOnId: 'm' });
    const others = [
      combatant({ id: 'm', label: 'Cavalo', col: 3, row: 3, spaceSquares: 2 }),
      combatant({ id: 'd', label: 'Zumbi', col: 3, row: 3, defeated: true }),
      combatant({ id: 'u', label: 'Lia', col: 3, row: 3, placed: false }),
    ];
    expect(judge(sq(3, 3), { others, mover: rider }).state).toBe('free');
  });

  it('counts only the squares a squeezed creature holds', () => {
    const squeezed = combatant({
      id: 's',
      label: 'Lia',
      col: 3,
      row: 3,
      spaceSquares: 2,
      squeezed: true,
      squeezedSquares: [sq(3, 3), sq(4, 3)] as never,
    });
    expect(judge(sq(3, 4), { others: [squeezed] }).state).toBe('free');
    expect(judge(sq(3, 2), { others: [squeezed] }).state).toBe('taken');
  });

  it('squeezes where a block one square smaller can still be stood on', () => {
    for (const blocking of [
      { walls: [sq(3, 4), sq(4, 4)] },
      { threeQuarters: [sq(3, 4), sq(4, 4)] },
      { noPass: [sq(3, 4), sq(4, 4)] },
      {
        doors: [
          { ...sq(3, 4), state: 2 as const, axis: 'h' as const },
          { ...sq(4, 4), state: 3 as const, axis: 'h' as const },
        ],
      },
    ]) {
      const found = judge(sq(3, 3), { layers: blocking });
      expect(found.state).toBe('squeezed');
      expect(found.held).toEqual([sq(3, 3), sq(4, 3)]);
      expect(found.blocked).toEqual([sq(3, 4), sq(4, 4)]);
    }
    expect(
      judge(sq(3, 3), { layers: { doors: [{ ...sq(3, 3), state: 1, axis: 'h' }] } }).state,
    ).toBe('free');
  });

  it('refuses a wall only when no block one square smaller is free of walls', () => {
    const huge = combatant({ id: 'h', label: 'Gigante', spaceSquares: 3 });
    const corridor = [sq(3, 4), sq(4, 4), sq(5, 4)];
    expect(judge(sq(3, 3), { layers: { walls: corridor }, mover: huge }).state).toBe('wall');
    const row = judge(sq(3, 3), { layers: { walls: [sq(3, 5), sq(4, 5), sq(5, 5)] }, mover: huge });
    expect(row.state).toBe('squeezed');
    expect(row.held).toHaveLength(6);
    // The middle square walled leaves no 2 by 2 block.
    const middle = judge(sq(3, 3), { layers: { walls: [sq(4, 4)] }, mover: huge });
    expect(middle.state).toBe('wall');
    expect(middle.blocked).toEqual([sq(4, 4)]);
  });

  it('does not refuse columns or shut doors, whatever they leave', () => {
    const all = [sq(3, 3), sq(4, 3), sq(3, 4), sq(4, 4)];
    expect(judge(sq(3, 3), { layers: { threeQuarters: all } }).state).toBe('free');
    const doors = all.map((s) => ({ ...s, state: 2 as const, axis: 'h' as const }));
    expect(judge(sq(3, 3), { layers: { doors } }).state).toBe('free');
  });

  it('refuses two walls that leave only two squares touching at a corner', () => {
    for (const walls of [
      [sq(3, 3), sq(4, 4)],
      [sq(4, 3), sq(3, 4)],
    ]) {
      const found = judge(sq(3, 3), { layers: { walls } });
      expect(found.state).toBe('wall');
      expect(found.blocked).toEqual(walls);
    }
  });

  it('does not call squeezed a pair at a corner left by columns, "Não dá para passar" or shut doors', () => {
    const corners = [sq(3, 3), sq(4, 4)];
    const doors = corners.map((s) => ({ ...s, state: 2 as const, axis: 'h' as const }));
    for (const blocking of [
      { threeQuarters: corners },
      { noPass: corners },
      { doors },
      { walls: [sq(3, 3)], threeQuarters: [sq(4, 4)] },
    ]) {
      expect(judge(sq(3, 3), { layers: blocking }).state).toBe('free');
      expect(judge(sq(0, 0), { layers: { threeQuarters: [sq(0, 0), sq(1, 1)] } }).state).toBe(
        'edge',
      );
    }
  });

  it('judges a door by its state and by whether the drop walks or places', () => {
    // 1 open, 2 closed, 3 locked, 4 barred, 5 secret.
    const at = (state: 1 | 2 | 3 | 4 | 5, walks: boolean) =>
      judge(sq(3, 3), {
        walks,
        layers: {
          doors: [sq(3, 4), sq(4, 4)].map((s) => ({ ...s, state, axis: 'h' as const })),
        },
      }).state;
    // Placed, the door stays as it is.
    expect([1, 2, 3, 4, 5].map((d) => at(d as 1, false))).toEqual([
      'free',
      'squeezed',
      'squeezed',
      'squeezed',
      'squeezed',
    ]);
    // A walk leaves it shut too while it can squeeze beside it.
    expect([1, 2, 3, 4, 5].map((d) => at(d as 1, true))).toEqual([
      'free',
      'squeezed',
      'squeezed',
      'squeezed',
      'squeezed',
    ]);
  });

  it('opens for a walk only the doors it cannot stand without', () => {
    const door = (s: Square) => ({ ...s, state: 2 as const, axis: 'h' as const });
    const beside = judge(sq(3, 3), { walks: true, layers: { doors: [door(sq(4, 3))] } });
    expect([beside.state, beside.blocked]).toEqual(['squeezed', [sq(4, 3)]]);
    expect(beside.held).toEqual([sq(3, 3), sq(3, 4), sq(4, 4)]);
    // Every square of the space is a door: it opens them, and a square nobody stands on still squeezes it.
    const all = blockSquares(sq(3, 3), 2);
    expect(judge(sq(3, 3), { walks: true, layers: { doors: all.map(door) } }).state).toBe('free');
    const across = judge(sq(3, 3), {
      walks: true,
      layers: { doors: [sq(3, 3), sq(3, 4)].map(door), noPass: [sq(4, 3), sq(4, 4)] },
    });
    expect([across.state, across.held]).toEqual(['squeezed', [sq(3, 3), sq(3, 4)]]);
  });

  it('does not count the creature it holds when the drop walks, which takes it along', () => {
    const lia = combatant({ id: 'a', label: 'Lia', col: 3, row: 3 });
    const grapples = [{ grapplerId: 't', grappledId: 'a' }];
    expect(judge(sq(3, 3), { others: [lia], grapples, walks: true }).state).toBe('free');
    expect(judge(sq(3, 3), { others: [lia], grapples, walks: false }).state).toBe('taken');
    const other = [{ grapplerId: 'x', grappledId: 'a' }];
    expect(judge(sq(3, 3), { others: [lia], grapples: other, walks: true }).state).toBe('taken');
  });

  it('refuses a creature even beside a wall, but not one inside the wall', () => {
    const lia = combatant({ id: 'a', label: 'Lia', col: 3, row: 3 });
    const found = judge(sq(3, 3), { layers: { walls: [sq(3, 4), sq(4, 4)] }, others: [lia] });
    expect(found.state).toBe('taken');
    const inWall = combatant({ id: 'w', label: 'Lia', col: 3, row: 4 });
    expect(
      judge(sq(3, 3), { layers: { walls: [sq(3, 4), sq(4, 4)] }, others: [inWall] }).state,
    ).toBe('squeezed');
  });

  it('never judges a creature of one square', () => {
    const lia = combatant({ id: 'a', label: 'Lia' });
    const other = combatant({ id: 'b', label: 'Toren', col: 3, row: 3 });
    expect(
      judge(sq(3, 3), { mover: lia, others: [other], layers: { walls: [sq(3, 3)] } }).state,
    ).toBe('free');
  });
});

describe('the refusal of the server', () => {
  it('has a state for the three reasons of the room check, and none for the others', () => {
    expect(refusedState(EncounterBlockedReason.WALL_ON_SQUARE)).toBe('wall');
    expect(refusedState(EncounterBlockedReason.SQUARE_OCCUPIED)).toBe('taken');
    expect(refusedState(EncounterBlockedReason.SPACE_OFF_MAP)).toBe('offMap');
    expect(refusedState(EncounterBlockedReason.TOO_FAR)).toBeNull();
  });
});

describe('the sentences under the map', () => {
  const said = (...args: Parameters<typeof spaceLine>) => {
    const line = spaceLine(...args);
    return { ...line, text: (line.strong + line.rest).replaceAll('\u00a0', ' ') };
  };

  it('says the size and the answer for each state', () => {
    expect(said('free', 'Troll', 2, [])).toMatchObject({
      icon: 'check',
      look: 'neutral',
      text: 'Troll ocupa 3 m por 3 m. Solte para colocar aqui.',
    });
    expect(said('edge', 'Troll', 3, []).text).toBe(
      'Troll ocupa 4,5 m por 4,5 m e encosta na borda do mapa. Solte para colocar aqui.',
    );
    expect(said('wall', 'Troll', 4, [])).toMatchObject({
      icon: 'block',
      look: 'danger',
      text: 'Não cabe aqui: há uma parede nesse espaço. Troll ocupa 6 m por 6 m.',
    });
    expect(said('offMap', 'Troll', 2, []).text).toBe(
      'Não cabe aqui: o espaço passa da borda do mapa. Troll ocupa 3 m por 3 m.',
    );
    expect(said('squeezed', 'Troll', 2, [])).toMatchObject({
      icon: 'compress',
      look: 'warning',
      text: 'Aqui só cabe espremendo-se. Troll ocupa 3 m por 3 m. Solte para colocar.',
    });
  });

  it('names one, two and three creatures, and keeps today’s sentence without a name', () => {
    expect(said('taken', 'Troll', 2, ['Lia']).text).toBe(
      'Não cabe aqui: Lia está nesse espaço. Troll ocupa 3 m por 3 m.',
    );
    expect(said('taken', 'Troll', 2, ['Lia', 'Toren']).strong).toBe(
      'Não cabe aqui: Lia e Toren estão nesse espaço.',
    );
    expect(said('taken', 'Troll', 2, ['Lia', 'Toren', 'Zumbi']).strong).toBe(
      'Não cabe aqui: Lia, Toren e Zumbi estão nesse espaço.',
    );
    expect(said('taken', 'Troll', 2, []).text).toBe('Ocupado: escolha outro quadrado.');
  });

  it('keeps a number with its unit', () => {
    expect(spaceLine('free', 'Troll', 2, []).strong).toContain('3\u00a0m');
  });

  it('says what the drop left squeezed', () => {
    const line = squeezedLine('Troll');
    expect(line.strong + line.rest).toBe(
      'Troll: Espremido. Move-se pelo dobro, ataca com desvantagem e sofre ataques com vantagem.',
    );
    expect(line).toMatchObject({ icon: 'compress', look: 'warning' });
  });
});
