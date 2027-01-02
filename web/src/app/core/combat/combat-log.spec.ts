import { type MessageInitShape, create } from '@bufbuild/protobuf';

import {
  CombatantStateKind,
  DamageStepKind,
  RollMode,
} from '../../../gen/meurpg/play/v1/combat_rolls_pb';

import {
  AttackOutcome,
  type CombatLogEntry,
  CombatLogEntrySchema,
  CombatLogKind,
  CombatLogRoundSchema,
  CoverDegree,
  CoverSource,
  DeathSaveOutcome,
  JumpKind,
  PendingDamageStatus,
  SaveOutcome,
  SpellEffectKind,
  WildShapeEndReason,
} from '../../../gen/meurpg/play/v1/combat_pb';
import {
  article,
  entryCount,
  latestLine,
  logGroups,
  logLine,
  truncateGroups,
  undoLabel,
  undoableEntry,
} from './combat-log';

type Over = Omit<MessageInitShape<typeof CombatLogEntrySchema>, 'damage' | '$typeName'> & {
  damage?: {
    status: PendingDamageStatus;
    amount: number;
    defeated?: boolean;
    rolledAmount?: number;
    concentrationDc?: number;
    deathFailuresAdded?: number;
    relentlessEndurance?: boolean;
    healing?: boolean;
    down?: boolean;
  };
};

function entry(over: Over): CombatLogEntry {
  const { damage, ...rest } = over;
  return create(CombatLogEntrySchema, {
    id: Math.random().toString(36).slice(2),
    ...rest,
    damage: damage && {
      ...damage,
      targetDefeated: damage.defeated ?? false,
      targetDown: damage.down ?? false,
    },
  });
}

const attack = (over: Over) =>
  entry({ kind: CombatLogKind.ATTACK, outcome: AttackOutcome.HIT, ...over });

