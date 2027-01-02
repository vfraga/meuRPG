import {
  AttackOutcome,
  type CombatantState,
  type PendingDamage,
  type SpellCast,
  type SpellTargetResult,
} from '../../../../../gen/meurpg/play/v1/combat_pb';
import { LastingEffectOutcome } from '../../../../../gen/meurpg/play/v1/lasting_effects_pb';
import {
  ActionEconomy,
  type MetamagicOption,
  type SpellDetails,
  SpellTargetKind,
} from '../../../../../gen/meurpg/rules/v1/rules_pb';
import {
  type SlotRow,
  type SpellKind,
  type TargetRule,
  freeText,
  saveAbility,
  spentLine,
} from '../../../../core/combat/cast-flow';
import { article } from '../../../../core/combat/combat-log';
import { rolledDice } from '../../../../core/combat/damage-parts';
import { circleLabel } from '../../../../core/combat/combat-grid';
import { isHit, outcomeWord } from '../../../../core/combat/attack-flow';
import { spellNotes } from '../../../../core/combat/spell-notes';
import { criticalHintFor, criticalTypedHint, fixedParts } from '../../../../core/combat/critical';
import { metamagicSpentLine } from '../../../../core/resources/metamagic';
import type { Pool } from '../../../../core/resources/pools';
import {
  type RollShow,
  showOfDice,
  withDuplicates,
  raysShow,
} from '../../../../shared/roll-overlay/roll-animator';
import type { SlotAfter } from './cast-result';
import { rollLabel } from '../../../../core/combat/combat-dice';

/** What the cast sheet shows once a spell is cast: the result lines, the titles, the notes and the dice to show. */

function creaturesText(n: number): string {
  return `${n} ${n === 1 ? 'criatura' : 'criaturas'}`;
}

/** "3º nível · 4 criaturas · teste de resistência de Destreza (CD 16)": what an area hit, counted from the cast's own
 * targets (a player's never holds a hidden creature, RN-10). */
export function areaResultLine(
  circle: string,
  cast: SpellCast | null,
  details: SpellDetails | null,
): string {
  const parts = [circle, creaturesText(cast?.targets.length ?? 0)];
  const ability = saveAbility(details);
  if (ability) {
    const dc = cast?.targets.find((t) => (t.save?.dc ?? 0) > 0)?.save?.dc ?? 0;
    parts.push(`teste de resistência de ${ability}${dc > 0 ? ` (CD ${dc})` : ''}`);
  }
  return parts.filter((p) => p !== '').join(' · ');
}

/** The circle line of a cast sheet that is done: "3º nível", or "Truque"; a pool spell counts the creatures too, and an area
 * whose cast hits nobody counts none. The damage
 * of a stat block action (`action`) is no spell's, and has none. */
export function doneSubtitle(i: {
  readonly cast: SpellCast | null;
  readonly level: number;
  readonly kind: SpellKind;
  readonly placedArea: boolean;
  readonly hitsNobody?: boolean;
  readonly details: SpellDetails | null;
  readonly action?: boolean;
}): string {
  const s = i.cast?.slot;
  const circle = s ? circleLabel(s.level) : i.level === 0 && !i.action ? 'Truque' : '';
  const n = i.cast?.targets.length ?? 0;
  if (i.placedArea && !i.hitsNobody) {
    return areaResultLine(circle, i.cast, i.details);
  }
  return i.kind === 'pool' && n > 0 ? `${circle} · ${creaturesText(n)} na área` : circle;
}

/** "Imobilizar Pessoa": the first word is a verb (-ar, -er, -ir). */
const VERB_FIRST = /^\S+[aei]r(?=\s|$)/i;

/** The title of the sheet in each stage. */
export function castTitle(i: {
  readonly name: string;
  readonly resume: boolean;
  readonly done: boolean;
  readonly hpDone: boolean;
  readonly placedArea: boolean;
  readonly typing: boolean;
  /** The NPC that cast: the done title speaks of it, not of "você". */
  readonly npcName?: string;
}): string {
  if (i.resume) {
    return `Role o dano de ${i.name}`;
  }
  if (i.npcName && i.done) {
    // A name that starts with a verb agrees with "magia", as the board writes it; any other would need the spell's gender
    // and number, so the NPC is named instead.
    return VERB_FIRST.test(i.name) ? `${i.name} conjurada` : `${i.npcName} conjurou ${i.name}`;
  }
  if (i.hpDone || (i.placedArea && i.done)) {
    return `${i.name} conjurad${article(i.name) === 'a' ? 'a' : 'o'}`;
  }
  if (i.done) {
    return `Você conjurou ${i.name}`;
  }
  return i.typing ? 'Digite o resultado' : `Conjurar ${i.name}`;
}

