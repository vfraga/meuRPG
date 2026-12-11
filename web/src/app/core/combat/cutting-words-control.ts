import { computed, signal, untracked } from '@angular/core';

import { CuttingWordsAsk } from '../../../gen/meurpg/characters/v1/characters_pb';
import type { CombatantCuttingWords } from '../../../gen/meurpg/play/v1/combat_pb';
import {
  ALLIES_SWITCH,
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
 * The state of one bard's Cutting Words settings in the combat view: what the sheet and the row show (the combatant's value,
 * or the user's own change until the combat echoes it), the status line, the refusal and the master's change. The combatant's
 * value is the truth; the control only holds what the user sent, so it never flickers back and a late echo of it is not read
 * as the master's change.
 */
export class CuttingWordsControl {
  private readonly mine = signal<Mine>({});
  private readonly inFlight = signal(0);
  private readonly savedFlag = signal(false);
  private last: Settings | null = null;
  /** What the combatant showed before the user's first change not echoed yet, or the last echo of one: the value that means "the rest is not echoed yet". */
  private readonly base: Mine = {};
  /** The values the user sent and the combat has not echoed yet, oldest first: an echo of one is not the master's change. */
  private readonly sent: { ask: CuttingWordsAsk[]; allies: boolean[] } = { ask: [], allies: [] };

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
    const shown: Settings = { ask: this.ask(), allies: this.allies() };
    const server = this.read();
    const asked: Mine = {};
    for (const k of KEYS) {
      if (change[k] !== undefined && change[k] !== shown[k]) {
        Object.assign(asked, { [k]: change[k] });
        (this.sent[k] as unknown[]).push(change[k]);
        Object.assign(this.base, { [k]: this.base[k] ?? server[k] });
      }
    }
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
      this.refuse(asked);
    } finally {
      this.inFlight.update((n) => n - 1);
      if (this.inFlight() === 0) {
        this.settleAfterCalls();
      }
    }
  }

  /** A refusal: the value goes back to the combatant's, unless a newer change of the same setting is in the air. */
  private refuse(asked: Mine): void {
    const mine = this.mine();
    const reverted = KEYS.filter((k) => k in asked && mine[k] === asked[k]);
    for (const k of KEYS.filter((key) => key in asked)) {
      const at = (this.sent[k] as unknown[]).lastIndexOf(asked[k]);
      if (at >= 0) {
        this.sent[k].splice(at, 1);
      }
    }
    if (reverted.length > 0) {
      this.mine.set(without(mine, reverted));
      this.error.set(refusal(asked, { ask: this.ask(), allies: this.allies() }));
    }
  }

  /** The last call is over. A value the user sent and the combat has not echoed yet stays (the combat still shows what it showed
   * before, or an earlier value the user sent); anything else the combat shows, the master's change included, is shown. */
  private settleAfterCalls(): void {
    const now = this.read();
    const mine = this.mine();
    const dropped = KEYS.filter((k) => {
      const sent: unknown[] = this.sent[k];
      return !(sent.length > 0 && (sent.includes(now[k]) || now[k] === this.base[k]));
    });
    this.release(dropped);
    this.mine.set(without(mine, dropped));
  }

  private release(keys: readonly Key[]): void {
    for (const k of keys) {
      this.sent[k].length = 0;
      delete this.base[k];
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
      const gone: Key[] = [];
      let foreign = false;
      for (const k of KEYS) {
        const sent: unknown[] = this.sent[k];
        if (mine[k] !== undefined && mine[k] === now[k]) {
          gone.push(k);
        } else if (prev === null || prev[k] === now[k]) {
          continue;
        } else if (sent.includes(now[k])) {
          // An echo of an earlier value the user sent: neither the master's nor a reason to flicker back.
          sent.splice(0, sent.indexOf(now[k]) + 1);
          Object.assign(this.base, { [k]: now[k] });
        } else if (mine[k] === undefined || !this.busy()) {
          gone.push(k);
          foreign = true;
        }
      }
      this.release(gone);
      if (gone.length > 0) {
        this.mine.set(without(mine, gone));
      }
      if (foreign) {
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
  const name =
    asked.ask !== undefined
      ? `"Perguntar" voltou a "${askLabel(before.ask)}"`
      : `"${ALLIES_SWITCH}" voltou a ${before.allies ? 'ligado' : 'desligado'}`;
  return `Não deu para salvar. O servidor não respondeu, e ${name}. Tente de novo.`;
}
