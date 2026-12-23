import type { GetTurnOptionsResponse } from '../../../../../gen/meurpg/play/v1/combat_pb';
import {
  ActionEconomy,
  type AttackOption,
  AttackKind,
  DisabledReasonCode,
  type SlotChoice,
  type SpellGrantOption,
  type SpellOption,
} from '../../../../../gen/meurpg/rules/v1/rules_pb';
import { castRefOf } from '../../../../core/combat/cast-ref';
import { freeText } from '../../../../core/combat/cast-flow';
import { grantLine, reasonText } from '../../../../core/combat/combat-options';
import { onlyEconomy, warnsOnEconomy } from '../../../../core/combat/master-warns';

/** The list of an NPC's spells on its card, grouped by level: a pure view of the turn's options. */

export interface NpcSpellRow {
  /** The cast reference (`castRefOf`); a save cantrip's is its attack's key. */
  readonly ref: string;
  readonly name: string;
  readonly level: number;
  readonly bonus: boolean;
  readonly concentration: boolean;
  /** The part of the turn it costs is used: its mark is dashed and slashed. */
  readonly spent: boolean;
  /** The cast opens the master's warning: the gavel. */
  readonly may: boolean;
  /** It cannot be cast, warning or not. */
  readonly off: boolean;
  /** Off because no slot serves: the level's line says so. */
  readonly noSlot: boolean;
  /** The second line: the uses of a granted spell, or why it is off. */
  readonly note: string;
  readonly label: string;
}

export interface NpcSpellGroup {
  readonly id: string;
  readonly title: string;
  /** The level's line in words, for a screen reader. */
  readonly label: string;
  readonly dots: { readonly total: number; readonly used: number } | null;
  /** What the open line says instead of the names. */
  readonly openText: string;
  readonly rows: readonly NpcSpellRow[];
  readonly off: boolean;
  /** "Sem espaço", or where the slot comes from; `''` otherwise. */
  readonly sub: string;
}

export interface LeftOutLine {
  readonly kind: 'attack' | 'reaction' | 'long';
  readonly lead: string;
  readonly text: string;
}

export interface NpcSpellView {
  readonly groups: readonly NpcSpellGroup[];
  /** The rows listed. */
  readonly count: number;
  /** Why the rows with a gavel warn, said once; `''` without one. */
  readonly warning: string;
  readonly leftOut: readonly LeftOutLine[];
  readonly leftOutCount: number;
}

const INNATE = /#(innate-)?spellcasting$/;

const spellsOf = (o: GetTurnOptionsResponse | null): readonly SpellOption[] =>
  o?.options?.spells ?? [];
const attacksOf = (o: GetTurnOptionsResponse | null): readonly AttackOption[] =>
  o?.options?.attacks ?? [];
const cantripsOf = (o: GetTurnOptionsResponse | null) =>
  attacksOf(o).filter((a) => a.attack?.kind === AttackKind.SPELL);
const saveCantripsOf = (o: GetTurnOptionsResponse | null) =>
  cantripsOf(o).filter((a) => (a.attack?.saveDc ?? 0) > 0);

/** The card has a "Magias" tab: the options hold a spell the list has something to say of (an attack cantrip alone is only a
 * row of "Ataque"). */
export function hasSpells(o: GetTurnOptionsResponse | null): boolean {
  return spellsOf(o).length > 0 || saveCantripsOf(o).length > 0;
}

/** A row and the group it stands in. */
interface Placed {
  readonly row: NpcSpellRow;
  readonly group: string;
  readonly slots: readonly SlotChoice[];
}

const nameOf = (s: SpellOption): string => s.spell?.namePt || s.spell?.name || '';

function labelOf(name: string, level: number, bonus: boolean, concentration: boolean): string {
  const words = [
    `Conjurar ${name}`,
    level === 0 ? 'truque' : `${level}º nível`,
    bonus ? 'ação bônus' : '1 ação',
    ...(concentration ? ['concentração'] : []),
  ];
  return words.join(', ');
}

const SPENT: readonly DisabledReasonCode[] = [
  DisabledReasonCode.ACTION_USED,
  DisabledReasonCode.BONUS_ACTION_USED,
];

/** Innate casting has groups of its own: at will, and by the day. */
function groupOfSpell(s: SpellOption): string {
  const g = s.grant;
  if (g && !g.alsoWithSlot && INNATE.test(g.sourceKey)) {
    return g.atWill ? 'atwill' : 'daily';
  }
  return `l${s.spell?.level ?? 0}`;
}

