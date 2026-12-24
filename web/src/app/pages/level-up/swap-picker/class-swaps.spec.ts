import { TestBed } from '@angular/core/testing';
import { create, type MessageInitShape } from '@bufbuild/protobuf';

import {
  LevelUpSpellsKind,
  LevelUpSubclassSchema,
  type LevelUpOptionsSchema,
} from '../../../../gen/meurpg/characters/v1/characters_pb';
import { SpellSchema } from '../../../../gen/meurpg/rules/v1/rules_pb';
import { LevelUpDraft } from '../../../core/levelup/levelup-draft';
import { fighterOptions, SKILLS, wizardOptions } from '../../../core/levelup/levelup-testing';
import { SwapPicker } from './swap-picker';

/** The class's own swaps: "Invocação mística" and "Magia conhecida" (the states of the boards lu-01 to lu-04). */

const spell = (key: string, namePt: string, level: number, classKeys = ['class:warlock']) =>
  create(SpellSchema, {
    key: `spell:${key}`,
    namePt,
    level,
    schoolNamePt: 'Ilusão',
    classKeys,
  });

const SPELLS = [
  spell('charm-person', 'Enfeitiçar Pessoa', 1),
  spell('hellish-rebuke', 'Repreensão Infernal', 1),
  spell('invisibility', 'Invisibilidade', 2),
  spell('fly', 'Voo', 3),
  spell('hypnotic-pattern', 'Padrão Hipnótico', 3),
  spell('burning-hands', 'Mãos Flamejantes', 1, []),
];
const named = (key: string, namePt: string) => ({ key, namePt });
const spellNamed = (i: number) => named(SPELLS[i].key, SPELLS[i].namePt);

const invocations = (n: number) => Array.from({ length: n }, (_, i) => `Invocação ${i + 1}`);

const INVOCATION_SWAP = {
  group: 'invocation',
  namePt: 'Invocação mística',
  picks: [named('o:sight', 'Invocação Mística: Visão Diabólica')],
  pool: invocations(6).map((n) => named(`o:${n}`, n)),
  blocked: [
    {
      option: named('o:blocked', 'Passo Ascendente'),
      reasonPt: 'Exige o nível 9 de Bruxo. Você está no 6.',
    },
  ],
};

const SPELL_SWAP = {
  group: 'known_spell',
  namePt: 'Magia conhecida',
  picks: [spellNamed(0), spellNamed(1)],
  pool: [spellNamed(2), spellNamed(3), spellNamed(4)],
};

type Options = MessageInitShape<typeof LevelUpOptionsSchema>;

function warlock(over: Options = {}) {
  return fighterOptions({
    classKey: 'class:warlock',
    spellListClassKey: 'class:warlock',
    spellsKind: LevelUpSpellsKind.KNOWN,
    maxSpellLevel: 3,
    spells: 1,
    invocationSwap: INVOCATION_SWAP,
    knownSpellSwap: SPELL_SWAP,
    ...(over as object),
  });
}

function draftOf(over: Options = {}) {
  return new LevelUpDraft(
    warlock(over),
    {
      cantrips: [],
      known: [SPELLS[0].key, SPELLS[1].key],
      prepared: [],
      skills: [],
      expertise: [],
    },
    { spells: SPELLS, skills: SKILLS, names: new Map() },
  );
}

function panel(draft: LevelUpDraft) {
  const fixture = TestBed.createComponent(SwapPicker);
  fixture.componentRef.setInput('swap', draft.swap);
  const el = fixture.nativeElement as HTMLElement;
  const see = () => fixture.detectChanges();
  see();
  const open = (label: string) => {
    Array.from(el.querySelectorAll('label.opt'))
      .find((l) => l.textContent?.includes(label))!
      .querySelector('input')!
      .click();
    see();
  };
  const row = (list: 'from' | 'to', name: string) =>
    Array.from(el.querySelectorAll<HTMLElement>(`#pick-swap-${list} .row`)).find((r) =>
      r.textContent?.includes(name),
    )!;
  const take = (list: 'from' | 'to', name: string) => {
    row(list, name).querySelector('input')!.click();
    see();
  };
  const text = () => el.textContent!.replace(/\s+/g, ' ');
  return { el, see, open, row, take, text };
}

