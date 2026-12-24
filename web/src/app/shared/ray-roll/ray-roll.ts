import { NgTemplateOutlet } from '@angular/common';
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
  linkedSignal,
  output,
  untracked,
  viewChildren,
  TemplateRef,
} from '@angular/core';
import { MatButtonModule } from '@angular/material/button';
import { MatIconModule } from '@angular/material/icon';

import { parseSum, typedTotal } from '../../core/combat/combat-dice';
import type { RayDie } from '../../core/combat/combat-client-types';
import { DUPLICATE_ICON, dieLead } from '../../core/combat/duplicates';
import type { RayCount, RayDiceAsk } from '../../core/combat/ray-dice';
import { CombatantToken } from '../combatant-token/combatant-token';

let nextId = 0;

const D20 = 20;

/** What ends the key of the field of the duplicates' d20 of a ray; its own d20s end with their place. */
const DUPLICATE = 'reflexos';

/** One ray (an attack roll of a spell with several): its identity (the same while it stays on its target), its number and the
 * target it goes to, with that target's token. */
export interface RayRow {
  readonly id: string;
  readonly number: number;
  readonly targetName: string;
  readonly token: { readonly initial: string; readonly npc: boolean; readonly creature: boolean };
  /** The target has duplicates (Reflexos): their d20 has a row of its own, before the ray's. */
  readonly duplicate?: boolean;
}

/** One d20 a ray, or two, of which the higher or the lower counts. */
export type RayDice = 'one' | 'higher' | 'lower';

interface Field {
  readonly key: string;
  readonly label: string;
  readonly text: string;
  readonly face: number | null;
  readonly bad: boolean;
}

/**
 * The d20 of each ray, typed from physical dice (RN-18): one row for each ray, with its target, its field (two with
 * advantage or disadvantage, in the order the dice came) and its own total, and one button for all of them. There is no
 * total of the cast: each ray hits or misses by itself. A button placed beside the confirm takes `rayBack`, one under
 * it `rayLink`.
 */
@Component({
  changeDetection: ChangeDetectionStrategy.OnPush,
  selector: 'app-ray-roll',
  imports: [NgTemplateOutlet, CombatantToken, MatButtonModule, MatIconModule],
  templateUrl: './ray-roll.html',
  styleUrl: './ray-roll.scss',
})
export class RayRoll {
  /** A line drawn over the buttons (the clock of the window of a readied action). */
  readonly actionsNote = input<TemplateRef<unknown> | null>(null);
  readonly rays = input.required<readonly RayRow[]>();
  /** How many rays the spell makes, when not all of them have a row yet. */
  readonly total = input<number | null>(null);
  readonly modifier = input(0);
  readonly dice = input<RayDice>('one');
  readonly spellName = input.required<string>();
  readonly confirmLabel = input.required<string>();
  /** Why the faces cannot be sent yet for a reason outside this piece; it takes the place of the missing d20's sentence. */
  readonly blocked = input('');
  readonly busy = input(false);
  /** No filled button of its own (the master's row, #938). */
  readonly outlined = input(false);
  /** The first field takes the focus as the rows open. */
  readonly focusFirst = input(false);
  /** The server refused the cast for the number of d20 of a ray: the numbers to ask now, and what to say. */
  readonly asked = input<RayDiceAsk | null>(null);

  /** The faces of each ray, in the order of the rows, with the duplicates' d20 where a ray has one. */
  readonly confirmed = output<RayDie>();
  protected readonly duplicateIcon = DUPLICATE_ICON;

  protected readonly id = `ray-roll-${nextId++}`;
  private readonly inputs = viewChildren<ElementRef<HTMLInputElement>>('field');

  private readonly base = computed<RayCount>(() => (this.dice() === 'one' ? 1 : 2));
  /** The d20 of each ray's row, in the order of the rows. */
  private readonly counts = computed(() =>
    this.rays().map((_, i) => this.asked()?.counts[i] ?? this.base()),
  );

  /** What was typed, by field: a new mode empties it all and a ray that leaves takes its own fields. A ray that takes
   * another number of d20 keeps what still fits: nothing of a pair cut to one (which one counts is not known), and nothing
   * of the ray a refusal names. */
  private readonly texts = linkedSignal<
    { dice: RayDice; ids: readonly string[]; counts: readonly RayCount[]; from: number | null },
    Readonly<Record<string, string>>
  >({
    source: () => ({
      dice: this.dice(),
      ids: this.rays().map((r) => r.id),
      counts: this.counts(),
      from: this.asked()?.from ?? null,
    }),
    computation: (now, before) => {
      if (!before || before.source.dice !== now.dice) {
        return {};
      }
      const was = before.source;
      const emptied = (id: string, i: number) => {
        const count = was.counts[was.ids.indexOf(id)];
        return count !== now.counts[i] && (count > now.counts[i] || i === now.from);
      };
      const kept = new Set(now.ids.filter((id, i) => was.ids.includes(id) && !emptied(id, i)));
      return Object.fromEntries(
        Object.entries(before.value).filter(([key]) =>
          kept.has(key.slice(0, key.lastIndexOf(':'))),
        ),
      );
    },
  });

