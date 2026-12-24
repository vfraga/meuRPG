import { TestBed } from '@angular/core/testing';

import { flat } from '../../../../core/creatures/creatures-testing';
import { CommandedRows } from './commanded-rows';

describe("the row of a commanded creature on its owner's tab (#874)", () => {
  function setup(row: { off: boolean; reason: string }) {
    const fixture = TestBed.createComponent(CommandedRows);
    const detail = 'Anda e ataca com a sua ação bônus.';
    fixture.componentRef.setInput('rows', [{ tabId: 'c', name: 'Canhão', detail, ...row }]);
    const opened: string[] = [];
    fixture.componentInstance.openTab.subscribe((id) => opened.push(id));
    fixture.detectChanges();
    const found = (fixture.nativeElement as HTMLElement).querySelector('app-action-row')!;
    return { fixture, found, opened };
  }

  it('spends the Bônus and only opens the tab', () => {
    const { found, opened } = setup({ off: false, reason: '' });
    expect(flat(found)).toContain('Bônus');
    expect(flat(found)).toContain('Anda e ataca com a sua ação bônus.');
    const button = found.querySelector('button')!;
    expect(button.getAttribute('aria-label')).toBe('Abrir a aba do Canhão');
    expect(flat(button)).toContain('Abrir');
    button.click();
    expect(opened).toEqual(['c']);
  });

  it("is dashed with the reason in the block's cases", () => {
    const { found, opened } = setup({ off: true, reason: 'Ação bônus já usada' });
    expect(flat(found)).toContain('Ação bônus já usada');
    const button = found.querySelector('button')!;
    expect(button.getAttribute('aria-disabled')).toBe('true');
    button.click();
    expect(opened).toEqual([]);
  });
});
