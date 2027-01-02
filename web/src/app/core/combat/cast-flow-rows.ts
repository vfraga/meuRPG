import {
  type CombatantState,
  type DiceRoll,
  type PendingDamage,
  PendingDamageStatus,
  type SpellCast,
  type SpellTargetResult,
  AttackOutcome,
  SaveOutcome,
  SpellEffectGain,
  SpellEffectKind,
  SpellEffectOutcome,
} from '../../../gen/meurpg/play/v1/combat_pb';
import { landingAmount } from './amount-ignoring';
import type { AdvantageSource, RollMode } from '../../../gen/meurpg/play/v1/combat_rolls_pb';
import { LastingEffectOutcome } from '../../../gen/meurpg/play/v1/lasting_effects_pb';
import { ActionEconomy } from '../../../gen/meurpg/rules/v1/rules_pb';
import { rollFormula, typedTotal } from './combat-dice';
import { partLine } from './combat-log-dice';
import { isEmptyPart, partTotal, sumTypePt } from './damage-parts';
import { d20Formula } from './roll-mode';
import { tight } from '../format/text';
import { article } from './combat-log';
import { aidChange, effectWords, gainLine } from './hp-effects';
import { stateWord } from './combat-view';
import { diceNaturalMark } from './natural-mark';
import { luckyText } from './lucky';
import {
  DUPLICATE_ICON,
  DUPLICATE_NO_DAMAGE,
  DUPLICATE_PILL,
  afterText,
  dieLead,
  rayDieText,
  rayResultText,
  struckText,
} from './duplicates';

// ---- what the cast did ----

/** One target of the result: who, what the roll or the save said, and the damage. */
export interface CastRow {
  readonly id: string;
  readonly label: string;
  /** "Muito ferido", "Derrotado": how the target is now. */
  readonly state: string;
  /** "Acertou", "Errou", "Crítico", "Falhou", "Resistiu: metade". */
  readonly word: string;
  readonly tone: 'good' | 'bad' | 'plain';
  /** "1 natural" beside "Errou": a natural 1 always misses an attack roll (SRD 5.1). Empty otherwise. */
  readonly natural?: string;
  /** The pill's icon when it is not the check or the cross: the moon of "Adormeceu". */
  readonly icon?: string;
  /** The formulas: the d20, "Dardo 1: 1d4 (3) + 1 = 4", the damage. */
  readonly lines: readonly string[];
  /** The big line: "7 de energia", "8 de cura", "Esperando o mestre aplicar o dano". */
  readonly summary: string;
  /** The damage of this target still waits to be rolled. */
  readonly owed: boolean;
  /** The rays of Raio Ardente at this target, when they met duplicates (Reflexos), and how many are left. */
  readonly rays?: readonly CastRay[];
  readonly duplicates?: number;
  /** The d20 of the attack and of the save, with the mode each rolled in and why: two faces are drawn for advantage and disadvantage. */
  readonly d20s?: readonly CastD20[];
}

/** One ray of the result: "Raio 1", what the duplicates' d20 said and what the attack did. */
export interface CastRay {
  readonly title: string;
  readonly die: string;
  readonly result: string;
}

/** A d20 of a cast result: "Ataque" or "Resistência", the roll and the circumstances behind its mode. */
export interface CastD20 {
  readonly caption: string;
  readonly roll: DiceRoll;
  readonly mode: RollMode;
  readonly sources: readonly AdvantageSource[];
}

/** The darts of a rolled damage, one line each: "Dardo 1: 1d4 (3) + 1 = 4". A
 * typed roll has no faces, only the sum. */
export function dartLines(roll: DiceRoll, darts: number): string[] {
  if (roll.physical || roll.faces.length !== darts || darts === 0) {
    return [`${darts} ${darts === 1 ? 'dardo' : 'dardos'}: ${rollFormula(roll)} · dado físico`];
  }
  const each = roll.modifier / darts;
  return roll.faces.map(
    (f, i) =>
      `Dardo ${i + 1}: 1d${roll.diceSides} (${f}) ${each < 0 ? '−' : '+'} ${Math.abs(each)} = ${f + each}`,
  );
}

