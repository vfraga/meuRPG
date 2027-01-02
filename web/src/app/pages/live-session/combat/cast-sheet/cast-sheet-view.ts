import {
  type Combatant,
  type Encounter,
  type PreviewSpellAreaResponse,
  type SpellTargets,
} from '../../../../../gen/meurpg/play/v1/combat_pb';
import {
  type MetamagicOption,
  type SpellDetails,
  SpellRangeKind,
} from '../../../../../gen/meurpg/rules/v1/rules_pb';
import {
  type CastTargetRow,
  type SpellKind,
  type TargetRule,
  castTargetRows,
  dartsPlaced,
  dartsStatus,
} from '../../../../core/combat/cast-flow';
import type { RayRow } from '../../../../shared/ray-roll/ray-roll';
import { combatantInitial } from '../../../../core/combat/combat-view';
import { article } from '../../../../core/combat/combat-log';
import type { ReachAsk } from '../../../../core/combat/reach-mark';
import { asksDamageType } from '../../../../core/combat/ready-choices';
import { groupFeminine, groupName, isCreature } from '../../../../core/combat/creature-names';
import { abilityMissing } from '../../../../core/effects/ability-choice';
import { conditionMissing } from '../../../../core/effects/condition-choice';
import { type MetamagicPicks, metamagicMissing } from '../../../../core/resources/metamagic';
import type { Pool } from '../../../../core/resources/pools';
import type { SculptRow } from './sculpt-picker';

export {
  areaResultLine,
  doneSubtitle,
  castTitle,
  slotAfter,
  shieldLostText,
  castNotes,
  plainTextOf,
  isPlainCast,
  appliedNothing,
  resultRowsOf,
  nextRollOf,
  resumedCastOf,
  castShow,
  castTargetsOf,
} from './cast-result-view';

/** What the cast sheet shows and asks, as pure functions of the spell's details, the combat and the choices made. */

/** The damage types a spell lets the caster pick among; empty when it offers no choice. */
export function damageChoicesOf(d: SpellDetails | null): { key: string; name: string }[] {
  return d && asksDamageType(d)
    ? d.damage.map((x) => ({ key: x.damageTypeKey, name: x.damageTypePt }))
    : [];
}

/** The picked damage type; the first until the caster picks another. */
export function damageTypeOf(choices: readonly { key: string }[], picked: string): string {
  return choices.find((c) => c.key === picked)?.key ?? choices[0]?.key ?? '';
}

/** How far a ranged spell reaches, `null` for any other. */
export function reachFtOf(details: SpellDetails | null): number | null {
  const r = details?.range;
  return r?.kind === SpellRangeKind.RANGED ? r.distanceFt : null;
}

/** The caster is a target of a heal, of a spell the app has no effect for (a blessing) and of a spell attack (SRD 5.1,
 * "Targeting Yourself": #1210); a dart, a ray or a fireball at oneself is never the choice. */
export function castRowsOf(
  targets: SpellTargets | undefined,
  kind: SpellKind,
  casterId: string,
  reachFt: number | null,
  distant = false,
  master = false,
): CastTargetRow[] {
  const self = kind === 'heal' || kind === 'plain' || kind === 'attack';
  const list = (targets?.targets ?? []).filter((t) => self || t.combatantId !== casterId);
  return castTargetRows(list, casterId, reachFt, distant, master);
}

/** Whether the sheet asks, for each target, if it is beyond the spell's reach (#1475): a player's ranged or touch spell with no
 * attack roll and no area (an area's range is to its origin, not to each creature) in a combat without a map. `null` asks nothing. */
export function reachAskOf(
  details: SpellDetails | null,
  kind: SpellKind,
  mapped: boolean,
  master: boolean,
  area = false,
): ReachAsk {
  if (mapped || master || area || kind === 'attack') {
    return null;
  }
  const k = details?.range?.kind;
  if (k === SpellRangeKind.TOUCH) {
    return 'touch';
  }
  return k === SpellRangeKind.RANGED ? 'ranged' : null;
}

/** The ids of the combatants that pass `test`. */
export function idsWhere(
  combatants: readonly Combatant[],
  test: (c: Combatant) => boolean,
): Set<string> {
  return new Set(combatants.filter(test).map((c) => c.id));
}

/** "Constrição encerra a concentração em Conjurar Animais.", and "Os 2 Lobos atrozes somem." when that concentration
 * holds the caster's creatures: only when this spell needs concentration and the caster holds another one, from the
 * combat's own data. */
