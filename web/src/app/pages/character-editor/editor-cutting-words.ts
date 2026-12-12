import { signal } from '@angular/core';

import { type CuttingWordsClient, alliesRefusal } from '../../core/characters/cutting-words';
import type { EditorPicks } from './editor-picks';
import type { PageState } from './editor-state';
import type { WritableSignal } from '@angular/core';

/**
 * The editor's "Também nas jogadas de aliados": a saved sheet that has Palavras de Interrupção changes it at once through
 * `SetCuttingWords` (only `allies`). The sheet revision the editor holds moves only by its own writes: the revision the call
 * returns is taken when it is the held one plus one (only the switch wrote) or the held one (nothing changed); a higher one
 * means someone else wrote in between, so the editor keeps its own and the next save shows the conflict. The subsection shows
 * only for a stored sheet that has the feature. The save never sends the value.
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
      // Held+1: only this write happened, so the next save must send it. Anything higher is a foreign write: keep ours.
      // The API returns only a revision, so a foreign write landing at exactly held+1 while this call changes nothing
      // cannot be told from this editor's own write: it is read as ours.
      this.host.state.update((cur) =>
        cur.status === 'ready' && (revision === cur.revision + 1 || revision === cur.revision)
          ? { ...cur, revision }
          : cur,
      );
    } catch {
      this.host.picks.cuttingWordsAllies.set(before);
      this.error.set(alliesRefusal(before));
    } finally {
      this.busy.set(false);
    }
  }
}
