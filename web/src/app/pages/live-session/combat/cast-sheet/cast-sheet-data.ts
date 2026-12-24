import type { DiceMode, DicePreference } from '../../../../../gen/meurpg/campaigns/v1/campaigns_pb';
import {
  AreaPlacement,
  type Combatant,
  type Encounter,
  type GetTurnOptionsResponse,
  type PendingDamage,
  type SpellTargets,
} from '../../../../../gen/meurpg/play/v1/combat_pb';
import {
  ActionEconomy,
  type Attack,
  type SpellOption,
  type TurnOptions,
} from '../../../../../gen/meurpg/rules/v1/rules_pb';
import {
  castLevelOf,
  defaultSlot,
  slotRows,
  spellAttackBonus,
} from '../../../../core/combat/cast-flow';
import {
  optionOfRef,
  splitCastRef,
  targetsOfOption,
  targetsOfRef,
} from '../../../../core/combat/cast-ref';
import { onlyEconomy } from '../../../../core/combat/master-warns';
import type { CombatState } from '../../../../core/combat/combat-state';
import type { VitalsVm } from '../../../../core/play/live-session.types';
import { SORCERY_POINTS_RESOURCE, poolOf } from '../../../../core/resources/pools';
import type { MasterAreaCastData } from '../area-cast/master-area-cast';
import type { CastMapData, CastSheetData } from './cast-sheet';

/** A turn's options that carry the spell list: `GetTurnOptions` with its `options` present. */
export type SpellTurnOptions = GetTurnOptionsResponse & { readonly options: TurnOptions };

/** Everything the page knows when it opens the cast sheet. */
export interface CastSheetRequest {
  /** The spell's key, or its reference when it is cast through a grant (`castRefOf`). */
  readonly key: string;
  readonly campaignId: string;
  readonly encounter: Encounter;
  readonly caster: Combatant;
  readonly turn: SpellTurnOptions;
  /** The caster's vitals row (slots used, the pact slots, the resources); absent for a combatant with no row. */
  readonly vitals: VitalsVm | undefined;
  readonly master: boolean;
  /** `caster` is the NPC on turn: the slots and the attack bonus come from the turn (`npcSpellSlots`, `npcSpellAttackBonus`). */
  readonly npc?: boolean;
  readonly diceMode: DiceMode;
  readonly preference: DicePreference;
  readonly state: CombatState;
  /** The damage of a cast whose sheet was closed before it was rolled. */
  readonly resume?: readonly PendingDamage[];
  readonly map: CastMapData | null;
  /** The combat has no grid (theatre of the mind), as the server decides it; the sheet asks about the range then (#1475). */
  readonly theatre?: boolean;
}

/** The Portuguese name of a spell of the list, of a cantrip that is an attack, or of the stat block action the damage is
 * of (`action_name_pt`: the options of a druid out of the form have no such attack); the key when there is none. */
function castName(
  spell: SpellOption | undefined,
  cantrip: Attack | undefined,
  key: string,
  actionName: string | undefined,
): string {
  if (spell?.spell) {
    return spell.spell.namePt || spell.spell.name;
  }
  return cantrip ? cantrip.namePt || cantrip.name : actionName || key;
}

/** How many free slots Escudo could still be cast with and its name; `null` free slots without Escudo. */
function shieldOf(spells: readonly SpellOption[]) {
  const shield = spells.find((s) => s.spell?.key === 'spell:shield');
  return {
    shieldFree: shield ? shield.slots.reduce((n, s) => n + s.free, 0) : null,
    shieldName: shield?.spell?.namePt || 'Escudo Arcano',
  };
}

/** What the spell itself says: its level, concentration, economy and slots. */
function spellFacts(spell: SpellOption | undefined) {
  return {
    level: spell?.spell?.level ?? 0,
    concentration: spell?.spell?.concentration ?? false,
    economy: spell?.economy ?? ActionEconomy.ACTION,
    slots: spell?.slots ?? [],
  };
}

