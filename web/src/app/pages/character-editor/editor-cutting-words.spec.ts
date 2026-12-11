import { signal } from '@angular/core';
import { describe, expect, it, vi } from 'vitest';

import type { CuttingWordsClient } from '../../core/characters/cutting-words';
import { EditorCuttingWords } from './editor-cutting-words';
import { EditorPicks } from './editor-picks';
import type { PageState } from './editor-state';

function make(state: Partial<PageState> & { status: string }, hasFeature: boolean) {
  const picks = new EditorPicks(() => new Map());
  picks.hasCuttingWords.set(hasFeature);
  const change = vi.fn(() => Promise.resolve(5));
  const cw = new EditorCuttingWords({
    state: signal(state as PageState),
    picks,
    client: { change } as unknown as CuttingWordsClient,
  });
  return { cw, change, picks };
}

describe('EditorCuttingWords', () => {
  it('is disabled on a new character', async () => {
    const { cw, change } = make(
      { status: 'ready', campaignId: 'c', characterId: null } as never,
      true,
    );
    expect(cw.canSet()).toBe(false);
    await cw.toggle(true);
    expect(change).not.toHaveBeenCalled();
  });

  it('is disabled when the stored sheet has no Palavras de Interrupção', async () => {
    const { cw, change } = make(
      { status: 'ready', campaignId: 'c', characterId: 'x' } as never,
      false,
    );
    expect(cw.canSet()).toBe(false);
    await cw.toggle(true);
    expect(change).not.toHaveBeenCalled();
  });

  it('is enabled on a saved sheet with the feature', () => {
    const { cw } = make({ status: 'ready', campaignId: 'c', characterId: 'x' } as never, true);
    expect(cw.canSet()).toBe(true);
  });
});