describe('the combat log sentences (timeline.md, Rodadas 1 and 2)', () => {
  it('writes an attack with its damage, and a defeat', () => {
    expect(
      logLine(
        attack({
          actorLabel: 'Toren',
          targetLabel: 'Goblin 1',
          key: 'equipment:battleaxe',
          keyNamePt: 'Machado de batalha',
          damage: { status: PendingDamageStatus.APPLIED, amount: 9, defeated: true },
        }),
      )?.text,
    ).toBe(' ataca o Goblin 1 com o Machado de batalha: acertou, 9 de dano. Goblin 1 derrotado');
  });

  it('says "atira" for a shot, and the article of each name', () => {
    const shot = attack({
      actorLabel: 'Capitão Goblin',
      targetLabel: 'Toren',
      key: 'equipment:shortbow',
      keyNamePt: 'Arco curto',
      damage: { status: PendingDamageStatus.APPLIED, amount: 5 },
    });
    expect(logLine(shot)?.text).toBe(' atira no Toren com o Arco curto: acertou, 5 de dano');
    const onBrisa = attack({
      actorLabel: 'Goblin 2',
      targetLabel: 'Brisa',
      key: 'equipment:shortbow',
      keyNamePt: 'Arco curto',
      damage: { status: PendingDamageStatus.APPLIED, amount: 5 },
    });
    expect(logLine(onBrisa)?.text).toBe(' atira na Brisa com o Arco curto: acertou, 5 de dano');
    const rapier = attack({
      actorLabel: 'Brisa',
      targetLabel: 'Capitão Goblin',
      key: 'equipment:rapier',
      keyNamePt: 'Rapieira',
      damage: { status: PendingDamageStatus.APPLIED, amount: 8 },
    });
    expect(logLine(rapier)?.text).toBe(
      ' ataca o Capitão Goblin com a Rapieira: acertou, 8 de dano',
    );
  });

  it('draws a spell attack with the spell icon, a weapon attack with the swords', () => {
    expect(
      logLine(
        attack({
          actorLabel: 'Pensantus',
          targetLabel: 'Goblin 2',
          key: 'spell:fire-bolt',
          keyNamePt: 'Raio de Fogo',
        }),
      )?.icon,
    ).toBe('auto_awesome');
    expect(
      logLine(attack({ actorLabel: 'Toren', targetLabel: 'Goblin 1', key: 'equipment:battleaxe' }))
        ?.icon,
    ).toBe('swords');
  });

  it('says when Escudo stopped the hit', () => {
    expect(
      logLine(
        attack({
          actorLabel: 'Capitão Goblin',
          targetLabel: 'Pensantus',
          key: 'equipment:shortbow',
          keyNamePt: 'Arco curto',
          outcome: AttackOutcome.MISS,
          stoppedByReaction: true,
        }),
      )?.text,
    ).toBe(' atira no Pensantus com o Arco curto: errou, o Escudo Arcano segurou');
  });

  it('names the class Escudo raised for the master, who alone receives it', () => {
    const line = logLine(
      attack({
        actorLabel: 'Capitão Goblin',
        targetLabel: 'Pensantus',
        key: 'equipment:shortbow',
        keyNamePt: 'Arco curto',
        outcome: AttackOutcome.MISS,
        stoppedByReaction: true,
        targetArmorClass: 18,
        attackRoll: { diceCount: 1, diceSides: 20, faces: [12], total: 16 },
      }),
    );
    expect(line?.text).toBe(
      ' atira no Pensantus com o Arco curto: errou, o Escudo Arcano segurou (CA 18)',
    );
  });

  it('says no class for a Parry, whose class the server did not raise', () => {
    const line = logLine(
      attack({
        actorLabel: 'Toren',
        targetLabel: 'Capitão Goblin',
        keyNamePt: 'Rapieira',
        outcome: AttackOutcome.MISS,
        stoppedByReaction: true,
        targetArmorClass: 15,
        attackRoll: { diceCount: 1, diceSides: 20, faces: [12], total: 16 },
      }),
    );
    expect(line?.text).toBe(
      ' ataca o Capitão Goblin com a Rapieira: errou, o Escudo Arcano segurou',
    );
  });

  it('says a miss, a critical, a pending and a discarded damage', () => {
    expect(
      logLine(
        attack({
          actorLabel: 'Brisa',
          targetLabel: 'Capitão Goblin',
          keyNamePt: 'Rapieira',
          outcome: AttackOutcome.MISS,
        }),
      )?.text,
    ).toBe(' ataca o Capitão Goblin com a Rapieira: errou');
    expect(
      logLine(
        attack({
          actorLabel: 'Goblin 3',
          targetLabel: 'Brisa',
          outcome: AttackOutcome.CRITICAL_HIT,
          damage: { status: PendingDamageStatus.ROLLED, amount: 11 },
        }),
      )?.text,
    ).toBe(' ataca a Brisa: crítico, 11 de dano, esperando o mestre aplicar');
    expect(
      logLine(
        attack({
          actorLabel: 'Goblin 3',
          targetLabel: 'Brisa',
          damage: { status: PendingDamageStatus.AWAITING_ROLL, amount: 0 },
        }),
      )?.text,
    ).toContain('falta rolar o dano');
    expect(
      logLine(
        attack({
          actorLabel: 'Goblin 3',
          targetLabel: 'Brisa',
          damage: { status: PendingDamageStatus.DISCARDED, amount: 5 },
        }),
      )?.text,
    ).toContain('5 de dano descartado');
  });

  it('gives the master the sum of an attack on a covered target, and nobody else', () => {
    const base = {
      kind: CombatLogKind.ATTACK,
      actorLabel: 'Pensantus',
      targetLabel: 'Goblin 2',
      key: 'spell:fire-bolt',
      keyNamePt: 'Raio de Fogo',
      outcome: AttackOutcome.MISS,
    };
    expect(
      logLine(
        entry({
          ...base,
          targetArmorClass: 17,
          coverBonus: 2,
          cover: CoverDegree.HALF,
          coverSource: CoverSource.MAP,
        }),
      )?.text,
    ).toBe(
      ' atira no Goblin 2 com o Raio de Fogo: errou (CA 17: 15 + 2 de meia cobertura, do mapa)',
    );
    // A player's line has no armor class, so it has no sum.
    expect(
      logLine(entry({ ...base, cover: CoverDegree.HALF, coverSource: CoverSource.MAP }))?.text,
    ).toBe(' atira no Goblin 2 com o Raio de Fogo: errou');
  });

  it('says "atira" for a net, and a heal as hit points regained', () => {
    expect(
      logLine(
        attack({
          actorLabel: 'Brisa',
          targetLabel: 'Toren',
          key: 'equipment:net',
          keyNamePt: 'Rede',
          outcome: AttackOutcome.MISS,
        }),
      )?.text,
    ).toBe(' atira no Toren com a Rede: errou');
    expect(
      logLine(
        attack({
          actorLabel: 'Brisa',
          targetLabel: 'Toren',
          damage: { status: PendingDamageStatus.APPLIED, amount: 7, healing: true },
        }),
      )?.text,
    ).toBe(' ataca o Toren: acertou recupera 7 PV');
  });

  it('says who fell, apart from who was defeated', () => {
    expect(
      logLine(
        attack({
          actorLabel: 'Toren',
          targetLabel: 'Brisa',
          damage: { status: PendingDamageStatus.APPLIED, amount: 5, down: true },
        }),
      )?.text,
    ).toBe(' ataca a Brisa: acertou, 5 de dano. Brisa caiu');
  });

  it("gives the cover sum only when the cover added to the armor class, and calls the mark the master's own", () => {
    const base = {
      kind: CombatLogKind.ATTACK,
      actorLabel: 'Pensantus',
      targetLabel: 'Goblin 2',
      key: 'spell:fire-bolt',
      keyNamePt: 'Raio de Fogo',
      outcome: AttackOutcome.MISS,
      targetArmorClass: 17,
      cover: CoverDegree.HALF,
    };
    expect(logLine(entry({ ...base, coverBonus: 0, coverSource: CoverSource.MAP }))?.text).toBe(
      ' atira no Goblin 2 com o Raio de Fogo: errou',
    );
    expect(logLine(entry({ ...base, coverBonus: 2, coverSource: CoverSource.MARK }))?.text).toBe(
      ' atira no Goblin 2 com o Raio de Fogo: errou (CA 17: 15 + 2 de meia cobertura, marcada por você)',
    );
  });

  it("writes a jump with its length, a high one with its height, and the master's reminder for rubble (E9-06)", () => {
    const plain = (t: string | undefined) => (t ?? '').replace(/\u00a0/g, ' ');
    expect(
      plain(
        logLine(
          entry({
            kind: CombatLogKind.MOVED,
            actorLabel: 'Toren',
            distanceFt: 15,
            distanceDft: 150,
            jump: JumpKind.LONG,
          }),
        )?.text,
      ),
    ).toBe(' saltou 4,5 m');
    expect(
      plain(
        logLine(
          entry({
            kind: CombatLogKind.MOVED,
            actorLabel: 'Toren',
            distanceFt: 15,
            distanceDft: 150,
            jump: JumpKind.LONG,
            jumpRunningStart: true,
          }),
        )?.text,
      ),
    ).toBe(' saltou 4,5 m, com corrida');
    expect(
      plain(
        logLine(
          entry({
            kind: CombatLogKind.MOVED,
            actorLabel: 'Toren',
            distanceDft: 0,
            jump: JumpKind.HIGH,
            jumpHeightDft: 60,
          }),
        )?.text,
      ),
    ).toBe(' saltou 1,8 m para cima');
    expect(
      plain(
        logLine(
          entry({
            kind: CombatLogKind.MOVED,
            actorLabel: 'Toren',
            distanceDft: 140,
            jump: JumpKind.LONG,
            landingDifficult: true,
          }),
        )?.text,
      ),
    ).toBe(' saltou 4,2 m e caiu em terreno difícil. Acrobacia CD 10 ou cai Derrubado');
    expect(
      plain(
        logLine(
          entry({
            kind: CombatLogKind.MOVED,
            actorLabel: 'Toren',
            distanceFt: 10,
            distanceDft: 100,
          }),
        )?.text,
      ),
    ).toBe(' anda 3,0 m');
  });

  it('says a creature in the air that came down "pousou", and keeps a jump\'s line without a map', () => {
    const plain = (t: string | undefined) => (t ?? '').replace(/\u00a0/g, ' ');
    const moved = (over: Partial<CombatLogEntry>, theatre = false) =>
      plain(
        logLine(entry({ kind: CombatLogKind.MOVED, actorLabel: 'Coruja', ...over }), '', {
          master: true,
          players: new Set<string>(),
          theatre,
        })?.text,
      );
    expect(moved({ landed: true })).toBe(' pousou');
    expect(moved({ distanceDft: 150 }, true)).toBe(' gastou 4,5 m de movimento');
    expect(moved({ distanceDft: 50, spentDft: 100, moveCrawling: true }, true)).toBe(
      ' anda 1,5 m, gasta 3,0 m de movimento (rastejando)',
    );
    expect(
      moved(
        { jump: JumpKind.LONG, distanceDft: 100, jumpRunningStart: true, landingDifficult: true },
        true,
      ),
    ).toBe(
      ' saltou 3,0 m, com corrida e caiu em terreno difícil. Acrobacia CD 10 ou cai Derrubado',
    );
    expect(moved({ jump: JumpKind.HIGH, jumpHeightDft: 60 }, true)).toBe(' saltou 1,8 m para cima');
  });

  it('says what a walk spent when it is not the distance', () => {
    const plain = (t: string | undefined) => (t ?? '').replace(/\u00a0/g, ' ');
    const walk = (over: Partial<CombatLogEntry>) =>
      plain(
        logLine(
          entry({ kind: CombatLogKind.MOVED, actorLabel: 'Jabuti', distanceDft: 157, ...over }),
        )?.text,
      );
    // Positive control: a plain walk and an old event say only the distance.
    expect(walk({ spentDft: 157 })).toBe(' anda 4,7 m');
    expect(walk({})).toBe(' anda 4,7 m');
    // Through allies, rubble, water or a climb (SRD 5.1): the panel's number is in the line.
    expect(walk({ spentDft: 207 })).toBe(' anda 4,7 m, gasta 6,2 m de movimento (terreno)');
    expect(walk({ spentDft: 314 })).toBe(' anda 4,7 m, gasta 9,4 m de movimento (terreno)');
    expect(walk({ spentDft: 314, moveDragging: true })).toBe(
      ' anda 4,7 m, gasta 9,4 m de movimento (arrastando)',
    );
    expect(walk({ spentDft: 314, moveCrawling: true })).toBe(
      ' anda 4,7 m, gasta 9,4 m de movimento (rastejando)',
    );
    expect(walk({ spentDft: 728, moveDragging: true, moveCrawling: true })).toBe(
      ' anda 4,7 m, gasta 21,8 m de movimento (terreno, arrastando, rastejando)',
    );
    // A jump keeps its own line.
    expect(walk({ spentDft: 207, jump: JumpKind.LONG })).toBe(' saltou 4,7 m');
    expect(walk({ spentDft: 314, moveDragging: true, jump: JumpKind.LONG })).toBe(
      ' saltou 4,7 m, gasta 9,4 m de movimento (arrastando)',
    );
  });

  it('writes moves, standard actions, hit point changes, reveals, start and end', () => {
    expect(
      logLine(entry({ kind: CombatLogKind.MOVED, actorLabel: 'Pensantus', distanceFt: 10 }))?.text,
    ).toBe(' anda 3\u00a0m');
    expect(
      logLine(
        entry({
          kind: CombatLogKind.ACTION,
          actorLabel: 'Brisa',
          key: 'standard:hide',
          keyNamePt: 'Esconder',
        }),
      )?.text,
    ).toBe(' se esconde');
    expect(
      logLine(
        entry({
          kind: CombatLogKind.ACTION,
          actorId: 'w',
          actorLabel: 'Wight',
          key: 'standard:dodge',
          keyNamePt: 'Esquivar',
        }),
        '',
        { master: false, players: new Set(), npcs: new Set(['w']) },
      ),
    ).toMatchObject({ icon: 'shield', text: ' está esquivando' });
    // A player's character (and a creature) reads the plain line, as before.
    expect(
      logLine(
        entry({
          kind: CombatLogKind.ACTION,
          actorId: 'p',
          actorLabel: 'Pensantus',
          key: 'standard:dodge',
          keyNamePt: 'Esquivar',
        }),
        '',
        { master: false, players: new Set(['Pensantus']), npcs: new Set(['w']) },
      ),
    ).toMatchObject({ icon: 'bolt', text: ' usa Esquivar' });
    expect(
      logLine(
        entry({
          kind: CombatLogKind.ACTION,
          actorLabel: 'Toren',
          key: 'standard:dash',
          keyNamePt: 'Disparada',
        }),
      )?.text,
    ).toBe(' usa Disparada');
    const adjusted = logLine(
      entry({
        kind: CombatLogKind.HIT_POINTS_ADJUSTED,
        targetLabel: 'Goblin 2',
        hitPointsDelta: -3,
        hitPointsAfter: 4,
        hidden: true,
      }),
    );
    expect([adjusted?.actor, adjusted?.text]).toEqual([
      'Goblin 2',
      ' perdeu 3 PV, por ajuste do mestre, agora com 4 PV',
    ]);
    const revealed = logLine(
      entry({ kind: CombatLogKind.REVEAL_CHANGED, targetLabel: 'Goblin 3', nowHidden: false }),
    );
    expect([revealed?.actor, revealed?.text]).toEqual(['Goblin 3', ' foi revelado aos jogadores']);
    expect(logLine(entry({ kind: CombatLogKind.COMBAT_BEGUN }), 'Emboscada na estrada')?.text).toBe(
      'Combate iniciado: Emboscada na estrada',
    );
    expect(logLine(entry({ kind: CombatLogKind.COMBAT_ENDED }))?.text).toBe('Combate encerrado');
  });

  it('marks what only the master sees, and skips a kind it does not know', () => {
    expect(
      logLine(
        entry({
          kind: CombatLogKind.ACTION,
          actorLabel: 'Goblin 3',
          key: 'standard:hide',
          hidden: true,
        }),
      )?.hidden,
    ).toBe(true);
    expect(logLine(entry({ kind: 99 as CombatLogKind, actorLabel: 'Alguém' }))).toBeNull();
    const rounds = [
      create(CombatLogRoundSchema, {
        round: 1,
        entries: [
          entry({ kind: 99 as CombatLogKind }),
          entry({ kind: CombatLogKind.MOVED, actorLabel: 'Toren', distanceFt: 5 }),
        ],
      }),
    ];
    expect(logGroups(rounds, 1)[0].lines.map((l) => l.actor)).toEqual(['Toren']);
  });
});

