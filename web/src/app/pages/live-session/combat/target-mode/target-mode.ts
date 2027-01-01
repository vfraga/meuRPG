import { computed, linkedSignal, signal, untracked } from '@angular/core';

import { TARGET_GONE } from '../../../../core/combat/live-distances';
import type { PickMark, PickNote } from '../../../../shared/combat-map/combat-map';
import { type TargetRule, overLimitText } from '../../../../core/combat/cast-flow';
import {
  type PickRow,
  type PickWords,
  NOT_SEEN,
  counts,
  enough,
  pickWords,
  tapped,
} from '../../../../core/combat/target-pick';

/** What the options say of the choice now: the action's name, who is offered and how many. */
export interface PickContent {
  /** "Raio de Fogo": the spell's or the attack's name. */
  readonly name: string;
  readonly rows: readonly PickRow[];
  readonly rule: TargetRule;
  /** The attack's numbers, said once a target is named. */
  readonly detail: string;
  /** An attack aims at an enemy; a heal or a blessing at a creature. */
  readonly foe: boolean;
}

/** The action that waits for its target. */
export interface PickAction {
  /** The action's key (the row says "Escolhendo o alvo"). */
  readonly key: string;
  /** The action's own button, where the focus goes back to. */
  readonly origin: HTMLElement | null;
  /** The master acts for this character: a target it does not see reads "<name> não vê este alvo". */
  readonly by?: string;
  /** Opens the action's sheet: with the picks (the target named, the darts placed), or with none for the list. */
  readonly open: (picks: readonly string[] | null) => void;
  /** The content as the options have it now: read again with each answer. */
  readonly live: () => PickContent;
  /** Why what is on screen offers nothing (`readingOptionsOf`), or `''`. */
  readonly reading: () => string;
}

/** The choice as it is drawn. */
export type PickSession = Omit<PickAction, 'live' | 'reading'> &
  PickContent & { readonly reading: string };

/** Why nobody can be tapped while the options are read. */
const OLD = 'lendo as opções';
const NOBODY = 'Não há ninguém ao alcance.';
/** The picks, and one that went and is still not offered (`''` for none). */
const NONE = { picks: [] as readonly string[], lost: '' };

/**
 * The player's choice of a target on the map (C7-04, C7-05), kept in memory: the action that waits (`session`), the creatures
 * the player tapped (`picks`, one entry per dart) and the chip of the last refusal. It decides nothing of the rules: the rows
 * are what the server offers now, the taps follow the spell's own limits. "Confirmar" opens the action's sheet with the target
 * named, "Escolher na lista" the sheet as it always was.
 */
export class TargetMode {
  private readonly action = signal<PickAction | null>(null);
  readonly session = computed<PickSession | null>(() => {
    const action = this.action();
    if (!action) {
      return null;
    }
    const content = action.live();
    const reading = action.reading();
    const rows = reading
      ? content.rows.map((r) => ({ ...r, reason: OLD, warn: undefined, note: '' }))
      : content.rows;
    return { ...action, ...content, rows, reading };
  });
  readonly reading = computed(() => !!this.session()?.reading);
  /** The picks, kept to who is offered once the options are read; `lost` is the one that went, until it is offered again. */
  private readonly chosen = linkedSignal<PickSession | null, typeof NONE>({
    source: this.session,
    computation: (s, before) => {
      const was = before?.value ?? NONE;
      if (!s || s.reading) {
        return was;
      }
      const offered = new Set(s.rows.filter((r) => !r.reason).map((r) => r.id));
      const picks = was.picks.filter((id) => offered.has(id));
      const lost =
        was.picks.find((id) => !offered.has(id)) ?? (offered.has(was.lost) ? '' : was.lost);
      return picks.length === was.picks.length && lost === was.lost ? was : { picks, lost };
    },
  });
  readonly picks = computed(() => this.chosen().picks);
  /** The chip of the last refusal or warning. It stays through a read, and then says what the new rows say. */
  readonly note = linkedSignal<PickSession | null, PickNote | null>({
    source: this.session,
    computation: (s, before) => {
      const was = before?.value ?? null;
      return s && !s.reading ? untracked(() => this.noteAfter(s, was)) : was;
    },
  });
  /** The chip as the map draws it: none while the options are read, since old ones are never an answer. */
  readonly mapNote = computed(() => (this.reading() ? null : this.note()));
  /** What an answer changed, in the hint's place: nobody is left to tap, or a pick went. */
  readonly said = computed(() => {
    const s = this.session();
    if (!s) {
      return '';
    }
    if (s.rows.length === 0) {
      return NOBODY;
    }
    return this.chosen().lost ? TARGET_GONE : '';
  });

  /** `after` runs once the page has drawn what a change brought (the focus goes back to the action's button). */
  constructor(private readonly after: (run: () => void) => void) {}

