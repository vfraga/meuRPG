import { create } from '@bufbuild/protobuf';

import {
  LevelUpMulticlassException,
  LevelUpMulticlassSummarySchema,
} from '../../../gen/meurpg/characters/v1/characters_pb';
import {
  Ability,
  AttackSchema,
  CharacterSpellSchema,
  DerivedClassSchema,
  DerivedSheetSchema,
  HitDiceSchema,
  PactMagicSchema,
  SpellSchema,
  SpellSlotsSchema,
  SpellcastingSchema,
  type DerivedSheet,
} from '../../../gen/meurpg/rules/v1/rules_pb';
import { changeRows } from './levelup-summary';
import { type SummaryContext } from './levelup-summary-rows';
import { pensantus } from './levelup-testing';

const plain = (s: string) => s.replace(/\u00a0/g, ' ');

const ctx: SummaryContext = {
  classKey: 'class:wizard',
  hpSub: 'Média 4 + Constituição +3',
  cantrips: ['Prestidigitação'],
  spells: ['Passo Nebuloso', 'Reflexos'],
  prepared: ['Passo Nebuloso', 'Detectar Magia'],
  spellbook: true,
  spellsMissing: 0,
};

describe('changeRows: the summary of E8-15', () => {
  const rows = changeRows(pensantus(false), pensantus(true), ctx);
  const row = (key: string) => rows.find((r) => r.key === key);

  it('lists what moves, before → after, in the artboard order, and leaves out what does not', () => {
    expect(rows.map((r) => r.key)).toEqual([
      'level',
      'ability-int',
      'hp',
      'hit-dice',
      'dc',
      'attack',
      'cantrips',
      'spells',
      'slots-2',
      'prepared',
      'save-int',
      'skills-6>7',
      'passive-investigation',
    ]);
  });

  it('words each line', () => {
    expect(row('level')).toMatchObject({ before: 'Mago 3', after: 'Mago 4' });
    expect(row('ability-int')).toMatchObject({
      label: 'Inteligência',
      before: '18',
      after: '20',
      sub: 'Modificador +4 → +5',
    });
    expect(row('hp')).toMatchObject({
      before: '23',
      after: '30',
      sub: 'Média 4 + Constituição +3',
    });
    expect(row('hit-dice')).toMatchObject({ before: '3d6', after: '4d6' });
    expect(row('dc')).toMatchObject({ before: '14', after: '15' });
    expect(row('attack')).toMatchObject({ before: '+6', after: '+7' });
    expect(row('prepared')).toMatchObject({
      before: '7',
      after: '9',
      sub: 'Novas: Passo Nebuloso e Detectar Magia',
    });
    expect(row('cantrips')).toMatchObject({
      before: '3',
      after: '4',
      sub: 'Novo: Prestidigitação',
    });
    expect(row('slots-2')).toMatchObject({ label: 'Espaços de 2º nível', before: '2', after: '3' });
    expect(row('save-int')).toMatchObject({
      label: 'Teste de resistência de Inteligência',
      before: '+6',
      after: '+7',
    });
    expect(row('passive-investigation')).toMatchObject({
      label: 'Investigação passiva',
      before: '16',
      after: '17',
    });
  });

  it("keeps the increase of the own score that an item's score hides on the sheet", () => {
    const withItem = (ownScore: number) => {
      const derived = pensantus(false);
      Object.assign(derived.abilities[0], { score: 19, ownScore, itemScore: 19, modifier: 4 });
      return derived;
    };

    expect(
      changeRows(withItem(15), withItem(17), ctx).find((r) => r.key === 'ability-str'),
    ).toMatchObject({
      label: 'Força',
      before: '15',
      after: '17',
      sub: 'na ficha continua 19, com o item',
    });
  });

  it('groups the skills that move by the same amount', () => {
    expect(row('skills-6>7')).toMatchObject({
      label: 'Arcanismo e História',
      before: '+6',
      after: '+7',
    });
  });

  it('says how many spells of the book are still missing', () => {
    const half = changeRows(pensantus(false), pensantus(true), {
      ...ctx,
      spells: ['Passo Nebuloso'],
      spellsMissing: 1,
    });
    expect(plain(half.find((r) => r.key === 'spells')?.after ?? '')).toContain('(falta 1)');
  });
});

