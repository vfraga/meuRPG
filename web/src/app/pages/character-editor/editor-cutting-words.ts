import { signal } from '@angular/core';

import { type CuttingWordsClient, alliesRefusal } from '../../core/characters/cutting-words';
import type { EditorPicks } from './editor-picks';
import type { PageState } from './editor-state';
import type { WritableSignal } from '@angular/core';

/**
 * The editor's "Também nas jogadas de aliados": a saved sheet that has Palavras de Interrupção changes it at once through
 * `SetCuttingWords` (only `allies`), and the editor keeps its sheet revision in step with the answer, so the next save is
 * no conflict. The subsection shows only for a stored sheet that has the feature. The save never sends the value.
 */
export class EditorCuttingWords {
  readonly busy = signal(false);
  /** The refusal, said under the switch; empty when there is none. */
  readonly error = signal('');

  constructor(
    private readonly host: {
      readonly state: WritableSignal<PageState>;
      readonly picks: EditorPicks;
      readonly client: CuttingWordsClient;
    },
  ) {}

  get allies(): boolean {
    return this.host.picks.cuttingWordsAllies();
  }

  async toggle(on: boolean): Promise<void> {
    const s = this.host.state();
    if (s.status !== 'ready' || s.characterId === null || this.busy()) {
      return;
    }
    const before = this.allies;
    this.error.set('');
    this.busy.set(true);
    this.host.picks.cuttingWordsAllies.set(on);
    try {
      const revision = await this.host.client.change(s.campaignId, s.characterId, { allies: on });
      this.host.state.update((cur) => (cur.status === 'ready' ? { ...cur, revision } : cur));
    } catch {
      this.host.picks.cuttingWordsAllies.set(before);
      this.error.set(alliesRefusal(before));
    } finally {
      this.busy.set(false);
    }
  }
}
