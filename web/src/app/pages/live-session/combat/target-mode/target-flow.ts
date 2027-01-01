import type { SpellKind } from '../../../../core/combat/cast-flow';
import {
  type TargetRule,
  castLevelOf,
  defaultSlot,
  slotRows,
  targetRule,
} from '../../../../core/combat/cast-flow';
import { attackName } from '../../../../core/combat/combat-options';
import {
  type PickRow,
  attackNumbers,
  attackPickRows,
  castPickRows,
  counts,
} from '../../../../core/combat/target-pick';
import { sided, targetSide } from '../../../../core/combat/target-side';
import { weaponWhy } from '../../../../core/combat/weapon-choice';
import {
  type ContestAttackOption,
  ContestTargetReason,
} from '../../../../../gen/meurpg/play/v1/contest_types_pb';
import { AreaPlacement, type Combatant } from '../../../../../gen/meurpg/play/v1/combat_pb';
import type { AttackSheetData } from '../attack-sheet/attack-sheet-types';
import type { CastSheetData } from '../cast-sheet/cast-sheet-types';
import { type PickAction, type PickContent, TargetMode } from './target-mode';

/** The attack that opens its sheet with the target named. */
const ONE: TargetRule = { kind: 'single', max: 1, min: 1 };

/** What the flow reads from the combat screen. */
export interface TargetFlowDeps {
  /** The turn on a drawn battle map (the player's own, or the character the master acts for; not the theatre of the mind). */
  readonly onMap: () => boolean;
  /** Everyone in the combat, to tell the attacker's side. */
  readonly combatants?: () => readonly Combatant[];
  /** The one who acts this turn, for "Agarrar" and "Empurrar". */
  readonly actor?: () => string;
  /** The combatant has a square on the map, so a token to tap. */
  readonly placed: (id: string) => boolean;
  /** The map comes into view (and into the highlight). */
  readonly reveal: () => void;
  /** The element the player pressed, where the focus goes back to. */
  readonly origin: () => HTMLElement | null;
  /** The character the master acts for, or `''`. */
  readonly by?: () => string;
  /** The master chooses: a creature out of the rules is tapped too, and the server warns. */
  readonly master?: () => boolean;
}

/** The spell's targets chosen on the map, as the cast sheet takes them. */
export interface CastPreset {
  readonly chosen: readonly string[];
  readonly dealt: ReadonlyMap<string, number>;
}

/**
 * Starts the choice of a target on the map for the actions of the player's own turn (C7-04, C7-05): an attack with its target
 * list, a spell that aims at one or several creatures, "Agarrar" and "Empurrar". Each `start` returns `false` when the map
 * cannot be the way (no map, nobody on it to tap, an area spell that is placed instead): the page then opens the sheet as it
 * always did. The targets, their reach, cover and disadvantage are what the server sends for the sheet, read again with each
 * answer until the choice ends; nothing is judged here.
 */
export class TargetFlow {
  constructor(
    readonly mode: TargetMode,
    private readonly deps: TargetFlowDeps,
  ) {}

  /** An attack with a weapon or a spell attack roll. `open` is the attack sheet (with the target, or without). */
  attack(
    build: () => AttackSheetData | null,
    reading: () => string,
    open: (target: string | null) => void,
  ): boolean {
    const read = (): PickContent | null => {
      const data = build();
      if (!data) {
        return null;
      }
      const rows = attackPickRows(data.targets, data.attack, data.attackerId, this.master());
      return {
        name: attackName(data.attack),
        ...this.sides(data.attackerId, rows, true),
        rule: ONE,
        detail: attackNumbers(data.attack),
      };
    };
    const key = build()?.attack.key ?? '';
    return this.begin({ key, reading, open: (picks) => open(picks?.[0] ?? null) }, read);
  }

  /** A spell with one target, several, or darts or rays to hand out; an area, a teleport and a spell on the caster keep the sheet. */
  cast(
    build: () => CastSheetData | null,
    reading: () => string,
    kind: SpellKind,
    open: (preset: CastPreset | null) => void,
  ): boolean {
    const read = (): PickContent | null => {
      const data = build();
      const targets = data?.targets;
      if (!data || !targets || targets.teleportRangeFt > 0 || kind === 'pool' || areaPlaced(data)) {
        return null;
      }
      const rule = this.castRule(data);
      if (rule.kind === 'none' || (rule.kind === 'multi' && rule.min === 0)) {
        return null;
      }
      const keepCaster = kind === 'heal' || kind === 'plain' || kind === 'attack';
      return {
        name: data.name,
        ...this.sides(data.casterId, castRows(data, keepCaster, this.master()), kind === 'attack'),
        rule,
        detail: castNumbers(data, kind),
      };
    };
    const darts = read()?.rule.kind === 'darts';
    const preset = (picks: readonly string[]): CastPreset => ({
      chosen: darts ? [] : picks,
      dealt: darts ? counts(picks) : new Map(),
    });
    const key = build()?.spellKey ?? '';
    return this.begin({ key, reading, open: (picks) => open(picks ? preset(picks) : null) }, read);
  }

