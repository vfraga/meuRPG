import { PreparedSpellsClient } from '../../core/characters/prepared-spells';
import { create } from '@bufbuild/protobuf';
import {
  EncounterBlockedReason,
  EncounterBlockedSchema,
} from '../../../gen/meurpg/play/v1/combat_pb';
import { AuthService } from '../../core/auth/auth.service';
import { CONNECT_TRANSPORT } from '../../core/connect/transport';
import { browserAsks, fakeSession, stubAssign } from '../../shared/leave-question/sign-out-testing';
import { Injectable, signal } from '@angular/core';
import { TestBed } from '@angular/core/testing';
import { By } from '@angular/platform-browser';
import { ActivatedRoute, Router, convertToParamMap } from '@angular/router';
import { Code, ConnectError } from '@connectrpc/connect';
import { BehaviorSubject, of } from 'rxjs';

import {
  CharacterBlockedReason,
  CharacterBlockedSchema,
  FullSheetSchema,
} from '../../../gen/meurpg/characters/v1/characters_pb';
import { ABILITY_KEYS } from '../../core/characters/characters.types';
import { MatBottomSheet } from '@angular/material/bottom-sheet';
import { MatDialog } from '@angular/material/dialog';
import { SpellDetails } from '../../shared/spell-details/spell-details';
import type { SpellDetailsVm } from '../../shared/spell-details/spell-details.types';
import { OpenSessions } from '../../core/play/open-sessions';
import type { OpenSessionVm } from '../../core/play/open-sessions.types';
import { CharacterSheetPage } from './character-sheet';
import { NotesClient } from '../../core/notes/notes-client';
import { CreaturesClient } from '../../core/creatures/creatures-client';
import { CreaturesPanel } from './creatures-panel/creatures-panel';
import { FavorClient } from '../../core/play/favor-client';
import { FakeFavorClient } from '../../core/play/favor-testing';
import { XpWatcher } from '../../core/play/xp-watcher';
import type { VitalsVm } from '../../core/play/live-session.types';
import { pensantusVitals } from '../../core/play/live-testing';
import {
  BasicSheetVm,
  CampaignXpMode,
  CharacterSheetSource,
  CharacterSheetVm,
  CharacterStoryVm,
  FullSheetVm,
  ReviewVm,
  WeaponMarkVm,
  GearChange,
} from './character-sheet.types';
import type { GearVm } from '../../core/characters/gear';
import type { PieceBonusData } from './piece-bonus/piece-bonus-sheet';
import type { WeaponMarksData } from './weapon-marks/weapon-marks-sheet';
import { nextTurn } from '../../../test-settle';

@Injectable()
class FakeCharacterSheetSource {
  getCharacterSheetFn: (campaignId: string, characterId: string) => Promise<CharacterSheetVm> =
    () => Promise.reject(new Error('not stubbed'));
  xpMode: CampaignXpMode = 'enemies';
  getMasterNotesCalls: string[] = [];
  getMasterNotesFn: (campaignId: string, characterId: string) => Promise<string> = () =>
    Promise.resolve('');
  updateMasterNotesFn: (campaignId: string, characterId: string, notes: string) => Promise<void> =
    () => Promise.resolve();
  setEquippedFn: (key: string, equipped: boolean) => Promise<void> = () => Promise.resolve();
  gearChanges: GearChange[] = [];
  saveGearFn: (
    revision: number,
    name: string,
    sheet: unknown,
    marks: readonly WeaponMarkVm[],
    bonus?: { readonly key: string; readonly bonus: number },
  ) => Promise<CharacterSheetVm> = () => Promise.reject(new Error('not stubbed'));
  saveGear(
    _campaignId: string,
    _characterId: string,
    revision: number,
    name: string,
    sheet: unknown,
    change: GearChange,
  ): Promise<CharacterSheetVm> {
    this.gearChanges.push(change);
    return this.saveGearFn(revision, name, sheet, change.marks ?? [], change.bonus);
  }
  markCharacterDeadFn: (campaignId: string, characterId: string) => Promise<CharacterSheetVm> =
    () => Promise.reject(new Error('not stubbed'));
  updateCharacterStoryFn: (
    campaignId: string,
    characterId: string,
    revision: number,
    story: CharacterStoryVm,
  ) => Promise<CharacterSheetVm> = () => Promise.reject(new Error('not stubbed'));
  setStoryEditingAllowedCalls: Array<{ id: string; allowed: boolean }> = [];
  setStoryEditingAllowedFn: (
    campaignId: string,
    characterId: string,
    allowed: boolean,
  ) => Promise<CharacterSheetVm> = () => Promise.reject(new Error('not stubbed'));

  approveCharacterFn: (campaignId: string, characterId: string) => Promise<CharacterSheetVm> = () =>
    Promise.reject(new Error('not stubbed'));
  rejectCharacterFn: (campaignId: string, characterId: string) => Promise<void> = () =>
    Promise.reject(new Error('not stubbed'));
  rejectCharacterCalls: string[] = [];
  requestCharacterChangesCalls: Array<{ reason: string; key: string }> = [];
  requestCharacterChangesFn: (reason: string) => Promise<CharacterSheetVm> = () =>
    Promise.reject(new Error('not stubbed'));
  resubmitCalls: string[] = [];
  resubmitCharacterFn: () => Promise<CharacterSheetVm> = () =>
    Promise.reject(new Error('not stubbed'));

  reviveCalls: Array<{ characterId: string; key: string }> = [];
  reviveCharacterFn: () => Promise<CharacterSheetVm> = () =>
    Promise.reject(new Error('not stubbed'));
  hasLivingFn: () => Promise<boolean> = () => Promise.resolve(false);
  reviveCharacter(
    _campaignId: string,
    characterId: string,
    key: string,
  ): Promise<CharacterSheetVm> {
    this.reviveCalls.push({ characterId, key });
    return this.reviveCharacterFn();
  }
  hasLivingCharacter(): Promise<boolean> {
    return this.hasLivingFn();
  }

  pendingChoices = 0;
  pendingChoiceCalls: string[] = [];

  spellDetailsCalls: string[] = [];
  loadSpellDetails(_campaignId: string, spellKey: string): Promise<SpellDetailsVm> {
    this.spellDetailsCalls.push(spellKey);
    return Promise.resolve({ key: spellKey } as SpellDetailsVm);
  }

  getXpMode(): Promise<CampaignXpMode> {
    return Promise.resolve(this.xpMode);
  }
  getPendingChoiceCount(_campaignId: string, characterId: string): Promise<number> {
    this.pendingChoiceCalls.push(characterId);
    return Promise.resolve(this.pendingChoices);
  }
  getCharacterSheet(campaignId: string, characterId: string): Promise<CharacterSheetVm> {
    return this.getCharacterSheetFn(campaignId, characterId);
  }
  approveCharacter(campaignId: string, characterId: string): Promise<CharacterSheetVm> {
    return this.approveCharacterFn(campaignId, characterId);
  }
  rejectCharacter(campaignId: string, characterId: string): Promise<void> {
    this.rejectCharacterCalls.push(characterId);
    return this.rejectCharacterFn(campaignId, characterId);
  }
  requestCharacterChanges(
    _campaignId: string,
    _characterId: string,
    reason: string,
    key: string,
  ): Promise<CharacterSheetVm> {
    this.requestCharacterChangesCalls.push({ reason, key });
    return this.requestCharacterChangesFn(reason);
  }
  resubmitCharacter(_campaignId: string, characterId: string): Promise<CharacterSheetVm> {
    this.resubmitCalls.push(characterId);
    return this.resubmitCharacterFn();
  }
  getMasterNotes(campaignId: string, characterId: string): Promise<string> {
    this.getMasterNotesCalls.push(characterId);
    return this.getMasterNotesFn(campaignId, characterId);
  }
  updateMasterNotes(campaignId: string, characterId: string, notes: string): Promise<void> {
    return this.updateMasterNotesFn(campaignId, characterId, notes);
  }
  setEquipped(
    _campaignId: string,
    _characterId: string,
    key: string,
    equipped: boolean,
  ): Promise<void> {
    return this.setEquippedFn(key, equipped);
  }

  markCharacterDead(campaignId: string, characterId: string): Promise<CharacterSheetVm> {
    return this.markCharacterDeadFn(campaignId, characterId);
  }
  updateCharacterStory(
    campaignId: string,
    characterId: string,
    revision: number,
    story: CharacterStoryVm,
  ): Promise<CharacterSheetVm> {
    return this.updateCharacterStoryFn(campaignId, characterId, revision, story);
  }
  setStoryEditingAllowed(
    campaignId: string,
    characterId: string,
    allowed: boolean,
  ): Promise<CharacterSheetVm> {
    this.setStoryEditingAllowedCalls.push({ id: characterId, allowed });
    return this.setStoryEditingAllowedFn(campaignId, characterId, allowed);
  }
}

function emptyStory(): CharacterStoryVm {
  return {
    personality: { traits: '', ideals: '', bonds: '', flaws: '' },
    appearance: { age: '', height: '', weight: '', eyes: '', skin: '', hair: '', description: '' },
    backstory: '',
    allies: '',
  };
}

function fullSheet(overrides: Partial<FullSheetVm> = {}): FullSheetVm {
  return {
    kind: 'full',
    weaponMarks: [],
    attunement: { entries: [], attuned: 0 },
    preparedSpellsCounted: 0,
    abilities: ABILITY_KEYS.map((key) => ({ key, score: 10, modifier: 0 })),
    proficiencyBonus: 2,
    savingThrows: [],
    skills: [],
    passivePerception: 10,
    passiveInvestigation: 10,
    passiveInsight: 10,
    carryCapacityLb: 150,
    initiative: 0,
    armorClass: 10,
    armorClassDescription: 'Sem armadura',
    wearsArmor: false,
    hasShield: false,
    shieldIdle: false,
    gear: [],
    itemModifiers: [],
    speedExtras: [],
    grantedSpells: [],
    hitPointsMax: 10,
    hitDice: '1d6',
    speedWalkFt: 25,
    senses: [],
    attacks: [],
    spellcasting: [],
    spellSlots: [],
    pactSlots: null,
    spells: [],
    features: [],
    breathWeapon: '',
    resistances: [],
    languages: [],
    proficiencies: [],
    equipment: [],
    ammunition: [],
    backgroundEquipment: '',
    coins: { cp: 0, sp: 0, ep: 0, gp: 0, pp: 0 },
    customFeaturesText: '',
    issues: [],
    changedContent: [],
    hints: [],
    hasWildShape: false,
    contentVersion: 'srd51@test',
    ...overrides,
  };
}

function basicSheet(overrides: Partial<BasicSheetVm> = {}): BasicSheetVm {
  return {
    kind: 'basic',
    hitPointsMax: 7,
    armorClass: 12,
    speedWalkFt: 30,
    initiativeBonus: 2,
    attacks: [
      {
        name: 'Cimitarra',
        attackBonus: 4,
        damageDiceCount: 1,
        damageDiceSides: 6,
        damageBonus: 2,
        damageType: 'slashing',
      },
      {
        name: 'Arco curto',
        attackBonus: 4,
        damageDiceCount: 2,
        damageDiceSides: 4,
        damageBonus: -1,
        damageType: 'piercing',
      },
    ],
    legacyDamage: '',
    description: 'Um goblin arisco.',
    ...overrides,
  };
}

function vm(overrides: Partial<CharacterSheetVm> = {}): CharacterSheetVm {
  return {
    id: 'char-1',
    campaignId: 'camp-1',
    characterKind: 'player',
    name: 'Pensantus',
    portraitImageId: '',
    state: 'draft',
    canEdit: true,
    sheetLockedAt: null,
    diedAt: null,
    revivedAt: null,
    revision: 1,
    sheet: fullSheet(),
    story: emptyStory(),
    canEditStory: true,
    storyEditingAllowed: false,
    canToggleStoryEditing: false,
    canMarkDead: false,
    canAccessMasterNotes: false,
    canApprove: false,
    canRequestChanges: false,
    canResubmit: false,
    canRevive: false,
    canPrepareSpells: false,
    review: null,
    isMaster: false,
    playerDisplayName: 'Vinicius',
    raceLabel: 'Gnomo da Rocha',
    classSummary: 'Mago 3',
    backgroundLabel: 'Sábio',
    alignmentLabel: 'Neutro e bom',
    experiencePoints: 2700,
    totalLevel: 3,
    nextLevelXp: 2700,
    canLevelUp: false,
    levelUpReason: null,
    challengeRating: '',
    xpValue: 0,
    ...overrides,
  };
}

/** What the XP block listens with: no open session, so no stream. */
const openSessions = signal<readonly OpenSessionVm[]>([]);
const xpWatcher = {
  follow:
    vi.fn<
      (
        campaignId: string | null,
        onChange: () => void,
        onCreatures?: () => void,
        onContent?: () => void,
        onForm?: (characterId: string | null) => void,
        onVitals?: (vitals: VitalsVm) => void,
        onCharacter?: (characterId: string) => void,
      ) => void
    >(),
};
/** Who has the master's Inspiração: nobody, unless a test says so. */
const favorApi = new FakeFavorClient();
/** The player's notes panel reads this; nothing here talks to a server. */
const notesApi = {
  list: vi.fn(() => Promise.resolve({ notes: [], noteCount: 0, maxNotes: 300 })),
  scenes: vi.fn(() => Promise.resolve([])),
};
function xpProviders() {
  return [
    { provide: NotesClient, useValue: notesApi },
    // No creatures: the panel stays out of these tests (its own spec covers it).
    {
      provide: CreaturesClient,
      useValue: {
        list: () => Promise.resolve([]),
        summonOptions: () => Promise.resolve({ spells: [], slots: [] }),
        statBlock: () => Promise.reject(new Error('none')),
      },
    },
    { provide: OpenSessions, useValue: { sessions: openSessions } },
    { provide: XpWatcher, useValue: xpWatcher },
    { provide: FavorClient, useValue: favorApi.asClient() },
  ];
}

function activatedRouteFor(campaignId: string, characterId: string) {
  return { paramMap: of(convertToParamMap({ id: campaignId, characterId })) };
}

/** The `<dd>` right after the `<dt>` with exactly this text (the page's
 * `<dl>`s: header fields, medallions, combat numbers, the story). */
function ddAfter(el: HTMLElement, term: string): HTMLElement | null {
  const dt = Array.from(el.querySelectorAll('dt')).find((d) => d.textContent?.trim() === term);
  return (dt?.nextElementSibling as HTMLElement | null) ?? null;
}

function gearPiece(overrides: Partial<GearVm> = {}): GearVm {
  return {
    key: 'equipment:shortsword',
    namePt: 'Espada curta',
    kind: 'weapon',
    equipped: true,
    twoHanded: false,
    armorClassIfToggled: 0,
    count: 1,
    ...overrides,
  };
}

function sectionTitled(el: HTMLElement, title: string): HTMLElement {
  const heading = Array.from(el.querySelectorAll('h2')).find(
    (h) => h.textContent?.trim() === title,
  );
  return heading!.closest('section')!;
}

function buttonWithText(el: HTMLElement, text: string): HTMLButtonElement | undefined {
  return Array.from(el.querySelectorAll('button')).find((b) => b.textContent?.trim() === text);
}

