import { CuttingWordsClient } from '../../core/characters/cutting-words';
import { Injectable } from '@angular/core';
import { ComponentFixture, TestBed } from '@angular/core/testing';
import { FormBuilder } from '@angular/forms';
import { ActivatedRoute, convertToParamMap, provideRouter, Router } from '@angular/router';
import { Code, ConnectError } from '@connectrpc/connect';
import { BehaviorSubject, of } from 'rxjs';

import { create } from '@bufbuild/protobuf';

import {
  AbilityScoresRefusalReason,
  AbilityScoresRefusalSchema,
  CharacterBlockedReason,
  CharacterBlockedSchema,
  LevelUpRefusalReason,
  LevelUpRefusalSchema,
} from '../../../gen/meurpg/characters/v1/characters_pb';
import { fakeContentWatcher } from '../../core/content/content-testing';
import { GalleryClient } from '../../core/images/gallery-client';
import { galleryImage, galleryUsage } from '../../core/images/gallery-testing';
import type { SpellDetailsVm } from '../../shared/spell-details/spell-details.types';
import type { FullForm } from './full-form';
import { CharacterEditor } from './character-editor';
import { AuthService } from '../../core/auth/auth.service';
import { fakeSession, stubAssign } from '../../shared/leave-question/sign-out-testing';
import { createAttackGroup } from './npc-short-form/basic-form';
import {
  AbilityRollsVm,
  AbilityTableVm,
  CharacterEditorSource,
  CharacterForEdit,
  CharacterPreviewVm,
  ChoicesPreviewVm,
  CreateCharacterInput,
  PreviewCharacterInput,
  RulesCatalogVm,
  UpdateCharacterInput,
} from './character-editor.types';
import { nextTurn } from '../../../test-settle';

const STORED_ROLLS: AbilityRollsVm = {
  sets: [
    { dice: [6, 5, 5, 2], total: 16 },
    { dice: [5, 5, 4, 1], total: 14 },
    { dice: [5, 4, 4, 3], total: 13 },
    { dice: [4, 4, 4, 2], total: 12 },
    { dice: [4, 3, 3, 2], total: 10 },
    { dice: [3, 3, 2, 1], total: 8 },
  ],
  typed: false,
  rolledAt: new Date('2026-10-05T20:14:00'),
};

@Injectable()
class FakeCharacterEditorSource {
  loadCatalogFn: (campaignId: string) => Promise<RulesCatalogVm> = () => Promise.resolve(catalog());
  loadCharacterForEditFn: (campaignId: string, characterId: string) => Promise<CharacterForEdit> =
    () => Promise.reject(new Error('not stubbed'));
  previewCharacterCalls: PreviewCharacterInput[] = [];
  previewCharacterFn: (input: PreviewCharacterInput) => Promise<CharacterPreviewVm> = () =>
    Promise.reject(new Error('not stubbed'));
  previewCharacter(input: PreviewCharacterInput): Promise<CharacterPreviewVm> {
    this.previewCharacterCalls.push(input);
    return this.previewCharacterFn(input);
  }
  /** `PreviewChoices`: a draft that asks nothing, unless a spec says otherwise. */
  previewChoicesCalls: PreviewCharacterInput[] = [];
  previewChoicesFn: (input: PreviewCharacterInput) => Promise<ChoicesPreviewVm> = () =>
    Promise.resolve({
      groups: [],
      done: 0,
      total: 0,
      notOffered: [],
      spellSources: [],
      skillsAllowed: null,
      expertiseAllowed: null,
    });
  previewChoices(input: PreviewCharacterInput): Promise<ChoicesPreviewVm> {
    this.previewChoicesCalls.push(input);
    return this.previewChoicesFn(input);
  }
  createCharacterCalls: CreateCharacterInput[] = [];
  createCharacterFn: (input: CreateCharacterInput) => Promise<{ characterId: string }> = () =>
    Promise.resolve({ characterId: 'new-char' });
  updateCharacterCalls: UpdateCharacterInput[] = [];
  updateCharacterFn: (input: UpdateCharacterInput) => Promise<{ revision: number }> = () =>
    Promise.resolve({ revision: 2 });

  /** The table's ways of making scores: `null` is the master's free editor (and every spec written before the rules). */
  abilityTable: AbilityTableVm | null = null;
  loadAbilityTableCalls: string[] = [];
  loadAbilityTable(campaignId: string): Promise<AbilityTableVm | null> {
    this.loadAbilityTableCalls.push(campaignId);
    return Promise.resolve(this.abilityTable);
  }
  rollCalls: (readonly (readonly number[])[] | undefined)[] = [];
  rollFn: (typed?: readonly (readonly number[])[]) => Promise<AbilityRollsVm> = () =>
    Promise.resolve(STORED_ROLLS);
  rollAbilityScores(
    _campaignId: string,
    typed?: readonly (readonly number[])[],
  ): Promise<AbilityRollsVm> {
    this.rollCalls.push(typed);
    return this.rollFn(typed);
  }

  loadCatalog(campaignId: string): Promise<RulesCatalogVm> {
    return this.loadCatalogFn(campaignId);
  }
  loadSpellDetailsCalls: string[] = [];
  loadSpellDetailsFn: (spellKey: string) => Promise<SpellDetailsVm> = (key) =>
    Promise.resolve(knockDetails(key));
  loadSpellDetails(_campaignId: string, spellKey: string): Promise<SpellDetailsVm> {
    this.loadSpellDetailsCalls.push(spellKey);
    return this.loadSpellDetailsFn(spellKey);
  }
  loadCharacterForEdit(campaignId: string, characterId: string): Promise<CharacterForEdit> {
    return this.loadCharacterForEditFn(campaignId, characterId);
  }
  createCharacter(input: CreateCharacterInput): Promise<{ characterId: string }> {
    this.createCharacterCalls.push(input);
    return this.createCharacterFn(input);
  }
  updateCharacter(input: UpdateCharacterInput): Promise<{ revision: number }> {
    this.updateCharacterCalls.push(input);
    return this.updateCharacterFn(input);
  }
}

function knockDetails(key: string): SpellDetailsVm {
  return {
    key,
    namePt: 'Arrombar',
    nameEn: 'Knock',
    level: 2,
    schoolNamePt: 'Transmutação',
    ritual: false,
    concentration: false,
    castingTime: { amount: 1, unit: 'action', trigger: '', raw: '1 action' },
    range: { kind: 'ranged', distanceFt: 60, raw: '60 feet' },
    components: { verbal: true, somatic: false, material: false, materialText: '' },
    duration: {
      kind: 'instantaneous',
      amount: 0,
      unit: '',
      upTo: false,
      concentration: false,
      raw: 'Instantaneous',
    },
    description: ['Choose an object that you can see within range.'],
    higherLevel: [],
  };
}

const SRD = { fromTable: false, archived: false, off: false };

function catalog(): RulesCatalogVm {
  return {
    races: [
      {
        key: 'race:gnome',
        namePt: 'Gnomo',
        constitutionBonus: 0,
        choiceBonuses: [],
        fromTable: false,
        archived: false,
        off: false,
        subraces: [
          { key: 'subrace:rock-gnome', namePt: 'Gnomo da Rocha', constitutionBonus: 1, ...SRD },
        ],
      },
    ],
    classes: [
      {
        key: 'class:wizard',
        namePt: 'Mago',
        hitDie: 6,
        isCaster: true,
        ...SRD,
        skillChoose: 2,
        savingThrows: ['int', 'wis'],
        spellListClassKey: 'class:wizard',
        preparation: 'spellbook',
        subclasses: [
          {
            key: 'subclass:evocation',
            namePt: 'Evocação',
            casting: null,
            alwaysPrepared: [],
            ...SRD,
          },
        ],
        subclassLevel: 2,
        spellcastingFirstLevel: 1,
        // Levels 1-5: circles 1, 1, 2, 2, 3.
        maxSpellLevelByLevel: [1, 1, 2, 2, 3, 3, 4, 4, 5, 5, 6, 6, 7, 7, 8, 8, 9, 9, 9, 9],
      },
      {
        key: 'class:paladin',
        namePt: 'Paladino',
        hitDie: 10,
        isCaster: true,
        ...SRD,
        skillChoose: 2,
        savingThrows: ['wis', 'cha'],
        spellListClassKey: 'class:paladin',
        preparation: 'prepared',
        subclasses: [
          {
            key: 'subclass:devotion',
            namePt: 'Devoção',
            casting: null,
            alwaysPrepared: [],
            ...SRD,
          },
        ],
        subclassLevel: 3,
        spellcastingFirstLevel: 2,
        // No leveled spells at level 1.
        maxSpellLevelByLevel: [0, 1, 1, 1, 2, 2, 2, 2, 3, 3, 3, 3, 4, 4, 4, 4, 5, 5, 5, 5],
      },
    ],
    backgrounds: [{ key: 'background:acolyte', namePt: 'Acólito', equipmentPt: '', ...SRD }],
    skills: [
      { key: 'skill:arcana', namePt: 'Arcanismo', ability: 'int' },
      { key: 'skill:history', namePt: 'História', ability: 'int' },
    ],
    armor: [{ key: 'equipment:leather-armor', namePt: 'Armadura de Couro' }],
    weapons: [
      {
        key: 'equipment:quarterstaff',
        namePt: 'Bordão',
        fromTable: false,
        archived: false,
        off: false,
        category: 'simple',
        damage: '1d6',
      },
      {
        key: 'equipment:dagger',
        namePt: 'Adaga',
        fromTable: false,
        archived: false,
        off: false,
        category: 'simple',
        damage: '1d4',
      },
    ],
    spells: [
      {
        key: 'spell:fire-bolt',
        namePt: 'Raio de Fogo',
        level: 0,
        classKeys: ['class:wizard'],
        fromTable: false,
        archived: false,
        off: false,
      },
      {
        key: 'spell:ray-of-frost',
        namePt: 'Raio de Gelo',
        level: 0,
        classKeys: ['class:wizard'],
        fromTable: false,
        archived: false,
        off: false,
      },
      {
        key: 'spell:magic-missile',
        namePt: 'Mísseis Mágicos',
        level: 1,
        classKeys: ['class:wizard'],
        fromTable: false,
        archived: false,
        off: false,
      },
      {
        key: 'spell:shield',
        namePt: 'Escudo Arcano',
        level: 1,
        classKeys: ['class:wizard'],
        fromTable: false,
        archived: false,
        off: false,
      },
      {
        key: 'spell:fireball',
        namePt: 'Bola de Fogo',
        level: 3,
        classKeys: ['class:wizard'],
        fromTable: false,
        archived: false,
        off: false,
      },
      {
        key: 'spell:bless',
        namePt: 'Bênção',
        level: 1,
        classKeys: ['class:paladin'],
        fromTable: false,
        archived: false,
        off: false,
      },
      // Not on the Wizard's list — proves the picker filters by class.
      {
        key: 'spell:cure-wounds',
        namePt: 'Curar Ferimentos',
        level: 1,
        classKeys: ['class:cleric'],
        fromTable: false,
        archived: false,
        off: false,
      },
    ],
    viewerIsMaster: false,
    toolsAndLanguages: [
      { key: 'proficiency:thieves-tools', namePt: 'Ferramentas de ladrão', kind: 'tool' },
      { key: 'language:elvish', namePt: 'Élfico', kind: 'language' },
      { key: 'language:dwarvish', namePt: 'Anão', kind: 'language' },
    ],
    // The SRD's ND to XP table, in the server's order (first rows are enough).
    challengeRatings: [
      { rating: '0', xp: 10 },
      { rating: '1/8', xp: 25 },
      { rating: '1/4', xp: 50 },
      { rating: '1/2', xp: 100 },
      { rating: '1', xp: 200 },
      { rating: '2', xp: 450 },
    ],
  };
}

function routeParams(params: Record<string, string>, data: Record<string, unknown> = {}) {
  return { paramMap: of(convertToParamMap(params)), snapshot: { data } };
}

/** Opens a step by its tab, like a click. A step's content is built the first time it opens (EditorStepper), so a
 * spec that reads a step other than "Básico" opens it first. */
async function openStep(fixture: ComponentFixture<CharacterEditor>, label: string): Promise<void> {
  const tab = Array.from(
    (fixture.nativeElement as HTMLElement).querySelectorAll<HTMLElement>('[role="tab"]'),
  ).find((t) => t.textContent?.includes(label));
  if (!tab) {
    throw new Error(`no step "${label}"`);
  }
  tab.click();
  fixture.detectChanges();
  await fixture.whenStable();
  fixture.detectChanges();
}

