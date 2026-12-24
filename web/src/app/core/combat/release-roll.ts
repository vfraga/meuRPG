import { Code, ConnectError } from '@connectrpc/connect';

import { DiceMode } from '../../../gen/meurpg/campaigns/v1/campaigns_pb';
import {
  type GetTurnOptionsResponse,
  type ReadiedAction,
  ReadiedKind,
  type TargetInReach,
} from '../../../gen/meurpg/play/v1/combat_pb';
import { type AdvantageSource, RollMode } from '../../../gen/meurpg/play/v1/combat_rolls_pb';
import type { SpellDetails } from '../../../gen/meurpg/rules/v1/rules_pb';
import { article } from '../format/article';
import { tight } from '../format/text';
import { metersText } from '../units';
import { spellAttackBonus, spellKind } from './cast-flow';
import type { ReactionAnswer } from './combat-client-types';
import { poolDice } from './hp-effects';
import {
  type ReleasePick,
  type ReleasePlan,
  heldTargetsOf,
  releaseTargets,
} from './readied-release';
import { type Met, metOf } from './duplicates';
import { orNormal } from './roll-mode';

/**
 * The roll step of a readied action released from its window (#938, boards 938-01 to 938-03): at a table where the dice may be typed,
 * the use of a held action that rolls is two steps of the same sheet, and nothing is sent before the last button of the second. Only a
 * held weapon attack, a held spell attack and a held pool spell (Sono, in a combat without a map) roll. Pure functions, tested without
 * a DOM: what the step asks of the readier's own turn options, the one line of what is released and the answer typed dice make.
 */

/** The d20 of a held attack (a weapon, an attack cantrip or a levelled spell of one attack roll): one die, or the pair of advantage or disadvantage the server suggests for the chosen creature. */
export interface AttackRelease {
  readonly kind: 'attack';
  readonly name: string;
  readonly bonus: number;
  /** One typed d20, or the two of advantage or disadvantage. */
  readonly faces: 1 | 2;
  /** Which of the pair counts. */
  readonly combine: 'higher' | 'lower';
  readonly mode: RollMode;
  /** The circumstances behind the mode, as the server lists them for the readier. */
  readonly sources: readonly AdvantageSource[];
  /** "Role 1d20 para Espada longa (+6)", "2d20" for a pair. */
  readonly label: string;
  readonly hint: string;
  readonly totalNote: string;
  /** The release is a cast (a levelled spell): it takes no effect's die. */
  readonly cast: boolean;
  /** The duplicates (Reflexos) of the creature attacked: their d20 is typed before the attack's. */
  readonly duplicates: Met | null;
}

/** The pool of dice of a held spell that rolls one (Sono, Leque Cromático): the sum of its dice at the slot it was held with. */
export interface PoolRelease {
  readonly kind: 'pool';
  readonly name: string;
  readonly min: number;
  readonly max: number;
  /** "Role 5d8 para Sono: some os dados". */
  readonly label: string;
  readonly hint: string;
  readonly totalNote: string;
}

/** The rays of a held spell with several attack rolls (Raio Ardente): a d20, or a pair, for each, in the order of `shares`. */
export interface RaysRelease {
  readonly kind: 'rays';
  readonly name: string;
  readonly bonus: number;
  /** The targets with their rays, as the answer names them. */
  readonly shares: readonly { readonly combatantId: string; readonly darts?: number }[];
  readonly total: number;
  /** One d20 a ray, or two, when the server suggests the same for every target; else one, and a refusal says which take two. */
  readonly dice: 'one' | 'higher' | 'lower';
  readonly sources: readonly AdvantageSource[];
  /** The targets with duplicates (Reflexos): each ray at one types their d20 too. */
  readonly duplicates: readonly Met[];
}

export type ReleaseRoll = AttackRelease | PoolRelease | RaysRelease;

