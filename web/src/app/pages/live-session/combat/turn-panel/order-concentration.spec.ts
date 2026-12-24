// What a player's order says of a concentration, in the column and in the strip.
import { TestBed } from '@angular/core/testing';

import { CombatantKind } from '../../../../../gen/meurpg/play/v1/combat_pb';
import { combatant, encounter } from '../../../../core/combat/combat-testing';
import { OrderColumn } from './order-column';
import { OrderStrip } from './order-strip';

const flat = (el: Element | null | undefined) => el?.textContent?.replace(/\s+/g, ' ').trim();

function draw(cmp: typeof OrderStrip, over: Record<string, unknown>) {
  const fixture = TestBed.createComponent(cmp);
  fixture.componentRef.setInput(
    'encounter',
    encounter({
      currentCombatantId: 'a',
      combatants: [combatant({ id: 'a', label: 'Acólito', ...over } as never)],
    }),
  );
  fixture.detectChanges();
  return fixture.nativeElement as HTMLElement;
}

const named = {
  concentrating: true,
  concentrationSpell: 'spell:bless',
  concentrationSpellNamePt: 'Bênção',
};

describe.each([
  ['the column', OrderColumn as unknown as typeof OrderStrip],
  ['the strip', OrderStrip],
])("a player's concentration mark in %s", (_where, cmp) => {
  it('says the bare word when only the fact came', () => {
    const mark = draw(cmp, { concentrating: true }).querySelector('.tag--conc');
    expect(mark?.textContent).toContain('Concentração');
    expect(mark?.textContent).not.toContain(':');
  });

  it('says nothing for a combatant that does not concentrate', () => {
    expect(draw(cmp, {}).querySelector('.tag--conc')).toBeNull();
  });
});

describe("the concentration's name in the players' order", () => {
  it('is written after the word in the column, the person own row included', () => {
    const el = draw(OrderColumn as unknown as typeof OrderStrip, {
      ...named,
      kind: CombatantKind.PLAYER,
      mine: true,
    });
    expect(flat(el.querySelector('.tag--conc .tag__text'))).toBe('Concentração: Bênção');
    expect(el.querySelector('.tag--conc')?.classList).not.toContain('tag--plain');
  });

  it('is drawn alone in the strip and read with the word', () => {
    const el = draw(OrderStrip, { ...named, mine: true });
    const mark = el.querySelector('.tag--conc')!;
    expect(mark.classList).toContain('tag--plain');
    expect(flat(mark.querySelector('.tag__text'))).toBe('Bênção');
    expect(mark.querySelector('.tag__text')?.getAttribute('aria-hidden')).toBe('true');
    expect(flat(mark.querySelector('.sr'))).toBe('Concentração: Bênção');
  });

  it.each([
    ['the column', OrderColumn as unknown as typeof OrderStrip],
    ['the strip', OrderStrip],
  ])('comes before the states in %s', (_where, cmp) => {
    const el = draw(cmp, {
      ...named,
      conditions: ['condition:prone'],
      conditionNamesPt: ['Caído'],
    });
    const items = Array.from(el.querySelectorAll('.tags > li'), flat);
    expect(items[0]).toContain('Bênção');
    expect(items[1]).toBe(cmp === OrderStrip ? '+1' : 'Caído');
    expect(items).toHaveLength(2);
  });
});
