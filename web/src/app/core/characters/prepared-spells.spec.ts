import { create } from '@bufbuild/protobuf';
import { TestBed } from '@angular/core/testing';
import { Code, ConnectError, createRouterTransport } from '@connectrpc/connect';

import {
  CharacterBlockedReason,
  CharacterBlockedSchema,
  CharacterSchema,
  CharacterService,
} from '../../../gen/meurpg/characters/v1/characters_pb';
import { ContentService, type ListSpellsRequest } from '../../../gen/meurpg/rules/v1/rules_pb';
import { CONNECT_TRANSPORT } from '../connect/transport';
import { OutsideCastStatus } from '../../../gen/meurpg/play/v1/casting_pb';
import { CombatService, EncounterStatus } from '../../../gen/meurpg/play/v1/combat_pb';
import { CastingClient } from '../casting/casting-client';
import { PreparedSpellsClient, preparedRefusal } from './prepared-spells';

const spell = (key: string, namePt: string, level: number) => ({
  key,
  namePt,
  level,
  schoolNamePt: 'Evocação',
});

interface Sheet {
  readonly classes?: readonly object[];
  readonly spellcasting?: readonly object[];
  readonly derivedClasses?: readonly object[];
  readonly stored?: readonly string[];
  readonly known?: readonly string[];
  readonly spells?: readonly object[];
  /** `ListSpells`' pages, in order; `asked` records each request. */
  readonly pages?: readonly (readonly object[])[];
  readonly asked?: ListSpellsRequest[];
}

const listed = (key: string, namePt: string, level: number, classKeys: string[], over = {}) => ({
  ...spell(key, namePt, level),
  classKeys,
  ...over,
});

const CATALOG = {
  classes: [
    { key: 'class:druid', spellcasting: { maxSpellLevelByLevel: [1, 1, 2, 2, 3] } },
    { key: 'class:wizard', spellcasting: { maxSpellLevelByLevel: [1, 1] } },
    { key: 'class:sorcerer', spellcasting: { maxSpellLevelByLevel: [1, 1, 2] } },
    { key: 'class:fighter' },
  ],
  subclasses: [
    {
      key: 'subclass:arcano@mesa',
      classKey: 'class:fighter',
      spellcasting: { listClassKey: 'class:wizard', maxSpellLevelByLevel: [0, 0, 1] },
    },
  ],
  spells: [
    listed('spell:cure-wounds', 'Curar Ferimentos', 1, ['class:druid']),
    listed('spell:barkskin', 'Pele de Árvore', 2, ['class:druid']),
    listed('spell:shield', 'Escudo Arcano', 1, ['class:wizard']),
    listed('spell:high', 'Muralha', 4, ['class:druid']),
    listed('spell:old', 'Aposentada', 1, ['class:druid'], { archived: true }),
    listed('spell:sorc', 'Só Feiticeiro', 1, ['class:sorcerer']),
  ],
};

const DRUID_WIZARD: Sheet = {
  classes: [
    { classKey: 'class:druid', level: 5 },
    { classKey: 'class:wizard', level: 2 },
  ],
  derivedClasses: [
    { classKey: 'class:druid', namePt: 'Druida', level: 5 },
    { classKey: 'class:wizard', namePt: 'Mago', level: 2 },
  ],
  spellcasting: [
    { classKey: 'class:druid', preparedMax: 9 },
    { classKey: 'class:wizard', preparedMax: 3, spellbook: true },
  ],
  stored: ['spell:cure-wounds', 'spell:away'],
  spells: [
    {
      spell: spell('spell:barkskin', 'Pele de Árvore', 2),
      alwaysPrepared: true,
      alwaysPreparedSourcePt: 'Círculo da Terra',
    },
    { spell: spell('spell:away', 'Fora da Lista', 1), prepared: true },
  ],
};

function clientWith(sent: unknown[] = [], over: Sheet = {}) {
  const sheet = { ...DRUID_WIZARD, ...over };
  const transport = createRouterTransport(({ service }) => {
    service(CharacterService, {
      getCharacter: () => ({
        character: create(CharacterSchema, {
          name: 'Bruna',
          revision: 7,
          sheet: {
            content: {
              case: 'full',
              value: {
                classes: [...sheet.classes!],
                preparedSpellKeys: [...sheet.stored!],
                knownSpellKeys: [...(sheet.known ?? [])],
              },
            },
          },
          derived: {
            classes: [...sheet.derivedClasses!],
            spellcasting: [...sheet.spellcasting!],
            preparedSpellsCounted: 2,
            spells: [...sheet.spells!],
          },
        }),
      }),
      setPreparedSpells: (req) => {
        sent.push(req);
        return {};
      },
    });
    service(ContentService, {
      listContent: () => ({ content: CATALOG }),
      listSpells: (req) => {
        sheet.asked?.push(req);
        const page = Number(req.pageToken || 0);
        const next = page + 1 < (sheet.pages?.length ?? 0) ? String(page + 1) : '';
        return { spells: [...(sheet.pages?.[page] ?? [])], nextPageToken: next };
      },
    });
  });
  TestBed.configureTestingModule({
    providers: [{ provide: CONNECT_TRANSPORT, useValue: transport }],
  });
  return TestBed.inject(PreparedSpellsClient);
}

