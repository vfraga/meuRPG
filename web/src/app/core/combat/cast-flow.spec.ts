import { create } from '@bufbuild/protobuf';
import { LastingEffectOutcome } from '../../../gen/meurpg/play/v1/lasting_effects_pb';

import {
  AttackOutcome,
  CombatantState,
  type PendingDamage,
  PendingDamageStatus,
  SaveOutcome,
  SpellCastSchema,
  SpellEffectGain,
  SpellEffectKind,
  SpellEffectOutcome,
  SpellEffectReason,
  SpellTargetsSchema,
} from '../../../gen/meurpg/play/v1/combat_pb';
import { SlotChoiceSchema, SpellHitPointEffectKind } from '../../../gen/meurpg/rules/v1/rules_pb';
import {
  canPick,
  castRows,
  castTargetRows,
  dartLines,
  dartsStatus,
  damageDice,
  dartTargets,
  dealOne,
  defaultSlot,
  effectSentence,
  freeText,
  lastSlotWarning,
  rollGroups,
  slotRows,
  spellKind,
  castLevelOf,
  targetRule,
  toggled,
} from './cast-flow';

const choice = (level: number, free: number, pact = false) =>
  create(SlotChoiceSchema, { level, free, pact });
const usage = [
  { level: 1, total: 4, used: 3 },
  { level: 2, total: 2, used: 2 },
];

describe('the slot step (E6-09)', () => {
  it("lists every circle from the spell's own up, the full one disabled", () => {
    const rows = slotRows(1, [choice(1, 1)], usage);
    expect(rows.map((r) => [r.title, r.count, r.enabled])).toEqual([
      ['1º\u00a0nível', '1 livre de 4', true],
      ['2º\u00a0nível', '0 livres de 2', false],
    ]);
    expect(defaultSlot(rows)?.level).toBe(1);
  });

  it('a spell of 2nd level does not list the 1st circle', () => {
    expect(slotRows(2, [], usage).map((r) => r.level)).toEqual([2]);
  });

  it('a cantrip uses no slot: no rows, even with slots and a pact', () => {
    const pact = { slotLevel: 1, total: 2, used: 0 };
    expect(slotRows(0, [choice(1, 1), choice(1, 2, true)], usage, pact)).toEqual([]);
    expect(defaultSlot(slotRows(0, [], usage))).toBeNull();
  });

  it('says "livre" and "livres", with or without the total', () => {
    expect(freeText(1, 4)).toBe('1 livre de 4');
    expect(freeText(2, null)).toBe('2 livres');
  });

  it('warns about the last slot, and about Escudo only when it is the last one it has', () => {
    const [first] = slotRows(1, [choice(1, 1)], usage);
    expect(lastSlotWarning(first, 1)).toBe(
      'É o seu último espaço de 1º\u00a0nível: depois dele, o Escudo Arcano fica sem espaço.',
    );
    expect(lastSlotWarning(first, 3)).toBe('É o seu último espaço de 1º\u00a0nível.');
    expect(
      lastSlotWarning(slotRows(1, [choice(1, 2)], [{ level: 1, total: 4, used: 2 }])[0], 2),
    ).toBe('');
  });
});

describe('the slot step: the first free slot, the last-slot warning and the pact slots', () => {
  it('starts on the first circle with a free slot, not on the first row', () => {
    const rows = slotRows(1, [choice(2, 1)], usage);
    expect(rows.map((r) => r.enabled)).toEqual([false, true]);
    expect(defaultSlot(rows)?.level).toBe(2);
    expect(defaultSlot(slotRows(1, [], usage))).toBeNull();
  });

  it('does not warn about a last slot when none is free', () => {
    const [full] = slotRows(1, [choice(1, 0)], [{ level: 1, total: 4, used: 4 }]);
    expect(lastSlotWarning(full, 1)).toBe('');
  });

  it('lists the pact slots only when they reach the level of the spell', () => {
    const pact = { slotLevel: 1, total: 2, used: 0 };
    expect(slotRows(2, [], [], pact)).toEqual([]);
    expect(slotRows(1, [], [], pact)).toHaveLength(1);
  });
});

