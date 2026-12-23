import { TestBed } from '@angular/core/testing';

import type { CastTargetRow, Dealt, TargetRule } from '../../../../core/combat/cast-flow';
import { CastTargets } from './cast-targets';

const row = (id: string): CastTargetRow => ({
  id,
  label: id,
  sub: '',
  blocked: '',
  cover: '',
  coverMark: null,
});

function mount(rule: TargetRule, chosen: string[], dealt: Dealt = new Map(), total = 0) {
  const fixture = TestBed.createComponent(CastTargets);
  fixture.componentRef.setInput('rows', [row('a'), row('b')]);
  fixture.componentRef.setInput('rule', rule);
  fixture.componentRef.setInput('chosen', chosen);
  fixture.componentRef.setInput('dealt', dealt);
  fixture.componentRef.setInput('total', total);
  fixture.detectChanges();
  return fixture.nativeElement as HTMLElement;
}

const expectLine = (el: HTMLElement, picker: string, most: number) => {
  const line = el.querySelector('app-over-limit') as HTMLElement;
  expect(line.querySelector('[role="status"]')?.textContent).toContain(
    `Alvos demais para este espaço: no máximo ${most}`,
  );
  expect(el.querySelector(picker)?.getAttribute('aria-describedby')).toContain(line.id);
};

describe('CastTargets: past the number of the slot', () => {
  const growing: TargetRule = { kind: 'multi', max: 1, min: 1, cap: 10 };

  it('lets a second target be ticked and says it under the list', () => {
    expectLine(mount(growing, ['a', 'b']), '.targets', 1);
  });

  it('ticks a box for one target of a spell that grows, with the caption of one', () => {
    const el = mount(growing, ['a']);
    expect((el.querySelector('input') as HTMLInputElement).type).toBe('checkbox');
    expect((el.querySelectorAll('input')[1] as HTMLInputElement).disabled).toBe(false);
    expect(el.querySelector('.cap')?.textContent).toContain('Escolha o alvo');
    expect(el.querySelector('app-over-limit [role="status"]')).toBeNull();
  });

  it('says it for rays past the number', () => {
    const rays: TargetRule = { kind: 'darts', max: 3, min: 1, cap: 10, rays: true };
    expectLine(mount(rays, [], new Map([['a', 4]]), 3), '.darts', 3);
  });

  it('leaves the line to the sheet when it draws it at the foot, and stays tied to it', () => {
    const fixture = TestBed.createComponent(CastTargets);
    fixture.componentRef.setInput('rows', [row('a'), row('b')]);
    fixture.componentRef.setInput('rule', growing);
    fixture.componentRef.setInput('chosen', ['a', 'b']);
    fixture.componentRef.setInput('footLine', 'foot-line');
    fixture.detectChanges();
    const el = fixture.nativeElement as HTMLElement;
    expect(el.querySelector('app-over-limit')).toBeNull();
    expect(el.querySelector('.targets')?.getAttribute('aria-describedby')).toContain('foot-line');
  });

  it('says nothing where there is no number', () => {
    const el = mount({ kind: 'multi', max: 10, min: 0 }, ['a', 'b']);
    expect(el.querySelector('app-over-limit [role="status"]')).toBeNull();
    expect(el.querySelector('.targets')?.getAttribute('aria-describedby')).toBeNull();
  });
});