describe('the Inspiração of a roll (favor_text_pt)', () => {
  const rolled = attack({
    actorLabel: 'Brisa',
    targetLabel: 'Goblin 1',
    key: 'equipment:rapier',
    keyNamePt: 'Florete',
  });

  it('adds "<nome> usou a Inspiração." under the line of the roll', () => {
    const line = logLine({ ...rolled, favorTextPt: 'Brisa usou a Inspiração.' });
    expect(line?.notes).toContain('Brisa usou a Inspiração.');
    expect(line?.text).toContain('ataca o Goblin 1');
  });

  it('keeps the notes the line already has, and adds nothing when the roll used none', () => {
    expect(logLine(rolled)?.notes?.some((n) => n.includes('Inspiração'))).toBeFalsy();
    const withNote = logLine({ ...rolled, favorTextPt: 'Brisa usou a Inspiração.' });
    expect(withNote?.notes?.at(-1)).toBe('Brisa usou a Inspiração.');
  });
});

describe('what the master did for a character', () => {
  it('ends the line with "(pelo mestre)" for everyone who reads it, and only then', () => {
    const rounds = [
      create(CombatLogRoundSchema, {
        round: 1,
        entries: [
          entry({ kind: CombatLogKind.MOVED, actorLabel: 'Toren', distanceFt: 5, byMaster: true }),
          entry({ kind: CombatLogKind.MOVED, actorLabel: 'Brisa', distanceFt: 5 }),
        ],
      }),
    ];
    const [toren, brisa] = logGroups(rounds, 1)[0].lines;
    expect(toren.text.endsWith(' (pelo mestre)')).toBe(true);
    expect(brisa.text).not.toContain('pelo mestre');
  });
});

describe('the rounds of the log', () => {
  const rounds = [
    create(CombatLogRoundSchema, {
      round: 2,
      entries: [entry({ kind: CombatLogKind.MOVED, actorLabel: 'Pensantus', distanceFt: 10 })],
    }),
    create(CombatLogRoundSchema, {
      round: 1,
      entries: [entry({ kind: CombatLogKind.COMBAT_BEGUN })],
    }),
  ];

  it('groups latest first, "em andamento" for the current round, "A rodada 2 começou" at its end', () => {
    const groups = logGroups(rounds, 2);
    expect(groups.map((g) => [g.title, g.status])).toEqual([
      ['Rodada 2', 'em andamento'],
      ['Rodada 1', 'encerrada'],
    ]);
    expect(groups[0].lines.at(-1)?.text).toBe('A rodada 2 começou');
    expect(latestLine(groups)?.actor).toBe('Pensantus');
    expect(entryCount(groups)).toBe(2);
  });
});

describe('the articles of the names', () => {
  it('knows the feminine words that do not end in "a"', () => {
    expect(article('Mace')).toBe('a');
    expect(article('Foice')).toBe('a');
    expect(article('Glaive')).toBe('a');
    expect(article('Glaive de prata')).toBe('a');
    expect(article('Machado')).toBe('o');
  });
});

describe('the short view of the log', () => {
  it('keeps the rounds it reaches and stops when the lines run out', () => {
    const line = (text: string) => ({ text }) as never;
    const groups = [
      {
        round: 2,
        title: 'Rodada 2',
        status: 'em andamento',
        lines: [line('a'), line('b'), line('c')],
      },
      { round: 1, title: 'Rodada 1', status: 'encerrada', lines: [line('d'), line('e')] },
    ];
    expect(truncateGroups(groups, 2).map((g) => g.lines.length)).toEqual([2]);
    expect(truncateGroups(groups, 3).map((g) => g.lines.length)).toEqual([3]);
    expect(truncateGroups(groups, 4).map((g) => g.lines.length)).toEqual([3, 1]);
    expect(truncateGroups(groups, 0)).toEqual([]);
  });

  it('finds the undoable entry past the ones that cannot be undone', () => {
    const first = attack({ actorLabel: 'A', targetLabel: 'B', undoable: false });
    const second = attack({ actorLabel: 'A', targetLabel: 'B', undoable: true });
    const round = create(CombatLogRoundSchema, { round: 2, entries: [first, second] });
    expect(undoableEntry([round])).toBe(second);
    expect(
      undoableEntry([create(CombatLogRoundSchema, { round: 1, entries: [first] })]),
    ).toBeNull();
  });
});

describe('the undo label', () => {
  it('names the attack, with the damage', () => {
    const e = attack({
      actorLabel: 'Capitão Goblin',
      targetLabel: 'Toren',
      undoable: true,
      damage: { status: PendingDamageStatus.APPLIED, amount: 5 },
    });
    expect(undoLabel(e)).toBe('o ataque do Capitão Goblin ao Toren');
    expect(
      undoLabel(
        attack({ actorLabel: 'Goblin 3', targetLabel: 'Brisa', outcome: AttackOutcome.MISS }),
      ),
    ).toBe('o ataque do Goblin 3 à Brisa (errou)');
    const round = create(CombatLogRoundSchema, { round: 2, entries: [e] });
    expect(undoableEntry([round])).toBe(e);
  });

  it('reads "acertou" and nothing of a damage for a hit that rolls none, in the line and in the undo (#1034)', () => {
    // What the server sends for a web or a tendril: the outcome, and no damage at all, to every reader.
    const e = attack({ actorLabel: 'Aranha', targetLabel: 'Brisa', outcome: AttackOutcome.HIT });
    for (const master of [true, false]) {
      const line = logLine(e, '', { master, players: new Set(['Brisa']) })!.text.replace(
        /\u00a0/g,
        ' ',
      );
      expect(line).toContain('Brisa');
      expect(line.endsWith(': acertou'), line).toBe(true);
    }
    expect(undoLabel(e)).toBe('o ataque da Aranha à Brisa');
  });
});

