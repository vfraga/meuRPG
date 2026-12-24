import { TestBed } from '@angular/core/testing';

import { MultiRoll, type RollField } from './multi-roll';

const d20: readonly RollField[] = [
  { key: 'a', label: 'Primeiro d20', min: 1, max: 20 },
  { key: 'b', label: 'Segundo d20', min: 1, max: 20 },
];

function setup(inputs: Record<string, unknown> = {}) {
  const fixture = TestBed.createComponent(MultiRoll);
  fixture.componentRef.setInput('fields', d20);
  for (const [k, v] of Object.entries(inputs)) {
    fixture.componentRef.setInput(k, v);
  }
  const typed: number[][] = [];
  const app: number[] = [];
  fixture.componentInstance.typed.subscribe((v) => typed.push(v));
  fixture.componentInstance.app.subscribe(() => app.push(1));
  fixture.detectChanges();
  const el = fixture.nativeElement as HTMLElement;
  const button = (name: string) =>
    Array.from(el.querySelectorAll('button')).find((b) => b.textContent?.includes(name))!;
  const type = (i: number, value: string) => {
    const input = el.querySelectorAll('input')[i];
    input.value = value;
    input.dispatchEvent(new Event('input'));
    fixture.detectChanges();
  };
  return { fixture, el, typed, app, button, type };
}

describe('MultiRoll', () => {
  it('offers the app roll and the typed one', () => {
    const { el, button, app } = setup();
    expect(button('Rolar no app')).toBeTruthy();
    button('Rolar no app').click();
    expect(app).toHaveLength(1);
    expect(el.querySelectorAll('input')).toHaveLength(0);
  });

  it('keeps the app button and "Confirmar" filled unless it is asked to be outlined', () => {
    const { fixture, el, button, type } = setup();
    expect(button('Rolar no app').classList).not.toContain('pick__main--quiet');
    button('Digitar o resultado').click();
    fixture.detectChanges();
    type(0, '14');
    type(1, '7');
    expect(el.querySelector('button[type="submit"]')!.classList).not.toContain('pick__main--quiet');
  });

  it('opens one labelled field for each number, the first focused', async () => {
    const { fixture, el, button } = setup();
    button('Digitar o resultado').click();
    fixture.detectChanges();
    await fixture.whenStable();
    const labels = Array.from(el.querySelectorAll('label')).map((l) => l.textContent?.trim());
    expect(labels).toEqual(['Primeiro d20', 'Segundo d20']);
    expect(document.activeElement).toBe(el.querySelectorAll('input')[0]);
  });

  it('keeps Confirmar off until both numbers are valid, then sends them in order', () => {
    const { fixture, el, button, type, typed } = setup({ canApp: false });
    expect(button('Confirmar').getAttribute('aria-disabled')).toBe('true');
    type(0, '14');
    expect(button('Confirmar').getAttribute('aria-disabled')).toBe('true');
    type(1, '7');
    expect(button('Confirmar').getAttribute('aria-disabled')).toBeNull();
    el.querySelector('form')!.dispatchEvent(new Event('submit'));
    fixture.detectChanges();
    expect(typed).toEqual([[14, 7]]);
  });

  it('says in words which number is out of range', () => {
    const { el, type } = setup({ canApp: false });
    type(0, '21');
    expect(el.textContent).toContain('Digite um número de 1 a 20');
    expect(el.querySelectorAll('input')[0].getAttribute('aria-invalid')).toBe('true');
  });

  it('adds the bonus to the higher d20 for advantage and to the lower for disadvantage', () => {
    const high = setup({
      canApp: false,
      combine: 'higher',
      modifier: 5,
      totalNote: 'Total do ataque',
    });
    high.type(0, '14');
    high.type(1, '7');
    expect(high.el.querySelector('.type__num')!.textContent).toBe('19');
    const low = setup({
      canApp: false,
      combine: 'lower',
      modifier: 5,
      totalNote: 'Total do ataque',
    });
    low.type(0, '14');
    low.type(1, '7');
    expect(low.el.querySelector('.type__num')!.textContent).toBe('12');
  });

  it('adds up the groups of dice of a damage', () => {
    const { el, type } = setup({
      canApp: false,
      fields: [
        { key: 'w', label: 'Espada: 1d8', min: 1, max: 8 },
        { key: 's', label: 'Furtivo: 2d6', min: 2, max: 12 },
      ],
      modifier: 3,
      totalNote: 'Dano total',
    });
    type(0, '5');
    type(1, '7');
    expect(el.querySelector('.type__num')!.textContent).toBe('15');
  });

  it('shows no total while an extra face is still missing', () => {
    const { el, fixture, type } = setup({
      canApp: false,
      totalNote: 'Total do ataque',
      combine: 'higher',
      modifier: 6,
      waiting: true,
    });
    type(0, '12');
    type(1, '3');
    expect(el.querySelector('.type__num')).toBeNull();
    fixture.componentRef.setInput('waiting', false);
    fixture.detectChanges();
    expect(el.querySelector('.type__num')?.textContent?.trim()).toBe('18');
  });
});

