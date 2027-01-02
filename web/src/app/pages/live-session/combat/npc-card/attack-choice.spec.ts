import { create } from '@bufbuild/protobuf';
import { TestBed } from '@angular/core/testing';

import { type Attack, AttackKind, AttackSchema } from '../../../../../gen/meurpg/rules/v1/rules_pb';
import { AttackChoice } from './attack-choice';

const sword = (key: string, namePt: string) =>
  create(AttackSchema, {
    key,
    namePt,
    attackBonus: 4,
    damage: '1d8+2',
    damageTypePt: 'cortante',
    rangeFt: 5,
  });

function render(attacks: Attack[], selected = attacks[0].key) {
  TestBed.resetTestingModule();
  const fixture = TestBed.createComponent(AttackChoice);
  fixture.componentRef.setInput('attacks', attacks);
  fixture.componentRef.setInput('selected', selected);
  const picked: string[] = [];
  fixture.componentInstance.pick.subscribe((k) => picked.push(k));
  fixture.detectChanges();
  const el = fixture.nativeElement as HTMLElement;
  const text = (s: string) =>
    Array.from(el.querySelectorAll(s)).map((n) => n.textContent!.replace(/\u00a0/g, ' ').trim());
  return { el, text, picked };
}

describe('AttackChoice', () => {
  it('lists up to three attacks as named radios, each with its bonus and dice', () => {
    const t = render([sword('a', 'Espada longa'), sword('b', 'Cimitarra')]);
    expect(t.el.querySelector('[role="radiogroup"]')!.getAttribute('aria-label')).toBe('Ataque');
    expect(t.text('.atk__name')).toEqual(['Espada longa +4', 'Cimitarra +4']);
    expect(t.text('.atk__detail')[0]).toBe('1d8 + 2 cortante · corpo a corpo, 1,5 m');
    const radios = t.el.querySelectorAll<HTMLInputElement>('input[type="radio"]');
    expect(Array.from(radios).map((r) => r.checked)).toEqual([true, false]);
    radios[1].click();
    expect(t.picked).toEqual(['b']);
  });

  it("calls a spell's cantrip a cantrip, and not a stat block's spell attack (#1814)", () => {
    const spellAttack = (key: string) => ({ ...sword(key, 'Toque'), kind: AttackKind.SPELL });
    const t = render([
      spellAttack('monster:lamia#intoxicating-touch'),
      spellAttack('spell:fire-bolt'),
    ]);
    expect(t.text('.atk__detail').map((d) => d.startsWith('Truque'))).toEqual([false, true]);
  });

  it('says a flat damage and no damage in the row', () => {
    const rat = create(AttackSchema, {
      key: 'r',
      namePt: 'Mordida',
      damage: '1',
      damageTypePt: 'perfurante',
      rangeFt: 5,
    });
    const web = create(AttackSchema, { key: 'w', namePt: 'Teia', attackBonus: 5, rangeFt: 30 });
    const t = render([rat, web]);
    expect(t.text('.atk__detail')).toEqual([
      '1 perfurante · corpo a corpo, 1,5 m',
      'sem dano · alcance 9 m',
    ]);
  });

  it('turns four attacks into chips, with one line for the chosen one', () => {
    const four = ['a', 'b', 'c', 'd'].map((k) => sword(k, `Lâmina ${k}`));
    const t = render(four, 'b');
    expect(t.el.querySelector('input[type="radio"]')).toBeNull();
    const chips = Array.from(t.el.querySelectorAll<HTMLButtonElement>('[role="radio"]'));
    expect(chips.map((c) => c.textContent!.replace('check', '').trim())).toEqual([
      'Lâmina a +4',
      'Lâmina b +4',
      'Lâmina c +4',
      'Lâmina d +4',
    ]);
    expect(chips[1].getAttribute('aria-checked')).toBe('true');
    const line = t.el.querySelector('.atks__line')!;
    expect(line.getAttribute('role')).toBe('status');
    expect(line.textContent!.replace(/\u00a0/g, ' ').trim()).toBe(
      '1d8 + 2 cortante · corpo a corpo, 1,5 m',
    );
    expect(t.el.querySelector('[role="radiogroup"]')!.getAttribute('aria-describedby')).toBe(
      line.id,
    );
    chips[3].click();
    expect(t.picked).toEqual(['d']);
  });
});