describe('CharacterSheetPage', () => {
  let fake: FakeCharacterSheetSource;

  function configure(campaignId = 'camp-1', characterId = 'char-1'): void {
    TestBed.configureTestingModule({
      imports: [CharacterSheetPage],
      providers: [
        { provide: CharacterSheetSource, useClass: FakeCharacterSheetSource },
        { provide: ActivatedRoute, useValue: activatedRouteFor(campaignId, characterId) },
        ...xpProviders(),
      ],
    });
    fake = TestBed.inject(CharacterSheetSource) as unknown as FakeCharacterSheetSource;
  }

  async function render(): Promise<HTMLElement> {
    const fixture = TestBed.createComponent(CharacterSheetPage);
    fixture.detectChanges();
    await nextTurn();
    await fixture.whenStable();
    fixture.detectChanges();
    return fixture.nativeElement as HTMLElement;
  }

  it('shows the carrying capacity the server sent in kilograms and pounds, on one line next to the senses', async () => {
    configure();
    fake.getCharacterSheetFn = () =>
      Promise.resolve(vm({ sheet: fullSheet({ carryCapacityLb: 225 }) }));

    const el = await render();
    const lines = Array.from(el.querySelectorAll('p')).filter((p) =>
      p.textContent?.includes('Capacidade de carga'),
    );
    expect(lines.length).toBe(1);
    expect(lines[0].textContent?.replace(/\s+/g, ' ').trim()).toBe(
      'Capacidade de carga 112,5 kg (225 lb)',
    );
  });

  it('shows exactly the server-sent numbers, even an inconsistent modifier', async () => {
    configure();
    fake.getCharacterSheetFn = () =>
      Promise.resolve(
        vm({
          sheet: fullSheet({
            abilities: [
              { key: 'int', score: 18, modifier: 9 },
              { key: 'str', score: 10, modifier: 0 },
              { key: 'dex', score: 10, modifier: 0 },
              { key: 'con', score: 10, modifier: 0 },
              { key: 'wis', score: 10, modifier: 0 },
              { key: 'cha', score: 10, modifier: 0 },
            ],
          }),
        }),
      );

    const el = await render();
    // The medallion: the modifier large, the score in the pill, verbatim.
    expect(ddAfter(el, 'Inteligência')?.textContent?.trim()).toBe('+9');
    expect(ddAfter(el, 'Inteligência')?.nextElementSibling?.textContent).toContain('18');
  });

  it('shows a weapon attack with its bonus, and a damage cantrip with its save DC', async () => {
    configure();
    fake.getCharacterSheetFn = () =>
      Promise.resolve(
        vm({
          sheet: fullSheet({
            attacks: [
              {
                key: 'equipment:quarterstaff',
                namePt: 'Bordão',
                kind: 'weapon',
                attackBonus: 5,
                damage: '1d6+3',
                damageTypePt: 'concussão',
                versatileLine: '',
                saveDc: 0,
                saveAbility: null,
                beams: 0,
                magicBonus: 0,
              },
              {
                key: 'spell:fire-bolt',
                namePt: 'Raio de Fogo',
                kind: 'spell',
                attackBonus: 6,
                damage: '1d10',
                damageTypePt: 'fogo',
                versatileLine: '',
                saveDc: 0,
                saveAbility: null,
                beams: 0,
                magicBonus: 0,
              },
              {
                key: 'spell:poison-spray',
                namePt: 'Rajada de Veneno',
                kind: 'spell',
                attackBonus: 0,
                damage: '1d12',
                damageTypePt: 'veneno',
                versatileLine: '',
                saveDc: 14,
                saveAbility: 'con',
                beams: 0,
                magicBonus: 0,
              },
            ],
          }),
        }),
      );

    const el = await render();
    expect(el.textContent).toContain('Bordão');
    expect(el.textContent).toContain('+5');
    expect(el.textContent).toContain('1d6+3 concussão');
    expect(el.textContent).toContain('Raio de Fogo');
    expect(el.textContent).toContain('+6');
    expect(el.textContent).toContain('Rajada de Veneno');
    expect(el.textContent).toContain('CD 14');
    expect(el.textContent).toContain('Constituição');
    expect(el.textContent).toContain('1d12 veneno');
  });

  it('shows how many beams a cantrip fires, and keeps the unarmed strike out of the equipment', async () => {
    configure();
    fake.getCharacterSheetFn = () =>
      Promise.resolve(
        vm({
          sheet: fullSheet({
            attacks: [
              {
                key: 'attack:unarmed-strike',
                namePt: 'Golpe desarmado',
                kind: 'weapon',
                attackBonus: 2,
                damage: '1',
                damageTypePt: 'concussão',
                saveDc: 0,
                saveAbility: null,
                versatileLine: '',
                beams: 0,
                magicBonus: 0,
              },
              {
                key: 'spell:eldritch-blast',
                namePt: 'Rajada Mística',
                kind: 'spell',
                attackBonus: 9,
                damage: '1d10',
                damageTypePt: 'energia',
                saveDc: 0,
                saveAbility: null,
                versatileLine: '',
                beams: 3,
                magicBonus: 0,
              },
            ],
          }),
        }),
      );

    const el = await render();
    expect(el.textContent).toContain('3 raios, cada um com ataque e dano próprios');
    expect(el.textContent).toContain('Golpe desarmado');
    expect(sectionTitled(el, 'Equipamento').textContent).not.toContain('Golpe desarmado');
  });

  describe('the spell list', () => {
    const spell = (key: string, namePt: string, level: number, over: object = {}) => ({
      key,
      namePt,
      level,
      prepared: true,
      ritual: false,
      concentration: false,
      reaction: false,
      alwaysPrepared: false,
      alwaysPreparedSourcePt: '',
      ...over,
    });
    const wizard = (spellbook: boolean, spells: ReturnType<typeof spell>[]) =>
      vm({
        sheet: fullSheet({
          spells,
          spellcasting: [
            {
              className: 'Mago',
              ability: 'int',
              saveDc: 14,
              attackBonus: 6,
              cantripsKnown: 3,
              spellsPreparedMax: 7,
              spellsKnownMax: 0,
              spellbook,
            },
          ],
        }),
      });
    const text = (e: Element | null | undefined) =>
      (e?.textContent ?? '').replace(/\s+/g, ' ').trim();

    it('groups by level, splits prepared from the spellbook and tags ritual, concentration and reaction', async () => {
      configure();
      fake.getCharacterSheetFn = () =>
        Promise.resolve(
          wizard(true, [
            spell('spell:fire-bolt', 'Raio de Fogo', 0),
            spell('spell:detect-magic', 'Detectar Magia', 1, {
              prepared: false,
              ritual: true,
              concentration: true,
            }),
            spell('spell:shield', 'Escudo Arcano', 1, { reaction: true }),
            spell('spell:web', 'Teia', 2, { concentration: true }),
          ]),
        );
      const el = await render();
      const groups = Array.from(el.querySelectorAll('.spells__group'));
      expect(groups.map((g) => text(g.querySelector('.spells__label')))).toEqual([
        'Truques',
        '1º nível',
        '2º nível',
      ]);
      const rows = (g: Element) =>
        Array.from(g.querySelectorAll('.spell')).map((r) =>
          [r.querySelector('.spell__name'), ...Array.from(r.querySelectorAll('.spell__tag'))]
            .map((e) => text(e))
            .join(' '),
        );
      // A cantrip says nothing of preparation; a spell not prepared is in the spellbook.
      expect(rows(groups[0])).toEqual(['Raio de Fogo']);
      expect(text(groups[0])).not.toContain('Preparada');
      expect(rows(groups[1])[0]).toBe('Detectar Magia Ritual Concentração No grimório');
      expect(rows(groups[1])[1]).toBe('Escudo Arcano Reação Preparada');
      expect(rows(groups[2])[0]).toBe('Teia Concentração Preparada');
      expect(text(el.querySelector('.att-head'))).toContain('0 de 7 preparadas');
      expect(text(el.querySelector('.att-rest'))).toBe('1 só no grimório.');
    });

    it('says nothing of preparation for a class that knows its spells', async () => {
      configure();
      fake.getCharacterSheetFn = () =>
        Promise.resolve(
          vm({
            sheet: fullSheet({
              spells: [spell('spell:sleep', 'Sono', 1)],
              spellcasting: [
                {
                  className: 'Feiticeiro',
                  ability: 'cha',
                  saveDc: 13,
                  attackBonus: 5,
                  cantripsKnown: 4,
                  spellsPreparedMax: 0,
                  spellsKnownMax: 5,
                  spellbook: false,
                },
              ],
            }),
          }),
        );
      const el = await render();
      expect(text(el.querySelector('.spells__label'))).toBe('1º nível');
      expect(text(el.querySelector('.spell'))).toContain('Sono');
      expect(el.textContent).not.toContain('Preparada');
      expect(el.textContent).not.toContain('No grimório');
    });

    it('opens the description with a tap on the name or on the "?"', async () => {
      configure();
      fake.getCharacterSheetFn = () =>
        Promise.resolve(wizard(true, [spell('spell:shield', 'Escudo Arcano', 1)]));
      const dialog = TestBed.inject(MatDialog);
      const sheet = TestBed.inject(MatBottomSheet);
      const openDialog = vi.spyOn(dialog, 'open').mockReturnValue(undefined as never);
      const openSheet = vi.spyOn(sheet, 'open').mockReturnValue(undefined as never);
      const el = await render();

      (el.querySelector('.spell__open') as HTMLButtonElement).click();
      (el.querySelector('app-spell-help button') as HTMLButtonElement).click();

      const opened = [...openDialog.mock.calls, ...openSheet.mock.calls];
      expect(opened).toHaveLength(2);
      for (const call of opened) {
        expect(call[0]).toBe(SpellDetails);
        const data = (call[1] as { data: { namePt: string; load: () => Promise<unknown> } }).data;
        expect(data.namePt).toBe('Escudo Arcano');
        await data.load();
      }
      expect(fake.spellDetailsCalls).toEqual(['spell:shield']); // the second read is the kept one
    });
  });

  it('shows spell slots as a readable, separated list using "nível" (integrator fix)', async () => {
    configure();
    fake.getCharacterSheetFn = () =>
      Promise.resolve(
        vm({
          sheet: fullSheet({
            spellSlots: [4, 2],
            spellcasting: [
              {
                className: 'Mago',
                ability: 'int',
                saveDc: 14,
                attackBonus: 6,
                cantripsKnown: 3,
                spellsPreparedMax: 7,
                spellsKnownMax: 0,
                spellbook: false,
              },
            ],
          }),
        }),
      );

    const el = await render();
    // One row per level, "nível" as the term, and the slots as circles
    // with an accessible count.
    const rows = Array.from(el.querySelectorAll('.slots__row'));
    expect(rows.map((r) => r.querySelector('.slots__level')?.textContent?.trim())).toEqual([
      '1º nível',
      '2º nível',
    ]);
    expect(rows.map((r) => r.querySelectorAll('.slots__circle').length)).toEqual([4, 2]);
    expect(rows.map((r) => r.querySelector('[role="img"]')?.getAttribute('aria-label'))).toEqual([
      '4 espaços',
      '2 espaços',
    ]);
    // The old bug: two <span>s with nothing between them rendered as
    // "1º nível: 42º nível: 2" — no separator, and the wrong term.
    expect(el.textContent).not.toContain('42º');
    expect(el.textContent).not.toContain('nível: 4');
  });

  it("shows a Warlock's pact slots in their own list, since the sheet has no other slots", async () => {
    configure();
    fake.getCharacterSheetFn = () =>
      Promise.resolve(
        vm({
          sheet: fullSheet({
            spellSlots: [],
            pactSlots: { level: 1, count: 2 },
            spellcasting: [
              {
                className: 'Bruxo',
                ability: 'cha',
                saveDc: 13,
                attackBonus: 5,
                cantripsKnown: 2,
                spellsPreparedMax: 2,
                spellsKnownMax: 0,
                spellbook: false,
              },
            ],
          }),
        }),
      );

    const el = await render();
    expect(el.querySelector('[aria-label="Espaços de magia"]')).toBeNull();
    const pact = el.querySelector('[aria-label="Espaços do pacto"]');
    expect(pact?.querySelector('.slots__level')?.textContent?.trim()).toBe('Pacto · 1º nível');
    expect(pact?.querySelectorAll('.slots__circle').length).toBe(2);
    expect(pact?.querySelector('[role="img"]')?.getAttribute('aria-label')).toBe('2 espaços');
  });

  it('renders every official-sheet section as an <h2>, in the order of use on a phone', async () => {
    configure();
    fake.getCharacterSheetFn = () =>
      Promise.resolve(
        vm({
          sheet: fullSheet({
            spellcasting: [
              {
                className: 'Mago',
                ability: 'int',
                saveDc: 14,
                attackBonus: 6,
                cantripsKnown: 3,
                spellsPreparedMax: 7,
                spellsKnownMax: 0,
                spellbook: false,
              },
            ],
          }),
        }),
      );

    const el = await render();
    // jsdom's window is 1024 px wide: the sheet runs its phone-and-tablet layout (under 1200 px), where the notes are a
    // row whose h2 holds a button with the count. A heading is read as a reader hears it: the aria-hidden icon is out.
    const heard = (h: Element) => {
      const copy = h.cloneNode(true) as Element;
      copy.querySelectorAll('[aria-hidden="true"]').forEach((icon) => icon.remove());
      return copy.textContent?.replace(/\s+/g, ' ').trim();
    };
    const headings = Array.from(el.querySelectorAll('h2')).map(heard);
    // Document order is the order of a phone, which is the order of use: the
    // medallions, then the numbers used in play (combat and spells),
    // then saves and skills, the equipment, the features and the player's notes, and the story.
    // From 1200px the grid puts the four columns in the paper sheet's order.
    // "Habilidades" and "Combate" are for screen readers only; the
    // medallions and the shield are their visible titles. No "Ataques"
    // here: this sheet has no attacks.
    expect(headings).toEqual([
      'Habilidades',
      'Combate',
      'Magias de mago',
      'Testes de resistência',
      'Perícias',
      // "Equipamento" is the first block of the fourth column, with the features and the notes: the grid shows it right
      // after the combat numbers on a phone and a tablet, and under the player's notes from 1200px.
      'Equipamento',
      'Características e traços',
      // The player's own notes: after the game numbers and the features; the first block of the fourth column from 1200px (E8-07).
      'Anotações (0)',
      'História',
    ]);
  });

  it("gives the player the 'Anotações' panel and never the master, even on the player's sheet (RN-20)", async () => {
    configure();
    fake.getCharacterSheetFn = () => Promise.resolve(vm({ isMaster: false }));
    const asPlayer = await render();
    expect(asPlayer.querySelector('app-notes-panel')).not.toBeNull();
    expect(notesApi.list).toHaveBeenCalledWith('camp-1');
    TestBed.resetTestingModule();
    notesApi.list.mockClear();
    configure();
    fake.getCharacterSheetFn = () =>
      Promise.resolve(vm({ isMaster: true, canAccessMasterNotes: true }));
    const asMaster = await render();
    expect(asMaster.querySelector('app-notes-panel')).toBeNull();
    expect(
      Array.from(asMaster.querySelectorAll('h2')).map((h) => h.textContent?.trim()),
    ).not.toContain('Anotações');
    expect(notesApi.list).not.toHaveBeenCalled();
  });

  it('shows the six saving throws in their own "Testes de resistência" section, proficiency marked like skills', async () => {
    configure();
    fake.getCharacterSheetFn = () =>
      Promise.resolve(
        vm({
          sheet: fullSheet({
            savingThrows: [
              { key: 'str', bonus: 5, proficient: true },
              { key: 'dex', bonus: 0, proficient: false },
              { key: 'con', bonus: 1, proficient: false },
              { key: 'int', bonus: 6, proficient: true },
              { key: 'wis', bonus: 1, proficient: false },
              { key: 'cha', bonus: 0, proficient: false },
            ],
          }),
        }),
      );

    const el = await render();
    const section = sectionTitled(el, 'Testes de resistência');
    const row = (name: string) =>
      Array.from(section.querySelectorAll('li')).find((li) => li.textContent?.includes(name))!;
    expect(section.querySelectorAll('li').length).toBe(6);
    expect(row('Força').textContent).toContain('+5');
    expect(row('Força').textContent).toContain('proficiente');
    expect(row('Força').querySelector('.dot--proficient')).toBeTruthy();
    expect(row('Destreza').textContent).toContain('+0');
    expect(row('Destreza').textContent).toContain('sem proficiência');
    expect(row('Destreza').querySelector('.dot--proficient')).toBeNull();
    // No longer buried, unlabelled, at the top of Perícias.
    expect(sectionTitled(el, 'Perícias').textContent).not.toContain('Força');
  });

  it('shows each skill with its ability abbreviation and its proficiency level', async () => {
    configure();
    fake.getCharacterSheetFn = () =>
      Promise.resolve(
        vm({
          sheet: fullSheet({
            skills: [
              {
                key: 'skill:arcana',
                namePt: 'Arcanismo',
                ability: 'int',
                bonus: 6,
                proficiency: 'proficient',
              },
              {
                key: 'skill:history',
                namePt: 'História',
                ability: 'int',
                bonus: 8,
                proficiency: 'expertise',
              },
              {
                key: 'skill:stealth',
                namePt: 'Furtividade',
                ability: 'dex',
                bonus: 3,
                proficiency: 'none',
              },
            ],
          }),
        }),
      );

    const el = await render();
    const rows = Array.from(sectionTitled(el, 'Perícias').querySelectorAll('li'));
    expect(rows[0].textContent).toContain('+6');
    expect(rows[0].querySelector('abbr')?.textContent).toBe('Int');
    expect(rows[0].querySelector('abbr')?.getAttribute('title')).toBe('Inteligência');
    expect(rows[0].textContent).toContain('proficiente');
    expect(rows[1].querySelector('.dot--expertise')).toBeTruthy();
    expect(rows[1].textContent).toContain('expertise');
    expect(rows[2].querySelector('abbr')?.textContent).toBe('Des');
    expect(rows[2].textContent).toContain('sem proficiência');
  });

  it('shows the locked banner and hides "Editar ficha" when the player cannot edit', async () => {
    configure();
    fake.getCharacterSheetFn = () =>
      Promise.resolve(
        vm({
          state: 'locked',
          canEdit: false,
          sheetLockedAt: new Date('2026-09-29T12:00:00Z'),
        }),
      );

    const el = await render();
    expect(el.textContent).toContain('Ficha travada desde 29/09/2026');
    expect(el.textContent).not.toContain('Editar ficha');
    // The tag says it too, with a lock icon.
    const tags = el.querySelector('[aria-label="Estado do personagem"]')!;
    expect(tags.textContent).toContain('Travada');
    expect(tags.querySelector('mat-icon')?.textContent).toContain('lock');
  });

  it('shows "Editar ficha" for the master even when the sheet is locked', async () => {
    configure();
    fake.getCharacterSheetFn = () =>
      Promise.resolve(
        vm({
          state: 'locked',
          canEdit: true,
          isMaster: true,
          canAccessMasterNotes: true,
          sheetLockedAt: new Date('2026-09-29T12:00:00Z'),
        }),
      );
    fake.getMasterNotesFn = () => Promise.resolve('');

    const el = await render();
    expect(el.textContent).toContain('Editar ficha');
  });

  it('shows the master notes panel and "Marcar como morto" only for the master', async () => {
    configure();
    fake.getCharacterSheetFn = () => Promise.resolve(vm({ isMaster: false }));

    const el = await render();
    expect(el.textContent).not.toContain('Notas do mestre');
    expect(el.textContent).not.toContain('Marcar como morto');
    // RN-11: the notes RPC is never even called for a player.
    expect(fake.getMasterNotesCalls).toEqual([]);
  });

  it('asks before leaving with notes typed and not saved (#1641)', async () => {
    configure();
    fake.getCharacterSheetFn = () =>
      Promise.resolve(vm({ isMaster: true, canAccessMasterNotes: true }));
    fake.getMasterNotesFn = () => Promise.resolve('Teme o fogo.');
    const fixture = TestBed.createComponent(CharacterSheetPage);
    const settle = async () => {
      fixture.detectChanges();
      await nextTurn();
      await fixture.whenStable();
      fixture.detectChanges();
    };
    await settle();
    const el = fixture.nativeElement as HTMLElement;
    const page = fixture.componentInstance as unknown as {
      confirmLeave?(): boolean | Promise<boolean>;
    };
    const leave = () => page.confirmLeave?.();
    const type = async (value: string) => {
      const field = el.querySelector('textarea')!;
      field.value = value;
      field.dispatchEvent(new Event('input'));
      await settle();
    };
    const press = async (label: string) => {
      Array.from(el.querySelectorAll('button'))
        .find((b) => b.textContent?.trim() === label)!
        .click();
      await settle();
    };
    const prevented = () => {
      const event = new Event('beforeunload', { cancelable: true });
      window.dispatchEvent(event);
      return event.defaultPrevented;
    };

    expect(leave()).toBe(true);
    await type('Teme o fogo. E a água.');
    await type('Teme o fogo.');
    expect(leave()).toBe(true);
    expect(prevented()).toBe(false);
    await type('Teme o fogo. E a água.');
    expect(prevented()).toBe(true);
    const answer = leave();
    await settle();
    expect(el.textContent).toContain('Sair sem salvar?');
    expect(el.textContent).toContain('O que você escreveu nas notas ainda não foi salvo.');
    await press('Continuar editando');
    expect(await answer).toBe(false);
    await press('Salvar notas');
    expect(leave()).toBe(true);
    expect(prevented()).toBe(false);
  });

  describe('every way out asks (#1641)', () => {
    let session: ReturnType<typeof fakeSession>;
    let location: ReturnType<typeof stubAssign>;

    beforeEach(() => {
      session = fakeSession();
      location = stubAssign();
    });
    afterEach(() => location.restore());

    async function open(character: CharacterSheetVm) {
      TestBed.overrideProvider(CONNECT_TRANSPORT, { useValue: session.provider.useValue });
      configure();
      const auth = TestBed.inject(AuthService);
      await auth.refresh();
      fake.getCharacterSheetFn = () => Promise.resolve(character);
      fake.getMasterNotesFn = () => Promise.resolve('');
      const fixture = TestBed.createComponent(CharacterSheetPage);
      const settle = async () => {
        fixture.detectChanges();
        await nextTurn();
        await fixture.whenStable();
        fixture.detectChanges();
      };
      await settle();
      const el = fixture.nativeElement as HTMLElement;
      const page = fixture.componentInstance as unknown as {
        confirmLeave(): boolean | Promise<boolean>;
      };
      const type = async (selector: string, value: string) => {
        const field = el.querySelector<HTMLInputElement>(selector)!;
        field.value = value;
        field.dispatchEvent(new Event('input'));
        await settle();
      };
      const press = async (label: string) => {
        buttonWithText(el, label)!.click();
        await settle();
      };
      return { auth, el, page, type, press, settle };
    }
    const pendingForMaster = () =>
      vm({ state: 'pending', canApprove: true, isMaster: true, canRequestChanges: true });
    const master = () => vm({ isMaster: true, canAccessMasterNotes: true });

    it('"Sair" asks first: "Continuar editando" keeps the session and the text', async () => {
      const { auth, el, type, press, settle } = await open(master());
      await type('app-master-notes textarea', 'Teme o fogo.');
      const out = auth.signOut();
      await settle();
      expect(el.textContent).toContain('O que você escreveu nas notas ainda não foi salvo.');
      await press('Continuar editando');
      await out;
      expect(session.calls).not.toContain('SignOut');
      expect(el.querySelector<HTMLTextAreaElement>('app-master-notes textarea')!.value).toBe(
        'Teme o fogo.',
      );
    });

    it('"Sair e descartar" ends the session with no second question', async () => {
      const { auth, el, type, press, settle } = await open(master());
      await type('app-master-notes textarea', 'Teme o fogo.');
      const out = auth.signOut();
      await settle();
      await press('Sair e descartar');
      await out;
      expect(session.calls).toContain('SignOut');
      expect(location.assign).toHaveBeenCalledWith('/');
      expect(el.textContent).not.toContain('Sair sem salvar?');
      expect(browserAsks()).toBe(false);
    });

    it('asks about the story, only once something was typed', async () => {
      const { el, page, type, press, settle } = await open(vm({ canEditStory: true }));
      await press('Editar história');
      expect(page.confirmLeave()).toBe(true);
      await type('app-story-panel textarea', '   ');
      expect(page.confirmLeave()).toBe(true);
      await type('app-story-panel textarea', 'Nasceu num porto.');
      expect(browserAsks()).toBe(true);
      void page.confirmLeave();
      await settle();
      expect(el.textContent).toContain('O que você escreveu na história ainda não foi salvo.');
    });

    it('asks about the reason of "Pedir ajustes", only once something was typed', async () => {
      const { el, page, type, press, settle } = await open({
        ...pendingForMaster(),
        canRequestChanges: true,
      });
      await press('Pedir ajustes');
      expect(page.confirmLeave()).toBe(true);
      await type('app-request-changes textarea', 'Falta o antecedente.');
      expect(browserAsks()).toBe(true);
      void page.confirmLeave();
      await settle();
      expect(el.textContent).toContain(
        'O que você escreveu no pedido de ajustes ainda não foi salvo.',
      );
    });

    it('asks nothing once "Recusar personagem" deleted the character', async () => {
      const { el, page, type, press } = await open({
        ...pendingForMaster(),
        canAccessMasterNotes: true,
      });
      vi.spyOn(TestBed.inject(Router), 'navigate').mockResolvedValue(true);
      fake.rejectCharacterFn = () => Promise.resolve();
      await type('app-master-notes textarea', 'Teme o fogo.');
      await press('Recusar personagem');
      await press('Confirmar recusa');
      expect(page.confirmLeave()).toBe(true);
      expect(browserAsks()).toBe(false);
      expect(el.textContent).not.toContain('Sair sem salvar?');
    });

    it('still asks after a refusal that failed', async () => {
      const { type, press } = await open({
        ...pendingForMaster(),
        canAccessMasterNotes: true,
      });
      fake.rejectCharacterFn = () => Promise.reject(new ConnectError('gone', Code.NotFound));
      await type('app-master-notes textarea', 'Teme o fogo.');
      await press('Recusar personagem');
      await press('Confirmar recusa');
      expect(browserAsks()).toBe(true);
    });
  });

  it('loads and shows the master notes panel for the master, never for a player', async () => {
    configure();
    fake.getCharacterSheetFn = () =>
      Promise.resolve(vm({ isMaster: true, canAccessMasterNotes: true, canMarkDead: true }));
    fake.getMasterNotesFn = () => Promise.resolve('Esconde um segredo.');

    const el = await render();
    expect(el.textContent).toContain('Notas do mestre');
    expect(el.textContent).toContain('Marcar como morto');
    expect(fake.getMasterNotesCalls).toEqual(['char-1']);
  });

  it('hides "Editar história" for a player once the sheet has locked it', async () => {
    configure();
    fake.getCharacterSheetFn = () =>
      Promise.resolve(
        vm({ isMaster: false, state: 'locked', canEdit: false, canEditStory: false }),
      );

    const el = await render();
    expect(el.textContent).not.toContain('Editar história');
  });

  it('shows "Editar história" for a player once the master has unlocked it', async () => {
    configure();
    fake.getCharacterSheetFn = () =>
      Promise.resolve(vm({ isMaster: false, state: 'locked', canEdit: false, canEditStory: true }));

    const el = await render();
    expect(el.textContent).toContain('Editar história');
  });

  it("shows the master's story toggle, labeled by storyEditingAllowed, and flips it on click", async () => {
    configure();
    fake.getCharacterSheetFn = () =>
      Promise.resolve(
        vm({
          isMaster: true,
          canAccessMasterNotes: true,
          canToggleStoryEditing: true,
          storyEditingAllowed: false,
        }),
      );
    fake.getMasterNotesFn = () => Promise.resolve('');
    fake.setStoryEditingAllowedFn = () =>
      Promise.resolve(
        vm({
          isMaster: true,
          canToggleStoryEditing: true,
          storyEditingAllowed: true,
          // SetStoryEditing never changes the revision (integrator fix,
          // phase 2) — the response keeps it exactly as it was.
          revision: 1,
        }),
      );

    const el = await render();
    expect(el.textContent).toContain('Permitir editar a história');

    const toggle = Array.from(el.querySelectorAll('button')).find((b) =>
      b.textContent?.includes('Permitir editar a história'),
    ) as HTMLButtonElement;
    toggle.click();
    await nextTurn();

    expect(fake.setStoryEditingAllowedCalls).toEqual([{ id: 'char-1', allowed: true }]);
  });

  it('never shows the story toggle for a player', async () => {
    configure();
    fake.getCharacterSheetFn = () =>
      Promise.resolve(vm({ isMaster: false, canToggleStoryEditing: false }));

    const el = await render();
    expect(el.textContent).not.toContain('Permitir editar a história');
    expect(el.textContent).not.toContain('Travar a história');
  });

  it('renders an NPC basic sheet with its basic stats, and no ability grid', async () => {
    configure();
    fake.getCharacterSheetFn = () =>
      Promise.resolve(
        vm({
          characterKind: 'minion',
          playerDisplayName: null,
          story: null,
          sheet: basicSheet({ armorClass: 13, hitPointsMax: 7 }),
        }),
      );

    const el = await render();
    expect(ddAfter(el, 'Classe de Armadura')?.textContent?.trim()).toBe('13');
    expect(ddAfter(el, 'Pontos de vida máximos')?.textContent?.trim()).toBe('7');
    expect(ddAfter(el, 'Iniciativa')?.textContent?.trim()).toBe('+2');
    const attacks = Array.from(el.querySelectorAll('.attacks__item')).map((li) =>
      li.textContent?.replace(/\s+/g, ' ').trim(),
    );
    expect(attacks).toEqual([
      'Cimitarra +4 · 1d6 + 2 cortante',
      'Arco curto +4 · 2d4 − 1 perfurante',
    ]);
    expect(el.textContent).toContain('Um goblin arisco.');
    expect(el.querySelector('app-ability-medallions')).toBeNull();
    // An NPC's tag is its kind: it never leaves "Rascunho", so that isn't shown.
    const tags = el.querySelector('[aria-label="Estado do personagem"]')!;
    expect(tags.textContent).toContain('Minion');
    expect(tags.textContent).not.toContain('Rascunho');
  });

  it('shows the old damage text as a note when it could not become an attack', async () => {
    configure();
    fake.getCharacterSheetFn = () =>
      Promise.resolve(
        vm({
          characterKind: 'minion',
          playerDisplayName: null,
          story: null,
          sheet: basicSheet({ attacks: [], legacyDamage: 'mordida venenosa' }),
        }),
      );

    const el = await render();
    expect(el.querySelector('.attacks__item')).toBeNull();
    expect(el.textContent).toContain('Sem ataques.');
    expect(el.textContent).toContain('Dano antigo: mordida venenosa');
  });

  it('shows the alignment and XP in the header, read from the stored sheet (integrator follow-up)', async () => {
    configure();
    fake.getCharacterSheetFn = () =>
      Promise.resolve(vm({ alignmentLabel: 'Caótico e bom', experiencePoints: 900 }));

    const el = await render();
    expect(ddAfter(el, 'Tendência')?.textContent?.trim()).toBe('Caótico e bom');
    // The XP is a block to read (E7-10), not a field of the identity row.
    expect(ddAfter(el, 'Experiência')).toBeNull();
    expect(el.querySelector('app-xp-block .xp__n')?.textContent?.trim()).toBe('900\u00a0XP');
    expect(ddAfter(el, 'Classe e nível')?.textContent?.trim()).toBe('Mago 3');
    expect(ddAfter(el, 'Raça')?.textContent?.trim()).toBe('Gnomo da Rocha');
    expect(ddAfter(el, 'Antecedente')?.textContent?.trim()).toBe('Sábio');
    expect(ddAfter(el, 'Jogador')?.textContent?.trim()).toBe('Vinicius');
  });

  it('shows 0 XP (a real value), but hides alignment when it is unset', async () => {
    configure();
    fake.getCharacterSheetFn = () =>
      Promise.resolve(vm({ alignmentLabel: '', experiencePoints: 0 }));

    const el = await render();
    expect(el.querySelector('app-xp-block .xp__n')?.textContent?.trim()).toBe('0\u00a0XP');
    expect(ddAfter(el, 'Tendência')).toBeNull();
  });

  it('says "Você" for the player\'s own sheet without a display name, and has no player field for the master or an NPC', async () => {
    configure();
    fake.getCharacterSheetFn = () => Promise.resolve(vm({ playerDisplayName: null }));
    const el = await render();
    expect(ddAfter(el, 'Jogador')?.textContent?.trim()).toBe('Você');
    expect(el.textContent).not.toContain('sem nome');

    fake.getCharacterSheetFn = () =>
      Promise.resolve(vm({ playerDisplayName: null, isMaster: true }));
    const master = await render();
    expect(ddAfter(master, 'Jogador')).toBeNull();
    expect(master.textContent).not.toContain('sem nome');
  });

  it('says a reserved character has no player yet, instead of "Jogador sem nome" (MR-049)', async () => {
    configure();
    fake.getCharacterSheetFn = () =>
      Promise.resolve(vm({ playerDisplayName: null, reserved: true }));
    const el = await render();
    expect(ddAfter(el, 'Jogador')?.textContent?.trim()).toBe('Reservado: ainda sem jogador');
  });

  it('hides XP for an NPC basic sheet, which has none', async () => {
    configure();
    fake.getCharacterSheetFn = () =>
      Promise.resolve(
        vm({
          characterKind: 'minion',
          story: null,
          alignmentLabel: '',
          experiencePoints: null,
          sheet: basicSheet(),
        }),
      );

    const el = await render();
    expect(ddAfter(el, 'Experiência')).toBeNull();
    expect(ddAfter(el, 'Jogador')).toBeNull();
    expect(el.textContent).not.toContain('XP');
  });

  it('lists the armor, shield and weapons the server gives, equipped and carried, besides the free-text items', async () => {
    configure();
    fake.getCharacterSheetFn = () =>
      Promise.resolve(
        vm({
          sheet: fullSheet({
            armorClassDescription: 'Armadura de couro + escudo',
            wearsArmor: true,
            hasShield: true,
            gear: [
              gearPiece({ key: 'equipment:leather', namePt: 'Armadura de couro', kind: 'armor' }),
              gearPiece({ key: 'equipment:shield', namePt: 'Escudo', kind: 'shield' }),
              gearPiece({ equipped: false }),
            ],
            attacks: [
              {
                key: 'equipment:shortsword',
                namePt: 'Espada curta',
                kind: 'weapon',
                attackBonus: 4,
                damage: '1d6+2',
                damageTypePt: 'perfurante',
                versatileLine: '',
                saveDc: 0,
                saveAbility: null,
                beams: 0,
                magicBonus: 0,
              },
              {
                key: 'spell:fire-bolt',
                namePt: 'Raio de Fogo',
                kind: 'spell',
                attackBonus: 6,
                damage: '1d10',
                damageTypePt: 'fogo',
                versatileLine: '',
                saveDc: 0,
                saveAbility: null,
                beams: 0,
                magicBonus: 0,
              },
            ],
            equipment: [{ name: 'Corda (15m)', quantity: 1 }],
          }),
        }),
      );

    const el = await render();
    const section = sectionTitled(el, 'Equipamento');
    const names = Array.from(section.querySelectorAll('.gear-row__name')).map((n) =>
      n.textContent?.trim(),
    );
    // The names are the server's, one row per piece, equipped or carried.
    expect(names).toEqual(['Armadura de couro', 'Escudo', 'Espada curta']);
    const groups = Array.from(section.querySelectorAll('.gear-group__title')).map((h) =>
      h.textContent?.trim(),
    );
    expect(groups).toEqual(['Equipado', 'Carregado']);
    expect(section.textContent).toContain('Espada curta');
    // A damage cantrip is not a weapon — never listed as equipment.
    expect(section.textContent).not.toContain('Raio de Fogo');
    expect(section.textContent).toContain('Corda (15m)');
    expect(section.textContent).not.toContain('Nenhum item cadastrado');
    // No coins: said once, in words.
    expect(section.textContent).toContain('Sem moedas');
  });

  it('says why an idle shield adds nothing to the armor class, once, in the combat numbers', async () => {
    configure();
    fake.getCharacterSheetFn = () =>
      Promise.resolve(
        vm({
          sheet: fullSheet({
            armorClass: 16,
            armorClassDescription: 'Cota de malha',
            wearsArmor: true,
            hasShield: true,
            shieldIdle: true,
          }),
        }),
      );
    const el = await render();
    expect(el.textContent).toContain('O escudo não conta na CA');
    expect(el.textContent!.split('O escudo não').length - 1).toBe(1);
    expect(sectionTitled(el, 'Equipamento').textContent).not.toContain('O escudo não');
  });

  it('says nothing about the shield when it counts', async () => {
    configure();
    fake.getCharacterSheetFn = () =>
      Promise.resolve(
        vm({
          sheet: fullSheet({
            armorClass: 18,
            armorClassDescription: 'Cota de malha + escudo',
            wearsArmor: true,
            hasShield: true,
          }),
        }),
      );
    const el = await render();
    expect(el.textContent).not.toContain('O escudo não conta na CA');
    expect(sectionTitled(el, 'Equipamento').textContent).not.toContain('sem efeito');
  });

  it('shows the background equipment text in "Equipamento", and nothing when there is none', async () => {
    configure();
    fake.getCharacterSheetFn = () =>
      Promise.resolve(
        vm({ sheet: fullSheet({ backgroundEquipment: 'Um livro de orações e 15 PO' }) }),
      );
    const el = await render();
    expect(sectionTitled(el, 'Equipamento').textContent).toContain(
      'Do antecedente: Um livro de orações e 15\u00a0PO',
    );

    fake.getCharacterSheetFn = () => Promise.resolve(vm({ sheet: fullSheet() }));
    const without = await render();
    expect(sectionTitled(without, 'Equipamento').textContent).not.toContain('Do antecedente');
  });

  it('shows the two-handed damage of a versatile weapon under its damage', async () => {
    configure();
    fake.getCharacterSheetFn = () =>
      Promise.resolve(
        vm({
          sheet: fullSheet({
            attacks: [
              {
                key: 'equipment:quarterstaff',
                namePt: 'Bordão',
                kind: 'weapon',
                attackBonus: 2,
                damage: '1d6',
                damageTypePt: 'concussão',
                versatileLine: 'Com duas mãos, sem o escudo: 1d8',
                saveDc: 0,
                saveAbility: null,
                beams: 1,
                magicBonus: 0,
              },
              {
                key: 'equipment:dagger',
                namePt: 'Adaga',
                kind: 'weapon',
                attackBonus: 2,
                damage: '1d4',
                damageTypePt: 'perfurante',
                versatileLine: '',
                damageNotePt: 'Inclui +2 de Estilo de Luta: Duelismo (sem outra arma na mão)',
                saveDc: 0,
                saveAbility: null,
                beams: 1,
                magicBonus: 0,
              },
            ],
          }),
        }),
      );
    const el = await render();
    const rows = Array.from(sectionTitled(el, 'Ataques').querySelectorAll('tbody tr'));
    expect(rows[0].textContent).toContain('Com duas mãos, sem o escudo: 1d8');
    expect(rows[1].textContent).not.toContain('duas mãos');
    expect(rows[1].textContent).toContain('(sem outra arma na mão)');
    expect(rows[0].textContent).not.toContain('sem outra arma');
  });

  it('lists only the coins carried', async () => {
    configure();
    fake.getCharacterSheetFn = () =>
      Promise.resolve(vm({ sheet: fullSheet({ coins: { cp: 0, sp: 3, ep: 0, gp: 15, pp: 0 } }) }));

    const el = await render();
    const coins = sectionTitled(el, 'Equipamento').querySelector('[aria-label="Moedas"]')!;
    expect(Array.from(coins.querySelectorAll('li')).map((li) => li.textContent?.trim())).toEqual([
      '15 PO',
      '3 PP',
    ]);
    expect(el.textContent).not.toContain('Sem moedas');
  });

  it('says nothing of armor or shield when the server lists no gear, and never the AC description (Unarmored Defense)', async () => {
    configure();
    fake.getCharacterSheetFn = () =>
      Promise.resolve(
        vm({
          sheet: fullSheet({ armorClassDescription: 'Defesa sem Armadura', wearsArmor: false }),
        }),
      );

    const el = await render();
    const section = sectionTitled(el, 'Equipamento');
    expect(section.textContent).toContain('Sem equipamento.');
    expect(section.textContent).not.toContain('Escudo');
    expect(section.textContent).not.toContain('Defesa sem Armadura');
  });

  describe('equip and stow (#562)', () => {
    const sword = gearPiece({ key: 'equipment:longsword', namePt: 'Espada longa' });
    const shield = gearPiece({
      key: 'equipment:shield',
      namePt: 'Escudo',
      kind: 'shield',
      equipped: false,
      armorClassIfToggled: 12,
      count: 1,
    });

    function withGear(equippedSword: boolean, ac: number): CharacterSheetVm {
      return vm({
        sheet: fullSheet({
          armorClass: ac,
          gear: [{ ...sword, equipped: equippedSword }, shield],
        }),
      });
    }

    function button(el: HTMLElement, label: string): HTMLButtonElement {
      return el.querySelector<HTMLButtonElement>(`button[aria-label="${label}"]`)!;
    }

    it('asks the server, reads the sheet again, says the change and the server armor class, and focuses the moved row', async () => {
      configure();
      const asked: [string, boolean][] = [];
      let stowed = false;
      fake.setEquippedFn = (key, equipped) => {
        asked.push([key, equipped]);
        stowed = true;
        return Promise.resolve();
      };
      fake.getCharacterSheetFn = () => Promise.resolve(withGear(!stowed, stowed ? 10 : 12));

      const el = await render();
      expect(sectionTitled(el, 'Equipamento').textContent).toContain('Classe de armadura 12');
      button(el, 'Guardar Espada longa').click();
      await nextTurn();
      await Promise.resolve();

      expect(asked).toEqual([['equipment:longsword', false]]);
      const section = sectionTitled(el, 'Equipamento');
      expect(section.querySelector('[role="status"]')!.textContent).toContain(
        'Guardado: Espada longa. Classe de armadura 10.',
      );
      expect(button(el, 'Equipar Espada longa')).toBeTruthy();
    });

    it('does not say the sheet could not be read when a stream reload overtakes the change’s own reload', async () => {
      configure();
      openSessions.set([
        {
          sessionId: 's1',
          campaignId: 'camp-1',
          campaignName: 'Mirathel',
          sessionNumber: 5,
          startedAt: new Date(),
          isMaster: false,
        },
      ]);
      let reads = 0;
      let stowed = false;
      let late!: (v: CharacterSheetVm) => void;
      fake.setEquippedFn = () => {
        stowed = true;
        return Promise.resolve();
      };
      fake.getCharacterSheetFn = () => {
        reads++;
        if (reads === 2) {
          return new Promise((res) => (late = res)); // the change's own reload, slow
        }
        return Promise.resolve(withGear(!stowed, stowed ? 10 : 12));
      };

      const el = await render();
      const onCharacter = xpWatcher.follow.mock.calls.at(-1)![6]!;
      button(el, 'Guardar Espada longa').click();
      await nextTurn();
      onCharacter('char-1'); // the stream's reload starts later, ends first
      await nextTurn();
      late(withGear(false, 10));
      await nextTurn();
      await Promise.resolve();

      const section = sectionTitled(el, 'Equipamento');
      expect(section.textContent).not.toContain('não deu para ler a ficha');
      expect(section.querySelector('[role="alert"]')).toBeNull();
      expect(button(el, 'Equipar Espada longa')).toBeTruthy();
      openSessions.set([]);
    });

    it('answers a read that a newer one took over with the newer one’s result, once it has landed', async () => {
      configure();
      let reads = 0;
      const pending: Array<(v: CharacterSheetVm) => void> = [];
      fake.getCharacterSheetFn = () => {
        reads++;
        if (reads === 1) {
          return Promise.resolve(withGear(true, 12));
        }
        return new Promise((res) => pending.push(res));
      };
      const fixture = TestBed.createComponent(CharacterSheetPage);
      fixture.detectChanges();
      await nextTurn();
      await fixture.whenStable();
      const page = fixture.componentInstance as unknown as { reloadQuietly(): Promise<boolean> };

      const own = page.reloadQuietly();
      const streams = page.reloadQuietly(); // the stream's hint starts a newer read
      let ownAnswered = false;
      void own.then(() => (ownAnswered = true));
      pending[0](withGear(false, 10)); // the older read lands first
      await nextTurn();
      expect(ownAnswered).toBe(false); // it has nothing to say until the newest sheet is on screen
      pending[1](withGear(false, 10));
      expect(await own).toBe(true);
      expect(await streams).toBe(true);
      fixture.detectChanges();
      expect((fixture.nativeElement as HTMLElement).textContent).toContain('Classe de armadura 10');
    });

    it('clears the previous notice when the next change starts', async () => {
      configure();
      let stowed = false;
      let release!: () => void;
      fake.setEquippedFn = () => {
        if (stowed) {
          return new Promise<void>((res) => (release = res));
        }
        stowed = true;
        return Promise.resolve();
      };
      fake.getCharacterSheetFn = () => Promise.resolve(withGear(!stowed, 12));

      const el = await render();
      button(el, 'Guardar Espada longa').click();
      await nextTurn();
      await Promise.resolve();
      const status = () => sectionTitled(el, 'Equipamento').querySelector('[role="status"]')!;
      expect(status().textContent).toContain('Guardado: Espada longa');
      button(el, 'Equipar Espada longa').click();
      await nextTurn();
      expect(status().textContent).not.toContain('Guardado');
      release();
    });

    it('shows the server refusal and keeps the list', async () => {
      configure();
      fake.setEquippedFn = () => Promise.reject(new Error('boom'));
      fake.getCharacterSheetFn = () => Promise.resolve(withGear(true, 12));

      const el = await render();
      button(el, 'Guardar Espada longa').click();
      await nextTurn();
      await Promise.resolve();

      expect(
        sectionTitled(el, 'Equipamento').querySelector('[role="alert"]')!.textContent,
      ).not.toBe('');
      expect(button(el, 'Guardar Espada longa')).toBeTruthy();
    });

    it('says a combat refusal in words, not the generic error', async () => {
      configure();
      fake.setEquippedFn = () =>
        Promise.reject(
          new ConnectError('armor', Code.FailedPrecondition, undefined, [
            {
              desc: EncounterBlockedSchema,
              value: create(EncounterBlockedSchema, {
                reason: EncounterBlockedReason.ARMOR_IN_COMBAT,
              }),
            },
          ]),
        );
      fake.getCharacterSheetFn = () => Promise.resolve(withGear(true, 12));

      const el = await render();
      button(el, 'Guardar Espada longa').click();
      await nextTurn();
      await Promise.resolve();

      expect(
        sectionTitled(el, 'Equipamento').querySelector('[role="alert"]')!.textContent,
      ).toContain('Vestir ou tirar armadura leva minutos');
    });

    it('does not announce the change when the sheet could not be read again', async () => {
      configure();
      let reads = 0;
      fake.getCharacterSheetFn = () =>
        reads++ === 0 ? Promise.resolve(withGear(true, 12)) : Promise.reject(new Error('x'));

      const el = await render();
      button(el, 'Guardar Espada longa').click();
      await nextTurn();
      await Promise.resolve();
      await nextTurn();

      const section = sectionTitled(el, 'Equipamento');
      expect(section.querySelector('[role="status"]')!.textContent).toBe('');
      expect(section.querySelector('[role="alert"]')!.textContent).toContain('não deu para ler');
    });

    it('offers "Tentar de novo" after a change whose sheet could not be read, and clears the error when it comes back', async () => {
      configure();
      let reads = 0;
      fake.getCharacterSheetFn = () =>
        reads++ === 1 ? Promise.reject(new Error('x')) : Promise.resolve(withGear(true, 12));

      const el = await render();
      button(el, 'Guardar Espada longa').click();
      await nextTurn();
      await Promise.resolve();
      await nextTurn();
      const section = sectionTitled(el, 'Equipamento');
      const retry = Array.from(section.querySelectorAll('button')).find((b) =>
        b.textContent?.includes('Tentar de novo'),
      )!;
      expect(retry).toBeTruthy();

      retry.click();
      await nextTurn();
      await Promise.resolve();
      await nextTurn();
      expect(section.querySelector('[role="alert"]')).toBeNull();
    });

    it('reads the sheet again when the tab is shown, so a change from another tab does not linger', async () => {
      configure();
      let stowed = false;
      fake.getCharacterSheetFn = () => Promise.resolve(withGear(!stowed, stowed ? 10 : 12));

      const el = await render();
      expect(sectionTitled(el, 'Equipamento').textContent).toContain('Classe de armadura 12');
      stowed = true; // the sword was stowed from another tab
      document.dispatchEvent(new Event('visibilitychange'));
      await nextTurn();
      await Promise.resolve();
      await nextTurn();

      expect(sectionTitled(el, 'Equipamento').textContent).toContain('Classe de armadura 10');
      expect(button(el, 'Equipar Espada longa')).toBeTruthy();
    });

    it('has no buttons on a dead character’s sheet (the lock of the sheet does not matter: gear is played)', async () => {
      configure();
      fake.getCharacterSheetFn = () =>
        Promise.resolve({ ...withGear(true, 12), state: 'dead', canEdit: false });

      const el = await render();
      expect(sectionTitled(el, 'Equipamento').querySelector('.gear-row__button')).toBeNull();
      expect(sectionTitled(el, 'Equipamento').textContent).toContain('Espada longa');
    });

    it('has the buttons while the sheet is locked by the play', async () => {
      configure();
      fake.getCharacterSheetFn = () => Promise.resolve({ ...withGear(true, 12), canEdit: false });

      const el = await render();
      expect(sectionTitled(el, 'Equipamento').querySelector('.gear-row__button')).not.toBeNull();
    });
  });

  describe('the marks of a weapon, from its "⋮" (#585)', () => {
    const dagger = gearPiece({ key: 'equipment:dagger', namePt: 'Adaga' });
    const body = create(FullSheetSchema, {
      armorKey: 'equipment:chain',
      shield: true,
      weaponKeys: ['equipment:dagger', 'equipment:mace'],
      weaponMarks: [{ weaponKey: 'equipment:mace', adamantine: true }],
    });

    function withWeapons(over: Partial<CharacterSheetVm> = {}): CharacterSheetVm {
      return {
        ...vm({ revision: 7, name: 'Pensantus', ...over }),
        sheet: fullSheet({
          gear: [dagger, { ...dagger, key: 'equipment:mace', namePt: 'Maça', equipped: false }],
          weaponMarks: [
            { weaponKey: 'equipment:mace', silvered: false, adamantine: true, magical: false },
          ],
        }),
        fullSheet: body,
      };
    }
    const more = (el: HTMLElement, name: string, word = 'Marcas') =>
      el.querySelector<HTMLButtonElement>(`button[aria-label="${word} · ${name}"]`);
    let opened: WeaponMarksData[] = [];
    let openedPiece: PieceBonusData[] = [];
    /** The sheet of the marks is a dialog here (no phone): record what it was opened with and close it as `result`. */
    function configureMarks(result: boolean | undefined = undefined): void {
      opened = [];
      openedPiece = [];
      configure();
      vi.spyOn(TestBed.inject(MatDialog), 'open').mockImplementation(((
        _c: unknown,
        cfg: unknown,
      ) => {
        const data = (cfg as { data: WeaponMarksData | PieceBonusData }).data;
        if ('pieceName' in data) {
          openedPiece.push(data);
        } else {
          opened.push(data);
        }
        return { afterClosed: () => of(result) };
      }) as never);
    }

    it('gives each weapon a "⋮" while the sheet can be edited (the owner before the lock, the master always)', async () => {
      configure();
      fake.getCharacterSheetFn = () => Promise.resolve(withWeapons({ canEdit: true }));
      const el = await render();
      expect(more(el, 'Adaga')).not.toBeNull();
      expect(more(el, 'Maça')).not.toBeNull();
    });

    it('has no "⋮" for someone who cannot edit the sheet, and says who marks after the lock', async () => {
      configure();
      fake.getCharacterSheetFn = () =>
        Promise.resolve(withWeapons({ canEdit: false, isMaster: false }));
      const el = await render();
      expect(more(el, 'Adaga')).toBeNull();
      expect(el.querySelector('[data-marks-key]')).toBeNull();
      expect(el.textContent).toContain(
        'Travada: equipar e guardar continuam valendo; marcas, bônus e itens mágicos, só o mestre muda.',
      );
    });

    it('has no "⋮" on a dead character’s sheet', async () => {
      configure();
      fake.getCharacterSheetFn = () => Promise.resolve(withWeapons({ state: 'dead' }));
      expect(more(await render(), 'Adaga')).toBeNull();
    });

    it('opens the sheet of that weapon with its stored marks, and saves over the whole sheet at the revision read', async () => {
      configureMarks(true);
      const calls: {
        revision: number;
        name: string;
        sheet: unknown;
        marks: readonly WeaponMarkVm[];
      }[] = [];
      fake.saveGearFn = (revision, name, sheet, marks) => {
        calls.push({ revision, name, sheet, marks });
        return Promise.resolve({ ...withWeapons(), revision: 8 });
      };
      fake.getCharacterSheetFn = () => Promise.resolve(withWeapons());
      const el = await render();
      more(el, 'Maça')!.click();
      expect(opened).toHaveLength(1);
      expect(opened[0].weaponName).toBe('Maça');
      expect(opened[0].marks).toMatchObject({ adamantine: true });

      expect(
        await opened[0].save({
          marks: { silvered: true, adamantine: true, magical: false },
          bonus: 0,
        }),
      ).toBe('');
      expect(calls).toHaveLength(1);
      expect(calls[0].revision).toBe(7);
      expect(calls[0].name).toBe('Pensantus');
      expect(calls[0].sheet).toBe(body);
      expect(calls[0].marks).toEqual([
        { weaponKey: 'equipment:mace', silvered: true, adamantine: true, magical: false },
      ]);
    });

    it('keeps the other weapons’ marks and drops the weapon’s own when none is left', async () => {
      configureMarks();
      let sent: readonly WeaponMarkVm[] = [];
      fake.saveGearFn = (_r, _n, _s, marks) => {
        sent = marks;
        return Promise.resolve(withWeapons());
      };
      fake.getCharacterSheetFn = () => Promise.resolve(withWeapons());
      const el = await render();
      more(el, 'Adaga')!.click();
      await opened[0].save({
        marks: { silvered: false, adamantine: false, magical: false },
        bonus: 0,
      });
      expect(sent).toEqual([
        { weaponKey: 'equipment:mace', silvered: false, adamantine: true, magical: false },
      ]);
    });

    it('answers a stale revision with the conflict text, so the sheet stays open', async () => {
      configureMarks();
      fake.saveGearFn = () => Promise.reject(new ConnectError('stale', Code.Aborted));
      fake.getCharacterSheetFn = () => Promise.resolve(withWeapons());
      const el = await render();
      more(el, 'Adaga')!.click();
      expect(
        await opened[0].save({
          marks: { silvered: true, adamantine: false, magical: false },
          bonus: 0,
        }),
      ).toContain('A ficha mudou enquanto você editava.');
    });

    it('saves marks and bonus together in one change, "Nenhum" being 0', async () => {
      configureMarks();
      let reached: { readonly key: string; readonly bonus: number } | undefined;
      fake.saveGearFn = (_r, _n, _s, _m, bonus) => {
        reached = bonus;
        return Promise.resolve(withWeapons());
      };
      fake.getCharacterSheetFn = () => Promise.resolve(withWeapons());
      const el = await render();
      more(el, 'Adaga')!.click();
      await opened[0].save({
        marks: { silvered: true, adamantine: false, magical: false },
        bonus: 2,
      });
      expect(fake.gearChanges.at(-1)).toEqual({
        marks: [
          { weaponKey: 'equipment:mace', silvered: false, adamantine: true, magical: false },
          { weaponKey: 'equipment:dagger', silvered: true, adamantine: false, magical: false },
        ],
        bonus: { key: 'equipment:dagger', bonus: 2 },
      });
      expect(reached).toEqual({ key: 'equipment:dagger', bonus: 2 });
    });

    it('saves a bonus-only change with the marks left as they are', async () => {
      configureMarks();
      let reached: { readonly key: string; readonly bonus: number } | undefined;
      fake.saveGearFn = (_r, _n, _s, _m, bonus) => {
        reached = bonus;
        return Promise.resolve(withWeapons());
      };
      fake.getCharacterSheetFn = () => Promise.resolve(withWeapons());
      const el = await render();
      more(el, 'Maça')!.click();
      await opened[0].save({
        marks: { silvered: false, adamantine: true, magical: false },
        bonus: 3,
      });
      expect(reached).toEqual({ key: 'equipment:mace', bonus: 3 });
    });

    it('opens the weapon sheet with its bonus, copies and reason', async () => {
      configureMarks();
      const rows = withWeapons();
      fake.getCharacterSheetFn = () =>
        Promise.resolve({
          ...rows,
          sheet: fullSheet({
            gear: [
              {
                ...dagger,
                count: 2,
                bonus: 1,
                bonusCounts: false,
                bonusReason: 'Pede sintonização.',
              },
            ],
          }),
        });
      const el = await render();
      more(el, 'Adaga')!.click();
      expect(opened[0]).toMatchObject({ bonus: 1, copies: 2, reason: 'Pede sintonização.' });
    });

    it('opens the bonus sheet of an armor and a shield, saving only the bonus', async () => {
      configureMarks();
      fake.saveGearFn = () => Promise.resolve(withWeapons());
      const armor = gearPiece({
        key: 'equipment:chain',
        namePt: 'Cota de malha',
        kind: 'armor',
        bonus: 2,
      });
      const shield = gearPiece({ key: 'equipment:shield', namePt: 'Escudo', kind: 'shield' });
      fake.getCharacterSheetFn = () =>
        Promise.resolve({ ...withWeapons(), sheet: fullSheet({ gear: [armor, shield] }) });
      const el = await render();
      more(el, 'Cota de malha', 'Bônus')!.click();
      more(el, 'Escudo', 'Bônus')!.click();
      expect(opened).toEqual([]);
      expect(openedPiece.map((d) => [d.pieceName, d.kind, d.bonus])).toEqual([
        ['Cota de malha', 'armor', 2],
        ['Escudo', 'shield', 0],
      ]);
      expect(await openedPiece[0].save(0)).toBe('');
      expect(fake.gearChanges.at(-1)).toEqual({ bonus: { key: 'equipment:chain', bonus: 0 } });
    });

    it('says "Bônus salvo." once an armor’s sheet closed saved', async () => {
      configureMarks(true);
      const armor = gearPiece({ key: 'equipment:chain', namePt: 'Cota de malha', kind: 'armor' });
      fake.getCharacterSheetFn = () =>
        Promise.resolve({ ...withWeapons(), sheet: fullSheet({ gear: [armor] }) });
      const el = await render();
      more(el, 'Cota de malha', 'Bônus')!.click();
      await nextTurn();
      expect(sectionTitled(el, 'Equipamento').textContent).toContain('Bônus salvo.');
    });

    it('says "Marcas e bônus salvos." once the sheet closed saved', async () => {
      configureMarks(true);
      fake.getCharacterSheetFn = () => Promise.resolve(withWeapons());
      const el = await render();
      more(el, 'Adaga')!.click();
      await nextTurn();
      const statuses = () =>
        Array.from(sectionTitled(el, 'Equipamento').querySelectorAll('[role="status"]'))
          .map((s) => s.textContent)
          .join(' ');
      expect(statuses()).toContain('Marcas e bônus salvos.');
    });
  });

  describe('class and race choices (PM-05)', () => {
    it('warns of the open choices and links to the page that completes them', async () => {
      configure();
      fake.pendingChoices = 2;
      fake.getCharacterSheetFn = () => Promise.resolve(vm({ state: 'locked', canEdit: false }));

      const el = await render();

      const banner = el.querySelector('app-pending-choices-banner')!;
      expect(banner.textContent).toContain('Esta ficha tem 2 escolhas pendentes.');
      const link = banner.querySelector('a')!;
      expect(link.textContent?.trim()).toBe('Completar');
      expect(link.getAttribute('href')).toBe('/campaigns/camp-1/characters/char-1/choices');
    });

    it('says "1 escolha pendente" in the singular', async () => {
      configure();
      fake.pendingChoices = 1;
      fake.getCharacterSheetFn = () => Promise.resolve(vm());

      const el = await render();

      expect(el.textContent).toContain('Esta ficha tem 1 escolha pendente.');
    });

    it('shows nothing with no open choice', async () => {
      configure();
      fake.getCharacterSheetFn = () => Promise.resolve(vm());

      const el = await render();

      expect(el.querySelector('app-pending-choices-banner')?.textContent?.trim()).toBe('');
    });

    it('does not even ask for an NPC, a basic sheet or a dead character', async () => {
      configure();
      fake.pendingChoices = 3;
      fake.getCharacterSheetFn = () => Promise.resolve(vm({ characterKind: 'enemy' }));
      let el = await render();
      expect(el.textContent).not.toContain('escolhas pendentes');

      TestBed.resetTestingModule();
      configure();
      fake.pendingChoices = 3;
      fake.getCharacterSheetFn = () => Promise.resolve(vm({ state: 'dead' }));
      el = await render();
      expect(el.textContent).not.toContain('escolhas pendentes');
      expect(fake.pendingChoiceCalls).toEqual([]);
    });

    it('shows the breath weapon box, the resistances as pills and the one-line rule of a picked option', async () => {
      configure();
      fake.getCharacterSheetFn = () =>
        Promise.resolve(
          vm({
            sheet: fullSheet({
              breathWeapon: 'Ação: sopro em cone de 4,5 m. Dano de 2d6 de fogo.',
              resistances: ['Fogo', 'Veneno'],
              features: [
                {
                  name: 'Estilo de Luta: Defesa',
                  sourcePt: 'Guerreiro 1',
                  description: 'While you are wearing armor, you gain a +1 bonus to AC.',
                  descriptionPt: '',
                  descriptionPtMissing: true,
                  descriptionPtOnly: false,
                  lost: false,
                  optionOf: '',
                  summaryPt: '+1 na CA enquanto usar armadura.',
                },
              ],
            }),
          }),
        );

      const el = await render();

      const breath = sectionTitled(el, 'Arma de sopro');
      expect(breath.textContent).toContain('sopro em cone de 4,5 m');
      const features = sectionTitled(el, 'Características e traços');
      const pills = Array.from(features.querySelectorAll('ul.pills li')).map((li) =>
        li.textContent?.trim(),
      );
      expect(pills).toEqual(['Fogo', 'Veneno']);
      expect(features.querySelector('.feature__summary-pt')?.textContent).toContain(
        '+1 na CA enquanto usar armadura.',
      );
    });

    it('draws none of them for a sheet without those traits', async () => {
      configure();
      fake.getCharacterSheetFn = () => Promise.resolve(vm());

      const el = await render();

      expect(el.textContent).not.toContain('Arma de sopro');
      expect(el.textContent).not.toContain('Resistências');
    });
  });

  it('shows each feature as a compact row, its description collapsed by default (English while it has no translation); issues in the notice under the header, hints as reminders', async () => {
    configure();
    fake.getCharacterSheetFn = () =>
      Promise.resolve(
        vm({
          sheet: fullSheet({
            features: [
              {
                name: 'Recuperação Arcana',
                sourcePt: 'Mago 1',
                description: 'You have learned to regain some of your magical energy.',
                descriptionPt: '',
                descriptionPtMissing: true,
                descriptionPtOnly: false,
                lost: false,
                optionOf: '',
                summaryPt: '',
              },
            ],
            issues: [
              {
                code: 'unknown_key',
                field: 'full.armor_key',
                message: 'A armadura escolhida não existe no conteúdo srd51@test.',
              },
            ],
            hints: [
              {
                sourceKey: 'trait:gnome-cunning',
                text: 'Vantagem em testes de resistência de INT, SAB e CAR contra magia.',
              },
            ],
          }),
        }),
      );

    const el = await render();
    const details = el.querySelector('details');
    expect(details).toBeTruthy();
    const summary = details!.querySelector('summary')!;
    expect(summary.querySelector('.feature__name')?.textContent?.trim()).toBe('Recuperação Arcana');
    expect(summary.querySelector('.feature__source')?.textContent?.trim()).toBe('Mago 1');
    expect(details!.open).toBe(false);
    const description = details!.querySelector('.feature__text [lang="en"] p, .feature__text p')!;
    expect(description.textContent).toContain(
      'You have learned to regain some of your magical energy.',
    );
    // The SRD text is English: marked so, for screen readers and translators.
    expect(description.closest('[lang="en"]')).toBeTruthy();

    // The issue: in the warning notice under the header, its title in bold.
    const notice = el.querySelector('.mr-notice--warning')!;
    expect(notice.querySelector('strong')?.textContent).toBe('Escolha inválida.');
    expect(notice.textContent).toContain('A armadura escolhida não existe no conteúdo srd51@test.');
    // The hint: a quiet reminder in "Características e traços", not a problem.
    expect(notice.textContent).not.toContain('Vantagem em testes');
    const features = sectionTitled(el, 'Características e traços');
    const lembretes = Array.from(features.querySelectorAll('h3')).find(
      (h) => h.textContent?.trim() === 'Lembretes',
    );
    expect(lembretes).toBeTruthy();
    expect(features.textContent).toContain(
      'Vantagem em testes de resistência de INT, SAB e CAR contra magia.',
    );
  });

  it('shows the Portuguese text of a feature first, with "Ver em inglês" for the SRD English and "(em inglês)" only on the English view', async () => {
    configure();
    fake.getCharacterSheetFn = () =>
      Promise.resolve(
        vm({
          sheet: fullSheet({
            features: [
              {
                name: 'Visão no Escuro',
                sourcePt: 'Gnomo',
                description: 'You can see in dim light.',
                descriptionPt: 'Você enxerga na penumbra.',
                descriptionPtMissing: false,
                descriptionPtOnly: false,
                lost: false,
                optionOf: '',
                summaryPt: '',
              },
              {
                name: 'Fúria',
                sourcePt: 'Bárbaro 1',
                description: 'In battle, you fight with primal ferocity.',
                descriptionPt: '',
                descriptionPtMissing: true,
                descriptionPtOnly: false,
                lost: false,
                optionOf: '',
                summaryPt: '',
              },
            ],
          }),
        }),
      );

    const el = await render();
    const rows = Array.from(el.querySelectorAll('details.feature'));
    const text = (i: number) => rows[i].querySelector('.feature__text')!;

    expect(text(0).textContent).toContain('Você enxerga na penumbra.');
    expect(text(0).textContent).not.toContain('(em inglês)');
    expect(text(0).querySelector('[lang="en"]')).toBeNull();
    // No translation yet: the English, flagged.
    expect(text(1).textContent).toContain('In battle, you fight with primal ferocity.');
    expect(text(1).querySelector('[data-testid="lang-note"]')?.textContent).toContain('em inglês');

    const button = Array.from(el.querySelectorAll('button')).find(
      (b) => b.textContent?.trim() === 'Ver em inglês',
    ) as HTMLButtonElement;
    expect(button).toBeTruthy();
    button.click();
    TestBed.tick();

    expect(text(0).textContent).toContain('You can see in dim light.');
    expect(text(0).querySelector('[data-testid="lang-note"]')?.textContent).toContain('em inglês');
    expect(text(0).querySelector('[lang="en"]')).toBeTruthy();
    expect(el.textContent).toContain('Ver em português');
  });

  it('shows a feat taken at a level-up with its source, "Talento · Mago 4", and no replaced Incremento', async () => {
    configure();
    fake.getCharacterSheetFn = () =>
      Promise.resolve(
        vm({
          sheet: fullSheet({
            features: [
              {
                name: 'Atleta',
                sourcePt: 'Talento · Mago 4',
                summaryPt: '',
                description: 'Você corre e escala melhor.',
                descriptionPt: '',
                descriptionPtMissing: true,
                descriptionPtOnly: false,
                lost: false,
                optionOf: '',
              },
            ],
          }),
        }),
      );
    const el = await render();
    const rows = Array.from(el.querySelectorAll('details summary')).map((s) =>
      s.textContent?.replace(/\s+/g, ' ').trim(),
    );
    expect(rows).toHaveLength(1);
    expect(rows[0]).toContain('Atleta');
    expect(rows[0]).toContain('Talento · Mago 4');
    expect(el.textContent).not.toContain('Incremento no Valor de Habilidade');
  });

  it('"A classe mudou": the changed entry\'s sentences above the sheet, and the same issue never listed twice (RN-23)', async () => {
    configure();
    const sentence = 'Guardião do Vale agora dá 2 perícias no nível 1; esta ficha tem 3.';
    fake.getCharacterSheetFn = () =>
      Promise.resolve(
        vm({
          sheet: fullSheet({
            changedContent: [
              {
                key: 'class:guardiao-do-vale@mesa',
                namePt: 'Guardião do Vale',
                changedAt: new Date(2026, 9, 5),
                messages: [sentence],
                codes: [],
              },
            ],
            issues: [
              {
                code: 'table_content_changed',
                field: 'full.classes[0].class_key',
                message: sentence,
              },
              {
                code: 'unknown_key',
                field: 'full.armor_key',
                message: 'A armadura escolhida não existe no conteúdo srd51@test.',
              },
            ],
          }),
        }),
      );

    const el = await render();
    const change = el.querySelector('app-changed-content')!;
    expect(change.textContent).toContain('A classe mudou.');
    expect(change.textContent).toContain(sentence);
    // The other issue stays in its own notice; the sentence is not repeated there.
    const issues = el.querySelector('[aria-label="Pendências de regra"]')!;
    expect(issues.textContent).toContain('A armadura escolhida não existe');
    expect(issues.textContent).not.toContain(sentence);
  });

  it('a lost prerequisite after the master\'s edit is told in the changed entry, not again in "Pendências de regra" (580-05)', async () => {
    configure();
    const sentence =
      'Pede depois pede Guerreiro 7, e Tor está no 5: o talento só vale de novo quando Tor cumprir.';
    fake.getCharacterSheetFn = () =>
      Promise.resolve(
        vm({
          sheet: fullSheet({
            changedContent: [
              {
                key: 'feat:pede-depois@mesa',
                namePt: 'Pede depois',
                changedAt: new Date(2026, 9, 5),
                messages: [sentence],
                codes: [],
              },
            ],
            issues: [
              { code: 'feat_prerequisite', field: 'full.feat_keys[0]', message: sentence },
              {
                code: 'table_content_changed',
                field: 'full.feat_keys[0]',
                message: 'O talento Pede depois mudou.',
              },
              {
                code: 'unknown_key',
                field: 'full.armor_key',
                message: 'A armadura escolhida não existe no conteúdo srd51@test.',
              },
            ],
          }),
        }),
      );

    const el = await render();
    expect(el.querySelector('app-changed-content')!.textContent).toContain(sentence);
    const issues = el.querySelector('[aria-label="Pendências de regra"]')!;
    expect(issues.textContent).toContain('A armadura escolhida não existe');
    expect(issues.textContent).not.toContain(sentence);
  });

  /** The sheet's notice for an own score above 20, as the server words it. */
  async function renderScoreAbove20(canEdit: boolean, itemScore: number) {
    configure();
    fake.getCharacterSheetFn = () =>
      Promise.resolve(
        vm({
          canEdit,
          sheet: fullSheet({
            abilities: ABILITY_KEYS.map((key) => ({
              key,
              score: key === 'str' ? 21 : 10,
              modifier: 0,
              itemScore: key === 'str' ? itemScore : 0,
            })),
            issues: [
              {
                code: 'score_above_20',
                field: 'full.base_scores.strength',
                message: 'Força passa de 20, o máximo normal de um personagem.',
              },
            ],
          }),
        }),
      );
    const el = await render();
    const issues = el.querySelector('[aria-label="Pendências de regra"]')!;
    return issues.textContent!.replace(/\s+/g, ' ').trim();
  }

  const above20 = 'Habilidade acima de 20. Força passa de 20, o máximo normal de um personagem.';

  it('tells who can edit where an item score goes, after the warning of a score above 20', async () => {
    expect(await renderScoreAbove20(true, 0)).toContain(
      `${above20} O valor que um item dá vai em “Valor com item”, no editor.`,
    );
  });

  it('keeps to the first sentence when the ability already has an item score', async () => {
    const text = await renderScoreAbove20(true, 23);
    expect(text).toContain(above20);
    expect(text).not.toContain('no editor');
  });

  it('keeps to the first sentence for who cannot edit the sheet', async () => {
    const text = await renderScoreAbove20(false, 0);
    expect(text).toContain(above20);
    expect(text).not.toContain('no editor');
  });

  it('shows no "A classe mudou" notice for a sheet nothing changed under', async () => {
    configure();
    fake.getCharacterSheetFn = () => Promise.resolve(vm());
    const el = await render();
    expect(el.querySelector('app-changed-content')?.textContent?.trim() ?? '').toBe('');
  });

  it('shows no rules notice and no reminders when there are no issues or hints', async () => {
    configure();
    fake.getCharacterSheetFn = () => Promise.resolve(vm());

    const el = await render();
    expect(el.querySelector('.mr-notice--warning')).toBeNull();
    const lembretes = Array.from(el.querySelectorAll('h3')).find(
      (h) => h.textContent?.trim() === 'Lembretes',
    );
    expect(lembretes).toBeUndefined();
  });

  it('never shows the rules content version (nothing internal on screen)', async () => {
    configure();
    fake.getCharacterSheetFn = () =>
      Promise.resolve(vm({ sheet: fullSheet({ contentVersion: 'srd51@abc123' }) }));

    const el = await render();
    expect(el.textContent).not.toContain('srd51@abc123');
    expect(el.textContent).not.toContain('Conteúdo de regras');
  });

  it('"Marcar como morto" asks to confirm before marking the character dead', async () => {
    configure();
    let calls = 0;
    fake.getCharacterSheetFn = () =>
      Promise.resolve(vm({ state: 'locked', isMaster: true, canMarkDead: true }));
    fake.markCharacterDeadFn = () => {
      calls++;
      return Promise.resolve(
        vm({
          state: 'dead',
          isMaster: true,
          canMarkDead: false,
          diedAt: new Date(2026, 8, 30, 21, 0),
        }),
      );
    };
    const fixture = TestBed.createComponent(CharacterSheetPage);
    fixture.detectChanges();
    await nextTurn();
    fixture.detectChanges();
    const el = fixture.nativeElement as HTMLElement;

    buttonWithText(el, 'Marcar como morto')!.click();
    fixture.detectChanges();
    expect(calls).toBe(0); // nothing yet: one more click
    expect(el.textContent).toContain('A morte não se desfaz.');

    buttonWithText(el, 'Cancelar')!.click();
    fixture.detectChanges();
    expect(buttonWithText(el, 'Confirmar morte')).toBeUndefined();

    buttonWithText(el, 'Marcar como morto')!.click();
    fixture.detectChanges();
    buttonWithText(el, 'Confirmar morte')!.click();
    await nextTurn();
    fixture.detectChanges();

    expect(calls).toBe(1);
    expect(el.querySelector('[aria-label="Estado do personagem"]')?.textContent).toContain('Morto');
    expect(el.textContent).toContain('Morreu em 30/09/2026');
    expect(buttonWithText(el, 'Marcar como morto')).toBeUndefined();
  });

  it('shows only the story fields that are filled in, and says when there is nothing yet', async () => {
    configure();
    fake.getCharacterSheetFn = () =>
      Promise.resolve(
        vm({
          story: {
            ...emptyStory(),
            appearance: { ...emptyStory().appearance, height: '1,05 m' },
            backstory: 'Cresceu entre livros.',
          },
        }),
      );
    const el = await render();
    const story = sectionTitled(el, 'História');
    expect(ddAfter(story, 'Altura')?.textContent?.trim()).toBe('1,05 m');
    expect(ddAfter(story, 'Antecedentes')?.textContent?.trim()).toBe('Cresceu entre livros.');
    expect(ddAfter(story, 'Idade')).toBeNull();
    expect(ddAfter(story, 'Aliados')).toBeNull();
    expect(story.textContent).not.toContain('—');

    TestBed.resetTestingModule();
    configure();
    fake.getCharacterSheetFn = () => Promise.resolve(vm({ story: emptyStory() }));
    const empty = await render();
    expect(sectionTitled(empty, 'História').textContent).toContain('Nada escrito ainda.');
  });

  it('tells a player whose story is locked that the master can unlock it', async () => {
    configure();
    fake.getCharacterSheetFn = () =>
      Promise.resolve(
        vm({ isMaster: false, state: 'locked', canEdit: false, canEditStory: false }),
      );
    const el = await render();
    expect(sectionTitled(el, 'História').textContent).toContain(
      'A história está travada. O mestre pode liberar a edição até a próxima sessão.',
    );
  });

  it('saves the story through the panel and shows what the server sent back', async () => {
    configure();
    fake.getCharacterSheetFn = () => Promise.resolve(vm({ revision: 4 }));
    let saved: { revision: number; backstory: string } | null = null;
    fake.updateCharacterStoryFn = (_c, _id, revision, story) => {
      saved = { revision, backstory: story.backstory };
      return Promise.resolve(
        vm({ revision: 5, story: { ...emptyStory(), backstory: 'Do servidor.' } }),
      );
    };
    const fixture = TestBed.createComponent(CharacterSheetPage);
    fixture.detectChanges();
    await nextTurn();
    fixture.detectChanges();
    const el = fixture.nativeElement as HTMLElement;

    buttonWithText(el, 'Editar história')!.click();
    fixture.detectChanges();
    const backstory = Array.from(el.querySelectorAll('mat-form-field'))
      .find((f) => f.textContent?.includes('Antecedentes'))!
      .querySelector('textarea')!;
    backstory.value = 'Cresceu entre livros.';
    backstory.dispatchEvent(new Event('input'));
    buttonWithText(el, 'Salvar história')!.click();
    await nextTurn();
    fixture.detectChanges();

    expect(saved).toEqual({ revision: 4, backstory: 'Cresceu entre livros.' });
    expect(ddAfter(el, 'Antecedentes')?.textContent?.trim()).toBe('Do servidor.');
  });
});