/** What the sorcerer's options say: Metamagic, Sculpt Spells, the table features' cast options, and a damage cantrip's dice at the caster's level. */
function optionFacts(spell: SpellOption | undefined, cantrip: Attack | undefined) {
  return {
    cantripDice: cantrip?.spellDice ?? '',
    metamagic: spell?.metamagicOptions ?? [],
    sculptSpells: spell?.sculptSpells ?? false,
    tableOptions: spell?.tableOptions ?? [],
  };
}

/** What the caster's row of vitals says: the slots used, the pact slots and the sorcery points. */
function casterFacts(vitals: VitalsVm | undefined) {
  return {
    usage: vitals?.spellSlots ?? [],
    pact: vitals?.pactSlots ?? null,
    sorceryPoints: poolOf(vitals?.resources, SORCERY_POINTS_RESOURCE),
  };
}

/** Which options of an NPC have targets listed: the server also lists, to the master, what only the turn's economy turns off. */
const npcListed = (s: SpellOption): boolean => s.enabled || onlyEconomy(s);

/** An NPC's slots from the turn's table (every level it has, the empty ones too), and its choices where the option lists none. */
function npcSlots(turn: GetTurnOptionsResponse, spell: SpellOption | undefined) {
  const level = spell?.spell?.level ?? 0;
  const table = turn.npcSpellSlots;
  const pact = table.find((c) => c.pact);
  const usage = table
    .filter((c) => !c.pact)
    .map((c) => ({ level: c.level, total: c.total, used: c.total - c.free }));
  const free = table.filter((c) => c.level >= level && c.free > 0);
  return {
    slots: spell?.slots.length ? spell.slots : free,
    usage,
    pact: pact ? { slotLevel: pact.level, total: pact.total, used: pact.total - pact.free } : null,
  };
}

/** The SRD spells that summon creatures and that the server only records for an NPC, with no target (#1586). The other
 * summoning spells (Conjure Elemental, Conjure Woodland Beings, Create Undead and the rest) have no such record: the server
 * still asks them for a target. A table's own summoning spell, recorded too, needs no key
 * here: it targets the caster alone, so the server lists only the caster and the sheet draws no list. */
const RECORDED_SUMMONS: ReadonlySet<string> = new Set(
  ['animate-dead', 'conjure-animals', 'find-familiar', 'find-steed'].map((k) => `spell:${k}`),
);

/** The targets of a spell of the options. */
function spellTargetsOf(req: CastSheetRequest, spell: SpellOption) {
  const { options, spellTargets } = req.turn;
  return targetsOfOption(options.spells, spellTargets, spell, req.npc ? npcListed : undefined);
}

/** The spell attack bonus of a cast: the grant's, the NPC's own (an NPC's turn says it), else what the options' attacks show. */
function attackBonusOf(req: CastSheetRequest, spell: SpellOption | undefined): number {
  return (
    spell?.grant?.attackBonus ??
    (req.npc ? req.turn.npcSpellAttackBonus : undefined) ??
    spellAttackBonus(req.turn.options.attacks.flatMap((a) => (a.attack ? [a.attack] : [])))
  );
}

