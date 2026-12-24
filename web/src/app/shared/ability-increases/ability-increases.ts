import {
  ChangeDetectionStrategy,
  Component,
  ElementRef,
  Injector,
  afterNextRender,
  computed,
  effect,
  inject,
  input,
  output,
  signal,
  untracked,
} from '@angular/core';
import { MatButtonModule } from '@angular/material/button';
import { MatIconModule } from '@angular/material/icon';

import type { ChoiceGroup, ChoiceOption } from '../../../gen/meurpg/characters/v1/characters_pb';
import {
  type IncreaseBlock,
  type IncreasePick,
  pointsEach,
  pointsOf,
  splitIncreases,
} from './increase-picks';

type Mode = 'one' | 'two';

/** One ability of a block, as the row shows it. */
interface Row {
  readonly key: string;
  /** The id of the row's score and note, the input's description. */
  readonly id: string;
  readonly name: string;
  readonly picked: boolean;
  /** The note is why the row is off. */
  readonly why: boolean;
  /** Turned off (it can be reached and read, never picked). */
  readonly off: boolean;
  readonly score: string;
  /** The modifier line, or why the row is off. */
  readonly note: string;
}

interface BlockView {
  readonly key: string;
  readonly id: string;
  /** "Druida · nível 4". */
  readonly of: string;
  readonly done: boolean;
  /** What the manual bonuses pay of a block with nothing left to choose. */
  readonly paid: string;
  readonly folded: boolean;
  /** "Sabedoria 16 → 18", the folded line. */
  readonly result: string;
  /** Points owed: 1 has no choice of form. */
  readonly owed: number;
  readonly mode: Mode;
  readonly rows: readonly Row[];
}

const slug = (key: string) => key.replace(/[^a-z0-9]+/gi, '-');
const signed = (n: number) => (n < 0 ? `−${-n}` : `+${n}`);

/**
 * The Ability Score Improvement blocks (#1704), one for each increase the classes reached: the editor's "Habilidades"
 * step and "Completar escolhas pendentes". It shows what `PreviewChoices` says (the points owed, the scores with the
 * race, the room and the reasons) and reports a pick only when it is whole (one ability with all the points, or two
 * with one each): the page keeps the picks, asks the server again and saves them.
 */
@Component({
  selector: 'app-ability-increases',
  imports: [MatButtonModule, MatIconModule],
  templateUrl: './ability-increases.html',
  styleUrl: './ability-increases.scss',
  changeDetection: ChangeDetectionStrategy.OnPush,
})
export class AbilityIncreases {
  /** The groups of the answer; only their increases are drawn. */
  readonly groups = input.required<readonly ChoiceGroup[]>();
  /** The whole picks the page holds, by choice key. */
  readonly selection = input<ReadonlyMap<string, IncreasePick>>(new Map());
  /** The six values are not all set yet: nothing to choose on. */
  readonly incomplete = input(false);
  /** The place of the blocks is on screen: leaving it folds the made ones, never under the finger. */
  readonly active = input(true);

  readonly picked = output<IncreasePick>();

  private readonly host = inject<ElementRef<HTMLElement>>(ElementRef);
  private readonly injector = inject(Injector);
  private readonly modes = signal<ReadonlyMap<string, Mode>>(new Map());
  /** Ticks that are not yet a whole pick (one of two), or an undone one; a whole pick lives in `selection`. */
  private readonly partial = signal<ReadonlyMap<string, readonly string[]>>(new Map());
  private readonly folded = signal<ReadonlySet<string>>(new Set());

  private readonly blocks = computed(() => splitIncreases(this.groups()).increases);
  protected readonly views = computed(() => this.blocks().map((b) => this.view(b)));
  /** What the server said about the picks, for the screen reader. */
  protected readonly said = computed(() =>
    this.blocks()
      .map((b) => b.choice.resultPt)
      .filter((t) => t !== '')
      .join(' '),
  );

  constructor() {
    effect(() => {
      if (this.active()) {
        return;
      }
      untracked(() =>
        this.folded.set(
          new Set(
            this.views()
              .filter((v) => v.done && v.owed > 0)
              .map((v) => v.key),
          ),
        ),
      );
    });
  }