/** What the step is made from. */
export interface ReleaseRollInput {
  readonly readied: ReadiedAction | undefined;
  /** The readier's own `GetTurnOptions`; `null` until it is read. */
  readonly options: GetTurnOptionsResponse | null;
  readonly plan: ReleasePlan | null;
  /** The rays dealt of a held spell that has them. */
  readonly pick?: ReleasePick;
  /** The creature a held attack is aimed at. */
  readonly target: string | null;
  /** The held spell's details, for the pool of its dice; `null` until they are read. */
  readonly details: SpellDetails | null;
  /** The number of d20 the server asked for when it refused the one sent. */
  readonly faces?: 1 | 2 | null;
}

/** The step exists at a table where the dice may be typed; at a table of the app's dice step 1's button answers at once. */
export function releaseRollAsks(mode: DiceMode): boolean {
  return mode === DiceMode.PHYSICAL || mode === DiceMode.PLAYERS_CHOOSE;
}

function signed(bonus: number): string {
  return `${bonus < 0 ? '−' : '+'}${Math.abs(bonus)}`;
}

function raysOf(
  i: ReleaseRollInput,
  r: ReadiedAction,
  options: GetTurnOptionsResponse,
  plan: ReleasePlan,
): RaysRelease | null {
  const shares = i.pick ? releaseTargets(plan, i.pick) : null;
  if (!shares || plan.total < 2) {
    return null;
  }
  const listed = heldTargetsOf(options, r)?.targets ?? [];
  const at = (id: string) => listed.find((t) => t.combatantId === id);
  const modes = new Set(
    shares.map((share) => orNormal(at(share.combatantId)?.rollMode ?? RollMode.NORMAL)),
  );
  const mode = modes.size === 1 ? [...modes][0] : RollMode.NORMAL;
  return {
    kind: 'rays',
    ...spellOf(r, options),
    shares,
    total: plan.total,
    dice: mode === RollMode.NORMAL ? 'one' : mode === RollMode.ADVANTAGE ? 'higher' : 'lower',
    sources: mode === RollMode.NORMAL ? [] : (at(shares[0].combatantId)?.sources ?? []),
    duplicates: shares.flatMap((share) => metOf(at(share.combatantId)) ?? []),
  };
}

/** What the step asks for the held action; `null` for an action that rolls nothing here (or whose roll is another piece's: the map). */
export function releaseRollOf(i: ReleaseRollInput): ReleaseRoll | null {
  const r = i.readied;
  if (!r || !i.options) {
    return null;
  }
  if (i.plan?.rule.kind === 'darts' && i.plan.rule.rays) {
    return raysOf(i, r, i.options, i.plan);
  }
  const aimed = i.options.attackTargets.some((x) => x.attackKey === r.actionKey);
  // A weapon and an attack cantrip are listed in `attack_targets`; a levelled held spell is in `spell_targets` alone.
  if (r.kind === ReadiedKind.ATTACK || (r.kind === ReadiedKind.SPELL && aimed)) {
    const row = i.options.attackTargets
      .find((x) => x.attackKey === r.actionKey)
      ?.targets.find((t) => t.combatantId === i.target);
    return row ? attackRelease(i, row, attackOf(r, i.options), false) : null;
  }
  if (r.kind !== ReadiedKind.SPELL) {
    return null;
  }
  if (i.plan && !i.plan.onMap && spellKind(r.actionKey, i.details) === 'attack') {
    return spellRollOf(i, r, i.options);
  }
  return poolRollOf(i, r);
}

/** A levelled held spell of one attack roll: the creature ticked in the list of its entry in `spell_targets`. */
function spellRollOf(
  i: ReleaseRollInput,
  r: ReadiedAction,
  options: GetTurnOptionsResponse,
): AttackRelease | null {
  const id = i.pick?.chosen[0];
  const row = heldTargetsOf(options, r)?.targets.find((t) => t.combatantId === id);
  return row ? attackRelease(i, row, spellOf(r, options), true) : null;
}

