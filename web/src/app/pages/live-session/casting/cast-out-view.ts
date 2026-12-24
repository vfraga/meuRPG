import type { DiceMode, DicePreference } from '../../../../gen/meurpg/campaigns/v1/campaigns_pb';
import type {
  CastingGrant,
  CastingSpell,
  CastingTarget,
} from '../../../../gen/meurpg/play/v1/casting_pb';
import {
  type CastWay,
  minutesWords,
  needsTarget,
  targetHeading,
  targetRuleOf,
  type TargetRuleOut,
  ritualTimeText,
  spellLine,
  targetRows,
} from '../../../core/casting/cast-out-flow';
import { creatureRows } from '../../../core/casting/mending';
import {
  castableNow,
  grantCard,
  wayPicksOf,
  type WayPick,
} from '../../../core/casting/cast-grants';
import type { CastDice, OutsideCastRequest } from '../../../core/casting/casting-client';
import { type SlotRow, picksCreatures } from '../../../core/combat/cast-flow';
import { WEAPON_MISSING } from '../../../core/combat/weapon-choice';
import { abilityMissing } from '../../../core/effects/ability-choice';
import { conditionMissing } from '../../../core/effects/condition-choice';
import { castNotice, creaturesText } from '../../../core/creatures/summon-labels';
import type { SummonSheetResult } from '../../../shared/summon-sheet/summon-sheet';
import type { ChoiceRow } from './choice-cards';
import type { CastConfirmData } from './confirm-sheet';
import type { RuleSubject } from '../../../core/combat/rule-warning';

/** What the page hands the sheet: whose cast it is and how the table rolls. */
export interface CastOutData {
  readonly campaignId: string;
  readonly casterId: string;
  readonly casterName: string;
  /** The master casts (for an NPC or for a character): he may pick past the number of targets and the reach, and the
   * server warns before the cast. */
  readonly master: boolean;
  readonly diceMode: DiceMode;
  readonly preference: DicePreference;
  /** The spell to start on (a cast opened from a spell of the sheet); empty: the list. */
  readonly spellKey?: string;
  /** The master casting as an NPC: the NPCs with a full sheet to pick "Quem conjura" from; the sheet asks first. */
  readonly npcCasters?: readonly {
    readonly id: string;
    readonly name: string;
    readonly detail: string;
  }[];
}

/** The NPCs the master can cast as ("Quem conjura"). */
export function casterRowsOf(
  npcs: readonly { readonly id: string; readonly name: string; readonly detail: string }[],
): readonly ChoiceRow[] {
  return npcs.map((n) => ({
    id: n.id,
    title: n.name,
    detail: n.detail,
    enabled: true,
    reason: '',
  }));
}

/** The caster's spells, each off when there is neither a free slot nor a ritual to cast it with. */
export function spellRowsOf(spells: readonly CastingSpell[]): readonly ChoiceRow[] {
  return spells.map((s) => ({
    id: s.spell?.key ?? '',
    title: s.spell?.namePt ?? '',
    detail: spellLine(s),
    enabled: castableNow(s),
    reason: castableNow(s)
      ? ''
      : s.grants.length > 0
        ? 'Sem espaço de magia nem usos livres.'
        : 'Sem espaço de magia livre.',
  }));
}

/** The ways to cast the spell: with a slot (its casting time) or as a ritual (that time plus the ritual's, no slot). */
export function wayRowsOf(s: CastingSpell, ways: readonly CastWay[]): readonly ChoiceRow[] {
  return ways.map((w) =>
    w === 'slot'
      ? {
          id: 'slot',
          title: 'Com espaço de magia',
          detail:
            s.castingMinutes > 0 ? `Tempo: ${minutesWords(s.castingMinutes)}` : s.castingTimePt,
          enabled: true,
          reason: '',
        }
      : {
          id: 'ritual',
          title: 'Como ritual',
          detail: `${ritualTimeText(s)} · sem espaço de magia`,
          enabled: true,
          reason: '',
        },
  );
}

/** Every way to cast the spell as cards: the class's (a slot, a ritual) and each grant's. */
export function wayCardsOf(s: CastingSpell): readonly ChoiceRow[] {
  const picks = wayPicksOf(s);
  const own = wayRowsOf(
    s,
    picks.filter((p) => p.grant === null).map((p) => p.way),
  );
  return picks.map((p) =>
    p.grant ? grantCard(p, s.spell?.level ?? 0) : (own.find((r) => r.id === p.way) as ChoiceRow),
  );
}

/** The targets as cards: the caster's own row says "(você)". */
export function targetChoicesOf(
  rows: readonly {
    readonly id: string;
    readonly name: string;
    readonly self: boolean;
    readonly detail: string;
    readonly enabled: boolean;
    readonly reason: string;
    readonly warn?: string;
  }[],
): readonly ChoiceRow[] {
  return rows.map((t) => ({
    id: t.id,
    title: t.self ? `${t.name} (você)` : t.name,
    detail: t.detail,
    enabled: t.enabled,
    reason: t.reason,
    ...(t.warn ? { warn: t.warn } : {}),
  }));
}

