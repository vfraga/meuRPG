import { Injectable } from '@angular/core';
import { ComponentFixture, TestBed } from '@angular/core/testing';
import { ActivatedRoute, convertToParamMap, provideRouter } from '@angular/router';
import { of } from 'rxjs';

import { create } from '@bufbuild/protobuf';
import { Code, ConnectError } from '@connectrpc/connect';

import {
  ChoiceGroupSchema,
  ChoiceKind,
  ChoiceOptionSchema,
  ChoiceOrigin,
  ChoiceRefusalReason,
  ChoiceRefusalSchema,
  ChoiceSchema,
  ChoiceSpellSourceSchema,
  CharacterBlockedReason,
  CharacterBlockedSchema,
} from '../../../gen/meurpg/characters/v1/characters_pb';
import { fakeContentWatcher } from '../../core/content/content-testing';
import { nextTurn } from '../../../test-settle';
import { CharacterEditor } from './character-editor';
import {
  CharacterEditorSource,
  CharacterForEdit,
  ChoicesPreviewVm,
  CreateCharacterInput,
  PreviewCharacterInput,
  RulesCatalogVm,
} from './character-editor.types';

// The "Escolhas" step (PM-05): the class and race choices the server reads in the draft. These specs give the
// editor a server that answers like the real one (what is picked is what the draft stores) and read the requests.

const SRD = { fromTable: false, archived: false, off: false };
const STYLES = ['defense', 'dueling', 'archery'];

function styleChoice(keys: readonly string[]) {
  const picked = STYLES.filter((k) => keys.includes(`feature:style-${k}`));
  return create(ChoiceSchema, {
    key: 'choice:fighter-style',
    featureKey: 'feature:fighter-style',
    kind: ChoiceKind.OPTIONS,
    titlePt: 'Estilo de Luta',
    labelPt: 'Estilo de Luta',
    picks: 1,
    picked,
    missing: picked.length === 1 ? 0 : 1,
    options: STYLES.map((k) =>
      create(ChoiceOptionSchema, {
        key: k,
        storedKey: `feature:style-${k}`,
        namePt: k.toUpperCase(),
        summaryPt: `resumo ${k}`,
      }),
    ),
  });
}

function halfElfChoice(keys: readonly string[]) {
  const picked = ['str', 'dex', 'con'].filter((k) => keys.includes(`race:half-elf-${k}`));
  return create(ChoiceSchema, {
    key: 'choice:half-elf-bonus',
    featureKey: 'feature:half-elf-bonus',
    kind: ChoiceKind.OPTIONS,
    titlePt: 'Aumento de habilidade',
    labelPt: 'Aumento de habilidade',
    picks: 2,
    picked,
    missing: Math.max(2 - picked.length, 0),
    resultPt: picked.length === 2 ? 'Soma +1 em duas habilidades.' : '',
    options: ['str', 'dex', 'con'].map((k) =>
      create(ChoiceOptionSchema, {
        key: k,
        storedKey: `race:half-elf-${k}`,
        namePt: k.toUpperCase(),
        summaryPt: '+1',
      }),
    ),
  });
}

/** As the server: the positive manual bonuses pay points first, and picks that do not split what is owed are not laid. */
function increaseChoice(key: string, options: readonly string[], paid: number) {
  const owed = Math.max(2 - paid, 0);
  const picked = options.length > 0 && owed % options.length === 0 ? [...options] : [];
  return create(ChoiceSchema, {
    key,
    kind: ChoiceKind.ABILITY_SCORE_IMPROVEMENT,
    level: 4,
    picks: owed,
    picked,
    missing: picked.length > 0 ? 0 : owed,
    options: ['str', 'con'].map((k) =>
      create(ChoiceOptionSchema, {
        key: `ability:${k}`,
        namePt: k === 'str' ? 'Força' : 'Constituição',
        score: 10,
        room: owed,
        scoreModifiers: [0, 0, 1],
      }),
    ),
  });
}

/** What the server answers for a draft: a fighter asks a fighting style, a half-elf two +1, a rogue nothing. */
function answer(input: PreviewCharacterInput): ChoicesPreviewVm {
  const keys = input.full.featureChoiceKeys;
  const groups = [];
  if (input.full.race === 'race:half-elf') {
    groups.push(
      create(ChoiceGroupSchema, {
        origin: ChoiceOrigin.RACE,
        sourceNamePt: 'Meio-elfo',
        choices: [halfElfChoice(keys)],
      }),
    );
  }
  if (input.full.className === 'class:fighter') {
    groups.push(
      create(ChoiceGroupSchema, {
        origin: ChoiceOrigin.CLASS,
        sourceNamePt: 'Guerreiro',
        level: 1,
        choices: [styleChoice(keys)],
      }),
    );
  }
  if (input.full.className !== '' && input.full.level >= 4) {
    const key = input.full.className === 'class:rogue' ? 'feature:rogue-asi-4' : 'feature:asi-4';
    const pick = input.increasePicks?.find((x) => x.choiceKey === key);
    groups.push(
      create(ChoiceGroupSchema, {
        origin: ChoiceOrigin.CLASS,
        sourceNamePt: 'Guerreiro',
        classNamePt: 'Guerreiro',
        level: 4,
        choices: [
          increaseChoice(
            key,
            pick?.options ?? [],
            Object.values(input.full.extraAbilityBonuses).reduce((n, v) => n + Math.max(v, 0), 0),
          ),
        ],
      }),
    );
  }
  const open = groups.flatMap((g) => g.choices).reduce((n, c) => n + c.missing, 0);
  const total = groups.flatMap((g) => g.choices).reduce((n, c) => n + c.picks, 0);
  const spellSources =
    input.full.className === 'class:warlock'
      ? [
          create(ChoiceSpellSourceSchema, {
            classKey: 'class:warlock',
            patronSpells: [
              { spellKey: 'spell:burning-hands', classLevel: 1 },
              { spellKey: 'spell:fireball', classLevel: 5 },
            ],
          }),
        ]
      : [];
  return {
    groups,
    done: total - open,
    total,
    notOffered: [],
    spellSources,
    skillsAllowed: null,
    expertiseAllowed: null,
  };
}