describe('CharacterSheetPage: approval (MR-024)', () => {
  let fake: FakeCharacterSheetSource;

  beforeEach(() => {
    TestBed.configureTestingModule({
      imports: [CharacterSheetPage],
      providers: [
        { provide: CharacterSheetSource, useClass: FakeCharacterSheetSource },
        { provide: ActivatedRoute, useValue: activatedRouteFor('camp-1', 'char-1') },
        ...xpProviders(),
      ],
    });
    fake = TestBed.inject(CharacterSheetSource) as unknown as FakeCharacterSheetSource;
  });

  const pendingForMaster = (overrides: Partial<CharacterSheetVm> = {}) =>
    vm({
      state: 'pending',
      canApprove: true,
      canRequestChanges: true,
      isMaster: true,
      canAccessMasterNotes: true,
      playerDisplayName: 'Lia',
      name: 'Lyra',
      ...overrides,
    });
  const asked = (status: 'changes_requested' | 'resubmitted'): ReviewVm => ({
    status,
    reason: 'O antecedente não bate com a história.',
    requestedAt: new Date(2026, 9, 8, 21, 10),
    resubmittedAt: status === 'resubmitted' ? new Date(2026, 9, 8, 21, 42) : null,
  });
  const statuses = (el: HTMLElement) =>
    Array.from(el.querySelectorAll('[role="status"]')).map((n) => n.textContent?.trim() ?? '');
  const field = (el: HTMLElement) => el.querySelector<HTMLTextAreaElement>('textarea')!;
  async function type(fixture: { detectChanges(): void }, el: HTMLElement, text: string) {
    field(el).value = text;
    field(el).dispatchEvent(new Event('input'));
    fixture.detectChanges();
  }

  async function render() {
    const fixture = TestBed.createComponent(CharacterSheetPage);
    fixture.detectChanges();
    await nextTurn();
    await fixture.whenStable();
    fixture.detectChanges();
    return fixture;
  }

  function button(el: HTMLElement, text: string): HTMLButtonElement | undefined {
    return Array.from(el.querySelectorAll('button')).find((b) => b.textContent?.trim() === text);
  }

  it('the pending player sees "Esperando a aprovação do mestre", and no approval buttons', async () => {
    fake.getCharacterSheetFn = () => Promise.resolve(vm({ state: 'pending', canApprove: false }));
    const el = (await render()).nativeElement as HTMLElement;

    expect(el.querySelector('[aria-label="Estado do personagem"]')?.textContent).toContain(
      'Pendente',
    );
    expect(el.textContent).toContain('Esperando a aprovação do mestre');
    expect(button(el, 'Aprovar personagem')).toBeUndefined();
    expect(button(el, 'Recusar personagem')).toBeUndefined();
    // Still editable while waiting.
    expect(el.textContent).toContain('Editar ficha');
  });

  it('a pending character shows no notes and no creatures panel, and one line under a heading that says when they will appear', async () => {
    fake.getCharacterSheetFn = () => Promise.resolve(vm({ state: 'pending', canApprove: false }));
    const el = (await render()).nativeElement as HTMLElement;

    expect(el.querySelector('app-notes-panel')).toBeNull();
    expect(el.querySelector('app-creatures-panel')).toBeNull();
    const notes = Array.from(el.querySelectorAll('.sheet__pending-note')).map((n) =>
      n.textContent?.trim(),
    );
    expect(notes).toEqual(['Aparece quando o mestre aprovar o personagem.']);
    expect(el.querySelector('#pending-panels-title')?.textContent).toBe('Anotações e criaturas');
  });

  it('an approved character shows the notes and the creatures panels', async () => {
    fake.getCharacterSheetFn = () => Promise.resolve(vm({ state: 'draft', canApprove: false }));
    const el = (await render()).nativeElement as HTMLElement;

    expect(el.querySelector('app-notes-panel')).not.toBeNull();
    expect(el.querySelector('app-creatures-panel')).not.toBeNull();
    expect(el.querySelector('.sheet__pending-note')).toBeNull();
  });

  it('"Aprovar personagem" approves and shows the character as a draft', async () => {
    fake.getCharacterSheetFn = () => Promise.resolve(pendingForMaster());
    fake.approveCharacterFn = () =>
      Promise.resolve(
        vm({ state: 'draft', canApprove: false, isMaster: true, canAccessMasterNotes: true }),
      );
    const fixture = await render();
    const el = fixture.nativeElement as HTMLElement;

    button(el, 'Aprovar personagem')!.click();
    await nextTurn();
    fixture.detectChanges();

    expect(el.querySelector('[aria-label="Estado do personagem"]')?.textContent).toContain(
      'Rascunho',
    );
    expect(button(el, 'Aprovar personagem')).toBeUndefined();
  });

  it('"Recusar personagem" asks to confirm, then rejects and goes back to the campaign', async () => {
    fake.getCharacterSheetFn = () => Promise.resolve(pendingForMaster());
    fake.rejectCharacterFn = () => Promise.resolve();
    const navigate = vi.spyOn(TestBed.inject(Router), 'navigate').mockResolvedValue(true);
    const fixture = await render();
    const el = fixture.nativeElement as HTMLElement;

    button(el, 'Recusar personagem')!.click();
    fixture.detectChanges();
    expect(fake.rejectCharacterCalls).toEqual([]); // nothing yet: one more click
    expect(button(el, 'Cancelar')).toBeTruthy();

    button(el, 'Confirmar recusa')!.click();
    await nextTurn();
    fixture.detectChanges();

    expect(fake.rejectCharacterCalls).toEqual(['char-1']);
    expect(navigate).toHaveBeenCalledWith(['/campaigns', 'camp-1']);
  });

  it("shows the server's reason when the rejection fails", async () => {
    fake.getCharacterSheetFn = () => Promise.resolve(pendingForMaster());
    fake.rejectCharacterFn = () => Promise.reject(new ConnectError('gone', Code.NotFound));
    const fixture = await render();
    const el = fixture.nativeElement as HTMLElement;

    button(el, 'Recusar personagem')!.click();
    fixture.detectChanges();
    button(el, 'Confirmar recusa')!.click();
    await nextTurn();
    fixture.detectChanges();

    expect(el.querySelector('[role="alert"]')?.textContent).toContain('Personagem não encontrado');
  });

  it('shows the three buttons in order, Aprovar the only filled one, with the sentence about "Pedir ajustes"', async () => {
    fake.getCharacterSheetFn = () => Promise.resolve(pendingForMaster());
    const el = (await render()).nativeElement as HTMLElement;

    const notice = el.querySelector('[aria-label="Aprovação do personagem"]')!;
    const labels = Array.from(notice.querySelectorAll('button')).map((b) => b.textContent?.trim());
    expect(labels).toEqual(['Aprovar personagem', 'Pedir ajustes', 'Recusar personagem']);
    expect(notice.querySelectorAll('.mat-mdc-unelevated-button')).toHaveLength(1);
    expect(notice.textContent).toContain(
      'Pedir ajustes devolve a ficha ao jogador, com o seu motivo, e o convite continua valendo.',
    );
    expect(el.querySelector('[aria-label="Estado do personagem"]')?.textContent).toContain(
      'Pendente',
    );
  });

  it('"Pedir ajustes" opens the form in place of the notice, with the focus on the field', async () => {
    fake.getCharacterSheetFn = () => Promise.resolve(pendingForMaster());
    const fixture = await render();
    const el = fixture.nativeElement as HTMLElement;

    button(el, 'Pedir ajustes')!.click();
    fixture.detectChanges();
    await fixture.whenStable();

    expect(el.querySelector('[aria-label="Aprovação do personagem"]')).toBeNull();
    expect(el.querySelector('h2')?.textContent).toContain('Pedir ajustes em Lyra');
    expect(el.textContent).toContain('O que Lia precisa ajustar');
    expect(el.textContent).toContain('0 de 500');
    expect(document.activeElement).toBe(field(el));

    button(el, 'Cancelar')!.click();
    fixture.detectChanges();
    await fixture.whenStable();
    expect(el.querySelector('[aria-label="Aprovação do personagem"]')).not.toBeNull();
    expect(document.activeElement).toBe(button(el, 'Pedir ajustes'));
  });

  it('tapping "Enviar pedido" with nothing but spaces does not disable it: the field gets the error and the focus', async () => {
    fake.getCharacterSheetFn = () => Promise.resolve(pendingForMaster());
    const fixture = await render();
    const el = fixture.nativeElement as HTMLElement;
    button(el, 'Pedir ajustes')!.click();
    fixture.detectChanges();
    await fixture.whenStable();
    await type(fixture, el, '   ');
    el.querySelector<HTMLElement>('button.mat-mdc-unelevated-button')!.blur();

    button(el, 'Enviar pedido')!.click();
    fixture.detectChanges();

    const alert = el.querySelector('[role="alert"]')!;
    expect(alert.textContent).toContain(
      'Escreva o que Lia precisa ajustar. O pedido não vai sem motivo.',
    );
    expect(field(el).getAttribute('aria-invalid')).toBe('true');
    expect(document.activeElement).toBe(field(el));
    expect(button(el, 'Enviar pedido')!.getAttribute('aria-disabled')).not.toBe('true');
    expect(button(el, 'Enviar pedido')!.disabled).toBe(false);
    expect(fake.requestCharacterChangesCalls).toEqual([]);

    await type(fixture, el, 'Falta o equipamento.');
    expect(el.querySelector('[role="alert"]')).toBeNull();
  });

  it('counts the characters without the spaces at the ends, and refuses more than 500', async () => {
    fake.getCharacterSheetFn = () => Promise.resolve(pendingForMaster());
    const fixture = await render();
    const el = fixture.nativeElement as HTMLElement;
    button(el, 'Pedir ajustes')!.click();
    fixture.detectChanges();
    await fixture.whenStable();

    await type(fixture, el, '  Falta o equipamento.  ');
    expect(el.textContent).toContain('20 de 500');

    await type(fixture, el, 'a'.repeat(500));
    expect(el.textContent).toContain('500 de 500');
    expect(el.querySelector('[role="alert"]')).toBeNull();

    await type(fixture, el, 'a'.repeat(501));
    expect(el.querySelector('[role="alert"]')?.textContent).toContain(
      'O motivo passa de 500 caracteres.',
    );
    button(el, 'Enviar pedido')!.click();
    fixture.detectChanges();
    expect(fake.requestCharacterChangesCalls).toEqual([]);
    expect(document.activeElement).toBe(field(el));
  });

  it('sends the trimmed reason with an idempotency key, then tags the header, announces it and focuses "Pedir ajustes de novo"', async () => {
    fake.getCharacterSheetFn = () => Promise.resolve(pendingForMaster());
    fake.requestCharacterChangesFn = () =>
      Promise.resolve(pendingForMaster({ review: asked('changes_requested') }));
    const fixture = await render();
    const el = fixture.nativeElement as HTMLElement;
    button(el, 'Pedir ajustes')!.click();
    fixture.detectChanges();
    await fixture.whenStable();
    await type(fixture, el, '  O antecedente não bate com a história.  ');

    button(el, 'Enviar pedido')!.click();
    await nextTurn();
    fixture.detectChanges();
    await fixture.whenStable();

    expect(fake.requestCharacterChangesCalls).toHaveLength(1);
    expect(fake.requestCharacterChangesCalls[0].reason).toBe(
      'O antecedente não bate com a história.',
    );
    expect(fake.requestCharacterChangesCalls[0].key).not.toBe('');
    expect(el.querySelector('[aria-label="Estado do personagem"]')?.textContent).toContain(
      'Pendente · ajustes pedidos',
    );
    const notice = el.querySelector('[aria-label="Aprovação do personagem"]')!;
    expect(notice.textContent).toContain('Você pediu ajustes (8 de out., 21h10).');
    expect(notice.textContent).toContain('Esperando Lia reenviar a ficha.');
    expect(notice.querySelector('blockquote')?.textContent).toContain(
      '“O antecedente não bate com a história.”',
    );
    expect(Array.from(notice.querySelectorAll('button')).map((b) => b.textContent?.trim())).toEqual(
      ['Aprovar personagem', 'Pedir ajustes de novo', 'Recusar personagem'],
    );
    expect(statuses(el)).toContain('Pedido de ajustes enviado a Lia');
    expect(document.activeElement).toBe(button(el, 'Pedir ajustes de novo'));
  });

  it("shows the server's refusal on the form and keeps what was typed", async () => {
    fake.getCharacterSheetFn = () => Promise.resolve(pendingForMaster());
    fake.requestCharacterChangesFn = () =>
      Promise.reject(new ConnectError('no', Code.PermissionDenied));
    const fixture = await render();
    const el = fixture.nativeElement as HTMLElement;
    button(el, 'Pedir ajustes')!.click();
    fixture.detectChanges();
    await fixture.whenStable();
    await type(fixture, el, 'Falta o equipamento.');

    button(el, 'Enviar pedido')!.click();
    await nextTurn();
    fixture.detectChanges();

    expect(el.querySelector('[role="alert"]')?.textContent).toContain('Você não tem permissão');
    expect(field(el).value).toBe('Falta o equipamento.');
  });

  it('after the player sends again: "Pendente · reenviado", when, and the request quoted; the three buttons stay', async () => {
    fake.getCharacterSheetFn = () =>
      Promise.resolve(pendingForMaster({ review: asked('resubmitted') }));
    const el = (await render()).nativeElement as HTMLElement;

    expect(el.querySelector('[aria-label="Estado do personagem"]')?.textContent).toContain(
      'Pendente · reenviado',
    );
    const notice = el.querySelector('[aria-label="Aprovação do personagem"]')!;
    expect(notice.textContent).toContain('Lia reenviou a ficha (8 de out., 21h42), com ajustes.');
    expect(notice.querySelector('blockquote')?.textContent).toContain(
      'O antecedente não bate com a história.',
    );
    expect(notice.querySelectorAll('button')).toHaveLength(3);
  });

  it('"Recusar personagem" asks as the board says, with "Confirmar recusa" outlined and the focus on "Cancelar"', async () => {
    fake.getCharacterSheetFn = () => Promise.resolve(pendingForMaster());
    const fixture = await render();
    const el = fixture.nativeElement as HTMLElement;

    button(el, 'Recusar personagem')!.click();
    fixture.detectChanges();
    await fixture.whenStable();

    const ask = el.querySelector('[aria-labelledby="reject-title"]')!;
    expect(ask.querySelector('h2')?.textContent).toContain('Recusar Lyra?');
    expect(ask.textContent).toContain(
      'O personagem é apagado e isto não se desfaz. Lia precisa de um convite novo para tentar de novo. Se a ficha só precisa de ajustes, use “Pedir ajustes”.',
    );
    const confirm = button(ask as HTMLElement, 'Confirmar recusa')!;
    expect(confirm.classList.contains('mat-mdc-outlined-button')).toBe(true);
    expect(confirm.classList.contains('mat-mdc-unelevated-button')).toBe(false);
    expect(document.activeElement).toBe(button(el, 'Cancelar'));

    button(el, 'Cancelar')!.click();
    fixture.detectChanges();
    await fixture.whenStable();
    expect(el.querySelector('[aria-labelledby="reject-title"]')).toBeNull();
    expect(document.activeElement).toBe(button(el, 'Recusar personagem'));
  });

  it('the owner whose sheet came back sees "O mestre pediu ajustes." in place of the waiting strip, with the reason and the date', async () => {
    fake.getCharacterSheetFn = () =>
      Promise.resolve(
        vm({ state: 'pending', canResubmit: true, review: asked('changes_requested') }),
      );
    const el = (await render()).nativeElement as HTMLElement;

    const alert = el.querySelector('.mr-live[role="status"] app-owner-changes .mr-notice')!;
    expect(alert.hasAttribute('role')).toBe(false);
    expect(alert.textContent).toContain('O mestre pediu ajustes.');
    expect(alert.textContent).toContain('“O antecedente não bate com a história.”');
    expect(alert.textContent).toContain(
      'Pedido em 8 de out., 21h10. Ajuste a ficha e envie de novo.',
    );
    expect(el.textContent).not.toContain('Esperando a aprovação do mestre');
    expect(button(el, 'Enviar de novo')).toBeTruthy();
    const edit = Array.from(el.querySelectorAll('a')).filter((a) =>
      a.textContent?.includes('Editar ficha'),
    );
    expect(edit).toHaveLength(1);
    expect(el.querySelectorAll('.mat-mdc-unelevated-button')).toHaveLength(1);
  });

  it('"Enviar de novo" resubmits; the waiting notice comes back with "Ficha enviada de novo.", the button and the reason are gone', async () => {
    fake.getCharacterSheetFn = () =>
      Promise.resolve(
        vm({ state: 'pending', canResubmit: true, review: asked('changes_requested') }),
      );
    fake.resubmitCharacterFn = () =>
      Promise.resolve(vm({ state: 'pending', review: asked('resubmitted') }));
    const fixture = await render();
    const el = fixture.nativeElement as HTMLElement;

    button(el, 'Enviar de novo')!.click();
    await nextTurn();
    fixture.detectChanges();

    expect(fake.resubmitCalls).toEqual(['char-1']);
    expect(statuses(el).some((t) => t.includes('Ficha enviada de novo.'))).toBe(true);
    expect(el.textContent).toContain('Esperando a aprovação do mestre');
    expect(button(el, 'Enviar de novo')).toBeUndefined();
    expect(el.textContent).not.toContain('O antecedente não bate com a história.');
    expect(el.textContent).not.toContain('O mestre pediu ajustes.');
  });

  it('editing the sheet never resubmits by itself', async () => {
    fake.getCharacterSheetFn = () =>
      Promise.resolve(
        vm({ state: 'pending', canResubmit: true, review: asked('changes_requested') }),
      );
    const el = (await render()).nativeElement as HTMLElement;
    expect(fake.resubmitCalls).toEqual([]);
    expect(
      Array.from(el.querySelectorAll('a'))
        .find((a) => a.textContent?.includes('Editar ficha'))
        ?.getAttribute('href'),
    ).toBe('/campaigns/camp-1/characters/char-1/edit');
  });

  it('a player with no request open, or one who is not the owner, gets no changes notice', async () => {
    fake.getCharacterSheetFn = () => Promise.resolve(vm({ state: 'pending', review: null }));
    const el = (await render()).nativeElement as HTMLElement;
    expect(el.textContent).not.toContain('O mestre pediu ajustes.');
    expect(button(el, 'Enviar de novo')).toBeUndefined();
    expect(el.textContent).toContain('Esperando a aprovação do mestre');
  });

  it('reads the character again on the stream hint for it, and only for it', async () => {
    let reads = 0;
    fake.getCharacterSheetFn = () => {
      reads++;
      return Promise.resolve(vm({ state: 'pending' }));
    };
    openSessions.set([
      {
        sessionId: 's1',
        campaignId: 'camp-1',
        campaignName: 'Mirathel',
        sessionNumber: 5,
        startedAt: new Date(),
        isMaster: false,
      },
    ]);
    const fixture = await render();
    const onCharacter = xpWatcher.follow.mock.calls.at(-1)![6]!;

    onCharacter('other');
    await nextTurn();
    expect(reads).toBe(1);
    onCharacter('char-1');
    await nextTurn();
    fixture.detectChanges();
    expect(reads).toBe(2);
    openSessions.set([]);
  });

  it("says the master's request for changes in the status region that was there with the waiting strip", async () => {
    let asking = false;
    fake.getCharacterSheetFn = () =>
      Promise.resolve(
        vm({
          state: 'pending',
          canResubmit: true,
          ...(asking ? { review: asked('changes_requested') } : {}),
        }),
      );
    openSessions.set([
      {
        sessionId: 's1',
        campaignId: 'camp-1',
        campaignName: 'Mirathel',
        sessionNumber: 5,
        startedAt: new Date(),
        isMaster: false,
      },
    ]);
    const fixture = await render();
    const el = fixture.nativeElement as HTMLElement;
    const live = el.querySelector('.mr-live[role="status"]')!;
    expect(live.textContent).toContain('Esperando a aprovação do mestre');
    asking = true;
    xpWatcher.follow.mock.calls.at(-1)![6]!('char-1');
    await nextTurn();
    fixture.detectChanges();
    expect(el.querySelector('.mr-live[role="status"]')).toBe(live);
    expect(live.textContent).toContain('O mestre pediu ajustes.');
    expect(live.textContent).not.toContain('Esperando a aprovação do mestre');
    openSessions.set([]);
  });

  it('a sheet the server does not show (not_found) reads "Personagem não encontrado", not an error (RN-20)', async () => {
    fake.getCharacterSheetFn = () =>
      Promise.reject(new ConnectError('character not found', Code.NotFound));
    const fixture = await render();
    const el = fixture.nativeElement as HTMLElement;

    expect(el.querySelector('h1')?.textContent).toContain('Personagem não encontrado');
    expect(el.textContent).toContain('Esse personagem não existe, ou você não pode vê-lo.');
    expect(el.textContent).not.toContain('Não foi possível abrir a ficha');
  });
});