/** The cards of the target step; the master's hold every target, marked where it breaks a rule. */
export function choicesOf(
  spell: CastingSpell,
  targets: readonly CastingTarget[],
  casterId: string,
  master: boolean,
): readonly ChoiceRow[] {
  const creatures = creatureRows(spell, targets);
  return targetChoicesOf(
    creatures.length ? creatures : targetRows(spell, targets, casterId, master),
  );
}

/** The target step: whether it shows, how many the spell takes, its heading and whether the cards are radios. */
export interface TargetStep {
  /** The targets are creatures of the caster's (Mending): one or none, on boxes so it can be left out again. */
  readonly creature: boolean;
  readonly rule: TargetRuleOut;
  readonly show: boolean;
  readonly title: string;
  readonly mode: 'radio' | 'check';
}

export function targetStepOf(
  spell: CastingSpell | null,
  targets: readonly CastingTarget[],
  level: number,
  master: boolean,
): TargetStep {
  if (!spell) {
    const none = { kind: 'none' as const, max: 0 };
    return { creature: false, rule: none, show: false, title: '', mode: 'check' };
  }
  if (creatureRows(spell, targets).length > 0) {
    const one = { kind: 'one' as const, max: 1 };
    const title = 'Qual criatura sua (pode ser nenhuma)';
    return { creature: true, rule: one, show: true, title, mode: 'check' };
  }
  const rule = targetRuleOf(spell, level, master);
  const show =
    rule.kind !== 'none' &&
    (needsTarget(spell) || spell.maxTargets > 0 || picksCreatures(spell.spell?.key));
  const mode = rule.kind === 'one' ? 'radio' : 'check';
  return { creature: false, rule, show, title: targetHeading(spell, rule), mode };
}

/** The chosen targets that get the mark "beyond reach" (#1475): a player's ranged or touch spell with no attack roll, a target other than the caster
 * whose distance the map does not know. Each is a row for `app-choice-row`. */
export function reachRowsOf(
  spell: CastingSpell | null,
  targets: readonly CastingTarget[],
  chosen: readonly string[],
  casterId: string,
  master: boolean,
): { id: string; name: string; ask: 'touch' | 'ranged' }[] {
  const ask = spell?.rangeKind;
  if (master || spell?.attackRoll || (ask !== 'touch' && ask !== 'ranged')) {
    return [];
  }
  return targets
    .filter((t) => chosen.includes(t.characterId) && t.characterId !== casterId && !t.distanceKnown)
    .map((t) => ({ id: t.characterId, name: t.name, ask }));
}

/** The dice a spell rolls ("2d6"); one d4 when the text is not a dice expression. */
export function diceOf(rollDice: string): { readonly count: number; readonly sides: number } {
  const m = /^(\d+)d(\d+)$/.exec(rollDice);
  return m ? { count: Number(m[1]), sides: Number(m[2]) } : { count: 1, sides: 4 };
}

/** The dice the spell rolls cast at `level` ("3d8"): the entry of `diceByLevel`, else the spell's own `rollDice`. */
export function diceTextAt(s: CastingSpell, level: number): string {
  return s.diceByLevel.find((d) => d.level === level)?.dice ?? s.rollDice;
}

/** What the cast still needs from the picks so far. */
export interface CastPicks {
  readonly way: CastWay;
  readonly slot: SlotRow | null;
  readonly showTargets: boolean;
  readonly chosen: readonly string[];
  readonly spellKey: string;
  readonly ability: string;
  readonly condition?: string;
  /** The grant the cast goes through, and whether it casts with a slot; the class's own when absent. */
  readonly pick?: WayPick | null;
  /** The weapon picked for a spell cast on one. */
  readonly weapon?: string;
}

/** The one free slot, picked by itself; none when there are several or no free one. */
export function onlyFreeSlot(rows: readonly SlotRow[]): SlotRow | null {
  const free = rows.filter((r) => r.enabled);
  return free.length === 1 ? free[0] : null;
}

/** The cast goes with a slot: the grant's own answer, else the way picked. */
function castsWithSlot(p: { readonly way: CastWay; readonly pick?: WayPick | null }): boolean {
  return p.pick ? p.pick.slot : p.way === 'slot';
}

/** What the slot, the way and the targets still lack, as the button says it; empty when nothing does. */
export function missingOf(s: CastingSpell | null, picks: CastPicks): string {
  if (!s) {
    return '';
  }
  if (castsWithSlot(picks) && (s.spell?.level ?? 0) > 0 && !picks.slot) {
    return 'Escolha o espaço de magia.';
  }
  return (
    targetMissing(s, picks) ||
    abilityMissing(picks.spellKey, picks.ability) ||
    conditionMissing(picks.spellKey, picks.condition ?? '')
  );
}

