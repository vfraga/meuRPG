import { signal } from '@angular/core';
import { TestBed } from '@angular/core/testing';

import { GearVm } from '../../../core/characters/gear';
import { AttackVm, FullSheetVm, ItemModifierVm } from '../character-sheet.types';
import { CombatColumn } from './combat-column';

const attack = (key: string, marks?: AttackVm['marks'], magicBonus = 0): AttackVm => ({
  key,
  namePt: key,
  kind: 'weapon',
  attackBonus: 5,
  damage: '1d8',
  damageTypePt: 'cortante',
  versatileLine: '',
  saveDc: 0,
  saveAbility: null,
  beams: 0,
  magicBonus,
  marks,
});

const mod = (
  target: string,
  sourceKey: string,
  over: Partial<ItemModifierVm> = {},
): ItemModifierVm => ({
  target,
  value: 1,
  sourceKey,
  sourceNamePt: sourceKey,
  counts: true,
  reasonPt: '',
  ...over,
});

const shield = (bonus?: number): GearVm =>
  ({ key: 'shield', namePt: 'Escudo', kind: 'shield', bonus }) as GearVm;

function setup(over: Partial<FullSheetVm>) {
  const sheet = signal({
    kind: 'full',
    attacks: [],
    gear: [],
    itemModifiers: [],
    shieldIdle: false,
    spellcasting: [],
    spells: [],
    spellSlots: [],
    pactSlots: null,
    grantedSpells: [],
    speedExtras: [],
    breathWeapon: '',
    ...over,
  } as unknown as FullSheetVm);
  const fixture = TestBed.createComponent(CombatColumn);
  fixture.componentRef.setInput('sheet', sheet());
  fixture.detectChanges();
  return fixture.nativeElement as HTMLElement;
}

describe('CombatColumn item modifiers', () => {
  it('writes the damage of another type after the dice and type of the line', () => {
    const el = setup({
      attacks: [
        { ...attack('fire-bolt'), damage: '1d10', damageTypePt: 'fogo', bonusText: ' + 3 frio' },
      ],
    });
    expect(el.querySelector('td.attacks__damage')?.textContent?.trim()).toBe('1d10 fogo + 3 frio');
  });

  it('shows no block without entries', () => {
    expect(setup({}).querySelector('.modifiers')).toBeNull();
  });

  it('groups the entries of a piece into one line and mutes one that does not count, with its reason once', () => {
    const el = setup({
      itemModifiers: [
        mod('ac', 'armor'),
        mod('attack:bow', 'bow', { counts: false, reasonPt: 'Carregado, não equipado.' }),
        mod('damage:bow', 'bow', { counts: false, reasonPt: 'Carregado, não equipado.' }),
      ],
    });
    expect(el.querySelector('.modifiers h3')!.textContent).toContain('Modificadores de itens');
    const items = Array.from(el.querySelectorAll('.modifiers__item'));
    expect(items.length).toBe(2);
    expect(items[0].querySelector('.modifiers__target')!.textContent).toBe('na CA');
    expect(items[1].querySelector('.modifiers__target')!.textContent).toBe('no ataque e no dano');
    expect(items[1].classList).toContain('modifiers__item--idle');
    expect(items[1].querySelectorAll('.modifiers__reason').length).toBe(1);
    expect(items[1].querySelector('.modifiers__reason')!.textContent).toContain(
      'Carregado, não equipado.',
    );
    expect(items[0].querySelector('.modifiers__reason')).toBeNull();
  });

  it('shows the idle shield note with the app words when the shield has no bonus', () => {
    const el = setup({ shieldIdle: true, gear: [shield()] });
    expect(el.querySelector('.shield-note')!.textContent).toContain(
      'O escudo não conta na CA: há uma arma de duas mãos equipada. Guarde o escudo ou a arma de duas mãos.',
    );
  });

  it('leaves the note out when the shield has a bonus, its line says why', () => {
    const el = setup({
      shieldIdle: true,
      gear: [shield(1)],
      itemModifiers: [
        mod('ac', 'shield', {
          counts: false,
          reasonPt: 'Uma arma de duas mãos equipada deixa o escudo parado.',
        }),
      ],
    });
    expect(el.querySelector('.shield-note')).toBeNull();
    expect(el.querySelector('.modifiers__reason')!.textContent).toContain('deixa o escudo parado');
  });

  it('names the weapons of a number that does not come from the weapon itself', () => {
    const el = setup({
      attacks: [
        { ...attack('longbow'), namePt: 'Arco longo' },
        { ...attack('shortbow'), namePt: 'Arco curto' },
        { ...attack('sword'), namePt: 'Espada longa' },
      ],
      itemModifiers: [
        mod('damage:longbow', 'bracers', { value: 2, sourceNamePt: 'Braçadeiras' }),
        mod('damage:shortbow', 'bracers', { value: 2, sourceNamePt: 'Braçadeiras' }),
        mod('attack:sword', 'sword'),
        mod('damage:sword', 'sword'),
      ],
    });
    const text = el.querySelector('.modifiers')!.textContent!.replace(/\s+/g, ' ');
    expect(text).toContain('no dano com Arco longo e Arco curto');
    expect(text).toContain('no ataque e no dano');
    expect(text).not.toContain('no ataque e no dano com');
  });
});

