import { computed, signal, untracked } from '@angular/core';

import { CuttingWordsAsk } from '../../../gen/meurpg/characters/v1/characters_pb';
import type { CombatantCuttingWords } from '../../../gen/meurpg/play/v1/combat_pb';
import {
  type CuttingWordsChange,
  askLabel,
  cuttingWordsSentence,
  effectiveAsk,
  masterChangedNote,
} from '../characters/cutting-words';

/** The status the sheet reads, on the page from the start. */
export const STATUS_REST = 'Vale a partir da próxima jogada.';
const STATUS_SAVED = 'Salvo. Vale a partir da próxima jogada.';
const STATUS_WINDOW =
  'Salvo. A janela aberta agora fica como abriu: o ajuste vale a partir da próxima jogada.';
const STATUS_NEVER = 'Com "Nunca", nenhuma janela abre.';
const STATUS_BUSY = 'Salvando...';

interface Settings {
  readonly ask: CuttingWordsAsk;
  readonly allies: boolean;
}

/**
 * The state of one bard's Cutting Words settings in the combat view: what the sheet and the row show (the combatant's value,
 * or the user's own change while it is in the air), the status line, the refusal and the master's change. The combatant's
 * value is the truth; the control only holds the user's change until the server answers and the combat says it.
 */
export class CuttingWordsControl {
  private readonly mine = signal<{ ask?: CuttingWordsAsk; allies?: boolean }>({});
  private readonly inFlight = signal(0);
  private readonly savedFlag = signal(false);
  private last: Settings | null = null;

  /** The refusal, worded with the real value the control went back to; empty when there is none. */
  readonly error = signal('');
  /** What the master changed, for the visually hidden status; empty until they do. */
  readonly masterNote = signal('');
  readonly busy = computed(() => this.inFlight() > 0);

  readonly ask = computed(() => this.mine().ask ?? this.read().ask);
  readonly allies = computed(() => this.mine().allies ?? this.read().allies);
  /** The row's sentence: "Pergunta só em ataques · aliados também". */
  readonly sentence = computed(() => cuttingWordsSentence(this.ask(), this.allies()));
  readonly status = computed(() => {
    if (this.busy()) {
      return STATUS_BUSY;
    }
    if (this.savedFlag() && this.windowOpen()) {
      return STATUS_WINDOW;
    }
    if (this.ask() === CuttingWordsAsk.NEVER) {
      return STATUS_NEVER;
    }
    return this.savedFlag() ? STATUS_SAVED : STATUS_REST;
  });

  constructor(
    private readonly source: () => CombatantCuttingWords | undefined,
    private readonly save: (change: CuttingWordsChange) => Promise<void>,
    private readonly windowOpen: () => boolean,
  ) {}

  private read(): Settings {
    const s = this.source();
    return { ask: effectiveAsk(s?.ask ?? CuttingWordsAsk.UNSPECIFIED), allies: s?.allies ?? false };
  }

  /** The user changes a setting: it shows at once, the call goes, and a refusal puts it back. */
  async change(change: CuttingWordsChange): Promise<void> {
    const before: Settings = { ask: this.ask(), allies: this.allies() };
    const asked = {
      ...(change.ask !== undefined && change.ask !== before.ask ? { ask: change.ask } : {}),
      ...(change.allies !== undefined && change.allies !== before.allies
        ? { allies: change.allies }
        : {}),
    };
    if (Object.keys(asked).length === 0) {
      return;
    }
    this.error.set('');
    this.masterNote.set('');
    this.savedFlag.set(false);
    this.mine.update((m) => ({ ...m, ...asked }));
    this.inFlight.update((n) => n + 1);
    try {
      await this.save(asked);
      this.savedFlag.set(true);
    } catch {
      this.mine.update((m) => without(m, ['ask', 'allies'].filter((k) => k in asked) as Key[]));
      this.error.set(refusal(asked, before));
    } finally {
      this.inFlight.update((n) => n - 1);
    }
  }

  /** Reads the combatant's value again: the user's own change is dropped once the combat says it, and a change the user did not
   * make is the master's, said in place. Call it whenever the combatant's value may have changed. */
  sync(): void {
    const now = this.read();
    untracked(() => {
      const prev = this.last;
      this.last = now;
      const mine = this.mine();
      const settled = this.settle(mine, now, prev);
      if (settled.foreign) {
        this.masterNote.set(masterChangedNote(now.ask, now.allies));
        this.savedFlag.set(false);
      }
      if (settled.keep !== mine) {
        this.mine.set(settled.keep);
      }
    });
  }

  private settle(
    mine: { ask?: CuttingWordsAsk; allies?: boolean },
    now: Settings,
    prev: Settings | null,
  ): { keep: { ask?: CuttingWordsAsk; allies?: boolean }; foreign: boolean } {
    let keep = mine;
    let foreign = false;
    for (const key of ['ask', 'allies'] as const) {
      const changed = prev !== null && prev[key] !== now[key];
      if (mine[key] === undefined) {
        foreign ||= changed;
      } else if (mine[key] === now[key]) {
        keep = without(keep, [key]);
      } else if (changed && !this.busy()) {
        keep = without(keep, [key]);
        foreign = true;
      }
    }
    return { keep, foreign };
  }
}

type Key = 'ask' | 'allies';

function without(
  m: { ask?: CuttingWordsAsk; allies?: boolean },
  keys: readonly Key[],
): { ask?: CuttingWordsAsk; allies?: boolean } {
  const rest = { ...m };
  for (const k of keys) {
    delete rest[k];
  }
  return rest;
}

/** The danger notice: what was not saved and the real value the control went back to. */
function refusal(asked: CuttingWordsChange, before: Settings): string {
  const name =
    asked.ask !== undefined
      ? `"Perguntar" voltou a "${askLabel(before.ask)}"`
      : `"Também nas jogadas de aliados" voltou a ${before.allies ? 'ligado' : 'desligado'}`;
  return `Não deu para salvar. O servidor não respondeu, e ${name}. Tente de novo.`;
}
