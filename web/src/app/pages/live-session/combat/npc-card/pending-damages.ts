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
import { newKey } from '../../../../core/connect/idempotency';
import { RollAnimator, showOfDice } from '../../../../shared/roll-overlay/roll-animator';
import { combatErrorMessage } from '../../../../core/combat/combat-errors';
import { takeOutErrorMessage } from '../../../../core/combat/take-out-errors';
import type { CombatState } from '../../../../core/combat/combat-state';
import { article } from '../../../../core/combat/combat-log';
import { InstantDeathNotice } from '../../../../shared/instant-death-mark/instant-death-mark';
import { DamageBreakdown } from '../damage-parts/damage-breakdown';
import { FlatDamage } from '../attack-figure/flat-damage';
import { figureLine, isFlatDamage } from '../../../../core/combat/attack-figures';
import type { Attack } from '../../../../../gen/meurpg/rules/v1/rules_pb';
import { pendingCard, landedAmount, totalOf } from './pending-damage-card';
import { RollPicker } from '../../../../shared/roll-picker/roll-picker';
import { MultiRoll } from '../../../../shared/multi-roll/multi-roll';
import type { DamageChoice } from '../../../../core/combat/combat-client-types';
import { type TypedField, typedEntries } from '../../../../core/combat/typed-fields';
import { runBusy } from '../../../../shared/sheet/run-busy';

/** The whole damage the concentration save of this apply is for, as the server's open question says it (what the
 * temporary hit points absorbed and the other damages of the same cast included), or `undefined` with no question. */
function blowOf(e: Encounter, p: PendingDamage, applied: PendingDamage): number | undefined {
  return (e.reactionWindows ?? [])
    .flatMap((w) =>
      w.reactorId === p.targetId && w.prompt.case === 'concentrationSave' ? [w.prompt.value] : [],
    )
    .filter((q) => q.dc === applied.concentrationDc)
    .at(-1)?.damageTaken;
}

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
    FlatDamage,
    DamageBreakdown,
    InstantDeathNotice,
    MatButtonModule,
    NgTemplateOutlet,
    MatFormFieldModule,
    MatIconModule,
    MatInputModule,
    MultiRoll,
    RollPicker,
  ],
  templateUrl: './pending-damages.html',
  styleUrl: './pending-damages.scss',
})
export class PendingDamages {
  private readonly api = inject(CombatClient);
  private readonly animator = inject(RollAnimator);
  private readonly injector = inject(Injector);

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

  protected readonly busy = signal(false);
  /** The master types a physical roll: only then the critical's line is said (the app's dice are the server's). */
  protected readonly typing = signal(false);
  protected readonly error = signal('');
  protected readonly discarding = signal<string | null>(null);
  /** What was just settled, for the live region ("Dano de 5 aplicado…"). */
  protected readonly settled = signal('');
  /** "Aplicar outro valor" (E6-31): the damage whose number the master is typing, and the text. */
  protected readonly other = signal<string | null>(null);
  protected readonly otherText = signal('');
  /** The reminder after a hit on someone who concentrates (RN-22): the save DC. */
  protected readonly reminder = signal('');
  /** The sources of resistance the master told the app to leave out, by damage. */
  protected readonly ignored = signal<Readonly<Record<string, readonly string[] | undefined>>>({});
  private readonly keys = new Map<string, string>();
  /** The damage of the last request, as it was then: a refusal is about that state of it. */
  private readonly tried = signal<PendingDamage | null>(null);

  /** The note of a settled damage belongs to the turn it was settled on: once the turn passes, it goes. */
  private readonly turnKey = computed(
    () => `${this.encounter().round}:${this.encounter().currentCombatantId}`,
  );