const keysOf = async (over: Sheet) =>
  (await clientWith([], over).load('camp', 'c1')).options.map((o) => o.key);

describe('PreparedSpellsClient', () => {
  it('reads the classes, the limit, the options and the always-prepared apart', async () => {
    const vm = await clientWith().load('camp', 'c1');
    expect(vm.characterName).toBe('Bruna');
    expect(vm.classLine).toBe('Druida 5 / Mago 2');
    expect(vm.revision).toBe(7);
    expect(vm.limit).toBe(12);
    expect(vm.counted).toBe(2);
    expect(vm.stored).toEqual(['spell:cure-wounds', 'spell:away']);
    expect(vm.always.map((a) => [a.key, a.sourcePt])).toEqual([
      ['spell:barkskin', 'Círculo da Terra'],
    ]);
    // The wizard offers only the book (empty here); a stored spell off the lists still shows.
    expect(vm.options.map((o) => o.key)).toEqual(['spell:cure-wounds', 'spell:away']);
    expect(vm.book).toBeNull();
  });

  it('offers a third caster that prepares the list its subclass casts from', async () => {
    const keys = await keysOf({
      classes: [
        {
          classKey: 'class:fighter',
          level: 3,
          subclass: { case: 'subclassKey', value: 'subclass:arcano@mesa' },
        },
      ],
      derivedClasses: [{ classKey: 'class:fighter', namePt: 'Guerreiro', level: 3 }],
      spellcasting: [{ classKey: 'class:fighter', preparedMax: 3 }],
      stored: [],
      spells: [],
    });
    expect(keys).toEqual(['spell:shield']);
  });

  it('offers each class its own list up to its own circle, not another class’s', async () => {
    const keys = await keysOf({
      classes: [
        { classKey: 'class:druid', level: 3 },
        { classKey: 'class:sorcerer', level: 1 },
      ],
      spellcasting: [
        { classKey: 'class:druid', preparedMax: 5 },
        { classKey: 'class:sorcerer', preparedMax: 0 },
      ],
      stored: [],
      spells: [],
    });
    expect(keys).toEqual(['spell:cure-wounds', 'spell:barkskin']);
  });

  const tableDruid = (over: Sheet = {}): Sheet => ({
    classes: [
      {
        classKey: 'class:druid',
        level: 3,
        subclass: { case: 'subclassKey', value: 'subclass:brejo@mesa' },
      },
    ],
    spellcasting: [{ classKey: 'class:druid', preparedMax: 5 }],
    stored: [],
    spells: [],
    ...over,
  });

  it('offers a table subclass’s own list, read from ListSpells page by page', async () => {
    const asked: ListSpellsRequest[] = [];
    const keys = await keysOf(
      tableDruid({
        asked,
        pages: [
          [listed('spell:cure-wounds', 'Curar Ferimentos', 1, ['class:druid'])],
          [
            listed('spell:missile', 'Dardo do Brejo', 1, ['class:wizard']),
            listed('spell:gone', 'Retirada do Brejo', 1, ['class:wizard'], { archived: true }),
          ],
        ],
      }),
    );
    expect(keys).toEqual(['spell:cure-wounds', 'spell:missile', 'spell:barkskin']);
    expect(
      asked.map((r) => [r.campaignId, r.characterId, r.classKey, r.levels, r.pageToken]),
    ).toEqual([
      ['camp', 'c1', 'class:druid', [1, 2], ''],
      ['camp', 'c1', 'class:druid', [1, 2], '1'],
    ]);
  });

  it('asks ListSpells for a table third caster by its subclass', async () => {
    const asked: ListSpellsRequest[] = [];
    const keys = await keysOf({
      classes: [
        {
          classKey: 'class:fighter',
          level: 3,
          subclass: { case: 'subclassKey', value: 'subclass:arcano@mesa' },
        },
      ],
      spellcasting: [{ classKey: 'class:fighter', preparedMax: 3 }],
      stored: [],
      spells: [],
      asked,
      pages: [[listed('spell:cure-wounds', 'Curar Ferimentos', 1, ['class:druid'])]],
    });
    expect(keys).toEqual(['spell:cure-wounds', 'spell:shield']);
    expect(asked.map((r) => r.classKey)).toEqual(['subclass:arcano@mesa']);
  });

  it('asks ListSpells nothing for a sheet with no table subclass, or one that keeps a book', async () => {
    const asked: ListSpellsRequest[] = [];
    await keysOf({ asked });
    TestBed.resetTestingModule();
    await keysOf({
      classes: [
        {
          classKey: 'class:wizard',
          level: 3,
          subclass: { case: 'subclassKey', value: 'subclass:tinta@mesa' },
        },
      ],
      spellcasting: [{ classKey: 'class:wizard', preparedMax: 5, spellbook: true }],
      stored: [],
      spells: [],
      asked,
    });
    expect(asked).toEqual([]);
  });

  it('offers a retired spell only to the sheet that holds it', async () => {
    expect(await keysOf({ stored: [], spells: [] })).not.toContain('spell:old');
    TestBed.resetTestingModule();
    expect(await keysOf({ stored: ['spell:old'], spells: [] })).toContain('spell:old');
    TestBed.resetTestingModule();
    expect(await keysOf({ stored: [], known: ['spell:old'], spells: [] })).toContain('spell:old');
  });

  it('saves the whole list at the revision read', async () => {
    const sent: unknown[] = [];
    await clientWith(sent).save('camp', 'c1', ['spell:cure-wounds'], 7);
    expect(sent).toMatchObject([
      {
        campaignId: 'camp',
        characterId: 'c1',
        preparedSpellKeys: ['spell:cure-wounds'],
        revision: 7,
      },
    ]);
  });
});