/** "1 uso" for innate casting, the source too ("Graça · 1 uso") for any other grant; nothing at will and innate. */
function usesText(g: SpellGrantOption, level: number): string {
  if (!INNATE.test(g.sourceKey)) {
    return grantLine(g, level);
  }
  if (g.atWill) {
    return '';
  }
  return g.usesLeft === 1 ? '1 uso' : `${g.usesLeft} usos`;
}

interface State {
  readonly may: boolean;
  readonly off: boolean;
  readonly noSlot: boolean;
  readonly note: string;
}

function stateOf(s: SpellOption): State {
  const level = s.spell?.level ?? 0;
  const may = !s.enabled && onlyEconomy(s);
  const off = !s.enabled && !may;
  const noSlot = off && level > 0 && !s.grant && s.slots.length === 0;
  const uses = s.grant ? usesText(s.grant, level) : '';
  const why = off && !noSlot ? reasonText(s.reason, true) : '';
  return { may, off, noSlot, note: why || uses };
}

function placedSpell(s: SpellOption): Placed {
  const level = s.spell?.level ?? 0;
  const bonus = s.economy === ActionEconomy.BONUS_ACTION;
  const concentration = !!s.spell?.concentration;
  return {
    group: groupOfSpell(s),
    slots: s.slots,
    row: {
      ref: castRefOf(s),
      name: nameOf(s),
      level,
      bonus,
      concentration,
      spent: !!s.reason && SPENT.includes(s.reason.code),
      ...stateOf(s),
      label: labelOf(nameOf(s), level, bonus, concentration),
    },
  };
}

/** A cantrip that asks a saving throw is in the sheet's attacks, not among its spells. */
function placedCantrip(a: AttackOption): Placed {
  const name = a.attack?.namePt || a.attack?.name || '';
  const may = !a.enabled && warnsOnEconomy(a.reason);
  const off = !a.enabled && !may;
  return {
    group: 'l0',
    slots: [],
    row: {
      ref: a.attack?.key ?? '',
      name,
      level: 0,
      bonus: false,
      concentration: false,
      spent: !!a.reason && SPENT.includes(a.reason.code),
      may,
      off,
      noSlot: false,
      note: off ? reasonText(a.reason, true) : '',
      label: labelOf(name, 0, false, false),
    },
  };
}

/** The cantrips of both lists, in the server's order: the ones on first, then by name. */
function sortCantrips(placed: Placed[]): Placed[] {
  return [...placed].sort(
    (a, b) =>
      Number(a.row.off || a.row.may) - Number(b.row.off || b.row.may) ||
      a.row.name.localeCompare(b.row.name, 'pt'),
  );
}

function slotsOf(o: GetTurnOptionsResponse | null, level: number) {
  const rows = (o?.npcSpellSlots ?? []).filter((s) => s.level === level && !s.resource);
  if (!rows.length) {
    return null;
  }
  const total = rows.reduce((n, s) => n + s.total, 0);
  const free = rows.reduce((n, s) => n + s.free, 0);
  return { total, free };
}

/** "Sem espaço de 1º: gasta um de 2º.", when the level has none free and a row may use a higher one. */
function fromAbove(level: number, placed: readonly Placed[], free: number): string {
  if (level === 0 || free > 0) {
    return '';
  }
  const higher = placed.flatMap((p) => p.slots.filter((s) => s.level > level && s.free > 0));
  if (!higher.length) {
    return '';
  }
  const from = Math.min(...higher.map((s) => s.level));
  return `Sem espaço de ${level}º: gasta um de ${from}º.`;
}

const countText = (n: number): string => (n === 1 ? '1 magia' : `${n} magias`);

const INNATE_GROUPS: Record<string, { title: string; openText: string }> = {
  atwill: { title: 'À vontade', openText: 'à vontade' },
  daily: { title: 'Por dia', openText: 'usos de cada magia' },
};

function innateGroup(id: string, placed: readonly Placed[]): NpcSpellGroup {
  const { title, openText } = INNATE_GROUPS[id];
  const rows = placed.map((p) => p.row);
  return {
    id,
    title,
    label: `${title}, ${countText(rows.length)}`,
    dots: null,
    openText,
    rows,
    off: rows.every((r) => r.off),
    sub: '',
  };
}

function levelGroup(
  o: GetTurnOptionsResponse | null,
  level: number,
  placed: readonly Placed[],
): NpcSpellGroup {
  const rows = placed.map((p) => p.row);
  const slots = level > 0 ? slotsOf(o, level) : null;
  const off = rows.every((r) => r.noSlot);
  const sub = off ? 'Sem espaço' : fromAbove(level, placed, slots?.free ?? 0);
  const free = slots ? freeText(slots.free, slots.total) : '';
  const title = level === 0 ? 'Truques' : `${level}º`;
  const name = level === 0 ? title : `${title} nível`;
  return {
    id: `l${level}`,
    title,
    label: [name, free, countText(rows.length), sub].filter(Boolean).join(', '),
    dots: slots ? { total: slots.total, used: slots.total - slots.free } : null,
    openText: level === 0 ? 'à vontade' : free,
    rows,
    off,
    sub,
  };
}