describe('changeRows: a table class (E10-02 state 7)', () => {
  const ctxTable: SummaryContext = {
    ...ctx,
    table: true,
    newFeatures: ['Estilo de luta', 'Conjuração'],
  };
  const rows = changeRows(pensantus(false), pensantus(true), ctxTable);
  const row = (key: string) => rows.find((r) => r.key === key);

  it('tags the slots that come from the class table with "Da mesa", and says where they come from', () => {
    expect(row('slots-2')).toMatchObject({
      table: true,
      sub: 'Da tabela da classe',
      before: '2',
      after: '3',
    });
  });

  it("tags only the slots: the hit points and the rest are the same rows as the SRD's", () => {
    expect(rows.filter((r) => r.table).map((r) => r.key)).toEqual(['slots-2']);
  });

  it('lists the features the level gives, by name, with their count, and no before', () => {
    expect(row('features')).toMatchObject({
      label: 'Novas características',
      before: '',
      after: '2',
      sub: expect.any(String),
    });
    expect(plain(row('features')?.sub ?? '')).toBe('Estilo de luta · Conjuração');
  });

  it('shows only the rows that change: an SRD class has no tag and no feature row unless there are features', () => {
    const srd = changeRows(pensantus(false), pensantus(true), ctx);
    expect(srd.some((r) => r.table)).toBe(false);
    expect(srd.some((r) => r.key === 'features')).toBe(false);
    expect(srd.find((r) => r.key === 'slots-2')?.sub).toBe('');
  });
});

describe('changeRows: a class that starts casting, and how it learns its spells (10.12b fix round 1)', () => {
  const none = (s: DerivedSheetLike) => s;
  type DerivedSheetLike = ReturnType<typeof pensantus>;
  const nonCasterBefore = () => {
    const before = pensantus(false);
    before.spellcasting = [];
    before.spellSlots = [];
    before.spells = [];
    return none(before);
  };

  it('shows a dash, not 0 or +0, before the class casts', () => {
    const rows = changeRows(nonCasterBefore(), pensantus(true), ctx);
    expect(rows.find((r) => r.key === 'dc')).toMatchObject({ before: '—', after: '15' });
    expect(rows.find((r) => r.key === 'attack')).toMatchObject({ before: '—', after: '+7' });
    expect(rows.find((r) => r.key === 'cantrips')).toMatchObject({ before: '—' });
    expect(rows.find((r) => r.key === 'prepared')).toMatchObject({ before: '—', after: '9' });
  });

  it('writes the hit dice by size, joined by a "+"', () => {
    const after = pensantus(true);
    after.hitDice = [...after.hitDice, create(HitDiceSchema, { faces: 10, count: 1 })];
    const rows = changeRows(pensantus(false), after, ctx);
    expect(rows.find((r) => r.key === 'hit-dice')).toMatchObject({
      before: '3d6',
      after: '4d6 + 1d10',
    });
  });

  it('does not show the spells a class does not learn, even when the level names some', () => {
    const rows = changeRows(pensantus(false), pensantus(true), { ...ctx, learnsSpells: false });
    expect(ctx.spells.length).toBeGreaterThan(0);
    expect(rows.some((r) => r.key === 'spells')).toBe(false);
  });

  it('counts the known spells from the spell list of the class that casts them, not from the class that levels up', () => {
    const known = (n: number) =>
      Array.from({ length: n }, (_, i) =>
        create(CharacterSpellSchema, {
          spell: create(SpellSchema, { key: `spell:s${i}`, level: 1, classKeys: ['class:wizard'] }),
        }),
      );
    const subclassCaster = (sheet: DerivedSheet, spells: number) => {
      sheet.spellcasting.forEach((c) => {
        c.classKey = 'class:fighter';
        c.spellsKnown = 0;
      });
      sheet.spells = known(spells);
      return sheet;
    };
    const rows = changeRows(
      subclassCaster(pensantus(false), 2),
      subclassCaster(pensantus(true), 3),
      { ...ctx, spells: [], classKey: 'class:fighter', spellListClassKey: 'class:wizard' },
    );
    expect(rows.find((r) => r.key === 'spells')).toMatchObject({ before: '2', after: '3' });
  });

  it('reads the same book count whether the preview already has the picks or still lacks them', () => {
    const six = [
      'Armadura Arcana',
      'Mísseis Mágicos',
      'Escudo',
      'Sono',
      'Detectar Magia',
      'Identificação',
    ];
    const inBook = (names: string[]) =>
      names.map((n) =>
        create(CharacterSpellSchema, {
          spell: create(SpellSchema, {
            key: `spell:${n}`,
            name: n,
            level: 1,
            classKeys: ['class:wizard'],
          }),
        }),
      );
    const caster = (spells: string[]) => {
      const sheet = nonCasterBefore();
      sheet.spellcasting = pensantus(true).spellcasting;
      sheet.spellcasting.forEach((c) => (c.spellsKnown = 0));
      sheet.spells = inBook(spells);
      return sheet;
    };
    const withCtx = { ...ctx, spellbook: true, spells: six };
    const stale = changeRows(nonCasterBefore(), caster([]), withCtx).find(
      (r) => r.key === 'spells',
    );
    const fresh = changeRows(nonCasterBefore(), caster(six), withCtx).find(
      (r) => r.key === 'spells',
    );
    expect(stale).toMatchObject({ before: '—', after: '6' });
    expect(fresh).toMatchObject({ before: '—', after: '6' });
  });

  it('a class that prepares from its list shows "Magias preparadas" and no "Magias conhecidas"', () => {
    const rows = changeRows(pensantus(false), pensantus(true), {
      ...ctx,
      learnsSpells: false,
      spells: [],
    });
    expect(rows.some((r) => r.key === 'spells')).toBe(false);
    expect(rows.some((r) => r.key === 'prepared')).toBe(true);
  });

  it('a class that learns its spells keeps "Magias conhecidas" (or the book), and a known-spells class has no prepared row', () => {
    expect(
      changeRows(pensantus(false), pensantus(true), { ...ctx, learnsSpells: true }).some(
        (r) => r.key === 'spells',
      ),
    ).toBe(true);
    const bard = pensantus(true);
    bard.spellcasting[0].preparedMax = 0;
    const rows = changeRows(pensantus(false), bard, { ...ctx, learnsSpells: true });
    expect(rows.some((r) => r.key === 'prepared')).toBe(false);
  });
});

