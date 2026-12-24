import { create } from '@bufbuild/protobuf';

import {
  AttackTargetsSchema,
  CombatantKind,
  CombatantSide,
  CombatantState,
  GetTurnOptionsResponseSchema,
  TargetInReachSchema,
} from '../../../gen/meurpg/play/v1/combat_pb';
import { combatant, encounter } from './combat-testing';
import {
  HELP_TASKS,
  attackIntro,
  attackRow,
  helpAllies,
  helpTargets,
  helpedText,
  taskRow,
} from './help-view';

const plain = (s: string) => s.replace(/\u00a0/g, ' ');
const party = CombatantSide.PARTY;

function table() {
  return encounter({
    combatants: [
      combatant({ id: 'o', label: 'Orla', kind: CombatantKind.PLAYER, side: party }),
      combatant({ id: 'v', label: 'Toren', kind: CombatantKind.PLAYER, side: party }),
      combatant({
        id: 'n',
        label: 'Nael',
        kind: CombatantKind.PLAYER,
        side: party,
        defeated: true,
      }),
      combatant({
        id: 'd',
        label: 'Ragna',
        kind: CombatantKind.PLAYER,
        side: party,
        state: CombatantState.DEAD,
      }),
      combatant({ id: 'h', label: 'Hobgoblin', side: CombatantSide.ENEMY }),
      combatant({ id: 'g', label: 'Goblin 1', side: CombatantSide.ENEMY }),
      combatant({ id: 'z', label: 'Goblin 2', side: CombatantSide.ENEMY }),
    ],
  });
}

const options = create(GetTurnOptionsResponseSchema, {
  attackTargets: [
    create(AttackTargetsSchema, {
      attackKey: 'a',
      targets: [
        create(TargetInReachSchema, { combatantId: 'g', distanceFt: 15 }),
        create(TargetInReachSchema, { combatantId: 'h', distanceFt: 5 }),
      ],
    }),
  ],
});

