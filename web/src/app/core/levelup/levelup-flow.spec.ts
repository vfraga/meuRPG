import { signal } from '@angular/core';
import { create } from '@bufbuild/protobuf';

import {
  ChoiceGroupSchema,
  ChoiceSchema,
  LevelUpFeatureChoiceSchema,
  LevelUpProficiencyKind,
  LevelUpSubclassSchema,
  LevelUpSwapGroupSchema,
} from '../../../gen/meurpg/characters/v1/characters_pb';
import {
  cantripOptions,
  expertiseOptions,
  needText,
  preparedMore,
  preparedOptions,
  skillOptions,
  spellOptions,
  stepsFor,
  totalsFor,
  withSubclass,
} from './levelup-flow';
import { LevelUpLists } from './levelup-lists';
import { SKILLS, SPELLS, WIZARD_KEYS, fighterOptions, wizardOptions } from './levelup-testing';

const plain = (s: string) => s.replace(/\u00a0/g, ' ');

const steps = (
  o: ReturnType<typeof wizardOptions>,
  sub = '',
  maxAfter = o.preparedMaxAfter,
  prepared = 7,
) => stepsFor(o, totalsFor(o, sub), preparedMore(o, maxAfter, prepared));

describe('the steps of a level-up (MR-040)', () => {
  it('gives Pensantus Habilidades, Vida, Magias and Resumo at Mago 4', () => {
    expect(steps(wizardOptions())).toEqual(['class', 'abilities', 'hp', 'spells', 'summary']);
  });

  it('drops Habilidades where the level has no increase, and Magias where nothing is chosen', () => {
    const fighter4 = fighterOptions({ abilityScoreImprovement: true });
    expect(steps(fighter4)).toEqual(['class', 'abilities', 'hp', 'summary']);
    // Toren at Guerreiro 5: Vida and Resumo only, the hit points never go.
    expect(steps(fighterOptions())).toEqual(['class', 'hp', 'summary']);
  });

  it('keeps Magias for a level that only lets the caster prepare more', () => {
    const cleric = wizardOptions({
      abilityScoreImprovement: false,
      cantrips: 0,
      spells: 0,
      spellsKind: 0,
      classKey: 'class:cleric',
    });
    expect(steps(cleric, '', 6, 4)).toEqual(['class', 'hp', 'spells', 'summary']);
    expect(steps(cleric, '', 4, 4)).toEqual(['class', 'hp', 'summary']);
  });

  it('adds Escolhas for the swap of a table feature at a level without Habilidades, and not otherwise', () => {
    const group = create(LevelUpSwapGroupSchema, {
      group: 'feature:infusoes@mesa',
      namePt: 'Infusões',
      picks: [{ key: 'a', namePt: 'A' }],
      pool: [{ key: 'b', namePt: 'B' }],
    });
    expect(steps(fighterOptions({ swapGroups: [group] }))).toEqual([
      'class',
      'hp',
      'picks',
      'summary',
    ]);
    // With the ability step, the panel is that step's own.
    expect(steps(fighterOptions({ abilityScoreImprovement: true, swapGroups: [group] }))).toEqual([
      'class',
      'abilities',
      'hp',
      'summary',
    ]);
  });

  it('adds Escolhas for a subclass, a feature option, a skill or expertise', () => {
    const due = fighterOptions({
      subclassDue: true,
      subclasses: [create(LevelUpSubclassSchema, { key: 'sub:champion', namePt: 'Campeão' })],
    });
    expect(steps(due)).toEqual(['class', 'hp', 'picks', 'summary']);
    const style = fighterOptions({
      featureChoices: [
        create(LevelUpFeatureChoiceSchema, {
          choose: 1,
          options: [{ key: 'style:defense', namePt: 'Defesa' }],
        }),
      ],
    });
    expect(steps(style)).toEqual(['class', 'hp', 'picks', 'summary']);
    expect(steps(fighterOptions({ skillChoices: 2 }))).toEqual(['class', 'hp', 'picks', 'summary']);
    expect(steps(fighterOptions({ expertiseChoices: 2 }))).toEqual([
      'class',
      'hp',
      'picks',
      'summary',
    ]);
  });

  it('puts the chosen subclass share into the counts, so Magias can appear after it', () => {
    const o = fighterOptions({
      subclassDue: true,
      subclasses: [
        create(LevelUpSubclassSchema, {
          key: 'sub:land',
          namePt: 'Círculo da Terra',
          cantrips: 1,
          skillChoices: 1,
        }),
      ],
    });
    expect(totalsFor(o, '')).toMatchObject({ cantrips: 0, skills: 0 });
    expect(totalsFor(o, 'sub:land')).toMatchObject({ cantrips: 1, skills: 1 });
    expect(steps(o)).not.toContain('spells');
    expect(steps(o, 'sub:land')).toContain('spells');
  });
});