describe('changeRows: a row with no gain is not shown', () => {
  it('has no "Truques" row for a class that has no cantrips: nothing before, 0 after', () => {
    const before = pensantus(false);
    before.spellcasting = [];
    before.spellSlots = [];
    before.spells = [];
    const after = pensantus(true);
    after.spellcasting[0].cantripsKnown = 0;
    const rows = changeRows(before, after, ctx);
    expect(rows.some((r) => r.key === 'cantrips')).toBe(false);
    expect(rows.some((r) => r.key === 'dc')).toBe(true);
  });

  it('keeps it when the class gets cantrips, and when it already had some', () => {
    const before = pensantus(false);
    before.spellcasting = [];
    expect(
      changeRows(before, pensantus(true), ctx).find((r) => r.key === 'cantrips'),
    ).toMatchObject({ before: '—', after: '4' });
    expect(
      changeRows(pensantus(false), pensantus(true), ctx).some((r) => r.key === 'cantrips'),
    ).toBe(true);
  });
});

// Wizard 3 / Cleric 1 levelling Cleric. The server lists `spellcasting` in class order (Wizard first).
function multiclass(after: boolean): DerivedSheet {
  const sheet = pensantus(false); // Wizard 3 numbers: DC 14, +6, 3 cantrips, 7 prepared (unchanged)
  sheet.classes = [
    create(DerivedClassSchema, { classKey: 'class:wizard', namePt: 'Mago', level: 3 }),
    create(DerivedClassSchema, {
      classKey: 'class:cleric',
      namePt: 'Clérigo',
      level: after ? 2 : 1,
    }),
  ];
  sheet.spellcasting = [
    ...sheet.spellcasting,
    create(SpellcastingSchema, {
      classKey: 'class:cleric',
      classNamePt: 'Clérigo',
      ability: Ability.WISDOM,
      saveDc: after ? 13 : 12,
      attackBonus: after ? 5 : 4,
      cantripsKnown: after ? 4 : 3,
      preparedMax: after ? 5 : 4,
    }),
  ];
  return sheet;
}

