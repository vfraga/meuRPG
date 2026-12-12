import { signal } from '@angular/core';
import { describe, expect, it, vi } from 'vitest';

import type { CuttingWordsClient } from '../../core/characters/cutting-words';
import { EditorCuttingWords } from './editor-cutting-words';
import { EditorPicks } from './editor-picks';
import type { PageState } from './editor-state';

function make(change: () => Promise<number>) {
  const picks = new EditorPicks(() => new Map());
  picks.hasCuttingWords.set(true);
  const state = signal({
    status: 'ready',
    campaignId: 'c',
    characterId: 'x',
    revision: 4,
  } as never as PageState);
  const cw = new EditorCuttingWords({
    state,
    picks,
    client: { change: vi.fn(change) } as unknown as CuttingWordsClient,
  });
  return { cw, picks, state };
}

describe('EditorCuttingWords', () => {
  it('keeps the revision it holds when the switch returns more than the next one (another write came in)', async () => {
    const { cw, picks, state } = make(() => Promise.resolve(6));
    // The editor holds 4; another write made 5; the switch call returns 6; the next save must still send 4.
    await cw.toggle(true);
    expect(picks.cuttingWordsAllies()).toBe(true);
    expect((state() as { revision: number }).revision).toBe(4);
    expect(cw.error()).toBe('');
  });

  it('takes the revision when the switch returns the next one or the same one', async () => {
    const next = make(() => Promise.resolve(5));
    await next.cw.toggle(true);
    expect((next.state() as { revision: number }).revision).toBe(5);
    const same = make(() => Promise.resolve(4));
    await same.cw.toggle(true);
    expect((same.state() as { revision: number }).revision).toBe(4);
  });

  it('puts the switch back and says it in its own words when the server does not answer', async () => {
    const { cw, picks } = make(() => Promise.reject(new Error('down')));
    await cw.toggle(true);
    expect(picks.cuttingWordsAllies()).toBe(false);
    expect(cw.error()).toBe(
      'Não deu para salvar. O servidor não respondeu, e "Também nas jogadas de aliados" voltou a desligado. Tente de novo.',
    );
  });
});