function savedWord(saved: boolean, half: boolean): string {
  return saved ? (half ? 'Resistiu: metade' : 'Resistiu') : 'Falhou';
}

/** The result of a cast, row by row. `pendings` is every damage or heal of the
 * cast as it is now (the rolled ones carry their dice); `states` the targets'
 * state words now. */
export function castRows(
  cast: SpellCast,
  pendings: ReadonlyMap<string, PendingDamage>,
  labels: ReadonlyMap<string, { label: string; state: CombatantState }>,
): CastRow[] {
  if (cast.spellKey === 'spell:scorching-ray' && cast.targets.some((t) => t.duplicateRoll)) {
    return rayRows(cast, pendings, labels);
  }
  return cast.targets.map((t) => {
    const p = pendings.get(t.pendingDamageId);
    return castRow(t, p && withSharedParts(p, pendings), labels.get(t.combatantId), cast);
  });
}

/** The server keeps the parts of one roll for a whole cast (an area spell) only on the damage that was rolled: the others
 * read them from it, when its counted parts add up to their own roll. Rays have no cast id, so they never share. */
function withSharedParts(p: PendingDamage, all: ReadonlyMap<string, PendingDamage>): PendingDamage {
  if (!p.castId || !p.roll || p.partRolls?.length) {
    return p;
  }
  const rolled = [...all.values()].find(
    (o) =>
      o.castId === p.castId &&
      o.damageTypeKey === p.damageTypeKey &&
      !!o.partRolls?.length &&
      o.partRolls.reduce((n, r) => n + (r.counted ? partTotal(r) : 0), 0) === p.roll?.total,
  );
  return rolled ? { ...p, partRolls: rolled.partRolls } : p;
}

/** Raio Ardente against duplicates: one block for each creature, two lines for each ray (each reads the duplicates
 * left), then the damage of the rays that hit it. */
function rayRows(
  cast: SpellCast,
  pendings: ReadonlyMap<string, PendingDamage>,
  labels: ReadonlyMap<string, { label: string; state: CombatantState }>,
): CastRow[] {
  const numbered = cast.targets.map((t, i) => ({ t, n: i + 1 }));
  return [...new Set(cast.targets.map((t) => t.combatantId))].map((id) => {
    const mine = numbered.filter((x) => x.t.combatantId === id);
    const lines: string[] = [];
    for (const { t, n } of mine) {
      const damage = damagePart(t, pendings.get(t.pendingDamageId));
      lines.push(...damage.lines.map((l) => `Raio ${n}: ${l}`));
      if (damage.summary) {
        lines.push(`Raio ${n}: ${damage.summary}`);
      }
      if (damage.owed) {
        lines.push(`Falta rolar o dano do raio ${n}.`);
      }
      if (t.effectTextPt) {
        lines.push(t.effectTextPt);
      }
    }
    const left = mine.flatMap((x) => x.t.duplicateRoll?.left ?? []).at(-1) ?? 0;
    const who = labels.get(id);
    return {
      id,
      label: who?.label ?? 'Alvo',
      state: who ? stateWord(who.state, who.label) : '',
      word: '',
      tone: 'plain',
      lines,
      summary: '',
      owed: false,
      rays: mine.map(({ t, n }) => rayOf(t, n)),
      duplicates: left,
      d20s: mine.flatMap(({ t, n }) =>
        t.attackRoll
          ? [
              {
                caption: `Raio ${n}`,
                roll: t.attackRoll,
                mode: t.attackMode,
                sources: t.attackSources,
              },
            ]
          : [],
      ),
    };
  });
}

/** "15 + 7 = 22": the d20 that counted with its bonus, the whole formula when an effect's die is in the total. */
function rayFormula(roll: DiceRoll): string {
  const kept = roll.faces[roll.countedIndex] ?? roll.faces[0];
  return kept !== undefined && kept + roll.modifier === roll.total
    ? typedTotal(kept, roll.modifier)
    : d20Formula(roll);
}