/** The slot count after the cast, for "Espaços de 1º nível: 1 livre de 4". */
export function slotAfter(cast: SpellCast | null, rows: readonly SlotRow[]): SlotAfter | null {
  const s = cast?.slot;
  const row = s ? rows.find((r) => r.level === s.level && r.pact === s.pact) : undefined;
  if (!s || !row) {
    return null;
  }
  const free = Math.max(0, row.free - 1);
  return {
    level: s.level,
    total: row.total,
    used: row.total === null ? 0 : row.total - free,
    text: `Espaços de ${circleLabel(s.level)}: ${freeText(free, row.total)}`,
  };
}

/** "Escudo Arcano indisponível: sem espaço de 1º nível." when the cast took Escudo's last slot. */
export function shieldLostText(
  cast: SpellCast | null,
  shieldFree: number | null,
  shieldName: string,
): string {
  const s = cast?.slot;
  return s && shieldFree === 1
    ? `${shieldName} indisponível: sem espaço de ${circleLabel(s.level)}.`
    : '';
}

/** What the cast leaves to say: the concentration, the metamagic spent and the action. */
export function castNotes(
  c: SpellCast | null,
  spell: {
    /** The NPC that cast; the notes speak of it by name, a character's of "você". */
    readonly npcName?: string;
    readonly name: string;
    readonly economy: ActionEconomy;
    /** The cast spent the reaction, on somebody else's turn; `byMaster` is the master's sheet for a player. */
    readonly reaction?: boolean;
    readonly byMaster?: boolean;
    readonly metaOptions: readonly MetamagicOption[];
    readonly sorceryPoints: Pool | null;
  },
): string[] {
  if (!c) {
    return [];
  }
  const out: string[] = [];
  const npc = spell.npcName;
  if (c.concentrating) {
    out.push(concentratingLine(spell.name, npc));
  }
  if (c.concentrationEndedSpellKey) {
    out.push(npc ? 'A concentração anterior acabou.' : 'A sua concentração anterior acabou.');
  }
  if (c.metamagicKeys.length > 0) {
    const names = c.metamagicKeys.map(
      (k) => spell.metaOptions.find((o) => o.key === k)?.namePt ?? 'Metamagia',
    );
    out.push(`${metamagicSpentLine(names, c.sorceryPointsSpent, spell.sorceryPoints)}.`);
  }
  out.push(npc ? npcSpentLine(spell.economy, npc) : ownSpentLine(spell));
  out.push(...spellNotes(c.spellKey, c));
  return out;
}

function concentratingLine(name: string, npc: string | undefined): string {
  if (!npc) {
    return `Você está concentrado em ${name}.`;
  }
  return `${npc} está concentrad${article(npc) === 'a' ? 'a' : 'o'} em ${name}.`;
}

/** What a character's cast spent: the reaction, or what the spell's casting time says. */
function ownSpentLine(spell: {
  readonly economy: ActionEconomy;
  readonly reaction?: boolean;
  readonly byMaster?: boolean;
}): string {
  if (!spell.reaction) {
    return spentLine(spell.economy);
  }
  return spell.byMaster ? 'A reação dele foi usada.' : 'Sua reação foi usada.';
}

/** "A ação do Fanático do culto foi usada." */
function npcSpentLine(economy: ActionEconomy, npc: string): string {
  const part = economy === ActionEconomy.BONUS_ACTION ? 'A ação bônus' : 'A ação';
  return `${part} ${article(npc) === 'a' ? 'da' : 'do'} ${npc} foi usada.`;
}

/** The SRD spells that bring creatures into the fight: the app adds none for an NPC, the master does. */
const SUMMONING_SPELLS: ReadonlySet<string> = new Set(
  [
    'animate-dead',
    'conjure-animals',
    'conjure-celestial',
    'conjure-elemental',
    'conjure-fey',
    'conjure-minor-elementals',
    'conjure-woodland-beings',
    'create-undead',
    'find-familiar',
    'find-steed',
  ].map((k) => `spell:${k}`),
);

/** What the result says of a spell the app only records: the player's words, or the master's about an NPC's. */
export function plainTextOf(data: {
  readonly npcName?: string;
  readonly spellKey: string;
}): string {
  if (!data.npcName) {
    return 'A magia foi conjurada: o mestre resolve o efeito.';
  }
  const own = 'A magia foi conjurada: você resolve o efeito.';
  return SUMMONING_SPELLS.has(data.spellKey)
    ? `${own} As criaturas entram por “Adicionar combatentes”.`
    : own;
}

/** The rows the result lists: a plain spell with no creature to target (Gate, Demiplane) lists none, the caster the server
 * names is not its target. */
export function resultRowsOf<R>(rows: R[], details: SpellDetails | null, plain: boolean): R[] {
  return plain && details?.target?.kind === SpellTargetKind.NONE ? [] : rows;
}

/** The spell is plain: nothing to roll, hit or save, and no line from the server about what it did. */
export function isPlainCast(c: SpellCast | null, kind: SpellKind): boolean {
  return (
    !!c &&
    !c.failed &&
    kind === 'plain' &&
    c.targets.every(
      (t) =>
        !t.pendingDamageId && t.outcome === AttackOutcome.UNSPECIFIED && !t.save && !t.effectTextPt,
    )
  );
}