describe('the target step', () => {
  const st = (over: object) => create(SpellTargetsSchema, { spellKey: 'spell:x', ...over });

  it('hands the rays of Raio Ardente out like darts, several to one target, and says rays', () => {
    const rays = st({
      spellKey: 'spell:scorching-ray',
      maxTargets: 3,
      darts: [
        { slotLevel: 2, darts: 3 },
        { slotLevel: 3, darts: 4 },
      ],
    });
    expect(targetRule(rays, 'me', 2, 3)).toEqual({ kind: 'darts', max: 4, min: 1, rays: true });
    expect(dealOne(new Map([['g', 2]]), 'g', 1, 3).get('g')).toBe(3);
    expect(dartTargets(new Map([['g', 3]]))).toEqual([{ combatantId: 'g', darts: 3 }]);
    expect(dartsStatus(3, new Map([['g', 2]]), true)).toBe('Distribua todos os raios: 2 de 3.');
    expect(dartsStatus(3, new Map([['g', 3]]), true)).toBe('3 de 3 raios distribuídos.');
  });

  it('adds the number of targets per slot level the server sends, not always one', () => {
    const table = st({ maxTargets: 3, extraTargetPerLevel: true, targetsPerLevel: 2 });
    expect(targetRule(table, 'me', 2, 2).max).toBe(3);
    expect(targetRule(table, 'me', 2, 3).max).toBe(5);
    expect(targetRule(table, 'me', 2, 5).max).toBe(9);
    expect(targetRule(st({ maxTargets: 3, targetsPerLevel: 0 }), 'me', 2, 4).max).toBe(3);
  });

  it('asks at least one creature of Passos sem Pegadas alone, even when only the caster is listed', () => {
    const two = [{ combatantId: 'me' }, { combatantId: 'g' }];
    const trace = (targets: object[], spellKey = 'spell:pass-without-trace') =>
      targetRule(st({ spellKey, maxTargets: 0, targets }), 'me', 2, 2);
    expect(trace(two)).toEqual({ kind: 'multi', max: 10, min: 1 });
    expect(trace(two.slice(0, 1))).toEqual({ kind: 'multi', max: 10, min: 1 });
    expect(trace(two, 'spell:spirit-guardians')).toEqual({ kind: 'multi', max: 10, min: 0 });
  });

  it('knows who takes one target, several, an area, only the caster and the darts', () => {
    const self = [{ combatantId: 'me' }];
    expect(targetRule(st({ maxTargets: 1 }), 'me', 1, 1)).toEqual({
      kind: 'single',
      max: 1,
      min: 1,
    });
    expect(targetRule(st({ maxTargets: 1, extraTargetPerLevel: true }), 'me', 1, 3)).toEqual({
      kind: 'multi',
      max: 3,
      min: 1,
    });
    expect(targetRule(st({ maxTargets: 0, targets: [{ combatantId: 'g' }] }), 'me', 1, 1)).toEqual({
      kind: 'multi',
      max: 10,
      min: 0,
    });
    expect(targetRule(st({ maxTargets: 0, targets: self }), 'me', 2, 2).kind).toBe('none');
    expect(
      targetRule(
        st({
          maxTargets: 3,
          darts: [
            { slotLevel: 1, darts: 3 },
            { slotLevel: 2, darts: 4 },
          ],
        }),
        'me',
        1,
        2,
      ),
    ).toEqual({ kind: 'darts', max: 4, min: 1 });
    expect(targetRule(undefined, 'me', 1, 1).kind).toBe('none');
  });

  it('stops the darts at the most targets a cast takes', () => {
    const many = st({ maxTargets: 3, darts: [{ slotLevel: 9, darts: 13 }] });
    expect(targetRule(many, 'me', 1, 9)).toEqual({ kind: 'darts', max: 10, min: 1 });
  });

  it('allows a new choice only below the most, and always the ones already chosen', () => {
    const rule = { kind: 'multi', max: 2, min: 1 } as const;
    expect(canPick(rule, ['a', 'b'], 'a')).toBe(true);
    expect(canPick(rule, ['a', 'b'], 'c')).toBe(false);
    expect(canPick(rule, ['a'], 'c')).toBe(true);
  });

  it('a single choice replaces, several are limited', () => {
    expect(toggled({ kind: 'single', max: 1, min: 1 }, ['a'], 'b')).toEqual(['b']);
    expect(toggled({ kind: 'multi', max: 2, min: 1 }, ['a', 'b'], 'c')).toEqual(['a', 'b']);
    expect(toggled({ kind: 'multi', max: 2, min: 1 }, ['a', 'b'], 'a')).toEqual(['b']);
  });

  it('writes the distance and why a target cannot be chosen', () => {
    const rows = castTargetRows(
      [
        { combatantId: 'me', label: 'Pensantus', state: CombatantState.UNSPECIFIED, tooFar: false },
        {
          combatantId: 'g',
          label: 'Goblin 1',
          state: CombatantState.HURT,
          distanceFt: 25,
          tooFar: true,
        },
      ] as never,
      'me',
      120,
    );
    expect(rows[0].label).toBe('Pensantus');
    expect(rows[0].sub).toBe('você');
    expect(rows[1].sub).toBe('Ferido\u00a0· a\u00a07,5\u00a0m');
    expect(rows[1].blocked).toBe('Longe demais: alcance de\u00a036\u00a0m');
  });

  it('reads tooFarDistant, not tooFar, once Distant Spell is chosen: Hold Person at 120 ft (#1103)', () => {
    const targets = [
      { combatantId: 'a', label: 'A', distanceFt: 120, tooFar: true, tooFarDistant: false },
      { combatantId: 'b', label: 'B', distanceFt: 130, tooFar: true, tooFarDistant: true },
    ] as never;
    const plain = castTargetRows(targets, 'me', 60);
    expect(plain.map((r) => r.blocked !== '')).toEqual([true, true]);
    const distant = castTargetRows(targets, 'me', 120, true);
    expect(distant[0].blocked).toBe('');
    expect(distant[1].blocked).toBe('Longe demais, mesmo com Magia Distante');
  });
});

