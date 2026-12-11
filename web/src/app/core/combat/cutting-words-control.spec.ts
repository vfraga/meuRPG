import { create } from '@bufbuild/protobuf';
import { signal } from '@angular/core';

import { CuttingWordsAsk } from '../../../gen/meurpg/characters/v1/characters_pb';
import {
  type CombatantCuttingWords,
  CombatantCuttingWordsSchema,
} from '../../../gen/meurpg/play/v1/combat_pb';
import type { CuttingWordsChange } from '../characters/cutting-words';
import { CuttingWordsControl } from './cutting-words-control';

function setup(ask = CuttingWordsAsk.ONLY_ATTACKS, allies = false) {
  const source = signal<CombatantCuttingWords | undefined>(
    create(CombatantCuttingWordsSchema, { ask, allies, usesLeft: 3 }),
  );
  const open = signal(false);
  const calls: CuttingWordsChange[] = [];
  const finishes: { resolve: () => void; reject: (e: Error) => void }[] = [];
  const control = new CuttingWordsControl(
    () => source(),
    (change) => {
      calls.push(change);
      return new Promise<void>((resolve, reject) => {
        finishes.push({ resolve, reject });
      });
    },
    () => open(),
  );
  control.sync();
  const serverSays = (next: Partial<{ ask: CuttingWordsAsk; allies: boolean }>) => {
    source.update((s) => create(CombatantCuttingWordsSchema, { ...s!, ...next }));
    control.sync();
  };
  return {
    control,
    calls,
    open,
    serverSays,
    answer: () => finishes[finishes.length - 1],
    finishes,
  };
}