/**
 * The cast applied nothing to anybody, so its result shows the spell's own text (#1568): a plain spell, or targets with
 * no damage, attack, save nor effect. Not a failed cast, a zone, nor the creatures the app adds for a character.
 */
export function appliedNothing(
  c: SpellCast | null,
  kind: SpellKind,
  npc: boolean,
  /** The cast took the caster to the square picked on the map. */
  moved = false,
): boolean {
  if (!c || c.failed || c.zoneLaid || moved || (!npc && SUMMONING_SPELLS.has(c.spellKey))) {
    return false;
  }
  const untouched = c.targets.every(
    (t) =>
      !t.pendingDamageId &&
      t.outcome === AttackOutcome.UNSPECIFIED &&
      !t.save &&
      !t.effect &&
      !t.effectTextPt &&
      t.lastingEffect !== LastingEffectOutcome.APPLIED,
  );
  return untouched && (kind === 'plain' || c.targets.length > 0);
}

/** The roll of the first damage group: its dice, the sum a typed roll may be. */
export function nextRollOf(
  groups: readonly (readonly PendingDamage[])[],
  labels: ReadonlyMap<string, { label: string; state: CombatantState }>,
) {
  const g = groups[0];
  if (!g) {
    return null;
  }
  const p = g[0];
  const who = g.map((x) => labels.get(x.targetId)?.label ?? 'alvo');
  const { name, count, min, max } = rolledDice(p);
  const range = { min, max };
  return {
    pending: p,
    name,
    range,
    label: rollLabel(name, count, 'o dano'),
    what: p.healing ? `Cura em ${who.join(', ')}` : `Dano em ${who.join(', ')}`,
    count: groups.length,
    // A critical spell attack follows the table's rule: what to roll, said the way it asks (RN-24).
    crit: p.critical
      ? (criticalHintFor(p.criticalRule, name, p.criticalMax)?.line ??
        'Acerto crítico: os dados dobram.')
      : '',
    typedHint: criticalTypedHint(p.criticalRule, name, range.min, range.max, p.criticalMax),
    // The modifier and the critical's fixed maximum, the server's numbers, added in the total before it is sent.
    modifier: p.bonus + p.criticalMax,
    fixedText: fixedParts(p.criticalMax, p.bonus),
  };
}

/** A cast sheet that opens on a damage the player never rolled has no cast to read: its rows are made from the damages
 * themselves. */
export function resumedCastOf(pendings: Iterable<PendingDamage>): SpellCast {
  const targets = [...pendings].map(
    (p) =>
      ({
        combatantId: p.targetId,
        darts: p.attackKey === 'spell:magic-missile' ? p.diceCount : 0,
        outcome: AttackOutcome.UNSPECIFIED,
        pendingDamageId: p.id,
      }) as unknown as SpellTargetResult,
  );
  return { targets } as unknown as SpellCast;
}

/**
 * The dice the cast just rolled in the app, as the result step shows them: the pool of a spell that reads hit points,
 * or the spell attack d20 (one die per target in the same overlay; with a single target, the total and the word too).
 * The targets' saving throws are not animated: they are not the caster's roll.
 */
export function castShow(name: string, cast: SpellCast): RollShow | null {
  const pool = showOfDice(name, cast.poolRoll, { withTotal: true });
  if (pool) {
    return pool;
  }
  const attacks = cast.targets.filter((t) => t.attackRoll);
  if (attacks.length === 1) {
    return singleAttackShow(name, attacks[0]);
  }
  if (attacks.length > 1) {
    return raysShow(
      `Ataque com ${name}`,
      attacks.map((t) => ({
        dice: showOfDice(name, t.attackRoll)?.dice ?? [],
        duplicate: t.duplicateRoll,
      })),
    );
  }
  return null;
}

function singleAttackShow(name: string, t: SpellTargetResult): RollShow | null {
  const told = t.outcome !== AttackOutcome.UNSPECIFIED;
  const hit = isHit(t.outcome);
  return withDuplicates(
    showOfDice(`Ataque com ${name}`, t.attackRoll, {
      withTotal: true,
      outcome: told ? { word: outcomeWord(t.outcome), good: hit } : undefined,
      critical: t.outcome === AttackOutcome.CRITICAL_HIT,
      fumble: told && !hit,
    }),
    [t.duplicateRoll],
  );
}

/** Who the cast names: nobody for a placed area (the server works it out), the darts, or the targets ticked. */
export function castTargetsOf(
  placedArea: boolean,
  rule: TargetRule,
  dartTargets: () => { combatantId: string; darts: number }[],
  chosen: readonly string[],
  beyond: readonly string[] = [],
): { combatantId: string; darts: number; beyondReach?: boolean }[] {
  if (placedArea || rule.kind === 'none') {
    return [];
  }
  return rule.kind === 'darts'
    ? dartTargets().map((t) => (beyond.includes(t.combatantId) ? { ...t, beyondReach: true } : t))
    : chosen.map((combatantId) => ({
        combatantId,
        darts: 0,
        ...(beyond.includes(combatantId) ? { beyondReach: true } : {}),
      }));
}