/** What the targets, and the weapon of a spell cast on one, still lack. */
function targetMissing(s: CastingSpell, picks: CastPicks): string {
  // A spell cast on a weapon always needs who bears it, and then which weapon.
  const onWeapon = s.weaponBonuses.length > 0;
  const needsOne = needsTarget(s) || onWeapon || picksCreatures(s.spell?.key);
  if (picks.showTargets && needsOne && picks.chosen.length === 0) {
    return 'Escolha em quem a magia age.';
  }
  return onWeapon && !picks.weapon ? WEAPON_MISSING : '';
}

/** Everything the cast request is made of. */
export interface CastRequestParts {
  readonly campaignId: string;
  readonly casterId: string;
  readonly spellKey: string;
  readonly way: CastWay;
  readonly spell: CastingSpell | null;
  readonly slot: SlotRow | null;
  readonly chosen: readonly string[];
  /** `chosen` holds a creature of the caster's (Mending), not characters. */
  readonly creature?: boolean;
  /** The chosen targets the player marked beyond reach (#1475). */
  readonly beyond?: readonly string[];
  /** `null`: the spell rolls nothing here. */
  readonly dice: CastDice | null;
  /** `null`: the spell asks for no ability. */
  readonly ability: string | null;
  /** `null`: the spell asks for no condition. */
  readonly condition?: string | null;
  /** The way picked, for a grant's: `grantedBy` and whether a slot goes with it. */
  readonly pick?: WayPick | null;
  /** The weapon picked for a spell cast on one; empty for any other. */
  readonly weapon?: string;
}

/** The picks as characters, or as the caster's creature (Mending). */
function pickedOf(p: CastRequestParts): {
  targetIds: readonly string[];
  creatureIds?: readonly string[];
} {
  return p.creature ? { targetIds: [], creatureIds: p.chosen } : { targetIds: p.chosen };
}

/** What the cast sends: the way, the slot, the targets, the dice and the ability when the spell asks for one. */
export function castRequestOf(p: CastRequestParts): OutsideCastRequest {
  const slot = !castsWithSlot(p) || (p.spell?.spell?.level ?? 0) === 0 ? null : p.slot;
  return {
    campaignId: p.campaignId,
    casterId: p.casterId,
    spellKey: p.spellKey,
    asRitual: p.way === 'ritual',
    slot: slot ? { level: slot.level, pact: slot.pact } : null,
    ...pickedOf(p),
    ...(p.beyond?.length ? { beyondIds: p.beyond.filter((id) => p.chosen.includes(id)) } : {}),
    dice: p.dice,
    ...askedPicks(p),
  };
}

/** The picks only some casts send: the ability, the condition, the grant and the weapon. */
function askedPicks(p: CastRequestParts): Partial<OutsideCastRequest> {
  const grant: CastingGrant | null = p.pick?.grant ?? null;
  return {
    ...(p.ability === null ? {} : { abilityKey: p.ability }),
    ...(p.condition == null ? {} : { conditionKey: p.condition }),
    ...(grant ? { grantedBy: grant.sourceKey } : {}),
    ...(p.weapon ? { weaponKey: p.weapon } : {}),
  };
}

/** The line that says a summoned creature arrived, with what the cast cost. */
export function summonedNotice(r: SummonSheetResult): string {
  const arrived =
    r.names.length === 1
      ? `${r.names[0]} chegou.`
      : r.count === 1
        ? 'A criatura chegou.'
        : `${creaturesText(r.count)} chegaram.`;
  return castNotice(arrived, r.spellName, r.ritual, r.castingTime, r.dismissed, r.spellKey, r.use);
}

/** The question asked before a cast that ends a concentration. */
export function endsConfirmText(spellName: string, ends: string): CastConfirmData {
  return {
    title: `Isso encerra ${ends}`,
    body: `Conjurar ${spellName} encerra a concentração em ${ends}, e os efeitos dela terminam.`,
    confirm: `Encerrar ${ends} e conjurar`,
    cancel: 'Cancelar',
  };
}

/** Who and what the master's warning is about, outside a combat; a character's cast is in their player's log too. */
export function castOutSubject(
  data: { readonly master: boolean; readonly npcCasters?: readonly unknown[] },
  casterName: string,
  spell: CastingSpell | null,
  chosen: readonly string[],
  targets: readonly CastingTarget[],
): RuleSubject {
  return {
    subtitle: `${casterName} · ${spell?.spell?.namePt ?? ''}`,
    actingFor: data.master && !data.npcCasters ? casterName : undefined,
    picked: chosen.length,
    target: (id) => ({ name: targets.find((t) => t.characterId === id)?.name }),
  };
}
