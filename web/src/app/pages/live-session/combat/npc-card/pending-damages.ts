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
  signal,
  untracked,
  viewChild,
  viewChildren,
} from '@angular/core';
import { MatButtonModule } from '@angular/material/button';
import { MatFormFieldModule } from '@angular/material/form-field';
import { MatIconModule } from '@angular/material/icon';
import { MatInputModule } from '@angular/material/input';

import {
  type Encounter,
  type PendingDamage,
  PendingDamageStatus,
} from '../../../../../gen/meurpg/play/v1/combat_pb';
import { CombatClient } from '../../../../core/combat/combat-client';
import { RollAnimator, showOfDice } from '../../../../shared/roll-overlay/roll-animator';
import { GENERIC_FAILURE } from '../../../../core/connect/connect-errors';
import { takeOutErrorMessage } from '../../../../core/combat/take-out-errors';
import type { CombatState } from '../../../../core/combat/combat-state';
import { InstantDeathNotice } from '../../../../shared/instant-death-mark/instant-death-mark';
import { DamageBreakdown } from '../damage-parts/damage-breakdown';
import { FlatDamage } from '../attack-figure/flat-damage';
import { figureLine, isFlatDamage } from '../../../../core/combat/attack-figures';
import type { Attack } from '../../../../../gen/meurpg/rules/v1/rules_pb';
import { pendingCard, landedAmount, totalOf } from './pending-damage-card';
import { SecondChoice, type SecondPick } from '../../../../core/combat/second-creature';
import { secondGone, secondLeftText } from '../attack-sheet/second-refusal';
import { DamageRoll } from './damage-roll';
import { RollPicker } from '../../../../shared/roll-picker/roll-picker';
import type { DamageChoice } from '../../../../core/combat/combat-client-types';
import { type TypedField, typedEntries } from '../../../../core/combat/typed-fields';
import {
  castTitle,
  damageCards,
  damageWords,
  type DamageCard,
  type Done,
} from '../../../../core/combat/damage-cards';
import { DamageGroup, leadOf } from './damage-group';
import { DamageCalls } from './damage-calls';

/**
 * The damage the master owes a hit (E6-11, E6-12, RN-02): "Rolar dano" for
 * a hit whose damage is not rolled yet (a player's character's too, on any
 * turn) and, once rolled on a player's character, the damage with the target's
 * hit points ("Toren: 26 de 31 PV, depois 21") and "Aplicar 5 de dano" /
 * "Não aplicar". It lists the damages it is given, also those a player rolled:
 * the card of the one on turn gets that combatant's, the `named` place every
 * other open one of the fight. "Aplicar" is a 2px accent outline, because
 * "Próximo turno" owns the fill. "Não aplicar" asks in place ("Descartar o dano
 * de 5?"), the focus on "Voltar". The page's `CombatState` gets each answer's
 * combat.
 */
@Component({
  changeDetection: ChangeDetectionStrategy.OnPush,
  selector: 'app-pending-damages',
  host: { '[style.display]': "silent() ? 'none' : null" },
  imports: [
    DamageGroup,
    FlatDamage,
    DamageBreakdown,
    InstantDeathNotice,
    MatButtonModule,
    NgTemplateOutlet,
    MatFormFieldModule,
    MatIconModule,
    MatInputModule,
    DamageRoll,
    RollPicker,
  ],
  templateUrl: './pending-damages.html',
  styleUrl: './pending-damages.scss',
})
export class PendingDamages {
  private readonly api = inject(CombatClient);
  private readonly animator = inject(RollAnimator);
  private readonly injector = inject(Injector);
  private readonly host = inject<ElementRef<HTMLElement>>(ElementRef).nativeElement;

  readonly pendings = input.required<readonly PendingDamage[]>();
  /** The applied damage a take-out could still undo (the master's options list it with the status APPLIED): drawn only as
   * its breakdown with "Tirar", never as a damage that waits. */
  readonly applied = input<readonly PendingDamage[]>([]);
  readonly encounter = input.required<Encounter>();
  readonly campaignId = input.required<string>();
  readonly state = input.required<CombatState>();
  /** Inside the attack's own result box: no box of its own. */
  readonly flat = input(false);
  /** The attacks of the one on turn, for the figure its damage says. */
  readonly figureAttacks = input<{
    readonly attackerId: string;
    readonly attacks: readonly Attack[];
  } | null>(null);
  /** Each card says who attacks whom: for damages drawn away from their attacker's card. With nothing to say it takes no room. */
  readonly named = input(false);
  /** A damage was applied or discarded: the card stays on screen for its note. */
  readonly settledNote = output<void>();

