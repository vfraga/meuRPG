import { TestBed } from '@angular/core/testing';

import { DamageParts } from './damage-parts';

const parts = [
  {
    key: 'weapon',
    labelPt: 'Espada curta',
    diceCount: 2,
    diceSides: 6,
    flat: 3,
    damageTypePt: 'perfurante',
    doubled: true,
  },
  {
    key: 'rage',
    labelPt: 'Fúria',
    diceCount: 0,
    diceSides: 0,
    flat: 2,
    auto: true,
    damageTypePt: 'perfurante',
  },
  {
    key: 'sneak-attack',
    labelPt: 'Ataque Furtivo',
    diceCount: 4,
    diceSides: 6,
    flat: 0,
    choosable: true,
    selected: true,
    available: true,
    doubled: true,
    reasonPt: 'Você tem vantagem no ataque.',
  },
  {
    key: 'hunters-mark',
    labelPt: 'Marca do Caçador',
    diceCount: 1,
    diceSides: 6,
    flat: 0,
    choosable: true,
    available: false,
    reasonPt: 'O alvo não está marcado.',
  },
  {
    key: 'divine-smite',
    labelPt: 'Golpe Divino',
    diceCount: 2,
    diceSides: 8,
    flat: 0,
    choosable: true,
    available: true,
    needsSlot: true,
    slotOptions: [
      { level: 1, pact: false, free: 0, max: 2, diceCount: 2 },
      { level: 2, pact: false, free: 1, max: 2, diceCount: 3 },
    ],
  },
] as never[];

function setup() {
  const fixture = TestBed.createComponent(DamageParts);
  fixture.componentRef.setInput('parts', parts);
  fixture.componentRef.setInput('picks', [{ key: 'sneak-attack', slotLevel: 0, pact: false }]);
  fixture.detectChanges();
  const el = fixture.nativeElement as HTMLElement;
  const box = (label: string) =>
    Array.from(el.querySelectorAll<HTMLElement>('.extra')).find((e) =>
      e.textContent!.includes(label),
    )!;
  return { fixture, el, box };
}

describe('DamageParts', () => {
  it('lists the weapon and the automatic lines as fixed lines, doubling only the dice', () => {
    const { el } = setup();
    const lines = Array.from(el.querySelectorAll('.fixed .line')).map((l) =>
      l.textContent!.replace(/\s+/g, ' ').trim(),
    );
    expect(lines[0]).toBe('Espada curta 2d6 + 3 de perfurante dados dobrados');
    expect(lines[1]).toBe('Fúria 2 de perfurante automático');
    expect(lines[1]).not.toContain('dobrados');
  });

  it('lists the extras as checkboxes, the marked one checked', () => {
    const { box } = setup();
    expect(box('Ataque Furtivo').querySelector<HTMLInputElement>('input')!.checked).toBe(true);
    expect(box('Ataque Furtivo').textContent).toContain('Você tem vantagem no ataque.');
  });

  it('disables an extra that does not hold and says why in words', () => {
    const { box } = setup();
    const unavailable = box('Marca do Caçador');
    expect(unavailable.querySelector<HTMLInputElement>('input')!.disabled).toBe(true);
    expect(unavailable.textContent!.replace(/\s+/g, ' ')).toContain(
      'Indisponível: O alvo não está marcado.',
    );
  });

  it('marks and unmarks an extra', () => {
    const { fixture, box } = setup();
    box('Ataque Furtivo').querySelector('input')!.click();
    fixture.detectChanges();
    expect(fixture.componentInstance.picks()).toEqual([]);
  });

  it('asks which slot Golpe Divino spends, the lowest free one first, a used-up slot disabled', () => {
    const { fixture, box } = setup();
    expect(box('Golpe Divino').querySelector('[role="radiogroup"]')).toBeNull();
    box('Golpe Divino').querySelector('input')!.click();
    fixture.detectChanges();
    expect(fixture.componentInstance.picks().find((p) => p.key === 'divine-smite')).toEqual({
      key: 'divine-smite',
      slotLevel: 2,
      pact: false,
    });
    const slots = Array.from(
      box('Golpe Divino').querySelectorAll<HTMLInputElement>('[role="radiogroup"] input'),
    );
    expect(slots.map((s) => s.disabled)).toEqual([true, false]);
    expect(slots[1].checked).toBe(true);
    expect(box('Golpe Divino').textContent!.replace(/\s+/g, ' ')).toContain(
      '2º nível · 1 de 2 livres · 3d8',
    );
  });
});