describe('MultiRoll: fields with a hint, a note and a verb for the answer', () => {
  const damage: readonly RollField[] = [
    { key: 'a', label: 'Rapieira, perfurante: 1d8', hint: 'De 1 a 8.', min: 1, max: 8 },
    { key: 'b', label: 'Clarão na Lâmina, radiante: 2d6', hint: 'De 2 a 12.', min: 2, max: 12 },
  ];
  const verb = (total: number | null) =>
    total === null ? 'Aplicar dano' : `Aplicar ${total} de dano`;
  const opts = {
    fields: damage,
    canApp: true,
    modifier: 3,
    note: 'Sem o + 3: o app soma o bônus.',
    confirmLabel: verb,
    appLabel: 'Rolar no app',
  };
  const open = (extra: Record<string, unknown> = {}) => {
    const s = setup({ ...opts, ...extra });
    s.button('Digitar o resultado').click();
    s.fixture.detectChanges();
    return s;
  };

  it('reads the field hint, tied to its field by aria-describedby, and the note below the fields', () => {
    const { el } = open();
    const inputs = [...el.querySelectorAll('input')];
    const hints = inputs.map((i) =>
      el
        .querySelector(`#${i.getAttribute('aria-describedby')!.split(' ')[0]}`)!
        .textContent?.trim(),
    );
    expect(hints).toEqual(['De 1 a 8.', 'De 2 a 12.']);
    expect(el.querySelector('.type__note')!.textContent).toContain(
      'Sem o + 3: o app soma o bônus.',
    );
  });

  it('names the total in the button once every field is valid, and keeps "Rolar no app" beside it', () => {
    const { fixture, el, button, type, typed } = open();
    expect(button('Aplicar dano').getAttribute('aria-disabled')).toBe('true');
    type(0, '5');
    type(1, '6');
    expect(button('Aplicar 14 de dano').getAttribute('aria-disabled')).toBeNull();
    expect(el.querySelector('.type__sum')).toBeNull();
    expect(button('Rolar no app')).toBeTruthy();
    el.querySelector('form')!.dispatchEvent(new Event('submit'));
    fixture.detectChanges();
    expect(typed).toEqual([[5, 6]]);
  });

  it('marks a number out of the field range with the error and the range in words', () => {
    const { el, type } = open();
    type(1, '13');
    const second = el.querySelectorAll('input')[1];
    expect(second.getAttribute('aria-invalid')).toBe('true');
    expect(
      el.querySelector(`#${second.getAttribute('aria-describedby')!.split(' ')[0]}`)!.textContent,
    ).toContain('Digite um número de 2 a 12');
    expect(el.querySelectorAll('input')[0].getAttribute('aria-invalid')).toBe('false');
  });
});

describe('MultiRoll formula line', () => {
  it('writes the sum out once the number is typed, never before', () => {
    const { fixture, el, button, type } = setup({
      fields: [{ key: 'a', label: 'Soma', min: 1, max: 6 }],
      typing: true,
      formula: (n: number) => ({ text: `Dano: ${n} + 3 = ${n + 3}`, total: n + 3 }),
    });
    expect(el.querySelector('.type__formula')).toBeNull();
    type(0, '4');
    fixture.detectChanges();
    expect(el.querySelector('.type__formula')!.textContent).toContain('Dano: 4 + 3 = 7');
    expect(button('Confirmar')).toBeTruthy();
  });

  describe('the way back of a step that can be left (#938)', () => {
    it('puts "Voltar" before the confirm button in the typed form, and sends nothing when it is pressed', () => {
      const { el, button, typed, type, fixture } = setup({ canApp: false, backLabel: 'Voltar' });
      const backs: string[] = [];
      fixture.componentInstance.back.subscribe(() => backs.push('back'));
      type(0, '4');
      type(1, '17');
      const names = Array.from(el.querySelectorAll('.actions button'), (b) =>
        b.textContent?.trim(),
      );
      expect(names).toEqual(['arrow_backVoltar', 'Confirmar']);
      expect(el.querySelector('.actions')!.classList).toContain('actions--pair');
      button('Voltar').click();
      expect(backs).toEqual(['back']);
      expect(typed).toEqual([]);
    });

    it('puts "Voltar" under the two buttons before the way is chosen', () => {
      const { el } = setup({ backLabel: 'Voltar' });
      const names = Array.from(el.querySelectorAll('button'), (b) => b.textContent?.trim());
      expect(names).toEqual(['casinoRolar no app', 'Digitar o resultado', 'arrow_backVoltar']);
    });
  });
});
