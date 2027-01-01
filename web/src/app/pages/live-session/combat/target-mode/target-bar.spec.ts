import { signal } from '@angular/core';
import { TestBed } from '@angular/core/testing';
import { vi } from 'vitest';

import { settle } from '../../../../../test-settle';
import { TargetBar } from './target-bar';
import { TargetMode } from './target-mode';

function mount(variant: 'bar' | 'card', darts = false) {
  const open = vi.fn();
  const mode = new TargetMode((run) => run());
  mode.begin({
    key: 'spell:fire-bolt',
    origin: null,
    open,
    reading: () => '',
    live: () => ({
      name: darts ? 'Mísseis Mágicos' : 'Raio de Fogo',
      rows: [
        { id: 'g1', label: 'Goblin 1', reason: '', note: '' },
        { id: 'g2', label: 'Goblin 2', reason: '', note: '' },
      ],
      rule: darts ? { kind: 'darts', max: 3, min: 1 } : { kind: 'single', max: 1, min: 1 },
      detail: '+5 para acertar · 1d10 de fogo',
      foe: true,
    }),
  });
  const fixture = TestBed.createComponent(TargetBar);
  fixture.componentRef.setInput('mode', mode);
  fixture.componentRef.setInput('variant', variant);
  fixture.detectChanges();
  const el = fixture.nativeElement as HTMLElement;
  const button = (name: string) =>
    [...el.querySelectorAll('button')].find((b) => b.textContent?.trim().endsWith(name));
  return { fixture, el, mode, open, button };
}

describe('TargetBar on a phone', () => {
  // jsdom's window is 1024 px wide, where target-bar.ts hides the phone bar (`min-width: 1024px`).
  // The phone tests keep its host displayed.
  let phoneStyle: HTMLStyleElement;

  beforeEach(() => {
    phoneStyle = document.createElement('style');
    phoneStyle.textContent = '.bar { display: block !important; }';
    document.head.appendChild(phoneStyle);
  });

  afterEach(() => {
    phoneStyle.remove();
  });

  it('says why a tapped creature cannot be the target in its hint line', async () => {
    const { fixture, el, mode } = mount('bar');
    mode.note.set({ id: 'g2', text: 'Goblin 2: fora de alcance' });
    fixture.detectChanges();
    expect(el.querySelector('.head__hint')?.textContent).toContain('Goblin 2: fora de alcance');
  });

  it('is a region that asks, offers the list, and has an equal pair with Confirmar off', async () => {
    const { fixture, el, button } = mount('bar');
    await settle(fixture);
    expect(el.querySelector('section')?.getAttribute('aria-label')).toBe('Escolha do alvo');
    expect(el.textContent).toContain('Escolha o alvo · Raio de Fogo');
    expect(el.textContent).toContain('Toque num inimigo com anel.');
    expect(button('Escolher na lista')).toBeDefined();
    expect(button('Cancelar')).toBeDefined();
    const confirm = button('Confirmar')!;
    expect(confirm.getAttribute('aria-disabled')).toBe('true');
    expect(button('Desfazer')).toBeUndefined();
  });

  it('moves the focus to the title when the choice starts', async () => {
    const { fixture, el } = mount('bar');
    await settle(fixture);
    expect(document.activeElement).toBe(el.querySelector('.head__title'));
  });

  it('turns Confirmar into the filled button once a target is chosen, and confirms', async () => {
    const { fixture, mode, open, button } = mount('bar');
    mode.tap('g1');
    fixture.detectChanges();
    const confirm = button('Confirmar')!;
    expect(confirm.className).toContain('mat-mdc-unelevated-button');
    confirm.click();
    expect(open).toHaveBeenCalledWith(['g1']);
  });

  it('counts the darts, says it politely and undoes the last one', async () => {
    const { fixture, el, mode, button } = mount('bar', true);
    mode.tap('g1');
    mode.tap('g1');
    fixture.detectChanges();
    expect(el.textContent).toContain('Mísseis Mágicos · 2 de 3 dardos');
    expect(el.querySelector('.mr-visually-hidden[role="status"]')?.textContent).toBe(
      '2 de 3 dardos',
    );
    button('Desfazer')!.click();
    fixture.detectChanges();
    expect(mode.picks()).toEqual(['g1']);
  });

  it('cancels', () => {
    const { fixture, mode, button } = mount('bar');
    button('Cancelar')!.click();
    fixture.detectChanges();
    expect(mode.active()).toBe(false);
  });
});