describe('CharacterEditor', () => {
  let fake: FakeCharacterEditorSource;

  function configure(params: Record<string, string>, data: Record<string, unknown> = {}): void {
    TestBed.configureTestingModule({
      imports: [CharacterEditor],
      providers: [
        provideRouter([]),
        { provide: CharacterEditorSource, useClass: FakeCharacterEditorSource },
        { provide: ActivatedRoute, useValue: routeParams(params, data) },
      ],
    });
    fake = TestBed.inject(CharacterEditorSource) as unknown as FakeCharacterEditorSource;
  }

  async function render(): Promise<{
    fixture: ComponentFixture<CharacterEditor>;
    el: HTMLElement;
  }> {
    const fixture = TestBed.createComponent(CharacterEditor);
    fixture.detectChanges();
    await nextTurn();
    await fixture.whenStable();
    fixture.detectChanges();
    return { fixture, el: fixture.nativeElement as HTMLElement };
  }

  // The first render of the editor in a cold test worker (Material, the stepper, the form) costs seconds and would land
  // on whichever test runs first, on a loaded machine past its timeout: render once here, outside any test.
  beforeAll(async () => {
    configure({ id: 'camp-warm-up' });
    await render();
    TestBed.resetTestingModule();
  });

  it('builds the create-character request from the form and the selected skills', async () => {
    configure({ id: 'camp-1' });
    const { fixture } = await render();
    // eslint-disable-next-line @typescript-eslint/no-explicit-any
    const cmp = fixture.componentInstance as any;

    cmp.fullForm.patchValue({
      name: 'Pensantus',
      race: 'race:gnome',
      subrace: 'subrace:rock-gnome',
      className: 'class:wizard',
      subclassName: 'subclass:evocation',
      level: 3,
      background: 'background:acolyte',
      equipmentText: 'Grimório\nAdaga',
    });
    cmp.picks.selectedSkills.set(new Set(['skill:arcana', 'skill:history']));
    cmp.spellPicks.cantrips.set(new Set(['spell:fire-bolt', 'spell:ray-of-frost']));

    await cmp.submitting.submit();

    expect(fake.createCharacterCalls.length).toBe(1);
    const req = fake.createCharacterCalls[0];
    expect(req.campaignId).toBe('camp-1');
    expect(req.kind).toBe('player');
    expect(req.full?.name).toBe('Pensantus');
    expect(req.full?.race).toBe('race:gnome');
    expect(req.full?.level).toBe(3);
    expect(req.full?.skillProficiencies.sort()).toEqual(['skill:arcana', 'skill:history']);
    // Content keys, never the typed name — the whole point of the picker.
    expect(req.full?.cantrips.sort()).toEqual(['spell:fire-bolt', 'spell:ray-of-frost']);
    expect(req.full?.equipmentText).toBe('Grimório\nAdaga');
    expect(req.basic).toBeNull();
  });

  it('enforces ability scores between 1 and 30', async () => {
    configure({ id: 'camp-1' });
    const { fixture } = await render();
    // eslint-disable-next-line @typescript-eslint/no-explicit-any
    const cmp = fixture.componentInstance as any;

    cmp.fullForm.get('abilities.str')?.setValue(31);
    expect(cmp.fullForm.get('abilities.str')?.invalid).toBe(true);

    cmp.fullForm.get('abilities.str')?.setValue(0);
    expect(cmp.fullForm.get('abilities.str')?.invalid).toBe(true);

    cmp.fullForm.get('abilities.str')?.setValue(18);
    expect(cmp.fullForm.get('abilities.str')?.invalid).toBe(false);
  });

  it("shows only the spell lists that match the class's preparation style", async () => {
    configure({ id: 'camp-1' });
    const { fixture, el } = await render();
    // eslint-disable-next-line @typescript-eslint/no-explicit-any
    const cmp = fixture.componentInstance as any;

    // The fixture's only class is a "spellbook" caster (Wizard): both
    // "Magias conhecidas" and "Magias preparadas" show, alongside "Truques".
    cmp.fullForm.patchValue({ className: 'class:wizard' });
    fixture.detectChanges();
    await openStep(fixture, 'Magias');

    expect(el.textContent).toContain('Truques');
    expect(el.textContent).toContain('Magias conhecidas');
    expect(el.textContent).toContain('Magias preparadas');
  });

  it("offers a wizard only the spellbook's spells to prepare (SRD 5.1)", async () => {
    configure({ id: 'camp-1' });
    const { fixture } = await render();
    // eslint-disable-next-line @typescript-eslint/no-explicit-any
    const cmp = fixture.componentInstance as any;
    cmp.fullForm.patchValue({ className: 'class:wizard', level: 5 });
    fixture.detectChanges();
    const offered = () =>
      cmp.views
        .sectionViews()[0]
        .prepared.all.map((s: { key: string }) => s.key)
        .sort();

    expect(offered()).toEqual([]);
    cmp.spellPicks.toggleKnown('spell:shield');
    cmp.spellPicks.toggleKnown('spell:magic-missile');
    expect(offered()).toEqual(['spell:magic-missile', 'spell:shield']);
    cmp.spellPicks.togglePrepared('spell:shield');
    // Taking a spell out of the book also unprepares it.
    cmp.spellPicks.toggleKnown('spell:shield');
    expect(cmp.spellPicks.prepared().has('spell:shield')).toBe(false);
    expect(offered()).toEqual(['spell:magic-missile']);
  });

  it('never lets a person type a content key — no free-text input for spells, weapons or armor', async () => {
    configure({ id: 'camp-1' });
    const { fixture, el } = await render();
    // eslint-disable-next-line @typescript-eslint/no-explicit-any
    const cmp = fixture.componentInstance as any;

    cmp.fullForm.patchValue({ className: 'class:wizard' });
    fixture.detectChanges();
    await openStep(fixture, 'Equipamento');

    // Every remaining <textarea> is one of the genuinely free-text fields;
    // none carries a content-key control name.
    const textareas = Array.from(el.querySelectorAll('textarea')).map((t) =>
      t.getAttribute('formcontrolname'),
    );
    expect(textareas).not.toContain('cantripsText');
    expect(textareas).not.toContain('spellsKnownText');
    expect(textareas).not.toContain('spellsPreparedText');
    expect(textareas).not.toContain('weaponsText');
    expect(textareas.sort()).toEqual(
      ['customFeaturesText', 'equipmentText', 'languagesText', 'toolProficienciesText'].sort(),
    );
    // Armor is a select, not a free-text input.
    expect(el.querySelector('input[formcontrolname="armor"]')).toBeNull();
  });

  it('says in the free language and tool fields that the picks of the race and background are in "Escolhas"', async () => {
    configure({ id: 'camp-1' });
    const { fixture, el } = await render();
    fixture.componentInstance['fullForm'].patchValue({ className: 'class:wizard' });
    fixture.detectChanges();
    await openStep(fixture, 'Equipamento');

    const hintOf = (control: string) =>
      el
        .querySelector(`textarea[formcontrolname="${control}"]`)
        ?.closest('mat-form-field')
        ?.querySelector('mat-hint')
        ?.textContent?.replace(/\s+/g, ' ')
        .trim();
    expect(hintOf('languagesText')).toBe(
      'Um por linha: os que o mestre acrescenta. Os que a raça e o antecedente deixam escolher ficam no passo "Escolhas".',
    );
    expect(hintOf('toolProficienciesText')).toBe(
      'Uma por linha: as que o mestre acrescenta. As que a raça ou o antecedente deixam escolher ficam no passo "Escolhas".',
    );
  });

  it("filters cantrips and spells to the chosen class's list", async () => {
    configure({ id: 'camp-1' });
    const { fixture } = await render();
    // eslint-disable-next-line @typescript-eslint/no-explicit-any
    const cmp = fixture.componentInstance as any;

    cmp.fullForm.patchValue({ className: 'class:wizard' });

    const cantripKeys = cmp.views.availableCantrips().map((s: { key: string }) => s.key);
    expect(cantripKeys.sort()).toEqual(['spell:fire-bolt', 'spell:ray-of-frost']);

    const spellKeys = cmp.views.availableSpells().map((s: { key: string }) => s.key);
    // The Cleric-only spell never shows for a Wizard.
    expect(spellKeys.sort()).toEqual(['spell:fireball', 'spell:magic-missile', 'spell:shield']);
  });

  it('the search box narrows the spell picker by Portuguese name', async () => {
    configure({ id: 'camp-1' });
    const { fixture } = await render();
    // eslint-disable-next-line @typescript-eslint/no-explicit-any
    const cmp = fixture.componentInstance as any;

    cmp.fullForm.patchValue({ className: 'class:wizard' });
    cmp.setSpellFilter(0, 'cantrips', 'gelo');

    expect(cmp.views.sectionViews()[0].cantrips.shown.map((s: { key: string }) => s.key)).toEqual([
      'spell:ray-of-frost',
    ]);
  });

  describe('the subclass', () => {
    it('is shut below the level the class chooses it at and opens when the level is raised, so the level goes in before the subclass', async () => {
      configure({ id: 'camp-1' });
      const { fixture } = await render();
      // eslint-disable-next-line @typescript-eslint/no-explicit-any
      const cmp = fixture.componentInstance as any;
      cmp.fullForm.patchValue({ className: 'class:wizard', level: 1 });
      fixture.detectChanges();
      expect(cmp.fullForm.controls.subclassName.disabled).toBe(true);
      cmp.fullForm.patchValue({ level: 2 });
      fixture.detectChanges();
      expect(cmp.fullForm.controls.subclassName.enabled).toBe(true);
      // Once chosen it stays open (and sent) even if the level is lowered again; creating without opening any other step works.
      cmp.fullForm.patchValue({
        subclassName: 'subclass:evocation',
        name: 'Lia',
        race: 'race:gnome',
        background: 'background:acolyte',
      });
      cmp.fullForm.patchValue({ level: 1 });
      fixture.detectChanges();
      expect(cmp.fullForm.controls.subclassName.enabled).toBe(true);
      await cmp.submitting.submit();
      expect(fake.createCharacterCalls[0].full?.subclassName).toBe('subclass:evocation');
    });

    it('offers "Nenhuma" and saves the subclass unset when it is picked', async () => {
      configure({ id: 'camp-1' });
      const { fixture } = await render();
      // eslint-disable-next-line @typescript-eslint/no-explicit-any
      const cmp = fixture.componentInstance as any;

      cmp.fullForm.patchValue({
        name: 'Pensantus',
        race: 'race:gnome',
        className: 'class:wizard',
        subclassName: 'subclass:evocation',
        level: 2,
        background: 'background:acolyte',
      });
      // "Nenhuma" is the option whose value is ''.
      cmp.fullForm.patchValue({ subclassName: '' });
      await cmp.submitting.submit();

      expect(fake.createCharacterCalls[0].full?.subclassName).toBe('');
    });

    it('lists "Nenhuma" first in the select', async () => {
      configure({ id: 'camp-1' });
      const { fixture, el } = await render();
      // eslint-disable-next-line @typescript-eslint/no-explicit-any
      const cmp = fixture.componentInstance as any;
      // The wizard chooses the subclass at level 2: below it the field is shut.
      cmp.fullForm.patchValue({ className: 'class:wizard', level: 2 });
      fixture.detectChanges();

      const select = el.querySelector<HTMLElement>('mat-select[formcontrolname="subclassName"]');
      select?.querySelector<HTMLElement>('.mat-mdc-select-trigger')?.click();
      fixture.detectChanges();
      const options = Array.from(document.querySelectorAll('mat-option')).map((o) =>
        o.textContent?.trim(),
      );
      expect(options[0]).toBe('Nenhuma');
      expect(options).toContain('Evocação');
    });

    it('says at which level the class chooses it, until the level gets there', async () => {
      configure({ id: 'camp-1' });
      const { fixture, el } = await render();
      // eslint-disable-next-line @typescript-eslint/no-explicit-any
      const cmp = fixture.componentInstance as any;

      cmp.fullForm.patchValue({ className: 'class:paladin', level: 1 });
      fixture.detectChanges();
      expect(el.textContent).toContain('O Paladino escolhe a subclasse no nível 3.');

      cmp.fullForm.patchValue({ level: 3 });
      fixture.detectChanges();
      expect(el.textContent).not.toContain('escolhe a subclasse no nível');
    });

    it('clears the subclass when the class changes', async () => {
      configure({ id: 'camp-1' });
      const { fixture } = await render();
      // eslint-disable-next-line @typescript-eslint/no-explicit-any
      const cmp = fixture.componentInstance as any;

      cmp.fullForm.patchValue({
        className: 'class:wizard',
        subclassName: 'subclass:evocation',
        customSubclassName: 'Outra',
      });
      cmp.fullForm.patchValue({ className: 'class:paladin' });
      cmp.onClassChange();

      expect(cmp.fullForm.value.subclassName).toBe('');
      expect(cmp.fullForm.value.customSubclassName).toBe('');
    });
  });

  describe('the spell lists by level', () => {
    const keys = (list: { key: string }[]) => list.map((s) => s.key);

    it('lists only the spells up to the highest circle of the level, circle then name', async () => {
      configure({ id: 'camp-1' });
      const { fixture } = await render();
      // eslint-disable-next-line @typescript-eslint/no-explicit-any
      const cmp = fixture.componentInstance as any;

      cmp.fullForm.patchValue({ className: 'class:wizard', level: 1 });
      expect(keys(cmp.views.sectionViews()[0].known.shown)).toEqual([
        'spell:shield',
        'spell:magic-missile',
      ]);
      // Cantrips are not gated by level, and sort by name.
      expect(keys(cmp.views.sectionViews()[0].cantrips.shown)).toEqual([
        'spell:fire-bolt',
        'spell:ray-of-frost',
      ]);

      cmp.fullForm.patchValue({ level: 5 });
      // The wizard prepares from the spellbook: nothing to prepare until spells are in the book.
      expect(keys(cmp.views.sectionViews()[0].prepared.shown)).toEqual([]);
      cmp.spellPicks.known.set(new Set(['spell:shield', 'spell:magic-missile', 'spell:fireball']));
      expect(keys(cmp.views.sectionViews()[0].prepared.shown)).toEqual([
        'spell:shield',
        'spell:magic-missile',
        'spell:fireball',
      ]);
    });

    it('keeps a selected spell above the limit, last and marked, so it can be unchecked', async () => {
      configure({ id: 'camp-1' });
      const { fixture, el } = await render();
      // eslint-disable-next-line @typescript-eslint/no-explicit-any
      const cmp = fixture.componentInstance as any;

      cmp.fullForm.patchValue({ className: 'class:wizard', level: 5 });
      cmp.spellPicks.known.set(new Set(['spell:fireball']));
      cmp.fullForm.patchValue({ level: 1 });
      fixture.detectChanges();
      await fixture.whenStable();
      fixture.detectChanges();
      await openStep(fixture, 'Magias');

      expect(keys(cmp.views.sectionViews()[0].known.shown)).toEqual([
        'spell:shield',
        'spell:magic-missile',
        'spell:fireball',
      ]);
      // Not selected there, so the prepared list still hides it.
      expect(keys(cmp.views.sectionViews()[0].prepared.shown)).not.toContain('spell:fireball');
      expect(el.textContent).toContain('Bola de Fogo (3º nível, acima do nível)');
    });

    it('replaces the leveled lists with one line for a class that starts casting later', async () => {
      configure({ id: 'camp-1' });
      const { fixture, el } = await render();
      // eslint-disable-next-line @typescript-eslint/no-explicit-any
      const cmp = fixture.componentInstance as any;

      cmp.fullForm.patchValue({ className: 'class:paladin', level: 1 });
      fixture.detectChanges();
      await openStep(fixture, 'Magias');
      expect(el.textContent).toContain('O Paladino conjura magias a partir do nível 2.');
      expect(el.textContent).not.toContain('Magias preparadas');
      // The Paladin's list has no cantrips: no empty "Truques" box.
      expect(el.textContent).not.toContain('Truques');
      // A cantrip already on the sheet (say the class changed) keeps the
      // picker, so the player can still uncheck it.
      cmp.spellPicks.toggleCantrip('spell:fire-bolt');
      fixture.detectChanges();
      expect(el.textContent).toContain('Truques');
      cmp.spellPicks.toggleCantrip('spell:fire-bolt');
      fixture.detectChanges();
      expect(el.textContent).not.toContain('Truques');

      cmp.fullForm.patchValue({ level: 2 });
      fixture.detectChanges();
      expect(el.textContent).not.toContain('conjura magias a partir do nível');
      expect(el.textContent).toContain('Magias preparadas');
    });
  });

  describe('the spell limits of the class', () => {
    const PAUSE = 300;
    afterEach(() => vi.useRealTimers());

    async function openSpells(limits: {
      cantripsKnown: number;
      spellsKnown: number;
      preparedMax: number;
    }) {
      configure({ id: 'camp-1' });
      fake.previewCharacterFn = () =>
        Promise.resolve({
          hitPointsMax: 10,
          hitPointsFromEffects: 0,
          spellcasting: [{ classKey: 'class:wizard', ...limits }],
        });
      const view = await render();
      // eslint-disable-next-line @typescript-eslint/no-explicit-any
      const cmp = view.fixture.componentInstance as any;
      vi.useFakeTimers();
      cmp.fullForm.patchValue({ race: 'race:gnome', className: 'class:wizard', level: 5 });
      view.fixture.detectChanges();
      await openStep(view.fixture, 'Magias');
      await vi.advanceTimersByTimeAsync(PAUSE);
      view.fixture.detectChanges();
      return { ...view, cmp };
    }
    const chosenLines = (el: HTMLElement) =>
      Array.from(el.querySelectorAll('.picker__chosen')).map((n) => n.textContent?.trim());

    it('counts the cantrips and the prepared spells against the numbers the server derives', async () => {
      const { el, cmp, fixture } = await openSpells({
        cantripsKnown: 4,
        spellsKnown: 0,
        preparedMax: 7,
      });

      expect(chosenLines(el)).toContain('0 de 4 truques escolhidos');
      expect(chosenLines(el)).toContain('0 de 7 magias escolhidas');
      cmp.spellPicks.toggleCantrip('spell:fire-bolt');
      cmp.spellPicks.togglePrepared('spell:shield');
      fixture.detectChanges();
      expect(chosenLines(el)).toContain('1 de 4 truques escolhidos: Raio de Fogo');
      expect(chosenLines(el)).toContain('1 de 7 magias escolhidas: Escudo Arcano');
    });

    it('warns "Prepare até N" while a preparing class has fewer spells than it takes, and stops at the limit', async () => {
      const { el, cmp, fixture } = await openSpells({
        cantripsKnown: 2,
        spellsKnown: 0,
        preparedMax: 2,
      });
      const warning = () => el.querySelector('.picker__warn')?.textContent?.trim();

      expect(warning()).toBe('Prepare até 2');
      cmp.spellPicks.togglePrepared('spell:shield');
      cmp.spellPicks.togglePrepared('spell:magic-missile');
      fixture.detectChanges();
      expect(warning()).toBeUndefined();
    });

    it('puts "Preparadas 7 de 5" in the error style when a saved sheet prepares more than the class takes', async () => {
      const { el, cmp, fixture } = await openSpells({
        cantripsKnown: 2,
        spellsKnown: 0,
        preparedMax: 1,
      });
      cmp.picks.preparedMaxByClass.set({ 'class:wizard': 1 });
      cmp.spellPicks.togglePrepared('spell:shield');
      cmp.spellPicks.togglePrepared('spell:magic-missile');
      fixture.detectChanges();

      expect(el.querySelector('.group-hint--over')?.textContent?.trim()).toBe('Preparadas 2 de 1');
      expect(el.querySelector('.picker__error')?.textContent).toContain('Passou do limite de 1');
    });

    it('shows no limit before the server has answered', async () => {
      configure({ id: 'camp-1' });
      const { fixture, el } = await render();
      // eslint-disable-next-line @typescript-eslint/no-explicit-any
      const cmp = fixture.componentInstance as any;
      cmp.fullForm.patchValue({ race: 'race:gnome', className: 'class:wizard', level: 5 });
      fixture.detectChanges();
      await openStep(fixture, 'Magias');

      expect(chosenLines(el)).toContain('Nenhum truque escolhido');
      expect(el.querySelector('.picker__warn')).toBeNull();
    });
  });

  describe('the skills the sheet sources allow', () => {
    async function openCut() {
      configure({ id: 'camp-1' });
      fake.loadCatalogFn = () => {
        const c = catalog();
        return Promise.resolve({
          ...c,
          skills: [...c.skills, { key: 'skill:stealth', namePt: 'Furtividade', ability: 'dex' }],
        });
      };
      const view = await render();
      // eslint-disable-next-line @typescript-eslint/no-explicit-any
      const cmp = view.fixture.componentInstance as any;
      cmp.fullForm.patchValue({ race: 'race:gnome', className: 'class:wizard' });
      view.fixture.detectChanges();
      await openStep(view.fixture, 'Perícias');
      const names = () =>
        Array.from(view.el.querySelectorAll('app-skill-picker .skill__name')).map((r) =>
          r.textContent?.replace(/\s+/g, ' ').trim(),
        );
      const answer = (skills: { any: boolean; keys: string[] } | null) => {
        cmp.server.choices.answer.set({
          groups: [],
          done: 0,
          total: 0,
          notOffered: [],
          spellSources: [],
          skillsAllowed: skills,
          expertiseAllowed: null,
        });
        view.fixture.detectChanges();
      };
      return { ...view, cmp, names, answer };
    }

    it('offers every skill until the server answers, and when a source takes any', async () => {
      const { names, answer } = await openCut();
      expect(names()).toEqual(['Arcanismo', 'História', 'Furtividade']);
      answer({ any: true, keys: [] });
      expect(names()).toEqual(['Arcanismo', 'História', 'Furtividade']);
    });

    it('cuts the list to the allowed skills and keeps one the sheet holds, so it can be taken off', async () => {
      const { cmp, names, answer, fixture } = await openCut();
      cmp.picks.toggleSkill('skill:stealth');
      answer({ any: false, keys: ['skill:arcana'] });
      expect(names()).toEqual(['Arcanismo', 'Furtividade']);
      cmp.picks.toggleSkill('skill:stealth');
      fixture.detectChanges();
      expect(names()).toEqual(['Arcanismo']);
    });

    it('keeps the row of a skill the sheet held when it was opened after it is taken off, so it can be ticked again', async () => {
      const { cmp, names, answer, fixture, el } = await openCut();
      cmp.picks.toggleSkill('skill:stealth');
      cmp.picks.heldAtOpen.set(new Set(['skill:stealth']));
      cmp.picks.toggleSkill('skill:stealth');
      answer({ any: false, keys: ['skill:arcana'] });
      expect(names()).toEqual(['Arcanismo', 'Furtividade']);
      const box = () =>
        Array.from(el.querySelectorAll<HTMLInputElement>('app-skill-picker .skill__name input'))[1];
      expect(box().checked).toBe(false);
      box().click();
      fixture.detectChanges();
      expect(box().checked).toBe(true);
    });

    it('says nothing of a held skill no list allows: its row reads as its name alone', async () => {
      const { cmp, names, answer } = await openCut();
      cmp.picks.toggleSkill('skill:stealth');
      answer({ any: false, keys: ['skill:arcana'] });
      expect(names()).toEqual(['Arcanismo', 'Furtividade']);
    });

    it("answers the new class's list after a class change, keeps the old picks ticked and lets them be taken off", async () => {
      const { cmp, names, answer, fixture, el } = await openCut();
      answer({ any: false, keys: ['skill:stealth', 'skill:history', 'skill:arcana'] });
      cmp.picks.toggleSkill('skill:stealth');
      cmp.picks.toggleSkill('skill:history');
      fixture.detectChanges();
      cmp.fullForm.patchValue({ className: 'class:wizard' });
      answer({ any: false, keys: ['skill:arcana'] });
      expect(names()).toEqual(['Arcanismo', 'História', 'Furtividade']);
      const boxes = () =>
        Array.from(el.querySelectorAll<HTMLInputElement>('app-skill-picker .skill__name input'));
      expect(boxes().map((b) => b.checked)).toEqual([false, true, true]);
      boxes()[2].click();
      fixture.detectChanges();
      expect(names()).toEqual(['Arcanismo', 'História']);
      expect(boxes().map((b) => b.checked)).toEqual([false, true]);
    });

    it('clears the refusal on the step when a pick, a tool pick or the class, race or background changes', async () => {
      const { cmp, fixture } = await openCut();
      const refuse = () => {
        cmp.saving.pickProblems.set(new Map([['skill:stealth', 'Uma frase do servidor.']]));
        cmp.saving.state.set({ status: 'error', message: 'Veja o passo Perícias.' });
      };
      for (const act of [
        () => cmp.picks.toggleSkill('skill:arcana'),
        () => cmp.picks.toggleExpertise('skill:arcana'),
        () => cmp.fullForm.patchValue({ className: 'class:rogue' }),
        () => cmp.picks.featureChoiceKeys.set(['trait:x@mesa#tool=proficiency:lute']),
        () => cmp.fullForm.patchValue({ race: '', subrace: '' }),
        () => cmp.fullForm.patchValue({ background: 'background:acolyte' }),
      ]) {
        refuse();
        act();
        fixture.detectChanges();
        expect(cmp.saving.pickProblems().size).toBe(0);
        expect(cmp.saving.state().status).toBe('idle');
      }
    });
  });

  describe('the skills the race and the background give', () => {
    async function openSkills() {
      configure({ id: 'camp-1' });
      fake.loadCatalogFn = () => {
        const c = catalog();
        return Promise.resolve({
          ...c,
          races: c.races.map((r) => ({ ...r, skillKeys: ['skill:arcana'] })),
          backgrounds: c.backgrounds.map((b) => ({ ...b, skillKeys: ['skill:history'] })),
        });
      };
      const view = await render();
      // eslint-disable-next-line @typescript-eslint/no-explicit-any
      const cmp = view.fixture.componentInstance as any;
      cmp.fullForm.patchValue({
        race: 'race:gnome',
        background: 'background:acolyte',
        className: 'class:wizard',
      });
      view.fixture.detectChanges();
      await openStep(view.fixture, 'Perícias');
      return { ...view, cmp };
    }

    it('shows them taken and locked, with where each comes from', async () => {
      const { el } = await openSkills();

      const rows = Array.from(el.querySelectorAll('app-skill-picker .skill__name'));
      expect(rows.map((r) => r.textContent?.replace(/\s+/g, ' ').trim())).toEqual([
        'Arcanismo da raça',
        'História do antecedente',
      ]);
      const boxes = Array.from(
        el.querySelectorAll<HTMLInputElement>('app-skill-picker .skill__name input'),
      );
      expect(boxes.map((b) => [b.checked, b.disabled])).toEqual([
        [true, true],
        [true, true],
      ]);
    });

    it('does not take a pick on a given skill, and does not send it as a pick', async () => {
      const { cmp } = await openSkills();

      cmp.picks.toggleSkill('skill:arcana');

      expect(cmp.views.chosenSkills().size).toBe(0);
      expect(cmp.draft.build().skillProficiencies).toEqual([]);
    });

    it('drops a pick that the race starts to give', async () => {
      const { cmp, fixture } = await openSkills();
      cmp.fullForm.patchValue({ race: '' });
      fixture.detectChanges();
      cmp.picks.toggleSkill('skill:arcana');
      expect(cmp.draft.build().skillProficiencies).toEqual(['skill:arcana']);

      cmp.fullForm.patchValue({ race: 'race:gnome' });
      fixture.detectChanges();

      expect(cmp.draft.build().skillProficiencies).toEqual([]);
    });
  });

  describe('the XP of a new player character above level 1', () => {
    const LEVEL_XP = [0, 300, 900, 2700, 6500, 14000];

    async function openCreate(xpMode: 'enemies' | 'gold' | 'milestones') {
      configure({ id: 'camp-1' });
      fake.loadCatalogFn = () => Promise.resolve({ ...catalog(), xpMode, levelXp: LEVEL_XP });
      const view = await render();
      // eslint-disable-next-line @typescript-eslint/no-explicit-any
      const cmp = view.fixture.componentInstance as any;
      return { ...view, cmp };
    }
    const xpOf = (cmp: { fullForm: { controls: { experiencePoints: { value: number } } } }) =>
      cmp.fullForm.controls.experiencePoints.value;

    it('starts at the XP of its level when the campaign levels by enemies, and follows the level', async () => {
      const { cmp, fixture } = await openCreate('enemies');
      expect(xpOf(cmp)).toBe(0);

      cmp.fullForm.patchValue({ className: 'class:wizard', level: 5 });
      fixture.detectChanges();
      expect(xpOf(cmp)).toBe(6500);

      cmp.fullForm.patchValue({ level: 3 });
      fixture.detectChanges();
      expect(xpOf(cmp)).toBe(900);
    });

    it('leaves it alone once the person types in the field', async () => {
      const { cmp, fixture } = await openCreate('enemies');
      cmp.fullForm.patchValue({ className: 'class:wizard', level: 5 });
      fixture.detectChanges();

      cmp.fullForm.controls.experiencePoints.setValue(7000);
      cmp.fullForm.controls.experiencePoints.markAsDirty();
      cmp.fullForm.patchValue({ level: 4 });
      fixture.detectChanges();

      expect(xpOf(cmp)).toBe(7000);
    });

    it('keeps 0 in a milestone campaign', async () => {
      const { cmp, fixture } = await openCreate('milestones');

      cmp.fullForm.patchValue({ className: 'class:wizard', level: 5 });
      fixture.detectChanges();

      expect(xpOf(cmp)).toBe(0);
    });
  });

  it('sends chosen armor, weapons and cantrips as content keys, never typed text', async () => {
    configure({ id: 'camp-1' });
    const { fixture } = await render();
    // eslint-disable-next-line @typescript-eslint/no-explicit-any
    const cmp = fixture.componentInstance as any;

    cmp.fullForm.patchValue({
      name: 'Pensantus',
      race: 'race:gnome',
      className: 'class:wizard',
      background: 'background:acolyte',
      armor: 'equipment:leather-armor',
      weaponKeys: ['equipment:quarterstaff', 'equipment:dagger'],
    });
    cmp.spellPicks.toggleCantrip('spell:fire-bolt');
    cmp.spellPicks.toggleKnown('spell:magic-missile');
    cmp.spellPicks.togglePrepared('spell:shield');

    await cmp.submitting.submit();

    const req = fake.createCharacterCalls[0];
    expect(req.full?.armor).toBe('equipment:leather-armor');
    expect(req.full?.weapons.sort()).toEqual(['equipment:dagger', 'equipment:quarterstaff']);
    expect(req.full?.cantrips).toEqual(['spell:fire-bolt']);
    expect(req.full?.spellsKnown).toEqual(['spell:magic-missile']);
    expect(req.full?.spellsPrepared).toEqual(['spell:shield']);
  });

  it('"Sem armadura" sends an empty armor key', async () => {
    configure({ id: 'camp-1' });
    const { fixture } = await render();
    // eslint-disable-next-line @typescript-eslint/no-explicit-any
    const cmp = fixture.componentInstance as any;

    cmp.fullForm.patchValue({
      name: 'Pensantus',
      race: 'race:gnome',
      className: 'class:wizard',
      background: 'background:acolyte',
      armor: '',
    });

    await cmp.submitting.submit();

    expect(fake.createCharacterCalls[0].full?.armor).toBe('');
  });

  it('never sends a stale spell pick that fell off the list after the class changed', async () => {
    configure({ id: 'camp-1' });
    const { fixture } = await render();
    // eslint-disable-next-line @typescript-eslint/no-explicit-any
    const cmp = fixture.componentInstance as any;

    cmp.fullForm.patchValue({
      name: 'Pensantus',
      race: 'race:gnome',
      className: 'class:wizard',
      background: 'background:acolyte',
    });
    // A spell the catalog knows that the class's list does not have (Bênção is the paladin's) never goes; a key the
    // catalog does not know at all is kept for the server to judge, not dropped quietly (RN-23: a retired entry).
    cmp.spellPicks.cantrips.set(
      new Set(['spell:fire-bolt', 'spell:bless', 'spell:not-in-the-catalog']),
    );

    await cmp.submitting.submit();

    expect(fake.createCharacterCalls[0].full?.cantrips).toEqual([
      'spell:fire-bolt',
      'spell:not-in-the-catalog',
    ]);
  });

  it('shows the fiction notice on every free-text group of a full sheet', async () => {
    configure({ id: 'camp-1' });
    const { fixture, el } = await render();
    // eslint-disable-next-line @typescript-eslint/no-explicit-any
    const cmp = fixture.componentInstance as any;

    cmp.fullForm.patchValue({ className: 'class:wizard', background: 'custom' });
    fixture.detectChanges();
    await openStep(fixture, 'Magias');
    await openStep(fixture, 'Equipamento');

    // Custom background name, spell lists, and the equipment/languages/tools
    // group — three distinct free-text groups.
    expect(el.querySelectorAll('app-fiction-notice').length).toBe(3);
  });

  it('shows the fiction notice once on a basic (NPC) sheet, next to the description', async () => {
    configure({ id: 'camp-1', kind: 'minion' });
    const { el } = await render();

    expect(el.querySelectorAll('app-fiction-notice').length).toBe(1);
  });

  it('sends the loaded revision when saving an edit', async () => {
    configure({ id: 'camp-1', characterId: 'char-1' });
    fake.loadCharacterForEditFn = () =>
      Promise.resolve({
        kind: 'player',
        revision: 7,
        blocked: null,
        sheetLocked: false,
        full: {
          name: 'Pensantus',
          race: 'race:gnome',
          subrace: 'subrace:rock-gnome',
          className: 'class:wizard',
          subclassName: 'subclass:evocation',
          customSubclassName: '',
          level: 3,
          background: 'background:acolyte',
          customBackgroundName: '',
          customBackgroundSkills: null,
          customBackgroundProficiencies: [],
          customBackgroundFeatureName: '',
          customBackgroundFeatureText: '',
          customBackgroundEquipment: '',
          extraClasses: [],
          skillProficiencies: ['skill:arcana'],
          expertiseSkillKeys: [],
          abilities: { str: 8, dex: 14, con: 16, int: 18, wis: 12, cha: 10 },
          extraAbilityBonuses: { str: 0, dex: 0, con: 0, int: 0, wis: 0, cha: 0 },
          itemAbilityScores: { str: null, dex: null, con: null, int: null, wis: null, cha: null },
          hitPointsMethod: 'average',
          hitPointsRolls: [],
          isCaster: true,
          cantrips: ['Fire Bolt'],
          spellsKnown: [],
          spellsPrepared: [],
          armor: '',
          shield: false,
          weapons: [],
          equipmentText: '',
          languagesText: '',
          toolProficienciesText: '',
          experiencePoints: 0,
          challengeRating: '',
          xpValue: 0,
          portraitImageId: '',
          size: 0,
          alignment: '',
          customFeaturesText: '',
          featureChoiceKeys: [],
          featureChoiceText: {},
          cuttingWordsAsk: 'only-attacks',
        },
        basic: null,
      });

    const { fixture } = await render();
    // eslint-disable-next-line @typescript-eslint/no-explicit-any
    const cmp = fixture.componentInstance as any;
    await cmp.submitting.submit();

    expect(fake.updateCharacterCalls.length).toBe(1);
    expect(fake.updateCharacterCalls[0].campaignId).toBe('camp-1');
    expect(fake.updateCharacterCalls[0].characterId).toBe('char-1');
    expect(fake.updateCharacterCalls[0].revision).toBe(7);
  });

  it('maps a locked sheet to its message when opening the editor for it', async () => {
    configure({ id: 'camp-1', characterId: 'char-1' });
    fake.loadCharacterForEditFn = () =>
      Promise.reject(
        new ConnectError('locked', Code.FailedPrecondition, undefined, [
          {
            desc: CharacterBlockedSchema,
            value: { reason: CharacterBlockedReason.SHEET_LOCKED, characterId: 'char-1' },
          },
        ]),
      );

    const { el } = await render();
    expect(el.textContent).toContain('travada');
  });

  it('shows the lock instead of the form when the player may no longer edit the sheet (RN-01)', async () => {
    configure({ id: 'camp-1', characterId: 'char-1' });
    fake.loadCharacterForEditFn = () =>
      Promise.resolve({
        kind: 'player',
        revision: 3,
        blocked: 'sheet_locked',
        sheetLocked: true,
        full: null,
        basic: null,
      });

    const { el } = await render();
    expect(el.querySelector('h1')?.textContent).toContain('Ficha travada');
    expect(el.querySelector('[role="status"].mr-notice')?.textContent).toContain(
      'A ficha está travada',
    );
    expect(el.querySelector('[role="alert"]')).toBeNull();
    expect(el.querySelector('form')).toBeNull();
    expect(el.querySelector('button.editor__primary')).toBeNull();
    const back = Array.from(el.querySelectorAll('a')).find((a) =>
      a.textContent?.includes('Voltar para a ficha'),
    );
    expect(back?.getAttribute('href')).toBe('/campaigns/camp-1/characters/char-1');
  });

  it("says a dead character's sheet can't change, without a form (RN-03)", async () => {
    configure({ id: 'camp-1', characterId: 'char-1' });
    fake.loadCharacterForEditFn = () =>
      Promise.resolve({
        kind: 'player',
        revision: 3,
        blocked: 'character_dead',
        sheetLocked: true,
        full: null,
        basic: null,
      });

    const { el } = await render();
    expect(el.querySelector('h1')?.textContent).toContain('Personagem morto');
    expect(el.textContent).toContain('está morto');
    expect(el.querySelector('form')).toBeNull();
  });

  it("wires a custom background's two chosen skills end to end", async () => {
    configure({ id: 'camp-1' });
    const { fixture } = await render();
    // eslint-disable-next-line @typescript-eslint/no-explicit-any
    const cmp = fixture.componentInstance as any;

    cmp.fullForm.patchValue({
      name: 'Pensantus',
      race: 'race:gnome',
      className: 'class:wizard',
      background: 'custom',
      customBackgroundName: 'Sábio',
    });
    cmp.picks.toggleCustomBackgroundSkill('skill:arcana');
    cmp.picks.toggleCustomBackgroundSkill('skill:history');

    await cmp.submitting.submit();

    const req = fake.createCharacterCalls[0];
    expect(req.full?.background).toBe('custom');
    expect(req.full?.customBackgroundName).toBe('Sábio');
    expect(req.full?.customBackgroundSkills).toEqual(['skill:arcana', 'skill:history']);
  });

  it("caps a custom background's skills at two", async () => {
    configure({ id: 'camp-1' });
    const { fixture } = await render();
    // eslint-disable-next-line @typescript-eslint/no-explicit-any
    const cmp = fixture.componentInstance as any;

    cmp.picks.toggleCustomBackgroundSkill('skill:arcana');
    cmp.picks.toggleCustomBackgroundSkill('skill:history');
    cmp.picks.toggleCustomBackgroundSkill('skill:another'); // ignored: already at 2

    expect(cmp.picks.customBackgroundSkills().size).toBe(2);
    expect(cmp.picks.customBackgroundSkills().has('skill:another')).toBe(false);
  });

  it('only lets expertise apply to a proficient skill, and drops it if proficiency is removed', async () => {
    configure({ id: 'camp-1' });
    const { fixture } = await render();
    // eslint-disable-next-line @typescript-eslint/no-explicit-any
    const cmp = fixture.componentInstance as any;

    // Not proficient yet: toggling expertise does nothing.
    cmp.picks.toggleExpertise('skill:arcana');
    expect(cmp.picks.expertiseSkills().has('skill:arcana')).toBe(false);

    cmp.picks.toggleSkill('skill:arcana');
    cmp.picks.toggleExpertise('skill:arcana');
    expect(cmp.picks.expertiseSkills().has('skill:arcana')).toBe(true);

    // Removing proficiency drops the now-invalid expertise too.
    cmp.picks.toggleSkill('skill:arcana');
    expect(cmp.picks.expertiseSkills().has('skill:arcana')).toBe(false);
  });

  it('sends expertise, manual ability bonuses, XP, alignment and custom features', async () => {
    configure({ id: 'camp-1' });
    const { fixture } = await render();
    // eslint-disable-next-line @typescript-eslint/no-explicit-any
    const cmp = fixture.componentInstance as any;

    cmp.fullForm.patchValue({
      name: 'Pensantus',
      race: 'race:gnome',
      className: 'class:wizard',
      background: 'background:acolyte',
      experiencePoints: 2700,
      alignment: 'neutral_good',
      customFeaturesText: 'Um truque de cartas que sempre erra.',
      extraAbilityBonuses: { str: 0, dex: 0, con: 1, int: 2, wis: 0, cha: 0 },
    });
    cmp.picks.toggleSkill('skill:arcana');
    cmp.picks.toggleExpertise('skill:arcana');

    await cmp.submitting.submit();

    const req = fake.createCharacterCalls[0];
    expect(req.full?.expertiseSkillKeys).toEqual(['skill:arcana']);
    expect(req.full?.extraAbilityBonuses).toEqual({
      str: 0,
      dex: 0,
      con: 1,
      int: 2,
      wis: 0,
      cha: 0,
    });
    expect(req.full?.experiencePoints).toBe(2700);
    expect(req.full?.alignment).toBe('neutral_good');
    expect(req.full?.customFeaturesText).toBe('Um truque de cartas que sempre erra.');
  });

  it('sends hit points rolls only for the "rolled" method, capped to the levels above the first', async () => {
    configure({ id: 'camp-1' });
    const { fixture } = await render();
    // eslint-disable-next-line @typescript-eslint/no-explicit-any
    const cmp = fixture.componentInstance as any;

    cmp.fullForm.patchValue({
      name: 'Pensantus',
      race: 'race:gnome',
      className: 'class:wizard',
      background: 'background:acolyte',
      level: 3,
      hitPointsMethod: 'rolled',
    });
    cmp.picks.hitPointsRolls.set([4, 6, 99]); // one extra roll than level 3 needs (2)

    await cmp.submitting.submit();

    const req = fake.createCharacterCalls[0];
    expect(req.full?.hitPointsMethod).toBe('rolled');
    expect(req.full?.hitPointsRolls).toEqual([4, 6]);
  });

  describe('the rolls of the "rolled" hit points method', () => {
    async function rolledWizard(level: number) {
      configure({ id: 'camp-1' });
      const { fixture } = await render();
      // eslint-disable-next-line @typescript-eslint/no-explicit-any
      const cmp = fixture.componentInstance as any;
      cmp.fullForm.patchValue({
        name: 'Pensantus',
        race: 'race:gnome',
        className: 'class:wizard',
        background: 'background:acolyte',
        level,
        hitPointsMethod: 'rolled',
      });
      return cmp;
    }

    it('does not send a level that was never rolled, and names it', async () => {
      const cmp = await rolledWizard(4);
      cmp.picks.hitPointsRolls.set([0, 0, 5]);
      await cmp.submitting.submit();
      expect(fake.createCharacterCalls).toHaveLength(0);
      expect(cmp.draft.invalidSummary()).toContain('Dado de vida do nível 2');
      expect(cmp.draft.invalidSummary()).toContain('Dado de vida do nível 3');
      expect(cmp.draft.invalidSummary()).not.toContain('nível 4');
    });

    it('does not send a roll that does not fit the die of its level', async () => {
      const cmp = await rolledWizard(3);
      // A 20 on a d6, and an 11 (a d12 roll left from another class) on a d6.
      cmp.picks.hitPointsRolls.set([4, 20]);
      await cmp.submitting.submit();
      expect(fake.createCharacterCalls).toHaveLength(0);
      expect(cmp.draft.invalidSummary()).toContain('Dado de vida do nível 3');
      cmp.picks.hitPointsRolls.set([11, 4]);
      await cmp.submitting.submit();
      expect(fake.createCharacterCalls).toHaveLength(0);
      expect(cmp.draft.invalidSummary()).toContain('Dado de vida do nível 2');
    });

    it('sends the rolls once every level fits its die', async () => {
      const cmp = await rolledWizard(3);
      cmp.picks.hitPointsRolls.set([6, 1]);
      await cmp.submitting.submit();
      expect(fake.createCharacterCalls[0]?.full?.hitPointsRolls).toEqual([6, 1]);
    });
  });

  it('sends the "average" hit points method when chosen, regardless of rolls typed earlier', async () => {
    configure({ id: 'camp-1' });
    const { fixture } = await render();
    // eslint-disable-next-line @typescript-eslint/no-explicit-any
    const cmp = fixture.componentInstance as any;

    cmp.fullForm.patchValue({
      name: 'Pensantus',
      race: 'race:gnome',
      className: 'class:wizard',
      background: 'background:acolyte',
      level: 3,
      hitPointsMethod: 'average',
    });
    cmp.picks.hitPointsRolls.set([4, 6]);

    await cmp.submitting.submit();

    // The source (`CharacterEditorSourceLive.toFullSheetInit`) is what
    // actually blanks the rolls for "average" on the wire — see
    // character-editor-source.live.spec.ts.
    expect(fake.createCharacterCalls[0].full?.hitPointsMethod).toBe('average');
  });

  describe('the redesigned page', () => {
    function tabs(el: HTMLElement): HTMLElement[] {
      return Array.from(el.querySelectorAll<HTMLElement>('[role="tab"]'));
    }

    it('shows one tab per step, and Magias only for a caster class', async () => {
      configure({ id: 'camp-1' });
      const { fixture, el } = await render();
      // eslint-disable-next-line @typescript-eslint/no-explicit-any
      const cmp = fixture.componentInstance as any;

      const names = () =>
        tabs(el).map((t) => t.querySelector('.stepper__label')?.textContent?.trim());
      expect(names()).toEqual(['Básico', 'Habilidades', 'Perícias', 'Equipamento']);

      cmp.fullForm.patchValue({ className: 'class:wizard' });
      fixture.detectChanges();
      await fixture.whenStable();
      fixture.detectChanges();

      expect(names()).toEqual(['Básico', 'Habilidades', 'Perícias', 'Magias', 'Equipamento']);
    });

    it('sends nothing on an invalid submit, lists what to fix and marks the step', async () => {
      configure({ id: 'camp-1' });
      const { fixture, el } = await render();
      // eslint-disable-next-line @typescript-eslint/no-explicit-any
      const cmp = fixture.componentInstance as any;

      await cmp.submitting.submit();
      fixture.detectChanges();

      expect(fake.createCharacterCalls.length).toBe(0);
      const notice = el.querySelector('.mr-notice--danger[role="alert"]');
      expect(notice?.textContent).toContain('Corrija os campos marcados antes de criar.');
      expect(notice?.textContent).toContain(
        'Básico: Nome do personagem, Classe, Raça, Antecedente.',
      );
      expect(tabs(el)[0].textContent).toContain('(com erro)');
      expect(tabs(el)[1].textContent).not.toContain('(com erro)');

      // Fixing the fields clears the notice and the mark.
      cmp.fullForm.patchValue({
        name: 'Pensantus',
        race: 'race:gnome',
        className: 'class:wizard',
        background: 'background:acolyte',
      });
      fixture.detectChanges();
      expect(el.querySelector('.mr-notice--danger')).toBeNull();
      expect(tabs(el)[0].textContent).not.toContain('(com erro)');
    });

    it('opens the step of the first invalid field, and "Bônus manuais" for a bonus', async () => {
      configure({ id: 'camp-1' });
      const { fixture, el } = await render();
      // eslint-disable-next-line @typescript-eslint/no-explicit-any
      const cmp = fixture.componentInstance as any;

      cmp.fullForm.patchValue({
        name: 'Pensantus',
        race: 'race:gnome',
        className: 'class:wizard',
        background: 'background:acolyte',
        extraAbilityBonuses: { str: 0, dex: 0, con: 11, int: 0, wis: 0, cha: 0 },
      });
      fixture.detectChanges();
      expect(cmp.bonusesOpen()).toBe(false);

      await cmp.submitting.submit();
      fixture.detectChanges();

      expect(fake.createCharacterCalls.length).toBe(0);
      expect(tabs(el)[1].getAttribute('aria-selected')).toBe('true');
      expect(cmp.bonusesOpen()).toBe(true);
      expect(el.querySelector('.mr-notice--danger')?.textContent).toContain(
        'Habilidades: bônus manual de Constituição.',
      );
    });

    it("shows the server's reason in a danger notice when the save fails", async () => {
      configure({ id: 'camp-1' });
      fake.createCharacterFn = () =>
        Promise.reject(
          new ConnectError('exists', Code.FailedPrecondition, undefined, [
            {
              desc: CharacterBlockedSchema,
              value: { reason: CharacterBlockedReason.LIVING_CHARACTER_EXISTS, characterId: '' },
            },
          ]),
        );
      const { fixture, el } = await render();
      // eslint-disable-next-line @typescript-eslint/no-explicit-any
      const cmp = fixture.componentInstance as any;

      cmp.fullForm.patchValue({
        name: 'Pensantus',
        race: 'race:gnome',
        className: 'class:wizard',
        background: 'background:acolyte',
      });
      await cmp.submitting.submit();
      fixture.detectChanges();

      const notice = el.querySelector('.mr-notice--danger[role="alert"]');
      expect(notice?.textContent).toContain('O personagem não foi criado.');
      expect(notice?.textContent).toContain('Você já tem um personagem vivo nesta campanha.');
    });

    it('says what the manual bonuses are for, and which are in use, while closed', async () => {
      configure({ id: 'camp-1' });
      const { fixture, el } = await render();
      // eslint-disable-next-line @typescript-eslint/no-explicit-any
      const cmp = fixture.componentInstance as any;
      await openStep(fixture, 'Habilidades');

      const summary = el.querySelector('.bonuses__summary');
      expect(summary?.textContent).toContain(
        'Outros aumentos do personagem, que nenhum passo pergunta.',
      );
      expect(el.querySelector('.bonuses__state')?.textContent).toContain('Nenhum em uso');

      cmp.fullForm.patchValue({
        extraAbilityBonuses: { str: 0, dex: 0, con: 1, int: 2, wis: 0, cha: 0 },
      });
      fixture.detectChanges();

      expect(el.querySelector('.bonuses__state')?.textContent).toContain(
        'Em uso: Constituição +1, Inteligência +2',
      );
    });

    /** The editor on "Habilidades", with what the two folds show read from the DOM. */
    async function renderFolds() {
      configure({ id: 'camp-1' });
      const { fixture, el } = await render();
      const cmp = fixture.componentInstance as unknown as {
        fullForm: FullForm;
        bonusesOpen(): boolean;
        itemScoresOpen(): boolean;
        submitting: { submit(): Promise<void> };
      };
      await openStep(fixture, 'Habilidades');
      const folds = () => [...el.querySelectorAll<HTMLDetailsElement>('details.bonuses')];
      const text = (node: Element | null | undefined) =>
        node?.textContent?.replace(/\s+/g, ' ').trim() ?? '';
      const states = () => folds().map((fold) => text(fold.querySelector('.bonuses__state')));
      const note = () => folds()[0].querySelector<HTMLElement>('.bonuses__note')!;
      const type = (bonuses: Record<string, number>, items: Record<string, number | null> = {}) => {
        cmp.fullForm.controls.extraAbilityBonuses.patchValue(bonuses);
        cmp.fullForm.controls.itemAbilityScores.patchValue(items);
        fixture.detectChanges();
      };
      return { fixture, el, cmp, folds, text, states, note, type };
    }

    it('has "Valor com item" right under "Bônus manuais", both closed and empty on a new sheet', async () => {
      const { folds, text, states, note } = await renderFolds();

      expect(folds().map((f) => text(f.querySelector('.bonuses__title')))).toEqual([
        'Bônus manuais',
        'Valor com item',
      ]);
      expect(folds().map((f) => f.open)).toEqual([false, false]);
      expect(text(folds()[1].querySelector('.bonuses__sub'))).toBe(
        'O valor que um item equipado dá.',
      );
      expect(states()).toEqual(['Nenhum em uso.', 'Nenhum em uso.']);
      expect(note().hidden).toBe(true);
    });

    it('says in each open fold what goes there, and in each summary what is in use', async () => {
      const { folds, text, states, note, type } = await renderFolds();

      type({ str: 2 }, { str: 19 });

      expect(states()).toEqual(['Em uso: Força +2.', 'Em uso: Força 19.']);
      expect(text(folds()[0].querySelector('.step-lead'))).toBe(
        'Aumentos que são do próprio personagem e que nenhum passo pergunta: contam para o máximo de 20. De −10 a +10. O incremento de cada nível tem o seu bloco, acima; os +1 que o meio-elfo escolhe ficam no passo Escolhas.',
      );
      expect(text(folds()[1].querySelector('.step-lead'))).toBe(
        'O valor que a habilidade tem com um item equipado: na ficha vale o maior entre ele e o valor do próprio personagem. De 1 a 30; vazio sem item.',
      );
      const labels = [...folds()[1].querySelectorAll('mat-label')].map(text);
      expect(labels).toEqual(
        ['Força', 'Destreza', 'Constituição', 'Inteligência', 'Sabedoria', 'Carisma'].map(
          (name) => `${name} (valor com item)`,
        ),
      );
      const inputs = [...folds()[1].querySelectorAll('input')];
      expect(inputs.map((i) => i.value)).toEqual(['19', '', '', '', '', '']);
      expect(note().hidden).toBe(true);
    });

    it('asks a sheet saved before to split the item out of the bonus, while no item score is typed', async () => {
      const { states, text, note, type } = await renderFolds();

      type({ str: 6 });
      expect(states()).toEqual(['Em uso: Força +6.', 'Nenhum em uso.']);
      expect(note().hidden).toBe(false);
      expect(text(note().querySelector('span'))).toBe(
        'Se parte de um bônus daqui vem de um item equipado, tire essa parte do número e escreva em “Valor com item”, logo abaixo, o valor que o item dá. O app não separa sozinho.',
      );

      type({ str: 6 }, { dex: 19 });
      expect(note().hidden).toBe(true);
      type({ str: 0 }, { dex: null });
      expect(note().hidden).toBe(true);
    });

    it('opens "Valor com item" for a number out of range, and names it', async () => {
      const { fixture, el, cmp, folds, text, states, type } = await renderFolds();
      cmp.fullForm.patchValue({
        name: 'Pensantus',
        race: 'race:gnome',
        className: 'class:wizard',
        background: 'background:acolyte',
      });
      type({}, { str: 31 });

      await cmp.submitting.submit();
      fixture.detectChanges();

      expect(fake.createCharacterCalls.length).toBe(0);
      expect(cmp.itemScoresOpen()).toBe(true);
      expect(cmp.bonusesOpen()).toBe(false);
      expect(states()[1]).toBe('Em uso: Força 31.');
      expect(text(folds()[1].querySelector('mat-error'))).toBe('De 1 a 30.');
      expect(el.querySelector('.mr-notice--danger')?.textContent).toContain(
        'Habilidades: valor com item de Força.',
      );
    });

    it('refuses text that is not a number in an item field, and stops the save', async () => {
      const { fixture, cmp, folds, text } = await renderFolds();
      cmp.fullForm.patchValue({
        name: 'Pensantus',
        race: 'race:gnome',
        className: 'class:wizard',
        background: 'background:acolyte',
      });
      fixture.detectChanges();
      const input = folds()[1].querySelector('input')!;
      // jsdom does not keep the typed text of a number field: the browser's answer for "1e" is given here.
      Object.defineProperty(input, 'validity', { configurable: true, value: { badInput: true } });
      input.value = '';
      input.dispatchEvent(new Event('input'));

      await cmp.submitting.submit();
      fixture.detectChanges();

      expect(fake.createCharacterCalls.length).toBe(0);
      expect(cmp.itemScoresOpen()).toBe(true);
      expect(text(folds()[1].querySelector('mat-error'))).toBe('De 1 a 30.');
    });

    it.each([
      ['a manual bonus of 11', { extraAbilityBonuses: { dex: 11 } }, true],
      ['a base score of 31', { abilities: { dex: 31 } }, false],
    ])(
      'opens every fold with an invalid number: %s and an item score of 31',
      async (_, wrong, bonusesOpen) => {
        const { fixture, cmp } = await renderFolds();
        cmp.fullForm.patchValue({
          name: 'Pensantus',
          race: 'race:gnome',
          className: 'class:wizard',
          background: 'background:acolyte',
          itemAbilityScores: { str: 31 },
          ...wrong,
        });
        fixture.detectChanges();

        await cmp.submitting.submit();
        fixture.detectChanges();

        expect(fake.createCharacterCalls.length).toBe(0);
        expect(cmp.itemScoresOpen()).toBe(true);
        expect(cmp.bonusesOpen()).toBe(bonusesOpen);
      },
    );

    it('sends no score for an item field typed into and emptied', async () => {
      const { fixture, cmp, folds } = await renderFolds();
      cmp.fullForm.patchValue({
        name: 'Pensantus',
        race: 'race:gnome',
        className: 'class:wizard',
        background: 'background:acolyte',
      });
      fixture.detectChanges();
      const input = folds()[1].querySelector('input')!;
      for (const value of ['19', '']) {
        input.value = value;
        input.dispatchEvent(new Event('input'));
      }

      await cmp.submitting.submit();

      expect(fake.createCharacterCalls.length).toBe(1);
      expect(fake.createCharacterCalls[0].full?.itemAbilityScores).toEqual({
        str: null,
        dex: null,
        con: null,
        int: null,
        wis: null,
        cha: null,
      });
    });

    it('never shares the exact field name of a score with a manual bonus', async () => {
      configure({ id: 'camp-1' });
      const { fixture, el } = await render();
      await openStep(fixture, 'Habilidades');

      const labels = Array.from(el.querySelectorAll('app-ability-fields mat-label')).map((l) =>
        l.textContent?.replace(/\s+/g, ' ').trim(),
      );
      expect(labels.filter((l) => l === 'Força').length).toBe(1);
      expect(labels).toContain('Força (bônus manual)');
    });

    it('keeps "Nível" the only label with that word (sheet-lock.spec.ts matches it loosely)', async () => {
      configure({ id: 'camp-1' });
      const { el } = await render();

      const labels = Array.from(el.querySelectorAll('label, mat-label')).map(
        (l) => l.textContent?.toLowerCase() ?? '',
      );
      const withLevel = new Set(labels.filter((l) => l.includes('nível')).map((l) => l.trim()));
      expect(Array.from(withLevel)).toEqual(['nível']);
    });

    it('Cancelar goes back to the campaign when creating', async () => {
      configure({ id: 'camp-1' });
      const { el } = await render();

      const cancel = Array.from(el.querySelectorAll('a')).find(
        (a) => a.textContent?.trim() === 'Cancelar',
      );
      expect(cancel?.getAttribute('href')).toBe('/campaigns/camp-1');
    });

    it('Cancelar goes back to the sheet when editing', async () => {
      configure({ id: 'camp-1', characterId: 'char-9' });
      fake.loadCharacterForEditFn = () =>
        Promise.resolve({
          kind: 'minion',
          revision: 1,
          blocked: null,
          sheetLocked: false,
          full: null,
          basic: {
            name: 'Goblin',
            hitPointsMax: 7,
            armorClass: 13,
            speedFt: 30,
            initiativeBonus: 2,
            attacks: [],
            legacyDamage: '',
            legacyAttackBonus: 0,
            description: '',
            challengeRating: '1/4',
            xpValue: 50,
            portraitImageId: '',
            size: 0,
          },
        });
      const { el } = await render();

      const cancel = Array.from(el.querySelectorAll('a')).find(
        (a) => a.textContent?.trim() === 'Cancelar',
      );
      expect(cancel?.getAttribute('href')).toBe('/campaigns/camp-1/characters/char-9');
      expect(el.querySelector('h1')?.textContent).toContain('Editar ficha');
      expect(el.querySelector('button.editor__primary')?.textContent).toContain('Salvar ficha');
    });

    it('titles an NPC form "Criar NPC", and its primary action says the same', async () => {
      configure({ id: 'camp-1', kind: 'minion' });
      const { el } = await render();

      expect(el.querySelector('h1')?.textContent).toContain('Criar NPC');
      expect(el.querySelector('.mr-page-lead')?.textContent).toContain('Minion: ficha curta');
      const primary = el.querySelector('button.editor__primary');
      expect(primary?.textContent).toContain('Criar NPC');
    });

    it('puts the longer lead and the full note in wide-only spans, with a phone note beside it', async () => {
      configure({ id: 'camp-1' });
      const { el } = await render();

      expect(el.querySelector('.mr-page-lead .mr-wide-only')?.textContent).toContain(
        'calculados quando você criar',
      );
      expect(el.querySelector('.editor__note .mr-wide-only')?.textContent).toContain(
        'Cria com o que estiver preenchido',
      );
      expect(el.querySelector('.editor__note-phone')?.textContent).toContain(
        'CA, PV e modificadores',
      );
    });

    it('lists what to fix on the short NPC form too', async () => {
      configure({ id: 'camp-1', kind: 'minion' });
      const { fixture, el } = await render();
      // eslint-disable-next-line @typescript-eslint/no-explicit-any
      const cmp = fixture.componentInstance as any;

      await cmp.submitting.submit();
      fixture.detectChanges();

      expect(fake.createCharacterCalls.length).toBe(0);
      expect(el.querySelector('.mr-notice--danger')?.textContent).toContain('Nome do personagem.');
    });

    it('adds and removes attack cards on the short NPC form, at most three', async () => {
      configure({ id: 'camp-1', kind: 'minion' });
      const { fixture, el } = await render();
      const add = () =>
        Array.from(el.querySelectorAll('button')).find((b) =>
          b.textContent?.includes('Adicionar ataque'),
        ) as HTMLButtonElement;
      expect(el.querySelectorAll('app-npc-attack-card').length).toBe(0);

      for (let i = 0; i < 3; i++) {
        add().click();
        fixture.detectChanges();
        await fixture.whenStable();
      }
      expect(el.querySelectorAll('app-npc-attack-card').length).toBe(3);
      expect(add().disabled).toBe(true);
      expect(el.textContent).toContain('Máximo de 3 ataques');
      expect(el.textContent).toContain('3 de 3 ataques');

      (el.querySelector('[aria-label="Remover ataque 2"]') as HTMLButtonElement).click();
      fixture.detectChanges();
      await fixture.whenStable();
      expect(el.querySelectorAll('app-npc-attack-card').length).toBe(2);
      expect(add().disabled).toBe(false);
      expect(el.querySelector('[role="status"]')?.textContent).toContain('Ataque 2 removido.');
    });

    it('lists the invalid attack fields by card, and does not save', async () => {
      configure({ id: 'camp-1', kind: 'minion' });
      const { fixture, el } = await render();
      // eslint-disable-next-line @typescript-eslint/no-explicit-any
      const cmp = fixture.componentInstance as any;
      cmp.basicForm.controls.name.setValue('Goblin');
      cmp.basicForm.controls.attacks.push(createAttackGroup(TestBed.inject(FormBuilder)));

      await cmp.submitting.submit();
      fixture.detectChanges();

      expect(fake.createCharacterCalls.length).toBe(0);
      expect(el.querySelector('.mr-notice--danger')?.textContent).toContain(
        'Ataque 1: Nome do ataque, Ataque 1: Tipo de dano.',
      );
    });

    it('gives the loading spinner an accessible name', async () => {
      configure({ id: 'camp-1' });
      fake.loadCatalogFn = () => new Promise(() => undefined);
      const fixture = TestBed.createComponent(CharacterEditor);
      fixture.detectChanges();
      const el = fixture.nativeElement as HTMLElement;

      expect(el.querySelector('h1')?.textContent).toContain('Criar personagem');
      expect(el.querySelector('mat-spinner')?.getAttribute('aria-label')).toBe(
        'Carregando o formulário',
      );
    });
  });

  describe('rolls and the spell "?" (MR-004)', () => {
    afterEach(() => {
      document.querySelectorAll('.cdk-overlay-container *').forEach((n) => n.remove());
    });

    it('refuses to save while a rolled result has no ability, and says so', async () => {
      configure({ id: 'camp-1' });
      const { fixture, el } = await render();
      // eslint-disable-next-line @typescript-eslint/no-explicit-any
      const cmp = fixture.componentInstance as any;
      cmp.fullForm.patchValue({
        name: 'Pensantus',
        race: 'race:gnome',
        className: 'class:wizard',
        background: 'background:acolyte',
      });
      cmp.draft.abilitiesIncomplete.set(true);

      await cmp.submitting.submit();
      fixture.detectChanges();

      expect(fake.createCharacterCalls.length).toBe(0);
      expect(el.querySelector('.mr-notice--danger')?.textContent).toContain(
        'Habilidades: coloque cada resultado numa habilidade.',
      );

      cmp.draft.abilitiesIncomplete.set(false);
      await cmp.submitting.submit();
      expect(fake.createCharacterCalls.length).toBe(1);
    });

    it('feeds the hit-point preview the final Constitution: base, race, subrace and manual bonus', async () => {
      configure({ id: 'camp-1' });
      const { fixture, el } = await render();
      // eslint-disable-next-line @typescript-eslint/no-explicit-any
      const cmp = fixture.componentInstance as any;
      cmp.fullForm.patchValue({
        race: 'race:gnome',
        subrace: 'subrace:rock-gnome', // +1 CON in the fixture
        className: 'class:wizard', // d6
        level: 3,
        hitPointsMethod: 'rolled',
        abilities: { con: 14 },
        extraAbilityBonuses: { con: 1 },
      });
      fixture.detectChanges();
      await openStep(fixture, 'Habilidades');
      expect(cmp.views.finalConstitution()).toBe(16);
      expect(cmp.views.hitDie()).toBe(6);
      const labels = Array.from(el.querySelectorAll('app-hit-points-rolls mat-label')).map((l) =>
        l.textContent?.trim(),
      );
      expect(labels).toEqual(['Nível 2 (1d6)', 'Nível 3 (1d6)']);
      expect(el.querySelector('app-hit-points-rolls .hp__note')?.textContent).toContain(
        'Constituição 16 (+3 por nível)',
      );
    });

    it.each([
      [19, 'Constituição 19 (+4 por nível)'],
      [12, 'Constituição 16 (+3 por nível)'],
    ])(
      "previews the hit points with an item's Constitution of %i against an own one of 16",
      async (itemCon, note) => {
        configure({ id: 'camp-1' });
        const { fixture, el } = await render();
        const cmp = fixture.componentInstance as unknown as { fullForm: FullForm };
        cmp.fullForm.patchValue({
          race: 'race:gnome',
          subrace: 'subrace:rock-gnome', // +1 CON in the fixture
          className: 'class:wizard',
          level: 3,
          hitPointsMethod: 'rolled',
          abilities: { con: 14 },
          extraAbilityBonuses: { con: 1 },
          itemAbilityScores: { con: itemCon },
        });
        fixture.detectChanges();
        await openStep(fixture, 'Habilidades');

        expect(el.querySelector('app-hit-points-rolls .hp__note')?.textContent).toContain(note);
      },
    );

    describe('the hit points the server derives', () => {
      // The box adds the server's `hit_points_from_effects` to its own rows (level 1: 6 + 2; two rolls of 4 and 3 give 6 + 5).
      const DICE_ONLY = 19;
      const draft = {
        race: 'race:gnome',
        className: 'class:wizard',
        level: 3,
        hitPointsMethod: 'rolled',
        abilities: { con: 14 },
      };
      const PAUSE = 300;

      afterEach(() => vi.useRealTimers());

      async function openBox() {
        const view = await render();
        // eslint-disable-next-line @typescript-eslint/no-explicit-any
        const cmp = view.fixture.componentInstance as any;
        vi.useFakeTimers();
        cmp.fullForm.patchValue(draft);
        cmp.picks.hitPointsRolls.set([4, 3]);
        view.fixture.detectChanges();
        await openStep(view.fixture, 'Habilidades');
        return { ...view, cmp };
      }
      const sum = (el: HTMLElement) =>
        el.querySelector('app-hit-points-rolls .hp__sum')?.textContent?.replace(/\s+/g, ' ').trim();
      const note = (el: HTMLElement) =>
        el.querySelector('app-hit-points-rolls .hp__note')?.textContent;

      it('adds what the effects give, names it and drops the note that the server will check', async () => {
        configure({ id: 'camp-1' });
        fake.previewCharacterFn = () =>
          Promise.resolve({
            hitPointsMax: DICE_ONLY + 3,
            hitPointsFromEffects: 3,
            spellcasting: [],
          });
        const { fixture, el } = await openBox();
        expect(sum(el)).toBe(`${DICE_ONLY} PV máximos até agora`);
        expect(note(el)).toContain('É uma prévia');

        await vi.advanceTimersByTimeAsync(PAUSE);
        fixture.detectChanges();

        expect(fake.previewCharacterCalls.length).toBe(1);
        expect(fake.previewCharacterCalls[0]).toMatchObject({
          campaignId: 'camp-1',
          characterId: null,
          kind: 'player',
          full: { race: 'race:gnome', className: 'class:wizard', level: 3, hitPointsRolls: [4, 3] },
        });
        expect(sum(el)).toBe(`${DICE_ONLY + 3} PV máximos até agora`);
        expect(el.querySelector('app-hit-points-rolls .hp__effects')?.textContent?.trim()).toBe(
          '+3 PV de raça, classe ou característica',
        );
        expect(note(el)).not.toContain('É uma prévia');
      });

      it('asks once for a run of changes, after the pause', async () => {
        configure({ id: 'camp-1' });
        fake.previewCharacterFn = () =>
          Promise.resolve({ hitPointsMax: 20, hitPointsFromEffects: 1, spellcasting: [] });
        const { cmp } = await openBox();
        await vi.advanceTimersByTimeAsync(PAUSE - 1);
        cmp.picks.hitPointsRolls.set([5, 3]);
        await vi.advanceTimersByTimeAsync(PAUSE - 1);
        cmp.picks.hitPointsRolls.set([5, 4]);
        await vi.advanceTimersByTimeAsync(PAUSE - 1);
        expect(fake.previewCharacterCalls.length).toBe(0);
        await vi.advanceTimersByTimeAsync(1);
        expect(fake.previewCharacterCalls.length).toBe(1);
        expect(fake.previewCharacterCalls[0].full.hitPointsRolls).toEqual([5, 4]);
      });

      it('shows its own arithmetic and its note when the call fails', async () => {
        configure({ id: 'camp-1' });
        fake.previewCharacterFn = () => Promise.reject(new Error('unavailable'));
        const { fixture, el } = await openBox();
        await vi.advanceTimersByTimeAsync(PAUSE);
        fixture.detectChanges();
        expect(fake.previewCharacterCalls.length).toBe(1);
        expect(sum(el)).toBe(`${DICE_ONLY} PV máximos até agora`);
        expect(el.querySelector('app-hit-points-rolls .hp__effects')).toBeNull();
        expect(note(el)).toContain('É uma prévia');
      });

      it('keeps the last answer while a newer one is on the way, and drops a slow one that a newer one overtook', async () => {
        configure({ id: 'camp-1' });
        const answers: ((v: CharacterPreviewVm) => void)[] = [];
        fake.previewCharacterFn = () => new Promise((resolve) => answers.push(resolve));
        const { fixture, el, cmp } = await openBox();
        await vi.advanceTimersByTimeAsync(PAUSE); // call 1, slow
        cmp.picks.hitPointsRolls.set([4, 4]);
        // The effect that asks again runs with the change detection: flushed here, not left to the scheduler's timer.
        fixture.detectChanges();
        await vi.advanceTimersByTimeAsync(PAUSE); // call 2
        expect(answers.length).toBe(2);

        answers[1]({ hitPointsMax: 0, hitPointsFromEffects: 2, spellcasting: [] });
        await vi.advanceTimersByTimeAsync(0);
        fixture.detectChanges();
        answers[0]({ hitPointsMax: 0, hitPointsFromEffects: 9, spellcasting: [] }); // the answer of the older draft arrives last
        await vi.advanceTimersByTimeAsync(0);
        fixture.detectChanges();
        expect(el.querySelector('app-hit-points-rolls .hp__effects')?.textContent?.trim()).toBe(
          '+2 PV de raça, classe ou característica',
        );

        // A third draft is on the way: the box keeps the number it has until the answer comes.
        cmp.picks.hitPointsRolls.set([4, 5]);
        await vi.advanceTimersByTimeAsync(PAUSE);
        fixture.detectChanges();
        expect(answers.length).toBe(3);
        expect(el.querySelector('app-hit-points-rolls .hp__effects')?.textContent).toContain('+2');
      });

      it('asks nothing while the draft has no race or no class', async () => {
        configure({ id: 'camp-1' });
        fake.previewCharacterFn = () =>
          Promise.resolve({ hitPointsMax: 20, hitPointsFromEffects: 1, spellcasting: [] });
        const { fixture, cmp } = await openBox();
        await vi.advanceTimersByTimeAsync(PAUSE);
        expect(fake.previewCharacterCalls.length).toBe(1);

        cmp.fullForm.patchValue({ race: '' });
        fixture.detectChanges();
        cmp.picks.hitPointsRolls.set([2, 2]);
        await vi.advanceTimersByTimeAsync(PAUSE * 3);
        expect(fake.previewCharacterCalls.length).toBe(1);
        expect(cmp.server.hitPointsFromEffects()).toBeNull();
      });
    });

    it('asks for a class before offering hit-point dice', async () => {
      configure({ id: 'camp-1' });
      const { fixture, el } = await render();
      // eslint-disable-next-line @typescript-eslint/no-explicit-any
      const cmp = fixture.componentInstance as any;
      cmp.fullForm.patchValue({ level: 3, hitPointsMethod: 'rolled' });
      fixture.detectChanges();
      await openStep(fixture, 'Habilidades');
      expect(el.querySelector('app-hit-points-rolls')).toBeNull();
      expect(el.textContent).toContain('Escolha a classe no passo Básico');
    });

    async function openKnock(fixture: ComponentFixture<CharacterEditor>, el: HTMLElement) {
      // eslint-disable-next-line @typescript-eslint/no-explicit-any
      const cmp = fixture.componentInstance as any;
      cmp.fullForm.patchValue({ className: 'class:wizard', level: 3 });
      fixture.detectChanges();
      await openStep(fixture, 'Magias');
      const help = el.querySelector<HTMLButtonElement>(
        'button[aria-label="Descrição de Mísseis Mágicos"]',
      )!;
      help.focus();
      help.click();
      await nextTurn();
      await fixture.whenStable();
      fixture.detectChanges();
      return help;
    }

    it('opens the spell description in a dialog, fetched once per spell, and gives focus back on close', async () => {
      configure({ id: 'camp-1' });
      const { fixture, el } = await render();
      const help = await openKnock(fixture, el);

      const dialog = document.querySelector('app-spell-details')!;
      expect(dialog.textContent).toContain('Alcance');
      expect(dialog.textContent).toContain('18\u00a0m');
      expect(dialog.querySelector('[lang=en]')).not.toBeNull();
      expect(fake.loadSpellDetailsCalls).toEqual(['spell:magic-missile']);

      Array.from(dialog.querySelectorAll('button'))
        .find((b) => b.textContent?.trim() === 'Fechar')!
        .click();
      // Animations are off in unit tests (src/test-providers.ts): the dialog is gone after one turn.
      await nextTurn();
      fixture.detectChanges();
      expect(document.querySelector('app-spell-details')).toBeNull();
      expect(document.activeElement).toBe(help);

      help.click();
      await nextTurn();
      fixture.detectChanges();
      expect(fake.loadSpellDetailsCalls.length).toBe(1);
    });

    it('asks again after a failed fetch', async () => {
      configure({ id: 'camp-1' });
      fake.loadSpellDetailsFn = () => Promise.reject(new Error('offline'));
      const { fixture, el } = await render();
      await openKnock(fixture, el);
      expect(document.querySelector('app-spell-details [role=alert]')).not.toBeNull();
      expect(fake.loadSpellDetailsCalls.length).toBe(1);
    });
  });

  describe('a character made for a player to claim (MR-049)', () => {
    function fill(cmp: {
      fullForm: { patchValue(v: object): void };
      picks: { selectedSkills: { set(v: Set<string>): void } };
    }): void {
      cmp.fullForm.patchValue({
        name: 'Kai',
        race: 'race:gnome',
        className: 'class:wizard',
        level: 1,
        background: 'background:acolyte',
      });
      cmp.picks.selectedSkills.set(new Set(['skill:arcana', 'skill:history']));
    }

    it("opens the editor in the master's mode, titled and labelled for the reserve, with the banner", async () => {
      configure({ id: 'camp-1' }, { reserved: true });
      const { el } = await render();

      expect(el.querySelector('h1')?.textContent).toContain('Criar personagem para um jogador');
      expect(el.querySelector('.editor__reserved')?.textContent).toContain('Personagem reservado.');
      expect(el.querySelector('.editor__reserved')?.textContent).toContain('Ninguém é dono ainda');
      expect(el.querySelector('.editor__primary')?.textContent).toContain('Salvar como reservado');
      // The master's scores are free: the table's ways of making them are for a player.
      expect(fake.loadAbilityTableCalls).toEqual([]);
    });

    it('saves it as reserved, with a key of its own, and goes back to the list where its link is made', async () => {
      configure({ id: 'camp-1' }, { reserved: true });
      const { fixture } = await render();
      const navigate = vi.spyOn(TestBed.inject(Router), 'navigate').mockResolvedValue(true);
      // eslint-disable-next-line @typescript-eslint/no-explicit-any
      const cmp = fixture.componentInstance as any;
      fill(cmp);

      await cmp.submitting.submit();

      expect(fake.createCharacterCalls.length).toBe(1);
      expect(fake.createCharacterCalls[0]).toMatchObject({
        campaignId: 'camp-1',
        kind: 'player',
        forPlayer: true,
      });
      expect(fake.createCharacterCalls[0].idempotencyKey).toMatch(/^[0-9a-f-]{36}$/);
      expect(navigate).toHaveBeenCalledWith(['/campaigns', 'camp-1']);
    });

    it("previews the draft as a reserved one, which the master's rules allow", async () => {
      configure({ id: 'camp-1' }, { reserved: true });
      fake.previewCharacterFn = () =>
        Promise.resolve({ hitPointsMax: 20, hitPointsFromEffects: 1, spellcasting: [] });
      const { fixture } = await render();
      // eslint-disable-next-line @typescript-eslint/no-explicit-any
      const cmp = fixture.componentInstance as any;
      vi.useFakeTimers();
      try {
        cmp.fullForm.patchValue({
          race: 'race:gnome',
          className: 'class:wizard',
          level: 3,
          hitPointsMethod: 'rolled',
          abilities: { con: 14 },
        });
        cmp.picks.hitPointsRolls.set([4, 3]);
        fixture.detectChanges();
        await openStep(fixture, 'Habilidades');
        await vi.advanceTimersByTimeAsync(300);
      } finally {
        vi.useRealTimers();
      }

      expect(fake.previewCharacterCalls.length).toBe(1);
      expect(fake.previewCharacterCalls[0]).toMatchObject({ kind: 'player', forPlayer: true });
    });

    it('an ordinary player character carries no flag and no banner', async () => {
      configure({ id: 'camp-1' });
      const { fixture, el } = await render();
      vi.spyOn(TestBed.inject(Router), 'navigate').mockResolvedValue(true);
      // eslint-disable-next-line @typescript-eslint/no-explicit-any
      const cmp = fixture.componentInstance as any;
      fill(cmp);

      await cmp.submitting.submit();

      expect(el.querySelector('.editor__reserved')).toBeNull();
      expect(fake.createCharacterCalls[0].forPlayer).toBeUndefined();
    });

    it('editing a reserved character shows the banner too, and saves as any edit', async () => {
      configure({ id: 'camp-1', characterId: 'kai' });
      fake.loadCharacterForEditFn = () =>
        Promise.resolve({ ...fullSheetFor({ name: 'Kai' }), reserved: true });
      const { el } = await render();

      expect(el.querySelector('.editor__reserved')?.textContent).toContain('Personagem reservado.');
      expect(el.querySelector('.editor__primary')?.textContent).toContain('Salvar ficha');
    });
  });
});