/** The cast sheet's data: a spell of the options, or a cantrip that asks for a saving throw. */
export function castSheetData(req: CastSheetRequest): CastSheetData {
  const { options, spellTargets } = req.turn;
  const e = req.encounter;
  const { key } = splitCastRef(req.key);
  const spell = optionOfRef(options.spells, req.key);
  const cantrip = options.attacks.find((a) => a.attack?.key === key)?.attack;
  return {
    campaignId: req.campaignId,
    encounterId: e.id,
    casterId: req.caster.id,
    round: e.round,
    spellKey: key,
    grant: spell?.grant ?? null,
    name: castName(spell, cantrip, key, req.resume?.[0]?.actionNamePt),
    ...spellFacts(spell),
    ...optionFacts(spell, cantrip),
    ...casterFacts(req.vitals),
    targets: spell ? spellTargetsOf(req, spell) : spellTargets.find((t) => t.spellKey === key), // a save cantrip lists under its attack's key
    ...(req.npc && RECORDED_SUMMONS.has(key) ? { targets: undefined } : {}),
    ...shieldOf(options.spells),
    ...(req.npc
      ? { ...npcSlots(req.turn, spell), npcName: req.caster.label, shieldFree: null }
      : {}),
    attackBonus: attackBonusOf(req, spell),
    master: req.master,
    diceMode: req.diceMode,
    preference: req.preference,
    state: req.state,
    resume: req.resume,
    map: req.map,
    ...(req.theatre === undefined ? {} : { theatre: req.theatre }),
  };
}

/** A spell placed on the map opens on the map, its first step (PM-02a); any other on the title. */
export function opensOnMap(data: CastSheetData): boolean {
  return (
    !data.resume &&
    !!data.map &&
    !!data.targets &&
    data.targets.placement !== AreaPlacement.UNSPECIFIED &&
    data.targets.placement !== AreaPlacement.CASTER
  );
}

/** The sheet's accessible name: the damage still to roll, or the cast. */
export function castAriaLabel(name: string, resume: boolean): string {
  return resume ? `Rolar o dano de ${name}` : `Conjurar ${name}`;
}

/** An NPC's spell of the options with its targets, its level and its Portuguese name; `null` when the options lack it. */
export function areaSpellOf(turn: GetTurnOptionsResponse | null | undefined, key: string) {
  const spell = optionOfRef(turn?.options?.spells ?? [], key);
  const spells = turn?.options?.spells ?? [];
  const targets = targetsOfRef(spells, turn?.spellTargets ?? [], key, npcListed);
  if (!spell?.spell || !targets) {
    return null;
  }
  return {
    spell,
    targets,
    npc: npcSlots(turn!, spell),
    level: spell.spell.level,
    name: spell.spell.namePt || spell.spell.name,
  };
}

/** The data of the master's area-spell picker for an NPC: it picks among the NPC's slots from the spell's level up (the
 * lowest free one first). A spell cast through a grant, or a cantrip, has no picker. */
export function masterAreaCastData(req: {
  readonly campaignId: string;
  readonly encounter: Encounter;
  readonly caster: Combatant;
  /** The option's reference (`castRefOf`): the spell's key, with the grant's source when the NPC casts it through one. */
  readonly key: string;
  readonly found: NonNullable<ReturnType<typeof areaSpellOf>>;
  readonly map: CastMapData;
  readonly state: CombatState;
}): MasterAreaCastData {
  const { spell, targets, level, name, npc } = req.found;
  const { key, grantedBy } = splitCastRef(req.key);
  const rows = spell.grant ? [] : slotRows(level, npc.slots, npc.usage, npc.pact);
  const row = defaultSlot(spell.grant ? slotRows(level, spell.slots, [], null) : rows);
  // A leveled spell the NPC has through a grant that allows no slot is cast with none, at the grant's cast level.
  const free = level > 0 && !!spell.grant && !spell.grant.alsoWithSlot;
  return {
    campaignId: req.campaignId,
    encounterId: req.encounter.id,
    caster: req.caster,
    spellKey: key,
    grantedBy,
    name,
    level: free ? castLevelOf(null, spell.grant, level) : level,
    slot: level > 0 && !free ? { level: row?.level ?? level, pact: row?.pact ?? false } : null,
    slotRows: rows,
    economy: spell.economy,
    targets,
    map: req.map,
    state: req.state,
  };
}

/** Where an area spell of the NPC's focuses first: the map unless the spell starts on the caster. */
export function masterAreaFocus(targets: SpellTargets): { focus?: string } {
  return targets.placement === AreaPlacement.CASTER ? {} : { focus: '[role="application"]' };
}