  constructor() {
    effect(() => {
      this.turnKey();
      untracked(() => {
        this.settled.set('');
        this.reminder.set('');
      });
    });
    // The damage moved on (the player rolled it first, someone else settled it): the refusal is stale.
    effect(() => {
      const p = this.tried();
      if (p && this.error() && this.pendings().find((x) => x.id === p.id)?.status !== p.status) {
        untracked(() => this.error.set(''));
      }
    });
  }
  private readonly sumHead = viewChild('sumHead', { read: ElementRef<HTMLElement> });
  private readonly safe = viewChild('safe', { read: ElementRef<HTMLButtonElement> });
  private readonly otherInput = viewChild('otherInput', { read: ElementRef<HTMLInputElement> });
  private readonly otherLinks = viewChildren('otherLink', { read: ElementRef<HTMLButtonElement> });

  protected readonly items = computed(() =>
    [
      ...this.pendings().filter(
        (p) =>
          p.status === PendingDamageStatus.ROLLED ||
          p.status === PendingDamageStatus.AWAITING_ROLL ||
          p.status === PendingDamageStatus.AWAITING_REACTION ||
          p.status === PendingDamageStatus.AWAITING_GROUP_SUM,
      ),
      ...this.applied().filter((p) => p.status === PendingDamageStatus.APPLIED),
    ].map((p) => this.card(p)),
  );
  /** A `named` place with no card and no note left to read. */
  protected readonly silent = computed(
    () =>
      this.named() && !this.items().length && !this.settled() && !this.reminder() && !this.error(),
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
    return { ...card, figure: figureLine(p, attack, card.weapon), fixed: isFlatDamage(p) };
  }
  /** The take-out on its way (the damage's id), and what the server refused. */
  protected readonly taking = signal<string | null>(null);
  protected readonly takeError = signal<{ readonly id: string; readonly text: string } | null>(
    null,
  );

  private keyFor(id: string): string {
    let key = this.keys.get(id);
    if (!key) {
      key = newKey();
      this.keys.set(id, key);
    }
    return key;
  }

  /** The answer came: the next request for the same damage is a new one (after "Desfazer" the same pending damage is
   * rolled or applied again), so it gets a new key. A key kept would make the server replay the old answer, whose combat
   * is older than the one on screen and is dropped: the panel would stay as it was. */
  private renewKey(name: string): void {
    this.keys.delete(name);
  }

  private async run(p: PendingDamage, work: () => Promise<void>): Promise<void> {
    if (this.busy()) {
      return;
    }
    this.tried.set(p);
    await runBusy(this.busy, this.error, work, (err) =>
      this.error.set(combatErrorMessage(err, p.healing ? 'resolver a cura' : 'resolver o dano')),
    );
  }

  protected rollInApp(p: PendingDamage): Promise<void> {
    return this.rolled(p, { inApp: true });
  }

  protected rollTyped(p: PendingDamage, sum: number): Promise<void> {
    return this.rolled(p, { sum });
  }

  /** The sums typed for each part, in the order of the fields. */
  protected rollParts(
    p: PendingDamage,
    fields: readonly TypedField[],
    sums: number[],
  ): Promise<void> {
    return this.rolled(p, { parts: true }, { typedParts: typedEntries(fields, sums) });
  }

