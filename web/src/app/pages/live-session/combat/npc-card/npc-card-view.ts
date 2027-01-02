import {
  AttackOutcome,
  type AttackRoll,
  CoverDegree,
  type Combatant,
  type Encounter,
  type GetTurnOptionsResponse,
  type PendingDamage,
  type TargetInReach,
} from '../../../../../gen/meurpg/play/v1/combat_pb';
import type { LoggedStop } from '../../../../core/combat/combat-derived';
import { isDead } from '../../../../core/combat/combat-view';
import {
  type Attack,
  type Creature,
  DisabledReasonCode,
} from '../../../../../gen/meurpg/rules/v1/rules_pb';
import { isHit, outcomeWord } from '../../../../core/combat/attack-flow';
import { classRaised } from '../../../../core/combat/raised-class';
import { attackName, reasonText } from '../../../../core/combat/combat-options';
import { rollFormula } from '../../../../core/combat/combat-dice';
import { article } from '../../../../core/combat/combat-log';
import { coverText } from '../../../../core/combat/cover';
import { holdingLine } from '../../../../core/combat/grapple-warning';
import { restamText } from '../../../../core/combat/theatre';
import {
  DUPLICATE_ICON,
  DUPLICATE_PILL,
  afterText,
  dieLead,
  struckText,
} from '../../../../core/combat/duplicates';
import { otherSpeedParts } from '../../../../core/creatures/creature-format';
import { joinDots } from '../../../../core/format/text';
import { metersFixed, reachSquares, squaresText } from '../../../../core/units';
import {
  showOfDice,
  withDuplicates,
  type RollShow,
} from '../../../../shared/roll-overlay/roll-animator';
import type { RollField } from '../../../../shared/multi-roll/multi-roll';
import { nowBesideText } from '../../../../core/combat/beside';
import type { AttackResult } from '../../../../core/combat/combat-client-types';
import { combatantArmorClass } from '../../../../core/combat/combat-effects';
import { SURPRISED_WHY } from '../../../../core/combat/surprise';

/** The d20 the master types when the roll has advantage or disadvantage: one field for each die. */
export const D20_FIELDS: readonly RollField[] = [
  { key: 'd20-1', label: 'Primeiro d20', min: 1, max: 20 },
  { key: 'd20-2', label: 'Segundo d20', min: 1, max: 20 },
];

/** The d20 just rolled, shown with the armor class until the turn changes. */
export interface LastRoll {
  readonly roll: AttackRoll;
  readonly pending: PendingDamage | null;
  readonly subject: string;
  /** "Orc e Lira agora estão juntos.", or `''`. */
  readonly beside?: string;
}

/** What the card keeps of an attack just rolled. */
export function lastRollOf(
  res: Pick<AttackResult, 'encounter' | 'roll' | 'pending' | 'nowBeside'>,
  attackerId: string,
  targetId: string,
): LastRoll {
  const who = (id: string) => res.encounter.combatants.find((c) => c.id === id)?.label ?? '';
  return {
    roll: res.roll,
    pending: res.pending ?? null,
    subject: attackerId,
    beside: res.nowBeside ? nowBesideText(who(attackerId), who(targetId)) : '',
  };
}

/** Tenths of a foot in a foot: the combat counts distances in decifeet. */
const DFT_PER_FT = 10;

/** The targets of one attack in the turn's options, with the distances a combat without a map offers. */
export function targetListOf(options: GetTurnOptionsResponse | null, attackKey: string) {
  return options?.attackTargets.find((t) => t.attackKey === attackKey);
}

/** The attacks the card lists: those that roll to hit (a save-based one is not rolled here). */
export function rollableAttacks(options: GetTurnOptionsResponse | null): Attack[] {
  return (options?.options?.attacks ?? []).flatMap((a) =>
    a.attack && a.attack.saveDc === 0 ? [a.attack] : [],
  );
}