describe('changeRows: a multiclass sheet reads the spellcasting of the class being levelled', () => {
  const clericCtx: SummaryContext = {
    hpSub: '',
    cantrips: ['Chama Sagrada'],
    spells: [],
    prepared: ['Bênção'],
    spellbook: false,
    spellsMissing: 0,
    learnsSpells: false,
    classKey: 'class:cleric',
  };
  const rows = changeRows(multiclass(false), multiclass(true), clericCtx);
  const row = (key: string) => rows.find((r) => r.key === key);

  it("shows the Cleric's spell DC and attack going up", () => {
    expect(row('dc')).toMatchObject({ before: '12', after: '13' });
    expect(row('attack')).toMatchObject({ before: '+4', after: '+5' });
  });

  it("shows the Cleric's cantrips and prepared spells with their new names", () => {
    expect(row('cantrips')).toMatchObject({
      before: '3',
      after: '4',
      sub: 'Novo: Chama Sagrada',
    });
    expect(row('prepared')).toMatchObject({ before: '4', after: '5', sub: 'Nova: Bênção' });
  });
});

// A Bard with Magical Secrets: spells off the Bard list count among the ones the class knows.
describe('changeRows: the spells a class knows count the ones taken from another class list', () => {
  const spell = (key: string, lists: string[]) =>
    create(CharacterSpellSchema, {
      spell: create(SpellSchema, { key, level: 1, classKeys: lists }),
    });
  const bard = (after: boolean): DerivedSheet => {
    const sheet = pensantus(false);
    sheet.classes = [
      create(DerivedClassSchema, {
        classKey: 'class:bard',
        namePt: 'Bardo',
        level: after ? 10 : 9,
      }),
    ];
    sheet.spellcasting = [
      create(SpellcastingSchema, {
        classKey: 'class:bard',
        classNamePt: 'Bardo',
        ability: Ability.CHARISMA,
        saveDc: 16,
        attackBonus: 8,
        cantripsKnown: 4,
        spellsKnown: after ? 6 : 4,
      }),
    ];
    sheet.spells = [
      spell('spell:healing-word', ['class:bard', 'class:cleric']),
      spell('spell:vicious-mockery', ['class:bard']),
      spell('spell:thunderwave', ['class:bard', 'class:wizard']),
      spell('spell:cure-wounds', ['class:bard', 'class:cleric']),
    ];
    if (after) {
      // Magical Secrets: one of the Cleric list and one of the Wizard list, none of them on the Bard list.
      sheet.spells.push(spell('spell:spiritual-weapon', ['class:cleric']));
      sheet.spells.push(spell('spell:misty-step', ['class:wizard']));
    }
    return sheet;
  };
  const bardCtx: SummaryContext = {
    classKey: 'class:bard',
    hpSub: '',
    cantrips: [],
    spells: ['Arma Espiritual', 'Passo Nebuloso'],
    prepared: [],
    spellbook: false,
    spellsMissing: 0,
  };

  it('shows the known spells as the server counts them, the ones off the class list included', () => {
    const rows = changeRows(bard(false), bard(true), bardCtx);
    expect(rows.find((r) => r.key === 'spells')).toMatchObject({
      label: 'Magias conhecidas',
      before: '4',
      after: '6',
      sub: 'Novas: Arma Espiritual e Passo Nebuloso',
    });
  });

  it("counts a wizard's book from the spells on the sheet, since the server counts no fixed number for it (positive control)", () => {
    const before = pensantus(false);
    const after = pensantus(true);
    before.spells = [spell('spell:shield', ['class:wizard'])];
    after.spells = [
      spell('spell:shield', ['class:wizard']),
      spell('spell:misty-step', ['class:wizard']),
    ];
    const rows = changeRows(before, after, {
      ...bardCtx,
      classKey: 'class:wizard',
      spellbook: true,
      spells: [],
    });
    expect(rows.find((r) => r.key === 'spells')).toMatchObject({ before: '1', after: '2' });
  });
});

