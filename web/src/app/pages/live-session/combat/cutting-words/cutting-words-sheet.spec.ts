import { create } from '@bufbuild/protobuf';
import { signal } from '@angular/core';
import { ComponentFixture, TestBed } from '@angular/core/testing';

import { CuttingWordsAsk } from '../../../../../gen/meurpg/characters/v1/characters_pb';
import {
  type CombatantCuttingWords,
  CombatantCuttingWordsSchema,
} from '../../../../../gen/meurpg/play/v1/combat_pb';
import { CuttingWordsControl } from '../../../../core/combat/cutting-words-control';
import {
  CUTTING_WORDS_SHEET,
  CuttingWordsSheet,
  type CuttingWordsSheetData,
} from './cutting-words-sheet';

describe('CuttingWordsSheet', () => {
  let fixture: ComponentFixture<CuttingWordsSheet>;
  let el: HTMLElement;
  let finish: { resolve: () => void; reject: (e: Error) => void };
  let calls: unknown[];
  let closed: number;
  const open = signal(false);

  function setup(ask = CuttingWordsAsk.ONLY_ATTACKS) {
    calls = [];
    closed = 0;
    open.set(false);
    const source = signal<CombatantCuttingWords | undefined>(
      create(CombatantCuttingWordsSchema, { ask, allies: false, usesLeft: 2 }),
    );
    const control = new CuttingWordsControl(
      () => source(),
      (c) => {
        calls.push(c);
        return new Promise<void>((resolve, reject) => (finish = { resolve, reject }));
      },
      () => open(),
    );
    const data: CuttingWordsSheetData = { control, close: () => closed++, panel: true };
    TestBed.configureTestingModule({
      providers: [{ provide: CUTTING_WORDS_SHEET, useValue: data }],
    });
    fixture = TestBed.createComponent(CuttingWordsSheet);
    fixture.detectChanges();
    el = fixture.nativeElement;
  }
  const status = () => el.querySelector('[role="status"]')!.textContent!.trim();
  const radios = () =>
    Array.from(el.querySelectorAll<HTMLInputElement>('[role="radiogroup"] input'));
  const sw = () => el.querySelector<HTMLButtonElement>('button[role="switch"]')!;
  const busy = () => el.querySelector('.cw')!.getAttribute('aria-busy');

  it('rests: title, subtitle, three rows, the switch with its line and the status from the start', () => {
    setup();
    expect(el.querySelector('h2')!.textContent).toBe('Palavras de Interrupção');
    expect(el.textContent).toContain('Quando o combate pergunta a você');
    expect(el.querySelector('[role="radiogroup"]')!.getAttribute('aria-labelledby')).toBe('cw-ask');
    expect(el.querySelector('#cw-ask')!.textContent).toBe('Perguntar');
    expect(el.textContent).toContain('Em ataques, testes e dano');
    expect(el.textContent).toContain('Só em ataques');
    expect(el.textContent).toContain('Nunca');
    expect(radios().map((r) => r.checked)).toEqual([false, true, false]);
    expect(el.textContent).toContain('Também nas jogadas de aliados');
    expect(el.textContent).toContain('Um aliado dominado, por exemplo. Vale só para este combate.');
    expect(sw().getAttribute('aria-checked')).toBe('false');
    expect(status()).toBe('Vale a partir da próxima jogada.');
    expect(busy()).toBe('false');
    expect(el.querySelector('[role="alert"]')!.textContent!.trim()).toBe('');
  });

  it('brings the status into the panel view when it changes, and not when it first draws', () => {
    setup();
    const scroll = vi.mocked(Element.prototype.scrollIntoView);
    scroll.mockClear();
    fixture.detectChanges();
    expect(scroll).not.toHaveBeenCalled();
    radios()[0].click();
    fixture.detectChanges();
    expect(status()).toBe('Salvando...');
    expect(scroll).toHaveBeenCalledWith({ block: 'nearest' });
    expect(scroll.mock.contexts.at(-1)).toBe(el.querySelector('.cw__status'));
  });

  it('is busy with "Salvando..." until the answer, then says it saved', async () => {
    setup();
    radios()[0].click();
    fixture.detectChanges();
    expect(calls).toEqual([{ ask: CuttingWordsAsk.ALL }]);
    expect(radios().map((r) => r.checked)).toEqual([true, false, false]);
    expect(busy()).toBe('true');
    expect(status()).toBe('Salvando...');
    finish.resolve();
    await fixture.whenStable();
    fixture.detectChanges();
    expect(busy()).toBe('false');
    expect(status()).toBe('Salvo. Vale a partir da próxima jogada.');
  });

  it('says the open window stays as it opened', async () => {
    setup();
    open.set(true);
    sw().click();
    fixture.detectChanges();
    expect(calls).toEqual([{ allies: true }]);
    finish.resolve();
    await fixture.whenStable();
    fixture.detectChanges();
    expect(status()).toBe(
      'Salvo. A janela aberta agora fica como abriu: o ajuste vale a partir da próxima jogada.',
    );
  });

  it('says no window opens with "Nunca"', () => {
    setup(CuttingWordsAsk.NEVER);
    expect(status()).toBe('Com "Nunca", nenhuma janela abre.');
  });

  it('puts the control back and shows the danger notice with the real value when refused', async () => {
    setup();
    radios()[2].click();
    fixture.detectChanges();
    finish.reject(new Error('down'));
    await fixture.whenStable();
    fixture.detectChanges();
    expect(radios().map((r) => r.checked)).toEqual([false, true, false]);
    const alert = el.querySelector('[role="alert"] .mr-notice--danger')!;
    expect(alert.textContent).toContain(
      'Não deu para salvar. O servidor não respondeu, e "Perguntar" voltou a "Só em ataques". Tente de novo.',
    );
  });

  it('closes from the X', () => {
    setup();
    el.querySelector<HTMLButtonElement>('button[aria-label="Fechar"]')!.click();
    expect(closed).toBe(1);
  });
});
