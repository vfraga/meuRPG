import { CombatantKind } from '../../../gen/meurpg/play/v1/combat_pb';
import { CreatureSize } from '../../../gen/meurpg/rules/v1/rules_pb';
import { NO_LAYERS } from '../maps/layers';
import { Sight, type Vision } from '../maps/vision';
import { combatant } from './combat-testing';
import {
  type TeleportScene,
  pickableSquares,
  squareSpoken,
  teleportJudge,
  verdictText,
} from './teleport-pick';

const plain = (t: string) => t.replace(/\u00a0/g, ' ');

const COLUMNS = 12;
const ROWS = 8;
const REACH_FT = 30;

const caster = combatant({
  id: 'p',
  label: 'Pensantus',
  kind: CombatantKind.PLAYER,
  col: 2,
  row: 4,
});

function scene(over: Partial<TeleportScene> = {}): TeleportScene {
  return {
    caster: { col: 2, row: 4 },
    reachFt: REACH_FT,
    master: false,
    casterId: 'p',
    combatants: [caster],
    layers: null,
    fog: null,
    columns: COLUMNS,
    rows: ROWS,
    ...over,
  };
}

function fogOf(seen: readonly { col: number; row: number }[]): Vision {
  const states = new Uint8Array(COLUMNS * ROWS);
  for (const s of seen) {
    states[s.row * COLUMNS + s.col] = Sight.Bright;
  }
  return {
    columns: COLUMNS,
    rows: ROWS,
    states,
    revision: 1,
    characterOnMap: true,
    fogEnabled: true,
    groupVision: true,
    tilesPath: '',
    tileSquares: 0,
    tiles: [],
  };
}

describe('teleportJudge', () => {
  it('lets a player pick a free square in reach, and refuses one beyond it (6 squares)', () => {
    const judge = teleportJudge(scene());
    expect(judge({ col: 8, row: 4 })).toBe('ok');
    expect(judge({ col: 9, row: 4 })).toBe('far');
  });

  it('refuses a creature the player sees and a wall, but not the caster own square', () => {
    const judge = teleportJudge(
      scene({
        combatants: [caster, combatant({ id: 'g', label: 'Goblin', col: 4, row: 4 })],
        layers: { ...NO_LAYERS, columns: COLUMNS, rows: ROWS, walls: [{ col: 3, row: 4 }] },
      }),
    );
    expect(judge({ col: 4, row: 4 })).toBe('unavailable');
    expect(judge({ col: 3, row: 4 })).toBe('unavailable');
    expect(judge({ col: 2, row: 4 })).toBe('ok');
  });

  it('does not count a defeated creature as taking the square', () => {
    const judge = teleportJudge(
      scene({
        combatants: [
          caster,
          combatant({ id: 'g', label: 'Goblin', col: 4, row: 4, defeated: true }),
        ],
      }),
    );
    expect(judge({ col: 4, row: 4 })).toBe('ok');
  });

  it('refuses a square the fog does not show as seen now', () => {
    const judge = teleportJudge(scene({ fog: fogOf([{ col: 3, row: 4 }]) }));
    expect(judge({ col: 3, row: 4 })).toBe('ok');
    expect(judge({ col: 4, row: 4 })).toBe('unavailable');
  });

  it('tells the far square from the one that is out of sight: reach first, as the server does', () => {
    const judge = teleportJudge(scene({ fog: fogOf([]) }));
    expect(judge({ col: 11, row: 4 })).toBe('far');
  });

  it('holds the master to nothing: any square is his to try', () => {
    const judge = teleportJudge(scene({ master: true, fog: fogOf([]) }));
    expect(judge({ col: 11, row: 7 })).toBe('ok');
    expect(pickableSquares(scene({ master: true }))).toEqual([]);
  });
});

describe('pickableSquares and the words', () => {
  it('lists only the squares a player can pick', () => {
    const squares = pickableSquares(
      scene({
        fog: fogOf([
          { col: 3, row: 4 },
          { col: 9, row: 4 },
        ]),
      }),
    );
    expect(squares).toEqual([{ col: 3, row: 4 }]);
  });

  it('uses the words of the server refusals', () => {
    expect(verdictText('far')).toBe('Longe demais');
    expect(verdictText('unavailable')).toBe('Esse espaço não está disponível');
    expect(verdictText('ok')).toBe('');
  });

  it('says the square, its distance and whether it was picked', () => {
    const from = [{ col: 2, row: 4 }];
    expect(plain(squareSpoken({ col: 5, row: 4 }, from, 'ok'))).toBe(
      'Coluna 6, linha 5, a 4,5 m. Escolhido.',
    );
    expect(plain(squareSpoken({ col: 5, row: 4 }, from, 'far'))).toBe(
      'Coluna 6, linha 5, a 4,5 m. Longe demais.',
    );
  });
});