  /** The master types a physical roll: only then the critical's line is said (the app's dice are the server's). */
  protected readonly typing = signal(false);
  protected readonly discarding = signal<string | null>(null);
  /** What was just settled, for the live region ("Dano de 5 aplicado…"). */
  protected readonly settled = signal('');
  /** "Aplicar outro valor" (E6-31): the damage whose number the master is typing, and the text. */
  protected readonly other = signal<string | null>(null);
  protected readonly otherText = signal('');
  /** The calls, and what they leave behind: the lock, the refusal, the keys and what each damage took. */
  protected readonly calls = new DamageCalls({
    campaignId: () => this.campaignId(),
    encounter: () => this.encounter(),
    state: () => this.state(),
    ignored: (id) => this.ignored()[id],
    host: this.host,
    settled: this.settled,
    discarding: this.discarding,
    other: this.other,
    settledNote: () => this.settledNote.emit(),
  });
  protected readonly busy = this.calls.busy;
  /** The sources of resistance the master told the app to leave out, by damage. */
  protected readonly ignored = signal<Readonly<Record<string, readonly string[] | undefined>>>({});

  /** The note of a settled damage belongs to the turn it was settled on: once the turn passes, it goes. */
  private readonly turnKey = computed(
    () => `${this.encounter().round}:${this.encounter().currentCombatantId}`,
  );

  constructor() {
    effect(() => {
      this.turnKey();
      untracked(() => {
        this.settled.set('');
        this.calls.reminders.clear();
      });
    });
    effect(() => {
      const ids = this.listed()
        .filter((p) => p.status !== PendingDamageStatus.APPLIED)
        .map((p) => p.id);
      untracked(() => this.calls.waitsNow(ids));
    });
    effect(() => {
      const encounter = this.encounter();
      untracked(() => this.calls.reminders.follow(encounter));
    });
    // The damage moved on (the player rolled it first, someone else settled it): the refusal is stale.
    effect(() => {
      const p = this.calls.tried();
      const now = this.pendings().find((x) => x.id === p?.id);
      if (p && this.calls.error() && now?.status !== p.status) {
        untracked(() => this.calls.error.set(''));
      }
    });
  }
  private readonly sumHead = viewChild('sumHead', { read: ElementRef<HTMLElement> });
  private readonly safe = viewChild('safe', { read: ElementRef<HTMLButtonElement> });
  private readonly otherInput = viewChild('otherInput', { read: ElementRef<HTMLInputElement> });
  private readonly otherLinks = viewChildren('otherLink', { read: ElementRef<HTMLButtonElement> });

  private readonly listed = computed(() => [
    ...this.pendings().filter(
      (p) =>
        p.status === PendingDamageStatus.ROLLED ||
        p.status === PendingDamageStatus.AWAITING_ROLL ||
        p.status === PendingDamageStatus.AWAITING_REACTION ||
        p.status === PendingDamageStatus.AWAITING_GROUP_SUM,
    ),
    ...this.applied().filter((p) => p.status === PendingDamageStatus.APPLIED),
  ]);
  /** What is drawn, which remembers what a card of several had. */
  private readonly cards = linkedSignal<
    { items: readonly PendingDamage[]; done: ReadonlyMap<string, Done>; order: string[] },
    DamageCard[]
  >({
    source: () => ({
      items: this.listed(),
      done: this.calls.done(),
      order: this.encounter().combatants.map((c) => c.id),
    }),
    computation: (s, before) => damageCards(s.items, before?.value ?? [], s.done, s.order),
  });
  protected readonly items = computed(() =>
    this.cards().map((raw) => {
      const members = raw.members
        .filter((m) => !m.away)
        .map((m) => ({ ...m, v: this.card(m.p), ignored: this.ignored()[m.p.id] ?? [] }));
      return { raw, key: raw.key, group: raw.group, members, lead: leadOf(members) };
    }),
  );
  /** A `named` place with no card and no note left to read. */
  protected readonly silent = computed(
    () =>
      this.named() &&
      !this.items().length &&
      !this.settled() &&
      !this.calls.reminders.texts().length &&
      !this.calls.error(),
  );