function attackRelease(
  i: ReleaseRollInput,
  row: TargetInReach,
  { name, bonus }: { name: string; bonus: number },
  cast: boolean,
): AttackRelease {
  const mode = orNormal(row.rollMode);
  const faces = i.faces ?? (mode === RollMode.NORMAL ? 1 : 2);
  const combine = mode === RollMode.ADVANTAGE ? 'higher' : 'lower';
  // A pair the server asked for with no mode told says which one counts nowhere.
  const hint = mode === RollMode.NORMAL ? PAIR_HINT : pairHint(combine);
  return {
    kind: 'attack',
    name,
    bonus,
    faces,
    combine,
    mode,
    sources: row.sources,
    label: `Role ${faces}d20 para ${name} (${signed(bonus)})`,
    hint: faces === 1 ? ONE_D20_HINT : hint,
    totalNote: 'Total do ataque',
    cast,
    duplicates: metOf(row),
  };
}

/** A levelled held spell: its name, and the caster's spell attack bonus as the cast sheet reads it. */
function spellOf(r: ReadiedAction, options: GetTurnOptionsResponse) {
  const attacks = (options.options?.attacks ?? []).flatMap((a) => (a.attack ? [a.attack] : []));
  return { name: r.actionNamePt || r.actionKey, bonus: spellAttackBonus(attacks) };
}

function attackOf(r: ReadiedAction, options: GetTurnOptionsResponse) {
  const attack = options.options?.attacks.find((a) => a.attack?.key === r.actionKey)?.attack;
  return {
    name: r.actionNamePt || attack?.namePt || r.actionKey,
    bonus: attack?.attackBonus ?? 0,
  };
}

const ONE_D20_HINT = 'Role o seu dado e digite o número que saiu (1 a 20).';
const PAIR_HINT =
  'Role os dois d20 e digite os dois números, na ordem em que saíram (1 a 20 cada).';

/** How many d20 the server said one attack takes, from "the roll takes N d20"; `null` for any other refusal, a ray's too. */
export function singleDiceRefusal(err: unknown): 1 | 2 | null {
  const e = ConnectError.from(err, Code.Unavailable);
  const found =
    e.code === Code.InvalidArgument && !e.rawMessage.includes('ray_rolls[')
      ? /the roll takes ([12]) d20/.exec(e.rawMessage)
      : null;
  return found ? (Number(found[1]) as 1 | 2) : null;
}

function pairHint(combine: 'higher' | 'lower'): string {
  const which = combine === 'lower' ? 'menor' : 'maior';
  return `Role os dois d20 e digite os dois números, na ordem em que saíram (1 a 20 cada). Conta o ${which}.`;
}

function poolRollOf(i: ReleaseRollInput, r: ReadiedAction): PoolRelease | null {
  if (!i.plan || i.plan.onMap || !i.details) {
    return null;
  }
  return poolReleaseOf(r.actionKey, r.actionNamePt || r.actionKey, i.details, r.slotLevel);
}

/** The sum a held pool spell asks at the slot it was held with; `null` for a spell with no pool, or while its details are unread. */
export function poolReleaseOf(
  key: string,
  name: string,
  details: SpellDetails | null,
  slotLevel: number,
): PoolRelease | null {
  const pool = spellKind(key, details) === 'pool' ? poolDice(details, slotLevel) : null;
  if (!pool) {
    return null;
  }
  return {
    kind: 'pool',
    name,
    min: pool.count,
    max: pool.count * pool.sides,
    label: `Role ${pool.count}d${pool.sides} para ${name}: some os dados`,
    hint: `Digite a soma dos dados, de ${pool.count} a ${pool.count * pool.sides}.`,
    totalNote: 'Total dos dados',
  };
}

/** The line of what is released, the attack sheet's own "chosen" row without "Trocar". */
export interface ReleaseChosen {
  readonly icon: string;
  readonly caption: string;
  /** The bold name. */
  readonly lead: string;
  readonly rest: string;
}

/** "no Ogro", "na Aranha". */
function inThe(label: string): string {
  return `${article(label) === 'a' ? 'na' : 'no'} ${label}`;
}

/** "no Ogro", "no Ogro e no Zumbi 1", "no Ogro, no Zumbi 1 e na Aranha". */
function inTheList(labels: readonly string[]): string {
  const parts = labels.map(inThe);
  return parts.length < 2
    ? parts.join('')
    : `${parts.slice(0, -1).join(', ')} e ${parts[parts.length - 1]}`;
}