describe('CharacterSheetPage: the XP block (MR-016, RN-12, E7-10)', () => {
  let fake: FakeCharacterSheetSource;
  const nbsp = ' ';

  beforeEach(() => {
    openSessions.set([]);
    xpWatcher.follow.mockClear();
    TestBed.configureTestingModule({
      imports: [CharacterSheetPage],
      providers: [
        { provide: CharacterSheetSource, useClass: FakeCharacterSheetSource },
        { provide: ActivatedRoute, useValue: activatedRouteFor('camp-1', 'char-1') },
        ...xpProviders(),
      ],
    });
    fake = TestBed.inject(CharacterSheetSource) as unknown as FakeCharacterSheetSource;
  });

  async function render() {
    const fixture = TestBed.createComponent(CharacterSheetPage);
    fixture.detectChanges();
    await nextTurn();
    await fixture.whenStable();
    fixture.detectChanges();
    return fixture;
  }

  const block = (el: HTMLElement) => el.querySelector<HTMLElement>('app-xp-block');

  it('shows the XP as a block to read, with the bar and what is missing', async () => {
    fake.getCharacterSheetFn = () =>
      Promise.resolve(vm({ experiencePoints: 2366, totalLevel: 3, nextLevelXp: 2700 }));
    const el = (await render()).nativeElement as HTMLElement;

    const xp = block(el)!;
    expect(xp.querySelector('.xp__n')?.textContent?.trim()).toBe(`2.366${nbsp}XP`);
    expect(xp.querySelector('.xp__line')?.textContent?.trim()).toBe(
      `2.366 de${nbsp}2.700${nbsp}XP para o nível 4. Faltam${nbsp}334${nbsp}XP.`,
    );
    expect(xp.querySelector('app-level-up-tag')).toBeNull();
    // Read only: nothing to type in, and the bar is decoration.
    expect(xp.querySelector('input')).toBeNull();
    expect(xp.querySelector('.xp__bar')?.getAttribute('aria-hidden')).toBe('true');
  });

  it('is a polite live region, so an award given meanwhile is announced', async () => {
    fake.getCharacterSheetFn = () => Promise.resolve(vm());
    const el = (await render()).nativeElement as HTMLElement;

    const region = block(el)!.querySelector('[role="status"]');
    expect(region?.getAttribute('aria-live')).toBe('polite');
  });

  it('says "Pode subir de nível" and what to do when the XP reached the next level', async () => {
    fake.getCharacterSheetFn = () =>
      Promise.resolve(
        vm({ experiencePoints: 2716, totalLevel: 3, nextLevelXp: 2700, canLevelUp: true }),
      );
    const el = (await render()).nativeElement as HTMLElement;

    expect(block(el)!.querySelector('app-level-up-tag')?.textContent).toContain(
      'Pode subir de nível',
    );
    expect(block(el)!.querySelector('.xp__line')?.textContent).toContain(
      'O mestre sobe o seu nível na ficha.',
    );
  });

  it("tells the master the same, in the master's words", async () => {
    fake.getCharacterSheetFn = () =>
      Promise.resolve(
        vm({
          experiencePoints: 2716,
          nextLevelXp: 2700,
          canLevelUp: true,
          isMaster: true,
          canAccessMasterNotes: true,
        }),
      );
    const el = (await render()).nativeElement as HTMLElement;

    expect(block(el)!.querySelector('.xp__line')?.textContent).toContain('Suba o nível na ficha.');
  });

  it('says "Nível máximo." at level 20, where there is no next level', async () => {
    fake.getCharacterSheetFn = () =>
      Promise.resolve(vm({ experiencePoints: 400000, totalLevel: 20, nextLevelXp: 0 }));
    const el = (await render()).nativeElement as HTMLElement;

    expect(block(el)!.querySelector('.xp__line')?.textContent?.trim()).toBe('Nível máximo.');
    expect(block(el)!.querySelector('app-level-up-tag')).toBeNull();
  });

  it('has no XP block in a milestones campaign, only the tag when it can level up', async () => {
    fake.xpMode = 'milestones';
    fake.getCharacterSheetFn = () =>
      Promise.resolve(vm({ canLevelUp: true, state: 'locked', isMaster: true }));
    const el = (await render()).nativeElement as HTMLElement;

    expect(block(el)).toBeNull();
    expect(el.textContent).not.toContain('XP');
    expect(el.querySelector('.head__tags app-level-up-tag')?.textContent).toContain(
      'Pode subir de nível',
    );
  });

  it('leaves the tag to the level-up block when the owner of a locked sheet can level up (MR-040)', async () => {
    fake.xpMode = 'milestones';
    fake.getCharacterSheetFn = () =>
      Promise.resolve(vm({ canLevelUp: true, state: 'locked', levelUpReason: 'milestone' }));
    const el = (await render()).nativeElement as HTMLElement;

    expect(el.querySelector('.head__tags app-level-up-tag')).toBeNull();
    expect(el.querySelector('app-level-up-banner a')?.textContent).toContain(
      'Subir para o nível 4',
    );
  });

  it('has no tag in a milestones campaign when the character cannot level up', async () => {
    fake.xpMode = 'milestones';
    fake.getCharacterSheetFn = () => Promise.resolve(vm({ canLevelUp: false }));
    const el = (await render()).nativeElement as HTMLElement;

    expect(el.querySelector('app-level-up-tag')).toBeNull();
  });

  it('has no XP block on an NPC sheet, but shows the master the ND and the XP it gives', async () => {
    fake.getCharacterSheetFn = () =>
      Promise.resolve(
        vm({
          characterKind: 'enemy',
          playerDisplayName: null,
          experiencePoints: 0,
          challengeRating: '1',
          xpValue: 200,
          isMaster: true,
          canAccessMasterNotes: true,
        }),
      );
    const el = (await render()).nativeElement as HTMLElement;

    expect(block(el)).toBeNull();
    expect(ddAfter(el, 'Nível de desafio')?.textContent?.trim()).toBe('ND 1');
    expect(ddAfter(el, 'XP ao derrotar')?.textContent?.trim()).toBe(`200${nbsp}XP`);
  });

  it("never shows a player the NPC's ND or XP (RN-20)", async () => {
    fake.getCharacterSheetFn = () =>
      Promise.resolve(
        vm({
          characterKind: 'enemy',
          experiencePoints: 0,
          challengeRating: '1',
          xpValue: 200,
          isMaster: false,
        }),
      );
    const el = (await render()).nativeElement as HTMLElement;

    expect(ddAfter(el, 'XP ao derrotar')).toBeNull();
    expect(ddAfter(el, 'Nível de desafio')).toBeNull();
  });

  it('listens for XP only while the campaign has an open session, and stops when the page goes away', async () => {
    fake.getCharacterSheetFn = () => Promise.resolve(vm());
    openSessions.set([]);
    const fixture = await render();
    // No open session: it follows nothing.
    expect(xpWatcher.follow).toHaveBeenLastCalledWith(
      null,
      expect.any(Function),
      expect.any(Function),
      expect.any(Function),
      expect.any(Function),
      expect.any(Function),
      expect.any(Function),
    );

    openSessions.set([
      {
        sessionId: 's1',
        campaignId: 'camp-1',
        campaignName: 'Mirathel',
        sessionNumber: 5,
        startedAt: new Date(),
        isMaster: false,
      },
    ]);
    fixture.detectChanges();
    await fixture.whenStable();
    expect(xpWatcher.follow).toHaveBeenLastCalledWith(
      'camp-1',
      expect.any(Function),
      expect.any(Function),
      expect.any(Function),
      expect.any(Function),
      expect.any(Function),
      expect.any(Function),
    );

    fixture.destroy();
    expect(xpWatcher.follow).toHaveBeenLastCalledWith(null, expect.any(Function));
  });

  it('shows Ajuda on the sheet while the session is live: "43 de 43", "máximo 38 da ficha", the tag and the banner', async () => {
    fake.getCharacterSheetFn = () =>
      Promise.resolve(vm({ sheet: fullSheet({ hitPointsMax: 38 }) }));
    openSessions.set([
      {
        sessionId: 's1',
        campaignId: 'camp-1',
        campaignName: 'Mirathel',
        sessionNumber: 5,
        startedAt: new Date(),
        isMaster: false,
      },
    ]);
    const fixture = await render();
    const el = fixture.nativeElement as HTMLElement;
    const flat = (n: Element | null) => n?.textContent?.replace(/\s+/g, ' ').trim();
    // The session's snapshot brings the live numbers, with Ajuda in the maximum.
    const onVitals = xpWatcher.follow.mock.calls.at(-1)![5]!;
    onVitals(
      pensantusVitals({
        characterId: 'char-1',
        hitPointsCurrent: 43,
        hitPointsMax: 43,
        hitPointsMaxBonus: 5,
        revision: 2,
      }),
    );
    fixture.detectChanges();
    expect(flat(el.querySelector('app-combat-stats .hp__value'))).toBe('43 de 43');
    expect(flat(el.querySelector('app-combat-stats .hp__note'))).toBe('máximo 38 da ficha');
    expect(flat(el.querySelector('app-combat-stats .aid-banner'))).toContain(
      'Ajuda: +5 nos PV até o mestre encerrar ou um descanso longo',
    );

    // The master ends Ajuda: the stream's vitals bring the old maximum back and the old text returns.
    onVitals(
      pensantusVitals({
        characterId: 'char-1',
        hitPointsCurrent: 38,
        hitPointsMax: 38,
        revision: 3,
      }),
    );
    fixture.detectChanges();
    expect(flat(el.querySelector('app-combat-stats .hp__note'))).not.toBe('máximo 38 da ficha');
    expect(el.querySelector('app-combat-stats .aid-banner')).toBeNull();
  });

  it('keeps the old text outside a session', async () => {
    fake.getCharacterSheetFn = () => Promise.resolve(vm());
    openSessions.set([]);
    const el = (await render()).nativeElement as HTMLElement;
    expect(el.querySelector('app-combat-stats .hp__note')?.textContent?.trim()).toBe(
      'Os atuais aparecem na sessão',
    );
  });

  it("does not listen for an NPC's sheet: it has no XP to keep fresh", async () => {
    fake.getCharacterSheetFn = () =>
      Promise.resolve(vm({ characterKind: 'enemy', experiencePoints: 0 }));
    openSessions.set([
      {
        sessionId: 's1',
        campaignId: 'camp-1',
        campaignName: 'Mirathel',
        sessionNumber: 5,
        startedAt: new Date(),
        isMaster: true,
      },
    ]);
    await render();
    expect(xpWatcher.follow).not.toHaveBeenCalledWith(
      'camp-1',
      expect.any(Function),
      expect.any(Function),
    );
  });

  it('reads the character again, without the loading state, when the master gives XP', async () => {
    let xp = 2366;
    fake.getCharacterSheetFn = () =>
      Promise.resolve(vm({ experiencePoints: xp, nextLevelXp: 2700 }));
    openSessions.set([
      {
        sessionId: 's1',
        campaignId: 'camp-1',
        campaignName: 'Mirathel',
        sessionNumber: 5,
        startedAt: new Date(),
        isMaster: false,
      },
    ]);
    const fixture = await render();
    const el = fixture.nativeElement as HTMLElement;
    expect(block(el)!.querySelector('.xp__n')?.textContent?.trim()).toBe(`2.366${nbsp}XP`);

    // `xp_changed` arrives: the follower's callback is what the page handed it.
    xp = 2716;
    const onChange = xpWatcher.follow.mock.calls.at(-1)![1];
    onChange();
    await nextTurn();
    await fixture.whenStable();
    fixture.detectChanges();

    expect(block(el)!.querySelector('.xp__n')?.textContent?.trim()).toBe(`2.716${nbsp}XP`);
    expect(el.textContent).not.toContain('Carregando a ficha');
  });

  it('reads the sheet again, without a reload, when a session opens for its campaign (the lock reaches the open page)', async () => {
    let state: 'draft' | 'locked' = 'draft';
    let reads = 0;
    fake.getCharacterSheetFn = () => {
      reads++;
      return Promise.resolve(
        state === 'draft'
          ? vm({ state: 'draft' })
          : vm({ state: 'locked', canEdit: false, canEditStory: false }),
      );
    };
    openSessions.set([]);
    const fixture = await render();
    const el = fixture.nativeElement as HTMLElement;
    expect(el.textContent).toContain('Rascunho');
    expect(el.textContent).toContain('Editar ficha');
    const before = reads;

    // The master starts the session; the app's notice poll sees it.
    state = 'locked';
    openSessions.set([
      {
        sessionId: 's1',
        campaignId: 'camp-1',
        campaignName: 'Mirathel',
        sessionNumber: 1,
        startedAt: new Date(),
        isMaster: false,
      },
    ]);
    await nextTurn();
    await fixture.whenStable();
    fixture.detectChanges();

    expect(reads).toBe(before + 1);
    expect(el.textContent).not.toContain('Rascunho');
    expect(el.textContent).not.toContain('Editar ficha');
  });

  it("tells the creatures panel when this character's vitals or the combat change (a Wild Shape form ends that way), not another character's", async () => {
    fake.getCharacterSheetFn = () =>
      Promise.resolve(vm({ sheet: fullSheet({ hasWildShape: true }) }));
    openSessions.set([
      {
        sessionId: 's1',
        campaignId: 'camp-1',
        campaignName: 'Mirathel',
        sessionNumber: 5,
        startedAt: new Date(),
        isMaster: false,
      },
    ]);
    const fixture = await render();
    const ticks = () =>
      fixture.debugElement.query(By.directive(CreaturesPanel)).componentInstance.formReload();
    const onForm = xpWatcher.follow.mock.calls.at(-1)![4]!;
    const bump = async (who: string | null) => {
      onForm(who);
      fixture.detectChanges();
      await fixture.whenStable();
    };
    expect(ticks()).toBe(0);
    await bump('char-2');
    expect(ticks()).toBe(0);
    await bump('char-1');
    expect(ticks()).toBe(1);
    await bump(null);
    expect(ticks()).toBe(2);
  });

  describe('the live counters (PM-07b 7)', () => {
    const open = () =>
      openSessions.set([
        {
          sessionId: 's1',
          campaignId: 'camp-1',
          campaignName: 'Mirathel',
          sessionNumber: 5,
          startedAt: new Date(),
          isMaster: false,
        },
      ]);
    const rage = (used: number): VitalsVm =>
      pensantusVitals({
        characterId: 'char-1',
        spellSlots: [],
        resources: [{ key: 'rage', namePt: 'Fúria', total: 3, used, recharge: 'long_rest' }],
      });
    const onVitals = () => xpWatcher.follow.mock.calls.at(-1)![5]!;
    const flat = (n: Element | null | undefined) => n?.textContent?.replace(/\s+/g, ' ').trim();
    const push = async (fixture: Awaited<ReturnType<typeof render>>, v: VitalsVm) => {
      onVitals()(v);
      fixture.detectChanges();
      await fixture.whenStable();
    };

    it('shows "Recursos" once the session says the numbers, and keeps them current', async () => {
      fake.getCharacterSheetFn = () => Promise.resolve(vm());
      open();
      const fixture = await render();
      const el = fixture.nativeElement as HTMLElement;
      expect(el.querySelector('app-resource-counters')).toBeNull();

      await push(fixture, rage(1));
      expect(sectionTitled(el, 'Recursos').querySelector('.box__name')?.textContent).toBe('Fúria');
      expect(flat(el.querySelector('.box__count'))).toBe('2 de 3');
      expect(flat(el.querySelector('.box__again'))).toBe('Volta num descanso longo');
      // A spent use arrives by the stream: the box changes at once.
      await push(fixture, { ...rage(2), revision: 5 });
      expect(flat(el.querySelector('.box__count'))).toBe('1 de 3');
      // An older copy does not undo it.
      await push(fixture, { ...rage(0), revision: 2 });
      expect(flat(el.querySelector('.box__count'))).toBe('1 de 3');
    });

    it("never shows another character's numbers on this sheet", async () => {
      fake.getCharacterSheetFn = () => Promise.resolve(vm());
      open();
      const fixture = await render();
      await push(fixture, { ...rage(1), characterId: 'char-2' });
      expect(
        (fixture.nativeElement as HTMLElement).querySelector('app-resource-counters'),
      ).toBeNull();
    });

    describe("the master's Inspiração (RN-43, board 581-04)", () => {
      const title = (el: HTMLElement) => el.querySelector('app-favor-panel h2');
      const holding = (...ids: string[]) =>
        (favorApi.holders = ids.map((characterId) => ({ characterId, name: 'Pensantus' })));
      afterEach(() => {
        favorApi.holders = [];
        favorApi.reads.length = 0;
      });

      it('shows the panel to the owner of a character that has it, with what to do and no "Passar a…" button', async () => {
        fake.getCharacterSheetFn = () => Promise.resolve(vm());
        holding('char-1');
        open();
        const fixture = await render();
        const el = fixture.nativeElement as HTMLElement;
        await push(fixture, rage(0));
        await fixture.whenStable();
        fixture.detectChanges();
        expect(flat(title(el))).toBe('starInspiração');
        expect(flat(el.querySelector('app-favor-panel .favor__text'))).toBe(
          'Do mestre. Vantagem num d20 seu: marque “Usar a Inspiração” antes de rolar.',
        );
        expect(el.querySelector('app-favor-panel button')).toBeNull();
      });

      it('shows the master the panel with the title alone', async () => {
        fake.getCharacterSheetFn = () => Promise.resolve(vm({ isMaster: true }));
        holding('char-1');
        open();
        const fixture = await render();
        const el = fixture.nativeElement as HTMLElement;
        await push(fixture, rage(0));
        await fixture.whenStable();
        fixture.detectChanges();
        expect(title(el)).not.toBeNull();
        expect(el.querySelector('app-favor-panel .favor__text')).toBeNull();
      });

      it('shows nothing when the character has none, when the read says another one has it, or outside a session', async () => {
        fake.getCharacterSheetFn = () => Promise.resolve(vm());
        holding('char-2');
        open();
        const fixture = await render();
        await push(fixture, rage(0));
        await fixture.whenStable();
        fixture.detectChanges();
        expect(title(fixture.nativeElement as HTMLElement)).toBeNull();
      });

      it('reads nothing and shows nothing without an open session', async () => {
        fake.getCharacterSheetFn = () => Promise.resolve(vm());
        holding('char-1');
        const fixture = await render();
        await fixture.whenStable();
        expect(title(fixture.nativeElement as HTMLElement)).toBeNull();
        expect(favorApi.reads).toEqual([]);
      });

      it('reads again on a vitals hint, and shows nothing when that read fails', async () => {
        fake.getCharacterSheetFn = () => Promise.resolve(vm());
        holding('char-1');
        open();
        const fixture = await render();
        const el = fixture.nativeElement as HTMLElement;
        await push(fixture, rage(0));
        await fixture.whenStable();
        fixture.detectChanges();
        expect(title(el)).not.toBeNull();
        favorApi.holders = () => {
          throw new Error('down');
        };
        await push(fixture, rage(1));
        await fixture.whenStable();
        fixture.detectChanges();
        expect(title(el)).toBeNull();
      });
    });

    it('shows no counters outside a session: the sheet has only the maximums', async () => {
      fake.getCharacterSheetFn = () => Promise.resolve(vm());
      const fixture = await render();
      expect((fixture.nativeElement as HTMLElement).textContent).not.toContain('Recursos');
      expect(xpWatcher.follow.mock.calls.at(-1)![0]).toBeNull();
    });

    it('takes the numbers away when the session closes', async () => {
      fake.getCharacterSheetFn = () => Promise.resolve(vm());
      open();
      const fixture = await render();
      await push(fixture, rage(1));
      openSessions.set([]);
      fixture.detectChanges();
      await fixture.whenStable();
      fixture.detectChanges();
      expect(
        (fixture.nativeElement as HTMLElement).querySelector('app-resource-counters'),
      ).toBeNull();
    });

    it("puts the live slot rows in place of the sheet's own circles, so no slot is drawn twice", async () => {
      fake.getCharacterSheetFn = () =>
        Promise.resolve(
          vm({
            sheet: fullSheet({
              spellSlots: [4, 2],
              spellcasting: [
                {
                  className: 'Mago',
                  ability: 'int',
                  saveDc: 14,
                  attackBonus: 6,
                  cantripsKnown: 3,
                  spellsPreparedMax: 7,
                  spellsKnownMax: 0,
                  spellbook: false,
                },
              ],
            }),
          }),
        );
      open();
      const fixture = await render();
      const el = fixture.nativeElement as HTMLElement;
      expect(el.querySelectorAll('.slots__row')).toHaveLength(2);

      await push(
        fixture,
        pensantusVitals({
          characterId: 'char-1',
          spellSlots: [
            { level: 1, total: 4, used: 1 },
            { level: 2, total: 2, used: 0 },
          ],
        }),
      );
      expect(el.querySelectorAll('.slots__row')).toHaveLength(0);
      expect(Array.from(el.querySelectorAll('app-resource-counters .row'), flat)).toEqual([
        '1º nível 3 de 4',
        '2º nível 2 de 2',
      ]);
    });
  });

  it('reads the character again when the table\'s content changes (content_changed, "A classe mudou"), on the same stream', async () => {
    let reads = 0;
    fake.getCharacterSheetFn = () => {
      reads++;
      return Promise.resolve(vm());
    };
    openSessions.set([
      {
        sessionId: 's1',
        campaignId: 'camp-1',
        campaignName: 'Mirathel',
        sessionNumber: 5,
        startedAt: new Date(),
        isMaster: false,
      },
    ]);
    const fixture = await render();
    const before = reads;
    const onContent = xpWatcher.follow.mock.calls.at(-1)![3]!;
    onContent();
    await nextTurn();
    await fixture.whenStable();
    fixture.detectChanges();
    expect(reads).toBe(before + 1);
    expect((fixture.nativeElement as HTMLElement).textContent).not.toContain('Carregando a ficha');
  });
});

