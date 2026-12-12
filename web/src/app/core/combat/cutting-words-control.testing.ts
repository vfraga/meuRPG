import { create } from '@bufbuild/protobuf';
import { signal } from '@angular/core';

import { CuttingWordsAsk } from '../../../gen/meurpg/characters/v1/characters_pb';
import {
  type CombatantCuttingWords,
  CombatantCuttingWordsSchema,
} from '../../../gen/meurpg/play/v1/combat_pb';
import type { CuttingWordsChange } from '../characters/cutting-words';
import { CuttingWordsControl } from './cutting-words-control';

/** A control with a fake server: the specs answer each call themselves. */
export function setup(ask = CuttingWordsAsk.ONLY_ATTACKS, allies = false) {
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
