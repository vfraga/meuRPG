import { Injector, afterNextRender, inject, signal, type WritableSignal } from '@angular/core';

import type { Encounter, PendingDamage } from '../../../../../gen/meurpg/play/v1/combat_pb';
import { CombatClient } from '../../../../core/combat/combat-client';
import {
  type DamageCard,
  type Done,
  damageWords,
  settledLine,
} from '../../../../core/combat/damage-cards';
import type { CombatState } from '../../../../core/combat/combat-state';
import { goneError } from '../../../../core/combat/gone-errors';
import { applyHeldReason } from '../../../../core/combat/reaction-master';
import { newKey } from '../../../../core/connect/idempotency';
import { runBusy } from '../../../../shared/sheet/run-busy';
import { Reminders } from './concentration-reminders';
import { landedAmount, totalOf } from './pending-damage-card';

/** What the calls read and write of the card that makes them. */
export interface DamageCallsHost {
  readonly campaignId: () => string;
  readonly encounter: () => Encounter;
  readonly state: () => CombatState;
  readonly ignored: (id: string) => readonly string[] | undefined;
  readonly host: HTMLElement;
  /** What was just settled, for the live region. */
  readonly settled: WritableSignal<string>;
  readonly discarding: WritableSignal<string | null>;
  /** The damage whose number is being typed. */
  readonly other: WritableSignal<string | null>;
  readonly settledNote: () => void;
}

/** "Aplicar" and "Não aplicar" of one damage or of the several of a card, one call for each. Build it in an injection
 * context. */
export class DamageCalls {
  private readonly api = inject(CombatClient);
  private readonly injector = inject(Injector);
  private readonly keys = new Map<string, string>();

  readonly busy = signal(false);
  readonly error = signal('');
  /** The card whose calls the error is of; `''` for a single damage's. */
  readonly errorAt = signal('');
  /** The damage of the last request, as it was then: a refusal is about that state of it. */
  readonly tried = signal<PendingDamage | null>(null);
  /** The reminders after a hit on those who concentrate (RN-22): the save DC, one for each. */
  readonly reminders = new Reminders();
  /** The closing line that takes the focus: it is read there, so it is not announced besides.
   * Cleared when the focus is elsewhere, so that the live region says it. */
  readonly focusedLine = signal('');
  /** What became of the damages settled here or applied by the roll. */
  readonly done = signal<ReadonlyMap<string, Done>>(new Map());
  private listed: ReadonlySet<string> = new Set();

  constructor(private readonly h: DamageCallsHost) {}