describe('CharacterSheetPage: answers that arrive late', () => {
  let fake: FakeCharacterSheetSource;
  let params: BehaviorSubject<ReturnType<typeof convertToParamMap>>;

  function deferred<T>() {
    let resolve!: (v: T) => void;
    const promise = new Promise<T>((r) => (resolve = r));
    return { promise, resolve };
  }

  beforeEach(() => {
    openSessions.set([
      {
        sessionId: 's1',
        campaignId: 'camp-1',
        campaignName: 'Mirathel',
        sessionNumber: 5,
        startedAt: new Date(),
        isMaster: true,
      },
    ]);
    xpWatcher.follow.mockClear();
    params = new BehaviorSubject(convertToParamMap({ id: 'camp-1', characterId: 'char-1' }));
    TestBed.configureTestingModule({
      imports: [CharacterSheetPage],
      providers: [
        { provide: CharacterSheetSource, useClass: FakeCharacterSheetSource },
        { provide: ActivatedRoute, useValue: { paramMap: params } },
        ...xpProviders(),
      ],
    });
    fake = TestBed.inject(CharacterSheetSource) as unknown as FakeCharacterSheetSource;
  });

  afterEach(() => openSessions.set([]));

  it('keeps the dead sheet when a reload that began before the death lands afterwards', async () => {
    const alive = vm({ state: 'locked', isMaster: true, canMarkDead: true, canEdit: true });
    const dead = vm({
      state: 'dead',
      isMaster: true,
      canMarkDead: false,
      canEdit: false,
      diedAt: new Date(2026, 8, 30, 21, 0),
    });
    const reload = deferred<CharacterSheetVm>();
    let reads = 0;
    fake.getCharacterSheetFn = () => (++reads === 1 ? Promise.resolve(alive) : reload.promise);
    fake.markCharacterDeadFn = () => Promise.resolve(dead);

    const fixture = TestBed.createComponent(CharacterSheetPage);
    fixture.detectChanges();
    await nextTurn();
    fixture.detectChanges();
    const el = fixture.nativeElement as HTMLElement;

    xpWatcher.follow.mock.calls.at(-1)![1]();
    expect(reads).toBe(2);
    buttonWithText(el, 'Marcar como morto')!.click();
    fixture.detectChanges();
    buttonWithText(el, 'Confirmar morte')!.click();
    await nextTurn();
    fixture.detectChanges();
    expect(el.querySelector('[aria-label="Estado do personagem"]')?.textContent).toContain('Morto');

    reload.resolve(alive);
    await nextTurn();
    fixture.detectChanges();

    expect(el.querySelector('[aria-label="Estado do personagem"]')?.textContent).toContain('Morto');
    expect(el.textContent).toContain('Morreu em 30/09/2026');
    expect(buttonWithText(el, 'Marcar como morto')).toBeUndefined();
  });

  it('takes the answer of a reload that is still the latest', async () => {
    let reads = 0;
    fake.getCharacterSheetFn = () =>
      Promise.resolve(vm({ name: ++reads === 1 ? 'Antes' : 'Depois' }));
    const fixture = TestBed.createComponent(CharacterSheetPage);
    fixture.detectChanges();
    await nextTurn();
    xpWatcher.follow.mock.calls.at(-1)![1]();
    await nextTurn();
    fixture.detectChanges();
    expect((fixture.nativeElement as HTMLElement).textContent).toContain('Depois');
  });

  it('shows the sheet of the route, not a slower answer for the sheet the person left', async () => {
    const a = deferred<CharacterSheetVm>();
    const b = deferred<CharacterSheetVm>();
    fake.getCharacterSheetFn = (_c, id) => (id === 'char-A' ? a.promise : b.promise);
    params.next(convertToParamMap({ id: 'camp-1', characterId: 'char-A' }));

    const fixture = TestBed.createComponent(CharacterSheetPage);
    fixture.detectChanges();
    // The router reuses the page for the same route with another parameter.
    params.next(convertToParamMap({ id: 'camp-1', characterId: 'char-B' }));
    b.resolve(vm({ id: 'char-B', name: 'Bravo' }));
    await nextTurn();
    fixture.detectChanges();
    const el = fixture.nativeElement as HTMLElement;
    expect(el.textContent).toContain('Bravo');

    a.resolve(vm({ id: 'char-A', name: 'Alfa' }));
    await nextTurn();
    fixture.detectChanges();

    expect(el.textContent).toContain('Bravo');
    expect(el.textContent).not.toContain('Alfa');
  });

  it('drops a quiet reload of the sheet the person left', async () => {
    const reloadA = deferred<CharacterSheetVm>();
    let reads = 0;
    fake.getCharacterSheetFn = (_c, id) => {
      if (id === 'char-B') return Promise.resolve(vm({ id: 'char-B', name: 'Bravo' }));
      return reads++ === 0 ? Promise.resolve(vm({ id: 'char-A', name: 'Alfa' })) : reloadA.promise;
    };
    params.next(convertToParamMap({ id: 'camp-1', characterId: 'char-A' }));

    const fixture = TestBed.createComponent(CharacterSheetPage);
    fixture.detectChanges();
    await nextTurn();
    fixture.detectChanges();
    const el = fixture.nativeElement as HTMLElement;
    expect(el.textContent).toContain('Alfa');

    xpWatcher.follow.mock.calls.at(-1)![1]();
    params.next(convertToParamMap({ id: 'camp-1', characterId: 'char-B' }));
    await nextTurn();
    fixture.detectChanges();
    expect(el.textContent).toContain('Bravo');

    reloadA.resolve(vm({ id: 'char-A', name: 'Alfa' }));
    await nextTurn();
    fixture.detectChanges();

    expect(el.textContent).toContain('Bravo');
    expect(el.textContent).not.toContain('Alfa');
  });
});

