import type { TargetInReach } from '../../../gen/meurpg/play/v1/combat_pb';
import type { Attack } from '../../../gen/meurpg/rules/v1/rules_pb';
import { joinDots, tight } from '../format/text';
import { listing } from './cover';
import { damageText } from './combat-options';
import { saidName } from './combat-view';
import { cantripAddsLine } from './cantrip-line';
import { type TargetRule, pickLimit } from './cast-flow';

/**
 * Choosing the target on the map (C7-04, C7-05): the pure part. The rows are the ones the server already offers for the
 * action (`TargetInReach`: the reach, the cover, the mode), said for a token on the map instead of a line of a list; the
 * rules of the taps are the cast sheet's own (`TargetRule`): one target replaces, several toggle, darts add one each.
 */

/** A creature the map offers as a target: why it cannot be one (`''` when it can), and a word about a valid one. */
export interface PickRow {
  readonly id: string;
  readonly label: string;
  /** Why the creature cannot be chosen, short ("cobertura total", "fora de alcance"); `''` when it can. */
  readonly reason: string;
  /** The master's: the rule a tappable creature breaks ("fora de alcance"); the server warns. */
  readonly warn?: string;
  /** A valid target with a catch: "Longe: desvantagem". */
  readonly note: string;
  /** "do seu lado", for a creature of the attacker's own side. */
  readonly ofSide?: string;
}

/** The reason of a target the acted-for character does not see; the map says it with the character's name. */
export const NOT_SEEN = 'não vê este alvo';

/** The server's word on a target that cannot be chosen, as the map says it. */
export function reasonOf(t: TargetInReach, master = false): string {
  // The master acting for a character: a creature the character does not see is listed and dimmed (C8-01).
  if (t.notSeen) {
    return NOT_SEEN;
  }
  const cover = listing(t, master);
  if (cover.kind === 'warned' || master) {
    return '';
  }
  if (cover.kind === 'blocked') {
    return cover.text;
  }
  if (cover.kind === 'left-out') {
    return 'cobertura total';
  }
  return t.tooFar ? 'fora de alcance' : '';
}

/** What the master is warned about on a creature he may still tap; `''` within the rules. */
export function warnOf(t: TargetInReach, master: boolean): string {
  if (!master || t.notSeen) {
    return '';
  }
  return t.untargetable ? 'cobertura total' : t.tooFar ? 'fora de alcance' : '';
}

/** A weapon thrown or fired past its normal range, within the long one, still hits: with disadvantage (the server's reach says
 * `too_far` only past the long range). */
export function farNote(t: TargetInReach, attack: Pick<Attack, 'rangeFt' | 'longRangeFt'>): string {
  const far =
    attack.longRangeFt > attack.rangeFt &&
    t.distanceFt !== undefined &&
    t.distanceFt > attack.rangeFt;
  return far ? 'Longe: desvantagem' : '';
}

/** The rows of an attack's targets, in the order the server sent them; a spell attack lists its caster (`casterId`), as "(você)". */
export function attackPickRows(
  targets: readonly TargetInReach[],
  attack: Pick<Attack, 'rangeFt' | 'longRangeFt'>,
  casterId = '',
  master = false,
): PickRow[] {
  return targets.map((t) => {
    const reason = reasonOf(t, master);
    const warn = warnOf(t, master);
    const label = t.combatantId === casterId ? `${t.label} (você)` : saidName(t);
    const note = reason || t.tooFar ? '' : farNote(t, attack);
    return { id: t.combatantId, label, reason, note, ...(warn ? { warn } : {}) };
  });
}

/** The rows of a spell's targets; the caster is a row only when `self` (a heal, a blessing, a spell attack: #1210). */
export function castPickRows(
  targets: readonly TargetInReach[],
  casterId: string,
  self: boolean,
  master = false,
): PickRow[] {
  return targets
    .filter((t) => self || t.combatantId !== casterId)
    .map((t) => ({
      id: t.combatantId,
      label: t.combatantId === casterId ? `${t.label} (você)` : saidName(t),
      reason: reasonOf(t, master),
      ...(warnOf(t, master) ? { warn: warnOf(t, master) } : {}),
      note: '',
    }));
}

/** The picks after a tap on a valid creature: one target replaces; several toggle up to the limit; darts add one each.
 * The limit is the slot's number, or the master's cap. */