describe('DamageParts hit effect', () => {
  const weapon = {
    key: 'weapon',
    labelPt: 'Rapieira',
    diceCount: 1,
    diceSides: 8,
    flat: 3,
    damageTypePt: 'perfurante',
  };
  const effect = {
    key: 'spell:branding-smite',
    labelPt: 'Clarão na Lâmina',
    diceCount: 2,
    diceSides: 6,
    flat: 0,
    auto: true,
    available: true,
    damageTypePt: 'radiante',
    notePt: 'O efeito acaba com este golpe.',
  };
  const off = {
    key: 'spell:frostfist',
    labelPt: 'Geada no Punho',
    diceCount: 2,
    diceSides: 8,
    flat: 0,
    damageTypePt: 'frio',
    reasonPt: 'só num golpe corpo a corpo. Continua esperando.',
  };
  function render(parts: object[]) {
    const fixture = TestBed.createComponent(DamageParts);
    fixture.componentRef.setInput('parts', parts);
    fixture.detectChanges();
    const el = fixture.nativeElement as HTMLElement;
    return {
      el,
      text: (sel: string) =>
        Array.from(el.querySelectorAll(sel)).map((n) => n.textContent!.replace(/\s+/g, ' ').trim()),
    };
  }

  it('lists the effect alone, with its chip, its formula and its rider text', () => {
    const { el, text } = render([weapon, effect]);
    expect(text('.fixed .line')[1]).toBe(
      'Clarão na Lâmina 2d6 de radiante automáticoO efeito acaba com este golpe.',
    );
    expect(el.querySelector('.line__note')!.textContent).toContain('O efeito acaba');
    expect(el.querySelectorAll('input')).toHaveLength(0);
  });

  it("lists the server's part on a cantrip's beam as an automatic line with its note", () => {
    const beam = {
      key: 'weapon',
      labelPt: 'Rajada Mística',
      diceCount: 1,
      diceSides: 10,
      flat: 0,
      damageTypePt: 'energia',
    };
    const marked = {
      ...effect,
      key: 'spell:sinal-da-presa',
      labelPt: 'Sinal da Presa',
      diceCount: 1,
      damageTypePt: 'necrótico',
      notePt: 'Vale enquanto você se concentra.',
    };
    const { el, text } = render([beam, marked]);
    expect(text('.fixed .line')[1]).toBe(
      'Sinal da Presa 1d6 de necrótico automáticoVale enquanto você se concentra.',
    );
    expect(el.querySelectorAll('input')).toHaveLength(0);
  });

  it('says "dados dobrados" on the weapon and on the effect under a critical', () => {
    const { text } = render([
      { ...weapon, diceCount: 2, doubled: true },
      { ...effect, diceCount: 4, doubled: true },
    ]);
    expect(text('.fixed .line')[0]).toBe('Rapieira 2d8 + 3 de perfurante dados dobrados');
    expect(text('.fixed .line')[1]).toContain('4d6 de radiante dados dobradosautomático');
  });

  it('lists the off part as a row with no checkbox and its reason under it', () => {
    const { el, text } = render([weapon, off]);
    expect(el.querySelectorAll('input')).toHaveLength(0);
    expect(el.querySelectorAll('.fixed .line')).toHaveLength(1);
    expect(text('.off')).toEqual([
      'Geada no Punho2d8 de frioblockIndisponível: só num golpe corpo a corpo. Continua esperando.',
    ]);
    expect(el.querySelector('.off mat-icon')!.textContent).toBe('block');
  });
});