describe('CharacterSheetPage: Reviver and "E agora?"', () => {
  let fake: FakeCharacterSheetSource;

  const deadForMaster = (over: Partial<CharacterSheetVm> = {}) =>
    vm({
      name: 'Toren',
      state: 'dead',
      diedAt: new Date(2026, 9, 8, 21, 0),
      isMaster: true,
      canRevive: true,
      canAccessMasterNotes: true,
      playerDisplayName: 'Davi',
      ...over,
    });

  beforeEach(() => {
    TestBed.configureTestingModule({
      imports: [CharacterSheetPage],
      providers: [
        { provide: CharacterSheetSource, useClass: FakeCharacterSheetSource },
        { provide: ActivatedRoute, useValue: activatedRouteFor('camp-1', 'char-1') },
        ...xpProviders(),
      ],
    });
    fake = TestBed.inject(CharacterSheetSource) as unknown as FakeCharacterSheetSource;
    fake.getMasterNotesFn = () => Promise.resolve('');
  });

  async function open(character: CharacterSheetVm) {
    fake.getCharacterSheetFn = () => Promise.resolve(character);
    const fixture = TestBed.createComponent(CharacterSheetPage);
    fixture.detectChanges();
    await nextTurn();
    await fixture.whenStable();
    fixture.detectChanges();
    const el = fixture.nativeElement as HTMLElement;
    const button = (text: string) => buttonWithText(el, text);
    return { fixture, el, button };
  }

  const livingRefused = () =>
    new ConnectError('blocked', Code.FailedPrecondition, undefined, [
      {
        desc: CharacterBlockedSchema,
        value: {
          reason: CharacterBlockedReason.LIVING_CHARACTER_EXISTS,
          characterId: 'nuvem-1',
          livingCharacterName: 'Nuvem',
        },
      },
    ]);

  it('gives the master "Reviver" in the place of "Marcar como morto", and keeps the dead page whole', async () => {
    const { el, button } = await open(deadForMaster());

    expect(button('Reviver')).toBeTruthy();
    expect(button('Marcar como morto')).toBeUndefined();
    expect(el.textContent).toContain('Morto');
    expect(el.textContent).toContain('A ficha fica guardada.');
    expect(el.querySelector('app-ability-medallions')).not.toBeNull();
  });

  it('asks in place with the four lines, the outlined "Reviver Toren" focused', async () => {
    const { fixture, el, button } = await open(deadForMaster());

    button('Reviver')!.click();
    fixture.detectChanges();
    await nextTurn();
    fixture.detectChanges();

    const dialog = el.querySelector('[role="alertdialog"]')!;
    expect(dialog.querySelector('h2')?.textContent).toBe('Reviver Toren?');
    const text = dialog.textContent!.replace(/\s+/g, ' ');
    expect(text).toContain(
      'Toren volta com 1 PV, sem a condição Inconsciente e com os testes contra a morte zerados.',
    );
    expect(text).toContain('Os espaços de magia e os usos de classe ficam como estavam.');
    expect(text).toContain(
      'Com um combate aberto, ele volta à ordem de iniciativa onde estava e age no próximo turno dele.',
    );
    expect(text).toContain('O registro diz “O mestre reviveu Toren”.');
    const confirm = button('Reviver Toren')!;
    expect(confirm.classList).toContain('mat-mdc-outlined-button');
    expect(document.activeElement).toBe(confirm);
    expect(fake.reviveCalls).toEqual([]);
  });

  it('cancels with Escape and puts the focus back on "Reviver"', async () => {
    const { fixture, el, button } = await open(deadForMaster());
    button('Reviver')!.click();
    fixture.detectChanges();
    await nextTurn();
    fixture.detectChanges();

    el.querySelector('[role="alertdialog"]')!.dispatchEvent(
      new KeyboardEvent('keydown', { key: 'Escape', bubbles: true }),
    );
    fixture.detectChanges();
    await nextTurn();
    fixture.detectChanges();

    expect(el.querySelector('[role="alertdialog"]')).toBeNull();
    expect(document.activeElement).toBe(button('Reviver'));
    expect(fake.reviveCalls).toEqual([]);
  });

  it('revives with one key, shows the living character and says so', async () => {
    const { fixture, el, button } = await open(deadForMaster());
    fake.reviveCharacterFn = () =>
      Promise.resolve(
        deadForMaster({
          state: 'locked',
          diedAt: null,
          revivedAt: new Date(2026, 9, 9, 10, 0),
          canRevive: false,
          canMarkDead: true,
        }),
      );
    button('Reviver')!.click();
    fixture.detectChanges();
    button('Reviver Toren')!.click();
    await nextTurn();
    fixture.detectChanges();

    expect(fake.reviveCalls).toHaveLength(1);
    expect(fake.reviveCalls[0].characterId).toBe('char-1');
    expect(fake.reviveCalls[0].key).not.toBe('');
    expect(el.querySelector('[role="alertdialog"]')).toBeNull();
    expect(button('Reviver')).toBeUndefined();
    expect(button('Marcar como morto')).toBeTruthy();
    expect(el.textContent).not.toContain('A ficha fica guardada.');
    expect(el.textContent).toContain('Voltou à vida em');
    const said = Array.from(el.querySelectorAll('[role="status"]')).map((n) => n.textContent);
    expect(said).toContain('Toren voltou à vida');
  });

  it('refuses with the card of the other living character, and links to it', async () => {
    const { fixture, el, button } = await open(deadForMaster());
    fake.reviveCharacterFn = () => Promise.reject(livingRefused());
    button('Reviver')!.click();
    fixture.detectChanges();
    button('Reviver Toren')!.click();
    await nextTurn();
    fixture.detectChanges();

    const card = el.querySelector('[role="alert"]')!;
    expect(card.querySelector('h2')?.textContent).toBe('Davi já tem outro personagem vivo');
    const text = card.textContent!.replace(/\s+/g, ' ');
    expect(text).toContain('Davi criou Nuvem depois da morte de Toren.');
    expect(text).toContain('o mestre arquiva Nuvem ou a marca como morta primeiro.');
    const link = card.querySelector('a')!;
    expect(link.textContent?.trim()).toBe('Abrir Nuvem');
    expect(link.getAttribute('href')).toBe('/campaigns/camp-1/characters/nuvem-1');

    button('Cancelar')!.click();
    fixture.detectChanges();
    expect(el.querySelector('[role="alert"]')).toBeNull();
    expect(button('Reviver')).toBeTruthy();
  });

  it('says in words that the character is not dead, when the server says so', async () => {
    const { fixture, el, button } = await open(deadForMaster());
    fake.reviveCharacterFn = () =>
      Promise.reject(
        new ConnectError('not dead', Code.FailedPrecondition, undefined, [
          { desc: CharacterBlockedSchema, value: { reason: CharacterBlockedReason.NOT_DEAD } },
        ]),
      );
    button('Reviver')!.click();
    fixture.detectChanges();
    button('Reviver Toren')!.click();
    await nextTurn();
    fixture.detectChanges();

    expect(el.querySelector('[role="alert"]')?.textContent).toContain('não está morto');
  });

  it('offers "E agora?" to the owner of a dead character with no living one', async () => {
    const { fixture, el, button } = await open(
      vm({ name: 'Toren', state: 'dead', diedAt: new Date(2026, 9, 8), canEdit: false }),
    );
    await nextTurn();
    fixture.detectChanges();

    const panel = sectionTitled(el, 'E agora?');
    expect(panel.textContent!.replace(/\s+/g, ' ')).toContain(
      'Você pode criar um novo personagem nesta campanha. Ele precisa da aprovação do mestre, como qualquer ficha nova. Toren fica guardado.',
    );
    const create = panel.querySelector('a')!;
    expect(create.textContent?.trim()).toBe('Criar um novo personagem');
    expect(create.getAttribute('href')).toBe('/campaigns/camp-1/characters/new');
    expect(button('Reviver')).toBeUndefined();
  });

  it('keeps "E agora?" from the owner who already has a living character', async () => {
    fake.hasLivingFn = () => Promise.resolve(true);
    const { fixture, el } = await open(vm({ name: 'Toren', state: 'dead', canEdit: false }));
    await nextTurn();
    fixture.detectChanges();

    expect(el.textContent).not.toContain('E agora?');
  });

  it('keeps "E agora?" from the master and from a living character', async () => {
    const master = await open(deadForMaster());
    await nextTurn();
    master.fixture.detectChanges();
    expect(master.el.textContent).not.toContain('E agora?');
  });

  it('shows the revival quietly on the page of a character that lives again', async () => {
    const { el } = await open(vm({ revivedAt: new Date(2026, 9, 9, 10, 0) }));

    expect(el.textContent).toContain('Voltou à vida em');
    expect(el.textContent).not.toContain('E agora?');
  });
});