describe('TargetBar in the rail', () => {
  it('asks on the map, with Cancelar and the list, and Confirmar only once a target is named', () => {
    const { fixture, el, mode, button } = mount('card');
    expect(el.textContent).toContain('Escolha o alvo no mapa');
    expect(el.textContent).toContain('Raio de Fogo · toque num inimigo com anel.');
    expect(button('Confirmar')).toBeUndefined();
    mode.tap('g1');
    fixture.detectChanges();
    expect(el.textContent).toContain('Raio de Fogo em Goblin 1');
    expect(button('Confirmar')).toBeDefined();
    expect(button('Escolher na lista')).toBeDefined();
  });
});

describe('TargetBar on a laptop, past a rule', () => {
  it('says why a tapped target is out of the rules, with the gavel, as the phone bar does', () => {
    const { fixture, el, mode } = mount('card');
    mode.note.set({ id: 'g2', text: 'Goblin 2: fora de alcance', warn: true });
    fixture.detectChanges();
    expect(el.querySelector('.head__hint')?.textContent).toContain('Goblin 2: fora de alcance');
    expect(el.querySelector('.head__gavel')).not.toBeNull();
  });
});

/** A bar over options that the test can read again and change. */
async function follow(variant: 'bar' | 'card') {
  const reading = signal(false);
  const rows = signal([
    { id: 'g1', label: 'Goblin 1', reason: '', note: '' },
    { id: 'g2', label: 'Goblin 2', reason: '', note: '' },
    { id: 'g3', label: 'Goblin 3', reason: 'longe demais', note: '' },
  ]);
  const mode = new TargetMode((run) => run());
  const action = (key: string) => ({
    key,
    origin: null,
    open: vi.fn(),
    reading: () => (reading() ? 'Lendo as suas opções…' : ''),
    live: () => ({
      name: 'Raio de Fogo',
      rows: rows(),
      rule: { kind: 'single' as const, max: 1, min: 1 },
      detail: '+5 para acertar',
      foe: true,
    }),
  });
  mode.begin(action('spell:fire-bolt'));
  const fixture = TestBed.createComponent(TargetBar);
  fixture.componentRef.setInput('mode', mode);
  fixture.componentRef.setInput('variant', variant);
  const el = fixture.nativeElement as HTMLElement;
  document.body.append(el);
  const draw = () => settle(fixture, 2);
  await draw();
  const button = (name: string) =>
    [...el.querySelectorAll('button')].find((b) => b.textContent?.trim().endsWith(name));
  const names = () => [...el.querySelectorAll('button')].map((b) => b.textContent?.trim());
  const heading = () => el.querySelector('.head__title');
  const hint = () => el.querySelector('.head__words')!.textContent!.trim();
  return { el, mode, action, reading, rows, draw, button, names, heading, hint };
}

