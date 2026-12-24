import type { WritableSignal } from '@angular/core';
import { TestBed } from '@angular/core/testing';

import { PreparedSpellsClient } from '../../../core/characters/prepared-spells';
import { pensantusVitals } from '../../../core/play/live-testing';
import { nextTurn } from '../../../../test-settle';
import type { CharacterSheetVm, FullSheetVm } from '../character-sheet.types';
import { PreparedLine } from './prepared-line';

function line(
  sheet: object,
  vm: Partial<CharacterSheetVm> = { canPrepareSpells: true },
  prepareOpen?: boolean,
  fighting = false,
) {
  TestBed.configureTestingModule({
    providers: [
      { provide: PreparedSpellsClient, useValue: { fighting: () => Promise.resolve(fighting) } },
    ],
  });
  const fixture = TestBed.createComponent(PreparedLine);
  fixture.componentRef.setInput('sheet', { spells: [], spellcasting: [], ...sheet });
  fixture.componentRef.setInput('vm', { id: 'c1', state: 'locked', isMaster: false, ...vm });
  if (prepareOpen !== undefined) {
    fixture.componentRef.setInput('vitals', pensantusVitals({ prepareOpen }));
  }
  fixture.detectChanges();
  const el = fixture.nativeElement as HTMLElement;
  const set = async (name: string, value: unknown) => {
    fixture.componentRef.setInput(name, value);
    fixture.detectChanges();
    await nextTurn();
    fixture.detectChanges();
  };
  const settle = async () => {
    await nextTurn();
    fixture.detectChanges();
  };
  return {
    el,
    set,
    settle,
    fixture,
    button: () => el.querySelector<HTMLButtonElement>('.att-head button'),
  };
}

describe('PreparedLine: what it counts', () => {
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
  const picked = ['a', 'b', 'c', 'd'].map((k) => spell(k));

  const column = (spells: object[], counted: number, caster: object = druid) =>
    line({
      spells,
      preparedSpellsCounted: counted,
      spellcasting: [caster],
    } as unknown as Partial<FullSheetVm>).el;
  const text = (el: Element | null) => el?.textContent!.replace(/\s+/g, ' ').trim();
  const count = (el: HTMLElement) => text(el.querySelector('.att-head strong'));
  const rest = (el: HTMLElement) => text(el.querySelector('.att-rest'));

  it('counts from the server and names the circle', () => {
    const el = column([...picked, ...['e', 'f', 'g', 'h'].map((k) => circle(k))], 4);
    expect(count(el)).toBe('4 de 8 preparadas');
    expect(rest(el)).toBe('Mais 4 sempre preparadas, do Círculo da Terra, fora do limite.');
  });

  it('says one in the singular, and keeps the book part under the count', () => {
    const el = column([circle('e'), spell('b', { prepared: false })], 0, {
      ...druid,
      spellbook: true,
    });
    expect(count(el)).toBe('0 de 8 preparadas');
    expect(rest(el)).toBe(
      '1 só no grimório. Mais 1 sempre preparada, do Círculo da Terra, fora do limite.',
    );
  });

  for (const [sources, words] of [
    [['Caçador', 'Caçador'], ' (Caçador)'],
    [['Círculo da Terra', 'Domínio da Vida'], ', do Círculo da Terra e do Domínio da Vida'],
    [
      ['Juramento de Devoção', 'Colégio do Saber'],
      ', do Juramento de Devoção e do Colégio do Saber',
    ],
    [['Círculo da Terra', 'Caçador'], ' (Círculo da Terra, Caçador)'],
  ] as const) {
    it(`names ${sources.join(' and ')}`, () => {
      const el = column([circle('a', sources[0]), circle('b', sources[1])], 0);
      expect(rest(el)).toBe(`Mais 2 sempre preparadas${words}, fora do limite.`);
    });
  }

  it('says the count alone for a character with none', () => {
    const el = column(picked, 4);
    expect(count(el)).toBe('4 de 8 preparadas');
    expect(rest(el)).toBeUndefined();
  });

  it('says one prepared in the singular', () => {
    expect(count(column([spell('a')], 1, { ...druid, spellsPreparedMax: 1 }))).toBe(
      '1 de 1 preparada',
    );
  });

  it('says no line for a class that knows its spells', () => {
    const el = column(picked, 0, { ...druid, spellsPreparedMax: 0, spellsKnownMax: 4 });
    expect(el.querySelector('.att-head')).toBeNull();
    expect(el.querySelector('.att-rest')).toBeNull();
  });
});

describe('PreparedLine: "Mudar"', () => {
  const sheet = {
    spellcasting: [{ className: 'Druida', spellsPreparedMax: 8 }],
    preparedSpellsCounted: 4,
  };

  it('offers it with its long name', () => {
    expect(line(sheet).button()!.getAttribute('aria-label')).toBe('Mudar as magias preparadas');
  });

  it("dashes the player's, with the reason, in a combat", async () => {
    const t = line(sheet, { canPrepareSpells: false }, true, true);
    await t.settle();
    expect(t.button()!.getAttribute('aria-disabled')).toBe('true');
    expect(t.el.textContent).toContain('Só fora do combate');
  });

  it('says when it changes outside the window', () => {
    const t = line(sheet, { canPrepareSpells: false }, false);
    expect(t.button()).toBeNull();
    expect(t.el.textContent).toContain('Muda num descanso longo');
  });

  it('says the count alone to who can edit the sheet, a draft of their own', () => {
    const t = line(sheet, { canPrepareSpells: false, canEdit: true, state: 'draft' }, false);
    expect(t.button()).toBeNull();
    expect(t.el.querySelector('.att-head__later')).toBeNull();
    expect(t.el.textContent).not.toContain('descanso');
    expect(t.el.textContent).toContain('4 de 8 preparadas');
  });

  it('keeps "Mudar" on a draft of a player that the master reads', () => {
    const t = line(sheet, {
      canPrepareSpells: true,
      canEdit: true,
      state: 'draft',
      isMaster: true,
    });
    expect(t.button()!.getAttribute('aria-label')).toBe('Mudar as magias preparadas');
  });

  it("keeps the master's with the window closed", () => {
    const t = line(sheet, { canPrepareSpells: true, isMaster: true }, false);
    expect(t.button()!.getAttribute('aria-disabled')).not.toBe('true');
  });

  it('says nothing to the player of a dead character', () => {
    const t = line(sheet, { canPrepareSpells: false, state: 'dead' });
    expect(t.button()).toBeNull();
    expect(t.el.textContent).not.toContain('Muda num descanso');
  });

  it('says no combat from a sheet read before the window opened', async () => {
    const t = line(sheet, { canPrepareSpells: false }, true, false);
    await t.settle();
    expect(t.el.textContent).not.toContain('Só fora do combate');
    expect(t.button()).toBeNull();
  });

  it('forgets "salvas" at the next long rest', async () => {
    const t = line(sheet, { canPrepareSpells: true }, false);
    const saved = (t.fixture.componentInstance as unknown as { saved: WritableSignal<boolean> })
      .saved;
    saved.set(true);
    await t.settle();
    expect(t.el.textContent).toContain('Magias preparadas salvas.');
    await t.set('vitals', pensantusVitals({ prepareOpen: true }));
    expect(t.el.textContent).not.toContain('Magias preparadas salvas.');
  });
});
