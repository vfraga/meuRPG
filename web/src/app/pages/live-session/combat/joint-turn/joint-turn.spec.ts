import { TestBed } from '@angular/core/testing';

import { CombatantKind } from '../../../../../gen/meurpg/play/v1/combat_pb';
import { combatant, encounter } from '../../../../core/combat/combat-testing';
import { EndPart } from './end-part';
import { JointCard } from './joint-card';
import { JointOthers } from './joint-others';

const P = CombatantKind.PLAYER;
const brisa = combatant({ id: 'b', label: 'Brisa', kind: P, initiative: 19, actionUsed: false });
const toren = combatant({
  id: 't',
  label: 'Toren',
  kind: P,
  initiative: 19,
  mine: true,
  actionUsed: true,
  turnPartEnded: true,
});
const joint = encounter({
  combatants: [brisa, toren],
  turnGroupIds: ['b', 't'],
  currentCombatantId: 'b',
});

describe("JointCard (the master's)", () => {
  it('has a block per member, a button only for who still acts, and says who is missing', () => {
    const fixture = TestBed.createComponent(JointCard);
    fixture.componentRef.setInput('encounter', joint);
    const ended: string[] = [];
    fixture.componentInstance.endPart.subscribe((id) => ended.push(id));
    fixture.detectChanges();
    const el = fixture.nativeElement as HTMLElement;
    expect(el.querySelector('h2')?.textContent).toBe('Turno conjunto: Brisa e Toren');
    expect(el.textContent).toContain(
      'Falta a Brisa. O turno passa quando ela encerrar a parte dela.',
    );
    expect(el.querySelectorAll('.member')).toHaveLength(2);
    expect(el.textContent).toContain('Ainda age');
    expect(el.textContent).toContain('Encerrou');
    const buttons = Array.from(el.querySelectorAll('button'));
    expect(buttons.map((b) => b.textContent?.trim())).toEqual(['Encerrar a parte da Brisa']);
    buttons[0].click();
    expect(ended).toEqual(['b']);
  });

  it("says each member's armor class under a floor", () => {
    const fixture = TestBed.createComponent(JointCard);
    const floored = combatant({
      id: 'b',
      label: 'Brisa',
      kind: P,
      armorClass: 12,
      armorClassMin: 16,
    });
    fixture.componentRef.setInput(
      'encounter',
      encounter({
        combatants: [floored, toren],
        turnGroupIds: ['b', 't'],
        currentCombatantId: 'b',
      }),
    );
    fixture.detectChanges();
    const text = (fixture.nativeElement as HTMLElement).textContent ?? '';
    expect(text).toContain('CA 16');
    expect(text).not.toContain('CA 12');
  });

  it('shows nothing for a turn of one, and says who has the turn when the group is over', () => {
    const fixture = TestBed.createComponent(JointCard);
    fixture.componentRef.setInput('encounter', joint);
    fixture.detectChanges();
    const alone = encounter({
      combatants: [combatant({ id: 'c', label: 'Capitão Goblin' })],
      turnGroupIds: ['c'],
      currentCombatantId: 'c',
    });
    fixture.componentRef.setInput('encounter', alone);
    fixture.detectChanges();
    const el = fixture.nativeElement as HTMLElement;
    expect(el.querySelector('.member')).toBeNull();
    expect(el.querySelector('[role="status"]')?.textContent).toBe(
      'A vez passou para Capitão Goblin',
    );
  });

  it('drops "A vez passou para" once the turn it announced is over', () => {
    const fixture = TestBed.createComponent(JointCard);
    fixture.componentRef.setInput('encounter', joint);
    fixture.detectChanges();
    const turnOf = (id: string, label: string, round: number) =>
      encounter({
        round,
        combatants: [combatant({ id, label })],
        turnGroupIds: [id],
        currentCombatantId: id,
      });
    fixture.componentRef.setInput('encounter', turnOf('c', 'Capitão Goblin', 1));
    fixture.detectChanges();
    const el = fixture.nativeElement as HTMLElement;
    expect(el.querySelector('[role="status"]')?.textContent).toContain('A vez passou para');
    fixture.componentRef.setInput('encounter', turnOf('d', 'Brisa', 1));
    fixture.detectChanges();
    expect(el.querySelector('[role="status"]')?.textContent).toBe('');
  });
});

