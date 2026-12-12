import { signal } from '@angular/core';

import { type CuttingWordsClient, alliesRefusal } from '../../core/characters/cutting-words';
import type { EditorPicks } from './editor-picks';
import type { PageState } from './editor-state';
import type { WritableSignal } from '@angular/core';

/**
 * The editor's "Também nas jogadas de aliados": a saved sheet that has Palavras de Interrupção changes it at once through
 * `SetCuttingWords` (only `allies`). The sheet revision the editor holds moves only by its own saves: the revision the call
 * returns is not taken, so a write of someone else in between still shows as a conflict at the next save. The subsection shows only for a stored sheet that has the feature. The save never sends the value.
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
      // The revision the call returns is not adopted: the editor's own writes are what move the revision it holds.
      await this.host.client.change(s.campaignId, s.characterId, { allies: on });
    } catch {
      this.host.picks.cuttingWordsAllies.set(before);
      this.error.set(alliesRefusal(before));
    } finally {
      this.busy.set(false);
    }
  }
}