describe('CombatColumn "Ataques" +N chip', () => {
  const marks = { silvered: true, adamantine: false, magical: true };

  it('shows the +N of the field after the marks in place of "Mágica"', () => {
    const el = setup({ attacks: [attack('sword', marks, 2)] });
    const row = el.querySelector('.attacks__name')!;
    expect(row.hasAttribute('data-chip-row')).toBe(true);
    expect(row.querySelector('[data-chip-ref]')!.textContent).toContain('sword');
    expect(row.querySelector('.bonus-chip')!.getAttribute('aria-label')).toBe(
      'Bônus mágico +2, já somado',
    );
    expect(row.querySelector('app-bonus-chip')!.hasAttribute('data-chip')).toBe(true);
    expect(row.textContent).toContain('Prateada');
    expect(row.textContent).not.toContain('Mágica');
  });

  it('puts the marks before the chip in the row', () => {
    const el = setup({ attacks: [attack('sword', marks, 1)] });
    const kids = Array.from(el.querySelector('.attacks__name')!.children).map((c) =>
      c.tagName.toLowerCase(),
    );
    expect(kids).toEqual(['span', 'app-weapon-tags', 'app-bonus-chip']);
  });

  it('reads the field and nothing else: a gear or modifier bonus with a 0 field gives no chip', () => {
    const el = setup({
      attacks: [attack('bow', marks, 0)],
      gear: [{ key: 'bow', namePt: 'Arco', kind: 'weapon', bonus: 2, bonusCounts: true } as GearVm],
      itemModifiers: [mod('attack:bow', 'bow', { value: 2 })],
    });
    expect(el.querySelector('.attacks .bonus-chip')).toBeNull();
    expect(el.querySelector('.attacks__name')!.textContent).toContain('Mágica');
  });

  it('gives a second weapon without a bonus no chip and keeps its "Mágica"', () => {
    const el = setup({ attacks: [attack('sword', marks, 2), attack('dagger', marks, 0)] });
    const rows = el.querySelectorAll('.attacks__name');
    expect(rows[0].querySelector('.bonus-chip')).not.toBeNull();
    expect(rows[1].querySelector('.bonus-chip')).toBeNull();
    expect(rows[1].textContent).toContain('Mágica');
  });

  it('shows no chip on a spell row', () => {
    const el = setup({ attacks: [{ ...attack('fire-bolt'), kind: 'spell' }] });
    expect(el.querySelector('.attacks .bonus-chip')).toBeNull();
  });

  it('lists the improvised melee line of a bow as a weapon row of its own, with no ammunition count', () => {
    const el = setup({
      attacks: [
        { ...attack('equipment:longbow'), namePt: 'Arco longo' },
        {
          ...attack('equipment:longbow:melee'),
          namePt: 'Arco longo, corpo a corpo',
          attackBonus: 3,
          damage: '1d4+3',
          damageTypePt: 'concussão',
        },
      ],
    });
    const rows = Array.from(el.querySelectorAll('.attacks tbody tr')).map((r) =>
      (r.textContent ?? '').replace(/\s+/g, ' ').trim(),
    );
    expect(rows).toEqual([
      'Arco longo +5 1d8 cortante',
      'Arco longo, corpo a corpo +3 1d4+3 concussão',
    ]);
    expect(el.textContent).not.toMatch(/flecha|munição/i);
  });
});

