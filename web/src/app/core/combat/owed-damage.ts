// The damages of the player's that wait while it is not their turn (#948, #1624): what the turn card says of each.
// Only what the server sent: a damage whose target the page does not have is not mentioned.
import {
  type Combatant,
  type Encounter,
  EncounterBlockedReason,
  type GetTurnOptionsResponse,
  type PendingDamage,
  PendingDamageStatus,
} from '../../../gen/meurpg/play/v1/combat_pb';
import { landingAmount } from './amount-ignoring';
import { awaitsRoll } from './combat-derived';
import { encounterBlocked } from './combat-errors';
import { isPlayer, ownCombatant } from './combat-view';
import { rollFormula } from './damage-parts';
import { listNames } from './joint-turn';
import { ownCreatures } from './mine';

/** `roll`: the dice are owed; `sum`: the master took a part out and the sum is typed again; `wait`: rolled, the master applies it. */
export type OwedKind = 'roll' | 'sum' | 'wait';

export interface OwedDamage {
  readonly kind: OwedKind;
  /** The damage the button opens the sheet at (the oldest of a cast's). */
  readonly damage: PendingDamage;
  /** One line for each target. */
  readonly lines: readonly string[];
  /** The attack, spell or action by name; `''` when nothing on the page names it. */
  readonly name: string;
  /** The creature's label, or `''` for the character's own. */
  readonly creature: string;
  /** The targets' labels, one each, in the order of the lines. */
  readonly targets: readonly string[];
  /** Of a `wait`: what was rolled and the master has yet to apply. */
  readonly amount: number;
}

/** The kind of notice a damage asks for, or `null` when it waits for nobody at this player's end. */
function kindOf(p: PendingDamage, target: Combatant): OwedKind | null {
  switch (p.status) {
    case PendingDamageStatus.AWAITING_ROLL:
      return 'roll';
    case PendingDamageStatus.AWAITING_GROUP_SUM:
      return 'sum';
    case PendingDamageStatus.ROLLED:
      // An NPC takes it as it is rolled; only a player's character waits for the master.
      return isPlayer(target) ? 'wait' : null;
    default:
      return null;
  }
}

/** The attack's or the spell's name in the options of who attacks, or `''`. */
function optionName(opts: GetTurnOptionsResponse, key: string): string {
  const attack = opts.options?.attacks.find((a) => a.attack?.key === key)?.attack;
  const spell = opts.options?.spells.find((s) => s.spell?.key === key)?.spell;
  return attack?.namePt || attack?.name || spell?.namePt || spell?.name || '';
}

function nameOf(e: Encounter, opts: GetTurnOptionsResponse, p: PendingDamage): string {
  const zone = e.zones.find((z) => z.spellKey === p.attackKey);
  return p.actionNamePt || optionName(opts, p.attackKey) || zone?.spellNamePt || '';
}

/** The dice as the sheet asks for them: "6d4", "8 + 3d4 + 3". */
function diceText(p: PendingDamage): string {
  if (p.parts.length > 0) {
    return rollFormula(p.parts, []);
  }
  const max = p.criticalMax > 0 ? `${p.criticalMax} + ` : '';
  const bonus = p.bonus === 0 ? '' : ` ${p.bonus < 0 ? '−' : '+'} ${Math.abs(p.bonus)}`;
  return `${max}${p.diceCount + p.extraDiceCount}d${p.diceSides}${bonus}`;
}

/** One target's line; `damages` are the target's in the notice (a cast may have two damage types). */
function lineOf(
  kind: OwedKind,
  damages: readonly PendingDamage[],
  who: string,
  name: string,
  target: string,
) {
  const what = name ? `${name} em ${target}` : `Em ${target}`;
  const line = who ? `${who}: ${what}` : what;
  if (kind === 'sum') {
    return `${line}. O mestre tirou uma parte.`;
  }
  // A spell says what has gathered (a zone grows with the movement); a weapon or an action does not.
  return kind === 'roll' && damages[0].attackKey.startsWith('spell:')
    ? `${line}: ${damages.map(diceText).join(' + ')}`
    : line;
}

/** A spell's damage: what joins it to the others of its cast. A zone's has no `castId`, so the spell's key does. */
function castOf(p: PendingDamage): string {
  return p.castId || (p.attackKey.startsWith('spell:') ? p.attackKey : '');
}

interface Gathered {
  readonly kind: OwedKind;
  readonly damage: PendingDamage;
  readonly name: string;
  readonly targets: Map<string, { label: string; damages: PendingDamage[] }>;
}

/** Whose damages a list takes, and how it names them. */
interface Source {
  readonly from: (p: PendingDamage) => boolean;
  readonly name: (p: PendingDamage) => string;
}