describe('the log of spells, reactions, the fallen and conditions', () => {
  const roll = (faces: number[], modifier: number) =>
    ({
      diceCount: faces.length,
      diceSides: 20,
      faces,
      modifier,
      total: faces.reduce((a, b) => a + b, 0) + modifier,
      physical: false,
    }) as never;

  it('says how far a failed save pushed a target, and when something stopped the push', () => {
    const wave = (target: object) =>
      logLine(
        entry({
          kind: CombatLogKind.SPELL_CAST,
          actorLabel: 'Pensantus',
          keyNamePt: 'Onda Trovejante',
          spell: {
            slot: { level: 1, pact: false },
            concentrating: false,
            concentrationEnded: false,
            targets: [
              {
                targetId: 'g',
                targetLabel: 'Goblin 1',
                darts: 0,
                outcome: AttackOutcome.UNSPECIFIED,
                save: { outcome: SaveOutcome.FAILED, dc: 13 },
                ...target,
              },
            ],
          },
        } as never),
      )?.text?.replace(/\u00a0/g, ' ');
    expect(wave({ pushedFt: 10 })).toContain(
      'Goblin 1 falhou (CD 13); empurrão de 3 m · 2 quadrados',
    );
    expect(wave({ pushedFt: 5, pushStopped: true })).toContain(
      'empurrão de 1,5 m · 1 quadrado, que parou antes: parede, porta, borda do mapa ou criatura',
    );
    expect(wave({ pushedFt: 0, pushStopped: true })).toContain(
      'falhou (CD 13); não saiu do lugar: parede, porta, borda do mapa ou criatura',
    );
    expect(wave({ pushNoMap: true })).toContain(
      'o mestre posiciona a criatura, porque o combate não tem mapa',
    );
    expect(wave({ save: { outcome: SaveOutcome.SAVED, dc: 13 } })).not.toContain('empurrão');
  });

  it('writes a cast with its darts, a save and the concentration that ended', () => {
    const darts = entry({
      kind: CombatLogKind.SPELL_CAST,
      actorLabel: 'Pensantus',
      keyNamePt: 'Mísseis Mágicos',
      spell: {
        slot: { level: 1, pact: false },
        concentrating: false,
        concentrationEnded: false,
        targets: [
          {
            targetId: 'c',
            targetLabel: 'Capitão Goblin',
            darts: 2,
            outcome: AttackOutcome.UNSPECIFIED,
            damage: { status: PendingDamageStatus.APPLIED, amount: 7 },
          },
          {
            targetId: 'g',
            targetLabel: 'Goblin 2',
            darts: 1,
            outcome: AttackOutcome.UNSPECIFIED,
            damage: { status: PendingDamageStatus.APPLIED, amount: 5 },
          },
        ],
      },
    } as never);
    expect(logLine(darts)?.text).toBe(
      ' conjura Mísseis Mágicos (1º\u00a0nível): 2 dardos no Capitão Goblin, 7 de dano; 1 dardo no Goblin 2, 5 de dano',
    );
    expect(logLine(darts)?.icon).toBe('auto_awesome');
    const save = entry({
      kind: CombatLogKind.SPELL_CAST,
      actorLabel: 'Pensantus',
      keyNamePt: 'Mãos Flamejantes',
      spell: {
        slot: { level: 1, pact: false },
        concentrationEnded: true,
        targets: [
          {
            targetId: 'g',
            targetLabel: 'Goblin 1',
            save: { outcome: 2, dc: 14 },
            damage: { status: PendingDamageStatus.APPLIED, amount: 10, half: false },
          },
          {
            targetId: 'h',
            targetLabel: 'Goblin 2',
            save: { outcome: 1, dc: 14 },
            damage: { status: PendingDamageStatus.APPLIED, amount: 5, half: true },
          },
        ],
      },
    } as never);
    expect(logLine(save)?.text).toBe(
      ' conjura Mãos Flamejantes (1º\u00a0nível): o Goblin 1 falhou (CD 14), 10 de dano; o Goblin 2 resistiu (CD 14), 5 de dano (metade). A concentração anterior acabou',
    );
  });

  it('notes the save the app rolled again for a halfling, for whoever reads its dice', () => {
    const cast = (withRoll: boolean) =>
      entry({
        kind: CombatLogKind.SPELL_CAST,
        actorLabel: 'Brisa',
        keyNamePt: 'Chama Sagrada',
        spell: {
          targets: [
            {
              targetId: 't',
              targetLabel: 'Toren',
              save: {
                outcome: 1,
                dc: 13,
                roll: withRoll
                  ? {
                      diceCount: 1,
                      diceSides: 20,
                      faces: [15],
                      modifier: 2,
                      total: 17,
                      rerolled: [{ index: 0, from: 1, to: 15, sourceKey: 'trait:lucky' }],
                    }
                  : undefined,
              },
            },
          ],
        },
      } as never);
    expect(logLine(cast(true))?.notes).toEqual(['Sortudo: 1 → 15']);
    expect(logLine(cast(false))?.notes).toBeUndefined();
  });

  it("tells the master that an NPC's saving throw has no known bonus, and nobody else", () => {
    const cast = entry({
      kind: CombatLogKind.SPELL_CAST,
      actorLabel: 'Pensantus',
      keyNamePt: 'Mãos Flamejantes',
      spell: {
        slot: { level: 1, pact: false },
        targets: [
          {
            targetId: 'g',
            targetLabel: 'Goblin 1',
            save: {
              outcome: 2,
              dc: 14,
              bonusKnown: false,
              roll: { diceCount: 1, diceSides: 20, faces: [13], modifier: 0, total: 13 },
            },
          },
          {
            targetId: 'c',
            targetLabel: 'Capitão Goblin',
            save: {
              outcome: 1,
              dc: 14,
              bonusKnown: true,
              roll: { diceCount: 1, diceSides: 20, faces: [15], modifier: 2, total: 17 },
            },
          },
        ],
      },
    } as never);
    const master = { master: true, players: new Set<string>() };
    expect(logLine(cast, '', master)?.text).toContain(
      'o Goblin 1 falhou (CD 14; d20 13, bônus desconhecido)',
    );
    // Positive control: a known bonus says nothing more.
    expect(logLine(cast, '', master)?.text).toContain('o Capitão Goblin resistiu (CD 14)');
    // A player reads `bonus_known` false on their own roll too, and it means nothing.
    const player = { master: false, players: new Set(['Goblin 1']) };
    expect(logLine(cast, '', player)?.text).not.toContain('sem bônus');
  });

  it('names who a spell with no effect the app knows touches', () => {
    const sleep = entry({
      kind: CombatLogKind.SPELL_CAST,
      actorLabel: 'Pensantus',
      keyNamePt: 'Sono',
      spell: {
        slot: { level: 1, pact: false },
        targets: [
          { targetId: 'g', targetLabel: 'Goblin 1' },
          { targetId: 'h', targetLabel: 'Goblin 2' },
        ],
      },
    } as never);
    expect(logLine(sleep)?.text).toBe(' conjura Sono (1º\u00a0nível) no Goblin 1 e no Goblin 2');
  });

  it('writes a reaction window as the one line the server wrote for whoever reads it', () => {
    const line = logLine(
      entry({
        kind: CombatLogKind.REACTION_WINDOW,
        actorLabel: 'Brisa',
        reactionTextPt: 'Brisa usou Esquiva Sobrenatural: o dano caiu pela metade.',
      }),
    );
    expect(line?.actor).toBe('');
    expect(line?.text).toBe('Brisa usou Esquiva Sobrenatural: o dano caiu pela metade.');
  });

  it('writes the reaction and an opportunity attack', () => {
    expect(
      logLine(
        entry({
          kind: CombatLogKind.REACTION,
          actorLabel: 'Pensantus',
          keyNamePt: 'Escudo Arcano',
          spell: { slot: { level: 1, pact: false } },
        } as never),
      )?.text,
    ).toBe(' conjura Escudo Arcano (1º\u00a0nível), com a reação');
    expect(
      logLine(
        entry({
          kind: CombatLogKind.REACTION,
          actorLabel: 'Couatl',
          keyNamePt: 'Escudo Arcano',
          spell: { slot: { level: 1, pact: false, resource: 'innate_3_day_shield' } },
        } as never),
      )?.text,
    ).toBe(' conjura Escudo Arcano (conjuração inata), com a reação');
    expect(
      logLine(
        entry({
          kind: CombatLogKind.REACTION,
          actorLabel: 'Couatl',
          keyNamePt: 'Escudo Arcano',
          spell: { slot: { level: 1, pact: false, resource: 'innate' } },
        } as never),
      )?.text,
    ).toBe(' conjura Escudo Arcano (conjuração inata), com a reação');
    expect(
      logLine(
        attack({
          actorLabel: 'Pensantus',
          targetLabel: 'Goblin 1',
          key: 'equipment:dagger',
          keyNamePt: 'Adaga',
          asReaction: true,
          damage: { status: PendingDamageStatus.APPLIED, amount: 4 },
        }),
      )?.text,
    ).toBe(' ataca o Goblin 1 com a Adaga (ataque de oportunidade): acertou, 4 de dano');
  });

  it('names the warlock who gave up the attack to the familiar, and says nothing without one', () => {
    const sting = {
      actorLabel: 'Diabrete',
      targetLabel: 'Goblin',
      key: 'monster:imp#sting',
      keyNamePt: 'Ferrão',
    };
    expect(logLine(attack({ ...sting, attackGivenUpBy: 'Iara' }))?.text).toBe(
      ' ataca o Goblin com o Ferrão (Iara cedeu um ataque): acertou',
    );
    expect(logLine(attack({ ...sting, attackGivenUpBy: '' }))?.text).toBe(
      ' ataca o Goblin com o Ferrão: acertou',
    );
  });

  it('says that an opportunity attack sent the mover back to the reach, or could not', () => {
    const opportunity = {
      actorLabel: 'Pensantus',
      targetLabel: 'Goblin 1',
      key: 'equipment:dagger',
      keyNamePt: 'Adaga',
      asReaction: true,
      damage: { status: PendingDamageStatus.APPLIED, amount: 9, defeated: true },
    };
    expect(logLine(attack({ ...opportunity, returnedToReach: true }))?.text).toBe(
      ' ataca o Goblin 1 com a Adaga (ataque de oportunidade): acertou, 9 de dano. Goblin 1 derrotado. Goblin 1 voltou ao último quadrado dentro do alcance',
    );
    expect(logLine(attack({ ...opportunity, returnBlocked: true }))?.text).toBe(
      ' ataca o Goblin 1 com a Adaga (ataque de oportunidade): acertou, 9 de dano. Goblin 1 derrotado. Goblin 1 não pôde voltar ao último quadrado dentro do alcance: ele estava ocupado',
    );
    expect(logLine(attack(opportunity))?.text).not.toContain('voltou');
  });

  it('says under a line, a sentence for each creature, who its action made fall prone', () => {
    const blow = { actorLabel: 'Goblin 1', targetLabel: 'Toren', fell: ['Toren'] };
    expect(logLine(attack(blow))?.notes).toEqual(['Toren ficou Derrubado.']);
    const sleep = entry({
      kind: CombatLogKind.SPELL_CAST,
      actorLabel: 'Pensantus',
      keyNamePt: 'Sono',
      fell: ['Brisa', 'Toren'],
    });
    expect(logLine(sleep)?.notes).toEqual(['Brisa ficou Derrubado. Toren ficou Derrubado.']);
    expect(logLine(attack({ ...blow, fell: [] }))?.notes?.join() ?? '').not.toContain('Derrubado');
  });

  it('tells every damage type of a spell on a target, and the master the armor class of its attack', () => {
    const storm = (target: object) =>
      entry({
        kind: CombatLogKind.SPELL_CAST,
        actorLabel: 'Pensantus',
        keyNamePt: 'Tempestade de Gelo',
        spell: { slot: { level: 4, pact: false }, targets: [target] },
      } as never);
    const damages = {
      damage: { status: PendingDamageStatus.APPLIED, amount: 12, damageTypePt: 'contundente' },
      moreDamages: [{ status: PendingDamageStatus.APPLIED, amount: 8, damageTypePt: 'gélido' }],
    };
    expect(
      logLine(
        storm({ targetId: 'g', targetLabel: 'Goblin 1', save: { outcome: 2, dc: 15 }, ...damages }),
      )?.text,
    ).toBe(
      ' conjura Tempestade de Gelo (4º\u00a0nível): o Goblin 1 falhou (CD 15), 12 de dano, 8 de dano',
    );
    const bolt = {
      targetId: 'g',
      targetLabel: 'Goblin 1',
      outcome: AttackOutcome.HIT,
      damage: { status: PendingDamageStatus.APPLIED, amount: 6 },
      cover: CoverDegree.HALF,
      coverSource: CoverSource.MAP,
    };
    // Only the master's entry carries the armor class and the cover bonus; the player's line is as before.
    expect(logLine(storm({ ...bolt, targetArmorClass: 17, coverBonus: 2 }))?.text).toBe(
      ' conjura Tempestade de Gelo (4º\u00a0nível): no Goblin 1: acertou (CA 17: 15 + 2 de meia cobertura, do mapa), 6 de dano',
    );
    expect(logLine(storm(bolt))?.text).toBe(
      ' conjura Tempestade de Gelo (4º\u00a0nível): no Goblin 1: acertou, 6 de dano',
    );
  });

  it('writes a damage the master changed, the death save failures and the concentration reminder', () => {
    const hit = entry({
      kind: CombatLogKind.ATTACK,
      outcome: AttackOutcome.HIT,
      actorLabel: 'Capitão Goblin',
      targetLabel: 'Toren',
      key: 'equipment:scimitar',
      keyNamePt: 'Cimitarra',
      damage: {
        status: PendingDamageStatus.APPLIED,
        amount: 2,
        rolledAmount: 5,
        concentrationDc: 10,
      },
    } as never);
    expect(logLine(hit)?.text).toBe(
      ' ataca o Toren com a Cimitarra: acertou, 2 de dano (o dado deu 5). Teste de Constituição, CD 10, para manter a concentração',
    );
    const down = entry({
      kind: CombatLogKind.ATTACK,
      outcome: AttackOutcome.HIT,
      actorLabel: 'Goblin 3',
      targetLabel: 'Brisa',
      key: 'equipment:shortbow',
      keyNamePt: 'Arco curto',
      damage: { status: PendingDamageStatus.APPLIED, amount: 0, deathFailuresAdded: 1 },
    } as never);
    expect(logLine(down)?.text).toContain(', uma falha no teste contra a morte');
  });

  const atZero = (damage: object) =>
    logLine(
      entry({
        kind: CombatLogKind.ATTACK,
        outcome: AttackOutcome.HIT,
        actorLabel: 'Goblin 3',
        targetLabel: 'Brisa',
        key: 'equipment:shortbow',
        keyNamePt: 'Arco curto',
        damage: { status: PendingDamageStatus.APPLIED, ...damage },
      } as never),
    )?.text;

  it.each([
    [1, 'uma falha'],
    [2, 'duas falhas'],
    [3, 'três falhas'],
  ])('says the %i death save failures the server sent', (deathFailuresAdded, words) => {
    expect(atZero({ amount: 9, deathFailuresAdded })).toBe(
      ` atira na Brisa com o Arco curto: acertou, 9 de dano, ${words} no teste contra a morte`,
    );
  });

  it('says what the temporary hit points of a character at 0 took', () => {
    const line = ' atira na Brisa com o Arco curto: acertou';
    expect(atZero({ amount: 3, tempHpAbsorbed: 3 })).toBe(
      `${line}, 3 de dano, tudo nos PV temporários`,
    );
    expect(atZero({ amount: 8, tempHpAbsorbed: 5, deathFailuresAdded: 1 })).toBe(
      `${line}, 8 de dano (5 nos PV temporários), uma falha no teste contra a morte`,
    );
    expect(atZero({ amount: 3 })).toBe(`${line}, 3 de dano`);
  });

  it('says the half-orc stayed on its feet with Relentless Endurance', () => {
    const saved = entry({
      kind: CombatLogKind.ATTACK,
      outcome: AttackOutcome.HIT,
      actorLabel: 'Goblin 3',
      targetLabel: 'Tomala',
      key: 'equipment:shortbow',
      keyNamePt: 'Arco curto',
      damage: { status: PendingDamageStatus.APPLIED, amount: 9, relentlessEndurance: true },
    } as never);
    expect(logLine(saved)?.text).toContain('9 de dano. Resistência Implacável: fica com 1 PV');
  });

  it('writes a death save for the one who may see the dice, and for the others', () => {
    const mine = entry({
      kind: CombatLogKind.DEATH_SAVE,
      actorLabel: 'Brisa',
      deathSave: {
        roll: roll([14], 0),
        outcome: 1,
        successes: 1,
        failures: 1,
        stable: false,
        dying: false,
      },
    } as never);
    expect(logLine(mine)?.text).toBe(
      ' rola o teste contra a morte: 1d20 (14) = 14, sucesso (1 sucesso, 1 falha)',
    );
    const others = entry({
      kind: CombatLogKind.DEATH_SAVE,
      actorLabel: 'Brisa',
      deathSave: { outcome: 2, successes: 1, failures: 2 },
    } as never);
    expect(logLine(others)?.text).toBe(' faz um teste contra a morte: falha (1 sucesso, 2 falhas)');
    const dying = entry({
      kind: CombatLogKind.DEATH_SAVE,
      actorLabel: 'Brisa',
      deathSave: { roll: roll([5], 0), outcome: 2, successes: 0, failures: 3, dying: true },
    } as never);
    expect(logLine(dying)?.text).toContain('Morrendo: o mestre confirma a morte');
    const back = entry({
      kind: CombatLogKind.DEATH_SAVE,
      actorLabel: 'Brisa',
      deathSave: { roll: roll([20], 0), outcome: 4 },
    } as never);
    expect(logLine(back)?.text).toBe(
      ' rola o teste contra a morte: 1d20 (20) = 20, volta com 1 PV',
    );
  });

  it('writes both d20 of a death save with disadvantage, and the one that counts', () => {
    const line = entry({
      kind: CombatLogKind.DEATH_SAVE,
      actorLabel: 'Brisa',
      deathSave: {
        roll: { diceCount: 2, diceSides: 20, faces: [17, 8], countedIndex: 1, total: 8 },
        mode: RollMode.DISADVANTAGE,
        outcome: 2,
        failures: 1,
      },
    } as never);
    expect(logLine(line)?.text).toBe(
      ' rola o teste contra a morte: 2d20 (17, 8), vale o menor: 8, falha (0 sucessos, 1 falha)',
    );
  });

  it('keeps the roll when a stable save still carries it', () => {
    const stable = entry({
      kind: CombatLogKind.DEATH_SAVE,
      actorLabel: 'Brisa',
      deathSave: { roll: roll([12], 0), stable: true, successes: 3, failures: 0 },
    } as never);
    expect(logLine(stable)?.text).toContain('rola o teste contra a morte');
  });

  it('writes the confirmed death and the conditions', () => {
    expect(
      logLine(entry({ kind: CombatLogKind.DEATH_CONFIRMED, targetLabel: 'Brisa' } as never)),
    ).toMatchObject({ actor: 'Brisa', text: ' morreu' });
    const marked = entry({
      kind: CombatLogKind.CONDITIONS_CHANGED,
      targetLabel: 'Goblin 1',
      conditions: ['condition:poisoned', 'condition:prone'],
    } as never);
    expect(logLine(marked)).toMatchObject({
      actor: 'Goblin 1',
      text: ' ficou Envenenado e Derrubado',
    });
    const ended = entry({
      kind: CombatLogKind.CONDITIONS_CHANGED,
      targetLabel: 'Toren',
      concentrationEnded: true,
    } as never);
    expect(logLine(ended)?.text).toBe(' deixou de se concentrar');
    const cleared = entry({
      kind: CombatLogKind.CONDITIONS_CHANGED,
      targetLabel: 'Toren',
      conditions: [],
    } as never);
    expect(logLine(cleared)?.text).toBe(' ficou sem condições');
  });

  it('writes "Toren abriu a porta." for a door a move opened (RN-26): the actor, then the sentence', () => {
    const line = logLine(
      entry({
        kind: CombatLogKind.DOOR_OPENED,
        actorLabel: 'Toren',
        door: { col: 4, row: 2 },
      } as never),
    );
    expect(line).toMatchObject({ actor: 'Toren', icon: 'door_open', text: ' abriu a porta' });
  });

  it('writes "Toren montou em Pônei" and "Toren desmontou de Pônei": the rider, then the sentence with the mount', () => {
    const mounted = logLine(
      entry({
        kind: CombatLogKind.MOUNTED,
        actorLabel: 'Toren',
        targetLabel: 'Pônei',
      } as never),
    );
    expect(mounted).toMatchObject({ actor: 'Toren', text: ' montou em Pônei' });
    const dismounted = logLine(
      entry({
        kind: CombatLogKind.DISMOUNTED,
        actorLabel: 'Toren',
        targetLabel: 'Pônei',
      } as never),
    );
    expect(dismounted).toMatchObject({ actor: 'Toren', text: ' desmontou de Pônei' });
  });

  it('writes "Toren se segurou" and "Toren caiu da montaria": the numbers only where the server sent them (RN-10)', () => {
    const held = logLine(
      entry({
        kind: CombatLogKind.MOUNT_SAVE,
        actorLabel: 'Toren',
        targetLabel: 'Pônei',
        mountSave: { held: true, d20: 15, total: 17, dc: 10 },
      } as never),
    );
    expect(held).toMatchObject({
      actor: 'Toren',
      text: ' se segurou na montaria (15 + 2 = 17, CD 10)',
    });
    const heldForOthers = logLine(
      entry({
        kind: CombatLogKind.MOUNT_SAVE,
        actorLabel: 'Toren',
        targetLabel: 'Pônei',
        mountSave: { held: true },
      } as never),
    );
    expect(heldForOthers).toMatchObject({ actor: 'Toren', text: ' se segurou na montaria' });
    const thrown = logLine(
      entry({
        kind: CombatLogKind.RIDER_THROWN,
        actorLabel: 'Toren',
        targetLabel: 'Pônei',
        mountSave: {
          d20: 7,
          total: 9,
          dc: 10,
          landedCol: 6,
          landedRow: 7,
          noRoomNextToMount: true,
        },
      } as never),
    );
    expect(thrown).toMatchObject({
      actor: 'Toren',
      text: ' caiu da montaria (7 + 2 = 9, CD 10) e parou em (6, 7), sem lugar ao lado de Pônei',
    });
    const thrownForOthers = logLine(
      entry({
        kind: CombatLogKind.RIDER_THROWN,
        actorLabel: 'Toren',
        mountSave: { landedCol: 6, landedRow: 7 },
      } as never),
    );
    expect(thrownForOthers).toMatchObject({ actor: 'Toren', text: ' caiu da montaria' });
    const autoFail = logLine(
      entry({
        kind: CombatLogKind.RIDER_THROWN,
        actorLabel: 'Toren',
        mountSave: { autoFail: true },
      } as never),
    );
    expect(autoFail).toMatchObject({ text: ' caiu da montaria (falha automática)' });
  });

  it('writes "Toren caiu da montaria" for a dismount fall, with no save text for the master either', () => {
    const fall = logLine(
      entry({
        kind: CombatLogKind.RIDER_THROWN,
        actorLabel: 'Toren',
        targetLabel: 'Pônei',
        mountSave: { landedCol: 6, landedRow: 7 },
      } as never),
    );
    expect(fall).toMatchObject({ actor: 'Toren', text: ' caiu da montaria' });
  });

  it('writes the Wild Shape lines: the form, and why it ended, with the number only where the server sent it (RN-20)', () => {
    const ws = (over: {
      started?: boolean;
      endReason?: WildShapeEndReason;
      carriedDamage?: number;
    }) =>
      entry({
        kind: CombatLogKind.WILD_SHAPE,
        actorLabel: 'Sálvia',
        wildShape: {
          beastKey: 'monster:wolf',
          beastNamePt: 'Lobo',
          started: false,
          endReason: WildShapeEndReason.LEFT,
          carriedDamage: 0,
          ...over,
        },
      } as never);
    expect(logLine(ws({ started: true }))).toMatchObject({
      actor: 'Sálvia',
      icon: 'pets',
      text: ' virou o Lobo',
    });
    expect(logLine(ws({}))?.text).toBe(' voltou à forma normal');
    // The owner's player and the master get the number; another player's line is the same sentence with none.
    expect(logLine(ws({ endReason: WildShapeEndReason.DAMAGE, carriedDamage: 6 }))?.text).toBe(
      ' voltou à forma normal: o Lobo caiu a 0 PV e 6 de dano passaram para ela',
    );
    expect(logLine(ws({ endReason: WildShapeEndReason.DAMAGE }))?.text).toBe(
      ' voltou à forma normal: o Lobo caiu a 0 PV',
    );
    expect(logLine(ws({ endReason: WildShapeEndReason.MASTER }))?.text).toBe(
      ' voltou à forma normal, porque o mestre levou o Lobo a 0 PV',
    );
    expect(logLine(ws({ endReason: WildShapeEndReason.ZERO_HP }))?.text).toBe(
      ' voltou à forma normal, ao cair a 0 PV',
    );
    expect(logLine(ws({ endReason: WildShapeEndReason.UNCONSCIOUS }))?.text).toBe(
      ' voltou à forma normal, ao ficar inconsciente',
    );
    expect(logLine(ws({ endReason: WildShapeEndReason.EXPIRED }))?.text).toBe(
      ' voltou à forma normal: a forma de Lobo acabou, passou o tempo',
    );
    expect(logLine(ws({ endReason: WildShapeEndReason.MASTER_ENDED }))?.text).toBe(
      ' voltou à forma normal: o mestre encerrou a forma de Lobo',
    );
  });

  it('names what an undo would take back', () => {
    expect(
      undoLabel(
        entry({
          kind: CombatLogKind.SPELL_CAST,
          actorLabel: 'Pensantus',
          keyNamePt: 'Sono',
        } as never),
      ),
    ).toBe('a magia Sono do Pensantus');
    expect(undoLabel(entry({ kind: CombatLogKind.DEATH_SAVE, actorLabel: 'Brisa' } as never))).toBe(
      'o teste contra a morte da Brisa',
    );
  });
});