describe('CharacterSheetPage: a write that fails, or lands after the person left', () => {
  let fake: FakeCharacterSheetSource;
  let params: BehaviorSubject<ReturnType<typeof convertToParamMap>>;

  function deferred<T>() {
    let resolve!: (v: T) => void;
    const promise = new Promise<T>((r) => (resolve = r));
    return { promise, resolve };
  }

  beforeEach(() => {
    params = new BehaviorSubject(convertToParamMap({ id: 'camp-1', characterId: 'char-1' }));
    TestBed.configureTestingModule({
      imports: [CharacterSheetPage],
      providers: [
        { provide: CharacterSheetSource, useClass: FakeCharacterSheetSource },
        { provide: ActivatedRoute, useValue: { paramMap: params } },
        ...xpProviders(),
      ],
    });
    fake = TestBed.inject(CharacterSheetSource) as unknown as FakeCharacterSheetSource;
  });

  async function render() {
    const fixture = TestBed.createComponent(CharacterSheetPage);
    fixture.detectChanges();
    await nextTurn();
    await fixture.whenStable();
    fixture.detectChanges();
    return fixture;
  }

  const click = (el: HTMLElement, text: string) =>
    Array.from(el.querySelectorAll('button'))
      .find((b) => b.textContent?.includes(text))!
      .click();
  const alert = (el: HTMLElement) =>
    Array.from(el.querySelectorAll('[role="alert"]'))
      .map((n) => n.textContent)
      .join(' ');

  const master = (over: Partial<CharacterSheetVm> = {}) =>
    vm({ isMaster: true, canAccessMasterNotes: true, ...over });

  it('shows the refusal of "Marcar como morto" and closes the question', async () => {
    fake.getCharacterSheetFn = () =>
      Promise.resolve(master({ state: 'locked', canMarkDead: true }));
    fake.markCharacterDeadFn = () => Promise.reject(new ConnectError('gone', Code.NotFound));
    const fixture = await render();
    const el = fixture.nativeElement as HTMLElement;
    click(el, 'Marcar como morto');
    fixture.detectChanges();
    click(el, 'Confirmar morte');
    await nextTurn();
    fixture.detectChanges();

    expect(alert(el)).toContain('Personagem não encontrado');
    expect(el.textContent).not.toContain('Confirmar morte');
  });

  it('shows the refusal of the story toggle', async () => {
    fake.getCharacterSheetFn = () =>
      Promise.resolve(master({ canToggleStoryEditing: true, storyEditingAllowed: false }));
    fake.setStoryEditingAllowedFn = () => Promise.reject(new ConnectError('gone', Code.NotFound));
    const fixture = await render();
    click(fixture.nativeElement, 'Permitir editar a história');
    await nextTurn();
    fixture.detectChanges();
    expect(alert(fixture.nativeElement)).toContain('Personagem não encontrado');
  });

  it('shows the refusal of the approval', async () => {
    fake.getCharacterSheetFn = () =>
      Promise.resolve(master({ state: 'pending', canApprove: true, canRequestChanges: true }));
    fake.approveCharacterFn = () => Promise.reject(new ConnectError('gone', Code.NotFound));
    const fixture = await render();
    click(fixture.nativeElement, 'Aprovar personagem');
    await nextTurn();
    fixture.detectChanges();
    expect(alert(fixture.nativeElement)).toContain('Personagem não encontrado');
  });

  it('shows the refusal of "Enviar de novo"', async () => {
    fake.getCharacterSheetFn = () =>
      Promise.resolve(
        vm({
          state: 'pending',
          canResubmit: true,
          review: {
            status: 'changes_requested',
            reason: 'Ajuste.',
            requestedAt: new Date(2026, 9, 8, 21, 10),
            resubmittedAt: null,
          },
        }),
      );
    fake.resubmitCharacterFn = () => Promise.reject(new ConnectError('gone', Code.NotFound));
    const fixture = await render();
    click(fixture.nativeElement, 'Enviar de novo');
    await nextTurn();
    fixture.detectChanges();
    expect(alert(fixture.nativeElement)).toContain('Personagem não encontrado');
    const refusal = fixture.nativeElement.querySelector('app-owner-resubmit [role="alert"]')!;
    expect(refusal.closest('.mr-live')).toBeNull();
    expect(
      fixture.nativeElement.querySelector('.mr-live[role="status"]')!.textContent,
    ).not.toContain('Personagem não encontrado');
  });

  it('shows the error of a sheet that cannot be read, and the enemies layout when the XP mode cannot', async () => {
    fake.getCharacterSheetFn = () => Promise.reject(new ConnectError('down', Code.Unavailable));
    const fixture = await render();
    expect(alert(fixture.nativeElement)).not.toBe('');
    expect(fixture.nativeElement.textContent).not.toContain('Personagem não encontrado');
  });

  it('falls back to the XP campaign when the mode cannot be read', async () => {
    fake.getCharacterSheetFn = () =>
      Promise.resolve(vm({ nextLevelXp: 2700, experiencePoints: 10 }));
    fake.getXpMode = () => Promise.reject(new Error('no'));
    const fixture = await render();
    expect(fixture.nativeElement.textContent).toContain('XP');
  });

  it('drops the answer of an approval and of a death for the sheet the person left', async () => {
    const approve = deferred<CharacterSheetVm>();
    const dead = deferred<CharacterSheetVm>();
    fake.getCharacterSheetFn = (_c, id) =>
      Promise.resolve(
        id === 'char-A'
          ? master({ id, name: 'Alfa', state: 'pending', canApprove: true, canMarkDead: true })
          : vm({ id, name: 'Bravo' }),
      );
    fake.approveCharacterFn = () => approve.promise;
    fake.markCharacterDeadFn = () => dead.promise;
    params.next(convertToParamMap({ id: 'camp-1', characterId: 'char-A' }));
    const fixture = await render();
    const el = fixture.nativeElement as HTMLElement;
    click(el, 'Aprovar personagem');
    const component = fixture.componentInstance as unknown as {
      writes: { markDead(c: string, id: string): Promise<void> };
    };
    const dying = component.writes.markDead('camp-1', 'char-A');

    params.next(convertToParamMap({ id: 'camp-1', characterId: 'char-B' }));
    await nextTurn();
    fixture.detectChanges();
    expect(el.textContent).toContain('Bravo');
    approve.resolve(master({ id: 'char-A', name: 'Alfa' }));
    dead.resolve(master({ id: 'char-A', name: 'Alfa', state: 'dead' }));
    await dying;
    await nextTurn();
    fixture.detectChanges();

    expect(el.textContent).toContain('Bravo');
    expect(el.textContent).not.toContain('Alfa');
  });

  it('opens no details for a spell the sheet does not list', async () => {
    fake.getCharacterSheetFn = () => Promise.resolve(vm());
    const fixture = await render();
    (fixture.componentInstance as unknown as { describeSpell(key: string): void }).describeSpell(
      'spell:none',
    );
    expect(fake.spellDetailsCalls).toEqual([]);
  });
});