describe('teleportJudge: a big caster and the space held (#973)', () => {
  const big = combatant({ ...caster, spaceSquares: 2 });
  const layersWith = (over: Partial<typeof NO_LAYERS>) => ({
    ...NO_LAYERS,
    columns: COLUMNS,
    rows: ROWS,
    ...over,
  });

  it('measures the range from the space the caster holds, not from its stored square', () => {
    const judge = teleportJudge(scene({ combatants: [big] }));
    expect(judge({ col: 9, row: 4 })).toBe('ok'); // 6 squares from column 3, the space's right side
    expect(judge({ col: 10, row: 4 })).toBe('far');
  });

  it("measures a rider's range from the space of its mount", () => {
    const rider = combatant({
      ...caster,
      mountedOnId: 'm',
      spaceSquares: 2,
      size: CreatureSize.MEDIUM,
    });
    const mount = combatant({ id: 'm', label: 'Cavalo', col: 2, row: 4, spaceSquares: 2 });
    const judge = teleportJudge(scene({ combatants: [rider, mount] }));
    expect(judge({ col: 9, row: 4 })).toBe('ok');
    expect(judge({ col: 10, row: 4 })).toBe('far');
  });

  it('measures from the squares a squeezing caster holds', () => {
    const squeezed = combatant({
      ...big,
      squeezed: true,
      squeezedSquares: [{ col: 2, row: 4 }] as never,
    });
    const judge = teleportJudge(scene({ combatants: [squeezed] }));
    expect(judge({ col: 9, row: 4 })).toBe('far');
    expect(judge({ col: 7, row: 4 })).toBe('ok');
  });

  it('asks for the whole space free, never a squeeze', () => {
    for (const layer of ['walls', 'threeQuarters', 'noPass'] as const) {
      const judge = teleportJudge(
        scene({ combatants: [big], layers: layersWith({ [layer]: [{ col: 6, row: 5 }] }) }),
      );
      expect(judge({ col: 5, row: 4 }), layer).toBe('unavailable');
      expect(judge({ col: 7, row: 4 }), layer).toBe('ok');
    }
    const door = { col: 6, row: 5, state: 2, axis: 0 };
    const shut = teleportJudge(
      scene({ combatants: [big], layers: layersWith({ doors: [door as never] }) }),
    );
    expect(shut({ col: 5, row: 4 })).toBe('unavailable');
    const open = teleportJudge(
      scene({ combatants: [big], layers: layersWith({ doors: [{ ...door, state: 1 } as never] }) }),
    );
    expect(open({ col: 5, row: 4 })).toBe('ok');
  });

  it('refuses a space with a creature on any square, the mount left behind too, and one past the edge', () => {
    const goblin = combatant({ id: 'g', label: 'Goblin', col: 6, row: 5 });
    const judge = teleportJudge(scene({ combatants: [big, goblin] }));
    expect(judge({ col: 5, row: 4 })).toBe('unavailable');
    expect(judge({ col: 5, row: 2 })).toBe('ok');
    expect(judge({ col: 3, row: 7 })).toBe('unavailable'); // row 8 is off the map
    const rider = combatant({
      ...caster,
      mountedOnId: 'm',
      spaceSquares: 2,
      size: CreatureSize.MEDIUM,
    });
    const mount = combatant({ id: 'm', label: 'Cavalo', col: 2, row: 4, spaceSquares: 2 });
    expect(teleportJudge(scene({ combatants: [rider, mount] }))({ col: 3, row: 5 })).toBe(
      'unavailable',
    );
  });

  it("asks a rider for its own space, not for its mount's: the server's view gives it the mount's side", () => {
    const mount = combatant({ id: 'm', label: 'Cavalo', col: 2, row: 4, spaceSquares: 2 });
    const rider = combatant({
      ...caster,
      mountedOnId: 'm',
      spaceSquares: 2,
      size: CreatureSize.MEDIUM,
    });
    const judge = teleportJudge(
      scene({
        combatants: [rider, mount],
        layers: layersWith({ walls: [{ col: 6, row: 5 }] }),
        fog: fogOf([
          { col: 1, row: 4 },
          { col: 5, row: 4 },
          { col: 4, row: 7 },
        ]),
      }),
    );
    expect(judge({ col: 1, row: 4 })).toBe('ok'); // beside the mount
    expect(judge({ col: 5, row: 4 })).toBe('ok'); // beside the wall
    expect(judge({ col: 4, row: 7 })).toBe('ok'); // the last row
  });

  it('asks a big rider for the space of its own size', () => {
    const mount = combatant({ id: 'm', label: 'Elefante', col: 2, row: 4, spaceSquares: 3 });
    const rider = combatant({
      ...caster,
      mountedOnId: 'm',
      spaceSquares: 3,
      size: CreatureSize.LARGE,
    });
    const judge = teleportJudge(
      scene({ combatants: [rider, mount], layers: layersWith({ walls: [{ col: 7, row: 5 }] }) }),
    );
    expect(judge({ col: 6, row: 4 })).toBe('unavailable'); // 2 by 2 holds the wall
    expect(judge({ col: 5, row: 2 })).toBe('ok'); // 3 by 3 would not be on the map
  });

  it('refuses a square taken by any square of a bigger creature', () => {
    const ogre = combatant({ id: 'o', label: 'Ogro', col: 4, row: 3, spaceSquares: 2 });
    const judge = teleportJudge(scene({ combatants: [caster, ogre] }));
    expect(judge({ col: 5, row: 4 })).toBe('unavailable');
  });

  it('asks a player to see the whole space', () => {
    const judge = teleportJudge(
      scene({
        combatants: [big],
        fog: fogOf([
          { col: 5, row: 4 },
          { col: 6, row: 4 },
          { col: 5, row: 5 },
        ]),
      }),
    );
    expect(judge({ col: 5, row: 4 })).toBe('unavailable');
  });
});

describe('squareSpoken: the distance from the space held', () => {
  it('says the distance from the nearest square held', () => {
    const held = [
      { col: 2, row: 4 },
      { col: 3, row: 4 },
    ];
    expect(plain(squareSpoken({ col: 6, row: 4 }, held, 'ok'))).toBe(
      'Coluna 7, linha 5, a 4,5 m. Escolhido.',
    );
  });
});