describe('SwapPicker: "Invocação mística" and "Magia conhecida"', () => {
  it('starts on "Não trocar" with both groups and no list (lu-04, card 1)', () => {
    const d = draftOf();
    const p = panel(d);
    expect(Array.from(p.el.querySelectorAll('.opt')).map((o) => o.textContent!.trim())).toEqual([
      'Não trocar',
      'Invocação mística',
      'Magia conhecida',
    ]);
    expect(p.el.querySelector('app-choice-list')).toBeNull();
    expect(d.missingIn('picks')).toEqual([]);
  });

  it('swaps an invocation, listed without search, the blocked one last with its reason (lu-01, lu-04 card 2)', () => {
    const d = draftOf();
    const p = panel(d);
    p.open('Invocação mística');
    expect(p.el.querySelector('input[type="search"]')).toBeNull();
    expect(p.text()).toContain('Ver as outras 3 opções');
    p.el.querySelector<HTMLButtonElement>('#pick-swap-to .list__more')!.click();
    p.see();
    const last = Array.from(p.el.querySelectorAll('#pick-swap-to .row')).at(-1)!;
    expect(last.textContent).toContain('Exige o nível 9 de Bruxo. Você está no 6.');
    expect(last.querySelector('input')!.disabled).toBe(true);
    d.swap.setTo('o:blocked');
    expect(d.swap.toKey()).toBe('');
    p.take('from', 'Visão Diabólica');
    p.take('to', 'Invocação 2');
    expect(p.text()).toContain('Trocar Visão Diabólica por Invocação 2');
    expect(p.text()).toContain('Invocação mística: Visão Diabólica → Invocação 2');
  });

  it('searches the spells, each with its level line and "?", and says when nothing matches (lu-02, lu-04 card 4)', () => {
    const p = panel(
      draftOf({
        knownSpellSwap: { ...SPELL_SWAP, pool: [2, 3, 4, 5, 0].map((i) => spellNamed(i)) },
      }),
    );
    p.open('Magia conhecida');
    expect(p.row('to', 'Invisibilidade').textContent).toMatch(/2º\s+nível\s+·\s+Ilusão/);
    expect(p.row('to', 'Invisibilidade').querySelector('.row__help')).not.toBeNull();
    const search = p.el.querySelector<HTMLInputElement>('#pick-swap-to input[type="search"]')!;
    const look = (value: string) => {
      search.value = value;
      search.dispatchEvent(new Event('input'));
      p.see();
    };
    look('padr');
    expect(p.el.querySelectorAll('#pick-swap-to .row')).toHaveLength(1);
    look('bola de');
    expect(p.text()).toContain(
      'Nenhum resultado para essa busca. Apague a busca para ver a lista toda.',
    );
  });

  it('keeps the swap of each class group beside the table rule', () => {
    const d = draftOf({
      swapGroups: [
        {
          group: 'cantrip',
          namePt: 'Truque',
          picks: [named('a', 'Luz')],
          pool: [named('b', 'Chama')],
        },
      ],
    });
    d.swap.setGroup('cantrip');
    d.swap.setFrom('a');
    d.swap.setTo('b');
    d.swap.setGroup('invocation');
    d.swap.setFrom('o:sight');
    d.swap.setTo('o:Invocação 1');
    d.swap.setGroup('known_spell');
    d.swap.setFrom(SPELLS[0].key);
    d.swap.setTo(SPELLS[4].key);
    expect(d.swap.rows().map((r) => r.label)).toEqual([
      'Truque',
      'Invocação mística',
      'Magia conhecida',
    ]);
    expect(d.choices().swapPick).toEqual({ group: 'cantrip', fromKey: 'a', toKey: 'b' });
  });

  it('keeps both class swaps when the table rule’s swap is chosen after them', () => {
    const d = draftOf({
      swapGroups: [
        {
          group: 'cantrip',
          namePt: 'Truque',
          picks: [named('a', 'Luz')],
          pool: [named('b', 'Chama')],
        },
      ],
    });
    d.swap.setGroup('invocation');
    d.swap.setFrom('o:sight');
    d.swap.setTo('o:Invocação 1');
    d.swap.setGroup('known_spell');
    d.swap.setFrom(SPELLS[0].key);
    d.swap.setTo(SPELLS[4].key);
    d.swap.setGroup('cantrip');
    d.swap.setFrom('a');
    d.swap.setTo('b');
    expect(d.choices()).toMatchObject({
      swapPick: { group: 'cantrip', fromKey: 'a', toKey: 'b' },
      swapInvocationKey: 'o:sight',
      swapKnownSpellKey: SPELLS[0].key,
    });
  });

  it('sends the given up key and the taken one beside the level’s new picks', () => {
    const d = draftOf();
    d.swap.setGroup('invocation');
    d.swap.setFrom('o:sight');
    d.swap.setTo('o:Invocação 1');
    d.swap.setGroup('known_spell');
    d.swap.setFrom(SPELLS[0].key);
    d.swap.setTo(SPELLS[4].key);
    d.toggleSpell(SPELLS[3].key);
    expect(d.choices()).toMatchObject({
      swapInvocationKey: 'o:sight',
      featureChoiceKeys: ['o:Invocação 1'],
      swapKnownSpellKey: SPELLS[0].key,
      knownSpellKeys: [SPELLS[3].key, SPELLS[4].key],
    });
    // The count of the level's new spells does not count the swap's.
    expect(d.spells().size).toBe(1);
    expect(d.missingIn('spells')).toEqual([]);
  });

  it('gives a swap up with "Não trocar": nothing of it is sent', () => {
    const d = draftOf();
    d.swap.setGroup('known_spell');
    d.swap.setFrom(SPELLS[0].key);
    d.swap.setTo(SPELLS[4].key);
    d.swap.clear();
    expect(d.choices().swapKnownSpellKey).toBeUndefined();
    expect(d.choices().knownSpellKeys).toEqual([]);
    expect(d.spellItems().some((i) => i.disabled)).toBe(false);
  });

  it('keeps the two lists of spells apart, both ways (lu-04, card 6)', () => {
    const d = draftOf();
    const p = panel(d);
    p.open('Magia conhecida');
    d.toggleSpell(SPELLS[3].key);
    p.see();
    expect(p.row('to', 'Voo').textContent).toContain('Já escolhida como magia nova');
    expect(p.row('to', 'Voo').querySelector('input')!.disabled).toBe(true);
    d.swap.setTo(SPELLS[3].key);
    expect(d.swap.toKey()).toBe('');
    p.take('to', 'Padrão Hipnótico');
    const taken = d.spellItems().find((i) => i.key === SPELLS[4].key)!;
    expect(taken.disabled).toBe('Já entra pela troca deste nível');
    d.toggleSpell(SPELLS[4].key);
    expect([...d.spells()]).toEqual([SPELLS[3].key]);
  });

  it('takes an invocation once: not by the swap and as a new one too', () => {
    const d = draftOf({
      featureChoices: [
        {
          feature: { key: 'feature:eldritch-invocations', namePt: 'Invocações Místicas' },
          choose: 1,
          options: [1, 2].map((n) => named(`o:Invocação ${n}`, `Invocação ${n}`)),
        },
      ],
    });
    const keys = ['o:Invocação 1', 'o:Invocação 2'];
    const p = panel(d);
    p.open('Invocação mística');
    d.toggleFeature(keys[0], keys, 1);
    p.see();
    expect(p.row('to', 'Invocação 1').textContent).toContain('Já escolhida como invocação nova');
    expect(p.row('to', 'Invocação 1').querySelector('input')!.disabled).toBe(true);
    d.swap.setTo(keys[0]);
    expect(d.swap.toKey()).toBe('');
    p.take('to', 'Invocação 2');
    d.toggleFeature(keys[1], keys, 1);
    expect([...d.features()]).toEqual([keys[0]]);
  });

  it('adds the picked subclass’s expanded spells to the pool, tagged, and drops them with the subclass', () => {
    const d = draftOf({
      subclassDue: true,
      subclasses: [
        create(LevelUpSubclassSchema, {
          key: 'subclass:pacto@mesa',
          namePt: 'Pacto da Mesa',
          expandedSpellKeys: [SPELLS[5].key, SPELLS[0].key],
        }),
        create(LevelUpSubclassSchema, { key: 'subclass:outra@mesa', namePt: 'Outra' }),
      ],
    });
    const p = panel(d);
    p.open('Magia conhecida');
    expect(p.row('to', 'Mãos Flamejantes')).toBeUndefined();
    d.setSubclass('subclass:pacto@mesa');
    p.see();
    expect(p.row('to', 'Mãos Flamejantes').querySelector('.mr-tag')!.textContent).toContain(
      'Do patrono',
    );
    // A spell the sheet knows is never in the pool.
    expect(p.row('to', 'Enfeitiçar Pessoa')).toBeUndefined();
    p.take('from', 'Repreensão Infernal');
    p.take('to', 'Mãos Flamejantes');
    expect(d.choices().swapKnownSpellKey).toBe(SPELLS[1].key);
    d.setSubclass('subclass:outra@mesa');
    p.see();
    expect(d.swap.toKey()).toBe('');
    expect(d.choices().swapKnownSpellKey).toBeUndefined();
    expect(d.choices().knownSpellKeys).toEqual([]);
    expect(d.missingIn('picks').map((m) => m.text)).toContain(
      'Falta escolher o que trocar em Magia conhecida.',
    );
  });

  it('tags in a table bard’s two lists the same spells of the picked subclass: the ones off the class list', () => {
    const bard = ['class:bard'];
    const spells = [
      spell('healing-word', 'Palavra Curativa', 1, bard),
      spell('faerie-fire', 'Fogo das Fadas', 1, bard),
      spell('burning-hands', 'Mãos Flamejantes', 1, []),
      spell('invisibility', 'Invisibilidade', 2, bard),
    ];
    const [known, onList, offList, other] = spells.map((s) => named(s.key, s.namePt));
    const d = new LevelUpDraft(
      warlock({
        classKey: 'class:bard',
        spellListClassKey: 'class:bard',
        invocationSwap: undefined,
        knownSpellSwap: { ...SPELL_SWAP, picks: [known], pool: [onList, other] },
        subclassDue: true,
        subclasses: [
          create(LevelUpSubclassSchema, {
            key: 'subclass:colegio@mesa',
            namePt: 'Colégio da Mesa',
            expandedSpellKeys: [onList.key, offList.key],
          }),
        ],
      }),
      { cantrips: [], known: [known.key], prepared: [], skills: [], expertise: [] },
      { spells, skills: SKILLS, names: new Map() },
    );
    d.setSubclass('subclass:colegio@mesa');
    const p = panel(d);
    p.open('Magia conhecida');
    const tagged = () =>
      [onList, offList].map((s) => !!p.row('to', s.namePt).querySelector('.mr-tag'));
    expect(tagged()).toEqual([false, true]);
    const fresh = (key: string) => !!d.spellItems().find((i) => i.key === key)!.patron;
    expect([fresh(onList.key), fresh(offList.key)]).toEqual([false, true]);
  });

  it('counts a bard’s Magical Secrets cap without the swap’s spell, which is off among the new ones', () => {
    const bard = ['class:bard'];
    const spells = [
      spell('healing-word', 'Palavra Curativa', 1, bard),
      spell('invisibility', 'Invisibilidade', 2, bard),
      spell('fireball', 'Bola de Fogo', 3, []),
      spell('fly', 'Voo', 3, []),
    ];
    const d = new LevelUpDraft(
      warlock({
        classKey: 'class:bard',
        spellListClassKey: 'class:bard',
        spells: 2,
        anyClassSpells: 1,
        invocationSwap: undefined,
        knownSpellSwap: {
          ...SPELL_SWAP,
          picks: [named(spells[0].key, spells[0].namePt)],
          pool: [named(spells[1].key, spells[1].namePt)],
        },
      }),
      { cantrips: [], known: [spells[0].key], prepared: [], skills: [], expertise: [] },
      { spells, skills: SKILLS, names: new Map() },
    );
    d.swap.setGroup('known_spell');
    d.swap.setFrom(spells[0].key);
    d.swap.setTo(spells[1].key);
    d.toggleSpell(spells[1].key);
    d.toggleSpell(spells[2].key);
    d.toggleSpell(spells[3].key);
    expect([...d.spells()]).toEqual([spells[2].key]);
    expect(d.spellItems().map((i) => i.disabled)).toEqual([
      'Já entra pela troca deste nível',
      undefined,
      'Limite de 1 de outra classe',
    ]);
    expect(d.choices()).toMatchObject({
      swapKnownSpellKey: spells[0].key,
      knownSpellKeys: [spells[2].key, spells[1].key],
    });
  });

  it('takes a swap of a spell of the picked subclass over to the options read again', () => {
    const over: Options = {
      subclasses: [
        create(LevelUpSubclassSchema, {
          key: 'subclass:pacto@mesa',
          expandedSpellKeys: [SPELLS[5].key],
        }),
      ],
    };
    const old = draftOf(over);
    old.setSubclass('subclass:pacto@mesa');
    old.swap.setGroup('known_spell');
    old.swap.setFrom(SPELLS[0].key);
    old.swap.setTo(SPELLS[5].key);
    const fresh = draftOf(over);
    fresh.adopt(old);
    expect(fresh.choices()).toMatchObject({
      swapKnownSpellKey: SPELLS[0].key,
      knownSpellKeys: [SPELLS[5].key],
    });
  });

  it('brings "Escolhas" at a level with nothing else to choose and no ability step', () => {
    const d = draftOf({ spells: 0, knownSpellSwap: undefined });
    expect(d.steps()).toContain('picks');
    expect(
      draftOf({ invocationSwap: undefined, knownSpellSwap: undefined, spells: 0 }).steps(),
    ).not.toContain('picks');
    expect(
      new LevelUpDraft(
        wizardOptions({ knownSpellSwap: SPELL_SWAP }),
        { cantrips: [], known: [], prepared: [], skills: [], expertise: [] },
        { spells: SPELLS, skills: SKILLS, names: new Map() },
      ).steps(),
    ).not.toContain('picks');
  });
});