/** Whether all the damages that wait are healing: the card names them "Cura". */
export function onlyHealing(pendings: readonly Pick<PendingDamage, 'healing'>[]): boolean {
  return pendings.length > 0 && pendings.every((p) => p.healing);
}

/** Why a roll is not offered: a hit whose damage is still to roll or to apply holds the attacker's next attack (the
 * server refuses it too), and so does a combatant that cannot act (incapacitated, lethargy), or one with no square on
 * the map (`card`, whose subject and `theatre` say it) unless it is defeated. */
export function rollWhyOf(
  options: GetTurnOptionsResponse | null,
  pendings: readonly Pick<PendingDamage, 'healing'>[],
  card?: { theatre(): boolean; subject(): Pick<Combatant, 'placed' | 'state' | 'defeated'> },
): string {
  if (pendings.length > 0) {
    return onlyHealing(pendings)
      ? 'Role a cura anterior antes de rolar outro ataque.'
      : 'Role ou aplique o dano do ataque anterior antes de rolar outro.';
  }
  if (options?.contestState?.surprised) {
    return SURPRISED_WHY;
  }
  const off = (options?.options?.attacks ?? []).find(
    (a) =>
      !a.enabled &&
      (a.reason?.code === DisabledReasonCode.INCAPACITATED ||
        a.reason?.code === DisabledReasonCode.EFFECT_LETHARGY),
  );
  if (off) {
    return reasonText(off.reason, true);
  }
  return card && !card.theatre() && !card.subject().placed && !isDead(card.subject())
    ? 'Sem quadrado no mapa. Coloque a criatura num quadrado para ela atacar.'
    : '';
}

/** The card's speed line: the speeds the creature has now, as the server says them (`speeds_now`), the walk first. A
 * condition that holds it leaves all 0, so it lists none. */
function speedOf(c: Combatant, theatre: boolean, hover: boolean) {
  const now = c.speedsNow;
  const feet = (dft: number | undefined) => (dft ?? 0) / DFT_PER_FT;
  const walk = feet(now?.walkDft);
  // An NPC of the bestiary that neither walks nor flies (a shark) joins with its best speed as its own `speedFt`, and reads it here.
  // One whose own `speedFt` is 0 reads 0 if it flies (a ghost), and else the speed of the surface it stands on (swim or climb).
  const shown = c.speedFt === 0 && c.speedFlyFt === 0 ? feet(c.speedDft) : walk;
  return {
    meters: metersFixed(shown),
    squares: theatre ? '' : squaresText(reachSquares(walk)),
    others: otherSpeedParts(
      {
        speedFlyFt: feet(now?.flyDft),
        speedSwimFt: feet(now?.swimDft),
        speedClimbFt: feet(now?.climbDft),
        speedBurrowFt: feet(now?.burrowDft),
      },
      metersFixed,
      hover,
    )
      .map((part) => `, ${part}`)
      .join(''),
  };
}

/** The stats row of the card: hit points, armor class, speed and movement left. Only the hover is read from `block`. */
export function statsOf(
  c: Combatant,
  theatre: boolean,
  block: Pick<Creature, 'hover'> | null = null,
) {
  return {
    hp: c.hitPointsMax !== undefined ? { now: c.hitPointsCurrent ?? 0, max: c.hitPointsMax } : null,
    ac: combatantArmorClass(c),
    speed: speedOf(c, theatre, block?.hover ?? false),
    movement: theatre
      ? restamText(c.movementLeftDft)
      : joinDots([
          metersFixed(c.movementLeftDft / DFT_PER_FT),
          squaresText(reachSquares(c.movementLeftFt)),
        ]),
  };
}

/** The word of the pill: a reaction that holds the roll, the shield that stopped a hit, or the outcome. */
function resultWord(roll: AttackRoll, stopped: boolean, shield: string): string {
  if (roll.heldForReaction) {
    return 'Esperando a reação';
  }
  return stopped ? `Errou: o ${shield} segurou` : outcomeWord(roll.outcome);
}