describe("Magic Missile's darts", () => {
  it('deals the darts, one at a time, never past the total or below 0', () => {
    let d = dealOne(new Map(), 'a', 1, 3);
    d = dealOne(d, 'a', 1, 3);
    d = dealOne(d, 'b', 1, 3);
    expect(dartTargets(d)).toEqual([
      { combatantId: 'a', darts: 2 },
      { combatantId: 'b', darts: 1 },
    ]);
    expect([...dealOne(d, 'c', 1, 3)]).toEqual([...d]); // all three placed
    expect(dealOne(d, 'b', -1, 3).get('b')).toBe(0);
    expect(dartTargets(dealOne(d, 'b', -1, 3))).toEqual([{ combatantId: 'a', darts: 2 }]);
    expect(dealOne(new Map(), 'a', -1, 3).size).toBe(0);
  });

  it('counts them out loud', () => {
    expect(dartsStatus(3, new Map([['a', 2]]))).toBe('Distribua todos os dardos: 2 de 3.');
    expect(dartsStatus(3, new Map([['a', 3]]))).toBe('3 de 3 dardos distribuídos.');
  });

  it('writes each dart: the face plus the bonus of one dart', () => {
    expect(
      dartLines(
        {
          diceCount: 2,
          diceSides: 4,
          faces: [3, 2],
          modifier: 2,
          total: 7,
          physical: false,
        } as never,
        2,
      ),
    ).toEqual(['Dardo 1: 1d4 (3) + 1 = 4', 'Dardo 2: 1d4 (2) + 1 = 3']);
    expect(
      dartLines(
        { diceCount: 2, diceSides: 4, faces: [], modifier: 2, total: 7, physical: true } as never,
        2,
      )[0],
    ).toMatch(/dado físico/);
  });
});