  readonly active = computed(() => this.action() !== null);
  /** The creatures of the map, each with its marks, in the server's order. */
  readonly marks = computed<readonly PickMark[] | null>(() => {
    const s = this.session();
    if (!s) {
      return null;
    }
    const n = counts(this.picks());
    const mode = s.rule.kind === 'darts' ? 'darts' : 'target';
    return s.rows.map((r) => ({ ...r, count: n.get(r.id) ?? 0, mode }));
  });
  /** Enough is picked, whether or not it can be confirmed now. */
  readonly picked = computed(() => {
    const s = this.session();
    return !!s && enough(s.rule, this.picks());
  });
  readonly ready = computed(() => this.picked() && !this.reading());
  readonly words = computed<PickWords | null>(() => {
    const s = this.session();
    if (!s) {
      return null;
    }
    return pickWords({
      name: s.name,
      rule: s.rule,
      picks: this.picks(),
      labels: new Map(s.rows.map((r) => [r.id, r.label])),
      detail: s.detail,
      foe: s.foe,
      sides: new Map(s.rows.flatMap((r) => (r.ofSide ? [[r.id, r.ofSide] as const] : []))),
    });
  });
  /** Several marks to place or take back: "Desfazer" is on the bar. */
  readonly several = computed(() => {
    const kind = this.session()?.rule.kind;
    const max = this.session()?.rule.max ?? 0;
    return kind === 'darts' || (kind === 'multi' && (max > 1 || this.picks().length > 1));
  });
  /** The master tapped past the number the slot takes: the bar says it. */
  readonly over = computed(() => {
    const s = this.session();
    return s ? overLimitText(s.rule, this.picks().length) : '';
  });
  /** The spoken counter ("2 de 3 dardos"), for the polite live status. */
  readonly status = computed(() => {
    const s = this.session();
    if (!s) {
      return '';
    }
    if (s.rule.kind === 'darts') {
      return `${this.picks().length} de ${s.rule.max} ${s.rule.rays ? 'raios' : 'dardos'}`;
    }
    const first = this.picks()[0];
    const named = s.rows.find((r) => r.id === first);
    return named ? [`${named.label} é o alvo`, named.ofSide].filter(Boolean).join(', ') : '';
  });

  /** The player picked an action that asks for a target. */
  begin(action: PickAction): void {
    this.action.set(action);
    this.chosen.set(NONE);
    this.note.set(null);
  }

  /** A tap on a creature of the map: a ringed one is chosen, any other says why it cannot be. While the options are read
   * the tap picks nothing: the bar says that it is reading. */
  tap(id: string): void {
    const s = this.session();
    const row = s?.rows.find((r) => r.id === id);
    if (!s || !row || s.reading) {
      return;
    }
    if (row.reason) {
      // What is tapped now is said, in the place of the sentence of a pick that went.
      this.chosen.set({ picks: this.picks(), lost: '' });
      this.note.set(this.refusalNote(s, row));
      return;
    }
    this.chosen.set({ picks: tapped(s.rule, this.picks(), id), lost: '' });
    this.note.set(this.warnedNote(id, this.note()?.id));
  }

  /** "Desfazer": the last dart (or mark) goes. */
  undo(): void {
    this.chosen.set({ picks: this.picks().slice(0, -1), lost: '' });
    this.note.set(this.warnedNote('', this.note()?.id));
  }

  /** Why this creature cannot be tapped. */
  private refusalNote(s: PickSession, row: PickRow): PickNote {
    const text =
      row.reason === NOT_SEEN && s.by ? `${s.by} ${NOT_SEEN}` : `${row.label}: ${row.reason}`;
    return { id: row.id, text };
  }

  /** The note once new rows are read: the same creature's refusal as they give it, else the warning of a pick. */
  private noteAfter(s: PickSession, was: PickNote | null): PickNote | null {
    const row = s.rows.find((r) => r.id === was?.id);
    return row?.reason ? this.refusalNote(s, row) : this.warnedNote('', was?.id);
  }

  /** The chip of a warned creature that is picked: `latest`, else the one the chip already names, else any. */
  private warnedNote(latest = '', shown = ''): PickNote | null {
    const warned = new Map(
      this.session()
        ?.rows.filter((r) => r.warn && this.picks().includes(r.id))
        .map((r) => [r.id, r]),
    );
    const row = warned.get(latest) ?? warned.get(shown) ?? [...warned.values()][0];
    return row ? { id: row.id, text: `${row.label}: ${row.warn}`, warn: true } : null;
  }

  /** "Cancelar": back to the list of actions, the focus on the button that started it. */
  cancel(): void {
    const origin = this.session()?.origin;
    this.clear();
    this.after(() => origin?.focus());
  }

  /** "Confirmar": the action's sheet opens with the target named. */
  confirm(): void {
    const s = this.session();
    if (!s || !this.ready()) {
      return;
    }
    const picks = this.picks();
    this.clear();
    this.after(() => {
      s.origin?.focus();
      s.open(picks);
    });
  }

  /** "Escolher na lista": the sheet as it was, with its list of targets. */
  list(): void {
    const s = this.session();
    if (!s) {
      return;
    }
    this.clear();
    this.after(() => {
      s.origin?.focus();
      s.open(null);
    });
  }

  /** The mode ends without a word (the turn passed, or another action began). */
  clear(): void {
    this.action.set(null);
    this.chosen.set(NONE);
    this.note.set(null);
  }
}