/** The armor class the roll was compared with ("contra CA 18 do Toren"), or `''` when the server sent none. */
function againstText(
  roll: AttackRoll,
  target: Combatant | undefined,
  stopped: boolean | number,
): string {
  const ac = typeof stopped === 'number' ? stopped : roll.targetArmorClass;
  // A miss a reaction stopped says the class only when it is the one the reaction raised.
  if (ac === undefined || (stopped !== false && !classRaised(ac, roll.d20?.total))) {
    return '';
  }
  const label = target?.label ?? '';
  return `contra CA ${ac} ${article(label) === 'a' ? 'da' : 'do'} ${label}`;
}

/** What the duplicates' d20 of the roll says, or `null` for an ordinary attack. */
function duplicateOf(roll: AttackRoll) {
  const d = roll.duplicateRoll;
  return d
    ? {
        lead: dieLead(d.face),
        where: struckText(d.struck),
        after: afterText(d),
        struck: d.struck,
        destroyed: d.destroyed,
      }
    : null;
}

/** The pill of the result: its word, icon and tone. A reaction that holds the roll comes first; a duplicate that was hit
 * is neither a hit nor a miss. */
function verdictOf(roll: AttackRoll, stopped: boolean, shield: string, destroyed: boolean) {
  if (destroyed && !roll.heldForReaction && !stopped) {
    return { word: DUPLICATE_PILL, icon: DUPLICATE_ICON, tone: 'neutral' };
  }
  const word = resultWord(roll, stopped, shield);
  if (roll.heldForReaction) {
    return { word, icon: 'hourglass_top', tone: 'held' };
  }
  return !stopped && isHit(roll.outcome)
    ? { word, icon: 'check', tone: 'hit' }
    : { word, icon: 'close', tone: 'miss' };
}

/** The roll with the class the log has for it (the one it was compared with last), and what stopped it. */
function asLogged(sent: AttackRoll, logged: LoggedStop) {
  if (typeof logged !== 'object') {
    return { roll: sent, stopped: logged };
  }
  const same = logged.targetId === sent.targetId && logged.total === sent.d20?.total;
  return { roll: same ? { ...sent, targetArmorClass: logged.ac } : sent, stopped: false as const };
}

/** The result box of the last roll. Escudo can turn a hit into a miss after the roll (the master's answer, or the
 * player's), and a reaction that holds the roll (Palavras de Interrupção) leaves no outcome until it is answered. */
export function resultOf(
  last: LastRoll | null,
  e: Encounter,
  logged: LoggedStop,
  shield: string,
  attacks: readonly Attack[] = [],
) {
  if (!last) {
    return null;
  }
  const { roll, stopped } = asLogged(last.roll, logged);
  const attack = attacks.find((a) => a.key === roll.attackKey);
  const target = e.combatants.find((c) => c.id === roll.targetId);
  const duplicate = duplicateOf(roll);
  return {
    duplicate,
    ...verdictOf(roll, !!stopped, shield, !!duplicate?.destroyed),
    held: roll.heldForReaction,
    hit: !roll.heldForReaction && !stopped && isHit(roll.outcome),
    // The head of the block (C7-02): "Cimitarra em Brisa".
    head: attack && target ? `${attackName(attack)} em ${target.label}` : '',
    total: roll.d20?.total ?? 0,
    formula: roll.d20 ? rollFormula(roll.d20) : '',
    physical: roll.d20?.physical ?? false,
    // A duplicate's armor class is nobody's to read.
    against: duplicate?.struck ? '' : againstText(roll, target, stopped),
  };
}

/** The hint of the two typed d20: which of them counts. */
export function pairHintOf(combine: 'lower' | 'higher'): string {
  return `Role os dois d20 e digite os dois números, na ordem em que saíram (1 a 20 cada). Conta o ${combine === 'lower' ? 'menor' : 'maior'}.`;
}

/** The label of the typed d20: "Role 1d20 para Espada (+4)". */
export function rollLabelOf(a: Attack | null): string {
  return a
    ? `Role 1d20 para ${attackName(a)} (${a.attackBonus < 0 ? '−' : '+'}${Math.abs(a.attackBonus)})`
    : '';
}