function catalog(): RulesCatalogVm {
  const klass = (key: string, namePt: string, isCaster: boolean) => ({
    key,
    namePt,
    hitDie: 8,
    isCaster,
    preparation: isCaster ? ('known' as const) : null,
    subclasses: [],
    subclassLevel: 3,
    spellcastingFirstLevel: isCaster ? 1 : 0,
    maxSpellLevelByLevel: isCaster
      ? [1, 1, 2, 2, 3, 3, 4, 4, 5, 5, 5, 5, 5, 5, 5, 5, 5, 5, 5, 5]
      : [],
    skillChoose: 2,
    savingThrows: ['str' as const, 'wis' as const],
    spellListClassKey: isCaster ? key : '',
    ...SRD,
  });
  const race = (key: string, namePt: string) => ({
    key,
    namePt,
    constitutionBonus: 0,
    choiceBonuses: [],
    subraces: [],
    ...SRD,
  });
  const spell = (key: string, namePt: string, level: number, classKeys: string[]) => ({
    key,
    namePt,
    level,
    classKeys,
    ...SRD,
  });
  return {
    races: [race('race:half-elf', 'Meio-elfo'), race('race:human', 'Humano')],
    classes: [
      klass('class:fighter', 'Guerreiro', false),
      klass('class:rogue', 'Ladino', false),
      klass('class:warlock', 'Bruxo', true),
    ],
    backgrounds: [{ key: 'background:acolyte', namePt: 'Acólito', equipmentPt: '', ...SRD }],
    skills: [],
    armor: [],
    weapons: [],
    spells: [
      spell('spell:eldritch-blast', 'Rajada Mística', 0, ['class:warlock']),
      spell('spell:hex', 'Maldição', 1, ['class:warlock']),
      spell('spell:burning-hands', 'Mãos Flamejantes', 1, ['class:wizard']),
      spell('spell:fireball', 'Bola de Fogo', 3, ['class:wizard']),
    ],
    toolsAndLanguages: [],
    viewerIsMaster: false,
    challengeRatings: [],
  };
}

/** The character the next edit opens. */
let storedSheet: CharacterForEdit | null = null;

/** What the server says the stored sheet of the next edit has open. */
let storedOpen: readonly string[] | undefined = [];

/** The viewer of the next render is the campaign's master. */
let viewerIsMaster = false;

@Injectable()
class FakeSource {
  previews: PreviewCharacterInput[] = [];
  /** Set to answer `PreviewChoices` only when the spec says so. */
  hold = false;
  held: { input: PreviewCharacterInput; resolve: (v: ChoicesPreviewVm) => void }[] = [];
  storedAsked = 0;
  created: CreateCharacterInput[] = [];
  loadCatalog() {
    return Promise.resolve({ ...catalog(), viewerIsMaster });
  }
  loadSpellDetails() {
    return Promise.reject(new Error('unused'));
  }
  loadCharacterForEdit(): Promise<CharacterForEdit> {
    return storedSheet ? Promise.resolve(storedSheet) : Promise.reject(new Error('unused'));
  }
  loadAbilityTable() {
    return Promise.resolve(null);
  }
  rollAbilityScores() {
    return Promise.reject(new Error('unused'));
  }
  previewCharacter() {
    return Promise.reject(new Error('unused'));
  }
  previewChoices(input: PreviewCharacterInput) {
    this.previews.push(input);
    if (this.hold) {
      return new Promise<ChoicesPreviewVm>((resolve) => this.held.push({ input, resolve }));
    }
    return Promise.resolve(answer(input));
  }
  storedOpenIncreases() {
    this.storedAsked++;
    return Promise.resolve(storedOpen);
  }
  createCharacter(input: CreateCharacterInput) {
    this.created.push(input);
    return Promise.resolve({ characterId: 'new' });
  }
  updateCharacter() {
    return Promise.resolve({ revision: 2 });
  }
}

const wait = (ms: number) => vi.advanceTimersByTimeAsync(ms);
/** Past the pause the editor lets the draft rest before asking the server. */
const PAUSE = 350;

async function settle(fixture: ComponentFixture<CharacterEditor>) {
  fixture.detectChanges();
  await fixture.whenStable();
  fixture.detectChanges();
}