describe('JointCard: the part of the member the master acts for', () => {
  const two = encounter({
    combatants: [brisa, combatant({ id: 'p', label: 'Pensantus', kind: P, initiative: 19 })],
    turnGroupIds: ['b', 'p'],
    currentCombatantId: 'p',
  });
  const end = 'Encerrar a parte do Pensantus';

  function card(words: string, settling = false) {
    const fixture = TestBed.createComponent(JointCard);
    fixture.componentRef.setInput('encounter', two);
    fixture.componentRef.setInput('actingId', 'p');
    fixture.componentRef.setInput('actingStillToMake', words);
    fixture.componentRef.setInput('actingSettling', settling);
    const ended: string[] = [];
    fixture.componentInstance.endPart.subscribe((id) => ended.push(id));
    fixture.detectChanges();
    const el = fixture.nativeElement as HTMLElement;
    const press = (label: string, within: Element = el) => {
      [...within.querySelectorAll('button')]
        .find((b) => b.textContent!.replace('flag', '').trim() === label)!
        .click();
      fixture.detectChanges();
    };
    return { fixture, el, ended, press };
  }
  const dialog = (el: HTMLElement) => el.querySelector('[role="alertdialog"]');

  it.each(['Ainda falta 1 raio de Rajada Mística.', 'Ainda faltam 2 golpes de Rajada de Golpes.'])(
    'asks first, with what is still to make: %s',
    (words) => {
      const { el, ended, press } = card(words);
      press(end);
      expect(ended).toEqual([]);
      const ask = dialog(el)!;
      expect(ask.querySelector('h3')?.textContent).toBe(`${end}?`);
      const text = ask.textContent!.replace(/\s+/g, ' ');
      expect(text).toContain(words);
      expect(text).toContain('Não dá para reabrir esta parte depois.');
      press(end, ask);
      expect(ended).toEqual(['p']);
    },
  );

  it("ends the other member's part at once, as today", () => {
    const { el, ended, press } = card('Ainda falta 1 raio de Rajada Mística.');
    press('Encerrar a parte da Brisa');
    expect(dialog(el)).toBeNull();
    expect(ended).toEqual(['b']);
  });

  it('ends at once when there is nothing to make', () => {
    const { el, ended, press } = card('');
    press(end);
    expect(dialog(el)).toBeNull();
    expect(ended).toEqual(['p']);
  });

  it.each(['', 'Ainda falta 1 raio de Rajada Mística.'])(
    'ends no part on options that are being read again (%#)',
    (words) => {
      const { el, ended, press } = card(words, true);
      press(end);
      const ask = dialog(el);
      if (ask) {
        press(end, ask);
      }
      expect(ended).toEqual([]);
      press('Encerrar a parte da Brisa');
      expect(ended).toEqual(['b']);
    },
  );
});

describe("JointOthers (the player's)", () => {
  it('says what the others still have, in words, and a summary after the own part ended', () => {
    const fixture = TestBed.createComponent(JointOthers);
    fixture.componentRef.setInput('encounter', joint);
    fixture.componentRef.setInput('mode', 'others');
    fixture.detectChanges();
    const el = fixture.nativeElement as HTMLElement;
    expect(el.querySelector('h2')?.textContent).toBe('O que a Brisa ainda tem');
    expect(el.textContent).toContain('Ainda age');
    fixture.componentRef.setInput('mode', 'summary');
    fixture.detectChanges();
    expect(el.querySelector('h2')?.textContent).toBe('Neste turno conjunto');
    expect(el.textContent).toContain('Toren');
    expect(el.textContent).toContain('(você)');
    expect(el.textContent).toContain('Já usou');
  });

  it('shows only who ended for a player outside the group', () => {
    const fixture = TestBed.createComponent(JointOthers);
    fixture.componentRef.setInput('encounter', joint);
    fixture.componentRef.setInput('mode', 'outside');
    fixture.detectChanges();
    const el = fixture.nativeElement as HTMLElement;
    expect(el.querySelector('h2')?.textContent).toBe('Quem já encerrou');
    expect(el.textContent).not.toContain('Ainda tem');
  });
});