  private card(p: PendingDamage) {
    const card = pendingCard(
      p,
      this.encounter(),
      this.pendings(),
      this.state().removals(),
      this.state().saves(),
      this.ignored()[p.id],
    );
    const own = this.figureAttacks();
    const attack =
      own?.attackerId === p.attackerId ? own.attacks.find((a) => a.key === p.attackKey) : undefined;
    return {
      ...card,
      figure: figureLine(p, attack, card.weapon),
      fixed: isFlatDamage(p),
      heldId: card.applyHeld ? `held-${p.id}` : null,
      words: damageWords(p.healing),
      // A spell zone's damage names the zone in its own line: no title beside it.
      heading: (card.zoneLabel ? '' : this.titleOf(p)) || (this.named() ? card.title : ''),
    };
  }
  /** The title of a cast's or a spell's damage that has a name; `''` for any other. */
  private titleOf(p: PendingDamage): string {
    if (!p.actionNamePt || !(p.castId || (p.attackKey ?? '').startsWith('spell:'))) {
      return '';
    }
    const by = (id: string) => this.encounter().combatants.find((c) => c.id === id);
    return castTitle(p, by(p.attackerId), [by(p.targetId)?.label ?? '']);
  }
  /** The take-out on its way (the damage's id), and what the server refused. */
  protected readonly taking = signal<string | null>(null);
  protected readonly takeError = signal<{ readonly id: string; readonly text: string } | null>(
    null,
  );

  private readonly seconds = new Map<string, SecondChoice>();

  /** "Quem mais é atingido?" of one damage waiting for its roll: the same question the attacker's sheet asks (#868). */
  protected secondOf(id: string): SecondChoice {
    let second = this.seconds.get(id);
    if (!second) {
      second = new SecondChoice(
        computed(() => this.pendings().find((p) => p.id === id)),
        this.encounter,
      );
      this.seconds.set(id, second);
    }
    return second;
  }

  protected rollInApp(p: PendingDamage): Promise<void> {
    return this.rolled(p, { inApp: true });
  }

  protected rollTyped(p: PendingDamage, sum: number, secondSum?: number): Promise<void> {
    return this.rolled(p, { sum }, secondSum);
  }

  /** What the server refused of a card's calls. */
  protected errorOf(key: string): string {
    return this.calls.errorAt() === key ? this.calls.error() : '';
  }

  /** What was typed: the one sum, or one for each part of the damage's form. */
  protected typedRoll(
    card: { p: PendingDamage; v: { fields: readonly TypedField[] } },
    { sums, secondSum }: { sums: number[]; secondSum?: number },
  ): Promise<void> {
    return card.v.fields.length
      ? this.rollParts(card.p, card.v.fields, sums, secondSum)
      : this.rollTyped(card.p, sums[0], secondSum);
  }

  /** The sums typed for each part, in the order of the fields. */
  protected rollParts(
    p: PendingDamage,
    fields: readonly TypedField[],
    sums: number[],
    secondSum?: number,
  ): Promise<void> {
    return this.rolled(p, { parts: true }, secondSum, { typedParts: typedEntries(fields, sums) });
  }

  private rolled(
    p: PendingDamage,
    die: { inApp: true } | { sum: number } | { parts: true },
    secondSum?: number,
    typed?: DamageChoice,
  ): Promise<void> {
    const choice = this.secondOf(p.id);
    if (choice.missing()) {
      return Promise.resolve();
    }
    const second = choice.send(secondSum);
    const label = choice.creature()?.label ?? '';
    const group = this.cards().find((c) => c.group && c.members.some((m) => m.p.id === p.id));
    const work = async () => {
      const name = `roll:${p.id}:${JSON.stringify([die, typed, second])}`;
      // Named only when a creature was picked or parts were typed: without them the request is the one it always was.
      const more: [choice?: DamageChoice, second?: SecondPick] = second
        ? [typed, second]
        : typed
          ? [typed]
          : [];
      const res = await this.api.attacks
        .rollDamage(
          this.campaignId(),
          this.encounter().id,
          p.id,
          die,
          this.calls.keyFor(name),
          ...more,
        )
        .catch(async (err: unknown) => {
          const where = {
            campaignId: this.campaignId(),
            encounterId: this.encounter().id,
            attackerId: p.attackerId,
          };
          const now = second && (await secondGone(this.api, where, p.id, second.targetId, err));
          if (now) {
            this.calls.error.set(now === 'unsure' ? GENERIC_FAILURE : secondLeftText(now, label));
            return null;
          }
          throw err;
        });
      if (!res) {
        return;
      }
      this.calls.renewKey(name);
      // A creature's damage lands with the roll: its row says what it took.
      for (const q of [res.pending, ...(res.cast ?? [])]) {
        if (q.status === PendingDamageStatus.APPLIED) {
          this.calls.record(q.id, landedAmount(q) ?? 0);
        }
      }
      this.state().apply(res.encounter);
      if (group) {
        this.calls.finish(group);
      }
      // No character to wait for: the master's card stays for what the roll did.
      const landed = [res.pending, ...(res.cast ?? [])];
      if (landed.every((q) => q.status === PendingDamageStatus.APPLIED)) {
        this.settledNote.emit();
      }
      // The master's own dice roll for the NPC, as the damage line on this card shows it (never for a typed sum).
      const show =
        'inApp' in die
          ? showOfDice(p.healing ? 'Cura' : 'Dano', res.pending.roll, {
              withTotal: true,
              note: res.pending.damageTypePt || undefined,
            })
          : null;
      if (show) {
        this.animator.play(show);
      }
    };
    return this.calls.run(p, work, group?.key);
  }