async function render(reserved = false, params: Record<string, string> = { id: 'camp-1' }) {
  // The editor's pause before asking the server is crossed by advancing this clock, not by sleeping.
  vi.useFakeTimers({ toFake: ['setTimeout', 'clearTimeout'] });
  const watcher = fakeContentWatcher();
  TestBed.overrideComponent(CharacterEditor, { set: { providers: [watcher.provider] } });
  TestBed.configureTestingModule({
    imports: [CharacterEditor],
    providers: [
      provideRouter([]),
      { provide: CharacterEditorSource, useClass: FakeSource },
      {
        provide: ActivatedRoute,
        useValue: {
          paramMap: of(convertToParamMap(params)),
          snapshot: { data: { reserved } },
        },
      },
    ],
  });
  const fake = TestBed.inject(CharacterEditorSource) as unknown as FakeSource;
  const fixture = TestBed.createComponent(CharacterEditor);
  fixture.detectChanges();
  await nextTurn();
  await settle(fixture);
  const el = fixture.nativeElement as HTMLElement;
  // eslint-disable-next-line @typescript-eslint/no-explicit-any
  const cmp = fixture.componentInstance as any;
  /** Fills the draft and waits for the server's answer. */
  const draft = async (race: string, className: string, level = 1) => {
    cmp.fullForm.patchValue({
      name: 'Tharn',
      race,
      className,
      level,
      background: 'background:acolyte',
    });
    await wait(PAUSE);
    await settle(fixture);
  };
  const tabs = () => Array.from(el.querySelectorAll<HTMLElement>('[role="tab"]'));
  const tab = (label: string) => tabs().find((t) => t.textContent?.includes(label));
  const create = () => el.querySelector<HTMLButtonElement>('.editor__primary')!;
  return { fixture, fake, el, cmp, draft, tabs, tab, create };
}

describe('CharacterEditor, the Escolhas step (PM-05)', () => {
  afterEach(() => vi.useRealTimers());

  beforeAll(async () => {
    await render();
    TestBed.resetTestingModule();
  });

  it('has no step while the draft asks nothing, and gets it between Habilidades and Perícias', async () => {
    const { draft, tabs } = await render();
    const names = () => tabs().map((t) => t.querySelector('.stepper__label')?.textContent?.trim());
    expect(names()).toEqual(['Básico', 'Habilidades', 'Perícias', 'Equipamento']);

    await draft('race:human', 'class:rogue');
    expect(names()).toEqual(['Básico', 'Habilidades', 'Perícias', 'Equipamento']);

    await draft('race:human', 'class:fighter');
    expect(names()).toEqual(['Básico', 'Habilidades', 'Escolhas', 'Perícias', 'Equipamento']);

    await draft('race:human', 'class:rogue');
    expect(names()).not.toContain('Escolhas');
  });

  it('marks the step with "!" and "Escolha pendente" until the choice is made', async () => {
    const { draft, tab, cmp, fixture, fake } = await render();
    await draft('race:human', 'class:fighter');
    expect(tab('Escolhas')?.querySelector('.stepper__pending')?.textContent).toBe('!');
    expect(tab('Escolhas')?.textContent).toContain('Escolha pendente');

    const groups = cmp.server.choiceGroups();
    cmp.picks.pickChoice({ choice: groups[0].choices[0], optionKeys: ['dueling'] });
    await wait(PAUSE);
    await settle(fixture);

    expect(fake.previews.at(-1)?.full.featureChoiceKeys).toEqual(['feature:style-dueling']);
    expect(tab('Escolhas')?.querySelector('.stepper__pending')).toBeNull();
    expect(tab('Escolhas')?.textContent).not.toContain('Escolha pendente');
  });

  it('draws the choices of the server in the step, with what a pick gives', async () => {
    const { draft, tab, el, fixture } = await render();
    await draft('race:half-elf', 'class:fighter');
    tab('Escolhas')!.click();
    await settle(fixture);

    const titles = Array.from(el.querySelectorAll('app-choice-groups .choice__title')).map((t) =>
      t.textContent?.replace(/\s+/g, ' ').trim(),
    );
    expect(titles[0]).toContain('Aumento de habilidade');
    expect(titles[1]).toContain('Estilo de Luta');
    expect(el.querySelector('app-choice-groups .choices__counter')?.textContent).toContain(
      'Escolhas feitas: 0 de 3',
    );
  });

  it('keeps "Criar personagem" aria-disabled but focusable, described by what is missing', async () => {
    const { draft, create, fake, el, fixture } = await render();
    await draft('race:human', 'class:fighter');

    const button = create();
    expect(button.getAttribute('aria-disabled')).toBe('true');
    expect(button.disabled).toBe(false);
    button.focus();
    expect(document.activeElement).toBe(button);
    const sentence = el.querySelector(`#${button.getAttribute('aria-describedby')}`);
    expect(sentence?.textContent?.trim()).toBe('Falta uma escolha: Estilo de Luta.');

    // Activating it goes to the first choice still open instead of saving.
    button.click();
    await settle(fixture);
    expect(fake.created.length).toBe(0);
    expect((document.activeElement as HTMLElement).closest('[data-pending]')).not.toBeNull();
    expect(document.activeElement?.classList.contains('choice__title')).toBe(true);
    expect(el.querySelector('.stepper__panel:not([hidden]) app-choice-groups')).not.toBeNull();
  });

  it('creates with the picks and the texts once nothing is open, and sends them in order', async () => {
    const { draft, create, cmp, fixture, fake } = await render();
    await draft('race:half-elf', 'class:fighter');
    const [race, klass] = cmp.server.choiceGroups();

    cmp.picks.pickChoice({ choice: klass.choices[0], optionKeys: ['archery'] });
    cmp.picks.pickChoice({ choice: race.choices[0], optionKeys: ['dex'] });
    await wait(PAUSE);
    await settle(fixture);
    cmp.picks.pickChoice({
      choice: cmp.server.choiceGroups()[0].choices[0],
      optionKeys: ['dex', 'con'],
    });
    cmp.picks.editChoiceText({ choice: klass.choices[0], n: 1, text: 'Orcs' });
    await wait(PAUSE);
    await settle(fixture);

    expect(create().getAttribute('aria-disabled')).toBe('false');
    expect(fixture.nativeElement.querySelector('#choices-missing')).toBeNull();
    create().click();
    await settle(fixture);

    expect(fake.created.length).toBe(1);
    expect(fake.created[0].full?.featureChoiceKeys).toEqual([
      'feature:style-archery',
      'race:half-elf-dex',
      'race:half-elf-con',
    ]);
    expect(fake.created[0].full?.featureChoiceText).toEqual({ 'choice:fighter-style#1': 'Orcs' });
  });

  it('does not block the master, whose NPCs and edits the server does not refuse', async () => {
    viewerIsMaster = true;
    try {
      const { draft, create, tab } = await render();
      await draft('race:human', 'class:fighter');
      expect(tab('Escolhas')?.querySelector('.stepper__pending')).not.toBeNull();
      expect(create().getAttribute('aria-disabled')).toBe('false');
      expect(create().hasAttribute('aria-describedby')).toBe(false);
    } finally {
      viewerIsMaster = false;
    }
  });

  it('leaves the half-elf out of the manual bonuses: the +1 are picks on the Escolhas step', async () => {
    const { draft, tab, el, fixture } = await render();
    await draft('race:half-elf', 'class:rogue');

    tab('Habilidades')!.click();
    await settle(fixture);
    const bonuses = el.querySelector('.bonuses')!;
    expect(bonuses.textContent).not.toContain('raça');
    expect(bonuses.textContent).toContain('passo Escolhas');
    expect(el.querySelector('.bonuses__sub')?.textContent).not.toContain('escolhas de raça');

    tab('Escolhas')!.click();
    await settle(fixture);
    expect(el.querySelector('app-choice-groups')?.textContent).toContain('Aumento de habilidade');
  });

  it('adds the cantrip a choice asks for to the sheet, then reads the draft again', async () => {
    const { draft, cmp, fake } = await render();
    await draft('race:human', 'class:warlock');

    cmp.spellPicks.addCantrip('spell:eldritch-blast');
    await wait(PAUSE);

    expect(fake.previews.at(-1)?.full.cantrips).toEqual(['spell:eldritch-blast']);
  });

  it('drops a pick no choice offers any more when the class changes', async () => {
    const { draft, cmp, fixture, fake } = await render();
    await draft('race:human', 'class:fighter');
    cmp.picks.pickChoice({
      choice: cmp.server.choiceGroups()[0].choices[0],
      optionKeys: ['defense'],
    });
    await wait(PAUSE);
    await settle(fixture);
    expect(cmp.picks.featureChoiceKeys()).toEqual(['feature:style-defense']);

    fake.previewChoices = (input: PreviewCharacterInput) => {
      fake.previews.push(input);
      return Promise.resolve({ ...answer(input), notOffered: ['feature:style-defense'] });
    };
    await draft('race:human', 'class:rogue');
    await wait(PAUSE);
    await settle(fixture);

    expect(cmp.picks.featureChoiceKeys()).toEqual([]);
  });

  it("lists the patron's spells as an extra source of the Magias step, from the class level they come at", async () => {
    const { draft, tab, el, cmp, fixture } = await render();
    await draft('race:human', 'class:warlock', 1);
    tab('Magias')!.click();
    await settle(fixture);

    const extra = el.querySelector('.spell-grid__extra');
    expect(extra?.textContent).toContain('Do patrono');
    expect(extra?.textContent).toContain('Mãos Flamejantes');
    // Bola de Fogo comes at the class level 5: not yet.
    expect(extra?.textContent).not.toContain('Bola de Fogo');

    cmp.spellPicks.toggleKnown('spell:burning-hands');
    await settle(fixture);
    expect(cmp.draft.build().spellsKnown).toEqual(['spell:burning-hands']);
  });
});