describe('CharacterEditor, "Sair" with something typed (#1641)', () => {
  let location: ReturnType<typeof stubAssign>;
  beforeEach(() => (location = stubAssign()));
  afterEach(() => location.restore());

  for (const [label, leave] of [
    ['Continuar editando', false],
    ['Sair e descartar', true],
  ] as const) {
    it(`asks first: "${label}"`, async () => {
      const session = fakeSession();
      TestBed.configureTestingModule({
        imports: [CharacterEditor],
        providers: [
          provideRouter([]),
          session.provider,
          { provide: CharacterEditorSource, useClass: FakeCharacterEditorSource },
          { provide: ActivatedRoute, useValue: routeParams({ id: 'camp-1' }) },
        ],
      });
      const auth = TestBed.inject(AuthService);
      await auth.refresh();
      const fixture = TestBed.createComponent(CharacterEditor);
      const settle = async () => {
        fixture.detectChanges();
        await nextTurn();
        await fixture.whenStable();
        fixture.detectChanges();
      };
      await settle();
      const el = fixture.nativeElement as HTMLElement;
      const field = el.querySelector<HTMLInputElement>('input[formcontrolname="name"]')!;
      field.value = 'Ilva';
      field.dispatchEvent(new Event('input'));
      await settle();
      const out = auth.signOut();
      await settle();
      Array.from(el.querySelectorAll('button'))
        .find((b) => b.textContent?.trim() === label)!
        .click();
      await out;
      expect(session.calls.includes('SignOut')).toBe(leave);
      expect(field.value).toBe('Ilva');
    });
  }
});