  /** "Agarrar" and "Empurrar": the creatures at reach no more than a size above the player's. */
  contest(
    build: () => ContestAttackOption | undefined,
    reading: () => string,
    name: string,
    labelOf: (id: string) => string,
    open: (target: string | null) => void,
  ): boolean {
    const read = (): PickContent | null => {
      const option = build();
      return option
        ? {
            name,
            ...this.sides(
              this.deps.actor?.() ?? '',
              contestRows(option, labelOf, this.master()),
              true,
            ),
            rule: ONE,
            detail: '',
          }
        : null;
    };
    return this.begin({ key: name, reading, open: (picks) => open(picks?.[0] ?? null) }, read);
  }

  /** The rows told from the attacker's side, and whether the action harms at all. */
  private sides(attackerId: string, rows: readonly PickRow[], attacks: boolean) {
    const ids = rows.map((r) => r.id);
    const all = this.deps.combatants?.() ?? [];
    const side = targetSide(all, attackerId, ids, this.master(), attacks);
    return { rows: sided(rows, side), foe: attacks || side !== null };
  }

  private castRule(data: CastSheetData): TargetRule {
    const slot = defaultSlot(slotRows(data.level, data.slots, data.usage, data.pact));
    // A granted spell opens cast through the grant, at the level the grant casts at.
    const level = castLevelOf(data.grant ? null : slot, data.grant, data.level);
    return targetRule(
      data.targets,
      data.casterId,
      castLevelOf(null, data.grant, data.level),
      level,
      this.master(),
    );
  }

  private master(): boolean {
    return this.deps.master?.() ?? false;
  }

  /** Starts the mode when there is a creature to tap; the map comes into view. From then on an answer that leaves nobody to
   * tap, or takes the action away, leaves no rows. */
  private begin(
    action: Pick<PickAction, 'key' | 'reading' | 'open'>,
    read: () => PickContent | null,
  ): boolean {
    const first = read();
    const placed = (content: PickContent) => content.rows.filter((r) => this.deps.placed(r.id));
    if (!first || !this.deps.onMap() || !placed(first).some((r) => !r.reason)) {
      return false;
    }
    this.mode.begin({
      ...action,
      origin: this.deps.origin(),
      by: this.deps.by?.() ?? '',
      live: () => {
        const now = read();
        const rows = now ? placed(now) : [];
        return { ...(now ?? first), rows: rows.some((r) => !r.reason) ? rows : [] };
      },
    });
    this.deps.reveal();
    return true;
  }
}

/** The rows of "Agarrar" and "Empurrar": out of reach and too big are refused to the player and only warned to the master. */
function contestRows(
  option: ContestAttackOption,
  labelOf: (id: string) => string,
  master: boolean,
): PickRow[] {
  return option.targets
    .filter(
      (t) =>
        t.reason !== ContestTargetReason.NOT_PLACED &&
        (master || t.reason !== ContestTargetReason.OUT_OF_REACH),
    )
    .map((t) => {
      const far = t.reason === ContestTargetReason.OUT_OF_REACH;
      const why = t.eligible ? '' : far ? 'fora de alcance' : 'grande demais';
      return {
        id: t.combatantId,
        label: labelOf(t.combatantId),
        reason: master ? '' : why,
        ...(master && why ? { warn: why } : {}),
        note: '',
      };
    });
}

/** The spell's rows on the map: a spell cast on a weapon also refuses who cannot bear it, after today's reasons. */
function castRows(data: CastSheetData, keepCaster: boolean, master: boolean): PickRow[] {
  const why = weaponWhy(
    data.targets,
    () => data.state.encounter()?.combatants ?? [],
    !!data.master,
  );
  return castPickRows(data.targets?.targets ?? [], data.casterId, keepCaster, master).map((r) => {
    const reason = r.reason || why(r.id);
    // What the server refuses to the master too is no warning.
    return reason ? { ...r, reason, warn: undefined } : r;
  });
}

/** A spell that is placed on the map (an area) keeps the picker of its area. */
function areaPlaced(data: CastSheetData): boolean {
  const placement = data.targets?.placement ?? AreaPlacement.UNSPECIFIED;
  return (
    !!data.map && placement !== AreaPlacement.UNSPECIFIED && placement !== AreaPlacement.CASTER
  );
}

/** The spell attack's numbers before the roll, when it has any ("+7 para acertar · 1d10 de fogo"). */
function castNumbers(data: CastSheetData, kind: SpellKind): string {
  const bonus =
    kind === 'attack'
      ? `${data.attackBonus < 0 ? '−' : '+'}${Math.abs(data.attackBonus)} para acertar`
      : '';
  return [bonus, data.cantripDice].filter(Boolean).join(' · ');
}
