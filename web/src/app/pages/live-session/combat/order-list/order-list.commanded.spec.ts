// The master's "Ordem" with a creature that acts with its owner's bonus action (#874).
import { TestBed } from '@angular/core/testing';

import { nadia, canhao, fight, goblin } from '../../../../core/combat/commanded-testing';
import { OrderList } from './order-list';

const text = (el: Element | null) => el?.textContent?.replace(/\s+/g, ' ').trim() ?? '';

function render(e: ReturnType<typeof fight>) {
  const fixture = TestBed.createComponent(OrderList);
  fixture.componentRef.setInput('encounter', e);
  fixture.detectChanges();
  return fixture;
}

const mount = (e: ReturnType<typeof fight>): HTMLElement => render(e).nativeElement as HTMLElement;

describe('OrderList: a commanded creature', () => {
  const list = () => [nadia(), canhao({ hitPointsCurrent: 25, hitPointsMax: 25 }), goblin()];

  it('stands under its owner in one item, with its line and its hit points, and opens', () => {
    const fixture = render(fight(list()));
    const el = fixture.nativeElement as HTMLElement;
    const pair = el.querySelector('.pair')!;
    expect(pair.classList).toContain('pair--turn');
    expect(pair.querySelector('ol')!.getAttribute('aria-label')).toBe('Nádia e Canhão');
    const row = pair.querySelector('[data-combatant="c"]')!;
    expect(text(row.querySelector('.row__lead'))).toBe('Age com a ação bônus de Nádia');
    expect(text(row.querySelector('.row__hp'))).toContain('25/25');
    const head = row.querySelector<HTMLButtonElement>('.row__head')!;
    expect(head.getAttribute('aria-expanded')).toBe('false');
    head.click();
    fixture.detectChanges();
    expect(head.getAttribute('aria-expanded')).toBe('true');
  });

  it('never asks for its initiative, in the row or in the words read aloud', () => {
    const fixture = render(fight(list()));
    const el = fixture.nativeElement as HTMLElement;
    const row = el.querySelector('[data-combatant="c"]')!;
    row.querySelector<HTMLButtonElement>('.row__head')!.click();
    fixture.detectChanges();
    expect(text(row)).not.toContain('Falta a iniciativa');
    expect(row.querySelector('app-initiative-buttons')).toBeNull();
  });

  it("says 'quem comanda' to the master when the owner is gone", () => {
    const el = mount(fight([canhao(), goblin()]));
    expect(el.querySelector('.pair')).toBeNull();
    expect(text(el.querySelector('[data-combatant="c"] .row__lead'))).toBe(
      'Age com a ação bônus de quem comanda',
    );
  });

  it("keeps the eye beside the owner's spell while the creature stays under it", () => {
    const owner = nadia({
      concentrating: true,
      concentrationSpell: 'spell:bless',
      concentrationSpellNamePt: 'Bênção',
      concentrationNameSeen: false,
    });
    const fixture = render(fight([owner, canhao(), goblin()]));
    const el = fixture.nativeElement as HTMLElement;
    const ids = [...el.querySelectorAll('.pair [data-combatant]')].map((r) =>
      r.getAttribute('data-combatant'),
    );
    expect(ids).toEqual([owner.id, 'c']);
    const row = el.querySelector(`.pair [data-combatant="${owner.id}"]`)!;
    row.querySelector<HTMLButtonElement>('.row__head')!.click();
    fixture.detectChanges();
    expect(row.querySelector('.eye')?.getAttribute('aria-label')).toBe(
      'Mostrar Bênção aos jogadores',
    );
  });
});