/** The damages of one combatant of the player's, gathered into notices: a cast's share one, and a healing never a damage's. */
function gather(
  e: Encounter,
  source: Source,
  opts: GetTurnOptionsResponse,
  said: ReadonlySet<string>,
): Gathered[] {
  const out: Gathered[] = [];
  const casts = new Map<string, Gathered>();
  for (const p of opts.pendingDamages) {
    const target = e.combatants.find((c) => c.id === p.targetId);
    const kind = target && source.from(p) ? kindOf(p, target) : null;
    if (!target || !kind || said.has(p.id)) {
      continue;
    }
    // A rolled damage has its own amount, so it never shares a notice.
    const cast = kind === 'wait' ? '' : castOf(p);
    const key = cast ? `${kind}:${p.healing}:${cast}` : p.id;
    let notice = casts.get(key);
    if (!notice) {
      notice = { kind, damage: p, name: source.name(p), targets: new Map() };
      casts.set(key, notice);
      out.push(notice);
    }
    const at = notice.targets.get(target.id);
    if (at) {
      at.damages.push(p);
    } else {
      notice.targets.set(target.id, { label: target.label, damages: [p] });
    }
  }
  return out;
}

/** Whether a damage's attacker is named but is no combatant of the page: a creature that left the fight. */
export function attackerLeft(e: Encounter, p: PendingDamage): boolean {
  return p.attackerId !== '' && !e.combatants.some((c) => c.id === p.attackerId);
}

/** The notices of one source of the player's damages. */
function noticesOf(
  e: Encounter,
  source: Source,
  creature: string,
  opts: GetTurnOptionsResponse,
  said: ReadonlySet<string>,
): OwedDamage[] {
  return gather(e, source, opts, said).map(({ kind, damage, name, targets }) => ({
    kind,
    damage,
    name,
    creature,
    targets: [...targets.values()].map((t) => t.label),
    lines: [...targets.values()].map((t) => lineOf(kind, t.damages, creature, name, t.label)),
    amount: landingAmount(damage),
  }));
}

/**
 * The character's notices, then those of its creatures that left the fight (the character's options list them), then
 * each creature's, each list in the server's order (oldest first). The options of a creature list its own damages only.
 * `said` are the damages another place of the page already says.
 */
export function owedDamages(
  e: Encounter,
  own: GetTurnOptionsResponse | null,
  creatures: ReadonlyMap<string, GetTurnOptionsResponse>,
  said: ReadonlySet<string> = new Set(),
): OwedDamage[] {
  const me = ownCombatant(e);
  const of = (c: Combatant, creature: string, opts: GetTurnOptionsResponse | null | undefined) =>
    opts
      ? noticesOf(
          e,
          { from: (p) => p.attackerId === c.id, name: (p) => nameOf(e, opts, p) },
          creature,
          opts,
          said,
        )
      : [];
  const gone: Source = { from: (p) => attackerLeft(e, p), name: (p) => p.actionNamePt };
  return [
    ...(me ? of(me, '', own) : []),
    ...(me && own ? noticesOf(e, gone, '', own, said) : []),
    ...ownCreatures(e).flatMap((c) => of(c, c.label, creatures.get(c.id))),
  ];
}

/** "Falta rolar o dano", "Falta rolar a cura", or the sum to type again (a healing has no parts to take out). */
export function owedTitle(n: OwedDamage): string {
  if (n.kind === 'sum') {
    return 'Falta digitar de novo a soma do dano';
  }
  return n.damage.healing ? 'Falta rolar a cura' : 'Falta rolar o dano';
}

/** "Falta rolar o dano: Lobo, Mordida em Goblin, e mais 1.", or `''` when nothing is the player's to roll. */
export function owedSentence(notices: readonly OwedDamage[]): string {
  const [first, ...more] = notices.filter((n) => n.kind !== 'wait');
  if (!first) {
    return '';
  }
  const who = first.creature ? `${first.creature}, ` : '';
  const what = first.name ? `${first.name} em` : 'em';
  const rest = more.length > 0 ? `, e mais ${more.length}` : '';
  return `${owedTitle(first)}: ${who}${what} ${listNames(first.targets)}${rest}.`;
}

/** A player's refused end of turn that an opportunity attack holds says the roll they owe; `''` leaves the usual words. */
export function endTurnRefusal(err: unknown, notices: () => readonly OwedDamage[]): string {
  return encounterBlocked(err)?.reason === EncounterBlockedReason.OPPORTUNITY_PENDING
    ? owedSentence(notices())
    : '';
}

/**
 * The damages the cast sheet rolls for a spell of the player's that wait: every one of the key, or, when `only` names
 * one damage of the turn card, those of its notice (its cast, or the zone's, a healing apart from a damage).
 */
export function sheetDamages(
  opts: GetTurnOptionsResponse | null,
  ownId: string | undefined,
  key: string,
  only?: PendingDamage,
): PendingDamage[] {
  const sameNotice = (p: PendingDamage) => {
    if (!only) {
      return true;
    }
    const cast = castOf(only);
    return cast ? p.healing === only.healing && castOf(p) === cast : p.id === only.id;
  };
  return (opts?.pendingDamages ?? []).filter(
    (p) => awaitsRoll(p) && p.attackerId === ownId && p.attackKey === key && sameNotice(p),
  );
}
