import { TestBed } from '@angular/core/testing';

import { combatant } from '../../../../core/combat/combat-testing';
import { expectPartWaits } from '../joint-turn/end-part-testing';
import { TurnBar } from './turn-bar';

describe('TurnBar', () => {
  function setup(over: Record<string, unknown> = {}, inputs: Record<string, unknown> = {}) {
    const fixture = TestBed.createComponent(TurnBar);
    fixture.componentRef.setInput('own', combatant({ id: 'p', label: 'Pensantus', ...over }));
    for (const [name, value] of Object.entries(inputs)) {
      fixture.componentRef.setInput(name, value);
    }
    fixture.detectChanges();
    return fixture.nativeElement as HTMLElement;
  }
  const text = (el: Element | null) => (el?.textContent ?? '').replace(/\s+/g, ' ').trim();

  it('holds only the one filled "Encerrar turno": the economy is the first row of "Ações", not the bar\'s (584-01)', () => {
    const el = setup({ movementLeftFt: 30, movementLeftDft: 300, bonusActionUsed: true });
    const row = el.querySelector('.row');
    expect(text(row)).toBe('flagEncerrar turno');
    expect(text(el)).not.toContain('Ainda tem');
    expect(el.querySelector('li')).toBeNull();
    expect(text(el)).not.toContain('Mover');
    expect(el.querySelector('button.end--filled')).not.toBeNull();
    expect(el.querySelector('button.end--block')).not.toBeNull();
  });

  it('is the same bar with everything spent: nothing but the button', () => {
    const el = setup({
      actionUsed: true,
      bonusActionUsed: true,
      reactionUsed: true,
      movementLeftFt: 0,
      movementLeftDft: 0,
    });
    expect(el.querySelector('ul')).toBeNull();
    expect(text(el.querySelector('.row'))).toBe('flagEncerrar turno');
  });

  it('says why the turn cannot end while an opportunity attack waits', () => {
    const el = setup({}, { waiting: 'Esperando a reação do mestre' });
    expect(text(el.querySelector('.row'))).toContain(
      'Esperando a reação do mestre: a vez continua quando responderem.',
    );
    expect(el.querySelector<HTMLButtonElement>('.end')?.getAttribute('aria-disabled')).toBe('true');
  });

  it("leaves the master's wait to the turn card: the bar shows what is left, and the button stays off", () => {
    const el = setup({}, { waiting: 'Esperando o mestre' });
    expect(text(el)).not.toContain('Esperando o mestre');
    expect(text(el.querySelector('.row'))).toBe('flagEncerrar turno');
    expect(el.querySelector<HTMLButtonElement>('.end')?.getAttribute('aria-disabled')).toBe('true');
  });

  it('says "Passar o turno" for a surprised character (W7-X)', () => {
    const el = setup({}, { surprised: true });
    expect(text(el.querySelector('.row'))).toContain('Passar o turno');
    expect(text(el.querySelector('.row'))).not.toContain('Encerrar turno');
  });

  it("lists nothing left in a surprised character's question to end its part (#2089)", () => {
    const el = setup({ movementLeftFt: 30 }, { joint: ['Brisa'], surprised: true });
    el.querySelector<HTMLButtonElement>('app-end-part button')!.click();
    TestBed.tick();
    const asked = text(el.querySelector('app-end-part .ask__text'));
    expect(asked).not.toContain('Ainda sobram');
    expect(asked).toContain('Não dá para reabrir');
  });

  it('asks about the beams still to fire', () => {
    const el = setup(
      { actionUsed: true },
      { stillToMake: 'Ainda faltam 2 raios de Rajada Mística.' },
    );
    el.querySelector<HTMLButtonElement>('.end')!.click();
    TestBed.tick();
    expect(text(el.querySelector('[role="alertdialog"]'))).toContain(
      'Ainda faltam 2 raios de Rajada Mística. Encerrar mesmo?',
    );
  });

  it('in a joint turn says the beam still to fire before what is left of the part', () => {
    const el = setup(
      { actionUsed: true },
      { joint: ['Brisa'], stillToMake: 'Ainda falta 1 raio de Rajada Mística.' },
    );
    el.querySelector<HTMLButtonElement>('app-end-part button')!.click();
    TestBed.tick();
    expect(text(el.querySelector('.ask__text'))).toContain(
      'Ainda falta 1 raio de Rajada Mística. Ainda sobram',
    );
  });

  it('in a joint turn says the attack still to make in the question of the part', () => {
    const el = setup({ actionUsed: true }, { joint: ['Brisa'], attacksLeft: 1 });
    el.querySelector<HTMLButtonElement>('app-end-part button')!.click();
    TestBed.tick();
    expect(text(el.querySelector('.ask__text'))).toContain('Ainda falta 1 ataque desta ação.');
  });

  it.each([
    [2, 1],
    [1, 0],
  ] as const)('the part waits for the options: %i attacks, then %i', (before, after) => {
    const fixture = TestBed.createComponent(TurnBar);
    fixture.componentRef.setInput(
      'own',
      combatant({ id: 'p', label: 'Pensantus', actionUsed: true }),
    );
    fixture.componentRef.setInput('joint', ['Brisa']);
    expectPartWaits(fixture, 'optionsSettling', [before, after]);
  });
});