  private rolled(
    p: PendingDamage,
    die: { inApp: true } | { sum: number } | { parts: true },
    choice?: DamageChoice,
  ): Promise<void> {
    return this.run(p, async () => {
      const name = `roll:${p.id}:${JSON.stringify(choice ? { die, choice } : die)}`;
      const res = await this.api.attacks.rollDamage(
        this.campaignId(),
        this.encounter().id,
        p.id,
        die,
        this.keyFor(name),
        ...(choice ? [choice] : []),
      );
      this.renewKey(name);
      this.state().apply(res.encounter);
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
    });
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
      () =>
        this.otherLinks()
          .find((b) => b.nativeElement.dataset['pending'] === id)
          ?.nativeElement.focus(),
      { injector: this.injector },
    );
  }

  protected onOther(event: Event): void {
    this.otherText.set((event.target as HTMLInputElement).value);
  }

  /** "Aplicar 5 de dano", or, with `amount`, the master's own number (RN-02). */
  protected apply(p: PendingDamage, amount?: number): Promise<void> {
    return this.run(p, async () => {
      const ignore = this.ignored()[p.id] ?? [];
      const name = `apply:${p.id}:${amount ?? 'rolled'}:${ignore.join(',')}`;
      const res = await this.api.attacks.applyDamage(
        this.campaignId(),
        this.encounter().id,
        p.id,
        amount,
        this.keyFor(name),
        ignore,
      );
      this.renewKey(name);
      this.state().apply(res.encounter);
      const total = totalOf(p, ignore);
      // What landed is the server's number.
      const done = amount ?? landedAmount(res.pending) ?? total;
      const target = res.encounter.combatants.find((c) => c.id === p.targetId);
      const hp =
        target?.hitPointsMax !== undefined
          ? ` ${target.label}: ${target.hitPointsCurrent ?? 0} de ${target.hitPointsMax} PV.`
          : '';
      this.settled.set(
        amount === undefined || amount === total
          ? `Dano de ${done} aplicado.${hp}`
          : `${done} de dano ${done === 1 ? 'aplicado' : 'aplicados'} (o dado deu ${total}).${hp}`,
      );
      this.other.set(null);
      this.reminder.set(
        this.reminderFor(
          res.pending.concentrationDc,
          target,
          blowOf(res.encounter, p, res.pending),
        ),
      );
      this.settledNote.emit();
    });
  }

  /** "Toren está concentrado em Bênção. Teste de Constituição, 30 de dano, CD 15. ..." */
  private reminderFor(
    dc: number | undefined,
    target:
      { label: string; concentrationSpellNamePt: string; hitPointsCurrent?: number } | undefined,
    damage: number | undefined,
  ): string {
    // At 0 hit points the concentration has ended: there is nothing to remind of.
    if (dc === undefined || !target?.concentrationSpellNamePt || target.hitPointsCurrent === 0) {
      return '';
    }
    const he = article(target.label) === 'a' ? 'ela' : 'ele';
    const blow = damage === undefined ? '' : `${damage} de dano, `;
    return `${target.label} está concentrad${article(target.label) === 'a' ? 'a' : 'o'} em ${target.concentrationSpellNamePt}. Teste de Constituição, ${blow}CD ${dc}. O app só lembra: se ${he} falhar, encerre a concentração em "Condições…".`;
  }

  protected setIgnored(id: string, keys: readonly string[]): void {
    this.ignored.update((all) => ({ ...all, [id]: keys }));
  }

  /** "Tirar": the extra leaves the damage, with the reason the master gave. A part of a typed group undoes what the damage
   * did and asks a new sum: the panel stays open while the call is out, and a refusal is said in it. */
  protected takeOut(p: PendingDamage, part: { partKey: string; reason: string }): Promise<void> {
    const name = p.parts.find((x) => x.key === part.partKey)?.labelPt ?? '';
    const labelOf = (id: string) => this.encounter().combatants.find((c) => c.id === id)?.label;
    return this.run(p, async () => {
      this.takeError.set(null);
      this.taking.set(p.id);
      try {
        const res = await this.api.attacks.removeDamagePart(
          this.campaignId(),
          this.encounter().id,
          p.id,
          part.partKey,
          part.reason,
          this.keyFor(`remove:${p.id}:${part.partKey}:${part.reason}`),
        );
        this.renewKey(`remove:${p.id}:${part.partKey}:${part.reason}`);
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

  protected discard(p: PendingDamage): Promise<void> {
    return this.run(p, async () => {
      const res = await this.api.attacks.discardDamage(
        this.campaignId(),
        this.encounter().id,
        p.id,
      );
      this.state().apply(res.encounter);
      this.discarding.set(null);
      this.settled.set(`Dano de ${totalOf(p, this.ignored()[p.id])} descartado.`);
      this.reminder.set('');
      this.settledNote.emit();
    });
  }
}