export function concentrationEnd(
  e: Encounter | null,
  spell: {
    readonly casterId: string;
    readonly concentration: boolean;
    readonly key: string;
    readonly name: string;
  },
): { ends: string; goes: string } | null {
  const caster = e?.combatants.find((c) => c.id === spell.casterId);
  if (
    !e ||
    !caster ||
    !spell.concentration ||
    !caster.concentrationSpell ||
    caster.concentrationSpell === spell.key
  ) {
    return null;
  }
  const held = e.combatants.filter(
    (c) =>
      isCreature(c) &&
      c.ownerCharacterId === caster.characterId &&
      !!c.summonGroupId &&
      !c.defeated,
  );
  let goes = '';
  if (held.length === 1) {
    goes = `${article(held[0].label) === 'a' ? 'A' : 'O'} ${held[0].label} some.`;
  } else if (held.length > 1) {
    goes = `${groupFeminine(held) ? 'As' : 'Os'} ${held.length} ${groupName(held)} somem.`;
  }
  return {
    ends: `${spell.name} encerra a concentração em ${caster.concentrationSpellNamePt || 'a magia'}.`,
    goes,
  };
}

/** The rows of the rays of a cast of several attack rolls, one for each ray in the order of the targets and of the rays each
 * one takes. A ray's identity is its target and its place among that target's rays, so a ray moved to another target is
 * a new one and the others keep theirs. */
export function rayRowsOf(
  shares: readonly { readonly combatantId: string; readonly darts?: number }[],
  targets: readonly CastTargetRow[],
  npcs: ReadonlySet<string>,
  creatures: ReadonlySet<string>,
): RayRow[] {
  return shares
    .flatMap((share) => {
      const id = share.combatantId;
      const name = targets.find((t) => t.id === id)?.label ?? '';
      const token = {
        initial: combatantInitial(name.replace(/ \(você\)$/, '')),
        npc: npcs.has(id) && !creatures.has(id),
        creature: creatures.has(id),
      };
      return Array.from({ length: share.darts ?? 1 }, (_, k) => ({
        key: `${id}#${k}`,
        name,
        token,
      }));
    })
    .map((r, i) => ({ id: r.key, number: i + 1, targetName: r.name, token: r.token }));
}

/** The rows of the rays with the ones at a creature with duplicates (Reflexos) marked: their d20 is typed before the ray's. */
export function withImages(rays: readonly RayRow[], met: ReadonlySet<string>): readonly RayRow[] {
  return rays.map((r) =>
    met.has(r.id.slice(0, r.id.lastIndexOf('#'))) ? { ...r, duplicate: true } : r,
  );
}

/** Nothing is ticked yet: a choice of one (the master may go past it) asks for the target, a list for at least one. */
function askTargets(rule: TargetRule): string {
  const one = rule.kind === 'single' || (!!rule.cap && rule.max === 1);
  return one ? 'Escolha o alvo.' : 'Escolha pelo menos um alvo.';
}

/** What the target step still needs, in words; `''` when it is complete. */
export function targetsMissingText(
  rule: TargetRule,
  have: {
    readonly chosen: number;
    readonly dealt: ReadonlyMap<string, number>;
    readonly darts: number;
  },
): string {
  if (rule.kind === 'darts') {
    // The master may hand out rays past the slot's number (`rule.cap`).
    const placed = dartsPlaced(have.dealt);
    if (rule.cap ? placed < have.darts : placed !== have.darts) {
      return dartsStatus(have.darts, have.dealt, rule.rays);
    }
    return '';
  }
  if ((rule.kind === 'single' || rule.kind === 'multi') && have.chosen < rule.min) {
    return askTargets(rule);
  }
  return '';
}

/** Why "Conjurar" is not ready yet, in words; empty when it is. */
export function castMissing(i: {
  readonly detailsRead: boolean;
  readonly detailsFailed: boolean;
  readonly level: number;
  readonly slotChosen: boolean;
  readonly spellKey: string;
  readonly ability: string;
  /** The condition picked; `null` when the cast asks for none. */
  readonly condition?: string | null;
  /** A placed area takes no target: the server works out who is inside from the point. */
  readonly placedArea: boolean;
  /** A teleport spell on the map, cast by a player, still without the square the caster lands on. */
  readonly destinationMissing: boolean;
  readonly targets: () => string;
  readonly metaOptions: readonly MetamagicOption[];
  readonly chosenMeta: readonly string[];
  readonly picks: MetamagicPicks;
  readonly sorceryPoints: Pool | null;
}): string {
  if (!i.detailsRead && !i.detailsFailed) {
    return 'Lendo a magia…';
  }
  if (i.detailsFailed) {
    return 'Não deu para ler a magia. Feche e tente de novo.';
  }
  if (i.level > 0 && !i.slotChosen) {
    return 'Escolha o espaço de magia.';
  }
  const ability = abilityMissing(i.spellKey, i.ability);
  if (ability) {
    return ability;
  }
  const condition = i.condition == null ? '' : conditionMissing(i.spellKey, i.condition);
  if (condition) {
    return condition;
  }
  if (i.destinationMissing) {
    return 'Escolha no mapa o espaço para onde você vai.';
  }
  const target = i.placedArea ? '' : i.targets();
  return target || metamagicMissing(i.metaOptions, i.chosenMeta, i.picks, i.sorceryPoints);
}