/** " · Meia cobertura (do mapa)": the cover the target has against this attacker. */
export function coverNoteOf(t: TargetInReach): string {
  const text = coverText(t.cover, t.coverSource);
  return text ? ` · ${text}` : '';
}

/** The part of the turn the attack would spend past, as the server counts it for an NPC, or `''`. */
function turnPartOf(options: GetTurnOptionsResponse | null, attackKey: string): string {
  const off = options?.options?.attacks.find((a) => !a.enabled && a.attack?.key === attackKey);
  switch (off?.reason?.code) {
    case DisabledReasonCode.ACTION_USED:
      return 'Ação já usada';
    case DisabledReasonCode.BONUS_ACTION_USED:
      return 'Ação bônus já usada';
    case DisabledReasonCode.ATTACKS_USED:
      return 'Ataques já feitos';
    case DisabledReasonCode.WEAPON_LOADING:
      return 'Recarga: já disparou';
    default:
      return '';
  }
}

/** A target the roll cannot reach by the rules: beyond the range, or behind total cover. */
export function breaksRule(t: TargetInReach): boolean {
  return t.tooFar || t.untargetable;
}

/** The line under "Alvo": what the roll the card has now breaks, which the server will warn about; `''` in legal play. */
export function ruleLineOf(
  options: GetTurnOptionsResponse | null,
  attackKey: string,
  t: TargetInReach | null,
  encounter?: Pick<Encounter, 'combatants'>,
): string {
  const reasons = [
    t?.tooFar ? 'Fora do alcance' : '',
    t?.untargetable ? coverText(CoverDegree.TOTAL, t.coverSource) : '',
    turnPartOf(options, attackKey),
    holdingLine(options, attackKey, t?.combatantId, encounter),
  ].filter(Boolean);
  return reasons.length ? `${reasons.join(' · ')}. O app avisa antes de rolar.` : '';
}

/** "a 9 m, fora do alcance": how far a target is and whether the attack reaches it. */
export function distanceText(ft: number | undefined, tooFar: boolean): string {
  const parts: string[] = [];
  if (ft !== undefined) {
    parts.push(`a ${metersFixed(ft)}`);
  }
  if (tooFar) {
    parts.push('fora do alcance');
  }
  return parts.join(', ');
}

/** The master's own screen shows the total and the word; a roll a reaction holds shows the face alone. */
export function attackShow(a: Attack, roll: AttackRoll): RollShow | null {
  const held = roll.heldForReaction;
  const hit = isHit(roll.outcome);
  return withDuplicates(
    showOfDice(`Ataque com ${attackName(a)}`, roll.d20, {
      withTotal: true,
      outcome: held ? undefined : { word: outcomeWord(roll.outcome), good: hit },
      critical: !held && roll.outcome === AttackOutcome.CRITICAL_HIT,
      fumble: !held && !hit,
    }),
    [roll.duplicateRoll],
  );
}

/** The ids the roll buttons point to: the line of the rule the roll breaks, when there is one, the duplicates' notice and the distance's line. */
export function notesOf(ruleLine: unknown, duplicates: string, distance = ''): string {
  return [ruleLine ? 'rule-warn' : '', duplicates, distance].filter(Boolean).join(' ');
}

/** "Goblin · ND 1/4": what it is, under the title; empty for a character or a creature of a player. */
export function identityOf(c: Pick<Combatant, 'monsterNamePt' | 'challengeRating'>): string {
  const nd = c.challengeRating ? `ND\u00a0${c.challengeRating}` : '';
  return joinDots([c.monsterNamePt, nd].filter(Boolean));
}

/** "O Goblin neste turno", "A Brisa neste turno": the name of what the rail draws of the card. */
export function asideLabelOf(ofLabel: string): string {
  return `${ofLabel.replace(/^do\s/, 'O ').replace(/^da\s/, 'A ')} neste turno`;
}
