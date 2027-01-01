import { sided, targetSide } from '../../../../core/combat/target-side';
import { type Signal, computed, effect, untracked } from '@angular/core';

import type { AttackDistance } from '../../../../../gen/meurpg/play/v1/combat_pb';

import { SpellTargetKind } from '../../../../../gen/meurpg/rules/v1/rules_pb';

import {
  type SlotRow,
  dartsAt,
  dartTargets,
  dartsPlaced,
  dartsStatus,
  pickLimit,
  dealOne,
  defaultSlot,
  lastSlotWarning,
  slotRows,
  spellKind,
  targetRule,
  toggled,
} from '../../../../core/combat/cast-flow';
import type { Square } from '../../../../core/combat/combat-grid';
import { isPlayer, saidName } from '../../../../core/combat/combat-view';
import { isCreature } from '../../../../core/combat/creature-names';
import { type DistanceRow, withMark } from '../../../../core/combat/reach-mark';
import type { DistanceList } from '../../../../core/combat/live-distances';
import { poolDice } from '../../../../core/combat/hp-effects';
import { needsAbility } from '../../../../core/effects/ability-choice';
import { needsCondition } from '../../../../core/effects/condition-choice';
import {
  DISTANT_KEY,
  type MetamagicPicks,
  NO_PICKS,
  TWINNED_KEY,
  chosenLine,
  metamagicCost,
  metamagicRows,
  toggledOption,
} from '../../../../core/resources/metamagic';
import { tableOptionRows, toggledTable } from '../../../../core/combat/table-cast-options';
import type { Pool } from '../../../../core/resources/pools';
import type { CastArea } from './cast-area';
import {
  castMissing,
  castRowsOf,
  damageChoicesOf,
  damageTypeOf,
  idsWhere,
  picksAfterTargets,
  rayRowsOf,
  reachAskOf,
  reachFtOf,
  sculptRowsOf,
  sculptedIdsOf,
  targetsMissingText,
  toggledSculpt,
} from './cast-sheet-view';
import type { CastState } from './cast-state';
import { CastDistances } from './cast-distances';
import { fitCast } from './cast-fit';
import { CastWeapon } from './cast-weapon';
import type { SculptRow } from './sculpt-picker';

/** The choices of a cast before it is sent: the slot, the targets or darts, the damage type, the ability, the
 * Metamagic options and the creatures Sculpt Spells spares; and what is still missing for the button. */