/** The creatures the caster can spare with Sculpt Spells: the others in the placed area, or the ones ticked in the
 * list; allies first. */
export function sculptRowsOf(
  offered: boolean,
  area: PreviewSpellAreaResponse | null | undefined,
  placed: boolean,
  listed: readonly CastTargetRow[],
  chosen: readonly string[],
): SculptRow[] {
  if (!offered) {
    return [];
  }
  const rows: SculptRow[] = placed
    ? (area?.targets ?? [])
        .filter((t) => !t.self)
        .map((t) => ({ id: t.combatantId, label: t.label, ally: t.ally }))
    : listed
        .filter((t) => !t.blocked && chosen.includes(t.id))
        .map((t) => ({ id: t.id, label: t.label, ally: false }));
  return [...rows.filter((r) => r.ally), ...rows.filter((r) => !r.ally)];
}

/** What the cast sends: the ones marked that are still listed, no more than the limit. */
export function sculptedIdsOf(
  marked: readonly string[],
  rows: readonly SculptRow[],
  limit: number,
): string[] {
  const listed = new Set(rows.map((r) => r.id));
  return marked.filter((id) => listed.has(id)).slice(0, limit);
}

/** The marked creatures after a click: out when it was in, in while there is room under the limit. */
export function toggledSculpt(now: readonly string[], id: string, limit: number): string[] {
  if (now.includes(id)) {
    return now.filter((x) => x !== id);
  }
  return now.length < limit ? [...now, id] : [...now];
}

/** The targets still chosen when the list or the slot changed, or `null` when all of them still fit. */
export function keptTargets(
  chosen: readonly string[],
  fits: ReadonlySet<string>,
  max: number,
): string[] | null {
  const kept = chosen.filter((id) => fits.has(id)).slice(0, Math.max(max, 0));
  return kept.length !== chosen.length ? kept : null;
}

/** The darts after the slot or the targets changed, or `null` when they stand: the only reachable target takes them
 * all when none is placed yet, and darts past what the slot makes are taken back. */
export function dartsAfterChange(
  dealt: ReadonlyMap<string, number>,
  reachable: readonly string[],
  total: number,
  cast: boolean,
  cap = total,
): Map<string, number> | null {
  let next: ReadonlyMap<string, number> = dealt;
  let changed = false;
  if (reachable.length === 1 && dartsPlaced(next) === 0 && total > 0 && !cast) {
    next = new Map([[reachable[0], total]]);
    changed = true;
  }
  if (dartsPlaced(next) > cap) {
    next = new Map();
    changed = true;
  }
  return changed ? new Map(next) : null;
}

/** The darts without those of a target the list no longer has, or `null` when all of them stand. */
export function listedDarts(
  dealt: ReadonlyMap<string, number>,
  listed: ReadonlySet<string>,
): Map<string, number> | null {
  const kept = [...dealt].filter(([id]) => listed.has(id));
  return kept.length === dealt.size ? null : new Map(kept);
}

/** The Metamagic picks without the creatures the list no longer has, or `null` when all of them stand. */
export function listedPicks(p: MetamagicPicks, listed: ReadonlySet<string>): MetamagicPicks | null {
  const keep = (id: string) => (listed.has(id) ? id : '');
  const next = {
    twinned: keep(p.twinned),
    careful: p.careful.filter((id) => listed.has(id)),
    heightened: keep(p.heightened),
  };
  const same =
    next.twinned === p.twinned &&
    next.heightened === p.heightened &&
    next.careful.length === p.careful.length;
  return same ? null : next;
}

/** The Metamagic picks after the targets changed: a creature no longer a target cannot stay the second target or the
 * one with disadvantage. */
export function picksAfterTargets(p: MetamagicPicks, chosen: readonly string[]): MetamagicPicks {
  return {
    twinned: p.twinned === chosen[0] ? '' : p.twinned,
    careful: p.careful,
    heightened: chosen.includes(p.heightened) ? p.heightened : '',
  };
}

/** "A cobertura é medida do ponto de origem...": only when the area's preview counts cover. */
export function coverNoteOf(p: PreviewSpellAreaResponse | null | undefined, name: string): string {
  if (!p || p.targets.length === 0) {
    return '';
  }
  return p.coverCounts
    ? `A cobertura é medida do ponto de origem, não de você, e só conta quando o teste é de Destreza (como o ${article(name) === 'a' ? 'da' : 'do'} ${name}).`
    : '';
}