describe('CharacterEditor: what an NPC gives when defeated (E7-11, MR-016)', () => {
  let fake: FakeCharacterEditorSource;
  const nbsp = '\u00a0';

  function configure(params: Record<string, string>): void {
    TestBed.configureTestingModule({
      imports: [CharacterEditor],
      providers: [
        provideRouter([]),
        { provide: CharacterEditorSource, useClass: FakeCharacterEditorSource },
        { provide: ActivatedRoute, useValue: routeParams(params) },
      ],
    });
    fake = TestBed.inject(CharacterEditorSource) as unknown as FakeCharacterEditorSource;
  }

  async function render() {
    const fixture = TestBed.createComponent(CharacterEditor);
    fixture.detectChanges();
    await nextTurn();
    await fixture.whenStable();
    fixture.detectChanges();
    return { fixture, el: fixture.nativeElement as HTMLElement };
  }

  const defeat = (el: HTMLElement) => el.querySelector('app-defeat-xp');
  // eslint-disable-next-line @typescript-eslint/no-explicit-any
  const cmp = (fixture: ComponentFixture<CharacterEditor>) => fixture.componentInstance as any;

  const fullNpc = (over: object = {}): CharacterForEdit => ({
    kind: 'enemy',
    revision: 4,
    blocked: null,
    sheetLocked: false,
    basic: null,
    full: {
      name: 'Capitão Goblin',
      race: 'race:gnome',
      subrace: '',
      className: 'class:wizard',
      subclassName: '',
      customSubclassName: '',
      level: 3,
      background: 'background:acolyte',
      customBackgroundName: '',
      customBackgroundSkills: null,
      customBackgroundProficiencies: [],
      customBackgroundFeatureName: '',
      customBackgroundFeatureText: '',
      customBackgroundEquipment: '',
      extraClasses: [],
      skillProficiencies: [],
      expertiseSkillKeys: [],
      abilities: { str: 10, dex: 10, con: 10, int: 10, wis: 10, cha: 10 },
      extraAbilityBonuses: { str: 0, dex: 0, con: 0, int: 0, wis: 0, cha: 0 },
      itemAbilityScores: { str: null, dex: null, con: null, int: null, wis: null, cha: null },
      hitPointsMethod: 'average',
      hitPointsRolls: [],
      isCaster: false,
      cantrips: [],
      spellsKnown: [],
      spellsPrepared: [],
      armor: '',
      shield: false,
      weapons: [],
      equipmentText: '',
      languagesText: '',
      toolProficienciesText: '',
      experiencePoints: 0,
      challengeRating: '1',
      xpValue: 200,
      portraitImageId: '',
      alignment: '',
      customFeaturesText: '',
      featureChoiceKeys: [],
      featureChoiceText: {},
      cuttingWordsAsk: 'only-attacks',
      ...over,
    },
  });

  describe('an enemy or a boss (full sheet)', () => {
    it('starts at ND 0 and 10 XP, so nobody is left without a number', async () => {
      configure({ id: 'camp-1', kind: 'enemy' });
      const { fixture, el } = await render();
      expect(defeat(el)).not.toBeNull();
      expect(cmp(fixture).fullForm.controls.challengeRating.value).toBe('0');
      expect(cmp(fixture).fullForm.controls.xpValue.value).toBe(10);
      expect(el.textContent).toContain(
        'Só você vê o ND e o XP. Os jogadores só ganham o XP quando o combate acaba e você dá.',
      );
    });

    it('has no "Pontos de experiência" of its own: an NPC has no XP to level with', async () => {
      configure({ id: 'camp-1', kind: 'boss' });
      const { el } = await render();
      expect(el.textContent).toContain('XP ao derrotar');
      expect(el.textContent).not.toContain('Pontos de experiência');
    });

    it('sends the ND and the XP it was given, with the table at hand', async () => {
      configure({ id: 'camp-1', kind: 'enemy' });
      const { fixture } = await render();
      cmp(fixture).fullForm.patchValue({
        name: 'Capitão',
        race: 'race:gnome',
        className: 'class:wizard',
        background: 'background:acolyte',
        challengeRating: '1',
        xpValue: 200,
      });
      await cmp(fixture).submitting.submit();

      const req = fake.createCharacterCalls[0];
      expect(req.kind).toBe('enemy');
      expect(req.full?.challengeRating).toBe('1');
      expect(req.full?.xpValue).toBe(200);
    });

    it('reads the saved ND and XP, and sends them back on an edit', async () => {
      configure({ id: 'camp-1', characterId: 'char-1' });
      fake.loadCharacterForEditFn = () => Promise.resolve(fullNpc());
      const { fixture, el } = await render();
      expect(cmp(fixture).fullForm.controls.challengeRating.value).toBe('1');
      expect(el.querySelector<HTMLInputElement>('app-defeat-xp input')?.value).toBe('200');

      await cmp(fixture).submitting.submit();
      const req = fake.updateCharacterCalls[0];
      expect(req.full?.challengeRating).toBe('1');
      expect(req.full?.xpValue).toBe(200);
    });

    it('refuses an XP outside 0 to 1.000.000 and lists it among what to fix', async () => {
      configure({ id: 'camp-1', characterId: 'char-1' });
      fake.loadCharacterForEditFn = () => Promise.resolve(fullNpc({ xpValue: 1_000_001 }));
      const { fixture } = await render();
      await cmp(fixture).submitting.submit();
      expect(fake.updateCharacterCalls).toHaveLength(0);
      expect(cmp(fixture).draft.invalidSummary()).toContain('XP ao derrotar');
    });
  });

  describe('a minion (short sheet)', () => {
    it('has the "Ao ser derrotado" section, at ND 0 and 10 XP', async () => {
      configure({ id: 'camp-1', kind: 'minion' });
      const { fixture, el } = await render();
      expect(el.querySelector('#defeat-heading')?.textContent).toBe('Ao ser derrotado');
      expect(el.textContent).toContain(
        'O XP que o grupo ganha quando este NPC é derrotado. Só você vê o ND e o XP.',
      );
      expect(cmp(fixture).basicForm.controls.challengeRating.value).toBe('0');
      expect(cmp(fixture).basicForm.controls.xpValue.value).toBe(10);
    });

    it('sends the ND and the XP when it is created', async () => {
      configure({ id: 'camp-1', kind: 'minion' });
      const { fixture } = await render();
      cmp(fixture).basicForm.patchValue({ name: 'Goblin', challengeRating: '1/4', xpValue: 50 });
      await cmp(fixture).submitting.submit();
      expect(fake.createCharacterCalls[0].basic).toMatchObject({
        challengeRating: '1/4',
        xpValue: 50,
      });
    });

    it('does not wipe the ND and the XP when an edit is saved', async () => {
      configure({ id: 'camp-1', characterId: 'char-9' });
      fake.loadCharacterForEditFn = () =>
        Promise.resolve({
          kind: 'minion',
          revision: 2,
          blocked: null,
          sheetLocked: false,
          full: null,
          basic: {
            name: 'Goblin',
            hitPointsMax: 7,
            armorClass: 15,
            speedFt: 30,
            initiativeBonus: 2,
            attacks: [],
            legacyDamage: '',
            legacyAttackBonus: 0,
            description: '',
            challengeRating: '1/4',
            xpValue: 50,
            portraitImageId: '',
            size: 0,
          },
        });
      const { fixture } = await render();
      await cmp(fixture).submitting.submit();
      expect(fake.updateCharacterCalls[0].basic).toMatchObject({
        challengeRating: '1/4',
        xpValue: 50,
      });
    });

    it('asks for the XP when it is left empty', async () => {
      configure({ id: 'camp-1', kind: 'minion' });
      const { fixture } = await render();
      cmp(fixture).basicForm.patchValue({ name: 'Goblin', xpValue: null });
      await cmp(fixture).submitting.submit();
      expect(fake.createCharacterCalls).toHaveLength(0);
      expect(cmp(fixture).draft.invalidSummary()).toContain('XP ao derrotar');
    });
  });

  it('shows a story NPC no ND and no XP, and keeps none', async () => {
    configure({ id: 'camp-1', kind: 'story' });
    const { fixture, el } = await render();
    expect(defeat(el)).toBeNull();
    cmp(fixture).basicForm.patchValue({ name: 'Velha Odra' });
    await cmp(fixture).submitting.submit();
    expect(fake.createCharacterCalls[0].basic).toMatchObject({ challengeRating: '', xpValue: 0 });
  });

  describe('a player character', () => {
    it('never shows the ND or the XP it gives', async () => {
      configure({ id: 'camp-1' });
      const { el } = await render();
      expect(defeat(el)).toBeNull();
      expect(el.textContent).not.toContain('XP ao derrotar');
      // Typed by the player while the sheet is a draft.
      expect(el.textContent).toContain('Pontos de experiência');
    });

    it('sends no ND and no defeat XP', async () => {
      configure({ id: 'camp-1' });
      const { fixture } = await render();
      cmp(fixture).fullForm.patchValue({
        name: 'Pensantus',
        race: 'race:gnome',
        className: 'class:wizard',
        background: 'background:acolyte',
      });
      await cmp(fixture).submitting.submit();
      expect(fake.createCharacterCalls[0].full).toMatchObject({ challengeRating: '', xpValue: 0 });
    });

    it('shows the XP as a number to read once the sheet is locked, and keeps it on save (MR-016: only awards change it)', async () => {
      configure({ id: 'camp-1', characterId: 'char-1' });
      fake.loadCharacterForEditFn = () =>
        Promise.resolve(fullNpc({ experiencePoints: 2716, challengeRating: '', xpValue: 0 })).then(
          (v) => ({ ...v, kind: 'player' as const, sheetLocked: true }),
        );
      const { fixture, el } = await render();

      expect(el.querySelector('.xp-read__value')?.textContent).toBe(`2.716${nbsp}XP`);
      expect(el.textContent).toContain('Só os prêmios do mestre mudam o XP.');
      expect(el.querySelector('input[formcontrolname="experiencePoints"]')).toBeNull();

      await cmp(fixture).submitting.submit();
      expect(fake.updateCharacterCalls[0].full?.experiencePoints).toBe(2716);
    });
  });
});

