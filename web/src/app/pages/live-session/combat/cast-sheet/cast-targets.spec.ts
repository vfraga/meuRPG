import { ChangeDetectionStrategy, Component, signal } from '@angular/core';
import { TestBed } from '@angular/core/testing';
import { create } from '@bufbuild/protobuf';

import { TargetInReachSchema } from '../../../../../gen/meurpg/play/v1/combat_pb';

import {
  castTargetRows,
  type CastTargetRow,
  type Dealt,
  type TargetRule,
} from '../../../../core/combat/cast-flow';
import type { ReachAsk } from '../../../../core/combat/reach-mark';
import { combatant } from '../../../../core/combat/combat-testing';
import { CastTargets } from './cast-targets';

const row = (id: string, label: string, blocked = ''): CastTargetRow => ({
  id,
  label,
  sub: '',
  blocked,
  cover: '',
  coverMark: null,
});

@Component({
  changeDetection: ChangeDetectionStrategy.OnPush,
  imports: [CastTargets],
  template: `<app-cast-targets
    [rows]="rows"
    [rule]="rule"
    [dealt]="dealt()"
    [total]="3"
    (deal)="deals.push($event)"
  />`,
})
class Host {
  readonly rows = [row('a', 'Alfa'), row('b', 'Beta', 'Longe demais')];
  readonly rule: TargetRule = { kind: 'darts', max: 3, min: 1 };
  readonly dealt = signal<Dealt>(new Map());
  readonly deals: { id: string; delta: 1 | -1 }[] = [];
}

describe('CastTargets: the dart steppers', () => {
  function mount(dealt: Dealt = new Map()) {
    const fixture = TestBed.createComponent(Host);
    fixture.componentInstance.dealt.set(dealt);
    fixture.detectChanges();
    const el = fixture.nativeElement as HTMLElement;
    const button = (label: string) =>
      el.querySelector(`button[aria-label="${label}"]`) as HTMLButtonElement;
    return { fixture, host: fixture.componentInstance, button };
  }

  it('keeps the "+" focusable at the last dart: aria-disabled, not natively disabled, and it places nothing', () => {
    const { fixture, host, button } = mount(new Map([['a', 3]]));
    const plus = button('Pôr um dardo em Alfa');
    expect(plus.disabled).toBe(false);
    expect(plus.getAttribute('aria-disabled')).toBe('true');
    plus.focus();
    plus.click();
    fixture.detectChanges();
    expect(host.deals).toEqual([]);
    expect(document.activeElement).toBe(plus);
  });

  it('keeps the "−" focusable at no dart, and takes nothing', () => {
    const { host, button } = mount();
    const minus = button('Tirar um dardo de Alfa');
    expect(minus.disabled).toBe(false);
    expect(minus.getAttribute('aria-disabled')).toBe('true');
    minus.click();
    expect(host.deals).toEqual([]);
  });

  it('places and takes darts while they can', () => {
    const { host, button, fixture } = mount(new Map([['a', 1]]));
    expect(button('Pôr um dardo em Alfa').getAttribute('aria-disabled')).toBeNull();
    expect(button('Tirar um dardo de Alfa').getAttribute('aria-disabled')).toBeNull();
    button('Pôr um dardo em Alfa').click();
    button('Tirar um dardo de Alfa').click();
    fixture.detectChanges();
    expect(host.deals).toEqual([
      { id: 'a', delta: 1 },
      { id: 'a', delta: -1 },
    ]);
  });

  it('leaves the buttons of a creature that cannot be reached natively disabled: they never change by themselves', () => {
    const { button } = mount();
    expect(button('Pôr um dardo em Beta').disabled).toBe(true);
    expect(button('Tirar um dardo de Beta').disabled).toBe(true);
  });
});