describe('PreparedSpellsClient.concentrating', () => {
  function client(encounter: { status: EncounterStatus; combatants: object[] } | null) {
    const transport = createRouterTransport(({ service }) => {
      service(CombatService, { getEncounter: () => ({ encounter: encounter ?? undefined }) });
    });
    TestBed.configureTestingModule({
      providers: [
        { provide: CONNECT_TRANSPORT, useValue: transport },
        {
          provide: CastingClient,
          useValue: {
            list: () =>
              Promise.resolve({
                active: [
                  {
                    casterId: 'c1',
                    concentrating: true,
                    status: OutsideCastStatus.ACTIVE,
                    spellKey: 'spell:outside',
                  },
                ],
              }),
          },
        },
      ],
    });
    return TestBed.inject(PreparedSpellsClient);
  }
  const fighter = (concentrationSpell: string) => ({ characterId: 'c1', concentrationSpell });

  it("tells the combatant's spell in a combat, started there", async () => {
    const c = client({ status: EncounterStatus.ACTIVE, combatants: [fighter('spell:fight')] });
    expect(await c.concentrating('camp', 'c1')).toBe('spell:fight');
  });

  it('tells none when the combatant lost it, though the cast still says it', async () => {
    const c = client({ status: EncounterStatus.ACTIVE, combatants: [fighter('')] });
    expect(await c.concentrating('camp', 'c1')).toBe('');
  });

  it('reads the casts once the combat ended, and without one', async () => {
    const ended = client({ status: EncounterStatus.ENDED, combatants: [fighter('spell:fight')] });
    expect(await ended.concentrating('camp', 'c1')).toBe('spell:outside');
  });

  it('asks whether the caller may prepare now', async () => {
    const transport = createRouterTransport(({ service }) => {
      service(CharacterService, {
        getCharacter: () => ({ character: create(CharacterSchema, { canPrepareSpells: true }) }),
      });
    });
    TestBed.configureTestingModule({
      providers: [{ provide: CONNECT_TRANSPORT, useValue: transport }],
    });
    expect(await TestBed.inject(PreparedSpellsClient).mayPrepare('camp', 'c1')).toBe(true);
  });
});

describe('preparedRefusal', () => {
  const blocked = (reason: CharacterBlockedReason) =>
    new ConnectError('no', Code.FailedPrecondition, undefined, [
      { desc: CharacterBlockedSchema, value: { reason } },
    ]);

  it('says the stale revision and the window already used in the screen’s words', () => {
    expect(preparedRefusal(new ConnectError('old', Code.Aborted))).toEqual({
      kind: 'stale',
      text: 'A ficha mudou enquanto você escolhia. Nada foi salvo: confira a lista e salve de novo.',
    });
    expect(preparedRefusal(blocked(CharacterBlockedReason.PREPARE_NEEDS_LONG_REST))).toEqual({
      kind: 'used',
      text: 'Você já trocou as magias depois deste descanso longo. Nada foi salvo.',
    });
  });

  it('says the other refusals in the app’s words, and that offline nothing answered', () => {
    expect(preparedRefusal(blocked(CharacterBlockedReason.PREPARE_IN_COMBAT)).text).toBe(
      'Não dá para trocar as magias preparadas durante um combate.',
    );
    expect(preparedRefusal(new ConnectError('offline', Code.Unavailable)).text).toContain(
      'Não foi possível falar com o servidor',
    );
  });
});