describe('CharacterEditor, the ability score increase (#1704)', () => {
  afterEach(() => vi.useRealTimers());

  const sentence = (el: HTMLElement) =>
    el.querySelector('#choices-missing')?.textContent?.replace(/\s+/g, ' ').trim();

  async function pickStrength(ctx: Awaited<ReturnType<typeof render>>) {
    ctx.tab('Habilidades')!.click();
    await settle(ctx.fixture);
    ctx.el.querySelector<HTMLInputElement>('app-ability-increases .row input')!.click();
    await wait(PAUSE);
    await settle(ctx.fixture);
  }

  it('puts the block on "Habilidades", out of the "Escolhas" count, and waits for it', async () => {
    const ctx = await render();
    const { draft, el, create, tab, fixture, fake } = ctx;
    await draft('race:human', 'class:fighter', 4);

    expect(el.querySelector('app-ability-increases + details.bonuses')).not.toBeNull();
    expect(tab('Habilidades')?.querySelector('.stepper__pending')).not.toBeNull();
    expect(el.querySelector('app-choice-groups .choices__counter')?.textContent).toContain(
      '0 de 1',
    );
    expect(create().getAttribute('aria-disabled')).toBe('true');
    expect(sentence(el)).toBe(
      'Habilidades: falta o incremento do nível 4. Falta uma escolha: Estilo de Luta.',
    );

    create().click();
    await settle(fixture);
    expect(fake.created).toEqual([]);
    expect(document.activeElement?.classList.contains('block__title')).toBe(true);
  });

  it('asks the server with the pick apart, and saves it in the manual bonuses', async () => {
    const ctx = await render();
    const { draft, el, create, cmp, fixture, fake } = ctx;
    await draft('race:human', 'class:fighter', 4);
    cmp.picks.pickChoice({
      choice: cmp.server.choiceGroups()[0].choices[0],
      optionKeys: ['dueling'],
    });
    await pickStrength(ctx);

    const asked = fake.previews.at(-1)!;
    expect(asked.increasePicks).toEqual([{ choiceKey: 'feature:asi-4', options: ['ability:str'] }]);
    expect(asked.full.extraAbilityBonuses.str).toBe(0);
    expect(create().getAttribute('aria-disabled')).toBe('false');
    expect(el.querySelector('#choices-missing')).toBeNull();

    create().click();
    await wait(0);
    await settle(fixture);
    expect(fake.created[0].full?.extraAbilityBonuses.str).toBe(2);
  });

  it('drops the pick when the level no longer gives it', async () => {
    const ctx = await render();
    const { draft, cmp } = ctx;
    await draft('race:human', 'class:fighter', 4);
    await pickStrength(ctx);
    expect(cmp.picks.increasePicks().size).toBe(1);

    await draft('race:human', 'class:fighter', 3);

    expect(cmp.picks.increasePicks().size).toBe(0);
    expect(ctx.el.querySelector('app-ability-increases .block')).toBeNull();
  });

  /** "+n" the block shows on Força ("10 → 12"), and what a save writes on it. */
  const shown = (el: HTMLElement) => {
    const n = el.querySelector('app-ability-increases .row__n')?.textContent?.split('→');
    return n?.length === 2 ? Number(n[1]) - Number(n[0]) : 0;
  };

  async function player() {
    const ctx = await render();
    await ctx.draft('race:human', 'class:fighter', 4);
    ctx.cmp.picks.pickChoice({
      choice: ctx.cmp.server.choiceGroups()[0].choices[0],
      optionKeys: ['dueling'],
    });
    await pickStrength(ctx);
    const bonus = async (con: number) => {
      ctx.cmp.fullForm.patchValue({ extraAbilityBonuses: { con } });
      await wait(PAUSE);
      await settle(ctx.fixture);
    };
    const save = async () => {
      ctx.create().click();
      // The save asks the server first: let that answer land before reading what was sent.
      await wait(0);
      await settle(ctx.fixture);
    };
    return { ...ctx, bonus, save };
  }

  it('writes what the block shows when a manual bonus takes one of the points', async () => {
    const { el, bonus, save, fake } = await player();
    await bonus(1);
    expect(shown(el)).toBe(1);

    await save();

    expect(fake.created[0].full?.extraAbilityBonuses).toMatchObject({ str: 1, con: 1 });
  });

  it('writes what the block shows when the manual bonus goes again', async () => {
    const { el, bonus, save, fake } = await player();
    await bonus(1);
    await bonus(0);
    expect(shown(el)).toBe(2);

    await save();

    expect(fake.created[0].full?.extraAbilityBonuses).toMatchObject({ str: 2, con: 0 });
  });

  it('drops "+1 em duas" when one point is left to choose', async () => {
    const { el, cmp, bonus, fixture } = await player();
    cmp.picks.pickIncrease({
      choiceKey: 'feature:asi-4',
      options: ['ability:str', 'ability:con'],
    });
    await wait(PAUSE);
    await settle(fixture);

    await bonus(1);

    expect(cmp.picks.increasePicks().size).toBe(0);
    expect(el.querySelector('app-ability-increases .block')?.textContent).toContain(
      'Falta escolher',
    );
  });

  it('asks about the form it saves before it saves it, inside the pause', async () => {
    const { cmp, save, fake, el } = await player();
    cmp.fullForm.patchValue({ level: 3 });

    await save();

    // The level took the pick with it: the person is told before anything is saved.
    expect(fake.created).toEqual([]);
    expect(el.querySelector('.editor__notice[role="alert"]')?.textContent).toContain(
      'O incremento mudou e nada foi salvo',
    );
    await save();

    expect(fake.previews.at(-1)?.full.level).toBe(3);
    expect(fake.created[0].full?.extraAbilityBonuses.str).toBe(0);
  });

  it('saves nothing when that question fails, says so, and saves on the next try', async () => {
    const { cmp, el, save, fake, fixture } = await player();
    const real = fake.previewChoices.bind(fake);
    fake.previewChoices = () => Promise.reject(new Error('offline'));
    // The draft changed since the answer on screen, so the save has to ask.
    cmp.fullForm.patchValue({ name: 'Outro' });

    await save();
    await settle(fixture);

    expect(fake.created).toEqual([]);
    expect(el.querySelector('.editor__notice[role="alert"]')?.textContent).toContain(
      'Não deu para conferir o incremento. Nada foi salvo',
    );

    fake.previewChoices = real;
    await save();
    await settle(fixture);
    expect(fake.created[0].full?.extraAbilityBonuses.str).toBe(2);
  });

  /** A rogue of level 4 (no other choice) on a quiet page: the server answered all there is to ask. */
  async function quietRogue() {
    const ctx = await render();
    await ctx.draft('race:human', 'class:rogue', 4);
    await wait(PAUSE);
    ctx.tab('Habilidades')!.click();
    await settle(ctx.fixture);
    const tick = async (name: string) => {
      ctx.el
        .querySelector<HTMLInputElement>(`app-ability-increases input[aria-label^="${name}"]`)!
        .click();
      await settle(ctx.fixture);
    };
    /** The server answers everything asked of it, one after another. */
    const release = async () => {
      for (let h = ctx.fake.held.shift(); h; h = ctx.fake.held.shift()) {
        h.resolve(answer(h.input));
        await wait(0);
      }
      await settle(ctx.fixture);
    };
    const tap = async () => {
      ctx.create().click();
      await wait(0);
      await settle(ctx.fixture);
    };
    const rename = async (name: string) => {
      ctx.cmp.fullForm.patchValue({ name });
      await settle(ctx.fixture);
    };
    const bonuses = () => ctx.fake.created[0]?.full?.extraAbilityBonuses;
    const notice = () => ctx.el.querySelector('.editor__notice[role="alert"]')?.textContent ?? '';
    return { ...ctx, tick, release, tap, rename, bonuses, notice };
  }

  it('asks once for a pick made on a quiet page, and frees the button', async () => {
    const { tick, fake, create, fixture } = await quietRogue();
    const asked = fake.previews.length;

    await tick('Força');
    await wait(PAUSE);
    await settle(fixture);

    expect(fake.previews.length).toBe(asked + 1);
    expect(fake.previews.at(-1)?.increasePicks).toEqual([
      { choiceKey: 'feature:rogue-asi-4', options: ['ability:str'] },
    ]);
    expect(create().getAttribute('aria-disabled')).toBe('false');
  });

  it('keeps a pick made while an answer travels', async () => {
    const { tick, rename, release, fake, cmp, fixture } = await quietRogue();
    fake.hold = true;
    await rename('Outro');
    await wait(PAUSE);
    expect(fake.held).toHaveLength(1);

    await tick('Força');
    await release();
    await wait(PAUSE);
    await release();
    await settle(fixture);

    expect(cmp.picks.increasePicks().size).toBe(1);
  });

  it('gives the hit points and the sheet the points of a pick right after it', async () => {
    const { tick, fake, cmp } = await quietRogue();
    fake.hold = true;
    const before = cmp.views.finalConstitution();

    await tick('Constituição');

    expect(cmp.views.finalConstitution()).toBe(before + 2);
    expect(cmp.draft.build().extraAbilityBonuses.con).toBe(2);
  });

  it.each(['in the pause', 'while the question travels', 'as the answer arrives'])(
    'saves what is shown when the pick changes %s',
    async (moment) => {
      const { tick, rename, tap, release, fake, el, bonuses, notice } = await quietRogue();
      await tick('Força');
      await wait(PAUSE);
      fake.hold = true;
      await rename('Outro');

      if (moment === 'in the pause') {
        await tick('Constituição');
        await tap();
      } else if (moment === 'while the question travels') {
        await tap();
        await tick('Constituição');
      } else {
        await tap();
        const travelling = fake.held.shift()!;
        travelling.resolve(answer(travelling.input));
        el.querySelector<HTMLInputElement>(
          'app-ability-increases input[aria-label^="Constituição"]',
        )!.click();
        // The draft that changed under the answer is asked about.
        await wait(0);
      }
      await release();

      if (fake.created.length === 0) {
        expect(notice()).toContain('O incremento mudou e nada foi salvo');
        await tap();
        await release();
      }
      expect(el.querySelector('.row__n--moved')?.closest('.row')?.textContent).toContain(
        'Constituição',
      );
      expect(fake.created).toHaveLength(1);
      expect(bonuses()).toMatchObject({ str: 0, con: 2 });
    },
  );

  it('sends one sheet for two taps', async () => {
    const { tick, rename, release, fake, cmp } = await quietRogue();
    await tick('Força');
    await wait(PAUSE);
    fake.hold = true;
    await rename('Outro');

    void cmp.submitting.submit();
    void cmp.submitting.submit();
    await wait(0);
    expect(fake.held).toHaveLength(1);
    await release();

    expect(fake.created).toHaveLength(1);
  });

  it('validates the form it sends: a name cleared while the question travels', async () => {
    const { tick, rename, tap, release, fake } = await quietRogue();
    await tick('Força');
    await wait(PAUSE);
    fake.hold = true;
    await rename('Outro');

    await tap();
    await rename('');
    await release();
    await tap();
    await release();

    expect(fake.created).toEqual([]);
  });

  it('marks an option the preview refuses as switched off', async () => {
    const { tick, rename, tap, fake, cmp, notice } = await quietRogue();
    await tick('Força');
    await wait(PAUSE);
    fake.previewChoices = () =>
      Promise.reject(
        new ConnectError('off', Code.FailedPrecondition, undefined, [
          {
            desc: CharacterBlockedSchema,
            value: {
              reason: CharacterBlockedReason.SWITCHED_OFF_CONTENT,
              contentKey: 'race:human',
            },
          },
        ]),
      );
    await rename('Outro');

    await tap();

    expect(fake.created).toEqual([]);
    expect(cmp.fullForm.controls.race.getError('switchedOff')).toBeTruthy();
    expect(notice()).not.toContain('Não deu para conferir');
  });

  it('asks nothing more to save a sheet without increase picks', async () => {
    const { draft, fake, create } = await render();
    await draft('race:human', 'class:rogue', 1);
    await wait(PAUSE);
    const asked = fake.previews.length;

    create().click();
    await wait(0);

    expect(fake.previews.length).toBe(asked);
    expect(fake.created).toHaveLength(1);
  });

  it('tells the master and never blocks', async () => {
    viewerIsMaster = true;
    try {
      const { draft, create, el } = await render();
      await draft('race:human', 'class:fighter', 4);

      expect(create().getAttribute('aria-disabled')).toBe('false');
      expect(el.querySelector('.editor__open-increase')?.textContent?.trim()).toBe(
        'O incremento do nível 4 ficou sem escolha: dá para criar assim e completar depois.',
      );
    } finally {
      viewerIsMaster = false;
    }
  });

  it('asks as the maker of a reserved character, so the master gets the block and the note', async () => {
    viewerIsMaster = true;
    try {
      const { draft, el, fake } = await render(true);
      await draft('race:human', 'class:fighter', 4);

      expect(fake.previews.at(-1)?.forPlayer).toBe(true);
      expect(el.querySelector('app-ability-increases .block')).not.toBeNull();
      expect(el.querySelector('.editor__open-increase')?.textContent).toContain(
        'ficou sem escolha',
      );
    } finally {
      viewerIsMaster = false;
    }
  });

  /** The editor over a stored fighter of level 4, whose stored sheet has these increases open. */
  async function edit(openIncreases: readonly string[] | undefined, level = 4) {
    const first = await render();
    await first.draft('race:human', 'class:fighter', level);
    const full = {
      ...first.cmp.draft.build(),
      featureChoiceKeys: ['feature:style-dueling'],
    };
    storedSheet = {
      kind: 'player',
      revision: 1,
      blocked: null,
      sheetLocked: false,
      basic: null,
      full,
    };
    storedOpen = openIncreases;
    TestBed.resetTestingModule();
    vi.useRealTimers();
    const ctx = await render(false, { id: 'camp-1', characterId: 'ch-1' });
    await wait(PAUSE);
    await settle(ctx.fixture);
    const change = async (patch: object) => {
      ctx.cmp.fullForm.patchValue(patch);
      await wait(PAUSE);
      await settle(ctx.fixture);
    };
    return { ...ctx, change };
  }

  describe('on an edit', () => {
    afterEach(() => (storedSheet = null));

    const blocked = (ctx: Awaited<ReturnType<typeof edit>>) =>
      ctx.create().getAttribute('aria-disabled') === 'true';

    it('lets a sheet that had the increase open be renamed, whatever the preview did first', async () => {
      const ctx = await edit(['feature:asi-4']);
      await ctx.change({ name: 'Outro nome' });
      expect(blocked(ctx)).toBe(false);
    });

    it('never blocks when the page does not know what the sheet had open', async () => {
      const ctx = await edit(undefined);
      expect(blocked(ctx)).toBe(false);
    });

    it('blocks an increase that the level it changes to opens', async () => {
      const ctx = await edit([], 3);
      await ctx.change({ level: 4 });
      expect(blocked(ctx)).toBe(true);
    });

    it('asks what the stored sheet had open only when a player needs it', async () => {
      const open = await edit(['feature:asi-4']);
      expect(open.fake.storedAsked).toBe(1);

      TestBed.resetTestingModule();
      vi.useRealTimers();
      const none = await edit([], 3);
      expect(none.fake.storedAsked).toBe(0);

      TestBed.resetTestingModule();
      vi.useRealTimers();
      viewerIsMaster = true;
      try {
        expect((await edit([])).fake.storedAsked).toBe(0);
      } finally {
        viewerIsMaster = false;
      }
    });

    it('counts a class change as a change', async () => {
      const ctx = await edit(['feature:asi-4']);
      await ctx.change({ className: 'class:rogue' });
      expect(blocked(ctx)).toBe(true);
    });

    it('counts a picked increase as not saved, until the pick is taken back', async () => {
      const ctx = await edit(['feature:asi-4']);
      expect(ctx.cmp.draft.unsaved()).toBe(false);

      await pickStrength(ctx);
      expect(ctx.cmp.draft.unsaved()).toBe(true);

      // "+1 em duas" asks for two abilities, so the pick of one is taken back.
      ctx.el.querySelectorAll<HTMLInputElement>('app-ability-increases .mode__input')[1].click();
      await wait(PAUSE);
      await settle(ctx.fixture);
      expect(ctx.cmp.picks.increasePicks().size).toBe(0);
      expect(ctx.cmp.draft.unsaved()).toBe(false);
    });
  });

  it('takes a refusal for a missing increase to "Habilidades" and its block', async () => {
    const ctx = await render();
    const { draft, create, fixture, fake, el, tab } = ctx;
    await draft('race:human', 'class:rogue', 4);
    await pickStrength(ctx);
    fake.createCharacter = () =>
      Promise.reject(
        new ConnectError('missing', Code.FailedPrecondition, undefined, [
          {
            desc: ChoiceRefusalSchema,
            value: {
              reason: ChoiceRefusalReason.CHOICES_MISSING,
              issues: [
                {
                  field: 'sheet.full.extra_ability_bonuses',
                  labelPt: 'Incremento no Valor de Habilidade (Ladino, nível 4)',
                },
              ],
            },
          },
        ]),
      );
    ctx.cmp.picks.increasePicks.set(new Map());
    ctx.cmp.server.choices.stop();
    ctx.cmp.submitting.submit();
    await wait(PAUSE);
    await settle(fixture);

    expect(el.querySelector('.editor__notice[role="alert"]')?.textContent).toContain(
      'Faça-o no passo "Habilidades".',
    );
    expect(tab('Habilidades')?.getAttribute('aria-selected')).toBe('true');
    expect(document.activeElement?.classList.contains('block__title')).toBe(true);
    expect(create()).not.toBeNull();
  });

  it('gives an NPC no block and no note', async () => {
    viewerIsMaster = true;
    try {
      const { draft, el } = await render(false, { id: 'camp-1', kind: 'enemy' });
      await draft('race:human', 'class:fighter', 4);

      expect(el.querySelector('app-ability-increases .block')).toBeNull();
      expect(el.querySelector('.editor__open-increase')?.textContent?.trim()).toBe('');
    } finally {
      viewerIsMaster = false;
    }
  });

  const offline = () => Promise.reject(new Error('offline'));

  it('asks again on a tap when the question about the pick failed, and says so beside the button', async () => {
    const { tick, tap, fake, el, create, fixture, bonuses, notice } = await quietRogue();
    const real = fake.previewChoices.bind(fake);
    fake.previewChoices = offline;
    await tick('Força');
    await wait(PAUSE);
    await settle(fixture);

    expect(sentence(el)).toBe('Não deu para conferir o que falta. Toque para tentar de novo.');
    expect(create().getAttribute('aria-disabled')).toBe('true');

    await tap();
    expect(notice()).toContain('Não deu para conferir o incremento. Nada foi salvo');
    expect(create().disabled).toBe(false);
    expect(fake.created).toEqual([]);

    fake.previewChoices = real;
    await tap();
    expect(bonuses()).toMatchObject({ str: 2 });
  });

  it('decides a tap inside the pause on the answer about the pick, not the one before it', async () => {
    const { tick, tap, bonuses } = await quietRogue();
    await tick('Força');

    await tap();

    expect(bonuses()).toMatchObject({ str: 2 });
  });

  it('lists an invalid field before asking anything, and opens its step', async () => {
    const { tick, tap, fake, cmp, el, tab } = await quietRogue();
    await tick('Força');
    await wait(PAUSE);
    fake.previewChoices = () => Promise.reject(new ConnectError('range', Code.InvalidArgument));
    cmp.fullForm.patchValue({ experiencePoints: -1 });

    await tap();

    const alerts = el.querySelector('.editor__notice[role="alert"]')?.textContent;
    expect(alerts).toContain('Pontos de experiência');
    expect(alerts).not.toContain('Confira os campos da ficha');
    expect(tab('Básico')?.getAttribute('aria-selected')).toBe('true');
    expect(fake.created).toEqual([]);
  });

  it('keeps the wait of a rate limit', async () => {
    const { tick, rename, tap, fake, notice } = await quietRogue();
    await tick('Força');
    await wait(PAUSE);
    fake.previewChoices = () =>
      Promise.reject(
        new ConnectError('slow down', Code.Unavailable, new Headers({ 'Retry-After': '3' })),
      );
    await rename('Outro');

    await tap();

    expect(notice()).toContain('Espere 3 segundos');
    expect(notice()).not.toContain('Não deu para conferir');
  });

  it('saves when the person lowers the level below the increase while the save waits', async () => {
    const { tick, rename, tap, release, fake, cmp, bonuses, notice } = await quietRogue();
    await tick('Força');
    await wait(PAUSE);
    fake.hold = true;
    await rename('Outro');

    await tap();
    cmp.fullForm.patchValue({ level: 3 });
    await release();

    // (The notice may hold the fake router's refusal to navigate after the create.)
    expect(notice()).not.toContain('O incremento mudou');
    expect(bonuses()).toMatchObject({ str: 0 });
  });

  it('names the increase that went, without a jump, when the level was lowered before the tap', async () => {
    const { tick, tap, fake, cmp, tab, fixture, notice } = await quietRogue();
    await tick('Força');
    await wait(PAUSE);
    tab('Básico')!.click();
    await settle(fixture);
    cmp.fullForm.patchValue({ level: 3 });

    await tap();

    expect(fake.created).toEqual([]);
    expect(notice()).toContain('a ficha não dá mais o incremento do nível 4');
    expect(notice()).not.toContain('Confira o passo');
    expect(tab('Básico')?.getAttribute('aria-selected')).toBe('true');
  });

  it('leads to the increase of another class chosen just before the tap', async () => {
    const { tick, tap, fake, cmp, el, fixture, notice } = await quietRogue();
    await tick('Força');
    await wait(PAUSE);
    cmp.fullForm.patchValue({ className: 'class:fighter' });
    await settle(fixture);

    await tap();

    expect(fake.created).toEqual([]);
    expect(notice()).toContain('Confira o passo "Habilidades"');
    expect(notice()).not.toContain('não dá mais');
    expect(el.querySelector('app-ability-increases .block')?.contains(document.activeElement)).toBe(
      true,
    );
  });

  it('says what is missing again once a tap has checked it after a failure', async () => {
    const { tap, rename, fake, el, fixture } = await quietRogue();
    const missing = sentence(el);
    const real = fake.previewChoices.bind(fake);
    fake.previewChoices = offline;
    await rename('Outro');
    await wait(PAUSE);
    await settle(fixture);
    expect(sentence(el)).toContain('Não deu para conferir');

    fake.previewChoices = real;
    await tap();

    expect(sentence(el)).toBe(missing);
  });
});