function rayOf(t: SpellTargetResult, n: number): CastRay {
  const d = t.duplicateRoll;
  const miss = t.outcome === AttackOutcome.MISS ? ['errou', naturalOne(t)] : ['acertou'];
  const outcome =
    t.outcome === AttackOutcome.CRITICAL_HIT ? 'crítico' : miss.filter(Boolean).join(' · ');
  return {
    title: `Raio ${n}`,
    die: d ? rayDieText(d) : '',
    result: rayResultText(t.attackRoll ? rayFormula(t.attackRoll) : '', d, outcome),
  };
}

/** When what a pool spell put on a creature ends, said after who got it (SRD 5.1, Sleep and Color Spray). */
const ENDS: Readonly<Record<string, string>> = {
  'spell:sleep': ' por 1 minuto ou até sofrer dano',
  'spell:color-spray': ' até o início do próximo turno de quem conjurou',
};

/** What a spell that reads hit points did, as one live sentence for the whole
 * cast, in the past: "O Goblin 1 adormeceu por 1 minuto ou até sofrer dano."
 * A player's character has no article ("Brisa ficou estável"). Empty for any
 * other spell. */
export function effectSentence(
  cast: SpellCast,
  labels: ReadonlyMap<string, { label: string; state: CombatantState }>,
  isNpc: (id: string) => boolean,
): string {
  const parts: string[] = [];
  for (const t of cast.targets) {
    if (!t.effect) {
      continue;
    }
    const label = labels.get(t.combatantId)?.label ?? 'Alvo';
    if (t.effect.outcome !== SpellEffectOutcome.AFFECTED) {
      // The one wording of "nothing happened" in a cast result, as Lay on Hands says it.
      const where = isNpc(t.combatantId) ? `n${article(label)} ${label}` : `em ${label}`;
      parts.push(`${NO_EFFECT} ${where}.`);
      continue;
    }
    const w = effectWords(
      cast.effectKind,
      cast.effectConditionKey,
      t.effect.outcome,
      label,
      t.effect.gain,
    );
    const who = isNpc(t.combatantId) ? `${article(label)} ${label}` : label;
    const past = `${w.past.charAt(0).toLowerCase()}${w.past.slice(1)}`;
    const sentence = `${who} ${past}${ENDS[cast.spellKey] ?? ''}.`;
    parts.push(`${sentence.charAt(0).toUpperCase()}${sentence.slice(1)}`);
  }
  return parts.join(' ');
}

/** What one side of a target's result adds to its row; a later part's word and tone win over an earlier one's. */
interface RowPart {
  readonly word?: string;
  readonly tone?: CastRow['tone'];
  readonly icon?: string;
  readonly natural?: string;
  readonly lines: readonly string[];
  readonly d20s?: readonly CastD20[];
}

const NO_PART: RowPart = { lines: [] };

/** What a cast that did nothing to a target reads, for every reader (Lay on Hands says the same). */
const NO_EFFECT = 'Sem efeito';

/** Whether the spell did nothing to the target: refused for good, or a hit point effect that did not take. */
function noEffect(t: SpellTargetResult): boolean {
  return (
    t.lastingEffect === LastingEffectOutcome.NO_EFFECT ||
    (!!t.effect && t.effect.outcome !== SpellEffectOutcome.AFFECTED)
  );
}

function castRow(
  t: SpellTargetResult,
  p: PendingDamage | undefined,
  who: { label: string; state: CombatantState } | undefined,
  cast: SpellCast,
): CastRow {
  const label = who?.label ?? 'Alvo';
  // lastingPart comes last: a target refused for good reads "Sem efeito", not how its save ended.
  const parts = [effectPart(t, cast, label), attackPart(t), savePart(t, p), lastingPart(t)];
  const damage = damagePart(t, p);
  const d20s = parts.flatMap((part) => part.d20s ?? []);
  const natural = parts.find((part) => part.natural)?.natural ?? '';
  return {
    id: t.combatantId,
    label,
    state: who ? stateWord(who.state, who.label) : '',
    word: parts.reduce((word, part) => part.word ?? word, ''),
    tone: parts.reduce<CastRow['tone']>((tone, part) => part.tone ?? tone, 'plain'),
    ...(natural ? { natural } : {}),
    icon: parts.find((part) => part.icon)?.icon,
    lines: [
      ...parts.flatMap((part) => part.lines),
      ...damage.lines,
      // What a spell that leaves an effect did, in the server's words.
      ...(t.effectTextPt ? [t.effectTextPt] : []),
      // The master's reply carries it, and the reply to a player for the Fey Ancestry of
      // their own character: the app's own words, shown as sent.
      // Never on a row that reads affected: the reason would contradict the pill.
      ...(t.noEffectReasonMaster && noEffect(t) ? [t.noEffectReasonMaster] : []),
    ],
    summary: damage.summary,
    owed: damage.owed,
    ...(d20s.length ? { d20s } : {}),
  };
}