// MR-031 (E8-08): the NPC's portrait. The form carries its ID through every
// rebuild, so saving an NPC never loses it: the short form once dropped it.
describe('CharacterEditor, the NPC portrait', () => {
  let fake: FakeCharacterEditorSource;
  const images = [
    galleryImage('img-1', 'Retrato da Mira'),
    galleryImage('img-2', 'Capitão Goblin'),
  ];

  function configure(params: Record<string, string>): void {
    TestBed.configureTestingModule({
      imports: [CharacterEditor],
      providers: [
        provideRouter([]),
        { provide: CharacterEditorSource, useClass: FakeCharacterEditorSource },
        { provide: ActivatedRoute, useValue: routeParams(params) },
        {
          provide: GalleryClient,
          useValue: { list: () => Promise.resolve({ images, usage: galleryUsage(images) }) },
        },
      ],
    });
    fake = TestBed.inject(CharacterEditorSource) as unknown as FakeCharacterEditorSource;
  }

  async function render() {
    const fixture = TestBed.createComponent(CharacterEditor);
    fixture.detectChanges();
    await nextTurn();
    await fixture.whenStable();
    fixture.detectChanges();
    return { fixture, el: fixture.nativeElement as HTMLElement };
  }

  // eslint-disable-next-line @typescript-eslint/no-explicit-any
  const cmp = (fixture: ComponentFixture<CharacterEditor>) => fixture.componentInstance as any;

  const basicNpc = (portraitImageId: string): CharacterForEdit => ({
    kind: 'story',
    revision: 2,
    blocked: null,
    sheetLocked: false,
    full: null,
    basic: {
      name: 'Mira',
      hitPointsMax: 9,
      armorClass: 11,
      speedFt: 30,
      initiativeBonus: 2,
      attacks: [],
      legacyDamage: '',
      legacyAttackBonus: 0,
      description: '',
      challengeRating: '',
      xpValue: 0,
      portraitImageId,
      size: 0,
    },
  });

  it('shows "Retrato" on the short form of a new NPC, with the initials and "Escolher retrato"', async () => {
    configure({ id: 'camp-1', kind: 'story' });
    const { fixture, el } = await render();
    cmp(fixture).basicForm.patchValue({ name: 'Aldo' });
    fixture.detectChanges();
    const field = el.querySelector('app-portrait-field')!;
    expect(field.textContent).toContain('Retrato');
    expect(field.querySelector('.pt__initials')?.textContent).toBe('AL');
    expect(field.textContent).toContain('Escolher retrato');
  });

  it('keeps the portrait when the short form is saved: an edit that touches nothing else sends the same image', async () => {
    configure({ id: 'camp-1', characterId: 'char-1' });
    fake.loadCharacterForEditFn = () => Promise.resolve(basicNpc('img-1'));
    const { fixture, el } = await render();
    expect(el.querySelector('app-portrait-field img')?.getAttribute('src')).toBe('/images/img-1');

    cmp(fixture).basicForm.patchValue({ hitPointsMax: 12 });
    await cmp(fixture).submitting.submit();
    expect(fake.updateCharacterCalls).toHaveLength(1);
    expect(fake.updateCharacterCalls[0].basic).toMatchObject({
      hitPointsMax: 12,
      portraitImageId: 'img-1',
    });
  });

  it('saves a portrait chosen on a new NPC, a changed one and a removed one', async () => {
    configure({ id: 'camp-1', kind: 'story' });
    const { fixture } = await render();
    cmp(fixture).basicForm.patchValue({ name: 'Mira', portraitImageId: 'img-2' });
    await cmp(fixture).submitting.submit();
    expect(fake.createCharacterCalls[0].basic).toMatchObject({ portraitImageId: 'img-2' });

    TestBed.resetTestingModule();
    configure({ id: 'camp-1', characterId: 'char-1' });
    fake.loadCharacterForEditFn = () => Promise.resolve(basicNpc('img-1'));
    const second = await render();
    cmp(second.fixture).basicForm.controls.portraitImageId.setValue('img-2');
    await cmp(second.fixture).submitting.submit();
    expect(fake.updateCharacterCalls[0].basic).toMatchObject({ portraitImageId: 'img-2' });

    TestBed.resetTestingModule();
    configure({ id: 'camp-1', characterId: 'char-1' });
    fake.loadCharacterForEditFn = () => Promise.resolve(basicNpc('img-1'));
    const third = await render();
    cmp(third.fixture).basicForm.controls.portraitImageId.setValue('');
    await cmp(third.fixture).submitting.submit();
    expect(fake.updateCharacterCalls[0].basic).toMatchObject({ portraitImageId: '' });
  });

  describe('an enemy or a boss (the full form)', () => {
    const enemy = (portraitImageId: string): CharacterForEdit => {
      const base = basicNpc('');
      return {
        ...base,
        kind: 'enemy',
        basic: null,
        full: {
          name: 'Capitão Goblin',
          race: 'race:gnome',
          subrace: '',
          className: 'class:wizard',
          subclassName: '',
          customSubclassName: '',
          level: 3,
          background: 'background:acolyte',
          customBackgroundName: '',
          customBackgroundSkills: null,
          customBackgroundProficiencies: [],
          customBackgroundFeatureName: '',
          customBackgroundFeatureText: '',
          customBackgroundEquipment: '',
          extraClasses: [],
          skillProficiencies: [],
          expertiseSkillKeys: [],
          abilities: { str: 10, dex: 10, con: 10, int: 10, wis: 10, cha: 10 },
          extraAbilityBonuses: { str: 0, dex: 0, con: 0, int: 0, wis: 0, cha: 0 },
          itemAbilityScores: { str: null, dex: null, con: null, int: null, wis: null, cha: null },
          hitPointsMethod: 'average',
          hitPointsRolls: [],
          isCaster: false,
          cantrips: [],
          spellsKnown: [],
          spellsPrepared: [],
          armor: '',
          shield: false,
          weapons: [],
          equipmentText: '',
          languagesText: '',
          toolProficienciesText: '',
          experiencePoints: 0,
          challengeRating: '1',
          xpValue: 200,
          portraitImageId,
          alignment: '',
          customFeaturesText: '',
          featureChoiceKeys: [],
          featureChoiceText: {},
          cuttingWordsAsk: 'only-attacks',
        },
      };
    };

    it('shows "Retrato" on the Básico step of an enemy, and not for a player', async () => {
      configure({ id: 'camp-1', characterId: 'char-1' });
      fake.loadCharacterForEditFn = () => Promise.resolve(enemy('img-2'));
      const { el } = await render();
      expect(el.querySelector('app-portrait-field')?.textContent).toContain('Trocar retrato');

      TestBed.resetTestingModule();
      configure({ id: 'camp-1' });
      const player = await render();
      expect(player.el.querySelector('app-portrait-field')).toBeNull();
    });

    it('keeps the portrait when the enemy is saved, and saves a new one', async () => {
      configure({ id: 'camp-1', characterId: 'char-1' });
      fake.loadCharacterForEditFn = () => Promise.resolve(enemy('img-2'));
      const { fixture } = await render();
      await cmp(fixture).submitting.submit();
      expect(fake.updateCharacterCalls[0].full).toMatchObject({ portraitImageId: 'img-2' });

      cmp(fixture).fullForm.controls.portraitImageId.setValue('img-1');
      await cmp(fixture).submitting.submit();
      expect(fake.updateCharacterCalls[1].full).toMatchObject({ portraitImageId: 'img-1' });
    });
  });
});