describe('how many more to prepare', () => {
  it('is the new maximum less what is prepared, never below 0, and 0 for a class that does not prepare', () => {
    const o = wizardOptions();
    expect(preparedMore(o, 9, 7)).toBe(2);
    expect(preparedMore(o, 5, 7)).toBe(0);
    expect(preparedMore(wizardOptions({ prepares: false }), 9, 7)).toBe(0);
  });
});

describe('the pickers lists', () => {
  const o = wizardOptions();

  it('lists the class cantrips not known yet, in Portuguese order', () => {
    const items = cantripOptions(o, SPELLS, WIZARD_KEYS);
    expect(items.map((i) => i.name)).toEqual(['Prestidigitação', 'Toque Chocante']);
    expect(plain(items[0].sub)).toBe('Truque · Transmutação');
  });

  it('lists book spells up to the highest circle, minus the known ones and other classes', () => {
    const names = spellOptions(o, SPELLS, WIZARD_KEYS).map((i) => i.name);
    expect(names).toEqual(['Onda Trovejante', 'Invisibilidade', 'Passo Nebuloso', 'Reflexos']);
    expect(names).not.toContain('Bola de Fogo');
    expect(names).not.toContain('Curar Ferimentos');
  });

  it("lets a Bard's Magical Secrets take any class's list", () => {
    const names = spellOptions(wizardOptions({ anyClassSpells: 2 }), SPELLS, WIZARD_KEYS).map(
      (i) => i.name,
    );
    expect(names).toContain('Curar Ferimentos');
  });

  it.each([0, 2])(
    "lists a patron's expanded spell as the class's own, with %i spells of any class",
    (anyClassSpells) => {
      const o = wizardOptions({
        spellListClassKey: 'class:warlock',
        maxSpellLevel: 3,
        anyClassSpells,
      });
      o.expandedSpellKeys = ['spell:fireball'];
      const item = spellOptions(o, SPELLS, WIZARD_KEYS).find((i) => i.key === 'spell:fireball');
      expect(item).toBeDefined();
      expect(item?.outside ?? false).toBe(false);
      expect(item?.patron).toBe(true);
      expect(plain(item?.sub ?? '')).not.toContain('de outra classe');
      // Another spell off the list is not the patron's: only "any class" lists it.
      const other = spellOptions(o, SPELLS, WIZARD_KEYS).find((i) => i.key === 'spell:thunderwave');
      expect(other?.outside).toBe(anyClassSpells === 0 ? undefined : true);
    },
  );

  it("lists the expanded spells of the patron picked at this level as the class's own", () => {
    const o = wizardOptions({
      spellListClassKey: 'class:warlock',
      maxSpellLevel: 3,
      subclassDue: true,
      subclasses: [create(LevelUpSubclassSchema, { key: 'subclass:fiend', namePt: 'O Ínfero' })],
    });
    o.subclasses[0].expandedSpellKeys = ['spell:fireball'];
    const picked = withSubclass(o, 'subclass:fiend');
    const item = spellOptions(picked, SPELLS, WIZARD_KEYS).find((i) => i.key === 'spell:fireball');
    expect(item).toBeDefined();
    expect(item?.outside ?? false).toBe(false);
    expect(item?.patron).toBe(true);
  });

  it("does not offer another patron's expanded spell", () => {
    const o = wizardOptions({
      spellListClassKey: 'class:warlock',
      maxSpellLevel: 3,
      expandedSpellKeys: ['spell:thunderwave'],
    });
    const keys = spellOptions(o, SPELLS, WIZARD_KEYS).map((i) => i.key);
    expect(keys).toContain('spell:thunderwave');
    expect(keys).not.toContain('spell:fireball');
  });

  it("does not count a patron's spell as one of another class", () => {
    const o = wizardOptions({
      spellListClassKey: 'class:warlock',
      maxSpellLevel: 3,
      anyClassSpells: 1,
      expandedSpellKeys: ['spell:fireball'],
    });
    const lists = new LevelUpLists(
      o,
      WIZARD_KEYS,
      { spells: SPELLS, skills: SKILLS, names: new Map() },
      {
        subclassKey: signal(''),
        spells: signal(new Set(['spell:fireball'])),
        skills: signal(new Set<string>()),
        preparedMax: signal(0),
      },
    );
    expect(lists.outsidePicked()).toBe(0);
    expect(lists.spellItems().some((i) => !!i.disabled)).toBe(false);
  });

  it('offers for preparing the book with the spells just copied, marked as new', () => {
    const items = preparedOptions(
      o,
      SPELLS,
      { ...WIZARD_KEYS, prepared: ['spell:magic-missile'] },
      new Set(['spell:misty-step']),
    );
    expect(items.map((i) => [i.name, plain(i.sub)])).toEqual([
      ['Detectar Magia', '1º nível · Adivinhação · ritual'],
      ['Passo Nebuloso', '2º nível · Conjuração · nova no livro'],
    ]);
  });

  it("offers the server's skills and expertise lists, and nothing else", () => {
    const o = wizardOptions({
      skillChoices: 1,
      expertiseChoices: 1,
      skillsAllowed: ['skill:stealth', 'skill:perception'],
      expertiseAllowed: ['skill:history'],
    });
    expect(skillOptions(SKILLS, WIZARD_KEYS, o).map((s) => s.name)).toEqual([
      'Furtividade',
      'Percepção',
    ]);
    // A skill the sheet is trained in, or one the list leaves out, is not a row of its own accord.
    expect(expertiseOptions(SKILLS, o).map((s) => s.name)).toEqual(['História']);
  });

  it('offers none where the level gains no pick', () => {
    const o = wizardOptions();
    expect(skillOptions(SKILLS, WIZARD_KEYS, o)).toEqual([]);
    expect(expertiseOptions(SKILLS, o)).toEqual([]);
  });

  it("reads the picked subclass's lists once it is picked, and the level's before", () => {
    const o = wizardOptions({
      skillsAllowed: ['skill:stealth'],
      expertiseAllowed: ['skill:arcana'],
      subclassDue: true,
      subclasses: [
        create(LevelUpSubclassSchema, {
          key: 'sub:scout',
          namePt: 'Batedor',
          skillChoices: 1,
          expertiseChoices: 1,
          skillsAllowed: ['skill:perception'],
          expertiseAllowed: ['skill:history'],
        }),
      ],
    });
    expect(skillOptions(SKILLS, WIZARD_KEYS, o).map((s) => s.key)).toEqual(['skill:stealth']);
    expect(skillOptions(SKILLS, WIZARD_KEYS, o, 'sub:scout').map((s) => s.key)).toEqual([
      'skill:perception',
    ]);
    expect(expertiseOptions(SKILLS, o).map((s) => s.key)).toEqual(['skill:arcana']);
    expect(expertiseOptions(SKILLS, o, 'sub:scout').map((s) => s.key)).toEqual(['skill:history']);
  });
});