describe('changeRows: the attacks a level moves', () => {
  const sword = (bonus: number, damage: string) =>
    create(AttackSchema, {
      key: 'equipment:longsword',
      namePt: 'Espada Longa',
      attackBonus: bonus,
      damage,
      damageTypePt: 'cortante',
    });
  const bolt = (damage: string) =>
    create(AttackSchema, {
      key: 'spell:fire-bolt',
      namePt: 'Raio de Fogo',
      attackBonus: 6,
      damage,
      damageTypePt: 'fogo',
    });

  it('lists a weapon whose to-hit and damage rise with the score, with its damage type', () => {
    const before = pensantus(false, { attacks: [sword(5, '1d8+3'), bolt('1d10')] });
    const after = pensantus(true, { attacks: [sword(7, '1d8+5'), bolt('1d10')] });

    const rows = changeRows(before, after, ctx).filter((r) => r.key.startsWith('attack-'));

    expect(rows).toEqual([
      {
        key: 'attack-equipment:longsword',
        label: 'Espada Longa',
        before: '+5 · 1d8+3',
        after: '+7 · 1d8+5',
        sub: 'cortante',
      },
    ]);
  });

  it('writes the damage of another type beside the dice of a cantrip', () => {
    const cold = (damage: string) =>
      create(AttackSchema, {
        key: 'spell:fire-bolt',
        namePt: 'Raio de Fogo',
        attackBonus: 6,
        damage,
        damageTypePt: 'fogo',
        bonusParts: [{ damageTypeKey: 'damage-type:cold', damageTypePt: 'frio', amount: 3 }],
      });
    const before = pensantus(false, { attacks: [cold('1d10')] });
    const after = pensantus(true, { attacks: [cold('2d10')] });

    const rows = changeRows(before, after, ctx).filter((r) => r.key.startsWith('attack-'));

    expect(rows[0]).toMatchObject({
      before: '+6 · 1d10 fogo + 3 frio',
      after: '+6 · 2d10 fogo + 3 frio',
      sub: '',
    });
  });

  it('lists a cantrip that rolls more dice', () => {
    const before = pensantus(false, { attacks: [bolt('1d10')] });
    const after = pensantus(true, { attacks: [bolt('2d10')] });

    const rows = changeRows(before, after, ctx).filter((r) => r.key.startsWith('attack-'));

    expect(rows).toHaveLength(1);
    expect(rows[0]).toMatchObject({
      label: 'Raio de Fogo',
      before: '+6 · 1d10',
      after: '+6 · 2d10',
    });
  });

  it('leaves out an attack that does not change and one the sheet had no line for', () => {
    const before = pensantus(false, { attacks: [sword(5, '1d8+3')] });
    const after = pensantus(true, { attacks: [sword(5, '1d8+3'), bolt('1d10')] });

    expect(changeRows(before, after, ctx).some((r) => r.key.startsWith('attack-'))).toBe(false);
  });
});

describe('changeRows: a class new to the sheet (SRD 5.1, "Multiclassing")', () => {
  const fighter = (level: number, hp: number, dice: [number, number][]) =>
    create(DerivedSheetSchema, {
      classes: [
        create(DerivedClassSchema, { classKey: 'class:fighter', namePt: 'Guerreiro', level }),
      ],
      totalLevel: level,
      nextLevelXp: 14000,
      proficiencyBonus: 3,
      hitPointsMax: hp,
      hitDice: dice.map(([faces, count]) => create(HitDiceSchema, { faces, count })),
    });
  const before = fighter(5, 44, [[10, 5]]);
  const after = create(DerivedSheetSchema, {
    ...fighter(5, 50, [
      [10, 5],
      [6, 1],
    ]),
    totalLevel: 6,
    classes: [
      create(DerivedClassSchema, { classKey: 'class:fighter', namePt: 'Guerreiro', level: 5 }),
      create(DerivedClassSchema, { classKey: 'class:wizard', namePt: 'Mago', level: 1 }),
    ],
    spellcasting: [
      create(SpellcastingSchema, {
        classKey: 'class:wizard',
        classNamePt: 'Mago',
        saveDc: 12,
        attackBonus: 4,
        cantripsKnown: 3,
      }),
    ],
    spellSlots: [create(SpellSlotsSchema, { level: 1, count: 2 })],
  });
  const summary = create(LevelUpMulticlassSummarySchema, {
    newClassKey: 'class:wizard',
    casterLevelBefore: 0,
    casterLevelAfter: 1,
    slotsByTable: false,
    exceptions: [LevelUpMulticlassException.UNARMORED_DEFENSE],
  });
  const rows = changeRows(before, after, {
    ...ctx,
    hpSub: 'Média 4 + Constituição +2',
    cantrips: [],
    spells: [],
    prepared: [],
    multiclass: {
      newClassName: 'Mago',
      summary,
      newFeatures: ['Conjuração: Mago', 'Recuperação Arcana'],
    },
  });
  const row = (key: string) => rows.find((r) => r.key === key);

  it('says the total level and the XP of the total level, then the classes', () => {
    expect(row('total-level')).toMatchObject({
      label: 'Nível total',
      before: '5',
      after: '6',
      sub: expect.stringContaining('14.000'),
    });
    expect(row('level')).toMatchObject({
      label: 'Classes',
      before: 'Guerreiro 5',
      after: 'Guerreiro 5 · Mago 1',
    });
  });

  it('says why each number moved: the die of the new class apart, the bonus by the total level, the slots by the caster level', () => {
    expect(row('hit-dice')).toMatchObject({
      before: '5d10',
      after: '5d10 + 1d6',
      sub: 'Ficam separados por tipo.',
    });
    expect(row('proficiency')).toMatchObject({
      before: '+3',
      after: '+3',
      sub: 'Pelo nível total (6): não muda.',
    });
    expect(row('slots-1')).toMatchObject({
      before: '0',
      after: '2',
      sub: 'Nível de conjurador 1: só o Mago conta.',
    });
    expect(row('hp')).toMatchObject({
      before: '44',
      after: '50',
      sub: 'Média 4 + Constituição +2',
    });
  });

  it('lists the proficiencies and features of the class, the equipment it does not give, and the exceptions in words', () => {
    expect(row('proficiencies')).toMatchObject({
      after: 'nenhuma',
      sub: 'A tabela de multiclasse do Mago não dá nenhuma.',
    });
    expect(plain(row('new-class-features')!.after)).toBe('Conjuração: Mago · Recuperação Arcana');
    expect(row('new-class-features')).toMatchObject({
      sub: expect.stringContaining('Defesa sem Armadura não se soma'),
    });
    expect(row('equipment')).toMatchObject({
      after: 'nenhum',
      sub: 'Só a primeira classe dá equipamento.',
    });
  });

  it('names the caster level of the table when more than one class casts', () => {
    const table = changeRows(before, after, {
      ...ctx,
      cantrips: [],
      spells: [],
      prepared: [],
      multiclass: {
        newClassName: 'Mago',
        summary: create(LevelUpMulticlassSummarySchema, {
          casterLevelAfter: 4,
          slotsByTable: true,
        }),
        newFeatures: [],
      },
    });
    expect(table.find((r) => r.key === 'slots-1')?.sub).toBe(
      'Nível de conjurador 4, pela tabela de multiclasse.',
    );
  });

  it('adds none of this to a level of a class the sheet has', () => {
    const plain = changeRows(pensantus(false), pensantus(true), ctx);
    expect(plain.map((r) => r.key)).not.toContain('total-level');
    expect(plain.map((r) => r.key)).not.toContain('equipment');
  });
});