describe("CharacterEditor, a player making a new sheet by the table's rules (RN-24)", () => {
  let fake: FakeCharacterEditorSource;

  const table: AbilityTableVm = {
    standardArray: true,
    pointBuy: true,
    rolled4d6: true,
    typed: true,
    standardValues: [15, 14, 13, 12, 10, 8],
    pointBuyCosts: [0, 1, 2, 3, 4, 5, 7, 9],
    pointBuyMinScore: 8,
    pointBuyBudget: 27,
    typedMin: 3,
    typedMax: 18,
    hitPoints: 'player_chooses',
    physicalDice: false,
    diceForced: false,
    rolls: null,
  };

  function configure(
    params: Record<string, string>,
    abilityTable: AbilityTableVm | null = table,
  ): void {
    TestBed.configureTestingModule({
      imports: [CharacterEditor],
      providers: [
        provideRouter([]),
        { provide: CharacterEditorSource, useClass: FakeCharacterEditorSource },
        { provide: ActivatedRoute, useValue: routeParams(params) },
      ],
    });
    fake = TestBed.inject(CharacterEditorSource) as unknown as FakeCharacterEditorSource;
    fake.abilityTable = abilityTable;
  }

  async function render() {
    const fixture = TestBed.createComponent(CharacterEditor);
    fixture.detectChanges();
    await nextTurn();
    await fixture.whenStable();
    fixture.detectChanges();
    return { fixture, el: fixture.nativeElement as HTMLElement };
  }

  function fillBasics(cmp: any): void {
    cmp.fullForm.patchValue({
      name: 'Ícaro',
      race: 'race:gnome',
      className: 'class:wizard',
      background: 'background:acolyte',
    });
  }

  it("asks for the table's ways for a player", async () => {
    configure({ id: 'camp-1' });
    await render();
    expect(fake.loadAbilityTableCalls).toEqual(['camp-1']);
  });

  it("reads the table's ways again when the step says its rules changed, and the step offers the new ones", async () => {
    configure({ id: 'camp-1' });
    const { fixture } = await render();
    expect(fake.loadAbilityTableCalls).toEqual(['camp-1']);
    fake.abilityTable = { ...table, physicalDice: true, diceForced: true };
    await (
      fixture.componentInstance as unknown as { rereadAbilityTable(): Promise<void> }
    ).rereadAbilityTable();
    expect(fake.loadAbilityTableCalls).toEqual(['camp-1', 'camp-1']);
    expect(
      (
        fixture.componentInstance as unknown as { abilityTable(): AbilityTableVm | null }
      ).abilityTable()?.physicalDice,
    ).toBe(true);
  });

  it("does not ask for the table's ways for an NPC of the master", async () => {
    configure({ id: 'camp-1', kind: 'enemy' });
    await render();
    expect(fake.loadAbilityTableCalls).toEqual([]);
  });

  it('shows the methods in place of the free fields, and keeps the free ones where there is no table', async () => {
    configure({ id: 'camp-1' });
    const { fixture, el } = await render();
    // eslint-disable-next-line @typescript-eslint/no-explicit-any
    (fixture.componentInstance as any).stepper?.goTo?.(1);
    fixture.detectChanges();
    expect(el.querySelector('app-table-ability-scores')).not.toBeNull();
    expect(el.querySelector('app-ability-scores')).toBeNull();
    expect(el.textContent).toContain('Escolha como fazer os seis valores');

    TestBed.resetTestingModule();
    configure({ id: 'camp-1' }, null);
    const free = await render();
    await openStep(free.fixture, 'Habilidades');
    expect(free.el.querySelector('app-table-ability-scores')).toBeNull();
    expect(free.el.querySelector('app-ability-scores')).not.toBeNull();
  });

  it('sends the chosen method with the sheet, and refuses to save while it is not complete', async () => {
    configure({ id: 'camp-1' });
    const { fixture } = await render();
    // eslint-disable-next-line @typescript-eslint/no-explicit-any
    const cmp = fixture.componentInstance as any;
    fillBasics(cmp);
    fixture.detectChanges();
    await nextTurn();

    // The standard array is the first way: nothing is placed yet.
    expect(cmp.abilityMethod()).toBe('standard_array');
    expect(cmp.draft.abilitiesIncomplete()).toBe(true);
    await cmp.submitting.submit();
    expect(fake.createCharacterCalls).toHaveLength(0);
    expect(cmp.draft.invalidSummary()).toContain('coloque cada valor do conjunto numa habilidade');

    // Typed values: complete, and the method goes with the request.
    const step = fixture.nativeElement.querySelector('app-table-ability-scores') as HTMLElement;
    const typed = Array.from(
      step.querySelectorAll<HTMLInputElement>('input[name="ability-method"]'),
    ).find((i) => i.closest('label')?.textContent?.includes('Digitar'))!;
    typed.click();
    fixture.detectChanges();
    await nextTurn();
    cmp.fullForm
      .get('abilities')
      ?.patchValue({ str: 12, dex: 14, con: 13, int: 8, wis: 16, cha: 10 });
    fixture.detectChanges();
    await cmp.submitting.submit();
    expect(fake.createCharacterCalls).toHaveLength(1);
    expect(fake.createCharacterCalls[0].abilityMethod).toBe('typed');
    expect(fake.createCharacterCalls[0].full?.abilities).toMatchObject({
      str: 12,
      dex: 14,
      wis: 16,
    });
  });

  it("shows the server's refusal of the scores by its reason", async () => {
    configure({ id: 'camp-1' });
    const { fixture } = await render();
    // eslint-disable-next-line @typescript-eslint/no-explicit-any
    const cmp = fixture.componentInstance as any;
    fillBasics(cmp);
    fixture.detectChanges();
    const step = fixture.nativeElement.querySelector('app-table-ability-scores') as HTMLElement;
    Array.from(step.querySelectorAll<HTMLInputElement>('input[name="ability-method"]'))
      .find((i) => i.closest('label')?.textContent?.includes('Digitar'))!
      .click();
    fixture.detectChanges();
    await nextTurn();
    fake.createCharacterFn = () =>
      Promise.reject(
        new ConnectError('x', Code.FailedPrecondition, undefined, [
          {
            desc: AbilityScoresRefusalSchema,
            value: create(AbilityScoresRefusalSchema, {
              reason: AbilityScoresRefusalReason.METHOD_NOT_ALLOWED,
            }),
          },
        ]),
      );
    await cmp.submitting.submit();
    fixture.detectChanges();
    expect(cmp.saving.state()).toEqual({
      status: 'error',
      message: 'O mestre não liberou esse jeito de fazer as habilidades nesta mesa. Escolha outro.',
    });
  });

  it("offers only the hit points the table's rule allows, and starts on the one it leaves", async () => {
    configure({ id: 'camp-1' }, { ...table, hitPoints: 'roll' });
    const { fixture, el } = await render();
    // eslint-disable-next-line @typescript-eslint/no-explicit-any
    const cmp = fixture.componentInstance as any;
    expect(cmp.fullForm.controls.hitPointsMethod.value).toBe('rolled');
    expect(el.querySelector('mat-radio-group.hp-methods')).toBeNull();
    expect(el.textContent).toContain(
      'A mesa pede que os pontos de vida dos níveis acima do 1º sejam rolados: a média não é oferecida.',
    );

    TestBed.resetTestingModule();
    configure({ id: 'camp-1' }, { ...table, hitPoints: 'average' });
    const avg = await render();
    // eslint-disable-next-line @typescript-eslint/no-explicit-any
    expect((avg.fixture.componentInstance as any).fullForm.controls.hitPointsMethod.value).toBe(
      'average',
    );
    expect(avg.el.querySelector('mat-radio-group.hp-methods')).toBeNull();
    expect(avg.el.textContent).toContain(
      'A mesa usa a média nos pontos de vida: o dado não é oferecido.',
    );

    TestBed.resetTestingModule();
    configure({ id: 'camp-1' });
    const both = await render();
    expect(both.el.querySelectorAll('mat-radio-group.hp-methods mat-radio-button')).toHaveLength(2);
  });

  it("says the table's hit points rule when the server refuses a new sheet for it", async () => {
    configure({ id: 'camp-1' });
    const { fixture } = await render();
    // eslint-disable-next-line @typescript-eslint/no-explicit-any
    const cmp = fixture.componentInstance as any;
    fillBasics(cmp);
    fixture.detectChanges();
    const step = fixture.nativeElement.querySelector('app-table-ability-scores') as HTMLElement;
    Array.from(step.querySelectorAll<HTMLInputElement>('input[name="ability-method"]'))
      .find((i) => i.closest('label')?.textContent?.includes('Digitar'))!
      .click();
    fixture.detectChanges();
    await nextTurn();
    fake.createCharacterFn = () =>
      Promise.reject(
        new ConnectError('x', Code.FailedPrecondition, undefined, [
          {
            desc: LevelUpRefusalSchema,
            value: create(LevelUpRefusalSchema, { reason: LevelUpRefusalReason.HIT_POINTS_RULE }),
          },
        ]),
      );
    await cmp.submitting.submit();
    expect(cmp.saving.state().message).toContain(
      'A mesa decidiu como se ganham os pontos de vida dos níveis acima do 1º',
    );
  });

  it('a player editing their own draft keeps the method its scores were made by, with its limits', async () => {
    configure({ id: 'camp-1', characterId: 'ch-1' });
    fake.abilityTable = table;
    fake.loadCharacterForEditFn = () =>
      Promise.resolve({
        kind: 'player' as const,
        revision: 2,
        blocked: null,
        sheetLocked: false,
        full: null,
        basic: null,
        abilityOrigin: { method: 'point_buy' as const, rolls: null },
      });
    const { el } = await render();
    expect(fake.loadAbilityTableCalls).toEqual(['camp-1']);
    expect(el.querySelector('app-table-ability-scores')).not.toBeNull();
    expect(el.querySelector('app-ability-scores')).toBeNull();
    expect(el.textContent).toContain('Os valores desta ficha foram feitos por este jeito');

    // The master (no table), or a sheet without a recorded method, keeps the free editor.
    TestBed.resetTestingModule();
    configure({ id: 'camp-1', characterId: 'ch-1' }, null);
    fake.loadCharacterForEditFn = () =>
      Promise.resolve({
        kind: 'player' as const,
        revision: 2,
        blocked: null,
        sheetLocked: false,
        full: null,
        basic: null,
        abilityOrigin: { method: 'point_buy' as const, rolls: null },
      });
    const free = await render();
    await openStep(free.fixture, 'Habilidades');
    expect(free.el.querySelector('app-table-ability-scores')).toBeNull();
    expect(free.el.querySelector('app-ability-scores')).not.toBeNull();
  });
});