describe('the legendary actions the master spent: a line for the master alone', () => {
  const spent = entry({
    kind: CombatLogKind.LEGENDARY_SPENT,
    actorLabel: 'Draco',
    legendarySpent: { optionName: 'Wing Attack', cost: 2 },
  } as never);

  it("names the option and the cost, and flags the line as the master's alone", () => {
    const line = logLine(spent);
    expect(line?.hidden).toBe(true);
    expect(line?.actor).toBe('Draco');
    expect(line?.text).toBe('gastou 2 ações lendárias: Wing Attack');
  });

  it('writes a cost of 1 in the singular, and says what an undo takes back', () => {
    const one = entry({
      kind: CombatLogKind.LEGENDARY_SPENT,
      actorId: 'd1',
      actorLabel: 'Draco',
      legendarySpent: { optionName: 'Detect', cost: 1 },
    } as never);
    expect(logLine(one)?.text).toBe('gastou 1 ação lendária: Detect');
    // With the combat's legendary names the line reads the option in Portuguese, and it stays the master's alone.
    const ctx = {
      master: true,
      players: new Set<string>(),
      legendaryNames: new Map([['d1', new Map([['Detect', 'Detectar']])]]),
    };
    expect(logLine(one, '', ctx)?.text).toBe('gastou 1 ação lendária: Detectar');
    expect(logLine({ ...one, hidden: true } as never, '', ctx)?.hidden).toBe(true);
    expect(undoLabel(one)).toBe('o gasto de ações lendárias do Draco');
  });
});