describe('changeRows: the lines the other cases leave out', () => {
  const sheet = (init: Parameters<typeof create<typeof DerivedSheetSchema>>[1] = {}) =>
    create(DerivedSheetSchema, {
      classes: [
        create(DerivedClassSchema, { classKey: 'class:warlock', namePt: 'Bruxo', level: 2 }),
      ],
      totalLevel: 2,
      proficiencyBonus: 2,
      armorClass: 12,
      initiative: 1,
      passivePerception: 10,
      passiveInsight: 11,
      passiveInvestigation: 9,
      ...init,
    });
  const warlockCtx: SummaryContext = { ...ctx, classKey: 'class:warlock', spellbook: false };
  const caster = (classKey: string, classNamePt: string, over = {}) =>
    create(SpellcastingSchema, { classKey, classNamePt, saveDc: 12, attackBonus: 4, ...over });
  const keys = (rows: { key: string }[]) => rows.map((r) => r.key);

  it('shows the armour, the initiative, the proficiency and the passive scores that move', () => {
    const rows = changeRows(
      sheet(),
      sheet({
        proficiencyBonus: 3,
        armorClass: 13,
        initiative: 2,
        passivePerception: 11,
        passiveInsight: 12,
        passiveInvestigation: 10,
      }),
      warlockCtx,
    );
    expect(rows.slice(1)).toEqual([
      { key: 'proficiency', label: 'Bônus de proficiência', before: '+2', after: '+3', sub: '' },
      { key: 'armor', label: 'Classe de Armadura', before: '12', after: '13', sub: '' },
      { key: 'initiative', label: 'Iniciativa', before: '+1', after: '+2', sub: '' },
      { key: 'passive-perception', label: 'Percepção passiva', before: '10', after: '11', sub: '' },
      {
        key: 'passive-investigation',
        label: 'Investigação passiva',
        before: '9',
        after: '10',
        sub: '',
      },
      { key: 'passive-insight', label: 'Intuição passiva', before: '11', after: '12', sub: '' },
    ]);
  });

  it('shows only the level when nothing else moves', () => {
    expect(keys(changeRows(sheet(), sheet(), warlockCtx))).toEqual(['level']);
  });

  it('joins several classes with a slash on a sheet that is not multiclassing', () => {
    const two = sheet({
      classes: [
        create(DerivedClassSchema, { namePt: 'Bruxo', level: 2 }),
        create(DerivedClassSchema, { namePt: 'Mago', level: 1 }),
      ],
    });
    expect(changeRows(two, two, warlockCtx)[0]).toMatchObject({
      before: 'Bruxo 2 / Mago 1',
      after: 'Bruxo 2 / Mago 1',
    });
  });

  it("names the pact slots, with the tag of the table when the class is the table's own", () => {
    const before = sheet({
      spellcasting: [caster('class:warlock', 'Bruxo')],
      pactMagic: create(PactMagicSchema, { count: 1, slotLevel: 1 }),
    });
    const after = sheet({
      spellcasting: [caster('class:warlock', 'Bruxo')],
      pactMagic: create(PactMagicSchema, { count: 2, slotLevel: 1 }),
    });
    const free = changeRows(before, after, warlockCtx).find((r) => r.key === 'pact');
    expect(free).toMatchObject({ label: 'Espaços do pacto', sub: '' });
    expect(plain(free?.before ?? '')).toBe('1 espaço de 1º nível');
    expect(plain(free?.after ?? '')).toBe('2 espaços de 1º nível');
    expect(free?.table).toBeUndefined();
    const table = changeRows(before, after, { ...warlockCtx, table: true }).find(
      (r) => r.key === 'pact',
    );
    expect(table).toMatchObject({ sub: 'Da tabela da classe', table: true });
    // No pact before: "nenhum espaço"; no row at all when the pact does not move.
    const first = changeRows(
      sheet({ spellcasting: [caster('class:warlock', 'Bruxo')] }),
      after,
      warlockCtx,
    );
    expect(plain(first.find((r) => r.key === 'pact')?.before ?? '')).toBe('nenhum espaço');
    expect(keys(changeRows(after, after, warlockCtx))).not.toContain('pact');
  });

  it('shows the prepared spells of a class that did not cast before as a dash', () => {
    const after = sheet({ spellcasting: [caster('class:warlock', 'Bruxo', { preparedMax: 3 })] });
    const rows = changeRows(sheet(), after, { ...warlockCtx, prepared: ['Luz'] });
    expect(rows.find((r) => r.key === 'prepared')).toEqual({
      key: 'prepared',
      label: 'Magias preparadas',
      before: '—',
      after: '3',
      sub: 'Nova: Luz',
    });
  });

  it('lists every circle of slots that either sheet has, in order', () => {
    const before = sheet({ spellSlots: [create(SpellSlotsSchema, { level: 3, count: 1 })] });
    const after = sheet({
      spellSlots: [
        create(SpellSlotsSchema, { level: 1, count: 4 }),
        create(SpellSlotsSchema, { level: 3, count: 2 }),
      ],
      spellcasting: [caster('class:warlock', 'Bruxo')],
    });
    const rows = changeRows(before, after, warlockCtx).filter((r) => r.key.startsWith('slots-'));
    expect(rows.map((r) => [r.key, r.before, r.after])).toEqual([
      ['slots-1', '0', '4'],
      ['slots-3', '1', '2'],
    ]);
  });
});