describe("CharacterEditor, the master's switches (RN-23: an option switched off, and the live content hint)", () => {
  let fake: FakeCharacterEditorSource;
  let watcher = fakeContentWatcher();

  function configure(params: Record<string, string>): void {
    watcher = fakeContentWatcher();
    TestBed.overrideComponent(CharacterEditor, { set: { providers: [watcher.provider] } });
    TestBed.configureTestingModule({
      imports: [CharacterEditor],
      providers: [
        provideRouter([]),
        { provide: CharacterEditorSource, useClass: FakeCharacterEditorSource },
        { provide: ActivatedRoute, useValue: routeParams(params) },
      ],
    });
    fake = TestBed.inject(CharacterEditorSource) as unknown as FakeCharacterEditorSource;
  }

  async function render() {
    const fixture = TestBed.createComponent(CharacterEditor);
    fixture.detectChanges();
    await nextTurn();
    await fixture.whenStable();
    fixture.detectChanges();
    return { fixture, el: fixture.nativeElement as HTMLElement };
  }

  const withElf = (): RulesCatalogVm => ({
    ...catalog(),
    races: [
      ...catalog().races,
      {
        key: 'race:elf',
        namePt: 'Elfo',
        constitutionBonus: 0,
        subraces: [],
        choiceBonuses: [],
        fromTable: false,
        archived: false,
        off: false,
      },
    ],
  });

  function switchedOff(key: string): ConnectError {
    return new ConnectError('x', Code.FailedPrecondition, undefined, [
      {
        desc: CharacterBlockedSchema,
        value: create(CharacterBlockedSchema, {
          reason: CharacterBlockedReason.SWITCHED_OFF_CONTENT,
          contentKey: key,
        }),
      },
    ]);
  }

  it('reads the lists again when the table changed, keeps what was typed, and says the lists were updated', async () => {
    configure({ id: 'camp-1' });
    const { fixture, el } = await render();
    // eslint-disable-next-line @typescript-eslint/no-explicit-any
    const cmp = fixture.componentInstance as any;
    expect(watcher.following()).toBe('camp-1');
    cmp.fullForm.patchValue({ name: 'Ícaro', race: 'race:gnome' });
    fake.loadCatalogFn = () => Promise.resolve(withElf());
    watcher.hint();
    await nextTurn();
    fixture.detectChanges();
    expect(cmp.state().catalog.races.map((r: { key: string }) => r.key)).toEqual([
      'race:gnome',
      'race:elf',
    ]);
    expect(el.querySelector('[role="status"].mr-notice')?.textContent).toContain(
      'O mestre mudou as opções da mesa',
    );
    expect(cmp.fullForm.value.name).toBe('Ícaro');
    expect(cmp.fullForm.value.race).toBe('race:gnome');
  });

  it('says nothing when the lists are the same ones', async () => {
    configure({ id: 'camp-1' });
    const { fixture, el } = await render();
    watcher.hint();
    await nextTurn();
    fixture.detectChanges();
    expect(el.textContent).not.toContain('O mestre mudou as opções da mesa');
  });

  it('takes the class hit die the master changed, though no key, name or switch moved, and says nothing', async () => {
    configure({ id: 'camp-1' });
    const { fixture, el } = await render();
    // eslint-disable-next-line @typescript-eslint/no-explicit-any
    const cmp = fixture.componentInstance as any;
    const wizardDie = () =>
      cmp.state().catalog.classes.find((c: { key: string }) => c.key === 'class:wizard').hitDie;
    expect(wizardDie()).toBe(6);
    fake.loadCatalogFn = () =>
      Promise.resolve({
        ...catalog(),
        classes: catalog().classes.map((c) => (c.key === 'class:wizard' ? { ...c, hitDie: 8 } : c)),
      });
    watcher.hint();
    await nextTurn();
    fixture.detectChanges();
    expect(wizardDie()).toBe(8);
    expect(el.textContent).not.toContain('O mestre mudou as opções da mesa');
  });

  const fill = (cmp: any) =>
    cmp.fullForm.patchValue({
      name: 'Ícaro',
      race: 'race:gnome',
      className: 'class:wizard',
      background: 'background:acolyte',
      level: 3,
    });

  it('shows the refusal of a newly chosen switched-off option as an error of the field that holds it, by the typed reason (E10-01 state 5)', async () => {
    configure({ id: 'camp-1' });
    const { fixture, el } = await render();
    document.body.appendChild(el);
    // eslint-disable-next-line @typescript-eslint/no-explicit-any
    const cmp = fixture.componentInstance as any;
    fill(cmp);
    fake.createCharacterFn = () => Promise.reject(switchedOff('race:gnome'));
    await cmp.submitting.submit();
    await nextTurn();
    fixture.detectChanges();
    await nextTurn();
    fixture.detectChanges();
    expect(fake.createCharacterCalls).toHaveLength(1);
    // The field is invalid with the error's own key, red and aria-invalid, with the sentence in its mat-error.
    const race = cmp.fullForm.controls.race;
    expect(race.hasError('switchedOff')).toBe(true);
    const select = el.querySelector('mat-select[formcontrolname="race"]') as HTMLElement;
    expect(select.getAttribute('aria-invalid')).toBe('true');
    const error = select.closest('mat-form-field')!.querySelector('mat-error');
    expect(error?.textContent).toContain(
      'A raça “Gnomo” foi desligada pelo mestre para os jogadores. Escolha outra opção.',
    );
    // The step is marked, the notice above the buttons names the field, and the focus is on it.
    expect(cmp.draft.stepHasError('basico')).toBe(true);
    expect(cmp.draft.invalidSummary()).toContain('Raça');
    expect(document.activeElement).toBe(select);
    // Picking something else takes the error away.
    cmp.fullForm.patchValue({ race: 'race:elf' });
    fixture.detectChanges();
    expect(race.hasError('switchedOff')).toBe(false);
    el.remove();
  });

  it('names the entry even when the lists read again no longer have it (the name is taken before)', async () => {
    configure({ id: 'camp-1' });
    const { fixture, el } = await render();
    // eslint-disable-next-line @typescript-eslint/no-explicit-any
    const cmp = fixture.componentInstance as any;
    fill(cmp);
    fake.createCharacterFn = () => Promise.reject(switchedOff('race:gnome'));
    fake.loadCatalogFn = () => Promise.resolve({ ...catalog(), races: [] });
    await cmp.submitting.submit();
    await nextTurn();
    fixture.detectChanges();
    await nextTurn();
    fixture.detectChanges();
    expect(cmp.state().catalog.races).toEqual([]);
    expect(cmp.fullForm.controls.race.getError('switchedOff')).toContain(
      'A raça “Gnomo” foi desligada',
    );
    expect(el.textContent).not.toContain('Esta opção');
    expect(el.textContent).not.toContain('Uma das opções');
  });
});

function deferred<T>() {
  let resolve!: (v: T) => void;
  let reject!: (e: unknown) => void;
  const promise = new Promise<T>((res, rej) => {
    resolve = res;
    reject = rej;
  });
  return { promise, resolve, reject };
}

function fullSheetFor(over: object = {}): CharacterForEdit {
  return {
    kind: 'player',
    revision: 7,
    blocked: null,
    sheetLocked: false,
    basic: null,
    full: {
      name: 'Pensantus',
      race: 'race:gnome',
      subrace: 'subrace:rock-gnome',
      className: 'class:wizard',
      subclassName: 'subclass:evocation',
      customSubclassName: '',
      level: 3,
      background: 'background:acolyte',
      customBackgroundName: '',
      customBackgroundSkills: null,
      customBackgroundProficiencies: [],
      customBackgroundFeatureName: '',
      customBackgroundFeatureText: '',
      customBackgroundEquipment: '',
      extraClasses: [],
      skillProficiencies: ['skill:arcana'],
      expertiseSkillKeys: [],
      abilities: { str: 8, dex: 14, con: 16, int: 18, wis: 12, cha: 10 },
      extraAbilityBonuses: { str: 0, dex: 0, con: 0, int: 0, wis: 0, cha: 0 },
      itemAbilityScores: { str: null, dex: null, con: null, int: null, wis: null, cha: null },
      hitPointsMethod: 'average',
      hitPointsRolls: [],
      isCaster: true,
      cantrips: ['spell:fire-bolt'],
      spellsKnown: [],
      spellsPrepared: [],
      armor: '',
      shield: false,
      weapons: [],
      equipmentText: '',
      languagesText: '',
      toolProficienciesText: '',
      experiencePoints: 0,
      challengeRating: '',
      xpValue: 0,
      portraitImageId: '',
      size: 0,
      alignment: '',
      customFeaturesText: '',
      featureChoiceKeys: [],
      featureChoiceText: {},
      cuttingWordsAsk: 'only-attacks',
      ...over,
    },
  } as CharacterForEdit;
}

const basicSheetFor = (): CharacterForEdit => ({
  kind: 'story',
  revision: 2,
  blocked: null,
  sheetLocked: false,
  full: null,
  basic: {
    name: 'Mira',
    hitPointsMax: 9,
    armorClass: 11,
    speedFt: 30,
    initiativeBonus: 2,
    attacks: [],
    legacyDamage: '',
    legacyAttackBonus: 0,
    description: '',
    challengeRating: '',
    xpValue: 0,
    portraitImageId: '',
    size: 0,
  },
});

describe('CharacterEditor, leaving the route while a read or a save is in flight', () => {
  let fake: FakeCharacterEditorSource;
  let params$: BehaviorSubject<ReturnType<typeof convertToParamMap>>;

  function configure(params: Record<string, string>): void {
    params$ = new BehaviorSubject(convertToParamMap(params));
    TestBed.configureTestingModule({
      imports: [CharacterEditor],
      providers: [
        provideRouter([]),
        { provide: CharacterEditorSource, useClass: FakeCharacterEditorSource },
        { provide: ActivatedRoute, useValue: { paramMap: params$ } },
      ],
    });
    fake = TestBed.inject(CharacterEditorSource) as unknown as FakeCharacterEditorSource;
  }

  async function render() {
    const fixture = TestBed.createComponent(CharacterEditor);
    fixture.detectChanges();
    await nextTurn();
    await fixture.whenStable();
    fixture.detectChanges();
    // eslint-disable-next-line @typescript-eslint/no-explicit-any
    return { fixture, cmp: fixture.componentInstance as any };
  }

  // eslint-disable-next-line @typescript-eslint/no-explicit-any
  function fillValid(cmp: any): void {
    cmp.fullForm.patchValue({
      name: 'Pensantus',
      race: 'race:gnome',
      className: 'class:wizard',
      level: 3,
      background: 'background:acolyte',
    });
  }

  it('does not navigate to the new sheet when the person left the editor while the create was pending', async () => {
    configure({ id: 'camp-1' });
    const { fixture, cmp } = await render();
    const navigate = vi.spyOn(TestBed.inject(Router), 'navigate').mockResolvedValue(true);
    const pending = deferred<{ characterId: string }>();
    fake.createCharacterFn = () => pending.promise;
    fillValid(cmp);

    const done = cmp.submitting.submit() as Promise<void>;
    await nextTurn();
    expect(fake.createCharacterCalls.length).toBe(1);
    fixture.destroy();
    pending.resolve({ characterId: 'new-char' });
    await done;

    expect(navigate).not.toHaveBeenCalled();
  });

  it('does not navigate when the editor was destroyed while the update was pending', async () => {
    configure({ id: 'camp-1', characterId: 'char-1' });
    fake.loadCharacterForEditFn = () => Promise.resolve(fullSheetFor());
    const { fixture, cmp } = await render();
    const navigate = vi.spyOn(TestBed.inject(Router), 'navigate').mockResolvedValue(true);
    const pending = deferred<{ revision: number }>();
    fake.updateCharacterFn = () => pending.promise;

    const done = cmp.submitting.submit() as Promise<void>;
    await nextTurn();
    expect(fake.updateCharacterCalls.length).toBe(1);
    fixture.destroy();
    pending.resolve({ revision: 8 });
    await done;

    expect(navigate).not.toHaveBeenCalled();
  });

  it('still navigates to the sheet when the person stayed', async () => {
    configure({ id: 'camp-1', characterId: 'char-1' });
    fake.loadCharacterForEditFn = () => Promise.resolve(fullSheetFor());
    const { cmp } = await render();
    const navigate = vi.spyOn(TestBed.inject(Router), 'navigate').mockResolvedValue(true);

    await cmp.submitting.submit();

    expect(navigate).toHaveBeenCalledWith(['/campaigns', 'camp-1', 'characters', 'char-1']);
  });

  it('drops the late answer for character A once the route moved to character B', async () => {
    configure({ id: 'camp-1', characterId: 'A' });
    const slowA = deferred<CharacterForEdit>();
    fake.loadCharacterForEditFn = (_c, id) =>
      id === 'A'
        ? slowA.promise
        : Promise.resolve({ ...fullSheetFor({ name: 'Bruxa B' }), revision: 20 });
    const { fixture, cmp } = await render();
    // Same component instance, new params (/characters/A/edit -> /characters/B/edit).
    params$.next(convertToParamMap({ id: 'camp-1', characterId: 'B' }));
    await nextTurn();
    await fixture.whenStable();
    expect(cmp.fullForm.getRawValue().name).toBe('Bruxa B');

    slowA.resolve({ ...fullSheetFor({ name: 'Ana A' }), revision: 5 });
    await nextTurn();
    await fixture.whenStable();

    expect(cmp.fullForm.getRawValue().name).toBe('Bruxa B');
    expect(cmp.state().characterId).toBe('B');
    expect(cmp.state().revision).toBe(20);
  });

  it("leaves none of a full sheet's picks behind when the route moves to a basic NPC", async () => {
    configure({ id: 'camp-1', characterId: 'A' });
    fake.loadCharacterForEditFn = (_c, id) =>
      Promise.resolve(id === 'A' ? fullSheetFor({ hitPointsRolls: [3, 4] }) : basicSheetFor());
    const { fixture, cmp } = await render();
    expect(cmp.picks.selectedSkills().size).toBe(1);

    params$.next(convertToParamMap({ id: 'camp-1', characterId: 'B' }));
    await nextTurn();
    await fixture.whenStable();
    expect(cmp.state().kind).toBe('story');

    expect(cmp.picks.selectedSkills().size).toBe(0);
    expect(cmp.spellPicks.cantrips().size).toBe(0);
    expect(cmp.picks.hitPointsRolls()).toEqual([]);
  });
});

