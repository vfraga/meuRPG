import {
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
  viewChild,
} from '@angular/core';
import { landingAmount } from '../../../../core/combat/amount-ignoring';
import { create } from '@bufbuild/protobuf';
import { Code, ConnectError } from '@connectrpc/connect';
import { MatButtonModule } from '@angular/material/button';
import { MatIconModule } from '@angular/material/icon';

import {
  EncounterStatus,
  PendingDamageSchema,
  PendingDamageStatus,
} from '../../../../../gen/meurpg/play/v1/combat_pb';
import type { TrapDamage } from '../../../../../gen/meurpg/play/v1/traps_pb';
import { CastingClient } from '../../../../core/casting/casting-client';
import { focusWithRing } from '../../../../core/creatures/focus-ring';
import { hitPointsAfter } from '../../../../core/combat/attack-flow';
import { CombatClient } from '../../../../core/combat/combat-client';
import type { CombatState } from '../../../../core/combat/combat-state';
import { applyHeldReason } from '../../../../core/combat/reaction-master';
import { isPlayer } from '../../../../core/combat/combat-view';
import { goneError } from '../../../../core/combat/gone-errors';
import { damageFormula } from '../../../../core/combat/combat-dice';
import { newKey } from '../../../../core/connect/idempotency';
import { trapErrorMessage } from '../../../../core/traps/trap-errors';
import { TrapsClient } from '../../../../core/traps/traps-client';
import { joinDots } from '../../../../core/format/text';
import { InstantDeathNotice } from '../../../../shared/instant-death-mark/instant-death-mark';
import type { VitalsVm } from '../../../../core/play/live-session.types';
import { ConcentrationLine } from '../../concentration-line/concentration-line';
import {
  type ConcentrationLineData,
  askDamage,
  castSpellName,
} from '../../concentration-line/concentration-line.types';
import { DamageBreakdown } from '../../combat/damage-parts/damage-breakdown';
import { effectLine } from '../../combat/npc-card/pending-damage-card';

/** A number typed for the damage to apply: a whole number from 0 to 1000 (what `ApplyTrapDamage` takes), or `null`. */
export function parseAmount(text: string): number | null {
  const t = text.trim();
  if (!/^\d{1,4}$/.test(t)) {
    return null;
  }
  const n = Number(t);
  return n <= 1000 ? n : null;
}

/**
 * The damage a fired trap did to a player's character, waiting for the master (E9-08 4, MR-035, RN-02): it
 * appears on its own (a polite live region says who and how much), in a combat or outside one. The number
 * is editable and starts from what the server says would land, under the combat card's line of resistance,
 * vulnerability or immunity (#1166); the card shows the character's hit points before and after, "Aplicar N de
 * dano" is the one filled button and "Não aplicar" asks in place.
 * In a combat the damage is a pending one, applied with the combat's own call (the combat on screen reads the
 * answer); outside one, with `ApplyTrapDamage` (the character's new vitals arrive on the stream). A damage outside a
 * combat that asks a concentration save puts the concentration line under "aplicado" until the panel's next action
 * (#1627). When the spell is one the running combat holds, the line asks the save of the character's combatant.
 */
@Component({
  selector: 'app-trap-damages',
  imports: [ConcentrationLine, DamageBreakdown, InstantDeathNotice, MatButtonModule, MatIconModule],
  templateUrl: './trap-damages.html',
  styleUrl: './trap-damages.scss',
})
export class TrapDamages {
  private readonly traps = inject(TrapsClient);
  private readonly combatApi = inject(CombatClient);
  private readonly casting = inject(CastingClient);
  private readonly injector = inject(Injector);
  private readonly said = viewChild<ElementRef<HTMLElement>>('said');

  readonly damages = input.required<readonly TrapDamage[]>();
  readonly campaignId = input.required<string>();
  readonly vitals = input<readonly VitalsVm[]>([]);
  /** The combat on screen, which reads the answer of an apply made in it. */
  readonly combat = input<CombatState | null>(null);
  /** How many actions the panel has started on its traps (reveal, fire, disarm): the concentration line leaves with the next. */
  readonly panelActions = input(0);
  /** An apply or a discard went through: the board reads again. */
  readonly settled = output<string>();

