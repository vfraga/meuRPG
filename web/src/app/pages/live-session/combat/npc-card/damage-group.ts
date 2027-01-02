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
  model,
  output,
  viewChild,
} from '@angular/core';
import { MatButtonModule } from '@angular/material/button';
import { MatFormFieldModule } from '@angular/material/form-field';
import { MatIconModule } from '@angular/material/icon';
import { MatInputModule } from '@angular/material/input';
import { MatMenuModule } from '@angular/material/menu';

import {
  type Encounter,
  type PendingDamage,
  PendingDamageStatus,
} from '../../../../../gen/meurpg/play/v1/combat_pb';
import type { DamagePartRoll } from '../../../../../gen/meurpg/play/v1/combat_rolls_pb';
import { leftOut } from '../../../../core/combat/amount-ignoring';
import {
  applyLabel,
  castTitle,
  damageWords,
  type Done,
  hitLines,
} from '../../../../core/combat/damage-cards';
import { stepLine } from '../../../../core/combat/roll-mode';
import type { SecondChoice } from '../../../../core/combat/second-creature';
import { InstantDeathNotice } from '../../../../shared/instant-death-mark/instant-death-mark';
import { DamageBreakdown } from '../damage-parts/damage-breakdown';
import { FlatDamage } from '../attack-figure/flat-damage';
import { DamageRoll, type DamageRollForm } from './damage-roll';

/** What the group reads of the card of one damage (`pendingCard`). */
export interface MemberCard extends DamageRollForm {
  readonly total: number;
  readonly effect: string;
  readonly held: string;
  readonly applyHeld: string;
  readonly line: string;
  readonly targetDown: boolean;
  readonly dice: string;
  readonly fixed: boolean;
  readonly rolls: readonly DamagePartRoll[];
  readonly typeNames: ReadonlyMap<string, string>;
  readonly autoKeys: ReadonlySet<string>;
}

export interface MemberView {
  readonly p: PendingDamage;
  readonly done?: Done;
  readonly v: MemberCard;
  /** The sources the master ignores in this damage. */
  readonly ignored: readonly string[];
}

/** The member the one roll is made with: one still waiting, and a whole damage before a half (it says the roll's total). */
export function leadOf<T extends Pick<MemberView, 'p' | 'done'>>(members: readonly T[]): T {
  const waiting = members.filter((m) => m.done === undefined);
  return waiting.find((m) => !m.p.half) ?? waiting[0] ?? members[0];
}

/** The one card of a roll the server makes for several (RN-02): the dice and who is hit before it, then a row for each
 * target with "Aplicar nos N" over them. It says what the master asks; `PendingDamages` makes the calls. */
@Component({
  changeDetection: ChangeDetectionStrategy.OnPush,
  selector: 'app-damage-group',
  imports: [
    DamageBreakdown,
    DamageRoll,
    FlatDamage,
    InstantDeathNotice,
    MatButtonModule,
    MatFormFieldModule,
    MatIconModule,
    MatInputModule,
    MatMenuModule,
  ],
  templateUrl: './damage-group.html',
  styleUrl: './damage-group.scss',
})
export class DamageGroup {
  private readonly injector = inject(Injector);
  private readonly host = inject<ElementRef<HTMLElement>>(ElementRef).nativeElement;

  readonly members = input.required<readonly MemberView[]>();
  readonly encounter = input.required<Encounter>();
  readonly busy = input(false);
  readonly flat = input(false);
  readonly second = input.required<SecondChoice>();
  readonly typing = model(false);
  /** What the server refused of this card's calls. */
  readonly error = input('');
  /** "Não aplicar em ninguém" asks in place. */
  readonly discarding = input(false);
  readonly other = input<string | null>(null);
  readonly otherText = input('');
  readonly otherValue = input<number | null>(null);

  readonly app = output<void>();
  readonly typed = output<{ sums: number[]; secondSum?: number }>();
  readonly applyAll = output<void>();
  readonly applyOne = output<{ p: PendingDamage; amount?: number }>();
  readonly skip = output<PendingDamage>();
  readonly ignore = output<{ id: string; keys: readonly string[] }>();
  readonly askAll = output<void>();
  readonly discardAll = output<void>();
  readonly back = output<void>();
  readonly askOther = output<PendingDamage>();
  readonly closeOther = output<string>();
  readonly otherInput = output<Event>();

  private readonly field = viewChild('otherField', { read: ElementRef<HTMLInputElement> });
  private readonly safe = viewChild('safe', { read: ElementRef<HTMLButtonElement> });

  constructor() {
    // The menu that asked is gone: the focus goes to what it opened.
    effect(() => {
      if (this.other() !== null || this.discarding()) {
        afterNextRender(
          () => {
            this.safe()?.nativeElement.focus();
            this.field()?.nativeElement.select();
            this.field()?.nativeElement.focus();
          },
          { injector: this.injector },
        );
      }
    });
  }

  /** "Voltar" of the question about everybody: the focus returns to the title's menu button. */
  protected keep(): void {
    this.back.emit();
    afterNextRender(() => this.host.querySelector<HTMLElement>('[data-all-menu]')?.focus(), {
      injector: this.injector,
    });
  }

  protected readonly waiting = computed(() => this.members().filter((m) => m.done === undefined));
  protected readonly head = computed(() => leadOf(this.members()));
  protected readonly rolled = computed(() => this.head().p.status === PendingDamageStatus.ROLLED);
  protected readonly held = computed(
    () => this.waiting().find((m) => m.v.applyHeld)?.v.applyHeld ?? '',
  );
  protected readonly words = computed(() => damageWords(this.head().p.healing));
  protected readonly action = computed(() => this.head().p.actionNamePt || this.words().noun);
  protected readonly title = computed(() => {
    const p = this.head().p;
    const attacker = this.encounter().combatants.find((c) => c.id === p.attackerId);
    return castTitle(
      p,
      attacker,
      this.members().map((m) => m.v.target),
    );
  });
  protected readonly name = computed(() => {
    const p = this.head().p;
    const type = p.damageTypePt ? ` de ${p.damageTypePt}` : '';
    return `${this.words().title}${type}: ${this.title()}`;
  });
  protected readonly dice = computed(() => {
    const type = this.head().p.damageTypePt;
    return `${this.head().v.dice}${type ? ` de ${type}` : ''}`;
  });
  protected readonly hits = computed(() =>
    hitLines(
      this.waiting().map((m) => ({ label: m.v.target, half: m.p.half })),
      this.head().p.healing,
    ),
  );
  protected readonly label = computed(() =>
    applyLabel(
      this.waiting().map((m) => m.v.target),
      this.members().length - this.waiting().length,
    ),
  );
  /** The roll is one for all: its parts are on the damage it was made with, waiting or settled. */
  protected readonly parts = computed(() => this.members().find((m) => m.v.rolls.length)?.v);
  protected readonly rows = computed(() =>
    this.members().map((m) => {
      const t = this.encounter().combatants.find((c) => c.id === m.p.targetId);
      const now =
        t?.hitPointsMax === undefined ? '' : `${t.hitPointsCurrent ?? 0} de ${t.hitPointsMax} PV`;
      return {
        ...m,
        id: m.p.id,
        share: m.p.healing ? 'cura' : m.p.half ? 'metade' : 'dano inteiro',
        steps: m.p.steps.filter((s) => !s.ignored && !leftOut(s, m.ignored)).map(stepLine),
        hp: m.done === undefined ? m.v.effect.replace(`${m.v.target}: `, '') : now,
      };
    }),
  );
}