describe('EndPart', () => {
  it('asks first with "Voltar" focused, and ends the part only on the second button', () => {
    const fixture = TestBed.createComponent(EndPart);
    fixture.componentRef.setInput('left', 'Ação e 9 m · 6 quadrados');
    const ended: number[] = [];
    fixture.componentInstance.endPart.subscribe(() => ended.push(1));
    fixture.detectChanges();
    const el = fixture.nativeElement as HTMLElement;
    el.querySelector('button')!.click();
    fixture.detectChanges();
    expect(ended).toEqual([]);
    expect(el.querySelector('h3')?.textContent).toBe('Encerrar a sua parte?');
    expect(el.textContent).toContain('Ainda sobram Ação e 9 m · 6 quadrados.');
    const [back, go] = Array.from(el.querySelectorAll('button'));
    expect(back.textContent?.trim()).toBe('Voltar');
    go.click();
    expect(ended).toEqual([1]);
  });
});

describe('EndPart: a tap while the options are read again', () => {
  function settlingPart() {
    const fixture = TestBed.createComponent(EndPart);
    const ended: number[] = [];
    const asked: boolean[] = [];
    fixture.componentInstance.endPart.subscribe(() => ended.push(1));
    fixture.componentInstance.asked.subscribe((open) => asked.push(open));
    fixture.componentRef.setInput('settling', true);
    fixture.detectChanges();
    (fixture.nativeElement as HTMLElement).querySelector('button')!.click();
    TestBed.tick();
    return { fixture, ended, asked };
  }

  it('asks once they are fresh, and ends nothing by itself', () => {
    const { fixture, ended, asked } = settlingPart();
    expect(asked).toEqual([]);
    fixture.componentRef.setInput('settling', false);
    TestBed.tick();
    expect(asked).toEqual([true]);
    expect(ended).toEqual([]);
  });

  it('drops the kept tap with the component', () => {
    const { fixture, ended, asked } = settlingPart();
    fixture.destroy();
    TestBed.tick();
    expect(asked).toEqual([]);
    expect(ended).toEqual([]);
  });
});

describe('EndPart: the attacks of the action still to make', () => {
  function question(inputs: Record<string, unknown>) {
    const fixture = TestBed.createComponent(EndPart);
    fixture.componentRef.setInput('left', '9 m · 6 quadrados');
    for (const [name, value] of Object.entries(inputs)) {
      fixture.componentRef.setInput(name, value);
    }
    fixture.detectChanges();
    const el = fixture.nativeElement as HTMLElement;
    el.querySelector('button')!.click();
    fixture.detectChanges();
    return el.querySelector('.ask__text')!.textContent!.replace(/\s+/g, ' ').trim();
  }
  const spent = { actionUsed: true, bonusActionUsed: false };
  const rest = 'Ainda sobram 9 m · 6 quadrados. Não dá para reabrir a sua parte depois.';

  it.each([
    [1, 'Ainda falta 1 ataque desta ação.'],
    [2, 'Ainda faltam 2 ataques desta ação.'],
  ])('says %i before what is left', (attacksLeft, words) => {
    expect(question({ own: spent, attacksLeft })).toBe(`${words} ${rest}`);
  });

  it.each([
    ['the action is free', { actionUsed: false, bonusActionUsed: false }],
    ['the one cannot act', { ...spent, conditions: ['condition:paralyzed'] }],
  ])('says nothing of attacks when %s', (_, own) => {
    expect(question({ own, attacksLeft: 1 })).toBe(rest);
  });

  it.each(['Ainda falta 1 raio de Rajada Mística.', 'Ainda faltam 2 golpes de Rajada de Golpes.'])(
    'says only the beams or strikes: %s',
    (stillToMake) => {
      expect(question({ own: spent, attacksLeft: 1, stillToMake })).toBe(`${stillToMake} ${rest}`);
    },
  );
});
