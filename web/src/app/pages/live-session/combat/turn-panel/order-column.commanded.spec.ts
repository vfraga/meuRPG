// "Ordem" with a creature that acts with its owner's bonus action (#874).
import { TestBed } from '@angular/core/testing';

import { nadia, canhao, fight, goblin } from '../../../../core/combat/commanded-testing';
import { OrderColumn } from './order-column';

const text = (el: Element | null) => el?.textContent?.replace(/\s+/g, ' ').trim() ?? '';

function mount(e: ReturnType<typeof fight>): HTMLElement {
  const fixture = TestBed.createComponent(OrderColumn);
  fixture.componentRef.setInput('encounter', e);
  fixture.detectChanges();
  return fixture.nativeElement as HTMLElement;
}

describe('OrderColumn: a commanded creature', () => {
  it('puts it under its owner in one item, with no number and a word of state', () => {
    const el = mount(fight());
    const pair = el.querySelector('.pair')!;
    expect(pair.classList).toContain('pair--turn');
    const rows = Array.from(pair.querySelectorAll('.row'), text);
    expect(rows).toHaveLength(2);
    expect(rows[1]).toContain('Canhão');
    expect(rows[1]).toContain('Age com a ação bônus de Nádia');
    expect(rows[1]).toContain('Ferido');
    expect(pair.querySelectorAll('.row__n')).toHaveLength(1);
    expect(text(el.querySelectorAll('.row__n')[1])).toBe('2');
    expect(pair.querySelector('ol')!.getAttribute('aria-label')).toBe('Nádia e Canhão');
  });

  it('gives its owner the numbers', () => {
    const own = canhao({ controlledByMe: true, hitPointsCurrent: 25, hitPointsMax: 25 });
    const el = mount(fight([nadia({ mine: true }), own, goblin()]));
    expect(text(el.querySelectorAll('.row')[1])).toContain('25 de 25 PV');
  });

  it('is a plain row for a player who does not see its owner', () => {
    const el = mount(fight([canhao(), goblin()]));
    expect(el.querySelector('.pair')).toBeNull();
    expect(text(el.querySelector('.row'))).not.toContain('Age com');
  });
});