describe('what the Help sheet lists', () => {
  it('lists the allies that are standing, never the helper', () => {
    expect(helpAllies(table(), 'o').map((a) => a.label)).toEqual(['Toren']);
    expect(helpAllies(table(), 'nobody')).toEqual([]);
  });

  it('lists the creatures the helper sees with their distance, the ones within 1,5 m first', () => {
    const rows = helpTargets(options, table(), 'o');
    expect(rows.map((r) => [r.label, r.distanceFt, r.reachable])).toEqual([
      ['Hobgoblin', 5, true],
      ['Goblin 1', 15, false],
    ]);
    expect(helpTargets(null, table(), 'o')).toEqual([]);
  });

  it('measures the reach on the grid for a helper with no attack (a familiar), as the server does', () => {
    const e = encounter({
      combatants: [
        combatant({
          id: 'f',
          label: 'Nanquim',
          kind: CombatantKind.CREATURE,
          side: party,
          placed: true,
          col: 5,
          row: 3,
        }),
        combatant({
          id: 't',
          label: 'Toren',
          kind: CombatantKind.PLAYER,
          side: party,
          placed: true,
          col: 3,
          row: 3,
        }),
        combatant({
          id: 'g',
          label: 'Goblin',
          side: CombatantSide.ENEMY,
          placed: true,
          col: 4,
          row: 4,
        }),
        combatant({
          id: 'h',
          label: 'Hobgoblin',
          side: CombatantSide.ENEMY,
          placed: true,
          col: 8,
          row: 7,
        }),
      ],
    });
    const rows = helpTargets(create(GetTurnOptionsResponseSchema, {}), e, 'f');
    expect(rows.map((r) => [r.label, r.distanceFt, r.reachable])).toEqual([
      ['Goblin', 5, true], // the diagonal neighbour
      ['Hobgoblin', 25, false], // 3 across and 4 down: 5 squares
    ]);
  });

  describe.each([
    { size: 'Large', side: 2 },
    { size: 'Huge', side: 3 },
  ])('a familiar beside a $size creature', ({ side }) => {
    const [col, row] = [5, 4];
    const ask = (at: { col: number; row: number }, more: object = {}, target: object = {}) => {
      const e = encounter({
        combatants: [
          combatant({ id: 'f', label: 'Nanquim', side: party, placed: true, ...at, ...more }),
          combatant({
            id: 'o',
            label: 'Ogro',
            side: CombatantSide.ENEMY,
            placed: true,
            col,
            row,
            spaceSquares: side,
            ...target,
          }),
        ],
      });
      const [t] = helpTargets(create(GetTurnOptionsResponseSchema, {}), e, 'f');
      return [t.distanceFt, t.reachable];
    };

    it('reaches it from every square around it, and from none a square farther', () => {
      for (let c = col - 2; c <= col + side + 1; c++) {
        for (let r = row - 2; r <= row + side + 1; r++) {
          const away = Math.max(col - c, c - (col + side - 1), row - r, r - (row + side - 1));
          if (away >= 1) {
            expect(ask({ col: c, row: r }), `${c},${r}`).toEqual([away * 5, away === 1]);
          }
        }
      }
    });

    it('is measured from every square of a helper that is big too', () => {
      expect(ask({ col: col - side, row }, { spaceSquares: side })).toEqual([5, true]);
      expect(ask({ col: col - side - 1, row }, { spaceSquares: side })).toEqual([10, false]);
    });

    it('counts only the squares it holds while it squeezes', () => {
      const last = { col: col + side - 1, row: row + side - 1 };
      const squeezed = { squeezed: true, squeezedSquares: [last] };
      expect(ask({ col: col - 1, row }, {}, squeezed)).toEqual([side * 5, false]);
      expect(ask({ col: last.col + 1, row: last.row }, {}, squeezed)).toEqual([5, true]);
    });
  });

  it('measures from the mount of a helper that rides', () => {
    const e = encounter({
      combatants: [
        combatant({ id: 'm', label: 'Cavalo', side: party, col: 2, row: 2, spaceSquares: 2 }),
        combatant({ id: 'f', label: 'Nanquim', side: party, col: 2, row: 2, mountedOnId: 'm' }),
        combatant({ id: 'g', label: 'Goblin', side: CombatantSide.ENEMY, col: 4, row: 4 }),
      ],
    });
    const [t] = helpTargets(create(GetTurnOptionsResponseSchema, {}), e, 'f');
    expect([t.distanceFt, t.reachable]).toEqual([5, true]);
  });

  it('names the official tasks, with Percepção and Arcanismo among them', () => {
    const names = HELP_TASKS.map((t) => t.name);
    expect(names).toContain('Percepção');
    expect(names).toContain('Arcanismo');
    expect(HELP_TASKS.find((t) => t.name === 'Furtividade')?.key).toBe('skill:stealth');
    expect(HELP_TASKS).toHaveLength(18);
  });

  it('writes the rows of a check help as the board does', () => {
    const [toren] = helpAllies(table(), 'o');
    expect(taskRow(toren, 'Percepção')).toEqual({
      name: 'Toren · Percepção',
      sub: 'Vantagem no próximo teste de Percepção dele.',
    });
  });

  it('writes the rows of an attack help: within reach, and refused with the reason when farther', () => {
    const [toren] = helpAllies(table(), 'o');
    const [near, far] = helpTargets(options, table(), 'o');
    expect(plain(attackRow(toren, near).sub)).toBe('O Hobgoblin está a 1,5 m de você.');
    expect(attackRow(toren, near).name).toBe('Toren ataca o Hobgoblin');
    expect(attackRow(toren, near).blocked).toBe('');
    expect(plain(attackRow(toren, far).sub)).toBe('A 4,5 m de você.');
    expect(plain(attackRow(toren, far).blocked)).toBe('Longe demais: no máximo 1,5 m.');
    expect(plain(attackIntro(toren))).toBe(
      'O alvo precisa estar a até 1,5 m de você. O primeiro ataque de Toren contra ele terá vantagem.',
    );
  });

  it('keeps the far row whole for the master, with its reason as a warning', () => {
    const [toren] = helpAllies(table(), 'o');
    const [, far] = helpTargets(options, table(), 'o');
    const wight = { label: 'Wight', player: false };
    const row = attackRow(toren, far, wight, true);
    expect(row.blocked).toBe('');
    expect(plain(row.warn)).toBe('Longe demais: no máximo 1,5 m.');
    expect(plain(row.sub)).toBe('A 4,5 m do Wight.');
    expect(attackRow(toren, far).warn).toBe('');
  });

  it('names a player’s character bare when the master acts for it', () => {
    const [toren] = helpAllies(table(), 'o');
    const orla = { label: 'Orla', player: true };
    expect(plain(attackIntro(toren, orla))).toContain('a até 1,5 m de Orla.');
    expect(helpedText(toren, 'Percepção', null, orla).lead).toBe('Orla ajudou Toren.');
  });

  it('leaves the reach to the master where the combat has no map', () => {
    const noMap = create(GetTurnOptionsResponseSchema, {
      attackTargets: [
        create(AttackTargetsSchema, {
          attackKey: 'a',
          targets: [create(TargetInReachSchema, { combatantId: 'h' })],
        }),
      ],
    });
    const [row] = helpTargets(noMap, table(), 'o');
    expect(row.reachable).toBe(true);
    const [toren] = helpAllies(table(), 'o');
    expect(attackRow(toren, row).sub).toBe('');
  });

  it('says what was done', () => {
    const [toren] = helpAllies(table(), 'o');
    const [target] = helpTargets(options, table(), 'o');
    expect(helpedText(toren, 'Percepção', null)).toEqual({
      lead: 'Você ajudou Toren.',
      rest: 'Ele terá vantagem no próximo teste de Percepção.',
    });
    expect(helpedText(toren, null, target).rest).toBe(
      'O primeiro ataque dele contra o Hobgoblin terá vantagem.',
    );
  });
});