describe('CombatColumn item modifiers of the other numbers', () => {
  const targets = (over: ItemModifierVm[]) =>
    Array.from(setup({ itemModifiers: over }).querySelectorAll('.modifiers__item')).map(
      (li) => li.querySelector('.modifiers__target')?.textContent ?? '',
    );

  for (const [target, words] of [
    ['save.all', 'nos testes de resistência'],
    ['initiative', 'na iniciativa'],
    ['skill.all', 'nas perícias'],
    ['spell_attack', 'no ataque de magia'],
  ]) {
    it(`says where ${target} is added`, () => {
      expect(targets([mod(target, 'item:x')])).toEqual([words]);
    });
  }

  it('never says "no dano" for a target it does not know', () => {
    const el = setup({ itemModifiers: [mod('speed.walk', 'item:x')] });
    expect(el.querySelector('.modifiers__item')!.textContent).not.toContain('no dano');
    expect(el.querySelector('.modifiers__target')!.textContent).toBe('');
  });

  it('gives one line to each number of an item', () => {
    expect(
      targets([
        mod('ac', 'item:ring'),
        mod('save.all', 'item:ring'),
        mod('initiative', 'item:ring'),
      ]),
    ).toEqual(['na CA', 'nos testes de resistência', 'na iniciativa']);
  });

  it('keeps the counting line and the idle copy of an item, with its reason', () => {
    const idle = { counts: false, reasonPt: 'Outra cópia do item já conta.' };
    const el = setup({
      itemModifiers: [
        mod('ac', 'item:ring'),
        mod('save.all', 'item:ring'),
        mod('ac', 'item:ring', idle),
        mod('save.all', 'item:ring', idle),
      ],
    });
    const rows = Array.from(el.querySelectorAll('.modifiers__item')).map((li) => [
      li.querySelector('.modifiers__target')!.textContent,
      li.classList.contains('modifiers__item--idle'),
      li.querySelector('.modifiers__reason')?.textContent?.replace('block', '').trim() ?? '',
    ]);
    expect(rows).toEqual([
      ['na CA', false, ''],
      ['nos testes de resistência', false, ''],
      ['na CA', true, 'Outra cópia do item já conta.'],
      ['nos testes de resistência', true, 'Outra cópia do item já conta.'],
    ]);
  });
});

describe('CombatColumn spells a subclass always prepares', () => {
  const spell = (key: string, over: object = {}) => ({
    key,
    namePt: key,
    level: 1,
    prepared: true,
    ritual: false,
    concentration: false,
    reaction: false,
    alwaysPrepared: false,
    alwaysPreparedSourcePt: '',
    ...over,
  });
  const circle = (key: string, source = 'Círculo da Terra') =>
    spell(key, { alwaysPrepared: true, alwaysPreparedSourcePt: source });
  const druid = {
    className: 'Druida',
    ability: 'wis',
    saveDc: 13,
    attackBonus: 5,
    cantripsKnown: 2,
    spellsPreparedMax: 8,
    spellsKnownMax: 0,
    spellbook: false,
  };

  const column = (spells: object[], counted: number, caster: object = druid) =>
    setup({
      spells,
      preparedSpellsCounted: counted,
      spellcasting: [caster],
    } as unknown as Partial<FullSheetVm>);
  it('tags an always prepared spell "Sempre preparada" in place of "Preparada"', () => {
    const el = column([spell('a'), circle('b')], 1);
    const tags = Array.from(el.querySelectorAll('.spell__tags')).map((t) => t.textContent!.trim());
    expect(tags).toEqual(['Preparada', 'Sempre preparada']);
  });
});