  /** The number typed for "Aplicar outro valor": a whole number from 0 to 9,999, or `null`. */
  protected readonly otherValue = computed(() => {
    const text = this.otherText().trim();
    if (!/^\d{1,4}$/.test(text)) {
      return null;
    }
    return Number(text);
  });

  protected askOther(p: PendingDamage): void {
    this.other.set(p.id);
    this.otherText.set(String(totalOf(p, this.ignored()[p.id])));
    // The button that opened the field is gone: the focus goes to the number,
    // selected, so typing replaces it.
    afterNextRender(
      () => {
        const field = this.otherInput()?.nativeElement;
        field?.focus();
        field?.select();
      },
      { injector: this.injector },
    );
  }

  /** "Voltar": back to the rolled amount, with the focus on this damage's
   * "Aplicar outro valor" again. */
  protected closeOther(id: string): void {
    this.other.set(null);
    afterNextRender(
      () => {
        const link = this.otherLinks().find((b) => b.nativeElement.dataset['pending'] === id);
        const row = this.host.querySelector<HTMLElement>(`[data-row-menu="${id}"]`);
        (link?.nativeElement ?? row)?.focus();
      },
      { injector: this.injector },
    );
  }

  protected onOther(event: Event): void {
    this.otherText.set((event.target as HTMLInputElement).value);
  }

  protected setIgnored(id: string, keys: readonly string[]): void {
    this.ignored.update((all) => ({ ...all, [id]: keys }));
  }

  /** "Tirar": the extra leaves the damage, with the reason the master gave. A part of a typed group undoes what the damage
   * did and asks a new sum: the panel stays open while the call is out, and a refusal is said in it. */
  protected takeOut(p: PendingDamage, part: { partKey: string; reason: string }): Promise<void> {
    const name = p.parts.find((x) => x.key === part.partKey)?.labelPt ?? '';
    const labelOf = (id: string) => this.encounter().combatants.find((c) => c.id === id)?.label;
    return this.calls.run(p, async () => {
      this.takeError.set(null);
      this.taking.set(p.id);
      try {
        const res = await this.api.attacks.removeDamagePart(
          this.campaignId(),
          this.encounter().id,
          p.id,
          part.partKey,
          part.reason,
          this.calls.keyFor(`remove:${p.id}:${part.partKey}:${part.reason}`),
        );
        this.calls.renewKey(`remove:${p.id}:${part.partKey}:${part.reason}`);
        this.state().noteRemoval({
          attackerId: p.attackerId,
          targetId: p.targetId,
          key: part.partKey,
          name,
          reason: part.reason,
        });
        this.state().apply(res.encounter);
        // The panel and its button are gone with the card that waits for the sum: the focus goes to that card's head.
        afterNextRender(() => this.sumHead()?.nativeElement.focus(), { injector: this.injector });
      } catch (err) {
        this.takeError.set({ id: p.id, text: takeOutErrorMessage(err, labelOf) });
      } finally {
        this.taking.set(null);
      }
    });
  }

  protected askDiscard(id: string): void {
    this.discarding.set(id);
    afterNextRender(() => this.safe()?.nativeElement.focus(), { injector: this.injector });
  }
}