export class CastChoices {
  readonly asksAbility: boolean;
  /** A release carries no choice: the window's answer has no field for one. */
  readonly asksCondition: boolean;
  readonly metaOptions: NonNullable<CastState['data']['metamagic']>;
  readonly sorceryPoints: Pool | null;
  readonly sculptOffered: boolean;
  /** The grant the spell is cast through, if any. */
  readonly grant: NonNullable<CastState['data']['grant']> | null;
  readonly weapon: CastWeapon;
  /** The slots to pick from: a granted spell has none to pick unless its grant allows one. */
  readonly rows = computed(() =>
    this.grant && !this.grant.alsoWithSlot
      ? []
      : slotRows(this.s.data.level, this.s.data.slots, this.s.data.usage, this.s.data.pact),
  );
  readonly viaGrant = computed(() => this.s.viaGrant());
  readonly kind = computed(() => spellKind(this.s.data.spellKey, this.s.details()));
  /** Sono and Leque Cromático roll a pool of dice: the dice at this slot. */
  readonly pool = computed(() =>
    this.kind() === 'pool' ? poolDice(this.s.details(), this.s.slotLevel()) : null,
  );
  /** The roll the sheet asks for before the cast: the d20 of a spell attack, or the pool when the
   * table's dice may be typed (with the app rolling every die, "Conjurar" is enough). */
  readonly usesPicker = computed(
    () => this.kind() === 'attack' || (this.kind() === 'pool' && this.canTypeDamage),
  );
  /** A spell that reads hit points says its area: who is in it is for the caster to say. */
  readonly hpArea = computed(() => this.kind() === 'pool');
  readonly rule = computed(() =>
    targetRule(
      this.s.data.targets,
      this.s.data.casterId,
      this.s.entryLevel(),
      this.s.slotLevel(),
      // With Twinned Spell the spell keeps its own number: the server refuses a second target, the master's too.
      !!this.s.data.master && !this.s.chosenMeta().includes(TWINNED_KEY),
    ),
  );
  readonly dartsTotal = computed(() =>
    dartsAt(this.s.data.targets?.darts ?? [], this.s.slotLevel()),
  );
  /** The rays' shares in the order the cast sends them: for Raio Ardente, the order of the targets listed. */
  readonly dartShares = computed(() => {
    const shares = dartTargets(this.s.dealt());
    if (!this.rule().rays) {
      return shares;
    }
    const at = this.targetRows().map((t) => t.id);
    return shares.sort((a, b) => at.indexOf(a.combatantId) - at.indexOf(b.combatantId));
  });
  /** Who a spell attack is made at, one entry for each attack roll: Twinned Spell's second target comes last, where the server
   * appends it. */
  readonly attackedIds = computed(() => {
    if (this.rule().kind === 'darts') {
      return this.dartShares().map((s) => s.combatantId);
    }
    const twinned = this.s.chosenMeta().includes(TWINNED_KEY) ? this.s.picks().twinned : '';
    return twinned ? [...this.s.chosen(), twinned] : this.s.chosen();
  });
  /** One row for each attack roll (ray) of a spell attack: Raio Ardente's rays, else one for each target. */
  readonly rayRows = computed(() =>
    rayRowsOf(
      this.rule().rays
        ? this.dartShares()
        : this.attackedIds().map((combatantId) => ({ combatantId })),
      this.targetRows(),
      this.npcs(),
      this.creatures(),
    ),
  );
  /** How many attack rolls the cast makes: all of Raio Ardente's rays, placed or not. */
  readonly rayCount = computed(() =>
    this.rule().rays
      ? // The master may hand out rays past the slot's number: each one dealt is rolled.
        Math.max(this.dartsTotal(), dartsPlaced(this.s.dealt()))
      : this.rayRows().length,
  );
  /** A spell attack of several attack rolls: physical dice take one d20 (or pair) for each. */
  readonly severalRays = computed(() => this.kind() === 'attack' && this.rayCount() > 1);
  /** Distant Spell is chosen: the server lists who is too far with it (`tooFarDistant`). */
  readonly distant = computed(() => this.s.chosenMeta().includes(DISTANT_KEY));
  private readonly reachFt = computed(() => reachFtOf(this.s.details()));
  readonly targetList = computed(() => {
    const rows = castRowsOf(
      this.s.data.targets && { ...this.s.data.targets, targets: [...this.far().targets] },
      this.kind(),
      this.s.data.casterId,
      this.reachFt(),
      this.distant(),
      !!this.s.data.master,
    );
    // An NPC's own row: the master is not the caster, so it reads "quem conjura" and not "você".
    return this.weapon.list(
      this.s.data.npcName
        ? rows.map((r) => (r.id === this.s.data.casterId ? { ...r, sub: 'quem conjura' } : r))
        : rows,
    );
  });
  /** The spell's targets and distances, as the fight has them now. */
  readonly far: Signal<DistanceList>;
  private readonly reach: CastDistances;
  /** Without a map, a spell that rolls to hit: how far each target is, by id. */
  readonly distanceRows: Signal<ReadonlyMap<string, DistanceRow>>;
  /** The line the roll buttons are described by: a choice beyond the range; `''` for none. */
  readonly beyondLineId: Signal<string>;
  /** A player's choice does not reach: nothing is rolled. */
  readonly refused: Signal<boolean>;
  /** The rows, the caster's own side last. */
  readonly targetRows = computed(() => {
    const rows = this.targetList().rows;
    const all = this.s.data.state.encounter()?.combatants ?? [];
    const ids = rows.map((r) => r.id);
    const { casterId, master } = this.s.data;
    return sided(rows, targetSide(all, casterId, ids, !!master, this.kind() === 'attack'));
  });
  /** #1475: without a map the sheet asks, for a ranged or touch spell with no attack roll, whether each target is beyond reach. */
  readonly reachAsk = computed(() =>
    this.hpArea()
      ? null
      : reachAskOf(
          this.s.details(),
          this.kind(),
          this.s.data.theatre === undefined ? !!this.s.data.map : !this.s.data.theatre,
          !!this.s.data.master,
          this.hasArea(),
        ),
  );
  /** The spell's target is an area. A combat without a map sends no area shape (nothing is placed), so the spell's own
   * target says it. */
  private readonly hasArea = computed(
    () => this.s.details()?.target?.kind === SpellTargetKind.AREA,
  );
  /** The targets that get the mark: the ones the spell can reach, not the caster. */
  readonly reachRows = computed(
    () =>
      new Set(
        this.reachAsk()
          ? this.targetRows()
              .filter((t) => !t.blocked && t.id !== this.s.data.casterId)
              .map((t) => t.id)
          : [],
      ),
  );
  /** The marks the cast sends: only of a target that gets the mark. */
  readonly beyondIds = computed(() => this.s.beyond().filter((id) => this.reachRows().has(id)));
  readonly npcs = computed(() =>
    idsWhere(this.s.data.state.encounter()?.combatants ?? [], (c) => !isPlayer(c)),
  );
  readonly creatures = computed(() =>
    idsWhere(this.s.data.state.encounter()?.combatants ?? [], isCreature),
  );
  /** The damage types a spell lets the caster pick among; empty when it offers no choice. */
  readonly damageChoices = computed(() => damageChoicesOf(this.s.details()));
  readonly damageType = computed(() => damageTypeOf(this.damageChoices(), this.s.pickedType()));
  /** The last slot of a character; its words are "seu", so an NPC's sheet says nothing. */
  readonly warning = computed(() =>
    this.s.data.npcName
      ? ''
      : lastSlotWarning(this.s.slot(), this.s.data.shieldFree, this.s.data.shieldName),
  );
  /** The cast options of the table features, with their state. */
  readonly tableRows = computed(() =>
    tableOptionRows(this.s.data.tableOptions ?? [], this.s.tableTicked(), this.s.tableTypes()),
  );
  readonly metaRows = computed(() => metamagicRows(this.metaOptions, this.s.chosenMeta()));
  readonly metaCost = computed(() => metamagicCost(this.metaOptions, this.s.chosenMeta()));
  readonly metaLine = computed(() => chosenLine(this.metaOptions, this.s.chosenMeta()));
  readonly saidNames = computed(
    () => new Map(this.s.data.state.encounter()?.combatants.map((c) => [c.id, saidName(c)])),
  );
  /** The creatures the options of Metamagic can pick among: the spell's own targets that can be chosen. */
  readonly metaCandidates = computed(() => this.targetRows().filter((t) => !t.blocked));
  /** 1 + the level the spell is cast at (a cantrip is level 0). */
  readonly sculptLimit = computed(() => 1 + (this.s.data.level > 0 ? this.s.slotLevel() : 0));
  /** The creatures the caster can spare: the others in the placed area, or the ones ticked in the list; allies first. */
  readonly sculptRows = computed<SculptRow[]>(() =>
    sculptRowsOf(
      this.sculptOffered,
      this.area.flow?.preview(),
      !!this.area.flow,
      this.targetRows(),
      this.s.chosen(),
    ).map((r) => ({ ...r, label: this.saidNames().get(r.id) ?? r.label })),
  );
  /** Why "Conjurar" is not ready yet, in words; empty when it is. */
  readonly missing = computed(() =>
    castMissing({
      detailsRead: !!this.s.details(),
      detailsFailed: this.s.detailsFailed(),
      level: this.s.data.level,
      slotChosen: !!this.s.slot() || this.viaGrant() || !!this.s.data.release,
      spellKey: this.s.data.spellKey,
      ability: this.s.ability(),
      condition: this.asksCondition ? this.s.condition() : null,
      placedArea: !!this.area.flow,
      destinationMissing:
        this.s.teleportFt > 0 && !this.s.data.master && this.s.destination() === null,
      targets: () =>
        targetsMissingText(this.rule(), {
          chosen: this.s.chosen().length,
          dealt: this.s.dealt(),
          darts: this.dartsTotal(),
        }) || this.weapon.missing(),
      metaOptions: this.metaOptions,
      chosenMeta: this.s.chosenMeta(),
      picks: this.s.picks(),
      sorceryPoints: this.sorceryPoints,
    }),
  );
  readonly ready = computed(() => this.missing() === '');
  /** The "blocked" line of any other spell; a spell cast on a weapon has its own line. */
  readonly blockLine = computed(() => (this.weapon.asks ? '' : this.missing()));
  /** Magic Missile's count, in the footer next to the button: it states what is missing, and when all are placed. */
  readonly dartsLine = computed(() => {
    if (this.rule().kind !== 'darts' || this.dartsTotal() === 0) {
      return '';
    }
    return dartsStatus(this.dartsTotal(), this.s.dealt(), this.rule().rays);
  });