describe('CuttingWordsControl', () => {
  it('rests with the combatant value and the rest status', () => {
    const { control } = setup();
    expect(control.sentence()).toBe('Pergunta só em ataques');
    expect(control.status()).toBe('Vale a partir da próxima jogada.');
    expect(control.busy()).toBe(false);
    expect(control.error()).toBe('');
  });

  it('shows a change at once, sends only it, is busy until the answer and then says it saved', async () => {
    const { control, calls, answer } = setup();
    const done = control.change({ ask: CuttingWordsAsk.ALL });
    expect(control.ask()).toBe(CuttingWordsAsk.ALL);
    expect(control.busy()).toBe(true);
    expect(control.status()).toBe('Salvando...');
    expect(calls).toEqual([{ ask: CuttingWordsAsk.ALL }]);
    answer().resolve();
    await done;
    expect(control.busy()).toBe(false);
    expect(control.status()).toBe('Salvo. Vale a partir da próxima jogada.');
  });

  it('does not call for a value it already shows', async () => {
    const { control, calls } = setup();
    await control.change({ ask: CuttingWordsAsk.ONLY_ATTACKS, allies: false });
    expect(calls).toEqual([]);
  });

  it('says the window stays as it opened while a window of this bard is open', async () => {
    const { control, open, answer } = setup();
    open.set(true);
    const done = control.change({ allies: true });
    answer().resolve();
    await done;
    expect(control.status()).toBe(
      'Salvo. A janela aberta agora fica como abriu: o ajuste vale a partir da próxima jogada.',
    );
  });

  it('says no window opens with "Nunca"', async () => {
    const { control, answer } = setup(CuttingWordsAsk.NEVER);
    expect(control.status()).toBe('Com "Nunca", nenhuma janela abre.');
    const done = control.change({ allies: true });
    answer().resolve();
    await done;
    expect(control.status()).toBe('Com "Nunca", nenhuma janela abre.');
    expect(control.sentence()).toBe('Não pergunta');
  });

  it('puts "Perguntar" back and names the real value when the server refuses', async () => {
    const { control, answer } = setup();
    const done = control.change({ ask: CuttingWordsAsk.NEVER });
    answer().reject(new Error('down'));
    await done;
    expect(control.ask()).toBe(CuttingWordsAsk.ONLY_ATTACKS);
    expect(control.error()).toBe(
      'Não deu para salvar. O servidor não respondeu, e "Perguntar" voltou a "Só em ataques". Tente de novo.',
    );
    expect(control.busy()).toBe(false);
  });

  it('puts the switch back when the server refuses it', async () => {
    const { control, answer } = setup(CuttingWordsAsk.ALL, false);
    const done = control.change({ allies: true });
    expect(control.allies()).toBe(true);
    answer().reject(new Error('down'));
    await done;
    expect(control.allies()).toBe(false);
    expect(control.error()).toBe(
      'Não deu para salvar. O servidor não respondeu, e "Também nas jogadas de aliados" voltou a desligado. Tente de novo.',
    );
  });

  it('takes its own change echoed by the combat as no change of the master', async () => {
    const { control, serverSays, answer } = setup();
    const done = control.change({ ask: CuttingWordsAsk.ALL });
    serverSays({ ask: CuttingWordsAsk.ALL });
    answer().resolve();
    await done;
    expect(control.masterNote()).toBe('');
    expect(control.ask()).toBe(CuttingWordsAsk.ALL);
  });

  it("says the master's change in place", () => {
    const { control, serverSays } = setup();
    serverSays({ allies: true });
    expect(control.sentence()).toBe('Pergunta só em ataques · aliados também');
    expect(control.masterNote()).toBe(
      'O mestre mudou Palavras de Interrupção: pergunta só em ataques, aliados também.',
    );
  });

  it('takes the late echoes of two quick changes as no change of the master and never flickers back', async () => {
    const { control, serverSays, finishes } = setup();
    const first = control.change({ ask: CuttingWordsAsk.ALL });
    const second = control.change({ ask: CuttingWordsAsk.NEVER });
    finishes[0].resolve();
    finishes[1].resolve();
    await first;
    await second;
    serverSays({ ask: CuttingWordsAsk.ALL });
    expect(control.ask()).toBe(CuttingWordsAsk.NEVER);
    expect(control.masterNote()).toBe('');
    serverSays({ ask: CuttingWordsAsk.NEVER });
    expect(control.ask()).toBe(CuttingWordsAsk.NEVER);
    expect(control.masterNote()).toBe('');
  });

  it("still says a value the user never sent as the master's, with no call in flight", async () => {
    const { control, serverSays, answer } = setup();
    const done = control.change({ ask: CuttingWordsAsk.ALL });
    answer().resolve();
    await done;
    serverSays({ ask: CuttingWordsAsk.NEVER });
    expect(control.ask()).toBe(CuttingWordsAsk.NEVER);
    expect(control.masterNote()).toContain('O mestre mudou');
  });

  it('keeps the newer change when the refusal of the older one comes after', async () => {
    const { control, finishes } = setup();
    const first = control.change({ ask: CuttingWordsAsk.ALL });
    const second = control.change({ ask: CuttingWordsAsk.NEVER });
    finishes[0].reject(new Error('down'));
    await first;
    expect(control.ask()).toBe(CuttingWordsAsk.NEVER);
    expect(control.error()).toBe('');
    finishes[1].resolve();
    await second;
    expect(control.ask()).toBe(CuttingWordsAsk.NEVER);
  });

  it("shows a master's change made during the user's call once the call ends, and names the real value on a refusal", async () => {
    const { control, serverSays, answer } = setup(CuttingWordsAsk.ONLY_ATTACKS, false);
    const done = control.change({ ask: CuttingWordsAsk.ALL });
    serverSays({ ask: CuttingWordsAsk.NEVER });
    answer().reject(new Error('down'));
    await done;
    expect(control.ask()).toBe(CuttingWordsAsk.NEVER);
    expect(control.error()).toBe(
      'Não deu para salvar. O servidor não respondeu, e "Perguntar" voltou a "Nunca". Tente de novo.',
    );
  });

  it("does not hide a master's change made while the user's call is in the air", async () => {
    const { control, serverSays, answer } = setup(CuttingWordsAsk.ONLY_ATTACKS, false);
    const done = control.change({ allies: true });
    serverSays({ ask: CuttingWordsAsk.NEVER });
    answer().resolve();
    await done;
    expect(control.ask()).toBe(CuttingWordsAsk.NEVER);
  });

  it('keeps no sent value after the last call: a later master change is said', async () => {
    const { control, serverSays, answer } = setup(CuttingWordsAsk.ONLY_ATTACKS, false);
    const done = control.change({ ask: CuttingWordsAsk.ALL });
    answer().resolve();
    await done;
    serverSays({ ask: CuttingWordsAsk.ALL });
    serverSays({ ask: CuttingWordsAsk.NEVER });
    serverSays({ ask: CuttingWordsAsk.ALL });
    expect(control.masterNote()).toContain('O mestre mudou');
  });

  it('takes the late echo of a saved change and then the next one as no change of the master', async () => {
    const { control, serverSays, finishes } = setup();
    const first = control.change({ ask: CuttingWordsAsk.ALL });
    serverSays({ ask: CuttingWordsAsk.ALL });
    const second = control.change({ ask: CuttingWordsAsk.NEVER });
    finishes[0].resolve();
    await first;
    expect(control.status()).toBe('Salvando...');
    finishes[1].resolve();
    await second;
    expect(control.ask()).toBe(CuttingWordsAsk.NEVER);
    serverSays({ ask: CuttingWordsAsk.ALL });
    serverSays({ ask: CuttingWordsAsk.NEVER });
    expect(control.masterNote()).toBe('');
    expect(control.status()).toBe('Com "Nunca", nenhuma janela abre.');
  });

  it('says "Salvo" for a second quick change whose echo of the first comes after both calls ended', async () => {
    const { control, serverSays, finishes } = setup();
    const first = control.change({ ask: CuttingWordsAsk.ALL });
    finishes[0].resolve();
    await first;
    const second = control.change({ allies: true });
    finishes[1].resolve();
    await second;
    serverSays({ ask: CuttingWordsAsk.ALL });
    serverSays({ allies: true });
    expect(control.masterNote()).toBe('');
    expect(control.status()).toBe('Salvo. Vale a partir da próxima jogada.');
  });

  it("keeps the first setting's saved change when the call of the second one is refused", async () => {
    const { control, serverSays, finishes } = setup();
    const first = control.change({ ask: CuttingWordsAsk.ALL });
    const second = control.change({ allies: true });
    finishes[0].resolve();
    finishes[1].reject(new Error('down'));
    await first;
    await second;
    expect(control.ask()).toBe(CuttingWordsAsk.ALL);
    expect(control.allies()).toBe(false);
    serverSays({ ask: CuttingWordsAsk.ALL });
    expect(control.masterNote()).toBe('');
    expect(control.ask()).toBe(CuttingWordsAsk.ALL);
  });

  it('says "Salvo" when the echo of the first change comes while the second call is in the air', async () => {
    const { control, serverSays, finishes } = setup();
    const first = control.change({ ask: CuttingWordsAsk.ALL });
    finishes[0].resolve();
    await first;
    const second = control.change({ ask: CuttingWordsAsk.NEVER });
    serverSays({ ask: CuttingWordsAsk.ALL });
    finishes[1].resolve();
    await second;
    expect(control.ask()).toBe(CuttingWordsAsk.NEVER);
    serverSays({ ask: CuttingWordsAsk.NEVER });
    expect(control.masterNote()).toBe('');
    expect(control.status()).toBe('Com "Nunca", nenhuma janela abre.');
    const third = control.change({ ask: CuttingWordsAsk.ONLY_ATTACKS });
    finishes[2].resolve();
    await third;
    serverSays({ ask: CuttingWordsAsk.ONLY_ATTACKS });
    expect(control.masterNote()).toBe('');
    expect(control.status()).toBe('Salvo. Vale a partir da próxima jogada.');
  });
});