  protected readonly heading = computed(() => {
    const dealt = this.counts().reduce<number>((sum, c) => sum + c, 0);
    const n = dealt + ((this.total() ?? this.rays().length) - this.rays().length) * this.base();
    const mod = this.modifier();
    return `Role ${n}d20 para ${this.spellName()} (${mod < 0 ? '−' : '+'}${Math.abs(mod)})`;
  });
  protected readonly hint = computed(() => {
    if (this.counts().some((c) => c !== this.base())) {
      return 'Digite os d20 de cada raio na ordem em que saíram (1 a 20 cada).';
    }
    return this.dice() === 'one'
      ? 'Um d20 para cada raio, na ordem dos raios (1 a 20 cada).'
      : 'Dois d20 para cada raio, na ordem em que saíram (1 a 20 cada).';
  });

  protected readonly rows = computed(() => {
    const counts = this.counts();
    return this.rays().map((ray, at) => {
      const two = counts[at] === 2;
      const fields: Field[] = Array.from({ length: counts[at] }, (_, i) => {
        const which = two ? `${i === 0 ? 'Primeiro' : 'Segundo'} d20` : 'd20';
        return this.fieldOf(`${ray.id}:${i}`, `${which} do raio ${ray.number}, ${ray.targetName}`);
      });
      const duplicate = ray.duplicate
        ? this.fieldOf(
            `${ray.id}:${DUPLICATE}`,
            `d20 dos reflexos do raio ${ray.number}, ${ray.targetName}`,
          )
        : null;
      const faces = fields.every((f) => f.face !== null) ? fields.map((f) => f.face!) : null;
      return {
        ray,
        fields,
        faces,
        duplicate,
        bad: fields.some((f) => f.bad),
        line: faces ? this.line(faces) : '1 a 20',
      };
    });
  });

  /** The rows as drawn: the duplicates' d20 of a ray, then the ray's own. */
  protected readonly lines = computed(() =>
    this.rows().flatMap(({ ray, duplicate: d, ...own }) => [
      ...(d
        ? [
            {
              key: d.key,
              token: null,
              lead: 'Reflexos',
              rest: `raio ${ray.number}, ${ray.targetName}`,
              fields: [d],
              bad: d.bad,
              line: d.face ? dieLead(d.face) : '1 a 20',
            },
          ]
        : []),
      {
        key: ray.id,
        token: ray.token,
        lead: `Raio ${ray.number}`,
        rest: ray.targetName,
        fields: own.fields,
        bad: own.bad,
        line: own.line,
      },
    ]),
  );

  private fieldOf(key: string, label: string): Field {
    const text = this.texts()[key] ?? '';
    const face = parseSum(text, 1, D20);
    return { key, label, text, face, bad: text.trim() !== '' && face === null };
  }

  private line(faces: readonly number[]): string {
    const dice = this.dice();
    if (dice === 'one' && faces.length === 2) {
      return faces.join(' e '); // the server says which of the two counts
    }
    const face = dice === 'lower' ? Math.min(...faces) : Math.max(...faces);
    const mod = this.modifier();
    const sum = mod === 0 ? `${face}` : typedTotal(face, mod);
    return faces.length === 1 ? sum : `Conta o ${dice === 'lower' ? 'menor' : 'maior'}: ${sum}`;
  }

  /** "Falta o d20 do raio 3." or "Faltam o d20 do raio 2 e o do raio 3."; the duplicates' d20 of a ray is named before its own. */
  private readonly missingText = computed(() => {
    const rows = this.rows();
    const images = rows.some((r) => r.duplicate && r.duplicate.face === null);
    const missing = rows.flatMap((r) => [
      ...(r.duplicate && r.duplicate.face === null
        ? [`o d20 dos reflexos do raio ${r.ray.number}`]
        : []),
      ...(r.faces ? [] : [`o d20 do raio ${r.ray.number}`]),
    ]);
    if (!missing.length) {
      return '';
    }
    if (missing.length === 1) {
      return `Falta ${missing[0]}.`;
    }
    const names = images
      ? missing
      : missing.map((name, i) => (i === 0 ? name : name.replace('o d20', 'o')));
    return `Faltam ${names.slice(0, -1).join(', ')} e ${names[names.length - 1]}.`;
  });
  protected readonly reason = computed(() => this.blocked() || this.missingText());

  private readonly injector = inject(Injector);

  constructor() {
    // After a refusal the focus goes to the first field that was emptied: the named ray's.
    effect(() => {
      const asked = this.asked();
      if (!asked) {
        return;
      }
      untracked(() => {
        const at = this.rays()
          .slice(0, asked.from + 1)
          .reduce(
            (sum, ray, i) => sum + (i < asked.from ? asked.counts[i] : 0) + (ray.duplicate ? 1 : 0),
            0,
          );
        afterNextRender(() => this.inputs()[at]?.nativeElement.focus(), {
          injector: this.injector,
        });
      });
    });
    afterNextRender(() => {
      if (this.focusFirst()) {
        this.inputs()[0]?.nativeElement.focus();
      }
    });
  }

  protected onType(key: string, event: Event): void {
    const value = (event.target as HTMLInputElement).value;
    this.texts.update((t) => ({ ...t, [key]: value }));
  }

  protected send(): void {
    if (!this.reason() && !this.busy()) {
      const rows = this.rows();
      this.confirmed.emit({
        rays: rows.map((r) => r.faces!),
        ...(rows.some((r) => r.duplicate)
          ? { duplicates: rows.map((r) => r.duplicate?.face ?? 0) }
          : {}),
      });
    }
  }

  /** Enter in a field: on to the next one, and from the last to the confirm. */
  protected next(event: Event): void {
    event.preventDefault();
    const all = this.inputs().map((i) => i.nativeElement);
    const at = all.indexOf(event.target as HTMLInputElement);
    if (all[at + 1]) {
      all[at + 1].focus();
    } else {
      this.send();
    }
  }
}
