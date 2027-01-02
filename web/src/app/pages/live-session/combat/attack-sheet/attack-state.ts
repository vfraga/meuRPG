import { create } from '@bufbuild/protobuf';
import { type Signal, type WritableSignal, computed, linkedSignal, signal } from '@angular/core';

import {
  type AttackDistance,
  type AttackRoll,
  AttackRollSchema,
  type PendingDamage,
  PendingDamageStatus,
} from '../../../../../gen/meurpg/play/v1/combat_pb';
import { landingAmount } from '../../../../core/combat/amount-ignoring';
import type { AttackStage } from '../../../../core/combat/attack-flow';
import type { DistanceList } from '../../../../core/combat/live-distances';
import type { ExtraPick } from '../../../../core/combat/damage-parts';
import { awaitedLine } from '../../../../core/combat/reaction-master';
import { SheetReread } from '../../../../core/combat/sheet-reread';
import { SecondChoice, secondWords } from '../../../../core/combat/second-creature';
import { asksLucky } from '../../../../core/held-rolls/held-roll-offer';
import type { AttackSheetData, LiveAttack } from './attack-sheet-types';
import { followLegendary } from './legendary-live';
import type { SheetNotice } from '../sheet-undone';

/** Where the sheet opens: at the held roll's question, at the damage never rolled, at the roll of an opportunity attack
 * (the target is the mover), or at the target. */
function initialStage(data: AttackSheetData): AttackStage {
  if (data.held) {
    return asksLucky(data.held.offer) ? 'lucky' : 'inspire';
  }
  if (data.resume) {
    return 'damage';
  }
  return data.opportunity || data.target ? 'roll' : 'target';
}

/**
 * The attack as the fight has it now: the options' own list, so a target out of it is gone. A legendary attack's creature
 * is not the one those options are of: without a map its sheet reads that creature's own, and on a map it keeps the list it
 * opened with.
 */
function followAttack(
  stage: Signal<AttackStage>,
  sent: Signal<boolean>,
  data: AttackSheetData,
): Signal<LiveAttack> {
  const copy: DistanceList = { targets: data.targets, distances: data.distances ?? [] };
  const { live } = followLegendary(data);
  return linkedSignal<{ now: LiveAttack | null | undefined; open: boolean }, LiveAttack>({
    source: () => ({
      now: live?.(),
      open: !sent() && (stage() === 'target' || stage() === 'roll'),
    }),
    computation: ({ now, open }, previous) => (open && now ? now : (previous?.value ?? copy)),
  });
}

const NO_PARTS: PendingDamage['parts'] = [];

/** The second creature of the roll that was just made. */
export interface SecondTaken {
  readonly label: string;
  readonly pending: PendingDamage;
}

/** What the attack sheet is showing, shared by the parts that read and write it. */
export class AttackState {
  /** The held roll the sheet opens at (the screen was read again): its question, Lucky first. */
  readonly reopened: AttackSheetData['held'];
  readonly stage: WritableSignal<AttackStage>;
  readonly targetId: WritableSignal<string | null>;
  /** Without a map: the distance picked for the chosen target; `null` follows the one it opens on. */
  readonly distance = signal<AttackDistance | null>(null);
  /** A roll went out and was not refused: the server may have made it, so the sheet follows nothing. */
  readonly sent = signal(false);
  /** The targets, the distances that may be said and the counts, as the fight has them now; once sent, as they were. */
  readonly far: Signal<LiveAttack>;
  readonly typing = signal(false);
  /** What a player's sheet says in place of the rest (`followServer`). */
  notice: Signal<SheetNotice | null> = signal(null);
  /** How many times the master took back the damage alone: each roll again has its own key. */
  readonly redone = signal(0);
  /** Without a map: the attack put the two beside each other. */
  readonly nowBeside = signal(false);
  readonly busy = signal(false);
  readonly error = signal('');
  /** A refusal redrew the damage step: the focus is put back if what held it went away. */
  readonly lostFocus = signal(false);
  /** The refusal of two checks that spend one pool with a use for one: drawn under the checks, not at the top of the sheet. */
  readonly poolNotice = signal('');

  /** Back to the list of targets: the next roll is another one, made with the list as it is now. */
  toTargets(): void {
    this.typing.set(false);
    this.sent.set(false);
    this.stage.set('target');
  }

  /** Neither refusal holds any more (a check or the target changed). */
  clearRefusals(): void {
    this.error.set('');
    this.poolNotice.set('');
  }
  readonly roll: WritableSignal<AttackRoll | null>;
  /** The roll waits for an answer: neither a result nor the damage is told. */
  readonly asking = computed(() => this.stage() === 'lucky' || this.stage() === 'inspire');
  readonly pending: WritableSignal<PendingDamage | null>;
  /** The rows the waiting damage offers: the same list keeps the player's marks. */
  readonly offered = computed(() => this.pending()?.parts ?? NO_PARTS);
  /** The damage rolled, once it is. */
  readonly damage = signal<PendingDamage | null>(null);
  /** "Quem mais é atingido?": the second creature of a weapon cantrip. */
  readonly second: SecondChoice;
  /** What that creature took, once rolled: who was picked and its damage. */
  readonly secondTaken = signal<SecondTaken | null>(null);
  /** The second creature's words under the damage, once rolled; a player's character's dice are not told. */
  readonly also = computed(() => {
    const t = this.secondTaken();
    if (!t) {
      return null;
    }
    const { words, formula } = secondWords({ ...t.pending, amount: landingAmount(t.pending) });
    // While it waits for the master its dice are not told.
    const waits = t.pending.status === PendingDamageStatus.ROLLED;
    return { label: t.label, words, formula: waits ? '' : formula };
  });
  /** "O dano em Brasa espera o mestre.", while it waits. */
  readonly secondWaits = computed(() => {
    const t = this.secondTaken();
    return t && t.pending.status === PendingDamageStatus.ROLLED
      ? [`O dano em ${t.label} espera o mestre.`]
      : [];
  });
  /** Who is waited for while the hit's damage waits. */
  readonly waitingLine = computed(() =>
    awaitedLine(this.data.state.encounter(), !!this.data.master),
  );
  /** The read of a hit or a damage that waits. */
  readonly reread = new SheetReread();
  /** The extras marked in the damage step. */
  readonly picks = signal<readonly ExtraPick[]>([]);

  constructor(readonly data: AttackSheetData) {
    this.reopened = data.held;
    this.stage = signal(initialStage(data));
    this.targetId = signal(
      data.opportunity?.targetId ?? this.reopened?.offer.targetId ?? data.target ?? null,
    );
    this.roll = signal(
      this.reopened
        ? create(AttackRollSchema, {
            attackerId: data.attackerId,
            targetId: this.reopened.offer.targetId,
            attackKey: this.reopened.offer.attackKey,
            d20: this.reopened.offer.d20,
          })
        : null,
    );
    this.pending = signal(data.resume?.pending ?? null);
    this.far = followAttack(this.stage, this.sent, data);
    this.second = new SecondChoice(
      this.pending,
      computed(() => data.state.encounter()),
    );
  }
}
