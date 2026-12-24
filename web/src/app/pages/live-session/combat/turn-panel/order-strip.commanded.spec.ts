// The strip with a creature that acts with its owner's bonus action (#874).
import { TestBed } from '@angular/core/testing';

import { canhao, fight, goblin } from '../../../../core/combat/commanded-testing';
import { OrderStrip } from './order-strip';

const text = (el: Element | null) => el?.textContent?.replace(/\s+/g, ' ').trim() ?? '';

function chips(e: ReturnType<typeof fight>): HTMLElement[] {
  const fixture = TestBed.createComponent(OrderStrip);
  fixture.componentRef.setInput('encounter', e);
  fixture.detectChanges();
  return Array.from((fixture.nativeElement as HTMLElement).querySelectorAll<HTMLElement>('.chip'));
}

describe('OrderStrip: a commanded creature', () => {
  it("is a dashed chip after its owner's, with its owner and a word of state", () => {
    const [, cannon] = chips(fight());
    expect(cannon.classList).toContain('chip--commanded');
    expect(text(cannon)).toContain('Com Nádia');
    expect(text(cannon)).toContain('Canhão');
    expect(text(cannon)).toContain('Ferido');
  });

  it('is a plain chip when its owner is not in the list', () => {
    const [cannon] = chips(fight([canhao(), goblin()]));
    expect(cannon.classList).not.toContain('chip--commanded');
    expect(text(cannon)).not.toContain('Com ');
  });

  it("is one list item with its owner's chip, the two named", () => {
    const [owner, cannon] = chips(fight());
    const item = cannon.closest('ol')!;
    expect(item.getAttribute('aria-label')).toBe('Nádia e Canhão');
    expect(owner.closest('ol')).toBe(item);
    expect(item.closest('li')).not.toBeNull();
    expect(item.querySelectorAll(':scope > li')).toHaveLength(2);
  });
});