/** " · 2 raios no Ogro, 1 no Zumbi 1". */
function raysLine(
  roll: RaysRelease,
  targets: readonly { readonly id: string; readonly label: string }[],
): string {
  const parts = roll.shares.map((share, i) => {
    const n = share.darts ?? 1;
    const count = i > 0 ? `${n}` : `${n} ${n === 1 ? 'raio' : 'raios'}`;
    return `${count} ${inThe(targets.find((t) => t.id === share.combatantId)?.label ?? '')}`;
  });
  return ` · ${parts.join(', ')}`;
}

export function releaseChosenOf(
  roll: ReleaseRoll,
  readied: ReadiedAction | undefined,
  targets: readonly { readonly id: string; readonly label: string }[],
  distanceFt: number | undefined,
): ReleaseChosen {
  const spell = readied?.kind === ReadiedKind.SPELL;
  const caption = !spell
    ? 'Ataque preparado'
    : readied.slotLevel > 0
      ? `Magia preparada · espaço de ${readied.slotLevel}º nível`
      : 'Magia preparada';
  const where = inTheList(targets.map((t) => t.label));
  if (roll.kind === 'rays') {
    return { icon: 'auto_fix_high', caption, lead: roll.name, rest: raysLine(roll, targets) };
  }
  const far =
    roll.kind === 'attack' && distanceFt !== undefined
      ? tight(` · a ${metersText(distanceFt)}`)
      : '';
  return {
    icon: spell ? 'auto_fix_high' : 'swords',
    caption,
    lead: roll.name,
    rest: where ? ` ${where}${far}` : '',
  };
}

/** The line of what is released, read from the window's own picks: the creature of a held attack, the spell's targets. */
export function releaseChosenIn(i: {
  readonly roll: ReleaseRoll;
  readonly readied: ReadiedAction | undefined;
  readonly combatants: readonly { readonly id: string; readonly label: string }[];
  readonly options: GetTurnOptionsResponse | null;
  readonly target: string | null;
  readonly pick: ReleasePick;
}): ReleaseChosen {
  const aimed = i.target ? [i.target] : [];
  const ticked = i.pick.chosen.length > 0 ? i.pick.chosen : [...i.pick.dealt.keys()];
  const ids = i.roll.kind === 'attack' && !i.roll.cast ? aimed : ticked;
  const listed =
    i.roll.kind === 'attack' && i.roll.cast && i.options && i.readied
      ? heldTargetsOf(i.options, i.readied)?.targets
      : i.options?.attackTargets.find((x) => x.attackKey === i.readied?.actionKey)?.targets;
  const distance = listed?.find((t) => t.combatantId === ids[0])?.distanceFt;
  return releaseChosenOf(
    i.roll,
    i.readied,
    ids.map((id) => ({ id, label: i.combatants.find((c) => c.id === id)?.label ?? '' })),
    distance,
  );
}

/** What the player did at the step: rolled in the app, or typed the numbers (the d20, its pair or the pool's sum) and the faces an effect adds. */
export type ReleaseTyped =
  | 'app'
  | {
      readonly typed: readonly number[];
      readonly extra: readonly number[];
      /** The duplicates' d20, on a creature that has them. */
      readonly duplicate?: number;
    };

/** The answer of the window: the use the first step built, with the die the second one made. */
export function releaseAnswerOf(
  base: ReactionAnswer,
  roll: ReleaseRoll,
  how: ReleaseTyped,
): ReactionAnswer {
  if (how === 'app') {
    return { ...base, die: { inApp: true } };
  }
  const extra = how.extra.length > 0 ? { extraDieFaces: how.extra } : {};
  if (roll.kind === 'pool') {
    return { ...base, die: { poolSum: how.typed[0] } };
  }
  if (roll.kind === 'rays') {
    return base;
  }
  return {
    ...base,
    ...extra,
    ...(roll.duplicates && how.duplicate ? { duplicateD20Face: how.duplicate } : {}),
    die: roll.faces === 1 ? { typed: how.typed[0] } : { d20Faces: how.typed },
  };
}