describe('the dice of a spell', () => {
  it('takes the dice of the slot level cast with, then those of the spell level', () => {
    const details = {
      spell: { level: 1 },
      damage: [{ bySlotLevel: { 1: '1d6', 3: '3d6' }, byCharacterLevel: {} }],
    } as never;
    expect(damageDice(details, 3)).toBe('3d6');
    expect(damageDice(details, 2)).toBe('1d6');
    expect(damageDice(null, 1)).toBe('');
  });
});

describe('the result of a cast', () => {
  it('reads what the spell is by what it asks for', () => {
    expect(spellKind('spell:magic-missile', null)).toBe('darts');
    expect(spellKind('spell:x', null)).toBe('plain');
    // The spells that read hit points say so in their own details: Sono rolls a pool, Palavra de Poder only names who it touches.
    const fx = (kind: SpellHitPointEffectKind) => ({ hitPointEffect: { kind } }) as never;
    expect(spellKind('spell:sleep', fx(SpellHitPointEffectKind.POOL))).toBe('pool');
    expect(spellKind('spell:power-word-stun', fx(SpellHitPointEffectKind.THRESHOLD))).toBe('hp');
    expect(spellKind('spell:spare-the-dying', fx(SpellHitPointEffectKind.ZERO_HP))).toBe('hp');
    expect(spellKind('spell:heal', fx(SpellHitPointEffectKind.FLAT_HEAL))).toBe('hp');
    expect(spellKind('spell:x', { attackType: 3 } as never)).toBe('attack');
    expect(
      spellKind('spell:x', { attackType: 1, save: { ability: 2 }, healBySlotLevel: {} } as never),
    ).toBe('save');
    expect(
      spellKind('spell:x', { attackType: 1, healBySlotLevel: { 1: '1d8 + MOD' } } as never),
    ).toBe('heal');
  });

  it('writes the save, the damage and who is still to roll', () => {
    const cast = create(SpellCastSchema, {
      targets: [
        { combatantId: 'g1', save: { outcome: SaveOutcome.FAILED, dc: 14 }, pendingDamageId: 'p1' },
        { combatantId: 'g2', save: { outcome: SaveOutcome.SAVED, dc: 14 }, pendingDamageId: 'p2' },
        { combatantId: 'g3', outcome: AttackOutcome.MISS },
      ],
    });
    const rolled = (id: string, amount: number, half: boolean) =>
      ({
        id,
        status: PendingDamageStatus.APPLIED,
        amount,
        half,
        damageTypePt: 'fogo',
        roll: { diceCount: 3, diceSides: 6, faces: [4, 4, 2], modifier: 0, total: 10 },
      }) as unknown as PendingDamage;
    const labels = new Map([
      ['g1', { label: 'Goblin 1', state: CombatantState.DEFEATED }],
      ['g2', { label: 'Goblin 2', state: CombatantState.BADLY_HURT }],
      ['g3', { label: 'Goblin 3', state: CombatantState.UNHURT }],
    ]);
    const rows = castRows(
      cast,
      new Map([
        ['p1', rolled('p1', 10, false)],
        ['p2', rolled('p2', 5, true)],
      ]),
      labels,
    );
    expect(rows[0]).toMatchObject({ word: 'Falhou', summary: '10 de fogo', state: 'Derrotado' });
    expect(rows[1]).toMatchObject({
      word: 'Resistiu: metade',
      summary: '5 de fogo',
      state: 'Muito ferido',
    });
    expect(rows[2]).toMatchObject({ word: 'Errou', tone: 'bad', summary: '' });
    expect(rows[2].natural).toBeUndefined();
    const owed = castRows(
      cast,
      new Map([['p1', { id: 'p1', status: PendingDamageStatus.AWAITING_ROLL } as PendingDamage]]),
      labels,
    );
    expect(owed[0].owed).toBe(true);
  });

  it('says "Sortudo: 1 → 14" under a save the app rolled again for a halfling, and only there', () => {
    const d20 = (face: number, rerolled: boolean) => ({
      diceCount: 1,
      diceSides: 20,
      faces: [face],
      modifier: 2,
      total: face + 2,
      rerolled: rerolled ? [{ index: 0, from: 1, to: face, sourceKey: 'trait:lucky' }] : [],
    });
    const cast = create(SpellCastSchema, {
      targets: [
        { combatantId: 't', save: { outcome: SaveOutcome.SAVED, dc: 13, roll: d20(14, true) } },
        { combatantId: 'p', save: { outcome: SaveOutcome.FAILED, dc: 13, roll: d20(1, false) } },
      ],
    });
    const labels = new Map([
      ['t', { label: 'Toren', state: CombatantState.UNHURT }],
      ['p', { label: 'Pensantus', state: CombatantState.UNHURT }],
    ]);
    const rows = castRows(cast, new Map(), labels);
    expect(rows[0].lines).toContain('Sortudo: 1 → 14');
    expect(rows[1].lines.join(' ')).not.toContain('Sortudo');
  });

  it("rolls one group for an area spell and one for each of Magic Missile's targets", () => {
    const p = (id: string, castId: string) =>
      ({ id, castId, status: PendingDamageStatus.AWAITING_ROLL }) as PendingDamage;
    expect(
      rollGroups([p('a', 'c1'), p('b', 'c1'), p('c', ''), p('d', '')]).map((g) =>
        g.map((x) => x.id),
      ),
    ).toEqual([['a', 'b'], ['c'], ['d']]);
    expect(
      rollGroups([{ id: 'x', castId: '', status: PendingDamageStatus.APPLIED } as PendingDamage]),
    ).toEqual([]);
  });
});