  /** The count of an attack's rays (Raio Ardente): `placed` once all have a target, else `owed`. */
  readonly raysLine = computed(() => {
    const line = this.kind() === 'attack' && this.rule().rays ? this.dartsLine() : '';
    const placed = dartsPlaced(this.s.dealt());
    // Past the slot's number the count of the master's warning says it, so this line is not said.
    return {
      placed: placed === this.dartsTotal() ? line : '',
      owed: placed < this.dartsTotal() ? line : '',
    };
  });

  constructor(
    private readonly s: CastState,
    private readonly area: CastArea,
    /** A choice changed: the typed text is dropped (RN-18). */
    private readonly changed: () => void,
    private readonly canTypeDamage: boolean,
  ) {
    this.grant = s.data.grant ?? null;
    this.asksAbility = needsAbility(s.data.spellKey);
    this.asksCondition = needsCondition(s.data.spellKey) && !s.data.release;
    this.metaOptions = s.data.metamagic ?? [];
    this.sorceryPoints = s.data.sorceryPoints ?? null;
    this.sculptOffered = s.data.sculptSpells ?? false;
    this.weapon = new CastWeapon(s, () => this.far().targets);
    this.reach = new CastDistances(s, {
      kind: () => this.kind(),
      aimed: (id) => this.aimed().includes(id),
    });
    this.far = this.reach.far;
    this.distanceRows = this.reach.rows;
    this.beyondLineId = this.reach.beyondLineId;
    this.refused = this.reach.refused;
    // The lowest free slot is chosen, as the design draws it; an only target
    // and an only reachable dart target are chosen too.
    const first = this.grant ? null : defaultSlot(this.rows());
    if (first) {
      s.slot.set(first);
    }
    effect(() => this.keepFitting());
  }