  protected readonly waiting = computed(() =>
    this.damages()
      .filter((d) => d.status === PendingDamageStatus.ROLLED)
      .map((d) => this.describe(d)),
  );
  protected readonly typed = signal<ReadonlyMap<string, string>>(new Map());
  protected readonly discarding = signal<string | null>(null);
  protected readonly busy = signal(false);
  protected readonly error = signal('');
  protected readonly done = signal('');
  protected readonly line = signal<ConcentrationLineData | null>(null);
  /** Why the line's button was refused; it goes with the line. */
  protected readonly refusal = linkedSignal({ source: this.line, computation: () => '' });
  /** A request is in the air or a line is on the card: the panel that holds it must stay. */
  readonly holds = computed(() => this.busy() || this.line() !== null);
  private readonly keys = new Map<string, string>();
  private readonly safe = viewChild('safe', { read: ElementRef<HTMLButtonElement> });

  /** What a screen reader hears when a damage appears. */
  protected readonly announcement = computed(() =>
    this.waiting()
      .map((w) => {
        // The final number is said whenever it is not the rolled one: the steps, or the half of a passed save.
        const rolled = w.d.roll?.total ?? w.d.amount;
        const after =
          w.d.steps.length || w.base !== rolled ? `. Dano depois dos ajustes: ${w.base}` : '';
        return `${w.title}: ${w.formula}${after}, esperando você aplicar.`;
      })
      .join(' '),
  );

  private describe(d: TrapDamage) {
    const vitals = this.vitals().find((v) => v.characterId === d.characterId);
    const base = landingAmount(d);
    const text = this.typed().get(d.id) ?? String(base);
    const amount = parseAmount(text);
    const typeWord = d.damageTypePt ? `de ${d.damageTypePt}` : '';
    return {
      d,
      base,
      title: `${d.trapName || 'A armadilha'} pegou ${d.characterName || 'um personagem'}`,
      formula: d.roll ? damageFormula(d.roll, d.damageTypePt) : `${d.amount} de dano`,
      sub: joinDots(
        [d.half ? 'metade, o teste passou' : '', 'esperando você aplicar'].filter(Boolean),
      ),
      label: d.damageTypePt ? `Dano ${typeWord} a aplicar` : 'Dano a aplicar',
      text,
      amount,
      held: this.heldWhy(d),
      beast:
        vitals?.wildShape && amount !== null
          ? effectLine(
              {
                label: d.characterName,
                hitPointsCurrent: vitals.hitPointsCurrent,
                hitPointsMax: vitals.hitPointsMax,
                hitPointsTemporary: vitals.hitPointsTemporary,
                wildShapeBeastKey: vitals.wildShape.beastKey,
                wildShapeBeastNamePt: vitals.wildShape.beastNamePt,
                wildShapeHitPointsCurrent: vitals.wildShape.hitPointsCurrent,
                wildShapeHitPointsMax: vitals.wildShape.hitPointsMax,
              },
              amount,
            )
          : '',
      hp: vitals
        ? {
            name: d.characterName,
            now: vitals.hitPointsCurrent,
            max: vitals.hitPointsMax,
            after:
              amount === null
                ? vitals.hitPointsCurrent
                : hitPointsAfter(vitals.hitPointsCurrent, vitals.hitPointsTemporary, amount),
          }
        : null,
    };
  }

  /** Why "Aplicar" is off in a fight, or '': a window of the combat holds the damage. A trap's damage has no cast, so
   * every window that holds the combat holds it, as on the server. */
  private heldWhy(d: TrapDamage): string {
    const e = d.encounterId ? this.combat()?.encounter() : null;
    return e && e.id === d.encounterId
      ? applyHeldReason(e, create(PendingDamageSchema, { id: d.id, targetId: d.combatantId }))
      : '';
  }

  constructor() {
    effect(() => {
      this.panelActions();
      this.line.set(null);
    });
  }

  /** The line's button left it: the focus goes to what was applied. */
  protected focusDone(): void {
    afterNextRender(() => focusWithRing(this.said()?.nativeElement), { injector: this.injector });
  }

  protected type(id: string, event: Event): void {
    const value = (event.target as HTMLInputElement).value;
    this.typed.update((m) => new Map(m).set(id, value));
  }

  private keyFor(scope: string, id: string): string {
    const k = `${scope}:${id}`;
    let key = this.keys.get(k);
    if (!key) {
      key = newKey();
      this.keys.set(k, key);
    }
    return key;
  }