describe('what a spell that reads hit points did (E8-03)', () => {
  const labels = new Map([
    ['g1', { label: 'Goblin 1', state: CombatantState.UNHURT }],
    ['cap', { label: 'Capitão Goblin', state: CombatantState.UNHURT }],
    ['b', { label: 'Brisa', state: CombatantState.DOWN }],
  ]);
  const npcs = new Set(['g1', 'cap']);
  const isNpc = (id: string) => npcs.has(id);
  const sleep = create(SpellCastSchema, {
    spellKey: 'spell:sleep',
    effectKind: SpellEffectKind.POOL,
    effectConditionKey: 'condition:unconscious',
    targets: [
      { combatantId: 'g1', effect: { outcome: SpellEffectOutcome.AFFECTED } },
      { combatantId: 'cap', effect: { outcome: SpellEffectOutcome.NOT_AFFECTED } },
    ],
  });

  it('tells a player who fell asleep and who was not affected, in words and an icon', () => {
    const rows = castRows(sleep, new Map(), labels);
    expect(rows.map((r) => [r.label, r.word, r.icon])).toEqual([
      ['Goblin 1', 'Adormeceu', 'bedtime'],
      ['Capitão Goblin', 'Sem efeito', 'block'],
    ]);
    expect(effectSentence(sleep, labels, isNpc)).toBe(
      'O Goblin 1 adormeceu por 1 minuto ou até sofrer dano. Sem efeito no Capitão Goblin.',
    );
  });

  it('says what Ajuda gave each target: the maximum, a temporary gain still written, or the hit points of one who woke up', () => {
    const aid = create(SpellCastSchema, {
      spellKey: 'spell:aid',
      effectKind: SpellEffectKind.MAX_HP,
      targets: ['g1', 'cap', 'b'].map((combatantId, i) => ({
        combatantId,
        effect: {
          outcome: SpellEffectOutcome.AFFECTED,
          healed: 5,
          gain: [SpellEffectGain.MAXIMUM, SpellEffectGain.TEMPORARY, SpellEffectGain.CURRENT][i],
        },
      })),
    });
    expect(castRows(aid, new Map(), labels).map((r) => [r.label, r.word, r.lines])).toEqual([
      ['Goblin 1', 'Ganhou PV máximos', ['PV máximo +5']],
      ['Capitão Goblin', 'Ganhou PV temporários', ['5 PV temporários']],
      ['Brisa', 'Acordou', ['Acorda com 5 PV']],
    ]);
  });

  it('reads "PV 0 → 5 de 45" for an Ajuda target that woke up, and the change in the maximum for one that stood', () => {
    const aid = create(SpellCastSchema, {
      spellKey: 'spell:aid',
      effectKind: SpellEffectKind.MAX_HP,
      targets: [
        {
          combatantId: 'b',
          effect: {
            outcome: SpellEffectOutcome.AFFECTED,
            healed: 5,
            gain: SpellEffectGain.CURRENT,
            hitPointsAfter: 5,
            hitPointsMaxAfter: 45,
          },
        },
        {
          combatantId: 'g1',
          effect: {
            outcome: SpellEffectOutcome.AFFECTED,
            healed: 5,
            gain: SpellEffectGain.MAXIMUM,
            hitPointsBefore: 31,
            hitPointsAfter: 36,
            hitPointsMaxAfter: 43,
          },
        },
      ],
    });
    expect(castRows(aid, new Map(), labels).map((r) => [r.label, r.lines])).toEqual([
      ['Brisa', ['PV 0 → 5 de 45']],
      ['Goblin 1', ['PV máximo +5', 'PV 31 → 36 de 43']],
    ]);
  });

  it('shows a player no enemy hit points, no order of the pool and no reason', () => {
    // What the server sends a player: only the outcome (the proto's comments say who gets what).
    const rows = castRows(sleep, new Map(), labels);
    const everything = JSON.stringify(rows) + effectSentence(sleep, labels, isNpc);
    expect(everything).not.toMatch(/PV|restam|restantes|\d{2,}/);
  });

  it("names a player's character without an article, and feminine words agree", () => {
    const spare = create(SpellCastSchema, {
      spellKey: 'spell:spare-the-dying',
      effectKind: SpellEffectKind.ZERO_HP,
      targets: [{ combatantId: 'b', effect: { outcome: SpellEffectOutcome.AFFECTED } }],
    });
    expect(effectSentence(spare, labels, isNpc)).toBe('Brisa ficou estável.');
    const missed = create(SpellCastSchema, {
      spellKey: 'spell:spare-the-dying',
      effectKind: SpellEffectKind.ZERO_HP,
      targets: [
        {
          combatantId: 'b',
          effect: {
            outcome: SpellEffectOutcome.NOT_AFFECTED,
            reason: SpellEffectReason.NOT_AT_ZERO,
          },
        },
      ],
    });
    expect(effectSentence(missed, labels, isNpc)).toBe('Sem efeito em Brisa.');
  });

  it('reads "Sem efeito" for a target the spell refused for good, and only the master reads why', () => {
    const cure = (reason: string) =>
      create(SpellCastSchema, {
        spellKey: 'spell:cure-wounds',
        targets: [
          {
            combatantId: 'g1',
            lastingEffect: LastingEffectOutcome.NO_EFFECT,
            noEffectReasonMaster: reason,
          },
          { combatantId: 'cap', pendingDamageId: 'p1' },
        ],
      });
    const player = castRows(cure(''), new Map(), labels);
    expect([player[0].word, player[0].tone, player[0].lines]).toEqual(['Sem efeito', 'plain', []]);
    const master = castRows(cure('Não funciona em mortos-vivos.'), new Map(), labels);
    expect([master[0].word, master[0].lines]).toEqual([
      'Sem efeito',
      ['Não funciona em mortos-vivos.'],
    ]);
    expect(master[1].word).toBe('');
    expect(master[1].lines).toEqual([]);
  });

  it('reads "Sem efeito" over the word of the save for a target the spell refused', () => {
    const charm = create(SpellCastSchema, {
      spellKey: 'spell:charm-person',
      targets: [
        {
          combatantId: 'g1',
          save: { outcome: SaveOutcome.FAILED, dc: 18 },
          lastingEffect: LastingEffectOutcome.NO_EFFECT,
        },
      ],
    });
    const [row] = castRows(charm, new Map(), labels);
    expect([row.word, row.tone, row.icon, row.lines]).toEqual([
      'Sem efeito',
      'plain',
      'block',
      ['CD 18'],
    ]);
  });

  it('keeps the word of the save or the attack where only the condition was refused and the damage stands', () => {
    const blast = create(SpellCastSchema, {
      targets: [
        {
          combatantId: 'g1',
          save: { outcome: SaveOutcome.FAILED },
          pendingDamageId: 'p1',
          lastingEffect: LastingEffectOutcome.NO_EFFECT,
        },
        {
          combatantId: 'cap',
          outcome: AttackOutcome.HIT,
          lastingEffect: LastingEffectOutcome.NO_EFFECT,
        },
      ],
    });
    expect(castRows(blast, new Map(), labels).map((r) => [r.word, r.icon])).toEqual([
      ['Falhou', undefined],
      ['Acertou', undefined],
    ]);
  });

  it('reads "Sem efeito" and the master reason for a hit point spell that did not affect the target', () => {
    const heal = create(SpellCastSchema, {
      spellKey: 'spell:heal',
      effectKind: SpellEffectKind.FLAT_HEAL,
      targets: [
        {
          combatantId: 'g1',
          effect: { outcome: SpellEffectOutcome.NOT_AFFECTED },
          noEffectReasonMaster: 'Não funciona em mortos-vivos.',
        },
      ],
    });
    const [row] = castRows(heal, new Map(), labels);
    expect([row.word, row.tone, row.lines]).toEqual([
      'Sem efeito',
      'plain',
      ['Não funciona em mortos-vivos.'],
    ]);
    expect(effectSentence(heal, labels, isNpc)).toBe('Sem efeito no Goblin 1.');
  });

  it('writes the heal as an amount only when the server sent it, never on an NPC for the caster', () => {
    const heal = (healed?: number) =>
      create(SpellCastSchema, {
        spellKey: 'spell:heal',
        effectKind: SpellEffectKind.FLAT_HEAL,
        targets: [{ combatantId: 'b', effect: { outcome: SpellEffectOutcome.AFFECTED, healed } }],
      });
    expect(castRows(heal(70), new Map(), labels)[0].lines).toEqual(['70 PV recuperados']);
    expect(castRows(heal(), new Map(), labels)[0]).toMatchObject({ word: 'Foi curada', lines: [] });
  });

  it('a threshold that kills says "Morreu"; one with a condition says which', () => {
    const kill = create(SpellCastSchema, {
      effectKind: SpellEffectKind.THRESHOLD,
      targets: [{ combatantId: 'cap', effect: { outcome: SpellEffectOutcome.AFFECTED } }],
    });
    expect(castRows(kill, new Map(), labels)[0].word).toBe('Morreu');
    const stun = create(SpellCastSchema, {
      effectKind: SpellEffectKind.THRESHOLD,
      effectConditionKey: 'condition:stunned',
      targets: [{ combatantId: 'cap', effect: { outcome: SpellEffectOutcome.AFFECTED } }],
    });
    expect(castRows(stun, new Map(), labels)[0].word).toBe('Ficou atordoado');
    expect(effectSentence(stun, labels, isNpc)).toBe('O Capitão Goblin ficou atordoado.');
  });

  it('never reads the master reason for a threshold spell that affected the target', () => {
    const stun = create(SpellCastSchema, {
      spellKey: 'spell:power-word-stun',
      effectKind: SpellEffectKind.THRESHOLD,
      effectConditionKey: 'condition:stunned',
      targets: [
        {
          combatantId: 'cap',
          effect: { outcome: SpellEffectOutcome.AFFECTED },
          noEffectReasonMaster: 'o alvo é imune à condição',
        },
      ],
    });
    const [row] = castRows(stun, new Map(), labels);
    expect(row.word).toBe('Ficou atordoado');
    expect(row.lines).toEqual([]);
  });

  it('is empty for a spell that does not read hit points', () => {
    const missile = create(SpellCastSchema, { targets: [{ combatantId: 'g1', darts: 2 }] });
    expect(effectSentence(missile, labels, isNpc)).toBe('');
    expect(castRows(missile, new Map(), labels)[0].icon).toBeUndefined();
  });
});

