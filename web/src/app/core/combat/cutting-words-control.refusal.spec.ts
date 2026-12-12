import { describe, expect, it } from 'vitest';

import { CuttingWordsAsk } from '../../../gen/meurpg/characters/v1/characters_pb';
import { nextTurn } from '../../../test-settle';
import { setup } from './cutting-words-control-testing';

const SAVED = 'Salvo. Vale a partir da próxima jogada.';
const ALLIES_OFF =
  'Não deu para salvar. O servidor não respondeu, e "Também nas jogadas de aliados" voltou a desligado. Tente de novo.';

describe('CuttingWordsControl refusal of two calls', () => {
  it('same setting, accepted then refused: names the accepted value and leaves no "Salvo."', async () => {
    const { control, finishes } = setup();
    const a = control.change({ ask: CuttingWordsAsk.ALL });
    const b = control.change({ ask: CuttingWordsAsk.NEVER });
    finishes[0].resolve();
    await nextTurn();
    finishes[1].reject(new Error('down'));
    await a;
    await b;
    control.sync();
    expect(control.ask()).toBe(CuttingWordsAsk.ALL);
    expect(control.error()).toContain('voltou a "Em ataques, testes e dano"');
    expect(control.status()).not.toContain('Salvo');
  });

  it('same setting, refused then accepted: the refusal is gone and the status is saved', async () => {
    const { control, finishes } = setup();
    const a = control.change({ ask: CuttingWordsAsk.ALL });
    finishes[0].reject(new Error('down'));
    await a;
    expect(control.error()).toContain('voltou a "Só em ataques"');
    expect(control.status()).not.toContain('Salvo');
    const b = control.change({ ask: CuttingWordsAsk.NEVER });
    finishes[1].resolve();
    await b;
    control.sync();
    expect(control.ask()).toBe(CuttingWordsAsk.NEVER);
    expect(control.error()).toBe('');
    expect(control.status()).toBe('Com "Nunca", nenhuma janela abre.');
  });

  it('two settings, accepted then refused: the saved one stays, the refused one is named, no "Salvo."', async () => {
    const { control, finishes } = setup();
    const a = control.change({ ask: CuttingWordsAsk.ALL });
    const b = control.change({ allies: true });
    finishes[0].resolve();
    await nextTurn();
    finishes[1].reject(new Error('down'));
    await a;
    await b;
    control.sync();
    expect(control.ask()).toBe(CuttingWordsAsk.ALL);
    expect(control.allies()).toBe(false);
    expect(control.error()).toBe(ALLIES_OFF);
    expect(control.status()).not.toContain('Salvo');
  });

  it('two settings, refused then accepted: the refusal is gone and the status is saved', async () => {
    const { control, finishes } = setup(CuttingWordsAsk.ALL, false);
    const a = control.change({ allies: true });
    finishes[0].reject(new Error('down'));
    await a;
    expect(control.error()).toBe(ALLIES_OFF);
    expect(control.status()).not.toContain('Salvo');
    const b = control.change({ ask: CuttingWordsAsk.ONLY_ATTACKS });
    finishes[1].resolve();
    await b;
    control.sync();
    expect(control.allies()).toBe(false);
    expect(control.error()).toBe('');
    expect(control.status()).toBe(SAVED);
  });

  it('two settings in one refused call: both values are named', async () => {
    const { control, finishes } = setup(CuttingWordsAsk.ONLY_ATTACKS, false);
    const a = control.change({ ask: CuttingWordsAsk.ALL, allies: true });
    finishes[0].reject(new Error('down'));
    await a;
    control.sync();
    expect(control.error()).toContain('"Perguntar" voltou a "Só em ataques"');
    expect(control.error()).toContain('"Também nas jogadas de aliados" voltou a desligado');
  });

  it('names the re-read value when one was applied after the accepted one', async () => {
    const { control, finishes, reads } = setup();
    const a = control.change({ ask: CuttingWordsAsk.ALL });
    reads.push({ ask: CuttingWordsAsk.NEVER });
    finishes[0].resolve();
    await nextTurn();
    const b = control.change({ ask: CuttingWordsAsk.ONLY_ATTACKS });
    await nextTurn();
    finishes[1].reject(new Error('down'));
    await a;
    await b;
    control.sync();
    expect(control.error()).toContain('voltou a "Nunca"');
    expect(control.status()).not.toContain('Salvo');
  });

  it('names what the server holds after an accepted call whose read failed', async () => {
    const { control, finishes, read } = setup();
    read.result = 'throws';
    const a = control.change({ ask: CuttingWordsAsk.ALL });
    finishes[0].resolve();
    await a;
    control.sync();
    const b = control.change({ ask: CuttingWordsAsk.NEVER });
    finishes[1].reject(new Error('down'));
    await b;
    control.sync();
    expect(control.ask()).toBe(CuttingWordsAsk.ALL);
    expect(control.error()).toContain('voltou a "Em ataques, testes e dano"');
  });
});