  keyFor(id: string): string {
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
  renewKey(name: string): void {
    this.keys.delete(name);
  }

  async run(p: PendingDamage, work: () => Promise<void>, card = ''): Promise<void> {
    if (this.busy()) {
      return;
    }
    this.tried.set(p);
    this.errorAt.set(card);
    const [about, what] = p.healing
      ? (['healing', 'resolver a cura'] as const)
      : (['damage', 'resolver o dano'] as const);
    await runBusy(this.busy, this.error, work, (err) =>
      this.error.set(goneError(about, err, what)),
    );
  }

  record(id: string, what: Done): void {
    this.done.update((all) => new Map(all).set(id, what));
  }

  /** A damage listed anew waits again ("Desfazer"): what became of it no longer holds, nor does the closing line. */
  waitsNow(ids: readonly string[]): void {
    const back = ids.filter((id) => !this.listed.has(id) && this.done().has(id));
    this.listed = new Set(ids);
    if (back.length) {
      this.done.update((all) => new Map([...all].filter(([id]) => !back.includes(id))));
      this.h.settled.set('');
    }
  }

  /** "Aplicar 5 de dano", or, with `amount`, the master's own number (RN-02). */
  apply(p: PendingDamage, amount?: number): Promise<void> {
    if (applyHeldReason(this.h.encounter(), p)) {
      return Promise.resolve(); // the button is off but still focusable
    }
    return this.run(p, async () => {
      const { name, total, answer } = this.request(p, amount);
      const res = await answer;
      // What landed is the server's number.
      const done = amount ?? landedAmount(res.pending) ?? total;
      this.took(p, name, res, done);
      const target = res.encounter.combatants.find((c) => c.id === p.targetId);
      const hp =
        target?.hitPointsMax !== undefined
          ? ` ${target.label}: ${target.hitPointsCurrent ?? 0} de ${target.hitPointsMax} PV.`
          : '';
      const words = damageWords(p.healing);
      const plural = p.healing || done === 1 ? words.applied : 'aplicados';
      this.h.settled.set(
        amount === undefined || amount === total
          ? `${words.title} de ${done} ${words.applied}.${hp}`
          : `${done} de ${words.noun} ${plural} (o dado deu ${total}).${hp}`,
      );
    });
  }

  discard(p: PendingDamage): Promise<void> {
    return this.run(p, async () => {
      await this.sendDiscard(p);
      this.h.discarding.set(null);
      const { title, discarded } = damageWords(p.healing);
      this.h.settled.set(`${title} de ${totalOf(p, this.h.ignored(p.id))} ${discarded}.`);
    });
  }

  /** Every member of a card that waits, or `one` of them (with the master's own number). */
  applyMembers(card: DamageCard, one?: { p: PendingDamage; amount?: number }): Promise<void> {
    return this.several(card, one?.p, async (p) => {
      const { name, total, answer } = this.request(p, one?.amount);
      const res = await answer;
      this.took(p, name, res, one?.amount ?? landedAmount(res.pending) ?? total);
    });
  }

  discardMembers(card: DamageCard, one?: PendingDamage): Promise<void> {
    return this.several(card, one, (p) => this.sendDiscard(p));
  }

  /** The line that stays when no member of a card waits any more. */
  finish(card: DamageCard): void {
    const done = this.done();
    if (card.members.every((m) => m.away || done.has(m.p.id))) {
      const applied = card.members
        .filter((m) => typeof done.get(m.p.id) === 'number')
        .map((m) => this.h.encounter().combatants.find((c) => c.id === m.p.targetId)?.label ?? '');
      this.h.discarding.set(null);
      const line = settledLine(applied, card.members[0].p.healing);
      this.focusedLine.set(line);
      this.h.settled.set(line);
      this.focus('.settled', () => this.focusedLine.set(''));
    }
  }

  /** One `ApplyPendingDamage`, each damage with its own key. The answer is read by `took`, right where it is awaited. */
  private request(p: PendingDamage, amount?: number) {
    const ignore = this.h.ignored(p.id) ?? [];
    const name = `apply:${p.id}:${amount ?? 'rolled'}:${ignore.join(',')}`;
    const answer = this.api.attacks.applyDamage(
      this.h.campaignId(),
      this.h.encounter().id,
      p.id,
      amount,
      this.keyFor(name),
      ignore,
    );
    return { name, total: totalOf(p, ignore), answer };
  }

  /** Keeps what the damage took for its row and reminds of a concentration. */
  private took(
    p: PendingDamage,
    name: string,
    res: Awaited<ReturnType<CombatClient['attacks']['applyDamage']>>,
    landed: number,
  ): void {
    this.renewKey(name);
    this.record(p.id, landed);
    this.h.state().apply(res.encounter);
    this.h.other.set(null);
    const target = res.encounter.combatants.find((c) => c.id === p.targetId);
    this.reminders.add(res.encounter, p, res.pending, target);
    this.h.settledNote();
  }

  private async sendDiscard(p: PendingDamage): Promise<void> {
    const res = await this.api.attacks.discardDamage(
      this.h.campaignId(),
      this.h.encounter().id,
      p.id,
    );
    this.record(p.id, 'skipped');
    this.h.state().apply(res.encounter);
    this.h.settledNote();
  }

  /** The calls of several rows, one after the other in the order of the fight; the first failure stops them. */
  private several(
    card: DamageCard,
    one: PendingDamage | undefined,
    send: (p: PendingDamage) => Promise<unknown>,
  ): Promise<void> {
    const waiting = card.members.filter((m) => m.done === undefined && !m.away).map((m) => m.p);
    const damages = one ? [one] : waiting;
    const first = damages.find((p) => !applyHeldReason(this.h.encounter(), p));
    if (!first) {
      return Promise.resolve();
    }
    return this.run(
      first,
      async () => {
        for (const p of damages) {
          this.tried.set(p);
          await send(p);
          this.focusNext(card, p.id);
        }
        this.finish(card);
      },
      card.key,
    );
  }

  /** The row that asked is done: the focus goes to the next one that waits. */
  private focusNext(card: DamageCard, id: string): void {
    const done = this.done();
    const at = card.members.findIndex((m) => m.p.id === id);
    const next = [...card.members.slice(at + 1), ...card.members.slice(0, at)].find(
      (m) => !m.away && !done.has(m.p.id),
    );
    if (next) {
      this.focus(`[data-row-menu="${next.p.id}"]`);
    }
  }

  /** Moves the focus only when nobody else has it (a question that just opened keeps its own). */
  private focus(selector: string, elsewhere?: () => void): void {
    afterNextRender(
      () => {
        const at = document.activeElement;
        if (at && at !== document.body && !this.h.host.contains(at)) {
          elsewhere?.();
        } else {
          this.h.host.querySelector<HTMLElement>(selector)?.focus();
        }
      },
      { injector: this.injector },
    );
  }
}