const ORDER = ['l0', 'l1', 'l2', 'l3', 'l4', 'l5', 'l6', 'l7', 'l8', 'l9', 'atwill', 'daily'];

function groupsOf(o: GetTurnOptionsResponse | null, placed: readonly Placed[]): NpcSpellGroup[] {
  return ORDER.flatMap((id) => {
    const own = placed.filter((p) => p.group === id);
    if (!own.length) {
      return [];
    }
    if (id in INNATE_GROUPS) {
      return [innateGroup(id, own)];
    }
    return [levelGroup(o, Number(id.slice(1)), id === 'l0' ? sortCantrips(own) : own)];
  });
}

/** The reasons of the rows with a gavel, each once, in the order they show. */
function warningOf(o: GetTurnOptionsResponse | null, groups: readonly NpcSpellGroup[]): string {
  const reasons = new Map<string, string>([
    ...spellsOf(o).map((s) => [castRefOf(s), reasonText(s.reason, true)] as const),
    ...saveCantripsOf(o).map((a) => [a.attack?.key ?? '', reasonText(a.reason, true)] as const),
  ]);
  const said = new Set(
    groups.flatMap((g) => g.rows.filter((r) => r.may).map((r) => reasons.get(r.ref) ?? '')),
  );
  return said.size ? `${[...said].join(' · ')}. O app avisa antes de conjurar.` : '';
}

/** Never rows: a reaction, a casting time too long for a fight. */
const isReaction = (s: SpellOption) => s.economy === ActionEconomy.REACTION;
const isLong = (s: SpellOption) => s.economy === ActionEconomy.UNSPECIFIED;
const isListed = (s: SpellOption) => !isReaction(s) && !isLong(s);

const withLevel = (spells: readonly SpellOption[]): string[] => [
  ...new Set(
    spells.map((s) => `${nameOf(s)} (${s.spell?.level ? `${s.spell.level}º` : 'truque'})`),
  ),
];

function reactionLines(reactions: readonly SpellOption[]): { lines: LeftOutLine[]; count: number } {
  const onHit = (s: SpellOption) => s.reason?.code === DisabledReasonCode.REACTION_ONLY_WHEN_HIT;
  const said: [string[], string][] = [
    [withLevel(reactions.filter((s) => !onHit(s))), 'Só quando o gatilho acontecer.'],
    [withLevel(reactions.filter(onHit)), 'Quando ele for atingido, o app pergunta se quer usar.'],
  ];
  const lines = said
    .filter(([names]) => names.length)
    .map(([names, when]): LeftOutLine => ({
      kind: 'reaction',
      lead: 'Reação:',
      text: `${names.join(', ')}. ${when}`,
    }));
  return { lines, count: said.reduce((n, [names]) => n + names.length, 0) };
}

function leftOutOf(o: GetTurnOptionsResponse | null): {
  leftOut: LeftOutLine[];
  leftOutCount: number;
} {
  const attacks = cantripsOf(o)
    .filter((a) => a.attack?.saveDc === 0)
    .map((a) => a.attack?.namePt || a.attack?.name || '');
  const reactions = reactionLines(spellsOf(o).filter(isReaction));
  const long = withLevel(spellsOf(o).filter(isLong));
  const leftOut: LeftOutLine[] = [];
  if (attacks.length) {
    const roll = attacks.length === 1 ? 'Rola ataque.' : 'Rolam ataque.';
    leftOut.push({
      kind: 'attack',
      lead: 'Em “Ataques e ações”:',
      text: `${attacks.join(', ')}. ${roll}`,
    });
  }
  leftOut.push(...reactions.lines);
  if (long.length) {
    leftOut.push({
      kind: 'long',
      lead: 'Demora demais para um combate:',
      text: `${long.join(', ')}.`,
    });
  }
  return { leftOut, leftOutCount: attacks.length + reactions.count + long.length };
}

export function npcSpellView(o: GetTurnOptionsResponse | null): NpcSpellView {
  const placed = [
    ...spellsOf(o).filter(isListed).map(placedSpell),
    ...saveCantripsOf(o).map(placedCantrip),
  ];
  const groups = groupsOf(o, placed);
  return {
    groups,
    count: placed.length,
    warning: warningOf(o, groups),
    ...leftOutOf(o),
  };
}