describe('needText', () => {
  it('says what is missing in the singular and the plural', () => {
    expect(needText(1, 'magia', 'magias')).toBe('Falta escolher 1 magia.');
    expect(needText(2, 'magia', 'magias')).toBe('Faltam escolher 2 magias.');
    expect(needText(2, 'magia', 'magias', 'preparar')).toBe('Faltam preparar 2 magias.');
  });
});

describe('the steps of a level-up: choices an earlier level left open (PM-05)', () => {
  const group = (key: string) =>
    create(ChoiceGroupSchema, { choices: [create(ChoiceSchema, { key, picks: 1, missing: 1 })] });

  it('has the Escolhas step for a late choice or a new scoped one, and none without them', () => {
    expect(steps(fighterOptions())).toEqual(['class', 'hp', 'summary']);
    expect(steps(fighterOptions({ lateChoices: [group('c1')] }))).toEqual([
      'class',
      'hp',
      'picks',
      'summary',
    ]);
    expect(steps(fighterOptions({ newChoices: [group('c2')] }))).toEqual([
      'class',
      'hp',
      'picks',
      'summary',
    ]);
  });
});

describe('the class step and the picks of a new class', () => {
  it('opens every flow, even a level with nothing else to choose', () => {
    expect(steps(fighterOptions())[0]).toBe('class');
  });

  it('adds the skill of the multiclass table to the skills asked, and the instrument makes the picks step', () => {
    const rogue = fighterOptions({
      isNewClass: true,
      proficiencyChoices: [{ kind: LevelUpProficiencyKind.SKILL, count: 1, from: [] }],
    });
    expect(totalsFor(rogue, '').skills).toBe(1);
    expect(steps(rogue)).toEqual(['class', 'hp', 'picks', 'summary']);
    const bard = fighterOptions({
      isNewClass: true,
      proficiencyChoices: [{ kind: LevelUpProficiencyKind.INSTRUMENT, count: 1, from: [] }],
    });
    expect(steps(bard)).toEqual(['class', 'hp', 'picks', 'summary']);
  });

  it('lists the skills of the class list with the ones the character has turned off', () => {
    const o = fighterOptions({
      isNewClass: true,
      proficiencyChoices: [
        {
          kind: LevelUpProficiencyKind.SKILL,
          count: 1,
          from: [
            { key: 'skill:arcana', namePt: 'Arcanismo', alreadyHave: true },
            { key: 'skill:stealth', namePt: 'Furtividade', alreadyHave: false },
          ],
        },
      ],
    });
    expect(
      skillOptions(SKILLS, { ...WIZARD_KEYS, skills: [] }, o).map((i) => [i.key, i.disabled ?? '']),
    ).toEqual([
      ['skill:arcana', 'Você já tem'],
      ['skill:stealth', ''],
    ]);
    // The class's own list wins over the level's skillsAllowed.
    const withAllowed = fighterOptions({
      isNewClass: true,
      skillsAllowed: ['skill:perception'],
      proficiencyChoices: o.proficiencyChoices,
    });
    expect(skillOptions(SKILLS, WIZARD_KEYS, withAllowed).map((i) => i.key)).toEqual([
      'skill:arcana',
      'skill:stealth',
    ]);
  });
});
