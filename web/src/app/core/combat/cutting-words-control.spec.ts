import { create } from '@bufbuild/protobuf';
import { signal } from '@angular/core';

import { CuttingWordsAsk } from '../../../gen/meurpg/characters/v1/characters_pb';
import {
  type CombatantCuttingWords,
  CombatantCuttingWordsSchema,
} from '../../../gen/meurpg/play/v1/combat_pb';
import type { CuttingWordsChange } from '../characters/cutting-words';
import { nextTurn } from '../../../test-settle';
import { CuttingWordsControl } from './cutting-words-control';

function setup(ask = CuttingWordsAsk.ONLY_ATTACKS, allies = false) {
  const source = signal<CombatantCuttingWords | undefined>(
    create(CombatantCuttingWordsSchema, { ask, allies, usesLeft: 3 }),
  );
  const open = signal(false);
  const calls: CuttingWordsChange[] = [];
  const taken: CuttingWordsChange[] = [];
  const finishes: { resolve: () => void; reject: (e: Error) => void }[] = [];
  /** What the combat says when it is read after the last call (the next one is taken; none: the server holds what the calls sent). */
  const reads: Partial<{ ask: CuttingWordsAsk; allies: boolean }>[] = [];
  let rereads = 0;
  /** What the page's read answers: applied, not applied or failed. */
  const read = { result: 'applied' as 'applied' | 'dropped' | 'throws' };
  const control = new CuttingWordsControl(
    () => source(),
    (change) => {
      calls.push(change);
      return new Promise<void>((resolve, reject) => {
        finishes.push({
          resolve: () => {
            taken.push(change);
            resolve();
          },
          reject,
        });
      });
    },
    () => open(),
    () => {
      rereads++;
      if (read.result === 'throws') {
        return Promise.reject(new Error('read failed'));
      }
      if (read.result === 'dropped') {
        return Promise.resolve(false);
      }
      const next = reads.shift() ?? Object.assign({}, ...taken);
      source.update((s) => create(CombatantCuttingWordsSchema, { ...s!, ...next }));
      return Promise.resolve(true);
    },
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
    reads,
    read,
    rereads: () => rereads,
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
    control.sync();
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
    control.sync();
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
    control.sync();
    expect(control.status()).toBe('Com "Nunca", nenhuma janela abre.');
    expect(control.sentence()).toBe('Não pergunta');
  });

  it('puts "Perguntar" back and names the real value when the server refuses', async () => {
    const { control, answer } = setup();
    const done = control.change({ ask: CuttingWordsAsk.NEVER });
    answer().reject(new Error('down'));
    await done;
    control.sync();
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
    control.sync();
    expect(control.allies()).toBe(false);
    expect(control.error()).toBe(
      'Não deu para salvar. O servidor não respondeu, e "Também nas jogadas de aliados" voltou a desligado. Tente de novo.',
    );
  });

  it('takes its own change, read after the call, as no change of the master', async () => {
    const { control, reads, answer } = setup();
    const done = control.change({ ask: CuttingWordsAsk.ALL });
    reads.push({ ask: CuttingWordsAsk.ALL });
    answer().resolve();
    await done;
    control.sync();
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

  it('sends one call at a time, only the latest value of a setting next, and reads the combat after the last', async () => {
    const { control, calls, finishes, rereads, reads } = setup();
    const a = control.change({ ask: CuttingWordsAsk.ALL });
    const b = control.change({ ask: CuttingWordsAsk.NEVER });
    const c = control.change({ ask: CuttingWordsAsk.ONLY_ATTACKS, allies: true });
    expect(calls).toEqual([{ ask: CuttingWordsAsk.ALL }]);
    finishes[0].resolve();
    await nextTurn();
    expect(calls[1]).toEqual({ ask: CuttingWordsAsk.ONLY_ATTACKS, allies: true });
    expect(rereads()).toBe(0);
    expect(control.busy()).toBe(true);
    reads.push({ ask: CuttingWordsAsk.ONLY_ATTACKS, allies: true });
    finishes[1].resolve();
    await Promise.all([a, b, c]);
    control.sync();
    expect(rereads()).toBe(1);
    expect(control.busy()).toBe(false);
    expect(control.masterNote()).toBe('');
  });

  it("says the master's change that equals the user's first quick change, whatever the player read before", async () => {
    const { control, serverSays, finishes, reads } = setup(CuttingWordsAsk.NEVER);
    const a = control.change({ ask: CuttingWordsAsk.ALL });
    const b = control.change({ ask: CuttingWordsAsk.ONLY_ATTACKS });
    finishes[0].resolve();
    await nextTurn();
    serverSays({ ask: CuttingWordsAsk.ALL });
    expect(control.ask()).toBe(CuttingWordsAsk.ONLY_ATTACKS);
    finishes[1].resolve();
    reads.push({ ask: CuttingWordsAsk.ALL }); // the master wrote ALL after the user's last write
    await a;
    control.sync();
    await b;
    control.sync();
    expect(control.masterNote()).toContain('O mestre mudou');
    expect(control.ask()).toBe(CuttingWordsAsk.ALL);
  });

  it('shows the latest value and says no false note while quick changes go, with no flicker', async () => {
    const { control, serverSays, finishes, reads } = setup();
    const b = control.change({ ask: CuttingWordsAsk.ALL });
    const c = control.change({ ask: CuttingWordsAsk.NEVER });
    const seen: CuttingWordsAsk[] = [];
    const watch = () => seen.push(control.ask());
    watch();
    serverSays({ ask: CuttingWordsAsk.ALL });
    watch();
    finishes[0].resolve();
    await nextTurn();
    serverSays({ ask: CuttingWordsAsk.ALL });
    watch();
    reads.push({ ask: CuttingWordsAsk.NEVER });
    finishes[1].resolve();
    await b;
    control.sync();
    await c;
    control.sync();
    watch();
    expect(seen).toEqual(Array(4).fill(CuttingWordsAsk.NEVER));
    expect(control.masterNote()).toBe('');
  });

  it('ignores the snapshots between the last call and the read after it', async () => {
    const { control, serverSays, answer, reads } = setup();
    const done = control.change({ ask: CuttingWordsAsk.ALL });
    reads.push({ ask: CuttingWordsAsk.ALL });
    answer().resolve();
    serverSays({ ask: CuttingWordsAsk.NEVER }); // before the read has been applied
    await done;
    control.sync();
    expect(control.ask()).toBe(CuttingWordsAsk.ALL);
    expect(control.masterNote()).toBe('');
  });

  it("still says a value the user never sent as the master's, with no call in flight", async () => {
    const { control, serverSays, answer } = setup();
    const done = control.change({ ask: CuttingWordsAsk.ALL });
    answer().resolve();
    await done;
    control.sync();
    serverSays({ ask: CuttingWordsAsk.NEVER });
    expect(control.ask()).toBe(CuttingWordsAsk.NEVER);
    expect(control.masterNote()).toContain('O mestre mudou');
  });

  it('drops the queue on a refusal and names the latest snapshot', async () => {
    const { control, calls, finishes, serverSays } = setup();
    const a = control.change({ ask: CuttingWordsAsk.ALL });
    const b = control.change({ ask: CuttingWordsAsk.NEVER });
    serverSays({ ask: CuttingWordsAsk.ONLY_ATTACKS });
    finishes[0].reject(new Error('down'));
    await a;
    control.sync();
    await b;
    control.sync();
    expect(calls.length).toBe(1);
    expect(control.ask()).toBe(CuttingWordsAsk.ONLY_ATTACKS);
    expect(control.error()).toContain('voltou a "Só em ataques"');
    expect(control.busy()).toBe(false);
    expect(control.masterNote()).toBe('');
  });

  it("shows a master's change made during the user's refused call, and names it", async () => {
    const { control, reads, answer } = setup(CuttingWordsAsk.ONLY_ATTACKS, false);
    const done = control.change({ ask: CuttingWordsAsk.ALL });
    reads.push({ ask: CuttingWordsAsk.NEVER });
    answer().reject(new Error('down'));
    await done;
    control.sync();
    expect(control.ask()).toBe(CuttingWordsAsk.NEVER);
    expect(control.masterNote()).toContain('O mestre mudou');
  });

  it("does not hide a master's change of another setting made while the user's call is in the air", async () => {
    const { control, reads, answer } = setup(CuttingWordsAsk.ONLY_ATTACKS, false);
    const done = control.change({ allies: true });
    reads.push({ ask: CuttingWordsAsk.NEVER, allies: true });
    answer().resolve();
    await done;
    control.sync();
    expect(control.ask()).toBe(CuttingWordsAsk.NEVER);
    expect(control.masterNote()).toContain('O mestre mudou');
  });

  it('keeps no sent value after the last call: a later master change is said', async () => {
    const { control, serverSays, answer } = setup(CuttingWordsAsk.ONLY_ATTACKS, false);
    const done = control.change({ ask: CuttingWordsAsk.ALL });
    answer().resolve();
    await done;
    control.sync();
    serverSays({ ask: CuttingWordsAsk.ALL });
    expect(control.masterNote()).toBe('');
    serverSays({ ask: CuttingWordsAsk.NEVER });
    expect(control.masterNote()).toContain('O mestre mudou');
  });

  it("keeps the first setting's saved change when the call of the second one is refused", async () => {
    const { control, finishes, reads } = setup();
    const first = control.change({ ask: CuttingWordsAsk.ALL });
    const second = control.change({ allies: true });
    finishes[0].resolve();
    await nextTurn();
    reads.push({ ask: CuttingWordsAsk.ALL });
    finishes[1].reject(new Error('down'));
    await first;
    control.sync();
    await second;
    control.sync();
    expect(control.ask()).toBe(CuttingWordsAsk.ALL);
    expect(control.allies()).toBe(false);
    expect(control.masterNote()).toBe('');
  });

  describe.each([['dropped'], ['throws']] as const)(
    'when the read after the calls is %s',
    (result) => {
      it('keeps the values the user sent, says no master change and is idle', async () => {
        const { control, serverSays, read, answer } = setup();
        read.result = result;
        const done = control.change({ ask: CuttingWordsAsk.ALL });
        answer().resolve();
        await done;
        control.sync();
        expect(control.busy()).toBe(false);
        expect(control.ask()).toBe(CuttingWordsAsk.ALL);
        expect(control.masterNote()).toBe('');
        expect(control.error()).toBe('');
        expect(control.status()).toBe('Salvo. Vale a partir da próxima jogada.');
        serverSays({ ask: CuttingWordsAsk.ALL });
        expect(control.masterNote()).toBe('');
        expect(control.ask()).toBe(CuttingWordsAsk.ALL);
      });

      it('compares the next snapshot that differs from what is shown as the master change', async () => {
        const { control, serverSays, read, answer } = setup();
        read.result = result;
        const done = control.change({ ask: CuttingWordsAsk.ALL });
        answer().resolve();
        await done;
        serverSays({ ask: CuttingWordsAsk.NEVER });
        expect(control.ask()).toBe(CuttingWordsAsk.NEVER);
        expect(control.masterNote()).toContain('O mestre mudou');
      });

      it("compares the master's snapshot that is applied while the control still runs the read after its calls", async () => {
        const { control, serverSays, read, answer } = setup();
        read.result = result;
        const done = control.change({ ask: CuttingWordsAsk.ALL });
        answer().resolve();
        // The master's read lands before the read after the calls ends: the control runs, so it is ignored for now.
        serverSays({ ask: CuttingWordsAsk.NEVER });
        await done;
        control.sync();
        expect(control.masterNote()).toContain('O mestre mudou');
        expect(control.ask()).toBe(CuttingWordsAsk.NEVER);
      });
    },
  );

  describe('rebase', () => {
    it('clears the master note', () => {
      const { control, serverSays } = setup();
      serverSays({ ask: CuttingWordsAsk.ALL });
      expect(control.masterNote()).toContain('O mestre mudou');
      control.rebase();
      expect(control.masterNote()).toBe('');
      expect(control.ask()).toBe(CuttingWordsAsk.ALL);
    });

    it('takes the shown value as the baseline: the next snapshot is compared to it', () => {
      const { control, serverSays } = setup();
      serverSays({ ask: CuttingWordsAsk.ALL });
      control.rebase();
      serverSays({ ask: CuttingWordsAsk.ALL });
      expect(control.masterNote()).toBe('');
      serverSays({ ask: CuttingWordsAsk.NEVER });
      expect(control.masterNote()).toContain('O mestre mudou');
    });

    it('clears the note but leaves the baseline while the calls run', async () => {
      const { control, serverSays, answer, reads } = setup();
      serverSays({ ask: CuttingWordsAsk.ALL });
      const done = control.change({ allies: true });
      control.rebase();
      expect(control.masterNote()).toBe('');
      reads.push({ ask: CuttingWordsAsk.NEVER, allies: true });
      answer().resolve();
      await done;
      control.sync();
      expect(control.masterNote()).toContain('O mestre mudou');
    });
  });
});