/** A spell that reads hit points: the outcome in a word and an icon, never a number of the target's (a player has
 * none), and the heal's amount only when it is sent. */
function effectPart(t: SpellTargetResult, cast: SpellCast, label: string): RowPart {
  const fx = t.effect;
  if (!fx) {
    return NO_PART;
  }
  const w = effectWords(cast.effectKind, cast.effectConditionKey, fx.outcome, label, fx.gain);
  // Ajuda: "PV 0 → 5 de 45" where the server sent the numbers (the master and the target's own player).
  const change =
    cast.effectKind === SpellEffectKind.MAX_HP
      ? aidChange(fx.hitPointsBefore, fx.healed, fx.hitPointsAfter, fx.hitPointsMaxAfter)
      : null;
  const lines: string[] = [];
  // The one who woke up reads the change alone: "Acorda com 5 PV" would say it twice.
  if (fx.healed !== undefined && !(change && fx.gain === SpellEffectGain.CURRENT)) {
    lines.push(gainLine(cast.effectKind, fx.healed, fx.gain));
  }
  if (change) {
    lines.push(change);
  }
  if (!w.affected) {
    return { word: NO_EFFECT, icon: w.icon, tone: 'plain', lines };
  }
  return { word: w.past, icon: w.icon, tone: 'good', lines };
}

/** A spell that refused the target for good (a heal on an undead): the same word as any other no effect. A target
 * that was attacked or takes damage keeps that word: only the condition was refused. */
function lastingPart(t: SpellTargetResult): RowPart {
  const struck = t.outcome !== AttackOutcome.UNSPECIFIED || !!t.pendingDamageId;
  if (t.lastingEffect !== LastingEffectOutcome.NO_EFFECT || struck) {
    return NO_PART;
  }
  return { word: NO_EFFECT, icon: 'block', tone: 'plain', lines: [] };
}

/** "1 natural" of a spell attack's d20; `''` for any other face. */
function naturalOne(t: SpellTargetResult): string {
  return t.attackRoll && diceNaturalMark(t.attackRoll) === '1 natural' ? '1 natural' : '';
}

/** The attack roll of a spell attack and what it came to: critical, hit or miss, and a natural 1. */
function attackPart(t: SpellTargetResult): RowPart {
  const lines: string[] = [];
  const d20s: CastD20[] = [];
  if (t.attackRoll) {
    lines.push(d20Formula(t.attackRoll));
    // "Sortudo: 1 → 14": the d20 the halfling's Lucky rolled again; the formula already has the new face.
    const lucky = luckyText(t.attackRoll);
    if (lucky) {
      lines.push(lucky);
    }
    d20s.push({
      caption: 'Ataque',
      roll: t.attackRoll,
      mode: t.attackMode,
      sources: t.attackSources,
    });
  }
  if (t.outcome === AttackOutcome.UNSPECIFIED) {
    return { lines, d20s };
  }
  const hit = t.outcome !== AttackOutcome.MISS;
  const dup = t.duplicateRoll;
  if (dup) {
    lines.unshift([dieLead(dup.face), struckText(dup.struck)].filter(Boolean).join(' '));
    lines.push(...[afterText(dup), dup.struck ? DUPLICATE_NO_DAMAGE : ''].filter(Boolean));
  }
  if (dup?.destroyed) {
    return { word: DUPLICATE_PILL, icon: DUPLICATE_ICON, tone: 'plain', lines, d20s };
  }
  return {
    word: t.outcome === AttackOutcome.CRITICAL_HIT ? 'Crítico' : hit ? 'Acertou' : 'Errou',
    tone: hit ? 'good' : 'bad',
    natural: hit ? '' : naturalOne(t),
    lines,
    d20s,
  };
}