describe('DamageParts maneuvers', () => {
  const maneuver = (key: string, name: string) => ({
    key,
    labelPt: name,
    diceCount: 1,
    diceSides: 8,
    flat: 0,
    choosable: true,
    available: true,
    maneuver: true,
  });

  it('turns the other maneuvers off, in words, once one is marked, and back on when it is unmarked', () => {
    const fixture = TestBed.createComponent(DamageParts);
    fixture.componentRef.setInput('parts', [
      parts[0],
      maneuver('feature:garca', 'Golpe da Garça'),
      maneuver('feature:touro', 'Golpe do Touro'),
    ]);
    fixture.componentRef.setInput('picks', [{ key: 'feature:garca', slotLevel: 0, pact: false }]);
    fixture.detectChanges();
    const el = fixture.nativeElement as HTMLElement;
    const row = (label: string) =>
      Array.from(el.querySelectorAll<HTMLElement>('.extra')).find((e) =>
        e.textContent!.includes(label),
      )!;
    expect(row('Golpe do Touro').querySelector<HTMLInputElement>('input')!.disabled).toBe(true);
    expect(row('Golpe do Touro').textContent!.replace(/\s+/g, ' ')).toContain(
      'Indisponível: só uma manobra por ataque.',
    );
    expect(row('Golpe da Garça').querySelector<HTMLInputElement>('input')!.disabled).toBe(false);
    fixture.componentRef.setInput('picks', []);
    fixture.detectChanges();
    expect(row('Golpe do Touro').querySelector<HTMLInputElement>('input')!.disabled).toBe(false);
  });

  it('says a maneuver spends one superiority die and how many are left', () => {
    const fixture = TestBed.createComponent(DamageParts);
    fixture.componentRef.setInput('parts', [
      { ...maneuver('feature:garca', 'Golpe da Garça'), resourceLeft: 3 },
      { ...maneuver('feature:touro', 'Golpe do Touro'), resourceLeft: 0, available: false },
    ]);
    fixture.detectChanges();
    const text = (fixture.nativeElement as HTMLElement).textContent!.replace(/\s+/g, ' ');
    expect(text).toContain('Gasta 1 dado de superioridade (restam 3).');
    expect(text).toContain('Gasta 1 dado de superioridade (não restam).');
  });
});

describe('DamageParts with a power attack', () => {
  const lines = (doubled: boolean) => {
    const fixture = TestBed.createComponent(DamageParts);
    fixture.componentRef.setInput('parts', [
      {
        key: 'weapon',
        labelPt: 'Montante',
        diceCount: 2,
        diceSides: 6,
        flat: 3,
        damageTypePt: 'cortante',
        doubled,
      },
      {
        key: 'power_attack',
        labelPt: 'Golpe Pesado',
        diceCount: 0,
        diceSides: 0,
        flat: 10,
        auto: true,
        available: true,
        damageTypePt: 'cortante',
        reasonPt: 'Ataque poderoso (automático)',
      },
    ] as never[]);
    fixture.detectChanges();
    return Array.from((fixture.nativeElement as HTMLElement).querySelectorAll('.fixed .line')).map(
      (l) => l.textContent!.replace(/\s+/g, ' ').trim(),
    );
  };

  it('writes the +10 as an automatic part with its sign, and says it never doubles', () => {
    const [weapon, trade] = lines(true);
    expect(weapon).toBe('Montante 2d6 + 3 de cortante dados dobrados');
    expect(trade).toBe(
      'Golpe Pesado +10 de cortante automáticoSó porque acertou; num crítico, os dados dobram e o +10 não.',
    );
    expect(trade).not.toContain('dobrados');
  });

  it('keeps the part and its note on a hit that is not a critical', () => {
    expect(lines(false)[1]).toContain('Golpe Pesado +10 de cortante automático');
  });
});