  /** When the targets list or the slot changes the choice may no longer fit. A cast that is made stays as it was. */
  private keepFitting(): void {
    if (this.s.done()) {
      return;
    }
    const fits = {
      rows: this.targetRows(),
      rule: this.rule(),
      darts: () => this.dartsTotal(),
    };
    if (fitCast(this.s, fits)) {
      untracked(() => this.changed());
    }
  }

  /** The Sculpt Spells ids the cast sends. */
  sculptedIds(): string[] {
    return sculptedIdsOf(this.s.sculpted(), this.sculptRows(), this.sculptLimit());
  }

  /** A choice was made: the cast being built changes, and the last error is no longer true. */
  private chose(): void {
    this.changed();
    this.s.error.set('');
  }

  /** The targets the cast goes to: ticked, or given a ray or a dart. */
  readonly aimed = computed(() =>
    this.rule().kind === 'darts'
      ? [...this.s.dealt()].filter(([, n]) => n > 0).map(([id]) => id)
      : this.s.chosen(),
  );

  pickDistance(m: { id: string; distance: AttackDistance }): void {
    this.reach.pick(m);
    this.chose();
  }

  markBeyond(m: { id: string; beyond: boolean }): void {
    this.s.beyond.set(withMark(this.s.beyond(), m.id, m.beyond));
    this.chose();
  }

  toggleSculpt(id: string): void {
    this.s.sculpted.set(toggledSculpt(this.s.sculpted(), id, this.sculptLimit()));
    this.chose();
  }

  pickAbility(key: string): void {
    this.s.ability.set(key);
    this.chose();
  }

  pickCondition(key: string): void {
    this.s.condition.set(key);
    this.chose();
  }

  pickDamageType(key: string): void {
    this.s.pickedType.set(key);
    this.chose();
  }

  /** The square the teleport takes the caster to, or `null` when the last one tried cannot be used. */
  pickDestination(square: Square | null): void {
    this.s.destination.set(square);
    this.chose();
  }

  /** "Sem espaço (usa a concessão)" on or off: off asks for a slot, the lowest free one first. */
  setFreeCast(on: boolean): void {
    this.s.freeCast.set(on);
    this.s.slot.set(on ? null : defaultSlot(this.rows()));
  }

  pickSlot(row: SlotRow): void {
    this.s.slot.set(row);
    this.chose();
  }

  toggleTable(key: string): void {
    this.s.tableTicked.set(toggledTable(this.s.tableTicked(), key));
    this.chose();
  }

  pickTableType(key: string, type: string): void {
    this.s.tableTypes.update((t) => ({ ...t, [key]: type }));
    this.chose();
  }

  toggleMeta(key: string): void {
    this.s.chosenMeta.set(toggledOption(this.s.chosenMeta(), key));
    this.chose();
  }

  setPicks(picks: MetamagicPicks): void {
    this.s.picks.set(picks);
    this.chose();
  }

  /** "Sem Metamagia": the spell is cast as it is. */
  noMetamagic(): void {
    this.s.chosenMeta.set([]);
    this.s.picks.set(NO_PICKS);
    this.changed();
  }

  toggle(id: string): void {
    this.s.listAsking.set(false);
    const bearer = this.s.chosen()[0];
    this.s.chosen.set(toggled(this.rule(), this.s.chosen(), id));
    if (this.s.chosen()[0] !== bearer) {
      this.s.weapon.set('');
    }
    // A creature no longer a target cannot stay the second target or the one with disadvantage.
    this.s.picks.update((p) => picksAfterTargets(p, this.s.chosen()));
    this.reach.forget();
    this.chose();
  }

  pickWeapon(key: string): void {
    this.s.weapon.set(key);
    this.chose();
  }

  deal(change: { id: string; delta: 1 | -1 }): void {
    this.s.dealt.set(
      dealOne(this.s.dealt(), change.id, change.delta, pickLimit(this.rule(), this.dartsTotal())),
    );
    this.reach.forget();
    this.chose();
  }
}