/** The saving throw of the target: its word, its roll or why it has none. */
function savePart(t: SpellTargetResult, p: PendingDamage | undefined): RowPart {
  const save = t.save;
  if (!save) {
    return NO_PART;
  }
  const saved = save.outcome === SaveOutcome.SAVED;
  const word = savedWord(saved, !!p?.half);
  const tone = saved ? 'plain' : 'bad';
  const dc = save.dc > 0 ? `, CD ${save.dc}` : '';
  if (save.roll) {
    // "Sortudo: 1 → 14": a halfling player's 1 the app rolled again by itself; the formula already has the new face.
    const lucky = luckyText(save.roll);
    return {
      word,
      tone,
      lines: [tight(`Resistência: ${d20Formula(save.roll)}`) + dc, ...(lucky ? [lucky] : [])],
      d20s: [{ caption: 'Resistência', roll: save.roll, mode: save.mode, sources: save.sources }],
    };
  }
  if (save.sculpted) {
    return { word, tone, lines: ['Resistência: passa sem rolar (Esculpir Magias)'] };
  }
  if (save.autoFailed) {
    return { word, tone, lines: [`Resistência: Falha automática${dc}`] };
  }
  return { word, tone, lines: save.dc > 0 ? [`CD ${save.dc}`] : [] };
}

/** The darts and the damage of the target, and whether its damage still waits for the roll. */
function damagePart(
  t: SpellTargetResult,
  p: PendingDamage | undefined,
): { lines: string[]; summary: string; owed: boolean } {
  const lines: string[] = [];
  const owed = !!p && p.status === PendingDamageStatus.AWAITING_ROLL;
  if (t.darts > 0 && p?.roll) {
    lines.push(...dartLines(p.roll, t.darts));
  } else if (t.darts > 0) {
    lines.push(`${t.darts} ${t.darts === 1 ? 'dardo' : 'dardos'}`);
  }
  if (!p || owed || !p.roll) {
    return { lines, summary: '', owed };
  }
  if (t.darts === 0) {
    lines.push(...rollLines(p, p.roll));
  }
  return { lines, summary: damageSummary(p), owed };
}

/** The dice of a rolled damage: one line for each part when the app rolled more than one, so the written dice add up to
 * the total ("Foco Ardente 1d8 (7) = 7"); else the one formula. */
function rollLines(p: PendingDamage, roll: DiceRoll): string[] {
  const parts = p.partRolls ?? [];
  return parts.length > 1 && !roll.physical && !p.healing
    ? parts.filter((x) => !isEmptyPart(x)).map((part) => partLine(part, parts))
    : [rollFormula(roll)];
}

/** The big line of a rolled damage: "7 de energia", "8 de cura", "6 de frio. Esperando o mestre aplicar". */
function damageSummary(p: PendingDamage): string {
  if (p.healing) {
    return `${landingAmount(p)} de cura`;
  }
  const base = `${landingAmount(p)} de ${sumTypePt(p) || 'dano'}`;
  return p.status === PendingDamageStatus.ROLLED ? `${base}. Esperando o mestre aplicar` : base;
}

/** The damage rolls a cast still owes, grouped as the server settles them:
 * the damages of one cast id are one roll (an area spell, a heal for many),
 * the ones with no cast id (Magic Missile's) one roll each. */
export function rollGroups(pendings: readonly PendingDamage[]): PendingDamage[][] {
  const groups: PendingDamage[][] = [];
  for (const p of pendings) {
    if (p.status !== PendingDamageStatus.AWAITING_ROLL) {
      continue;
    }
    const same = p.castId ? groups.find((g) => g[0].castId === p.castId) : undefined;
    if (same) {
      same.push(p);
    } else {
      groups.push([p]);
    }
  }
  return groups;
}

/** "Sua ação foi usada." for an action spell; "Sua ação bônus foi usada." */
export function spentLine(economy: ActionEconomy): string {
  return economy === ActionEconomy.BONUS_ACTION
    ? 'Sua ação bônus foi usada.'
    : 'Sua ação foi usada.';
}