describe("the Recharge rolls of the creatures: a line for the master and the creature's controller", () => {
  const roll = (recharged: boolean, hidden = false) =>
    logLine(
      entry({
        kind: CombatLogKind.RECHARGE_ROLLED,
        actorLabel: 'Draco',
        hidden,
        recharge: { actionName: 'Fire Breath', face: 5, recharged },
      } as never),
    );

  it('says the face and whether the action recharged', () => {
    expect(roll(true)?.text).toBe('rolou 5 para Fire Breath: recarregou');
    expect(roll(false)?.text).toBe('rolou 5 para Fire Breath: não recarregou');
  });

  it("is hidden from the players only in the master's copy, as the server marks it", () => {
    expect(roll(true, true)?.hidden).toBe(true);
    expect(roll(true)?.hidden).toBe(false);
  });
});

describe("the swaps of gear in the combat: the master's and the owner's line, with what the swap cost", () => {
  const swap = (equipped: boolean, cost: string, byMaster = false) =>
    logLine(
      entry({
        kind: CombatLogKind.GEAR_SWAPPED,
        actorLabel: 'Reator',
        byMaster,
        gearSwapped: { namePt: 'Adaga', kind: 'weapon', equipped, cost },
      } as never),
    );

  it('says whether the piece was drawn or stowed and what it spent', () => {
    expect(swap(true, 'free')?.text).toBe(' equipou Adaga (grátis)');
    expect(swap(false, 'action')?.text).toBe(' guardou Adaga (ação)');
    expect(swap(false, 'extra_action')?.text).toBe(' guardou Adaga (ação extra)');
  });

  it('says nothing of a cost when the master made the swap, and ends with "(pelo mestre)"', () => {
    const line = swap(false, '', true);
    expect(line?.text).toBe(' guardou Adaga');
    const [grouped] = logGroups(
      [
        create(CombatLogRoundSchema, {
          round: 1,
          entries: [
            entry({
              kind: CombatLogKind.GEAR_SWAPPED,
              actorLabel: 'Reator',
              byMaster: true,
              gearSwapped: { namePt: 'Adaga', kind: 'weapon', equipped: false, cost: '' },
            } as never),
          ],
        }),
      ],
      1,
    )[0].lines;
    expect(grouped.text).toBe(' guardou Adaga (pelo mestre)');
  });
});

describe('a character that came into the running fight', () => {
  it('reads "<Nome> entrou no combate"', () => {
    const line = logLine(
      entry({ kind: CombatLogKind.COMBATANT_JOINED, actorLabel: 'Brisa', targetLabel: '' }),
    );
    expect(line?.actor).toBe('Brisa');
    expect(line?.text).toBe(' entrou no combate');
  });
});

