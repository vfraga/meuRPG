import { TestBed } from '@angular/core/testing';

import { type PickRow, ResourcePick } from './resource-pick';

const text = (n: Element | null | undefined) => (n?.textContent ?? '').replace(/\s+/g, ' ').trim();
const card = (over: Partial<PickRow> = {}): PickRow => ({
  id: 'g',
  title: 'Goblin 1',
  sub: '',
  blocked: '',
  ...over,
});

function mount(rows: PickRow[]) {
  const fixture = TestBed.createComponent(ResourcePick);
  fixture.componentRef.setInput('rows', rows);
  fixture.componentRef.setInput('label', 'Em quem');
  const picked: string[] = [];
  fixture.componentInstance.pick.subscribe((id) => picked.push(id));
  fixture.detectChanges();
  const el = fixture.nativeElement as HTMLElement;
  const described = (n: Element) =>
    el.querySelector(`[id="${n.getAttribute('aria-describedby')}"]`);
  const gavels = () =>
    Array.from(el.querySelectorAll('mat-icon')).filter((i) => text(i) === 'gavel');
  return { el, picked, described, gavels };
}

describe('ResourcePick: a card out of the rules', () => {
  it('can be picked, has the gavel and its reason, under the sentence of the list', () => {
    const { el, picked, described } = mount([card({ warn: 'Cobertura total' })]);
    const input = el.querySelector('input')!;
    expect(input.disabled).toBe(false);
    expect(text(described(input))).toBe('gavelCobertura total');
    expect(text(described(el.querySelector('fieldset')!))).toContain('Fora da regra:');
    input.click();
    expect(picked).toEqual(['g']);
  });

  it('draws no gavel and no sentence within the rules', () => {
    const { el, gavels } = mount([card()]);
    expect(el.querySelector('input')!.disabled).toBe(false);
    expect(gavels()).toEqual([]);
    expect(text(el)).not.toContain('Fora da regra');
  });

  it("is off with the reason written for a player's blocked card", () => {
    const { el, gavels } = mount([card({ blocked: 'Cobertura total: não dá para mirar' })]);
    expect(el.querySelector('input')!.disabled).toBe(true);
    expect(text(el)).toContain('blockCobertura total: não dá para mirar');
    expect(gavels()).toEqual([]);
    expect(text(el)).not.toContain('Fora da regra');
  });
});