describe('a spell attack that missed on a natural 1', () => {
  it('says "1 natural" beside "Errou", and nothing on another miss', () => {
    const attack = (face: number) =>
      create(SpellCastSchema, {
        targets: [
          {
            combatantId: 'g1',
            outcome: AttackOutcome.MISS,
            attackRoll: {
              diceCount: 1,
              diceSides: 20,
              faces: [face],
              countedIndex: 0,
              modifier: 5,
              total: face + 5,
            },
          },
        ],
      });
    const labels = new Map([['g1', { label: 'Goblin 1', state: CombatantState.UNHURT }]]);
    expect(castRows(attack(1), new Map(), labels)[0]).toMatchObject({
      word: 'Errou',
      natural: '1 natural',
    });
    expect(castRows(attack(4), new Map(), labels)[0].natural).toBeUndefined();
  });
});

describe('the level a cast scales at', () => {
  it('is the slot’s, else the grant’s cast level, else the spell’s own', () => {
    const grant = { castLevel: 2 };
    expect(castLevelOf({ level: 3 }, null, 1)).toBe(3);
    expect(castLevelOf({ level: 3 }, grant, 1)).toBe(3);
    expect(castLevelOf(null, grant, 1)).toBe(2);
    expect(castLevelOf(null, { castLevel: 0 }, 0)).toBe(0);
    expect(castLevelOf(null, null, 1)).toBe(1);
  });

  it('counts the targets from the level the entry was listed at', () => {
    // The server lists Bless's grant entry at its cast level 2 (4 targets), and the class entry at the spell's own level.
    const bless = (maxTargets: number) =>
      create(SpellTargetsSchema, { spellKey: 'spell:bless', maxTargets, targetsPerLevel: 1 });
    const grantEntry = bless(4);
    const classEntry = bless(3);
    expect(targetRule(grantEntry, 'me', 2, castLevelOf(null, { castLevel: 2 }, 1)).max).toBe(4);
    expect(
      targetRule(grantEntry, 'me', 2, castLevelOf({ level: 3 }, { castLevel: 2 }, 1)).max,
    ).toBe(5);
    expect(targetRule(classEntry, 'me', 1, castLevelOf({ level: 2 }, null, 1)).max).toBe(4);
    // A grant at cast level 3 (5 targets) cast with a 2nd-level slot reaches the 2nd level's 4.
    expect(targetRule(bless(5), 'me', 3, castLevelOf({ level: 2 }, { castLevel: 3 }, 1)).max).toBe(
      4,
    );
  });
});

describe('the sentence says when the sleep and the blindness end', () => {
  const labels = new Map([['g1', { label: 'Goblin 1', state: CombatantState.UNHURT }]]);
  const cast = (spellKey: string, effectConditionKey: string) =>
    create(SpellCastSchema, {
      spellKey,
      effectKind: SpellEffectKind.POOL,
      effectConditionKey,
      targets: [{ combatantId: 'g1', effect: { outcome: SpellEffectOutcome.AFFECTED } }],
    });

  it.each([
    [
      'spell:sleep',
      'condition:unconscious',
      'O Goblin 1 adormeceu por 1 minuto ou até sofrer dano.',
    ],
    [
      'spell:color-spray',
      'condition:blinded',
      'O Goblin 1 ficou cego até o início do próximo turno de quem conjurou.',
    ],
  ])('%s', (spellKey, condition, sentence) => {
    expect(effectSentence(cast(spellKey, condition), labels, () => true)).toBe(sentence);
  });
});