describe('the monsters the master put in (MR-042, RN-29): a line for the master alone, with the hit points and the dice', () => {
  it("writes the rolled hit points with their dice, and flags the line as the master's alone", () => {
    const line = logLine(
      entry({
        kind: CombatLogKind.MONSTERS_ADDED,
        monsters: [
          {
            combatantId: 'm1',
            label: 'Bandido 1',
            hitPoints: 9,
            rolled: true,
            dice: '2d8+2',
            faces: [3, 4],
            modifier: 2,
          },
          {
            combatantId: 'm2',
            label: 'Bandido 2',
            hitPoints: 13,
            rolled: true,
            dice: '2d8+2',
            faces: [6, 5],
            modifier: 2,
          },
        ],
      } as never),
    );
    expect(line?.hidden).toBe(true);
    expect(line?.actor).toBe('');
    expect(line?.text).toBe(
      'Você pôs 2 monstros no combate. Bandido 1: 9 PV (2d8 + 2: 3, 4); Bandido 2: 13 PV (2d8 + 2: 6, 5)',
    );
  });

  it('writes the average as the average', () => {
    const line = logLine(
      entry({
        kind: CombatLogKind.MONSTERS_ADDED,
        monsters: [
          {
            combatantId: 'm1',
            label: 'Ogro',
            hitPoints: 59,
            rolled: false,
            dice: '',
            faces: [],
            modifier: 0,
          },
        ],
      } as never),
    );
    expect(line?.text).toBe('Você pôs um monstro no combate. Ogro: 59 PV (média)');
  });

  it('puts the round-0 group before the combat begins, titled in words', () => {
    const rounds = [
      create(CombatLogRoundSchema, {
        round: 1,
        entries: [create(CombatLogEntrySchema, { id: 'a', kind: CombatLogKind.COMBAT_BEGUN })],
      }),
      create(CombatLogRoundSchema, {
        round: 0,
        entries: [
          create(CombatLogEntrySchema, {
            id: 'b',
            kind: CombatLogKind.MONSTERS_ADDED,
            monsters: [
              {
                combatantId: 'm1',
                label: 'Bandido',
                hitPoints: 11,
                rolled: false,
                dice: '',
                faces: [],
                modifier: 0,
              },
            ],
          }),
        ],
      }),
    ];
    const groups = logGroups(rounds, 1, 'Emboscada');
    expect(groups.map((g) => [g.title, g.status])).toEqual([
      ['Rodada 1', 'em andamento'],
      ['Antes do combate', 'encerrada'],
    ]);
    expect(groups[1].lines[0].text).toContain('Você pôs um monstro no combate');
    // Still being set up: the round-0 group is the one under way.
    expect(logGroups([rounds[1]], 0)[0].status).toBe('em preparação');
  });
});

describe('the log of a combat without a map (RN-25) and of hidden death saves (RN-24)', () => {
  const theatre = { master: true, players: new Set<string>(), theatre: true };

  it('says movement spent by number, in meters, instead of a walk', () => {
    expect(
      logLine(
        entry({ kind: CombatLogKind.MOVED, actorLabel: 'Toren', distanceDft: 200, distanceFt: 20 }),
        '',
        theatre,
      ),
    ).toMatchObject({
      icon: 'directions_run',
      text: ' gastou 6,0\u00a0m de movimento',
    });
    // On a map the same entry is still a walk.
    expect(
      logLine(
        entry({ kind: CombatLogKind.MOVED, actorLabel: 'Toren', distanceDft: 200, distanceFt: 20 }),
      )?.text,
    ).toBe(' anda 6,0\u00a0m');
  });

  it('says the combat began without a map', () => {
    expect(
      logLine(entry({ kind: CombatLogKind.COMBAT_BEGUN }), 'Emboscada na estrada', theatre)?.text,
    ).toBe('Combate iniciado: Emboscada na estrada, sem mapa (teatro da mente)');
  });

  it("writes the master's offer with the mover as the actor and the reactor as the target, and names it for the undo", () => {
    const offered = entry({
      kind: CombatLogKind.OPPORTUNITY_OFFERED,
      actorLabel: 'Goblin 1',
      targetLabel: 'Toren',
      undoable: true,
    });
    expect(logLine(offered, '', theatre)).toMatchObject({
      actor: 'Goblin 1',
      icon: 'swords',
      text: ' saiu do alcance de Toren',
      undoable: true,
    });
    expect(undoLabel(offered)).toBe('a oferta de ataque de oportunidade a Toren');
  });

  it('reads a death-save line that carries only "stable" (no roll, no outcome) as "estabilizou"', () => {
    const stable = entry({
      kind: CombatLogKind.DEATH_SAVE,
      actorLabel: 'Brisa',
      deathSave: { stable: true, successes: 0, failures: 0 },
    } as never);
    expect(logLine(stable)?.text).toBe(' estabilizou');
  });

  it('keeps the whole sentence when the table shows the saves (a stable save with its outcome and counts)', () => {
    const stable = entry({
      kind: CombatLogKind.DEATH_SAVE,
      actorLabel: 'Brisa',
      deathSave: { outcome: DeathSaveOutcome.SUCCESS, stable: true, successes: 3, failures: 1 },
    } as never);
    expect(logLine(stable)?.text).toBe(
      ' faz um teste contra a morte: sucesso (3 sucessos, 1 falha). Estável: não rola mais',
    );
  });
});

describe('the log of a revival (Reviver and Revivificar)', () => {
  const master = { master: true, players: new Set(['Ilaria', 'Toren']) };
  const table = { master: false, players: new Set(['Ilaria', 'Toren']) };
  const revivify = (spell: object = {}) =>
    entry({
      kind: CombatLogKind.SPELL_CAST,
      actorLabel: 'Ilaria',
      key: 'spell:revivify',
      keyNamePt: 'Revivificar',
      spell: {
        effectKind: SpellEffectKind.REVIVE,
        targets: [{ targetLabel: 'Toren' }],
        ...spell,
      },
    } as never);

  it('writes "O mestre reviveu Toren" for the master\'s Reviver, with no actor', () => {
    const line = logLine(
      entry({ kind: CombatLogKind.CHARACTER_REVIVED, targetId: 'toren', targetLabel: 'Toren' }),
    );
    expect(line).toMatchObject({ actor: '', text: 'O mestre reviveu Toren', icon: 'favorite' });
  });

  it('writes a Revivify cast for the table: who cast it on whom, and that it came back with 1 HP', () => {
    const line = logLine(revivify({ revivedDeathRound: 3, materialSpent: false }), '', table);
    expect(line?.actor).toBe('Ilaria');
    expect(line?.text).toBe(' conjurou Revivificar em Toren: voltou com 1 PV');
    expect(line?.note).toBeUndefined();
  });

  it('adds the round of the death for the master only, and the diamonds on a line of their own', () => {
    const cast = revivify({ revivedDeathRound: 3, materialSpent: true });
    const forMaster = logLine(cast, '', master);
    expect(forMaster?.text).toBe(
      ' conjurou Revivificar em Toren: voltou com 1 PV (morreu na rodada 3)',
    );
    expect(forMaster?.note).toBe('Ilaria gastou diamantes de 300 PO');
    // The server leaves the round out of the entry for the others, and the sentence never invents it.
    expect(logLine(revivify({ materialSpent: true }), '', table)?.text).toBe(
      ' conjurou Revivificar em Toren: voltou com 1 PV',
    );
  });

  it('puts an article before a creature that came back', () => {
    const cast = entry({
      kind: CombatLogKind.SPELL_CAST,
      actorLabel: 'Ilaria',
      keyNamePt: 'Revivificar',
      spell: { effectKind: SpellEffectKind.REVIVE, targets: [{ targetLabel: 'Goblin 2' }] },
    } as never);
    expect(logLine(cast, '', table)?.text).toBe(
      ' conjurou Revivificar no Goblin 2: voltou com 1 PV',
    );
  });
});