/** What the "Perguntar" specs read of the editor. */
interface EditorProbe {
  fullForm: {
    getRawValue(): { cuttingWordsAsk: string };
    patchValue(value: { cuttingWordsAsk: string }): void;
  };
  cuttingWordsOptions: readonly { label: string }[];
  submitting: { submit(): Promise<void> };
  picks: { cuttingWordsAllies: { (): boolean } };
  saving: { state(): { status: string; message?: string } };
  state: { (): { revision?: number } };
}

describe('CharacterEditor, the bard\'s "Perguntar" setting for Palavras de Interrupção', () => {
  let fake: FakeCharacterEditorSource;
  let changeCalls: { campaignId: string; characterId: string; change: object }[];
  let changeFn: () => Promise<number>;

  function configure(): void {
    changeCalls = [];
    changeFn = () => Promise.resolve(9);
    TestBed.configureTestingModule({
      imports: [CharacterEditor],
      providers: [
        provideRouter([]),
        { provide: CharacterEditorSource, useClass: FakeCharacterEditorSource },
        {
          provide: CuttingWordsClient,
          useValue: {
            change: (campaignId: string, characterId: string, change: object) => {
              changeCalls.push({ campaignId, characterId, change });
              return changeFn();
            },
          },
        },
        {
          provide: ActivatedRoute,
          useValue: { paramMap: of(convertToParamMap({ id: 'camp-1', characterId: 'char-1' })) },
        },
      ],
    });
    fake = TestBed.inject(CharacterEditorSource) as unknown as FakeCharacterEditorSource;
  }

  async function render(featureKeys: readonly string[], over: object = {}) {
    configure();
    fake.loadCharacterForEditFn = () => Promise.resolve({ ...fullSheetFor(over), featureKeys });
    const fixture = TestBed.createComponent(CharacterEditor);
    fixture.detectChanges();
    await nextTurn();
    await fixture.whenStable();
    fixture.detectChanges();
    return {
      fixture,
      el: fixture.nativeElement as HTMLElement,
      cmp: fixture.componentInstance as unknown as EditorProbe,
    };
  }

  it('shows the setting, "só em ataques" by default, for a bard that has the feature', async () => {
    const { el, cmp } = await render(['feature:cutting-words']);
    expect(el.textContent).toContain('Palavras de Interrupção');
    expect(el.querySelector('mat-select[formcontrolname="cuttingWordsAsk"]')).not.toBeNull();
    expect(cmp.fullForm.getRawValue().cuttingWordsAsk).toBe('only-attacks');
    expect(cmp.cuttingWordsOptions.map((o) => o.label)).toEqual([
      'Em ataques, testes e dano',
      'Só em ataques',
      'Nunca',
    ]);
  });

  it('says the hint and the three lines of the allies switch, in order', async () => {
    const { el } = await render(['feature:cutting-words']);
    expect(el.querySelector('mat-hint')?.textContent?.trim()).toBe(
      'Quando o combate pergunta se você usa Palavras de Interrupção.',
    );
    const sw = el.querySelector('.cutting__allies') as HTMLElement;
    expect(sw.textContent).toContain('Também nas jogadas de aliados');
    const lines = Array.from(sw.querySelectorAll('.cutting__line, .cutting__quiet')).map((p) =>
      p.textContent?.trim(),
    );
    expect(lines).toEqual([
      'Um aliado dominado, por exemplo.',
      'Na sessão, os dois mudam no combate, na linha de Palavras de Interrupção.',
      'Desliga sozinho no fim de cada combate.',
    ]);
    expect(el.textContent).not.toContain('Vale só para este combate');
  });

  function allies(el: HTMLElement): HTMLButtonElement {
    return el.querySelector('.cutting__allies button[role="switch"]') as HTMLButtonElement;
  }

  /** The server of the sheet: a save of a revision that is not the current one is refused as the backend does. */
  function serverAt(current: number): void {
    fake.updateCharacterFn = (input) =>
      input.revision === current
        ? Promise.resolve({ revision: current + 1 })
        : Promise.reject(new ConnectError('stale', Code.Aborted));
  }

  it('calls SetCuttingWords with only allies at once', async () => {
    const { fixture, el, cmp } = await render(['feature:cutting-words'], {});
    expect(allies(el).disabled).toBe(false);
    allies(el).click();
    await fixture.whenStable();
    fixture.detectChanges();
    expect(changeCalls).toEqual([
      { campaignId: 'camp-1', characterId: 'char-1', change: { allies: true } },
    ]);
    expect(cmp.picks.cuttingWordsAllies()).toBe(true);
    await cmp.submitting.submit();
    expect(fake.updateCharacterCalls[0].full).not.toHaveProperty('cuttingWordsAllies');
  });

  it('keeps its own revision when another write came in between, so the save shows the conflict', async () => {
    const { fixture, el, cmp } = await render(['feature:cutting-words'], {});
    // The editor holds 7; another write made 8; the switch makes 9.
    serverAt(9);
    changeFn = () => Promise.resolve(9);
    allies(el).click();
    await fixture.whenStable();
    expect(cmp.state().revision).toBe(7);
    await cmp.submitting.submit();
    expect(fake.updateCharacterCalls[0].revision).toBe(7);
    expect(cmp.saving.state()).toEqual({
      status: 'error',
      message: 'A ficha mudou enquanto você editava. Recarregue a página e tente de novo.',
    });
  });

  it('takes the revision of the switch when it is the next one, so switch then save works', async () => {
    const { fixture, el, cmp } = await render(['feature:cutting-words'], {});
    serverAt(8);
    vi.spyOn(TestBed.inject(Router), 'navigate').mockResolvedValue(true);
    changeFn = () => Promise.resolve(8);
    allies(el).click();
    await fixture.whenStable();
    expect(cmp.state().revision).toBe(8);
    await cmp.submitting.submit();
    expect(fake.updateCharacterCalls[0].revision).toBe(8);
    expect(cmp.saving.state().status).not.toBe('error');
  });

  it('puts the switch back with a notice when the server refuses', async () => {
    const { fixture, el, cmp } = await render(['feature:cutting-words']);
    changeFn = () => Promise.reject(new Error('no'));
    allies(el).click();
    await fixture.whenStable();
    fixture.detectChanges();
    expect(cmp.picks.cuttingWordsAllies()).toBe(false);
    expect(el.querySelector('.cutting__refused')?.textContent).toContain('Não deu para salvar');
  });

  it('shows the stored allies value', async () => {
    const { el, cmp } = await render(['feature:cutting-words'], {});
    expect(cmp.picks.cuttingWordsAllies()).toBe(false);
    expect(allies(el).getAttribute('aria-checked')).toBe('false');
  });

  it('leaves the setting out for a character without the feature', async () => {
    const { el } = await render(['feature:spellcasting']);
    expect(el.querySelector('mat-select[formcontrolname="cuttingWordsAsk"]')).toBeNull();
  });

  it('sends the chosen setting when the editor saves the sheet', async () => {
    const { cmp } = await render(['feature:cutting-words'], { cuttingWordsAsk: 'all' });
    expect(cmp.fullForm.getRawValue().cuttingWordsAsk).toBe('all');
    cmp.fullForm.patchValue({ cuttingWordsAsk: 'never' });
    await cmp.submitting.submit();
    expect(fake.updateCharacterCalls[0].full?.cuttingWordsAsk).toBe('never');
  });
});

describe('CharacterEditor, leaving with something typed (#1641)', () => {
  let fake: FakeCharacterEditorSource;
  let auth: { status: 'signed-in' | 'signed-out' };

  function configure(params: Record<string, string>): void {
    auth = { status: 'signed-in' };
    TestBed.configureTestingModule({
      imports: [CharacterEditor],
      providers: [
        provideRouter([]),
        { provide: CharacterEditorSource, useClass: FakeCharacterEditorSource },
        { provide: ActivatedRoute, useValue: routeParams(params) },
        {
          provide: AuthService,
          useValue: { state: () => auth },
        },
      ],
    });
    fake = TestBed.inject(CharacterEditorSource) as unknown as FakeCharacterEditorSource;
  }

  async function render() {
    const fixture = TestBed.createComponent(CharacterEditor);
    const settle = async () => {
      fixture.detectChanges();
      await nextTurn();
      await fixture.whenStable();
      fixture.detectChanges();
    };
    await settle();
    const el = fixture.nativeElement as HTMLElement;
    // eslint-disable-next-line @typescript-eslint/no-explicit-any
    const cmp = fixture.componentInstance as any;
    const leave = (): boolean | Promise<boolean> | undefined => cmp.confirmLeave?.();
    const press = async (label: string) => {
      Array.from(el.querySelectorAll('button'))
        .find((b) => b.textContent?.trim() === label)!
        .click();
      await settle();
    };
    /** The question shown for a leave that does not go at once, with its sentence. */
    const asked = async () => {
      const answer = leave();
      await settle();
      return { answer, text: el.textContent ?? '' };
    };
    const prevented = () => {
      const event = new Event('beforeunload', { cancelable: true });
      window.dispatchEvent(event);
      return event.defaultPrevented;
    };
    return { fixture, el, cmp, leave, press, asked, prevented, settle };
  }

  it("asks on a player's new sheet, and not while it is empty or typed back", async () => {
    configure({ id: 'camp-1' });
    const s = await render();
    expect(s.leave()).toBe(true);
    s.cmp.fullForm.controls.name.setValue('Ícaro');
    s.cmp.fullForm.controls.name.setValue('');
    expect(s.leave()).toBe(true);
    s.cmp.picks.toggleSkill('skill:arcana');
    s.cmp.picks.toggleSkill('skill:arcana');
    expect(s.leave()).toBe(true);
    s.cmp.fullForm.controls.name.setValue('Ícaro');
    const { answer, text } = await s.asked();
    expect(text).toContain('Sair sem salvar?');
    expect(text).toContain('O que você escreveu nesta ficha ainda não foi salvo.');
    expect(text).toContain('Se sair agora, ele se perde.');
    await s.press('Continuar editando');
    expect(await answer).toBe(false);
  });

  it('asks on the short NPC form, and the browser asks only while it holds something', async () => {
    configure({ id: 'camp-1', kind: 'minion' });
    const s = await render();
    expect(s.leave()).toBe(true);
    expect(s.prevented()).toBe(false);
    s.cmp.basicForm.controls.name.setValue('Goblin da ponte');
    await s.settle();
    expect(s.prevented()).toBe(true);
    const { answer, text } = await s.asked();
    expect(text).toContain('O que você escreveu neste NPC ainda não foi salvo.');
    await s.press('Sair e descartar');
    expect(await answer).toBe(true);
    s.cmp.basicForm.controls.name.setValue('');
    await s.settle();
    expect(s.prevented()).toBe(false);
  });

  it('asks on the full NPC form', async () => {
    configure({ id: 'camp-1', kind: 'boss' });
    const s = await render();
    expect(s.leave()).toBe(true);
    s.cmp.fullForm.controls.name.setValue('Capitão Goblin');
    const { text } = await s.asked();
    expect(text).toContain('neste NPC');
  });

  it('asks nothing after a successful save', async () => {
    configure({ id: 'camp-1', kind: 'minion' });
    const s = await render();
    s.cmp.basicForm.patchValue({ name: 'Goblin' });
    await s.cmp.submitting.submit();
    await s.settle();
    expect(fake.createCharacterCalls.length).toBe(1);
    expect(s.leave()).toBe(true);
    expect(s.prevented()).toBe(false);
  });

  it('asks nothing after the session ended', async () => {
    configure({ id: 'camp-1', kind: 'minion' });
    const s = await render();
    s.cmp.basicForm.controls.name.setValue('Goblin');
    await s.settle();
    auth.status = 'signed-out';
    expect(s.leave()).toBe(true);
    expect(s.prevented()).toBe(false);
  });

  it('asks on the edit of a saved sheet only when it differs from what loaded', async () => {
    configure({ id: 'camp-1', characterId: 'char-9' });
    fake.loadCharacterForEditFn = () => Promise.resolve(fullSheetFor());
    const s = await render();
    expect(s.leave()).toBe(true);
    const name = s.cmp.fullForm.controls.name.value as string;
    s.cmp.fullForm.controls.name.setValue(name + ' II');
    s.cmp.fullForm.controls.name.setValue(name);
    expect(s.leave()).toBe(true);
    s.cmp.fullForm.controls.name.setValue(name + ' II');
    const { text } = await s.asked();
    expect(text).toContain('O que você escreveu nesta ficha ainda não foi salvo.');
  });

  it("does not count the table's way of making scores filling its step as typing", async () => {
    configure({ id: 'camp-1' });
    fake.abilityTable = {
      standardArray: false,
      pointBuy: true,
      rolled4d6: false,
      typed: false,
      standardValues: [15, 14, 13, 12, 10, 8],
      pointBuyCosts: [0, 1, 2, 3, 4, 5, 7, 9],
      pointBuyMinScore: 8,
      pointBuyBudget: 27,
      typedMin: 3,
      typedMax: 18,
      hitPoints: 'player_chooses',
      physicalDice: false,
      diceForced: false,
      rolls: null,
    };
    const s = await render();
    await openStep(s.fixture, 'Habilidades');
    await s.settle();
    expect(s.cmp.fullForm.controls.abilities.controls.str.value).toBe(8);
    expect(s.leave()).toBe(true);
  });

  // While the save is in the air nothing can be typed, so the question that closes by itself has nothing to lose.
  describe.each<{ form: string; params: Record<string, string>; create: boolean; short: boolean }>([
    { form: 'a new sheet', params: { id: 'camp-1' }, create: true, short: false },
    {
      form: 'the short NPC form',
      params: { id: 'camp-1', kind: 'minion' },
      create: true,
      short: true,
    },
    {
      form: 'the full NPC form',
      params: { id: 'camp-1', kind: 'boss' },
      create: true,
      short: false,
    },
    {
      form: 'the edit of a saved sheet',
      params: { id: 'camp-1', characterId: 'char-9' },
      create: false,
      short: false,
    },
  ])('while $form is being saved', ({ params, create, short }) => {
    async function saving() {
      configure(params);
      fake.loadCharacterForEditFn = () => Promise.resolve(fullSheetFor());
      let pending = deferred<{ characterId: string; revision: number }>();
      const answered = () => (pending = deferred()).promise;
      fake.createCharacterFn = answered;
      fake.updateCharacterFn = answered;
      vi.spyOn(TestBed.inject(Router), 'navigate').mockResolvedValue(true);
      const s = await render();
      const form = short ? s.cmp.basicForm : s.cmp.fullForm;
      const name = short ? 'Goblin da ponte' : create ? 'Pensantus' : 'Pensantus II';
      const valid = {
        race: 'race:gnome',
        className: 'class:wizard',
        level: 3,
        background: 'background:acolyte',
      };
      form.patchValue(create && !short ? { ...valid, name } : { name });
      await s.settle();
      const button = () => s.el.querySelector<HTMLButtonElement>('button.editor__primary')!;
      const start = async () => {
        button().focus();
        const done = s.cmp.submitting.submit() as Promise<void>;
        await s.settle();
        return done;
      };
      const calls = () =>
        create ? fake.createCharacterCalls.length : fake.updateCharacterCalls.length;
      return {
        ...s,
        name,
        form,
        button,
        start: () => ({ done: start() }),
        calls,
        pending: () => pending,
      };
    }
    const inert = (node: Element) => node.closest('[inert]') !== null;
    const sentence = create ? 'Criando…' : 'Salvando…';

    it('takes no typing until a refusal or a lost answer gives the fields back', async () => {
      const s = await saving();
      const body = s.el.querySelector('form')!;
      expect(inert(body)).toBe(false);
      const failures = [
        new ConnectError('não', Code.InvalidArgument),
        new ConnectError('caiu', Code.Unavailable),
      ];
      for (const [i, failure] of failures.entries()) {
        const { done } = s.start();
        await s.settle();
        expect(inert(body)).toBe(true);
        // The actions stay live, and the button keeps the focus instead of dropping it on the page.
        const cancel = s.el.querySelector('.editor__cancel')!;
        expect(inert(cancel)).toBe(false);
        expect(inert(s.button())).toBe(false);
        expect(s.button().disabled).toBe(false);
        expect(s.button().getAttribute('aria-disabled')).toBe('true');
        const said = Array.from(s.el.querySelectorAll('[role="status"]')).filter(
          (n) => n.textContent?.trim() === sentence,
        );
        expect(said.length).toBe(1);
        expect(inert(said[0])).toBe(false);
        s.button().click();
        await s.settle();
        expect(s.calls()).toBe(i + 1);

        s.pending().reject(failure);
        await done;
        await s.settle();
        expect(inert(body)).toBe(false);
        expect(said[0].textContent?.trim()).toBe('');
        expect(s.button().getAttribute('aria-disabled')).not.toBe('true');
        expect(s.form.controls.name.value).toBe(s.name);
        expect(document.activeElement).toBe(s.button());
      }
    });

    it('saves once and lets the person who pressed "Cancelar" go', async () => {
      const s = await saving();
      const { done } = s.start();
      await s.settle();
      const { answer, text } = await s.asked();
      expect(text).toContain('Sair sem salvar?');
      expect(inert(s.el.querySelector('form')!)).toBe(true);
      s.pending().resolve({ characterId: 'char-1', revision: 2 });
      await done;
      await s.settle();
      expect(await answer).toBe(true);
      expect(s.calls()).toBe(1);
      expect(s.prevented()).toBe(false);
    });
  });

  describe('a link pressed while "Criar" is on its way', () => {
    async function creating() {
      configure({ id: 'camp-1', kind: 'minion' });
      let answerCreate!: { resolve(v: { characterId: string }): void; reject(e: unknown): void };
      const create = vi
        .spyOn(fake, 'createCharacter')
        .mockImplementation(
          () => new Promise((resolve, reject) => (answerCreate = { resolve, reject })),
        );
      // With the real router the save's navigation, issued after the link's, wins: the person lands on the new
      // sheet. It is mocked here, so only the question and the button are on test.
      vi.spyOn(TestBed.inject(Router), 'navigate').mockResolvedValue(false);
      const s = await render();
      s.cmp.basicForm.controls.name.setValue('Goblin da ponte');
      const saved = s.cmp.submitting.submit();
      await s.settle();
      const { answer, text } = await s.asked();
      expect(text).toContain('Sair sem salvar?');
      return { ...s, create, answer, saved, answerCreate: () => answerCreate };
    }
    const createButton = (el: HTMLElement) =>
      el.querySelector<HTMLButtonElement>('button.editor__primary')!;

    it('closes the question and lets the person go when the answer arrives first', async () => {
      const s = await creating();
      s.answerCreate().resolve({ characterId: 'char-1' });
      await s.saved;
      await s.settle();
      expect(s.el.textContent).not.toContain('Sair sem salvar?');
      expect(await s.answer).toBe(true);
      expect(createButton(s.el).disabled).toBe(true);
      await s.cmp.submitting.submit();
      expect(s.create).toHaveBeenCalledTimes(1);
    });

    it('cannot create again when the answer arrives after "Continuar editando"', async () => {
      const s = await creating();
      await s.press('Continuar editando');
      expect(await s.answer).toBe(false);
      s.answerCreate().resolve({ characterId: 'char-1' });
      await s.saved;
      await s.settle();
      expect(createButton(s.el).disabled).toBe(true);
      await s.cmp.submitting.submit();
      expect(s.create).toHaveBeenCalledTimes(1);
    });

    it('leaves the question open when the save fails', async () => {
      const s = await creating();
      s.answerCreate().reject(new Error('down'));
      await s.saved;
      await s.settle();
      expect(s.el.textContent).toContain('Sair sem salvar?');
      await s.press('Continuar editando');
      expect(await s.answer).toBe(false);
      expect(createButton(s.el).disabled).toBe(false);
    });
  });
});
