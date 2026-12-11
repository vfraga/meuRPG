import { computed, signal, untracked } from '@angular/core';

import { CuttingWordsAsk } from '../../../gen/meurpg/characters/v1/characters_pb';
import type { CombatantCuttingWords } from '../../../gen/meurpg/play/v1/combat_pb';
import {
  alliesRefusal,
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

type Key = 'ask' | 'allies';
const KEYS: readonly Key[] = ['ask', 'allies'];
type Mine = { ask?: CuttingWordsAsk; allies?: boolean };

/**
 * The state of one bard's Cutting Words settings in the combat view: what the sheet and the row show, the status line, the
 * refusal and the master's change. The calls go one at a time (a change made while one is in the air waits, and only the latest
 * value of each setting is sent next), so the server's last write is the user's last change. While any call is in the air or
 * waiting the user's latest value shows and the snapshots of the combat are ignored; when the last call ends the combat is read
 * again, and that snapshot is the truth: what it says that the user did not send last is the master's change.
 */
export class CuttingWordsControl {
  private readonly mine = signal<Mine>({});
  private readonly calling = signal(false);
  private readonly savedFlag = signal(false);
  private last: Settings | null = null;
  /** The latest value of each setting that the server took from the user, until the combat is read after the calls. */
  private readonly sent: Mine = {};
  /** The latest value of each setting asked while a call is in the air: the next call. */
  private pending: Mine | null = null;
  /** The calls and the read after them are running. */
  private running: Promise<void> | null = null;

  /** The refusal, worded with the real value the control went back to; empty when there is none. */
  readonly error = signal('');
  /** What the master changed, for the visually hidden status; empty until they do. */
  readonly masterNote = signal('');
  readonly busy = computed(() => this.calling());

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
    /** Reads the combat again, from a request that starts now; answers once that read is applied. */
    private readonly reread: () => Promise<void> = () => Promise.resolve(),
  ) {}

  private read(): Settings {
    const s = this.source();
    return { ask: effectiveAsk(s?.ask ?? CuttingWordsAsk.UNSPECIFIED), allies: s?.allies ?? false };
  }

  /** The user changes a setting: it shows at once and goes to the server after the calls before it; the answer of the last one
   * is followed by a read of the combat. */
  async change(change: CuttingWordsChange): Promise<void> {
    const shown: Settings = { ask: this.ask(), allies: this.allies() };
    const asked: Mine = {};
    for (const k of KEYS) {
      if (change[k] !== undefined && change[k] !== shown[k]) {
        Object.assign(asked, { [k]: change[k] });
      }
    }
    if (Object.keys(asked).length === 0) {
      return;
    }
    this.error.set('');
    this.masterNote.set('');
    this.savedFlag.set(false);
    this.mine.update((m) => ({ ...m, ...asked }));
    this.pending = { ...this.pending, ...asked };
    this.running ??= this.drain();
    await this.running;
  }

  private async drain(): Promise<void> {
    do {
      this.calling.set(true);
      while (this.pending) {
        const batch = this.pending;
        this.pending = null;
        try {
          await this.save(batch);
          Object.assign(this.sent, batch);
          this.savedFlag.set(true);
        } catch {
          this.refuse(batch);
        }
      }
      this.calling.set(false);
      try {
        await this.reread();
      } catch {
        // The snapshot the screen has is the best there is.
      }
    } while (this.pending);
    this.adopt();
    this.running = null;
  }

  /** A refusal: the settings go back to the combatant's latest value, the calls waiting are dropped. */
  private refuse(batch: Mine): void {
    const asked = { ...batch, ...this.pending };
    this.pending = null;
    this.mine.set(
      without(
        this.mine(),
        KEYS.filter((k) => k in asked),
      ),
    );
    this.error.set(refusal(asked, { ask: this.ask(), allies: this.allies() }));
  }

  /** The combat was read after the last call: its value is the truth. */
  private adopt(): void {
    const now = this.read();
    untracked(() => {
      if (this.compare(now, (k) => this.sent[k])) {
        this.masterNote.set(masterChangedNote(now.ask, now.allies));
        this.savedFlag.set(false);
      }
      this.mine.set({});
      delete this.sent.ask;
      delete this.sent.allies;
    });
  }

  /** Whether a setting of `now` differs from what the control expected: the user's last sent value, else the last snapshot. */
  private compare(now: Settings, sent: (k: Key) => unknown): boolean {
    const prev = this.last;
    this.last = now;
    return KEYS.some((k) => {
      const expected = sent(k) ?? prev?.[k];
      return prev !== null && expected !== undefined && expected !== now[k];
    });
  }

  /** Reads the combatant's value again: a change the user did not make is the master's, said in place. Call it whenever the
   * combatant's value may have changed. While the calls and the read after them run it does nothing: that read says it. */
  sync(): void {
    const now = this.read();
    untracked(() => {
      if (this.running) {
        return;
      }
      if (this.compare(now, () => undefined)) {
        this.masterNote.set(masterChangedNote(now.ask, now.allies));
        this.savedFlag.set(false);
      }
    });
  }
}

function without(m: Mine, keys: readonly Key[]): Mine {
  const rest = { ...m };
  for (const k of keys) {
    delete rest[k];
  }
  return rest;
}

/** The danger notice: what was not saved and the real value the control went back to. */
export function refusal(asked: CuttingWordsChange, before: Settings): string {
  if (asked.ask === undefined) {
    return alliesRefusal(before.allies);
  }
  return `Não deu para salvar. O servidor não respondeu, e "Perguntar" voltou a "${askLabel(before.ask)}". Tente de novo.`;
}