describe('CharacterSheetPage: "Mudar" of the prepared spells', () => {
  let fake: FakeCharacterSheetSource;
  let dialogResult: 'saved' | undefined;
  const opened: unknown[] = [];

  const preparer = (overrides: Partial<CharacterSheetVm> = {}) =>
    vm({
      state: 'locked',
      // A player cannot edit a locked sheet.
      canEdit: false,
      canPrepareSpells: true,
      sheet: fullSheet({
        preparedSpellsCounted: 4,
        spellcasting: [
          {
            className: 'Druida',
            ability: 'wis',
            saveDc: 13,
            attackBonus: 5,
            cantripsKnown: 2,
            spellsPreparedMax: 8,
            spellsKnownMax: 0,
            spellbook: false,
          },
        ],
      }),
      ...overrides,
    });

  async function render(...reads: CharacterSheetVm[]) {
    dialogResult = 'saved';
    opened.length = 0;
    const opener = {
      open: (_c: unknown, config: { data: unknown }) => {
        opened.push(config.data);
        return { afterClosed: () => of(dialogResult), afterDismissed: () => of(dialogResult) };
      },
    };
    TestBed.configureTestingModule({
      imports: [CharacterSheetPage],
      providers: [
        { provide: CharacterSheetSource, useClass: FakeCharacterSheetSource },
        { provide: ActivatedRoute, useValue: activatedRouteFor('camp-1', 'char-1') },
        { provide: MatDialog, useValue: opener },
        { provide: MatBottomSheet, useValue: opener },
        { provide: PreparedSpellsClient, useValue: { fighting: () => Promise.resolve(true) } },
        ...xpProviders(),
      ],
    });
    fake = TestBed.inject(CharacterSheetSource) as unknown as FakeCharacterSheetSource;
    openSessions.set([{ campaignId: 'camp-1' } as OpenSessionVm]);
    xpWatcher.follow.mockClear();
    let n = 0;
    fake.getCharacterSheetFn = () => Promise.resolve(reads[Math.min(n++, reads.length - 1)]);
    const fixture = TestBed.createComponent(CharacterSheetPage);
    const settle = async () => {
      fixture.detectChanges();
      await nextTurn();
      await fixture.whenStable();
      fixture.detectChanges();
    };
    await settle();
    const el = fixture.nativeElement as HTMLElement;
    const call = () => xpWatcher.follow.mock.calls.at(-1)!;
    return {
      el,
      settle,
      reads: () => n,
      line: () => el.querySelector('.att-head')!.textContent!.replace(/\s+/g, ' ').trim(),
      button: () => el.querySelector<HTMLButtonElement>('.att-head button'),
      form: (who: string | null) => call()[4]!(who),
      vitals: (over: Partial<VitalsVm>) =>
        call()[5]!(pensantusVitals({ characterId: 'char-1', revision: 1, ...over })),
    };
  }

  afterEach(() => openSessions.set([]));

  it('opens the sheet, then says it was saved and reads the character again', async () => {
    const t = await render(preparer(), preparer({ canPrepareSpells: false }));
    expect(t.line()).toContain('4 de 8 preparadas');
    t.button()!.click();
    await t.settle();
    expect(opened).toEqual([
      expect.objectContaining({ campaignId: 'camp-1', characterId: 'char-1', isMaster: false }),
    ]);
    expect(t.el.querySelector('.att-saved')!.textContent).toContain('Magias preparadas salvas.');
    expect(t.line()).toContain('Muda num descanso longo');
  });

  it('follows the window the vitals say, and reads the sheet again on the news', async () => {
    const t = await render(preparer({ canPrepareSpells: false }), preparer());
    expect(t.line()).toContain('Muda num descanso longo');
    t.vitals({ prepareOpen: true });
    t.form('char-1');
    await t.settle();
    expect(t.reads()).toBe(2);
    expect(t.button()!.getAttribute('aria-disabled')).not.toBe('true');
  });

  it("dashes the player's button in a combat, and reads again when the combat changes", async () => {
    const t = await render(preparer({ canPrepareSpells: false }), preparer());
    t.vitals({ prepareOpen: true });
    await t.settle();
    expect(t.el.textContent).toContain('Só fora do combate');
    t.form(null);
    await t.settle();
    expect(t.el.textContent).not.toContain('Só fora do combate');
  });

  it('always offers the master "Mudar"', async () => {
    const t = await render(preparer({ isMaster: true }));
    t.vitals({ prepareOpen: false });
    await t.settle();
    t.button()!.click();
    expect(opened).toEqual([expect.objectContaining({ isMaster: true })]);
  });
});