  /** The focus goes to the first block still to choose, else to the first one. */
  focusBlock(): void {
    if (!this.focusFirstPending()) {
      this.host.nativeElement.querySelector<HTMLElement>('.block__title')?.focus();
    }
  }

  /** Moves the focus to the title of the first block that is still to choose. */
  focusFirstPending(): boolean {
    const title = this.host.nativeElement.querySelector<HTMLElement>(
      '[data-missing] .block__title',
    );
    title?.focus();
    return !!title;
  }

  private selectedOf(block: IncreaseBlock): readonly string[] {
    const key = block.choice.key;
    return this.selection().get(key)?.options ?? this.partial().get(key) ?? block.choice.picked;
  }

  private view(block: IncreaseBlock): BlockView {
    const { choice, className, level } = block;
    const key = choice.key;
    const owed = Math.min(pointsOf(choice), 2);
    const selected = this.selectedOf(block);
    const mode: Mode =
      owed < 2 ? 'one' : (this.modes().get(key) ?? (selected.length === 2 ? 'two' : 'one'));
    const needed = mode === 'two' ? 2 : 1;
    const each = pointsEach(choice, needed);
    const whole = selected.length === needed;
    const id = `asi-${slug(key)}`;
    const rows = choice.options.map((o) => this.row(id, o, mode, each, selected, needed));
    return {
      key,
      id,
      of: `${className} · nível ${level}`,
      done: owed === 0 || whole,
      paid: owed === 0 ? choice.paidPt : '',
      folded: whole && this.folded().has(key),
      result: rows
        .filter((r) => r.picked)
        .map((r) => `${r.name} ${r.score}`)
        .join(' · '),
      owed,
      mode,
      rows,
    };
  }

  private row(
    blockId: string,
    o: ChoiceOption,
    mode: Mode,
    each: number,
    selected: readonly string[],
    needed: number,
  ): Row {
    const picked = selected.includes(o.key);
    const noRoom = o.room < each;
    const full = mode === 'two' && !picked && selected.length >= needed;
    const [now = 0] = o.scoreModifiers;
    const then = o.scoreModifiers[each] ?? now;
    let note = picked ? `${signed(now)} → ${signed(then)}` : signed(now);
    if (!picked && noRoom) {
      note = o.room === 0 ? o.reasonPt : 'Só cabe +1.';
    }
    return {
      key: o.key,
      id: `${blockId}-${slug(o.key)}`,
      name: o.namePt,
      picked,
      why: !picked && noRoom,
      off: !picked && (noRoom || full),
      score: picked ? `${o.score} → ${o.score + each}` : String(o.score),
      note,
    };
  }

  protected setMode(v: BlockView, mode: Mode): void {
    if (v.mode === mode) {
      return;
    }
    this.modes.update((m) => new Map(m).set(v.key, mode));
    this.commit(v.key, [], mode);
  }

  /** A click on a row that is off changes nothing: the browser gives its state back. */
  protected refuse(event: Event, row: Row): void {
    if (row.off) {
      event.preventDefault();
    }
  }

  protected choose(v: BlockView, row: Row): void {
    if (row.off) {
      return;
    }
    const now = v.rows.filter((r) => r.picked).map((r) => r.key);
    const next =
      v.mode === 'one'
        ? [row.key]
        : v.rows.map((r) => r.key).filter((k) => (k === row.key ? !row.picked : now.includes(k)));
    this.commit(v.key, next, v.mode);
  }

  private commit(key: string, options: readonly string[], mode: Mode): void {
    const needed = mode === 'two' ? 2 : 1;
    const whole = options.length === needed;
    this.partial.update((m) => {
      const next = new Map(m);
      if (whole) {
        next.delete(key);
      } else {
        next.set(key, options);
      }
      return next;
    });
    // A pick made now stays open, whatever an earlier one of this block was left as.
    this.change(key);
    this.picked.emit({ choiceKey: key, options: whole ? options : [] });
  }

  /** "Mudar": its button goes with the fold, so the focus goes to the block's title. */
  protected unfold(v: BlockView): void {
    this.change(v.key);
    afterNextRender(() => this.host.nativeElement.querySelector<HTMLElement>(`#${v.id}`)?.focus(), {
      injector: this.injector,
    });
  }

  private change(key: string): void {
    this.folded.update((set) => new Set([...set].filter((k) => k !== key)));
  }
}