describe('TargetBar while the options are read', () => {
  for (const variant of ['bar', 'card'] as const) {
    it(`keeps its buttons, and the focus on Confirmar, through a read (${variant})`, async () => {
      const t = await follow(variant);
      t.mode.tap('g1');
      await t.draw();
      const confirm = t.button('Confirmar')!;
      const before = t.names();
      // jsdom is as wide as a laptop, where the phone's bar is not displayed and takes no focus.
      t.el.classList.remove('bar');
      confirm.focus();
      t.reading.set(true);
      await t.draw();
      expect(t.names()).toEqual(before);
      expect(t.button('Confirmar')).toBe(confirm);
      expect(confirm.getAttribute('aria-disabled')).toBe('true');
      expect(document.activeElement).toBe(confirm);
      t.reading.set(false);
      await t.draw();
      expect(t.button('Confirmar')).toBe(confirm);
      expect(confirm.getAttribute('aria-disabled')).not.toBe('true');
      expect(document.activeElement).toBe(confirm);
      t.el.remove();
    });
  }

  it('has one status region, which says that it is reading', async () => {
    const t = await follow('bar');
    t.reading.set(true);
    await t.draw();
    const status = t.el.querySelectorAll('[role="status"]');
    expect(status).toHaveLength(1);
    expect(status[0].textContent).toContain('Lendo as suas opções…');
    t.el.remove();
  });

  it('takes the focus to the heading when the button that had it goes', async () => {
    const t = await follow('card');
    t.mode.tap('g1');
    await t.draw();
    t.button('Confirmar')!.focus();
    t.rows.set(t.rows().filter((r) => r.id !== 'g1'));
    await t.draw();
    expect(document.activeElement).toBe(t.heading());
    t.el.remove();
  });

  it('gives the heading the focus when another action is chosen, never for an answer', async () => {
    const t = await follow('card');
    const cancel = t.button('Cancelar')!;
    cancel.focus();
    t.rows.set([...t.rows()]);
    await t.draw();
    expect(document.activeElement).toBe(cancel);
    t.mode.begin(t.action('spell:ray-of-frost'));
    await t.draw();
    expect(document.activeElement).toBe(t.heading());
    t.el.remove();
  });

  it('says why a dimmed creature cannot be picked after the sentence of a pick that went', async () => {
    const t = await follow('bar');
    t.mode.tap('g1');
    t.rows.set(t.rows().filter((r) => r.id !== 'g1'));
    await t.draw();
    expect(t.hint()).toContain('O alvo escolhido não pode mais ser escolhido.');
    t.mode.tap('g3');
    await t.draw();
    expect(t.hint()).toBe('Goblin 3: longe demais');
    t.el.remove();
  });

  it('keeps the note through a read, and says it as the new rows do', async () => {
    const t = await follow('bar');
    t.mode.tap('g3');
    await t.draw();
    t.reading.set(true);
    await t.draw();
    expect(t.hint()).toBe('Goblin 3: longe demais');
    t.rows.set(t.rows().map((r) => (r.id === 'g3' ? { ...r, reason: 'sem visão' } : r)));
    t.reading.set(false);
    await t.draw();
    expect(t.hint()).toBe('Goblin 3: sem visão');
    t.el.remove();
  });

  it('describes the Confirmar that a read turns off with the line that says it', async () => {
    const t = await follow('bar');
    t.mode.tap('g1');
    t.reading.set(true);
    await t.draw();
    const described = t.button('Confirmar')!.getAttribute('aria-describedby');
    expect(t.el.querySelector(`[id="${described}"]`)?.textContent).toContain(
      'Lendo as suas opções…',
    );
    t.reading.set(false);
    await t.draw();
    expect(t.button('Confirmar')!.getAttribute('aria-describedby')).toBeNull();
    t.el.remove();
  });

  it('drops the sentence of a pick that went once that creature is offered again', async () => {
    const t = await follow('bar');
    const all = t.rows();
    t.mode.tap('g1');
    t.rows.set(all.filter((r) => r.id !== 'g1'));
    await t.draw();
    expect(t.hint()).toContain('O alvo escolhido não pode mais ser escolhido.');
    t.rows.set(all);
    await t.draw();
    expect(t.hint()).not.toContain('O alvo escolhido');
    t.el.remove();
  });
});

describe('TargetBar with an ally among the targets', () => {
  it('says the allies have no ring, and then that the one picked is of the own side', () => {
    const mode = new TargetMode((run) => run());
    mode.begin({
      key: 'a',
      origin: null,
      open: vi.fn(),
      reading: () => '',
      live: () => ({
        name: 'Raio de Fogo',
        rows: [
          { id: 'g1', label: 'Goblin 1', reason: '', note: '' },
          { id: 'b', label: 'Brisa', reason: '', note: '', ofSide: 'do seu lado' },
        ],
        rule: { kind: 'single', max: 1, min: 1 },
        detail: '+6 para acertar',
        foe: true,
      }),
    });
    const fixture = TestBed.createComponent(TargetBar);
    fixture.componentRef.setInput('mode', mode);
    fixture.detectChanges();
    const el = fixture.nativeElement as HTMLElement;
    const hint = () => el.querySelector('.head__hint')!.textContent!.replace(/\s+/g, ' ');
    expect(hint()).toContain('Toque num inimigo com anel. Aliados ficam sem anel.');
    mode.tap('b');
    fixture.detectChanges();
    expect(el.querySelector('.head__hint b')?.textContent).toBe('Brisa está do seu lado.');
    expect(hint()).toContain('toque em outro alvo para trocar');
    expect(mode.status()).toBe('Brisa é o alvo, do seu lado');
  });
});