describe('the log of states, roll modes and damage parts', () => {
  const line = (e: CombatLogEntry, master = false) =>
    logLine(e, '', { master, players: new Set() });

  it('writes the start and the end of a rage with the reason', () => {
    const started = line(
      entry({
        kind: CombatLogKind.STATE_CHANGED,
        actorLabel: 'Toren',
        state: { kind: CombatantStateKind.RAGE, started: true, reason: '' },
      }),
    );
    expect(started?.text).toBe('Fúria de Toren começou');
    const ended = line(
      entry({
        kind: CombatLogKind.STATE_CHANGED,
        actorLabel: 'Toren',
        state: { kind: CombatantStateKind.RAGE, started: false, reason: 'no_attack' },
      }),
    );
    expect(ended?.text).toBe('Fúria de Toren acabou (não atacou nem sofreu dano)');
  });

  it('writes what the master answered to a request for a mode', () => {
    const approved = line(
      entry({
        kind: CombatLogKind.ROLL_MODE_ANSWERED,
        actorLabel: 'Brisa',
        modeChange: {
          mode: RollMode.ADVANTAGE,
          requested: true,
          approved: true,
          reason: 'sobe na mesa',
        },
      }),
    );
    expect(`${approved?.actor}${approved?.text}`).toBe('Brisa pediu Vantagem; o mestre aprovou');
    expect(approved?.notes).toEqual(['Motivo: “sobe na mesa”']);
    const refused = line(
      entry({
        kind: CombatLogKind.ROLL_MODE_ANSWERED,
        actorLabel: 'Brisa',
        modeChange: { mode: RollMode.ADVANTAGE, requested: true, approved: false },
      }),
    );
    expect(refused?.text).toBe(' pediu Vantagem; o mestre recusou');
    expect(refused?.notes).toBeUndefined();
  });

  it('writes the part the master took out, with the reason only when it comes', () => {
    const withReason = line(
      entry({
        kind: CombatLogKind.DAMAGE_PART_REMOVED,
        keyNamePt: 'Ataque Furtivo',
        reason: 'o alvo estava sozinho',
      }),
    );
    expect(withReason?.text).toBe('O mestre tirou o Ataque Furtivo: “o alvo estava sozinho”');
    const hidden = line(
      entry({ kind: CombatLogKind.DAMAGE_PART_REMOVED, keyNamePt: 'Ataque Furtivo' }),
    );
    expect(hidden?.text).toBe('O mestre tirou o Ataque Furtivo');
  });

  it('reads a removal the way the other players get it: the part by its name, "outra fonte" for a hidden one', () => {
    expect(
      line(entry({ kind: CombatLogKind.DAMAGE_PART_REMOVED, keyNamePt: 'Ataque Furtivo' }))?.text,
    ).toBe('O mestre tirou o Ataque Furtivo');
    expect(
      line(entry({ kind: CombatLogKind.DAMAGE_PART_REMOVED, keyNamePt: 'Outra fonte' }))?.text,
    ).toBe('O mestre tirou outra fonte');
  });

  it('shows the d20 pair of an attack with the counted one, and the mode against the suggestion', () => {
    const l = line(
      entry({
        kind: CombatLogKind.ATTACK,
        actorLabel: 'Toren',
        targetLabel: 'Goblin',
        outcome: AttackOutcome.HIT,
        attackRoll: { diceCount: 2, diceSides: 20, faces: [4, 17], total: 22, countedIndex: 1 },
        modeChange: {
          suggestedMode: RollMode.NORMAL,
          mode: RollMode.ADVANTAGE,
          reason: 'o alvo está distraído',
        },
      }),
    );
    expect(l?.roll?.faces).toEqual([
      { value: 4, counts: false },
      { value: 17, counts: true },
    ]);
    expect(l?.notes).toEqual(['Vantagem (sugerido: Normal) — o alvo está distraído']);
  });

  it('draws a single d20 as no pair', () => {
    const l = line(
      entry({
        kind: CombatLogKind.ATTACK,
        actorLabel: 'Toren',
        targetLabel: 'Goblin',
        outcome: AttackOutcome.HIT,
        attackRoll: { diceCount: 1, diceSides: 20, faces: [9], total: 12 },
      }),
    );
    expect(l?.roll).toBeUndefined();
    expect(l?.notes).toEqual([]);
  });

  it('lists the parts of a damage and the resistance steps', () => {
    const l = logLine(
      create(CombatLogEntrySchema, {
        id: 'a',
        kind: CombatLogKind.ATTACK,
        actorLabel: 'Toren',
        targetLabel: 'Goblin',
        outcome: AttackOutcome.HIT,
        damage: {
          status: PendingDamageStatus.APPLIED,
          amount: 6,
          parts: [
            {
              partKey: 'weapon',
              labelPt: 'Espada curta',
              diceCount: 1,
              diceSides: 6,
              faces: [4],
              flat: 2,
              sum: 4,
              counted: true,
            },
            {
              partKey: 'sneak-attack',
              labelPt: 'Ataque Furtivo',
              diceCount: 1,
              diceSides: 6,
              faces: [3],
              sum: 3,
              counted: false,
            },
          ],
          steps: [
            {
              kind: DamageStepKind.RESISTANCE,
              labelPt: 'Resistência a cortante (fúria)',
              before: 12,
              after: 6,
            },
          ],
        },
      }),
    );
    expect(l?.notes).toEqual([
      'Espada curta 1d6 (4) + 2 = 6',
      'Ataque Furtivo 1d6 (3) = 3 — não conta',
      'Resistência a cortante (fúria): 12 → 6',
    ]);
  });
});

describe('the log line of a critical with the extra dice of Crítico Brutal (PM-03b)', () => {
  const crit = (roll: object | undefined, extra = 1) =>
    create(CombatLogEntrySchema, {
      id: 'ragna',
      kind: CombatLogKind.ATTACK,
      outcome: AttackOutcome.CRITICAL_HIT,
      actorLabel: 'Ragna',
      targetLabel: 'Hobgoblin',
      key: 'equipment:greataxe',
      keyNamePt: 'Machado grande',
      damage: {
        status: PendingDamageStatus.APPLIED,
        amount: 25,
        damageTypePt: 'cortante',
        extraDiceCount: extra,
        extraDiceNamePt: extra > 0 ? 'Crítico Brutal' : '',
        roll,
      },
    } as never);
  const faces = {
    diceCount: 3,
    diceSides: 12,
    faces: [7, 11, 4],
    modifier: 3,
    total: 25,
    physical: false,
  };

  it("splits the groups of dice, with the feature's name, for whoever gets the dice", () => {
    expect(logLine(crit(faces))?.text).toBe(
      ' ataca o Hobgoblin com o Machado grande: crítico, dano 2d12 (7, 11) + 1d12 Crítico Brutal (4) + 3 = 25 de cortante',
    );
  });

  it('names the feature and the groups when the dice were physical: only the sum is known', () => {
    const typed = {
      diceCount: 3,
      diceSides: 12,
      faces: [],
      modifier: 3,
      total: 25,
      physical: true,
    };
    expect(logLine(crit(typed))?.text).toBe(
      ' ataca o Hobgoblin com o Machado grande: crítico, dano 3d12 (2d12 + 1d12 Crítico Brutal) = 22 + 3 = 25 de cortante, dados físicos',
    );
  });

  it('says only the amount to whoever does not get the dice, and for a hit without the feature', () => {
    expect(logLine(crit(undefined))?.text).toBe(
      ' ataca o Hobgoblin com o Machado grande: crítico, 25 de dano',
    );
    expect(logLine(crit(faces, 0))?.text).toBe(
      ' ataca o Hobgoblin com o Machado grande: crítico, 25 de dano',
    );
  });
});

describe('the combat log and an on_event hook or temporary hit points', () => {
  it('adds the hook of a failed death save, naming who stood up', () => {
    const save = entry({
      kind: CombatLogKind.DEATH_SAVE,
      actorLabel: 'Toren',
      deathSave: {
        roll: { diceCount: 1, diceSides: 20, faces: [4], modifier: 0, total: 4, physical: false },
        outcome: DeathSaveOutcome.FAILURE,
        failures: 1,
        hook: { sourceNamePt: 'Reserva de Teste', healed: 6 },
      } as never,
    });
    expect(logLine(save)?.text).toContain('. Reserva de Teste levantou Toren com 6 PV');
  });

  it('adds the temporary hit points a table action gave, and the hook of the damage that did not drop the target', () => {
    const heal = entry({
      kind: CombatLogKind.ATTACK,
      outcome: AttackOutcome.HIT,
      actorLabel: 'Goblin',
      targetLabel: 'Toren',
      damage: {
        status: PendingDamageStatus.APPLIED,
        amount: 5,
        tempHpGained: 2,
        hook: { sourceNamePt: 'Reserva de Teste', healed: 6 },
      } as never,
    });
    const text = logLine(heal)?.text ?? '';
    expect(text).toContain('5 de dano');
    expect(text).toContain('ganha 2 PV temporários');
    expect(text).toContain('Reserva de Teste entrou em ação: recupera 6 PV');
  });
});

describe('the heal a spell gives its caster', () => {
  it('reads the amount and the spell for who may read the numbers, and the plain line for the others', () => {
    const heal = {
      kind: CombatLogKind.ACTION,
      actorLabel: 'Brisa',
      key: 'spell:vampiric-touch',
      keyNamePt: 'Toque Vampírico',
    };
    expect(
      logLine(
        entry({
          ...heal,
          damage: { status: PendingDamageStatus.APPLIED, amount: 4, healing: true },
        }),
      )?.text,
    ).toBe(' recupera 4 PV (Toque Vampírico)');
    expect(logLine(entry(heal))?.text).toBe(' usa Toque Vampírico');
  });
});

describe('a creature a charm passed over', () => {
  const charm = (noEffectReason: string) =>
    entry({
      kind: CombatLogKind.SPELL_CAST,
      actorLabel: 'Ilaria',
      key: 'spell:charm-person',
      keyNamePt: 'Enfeitiçar Pessoa',
      spell: { targets: [{ targetLabel: 'Goblin 1', noEffectReason }] },
    } as never);

  it('says why to whoever got the reason', () => {
    expect(
      logLine(charm('O alvo não é um humanoide.'), '', { master: true, players: new Set<string>() })
        ?.text,
    ).toBe(' conjura Enfeitiçar Pessoa: no Goblin 1: sem efeito (O alvo não é um humanoide)');
  });

  it('only names the target to whoever got none', () => {
    expect(logLine(charm(''))?.text).toBe(' conjura Enfeitiçar Pessoa no Goblin 1');
  });
});

describe('a character that left the running fight (#1662)', () => {
  const line = (leftWith: string[]) =>
    logLine(
      entry({
        kind: CombatLogKind.COMBATANT_LEFT,
        actorLabel: 'Folha',
        targetLabel: '',
        leftWith,
      }),
    );

  it.each([
    [[], ' saiu do combate'],
    [['Lobo Sombrio'], ' saiu do combate, com o Lobo Sombrio'],
    [
      ['Lobo Sombrio 1', 'Lobo Sombrio 2', 'Lobo Sombrio 3'],
      ' saiu do combate, com os 3 Lobos Sombrios',
    ],
    [
      ['Lobo Sombrio 1', 'Lobo Sombrio 2', 'Corvo'],
      ' saiu do combate, com os 2 Lobos Sombrios e o Corvo',
    ],
  ])('with %j reads "%s"', (leftWith, text) => {
    expect(line(leftWith)).toMatchObject({ actor: 'Folha', text, icon: 'person_remove' });
  });
});