export function tapped(rule: TargetRule, picks: readonly string[], id: string): string[] {
  switch (rule.kind) {
    case 'single':
      return [id];
    case 'darts':
      return picks.length < pickLimit(rule) ? [...picks, id] : [...picks];
    default:
      if (picks.includes(id)) {
        return picks.filter((p) => p !== id);
      }
      return picks.length < pickLimit(rule) ? [...picks, id] : [...picks];
  }
}

/** How many darts (or the one mark) each creature has. */
export function counts(picks: readonly string[]): Map<string, number> {
  const n = new Map<string, number>();
  for (const id of picks) {
    n.set(id, (n.get(id) ?? 0) + 1);
  }
  return n;
}

/** Whether the picks are enough to confirm: every dart placed, or at least the rule's minimum of targets. */
export function enough(rule: TargetRule, picks: readonly string[]): boolean {
  if (rule.kind !== 'darts') {
    return picks.length >= Math.max(rule.min, 1);
  }
  // The master may hand out rays past the slot's number.
  return rule.cap ? picks.length >= rule.max : picks.length === rule.max;
}

/** The words of the bar: its title and the line under it. */
export interface PickWords {
  readonly title: string;
  readonly hint: string;
  /** The side of the one picked, said in bold before the hint. */
  readonly lead?: string;
}

/** What the bar says for the action `name`: the ask, the darts placed, or the target named before the roll. `detail` is
 * the attack's numbers ("+5 para acertar · 1d10 de fogo"); `foe` says "inimigo" (what harms) rather than "criatura", and
 * `sides` what each creature of the attacker's own side is said to be. */
export function pickWords(i: {
  readonly name: string;
  readonly rule: TargetRule;
  readonly picks: readonly string[];
  readonly labels: ReadonlyMap<string, string>;
  readonly detail: string;
  readonly foe: boolean;
  readonly sides?: ReadonlyMap<string, string>;
}): PickWords {
  const { name, rule, picks } = i;
  if (rule.kind === 'darts') {
    const unit = rule.rays ? ['raio', 'raios'] : ['dardo', 'dardos'];
    return {
      title: `${name} · ${picks.length} de ${rule.max} ${rule.max === 1 ? unit[0] : unit[1]}`,
      hint: `Cada toque põe um ${unit[0]}; um alvo pode levar vários.`,
    };
  }
  // A spell of one target that the master may go past reads as a choice of one until a second creature is tapped.
  if (rule.kind === 'multi' && (rule.max > 1 || picks.length > 1)) {
    // Past the number the slot takes (the master's) there is no "até".
    const of =
      picks.length > rule.max
        ? `de ${rule.max} ${rule.max === 1 ? 'alvo' : 'alvos'}`
        : `de até ${rule.max} alvos`;
    return {
      title: `${name} · ${picks.length} ${of}`,
      hint: 'Toque em quem a magia atinge; toque de novo para tirar.',
    };
  }
  const first = picks[0];
  if (first === undefined) {
    return {
      title: `Escolha o alvo · ${name}`,
      hint: `Toque ${i.foe ? 'num inimigo' : 'numa criatura'} com anel.${i.sides?.size ? ' Aliados ficam sem anel.' : ''}`,
    };
  }
  const label = i.labels.get(first) ?? '';
  const side = i.sides?.get(first);
  return {
    title: `${name} em ${label}`,
    ...(side ? { lead: `${label} está ${side}.` } : {}),
    hint: tight(
      [
        i.detail,
        rule.kind === 'multi'
          ? 'toque de novo para tirar'
          : `toque em outro ${i.foe ? 'alvo' : 'anel'} para trocar`,
      ]
        .filter(Boolean)
        .join(' · '),
    ),
  };
}

/** The numbers of an attack before the roll: "+5 para acertar · 1d10 de fogo" (a save cantrip: "CD 13 · 1d10 de fogo"). */
export function attackNumbers(attack: Attack): string {
  const bonus =
    attack.saveDc > 0
      ? `CD ${attack.saveDc}`
      : `${attack.attackBonus < 0 ? '−' : '+'}${Math.abs(attack.attackBonus)} para acertar`;
  const numbers = tight([bonus, damageText(attack)].filter(Boolean).join(' · '));
  return joinDots([numbers, cantripAddsLine(attack)].filter(Boolean));
}