describe('changeRows: what a new class says about its slots and its features', () => {
  const sheetOf = (casters: [string, string][], classes: [string, number][], extra = {}) =>
    create(DerivedSheetSchema, {
      classes: classes.map(([k, level]) =>
        create(DerivedClassSchema, { classKey: k, namePt: k.slice(6), level }),
      ),
      totalLevel: 6,
      nextLevelXp: 0,
      proficiencyBonus: 3,
      spellcasting: casters.map(([classKey, classNamePt]) =>
        create(SpellcastingSchema, { classKey, classNamePt, saveDc: 12, attackBonus: 4 }),
      ),
      ...extra,
    });
  const slots = [create(SpellSlotsSchema, { level: 1, count: 2 })];
  const mcCtx = (summary: ReturnType<typeof create<typeof LevelUpMulticlassSummarySchema>>) =>
    ({
      ...ctx,
      cantrips: [],
      spells: [],
      prepared: [],
      multiclass: { newClassName: 'Bruxa', summary, newFeatures: [] },
    }) satisfies SummaryContext;
  const slotSub = (after: DerivedSheet, summary: Parameters<typeof mcCtx>[0] | null) =>
    changeRows(sheetOf([], [['class:fighter', 5]]), after, {
      ...mcCtx(summary ?? create(LevelUpMulticlassSummarySchema)),
      classKey: after.spellcasting[0]?.classKey ?? 'class:wizard',
      multiclass: { newClassName: 'Bruxa', summary, newFeatures: [] },
    }).find((r) => r.key === 'slots-1')?.sub;

  it('says the slots are those of the table of the one class that casts, when its level is not the caster level', () => {
    const one = sheetOf([['class:druid', 'Druida']], [['class:druid', 2]], { spellSlots: slots });
    const summary = create(LevelUpMulticlassSummarySchema, { casterLevelAfter: 1 });
    expect(slotSub(one, summary)).toBe('Espaços da tabela da Druida.');
    const mage = sheetOf([['class:wizard', 'Mago']], [['class:wizard', 2]], { spellSlots: slots });
    expect(slotSub(mage, summary)).toBe('Espaços da tabela do Mago.');
    // The casting class is not among the classes of the sheet: level 0.
    const lost = sheetOf([['class:wizard', 'Mago']], [['class:fighter', 5]], { spellSlots: slots });
    expect(slotSub(lost, summary)).toBe('Espaços da tabela do Mago.');
  });

  it('says "a Bruxa" when the one caster has that level, and nothing when two classes cast without the table', () => {
    const witch = sheetOf([['class:warlock', 'Bruxa']], [['class:warlock', 1]], {
      spellSlots: slots,
    });
    const summary = create(LevelUpMulticlassSummarySchema, { casterLevelAfter: 1 });
    expect(slotSub(witch, summary)).toBe('Nível de conjurador 1: só a Bruxa conta.');
    const two = sheetOf(
      [
        ['class:wizard', 'Mago'],
        ['class:cleric', 'Clérigo'],
      ],
      [['class:wizard', 2]],
      { spellSlots: slots },
    );
    expect(slotSub(two, summary)).toBe('');
    // No summary from the server: nothing to explain.
    expect(slotSub(witch, null)).toBe('');
  });

  it('lists the proficiencies the table gives, the exceptions with no features, and leaves the feature line out when it has nothing', () => {
    const after = sheetOf([], [['class:fighter', 5]]);
    const withProf = changeRows(sheetOf([], [['class:fighter', 5]]), after, {
      ...mcCtx(
        create(LevelUpMulticlassSummarySchema, {
          proficienciesGained: [
            { key: 'a', namePt: 'Armadura leve' },
            { key: 'b', namePt: 'Escudos' },
          ],
          exceptions: [
            LevelUpMulticlassException.EXTRA_ATTACK,
            LevelUpMulticlassException.CHANNEL_DIVINITY,
          ],
        }),
      ),
    });
    expect(withProf.find((r) => r.key === 'proficiencies')).toMatchObject({
      after: 'Armadura leve e Escudos',
      sub: 'Só as da tabela de multiclasse.',
    });
    expect(withProf.find((r) => r.key === 'new-class-features')).toMatchObject({
      after: 'nenhuma',
      sub: expect.stringContaining('Ataque Extra não se soma'),
    });
    const bare = changeRows(
      sheetOf([], [['class:fighter', 5]]),
      after,
      mcCtx(create(LevelUpMulticlassSummarySchema)),
    );
    expect(bare.map((r) => r.key)).not.toContain('new-class-features');
    expect(bare.find((r) => r.key === 'total-level')?.sub).toBe(
      'O XP para este nível é o do nível total.',
    );
    const noSummary = changeRows(after, after, {
      ...ctx,
      multiclass: { newClassName: 'Druida', summary: null, newFeatures: ['Conjuração'] },
    });
    expect(noSummary.find((r) => r.key === 'proficiencies')).toMatchObject({
      after: 'nenhuma',
      sub: 'A tabela de multiclasse da Druida não dá nenhuma.',
    });
  });

  it('says the proficiency bonus moved by the total level', () => {
    const before = sheetOf([], [['class:fighter', 4]], { proficiencyBonus: 2, totalLevel: 4 });
    const after = sheetOf([], [['class:fighter', 5]], { proficiencyBonus: 3, totalLevel: 5 });
    const rows = changeRows(before, after, mcCtx(create(LevelUpMulticlassSummarySchema)));
    expect(rows.find((r) => r.key === 'proficiency')).toMatchObject({
      before: '+2',
      after: '+3',
      sub: 'Pelo nível total (5).',
    });
  });
});