@Component({
  changeDetection: ChangeDetectionStrategy.OnPush,
  imports: [CastTargets],
  template: `<app-cast-targets
    [rows]="rows"
    [rule]="rule"
    [chosen]="chosen()"
    [reachAsk]="ask()"
    [distant]="distant()"
    [reachRows]="reachRows"
    [beyond]="beyond()"
    (mark)="marks.push($event)"
  />`,
})
class ReachHost {
  readonly rows = [row('a', 'Alfa'), row('b', 'Beta'), row('c', 'Gama (você)')];
  readonly rule: TargetRule = { kind: 'multi', max: 3, min: 1 };
  readonly chosen = signal<string[]>(['a', 'c']);
  readonly ask = signal<ReachAsk>('ranged');
  readonly beyond = signal<string[]>([]);
  readonly distant = signal(false);
  readonly reachRows = new Set(['a', 'b']);
  readonly marks: { id: string; beyond: boolean }[] = [];
}

/** The words of a chip: its check icon is a ligature, read as text. */
const words = (e: Element) => (e.textContent ?? '').trim().replace(/^check/, '');

describe('CastTargets: the mark "beyond reach" without a map (#1475)', () => {
  function mount() {
    const fixture = TestBed.createComponent(ReachHost);
    fixture.detectChanges();
    const el = fixture.nativeElement as HTMLElement;
    return { fixture, host: fixture.componentInstance, el };
  }

  it('offers "ao alcance" and "além do alcance" in a group of its own for each target chosen that gets the mark', () => {
    const { el } = mount();
    const groups = Array.from(
      el.querySelectorAll('[role="radiogroup"][aria-label^="Distância de"]'),
    );
    expect(groups.map((g) => g.getAttribute('aria-label'))).toEqual(['Distância de Alfa']);
    const radios = Array.from(groups[0].querySelectorAll('[role="radio"]'));
    expect(radios.map((r) => words(r))).toEqual(['Ao alcance', 'Além do alcance']);
    expect(radios.map((r) => r.getAttribute('aria-checked'))).toEqual(['true', 'false']);
  });

  it('says "a mais de 1,5 m" for a touch spell, and tells which target was marked', () => {
    const { fixture, host, el } = mount();
    host.ask.set('touch');
    fixture.detectChanges();
    const beyond = el.querySelectorAll<HTMLElement>(
      '[aria-label="Distância de Alfa"] [role="radio"]',
    )[1];
    expect(words(beyond)).toBe('A mais de 1,5 m');
    beyond.click();
    expect(host.marks).toEqual([{ id: 'a', beyond: true }]);
  });

  it('says "a mais de 9 m" for a touch spell made Distant (#1475)', () => {
    const { fixture, host, el } = mount();
    host.ask.set('touch');
    host.distant.set(true);
    fixture.detectChanges();
    const beyond = el.querySelectorAll<HTMLElement>(
      '[aria-label="Distância de Alfa"] [role="radio"]',
    )[1];
    expect(words(beyond)).toBe('A mais de 9 m');
  });

  it('asks nothing when the spell does not ask', () => {
    const { fixture, host, el } = mount();
    host.ask.set(null);
    fixture.detectChanges();
    expect(el.querySelector('[aria-label^="Distância de"]')).toBeNull();
  });
});