  protected askDiscard(id: string): void {
    this.discarding.set(id);
    afterNextRender(() => focusWithRing(this.safe()?.nativeElement), { injector: this.injector });
  }

  /**
   * "Aplicar N de dano". In a combat the number is sent when it is not the one the card starts from (the pending
   * damage keeps its steps). Outside one it always is: the server would work the steps out again, and the card may
   * be older than the character's effects; it marks the number as the master's only when it differs from its own.
   */
  protected async apply(d: TrapDamage, amount: number | null): Promise<void> {
    if (amount === null || this.busy() || this.heldWhy(d)) {
      return;
    }
    const changed = !d.encounterId || amount !== landingAmount(d) ? amount : undefined;
    // One key for each request the server can tell apart: with no number it works the amount out itself.
    const scope = `apply-${changed ?? 'computed'}`;
    await this.run(d, async () => {
      let asked: { dc: number; castId: string } | undefined;
      let landed = amount;
      if (d.encounterId) {
        const res = await this.combatApi.attacks.applyDamage(
          this.campaignId(),
          d.encounterId,
          d.id,
          changed,
          this.keyFor(scope, d.id),
        );
        this.combat()?.apply(res.encounter);
      } else {
        const res = await this.traps.applyDamage(
          this.campaignId(),
          d.id,
          changed,
          this.keyFor(scope, d.id),
        );
        asked = { dc: res.concentrationDc, castId: res.concentrationCastId };
        landed = res.damage?.appliedAmount ?? amount;
      }
      this.done.set(`Dano de ${landed} aplicado a ${d.characterName}.`);
      this.settled.emit(d.id);
      // A DC with no cast id is a concentration the running combat holds.
      if (asked && asked.dc > 0 && !asked.castId) {
        this.line.set(this.combatLine(d, asked.dc, landed));
      }
      // A cast id with no DC is a concentration that ended at 0 hit points.
      if (asked && asked.dc > 0 && asked.castId) {
        const campaignId = this.campaignId();
        const actions = this.panelActions();
        const spell = await castSpellName(this.casting, campaignId, asked.castId);
        // An action of the panel while the name was read takes the line with it.
        if (actions === this.panelActions()) {
          this.line.set({
            name: d.characterName,
            spell,
            dc: asked.dc,
            target: { mode: 'outside', campaignId, castId: asked.castId },
          });
        }
      }
    });
  }

  /** The line of the character's combatant in the running combat; `null` when it is not on the page. */
  private combatLine(d: TrapDamage, dc: number, lost: number): ConcentrationLineData | null {
    const state = this.combat();
    const encounter = state?.encounter();
    const combatant = encounter?.combatants.find(
      (c) => isPlayer(c) && c.characterId === d.characterId,
    );
    if (!state || encounter?.status !== EncounterStatus.ACTIVE || !combatant?.concentrationSpell) {
      return null;
    }
    return {
      name: d.characterName,
      spell: combatant.concentrationSpellNamePt || 'uma magia',
      dc,
      target: {
        mode: 'character',
        campaignId: this.campaignId(),
        encounterId: encounter.id,
        combatantId: combatant.id,
        damage: askDamage(lost, dc),
        state,
      },
    };
  }

  protected async discard(d: TrapDamage): Promise<void> {
    await this.run(d, async () => {
      if (d.encounterId) {
        const res = await this.combatApi.attacks.discardDamage(
          this.campaignId(),
          d.encounterId,
          d.id,
        );
        this.combat()?.apply(res.encounter);
      } else {
        await this.traps.discardDamage(this.campaignId(), d.id, this.keyFor('discard', d.id));
      }
      this.discarding.set(null);
      this.done.set(`Dano de ${landingAmount(d)} descartado.`);
      this.settled.emit(d.id);
    });
  }

  private async run(d: TrapDamage, work: () => Promise<void>): Promise<void> {
    if (this.busy()) {
      return;
    }
    this.busy.set(true);
    this.error.set('');
    this.line.set(null);
    try {
      await work();
    } catch (err) {
      const gone =
        !!d.encounterId && ConnectError.from(err, Code.Unavailable).code === Code.NotFound;
      this.error.set(gone ? goneError('damage', err) : trapErrorMessage(err, 'resolver o dano'));
    } finally {
      this.busy.set(false);
    }
  }
}