describe("CastTargets: the master's rows out of the rules", () => {
  const near = create(TargetInReachSchema, { combatantId: 's', label: 'Sombra' });
  const far = create(TargetInReachSchema, { combatantId: 'w', label: 'Wight', tooFar: true });

  function mount(targets: (typeof near)[], master: boolean, rule: TargetRule) {
    const fixture = TestBed.createComponent(CastTargets);
    fixture.componentRef.setInput('rows', castTargetRows(targets, 'me', 30, false, master));
    fixture.componentRef.setInput('rule', rule);
    fixture.componentRef.setInput('total', 3);
    fixture.detectChanges();
    return fixture.nativeElement as HTMLElement;
  }
  const described = (el: HTMLElement, n: Element) =>
    el.querySelector(`[id="${n.getAttribute('aria-describedby')}"]`);
  const text = (n: Element | null | undefined) =>
    (n?.textContent ?? '').replace(/\s+/g, ' ').trim();
  const gavels = (el: HTMLElement) =>
    Array.from(el.querySelectorAll('mat-icon')).filter((i) => text(i) === 'gavel');
  const MULTI: TargetRule = { kind: 'multi', max: 3, min: 1 };
  const DARTS: TargetRule = { kind: 'darts', max: 3, min: 1 };

  it('keeps the far target pickable, with the gavel, its reason and the sentence', () => {
    const el = mount([near, far], true, MULTI);
    const input = el.querySelectorAll('input')[1];
    expect(input.disabled).toBe(false);
    expect(text(described(el, input))).toContain('gavelLonge demais: alcance de 9');
    expect(text(described(el, el.querySelector('[role="group"]')!))).toContain('Fora da regra:');
  });

  it('keeps the darts steppers of a far target on, described by the reason, under the sentence', () => {
    const el = mount([far], true, DARTS);
    const plus = el.querySelector<HTMLButtonElement>('button[aria-label="Pôr um dardo em Wight"]')!;
    expect(plus.disabled).toBe(false);
    expect(text(described(el, plus))).toContain('gavelLonge demais');
    expect(text(described(el, el.querySelector('ul')!))).toContain('Fora da regra:');
  });

  it('draws no gavel and no sentence for the master in legal play', () => {
    const el = mount([near], true, MULTI);
    expect(el.querySelector('input')!.disabled).toBe(false);
    expect(gavels(el)).toEqual([]);
    expect(text(el)).not.toContain('Fora da regra');
  });

  it("leaves a player's far target off, with today's words", () => {
    const el = mount([near, far], false, MULTI);
    expect(el.querySelectorAll('input')[1].disabled).toBe(true);
    expect(text(el)).toContain('blockLonge demais: alcance de 9');
    expect(gavels(el)).toEqual([]);
    expect(text(el)).not.toContain('Fora da regra');
  });
});

describe('CastTargets: a squeezed target (#973)', () => {
  it('says "Espremido" on the row of the creature that squeezes, and on no other', () => {
    const fixture = TestBed.createComponent(CastTargets);
    fixture.componentRef.setInput('rows', [row('a', 'Alfa'), row('b', 'Beta')]);
    fixture.componentRef.setInput('rule', { kind: 'single', max: 1, min: 1 });
    fixture.componentRef.setInput('combatants', [
      combatant({
        id: 'b',
        label: 'Beta',
        effectLabels: [{ effectId: 'squeezed', textPt: 'Espremido' }] as never,
      }),
    ]);
    fixture.detectChanges();
    const labels = Array.from(
      (fixture.nativeElement as HTMLElement).querySelectorAll('label.target'),
    );
    expect(labels.map((l) => !!l.querySelector('.squeezed'))).toEqual([false, true]);
  });
});

describe("CastTargets: the caster's own side", () => {
  it('heads it, and marks each of its rows with the handshake, said in words', () => {
    const fixture = TestBed.createComponent(CastTargets);
    fixture.componentRef.setInput('rows', [
      row('a', 'Goblin 1'),
      { ...row('b', 'Brisa'), head: 'Do seu lado', ofSide: 'do seu lado' },
    ]);
    fixture.componentRef.setInput('rule', { kind: 'single', max: 1, min: 1 });
    fixture.detectChanges();
    const el = fixture.nativeElement as HTMLElement;
    expect(el.querySelectorAll('.side').length).toBe(1);
    expect(el.querySelector('.side')!.textContent).toContain('Do seu lado');
    const labels = [...el.querySelectorAll('label.target')].map((l) => l.textContent);
    expect(labels[1]).toContain('do seu lado');
    expect(labels[1]).toContain('handshake');
    expect(labels[0]).not.toContain('handshake');
  });
});
