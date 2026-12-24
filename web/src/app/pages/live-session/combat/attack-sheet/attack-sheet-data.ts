import { create } from '@bufbuild/protobuf';

import type { DiceMode, DicePreference } from '../../../../../gen/meurpg/campaigns/v1/campaigns_pb';
import {
  type Combatant,
  CreatureAttack,
  CombatantSchema,
  type Encounter,
  type GetTurnOptionsResponse,
  type HeldRollOffer,
  type ManeuverDieOption,
  type PendingDamage,
  type ReactionWindow,
  type TargetInReach,
} from '../../../../../gen/meurpg/play/v1/combat_pb';
import {
  type Attack,
  type AttackOption,
  AttackKind,
  AttackSchema,
} from '../../../../../gen/meurpg/rules/v1/rules_pb';
import { magicBonusOf } from '../../../../core/combat/combat-options';
import { tradesOf } from '../../../../core/combat/power-attack-trade';
import { isPlayer } from '../../../../core/combat/combat-view';
import { orderSpendOf } from '../../../../core/combat/commanded-words';
import type { CombatState } from '../../../../core/combat/combat-state';
import type { AttackSheetData } from './attack-sheet';

/** The key the throw-back sheet gives its made-up attack: the server builds the real one from the window and ignores it. */
export const THROW_BACK_KEY = 'deflect-missiles:throw';

/** An attack that is not in the options: the monk's throw-back of a caught missile, with its own targets. */
export interface ThrownAttack {
  readonly attack: Attack;
  readonly targets: TargetInReach[];
}

/** Everything the page knows when it opens the attack sheet. */
export interface AttackSheetRequest {
  readonly key: string;
  readonly campaignId: string;
  readonly encounter: Encounter;
  /** Whoever attacks: the player's character, one of their creatures, or the master's NPC. */
  readonly attacker: Combatant;
  /** `GetTurnOptions` of the attacker: the attacks with their numbers, the targets, the economy. */
  readonly options: GetTurnOptionsResponse | null | undefined;
  readonly diceMode: DiceMode;
  readonly preference: DicePreference;
  readonly state: CombatState;
  readonly master: boolean;
  readonly asReaction: boolean;
  readonly useExtraAction: boolean;
  readonly catchWindowId: string;
  readonly resume?: PendingDamage;
  readonly held?: HeldRollOffer;
  readonly thrown?: ThrownAttack;
  /** The master's legendary attack: see `AttackSheetData.legendary`. */
  readonly legendary?: AttackSheetData['legendary'];
  /** A roll of the sheet was held for a question: the page learns the hold. */
  readonly onHeld: (holdId: string) => void;
}

/** The label of a combatant of the combat, `''` when it is not in it. */
function labelOf(e: Encounter, id: string): string {
  return e.combatants.find((c) => c.id === id)?.label ?? '';
}

/** The attack of the sheet, its option if it has one, and `gone` when its attacker left the fight. */
interface FoundAttack {
  readonly attack: Attack;
  readonly option: AttackOption | undefined;
  readonly gone?: { readonly attackerGone: true };
}

/** The attack the sheet is for and the option it came from (the bonus rule, the beams left); the thrown one has no option. */
function findAttack(
  options: GetTurnOptionsResponse | null | undefined,
  key: string,
  thrown: ThrownAttack | undefined,
): FoundAttack | null {
  const option = options?.options?.attacks.find((a) => a.attack?.key === key);
  const attack = thrown?.attack ?? option?.attack;
  return attack ? { attack, option } : null;
}

/** The attack of a damage whose attacker left the fight: no options list it, so the damage itself names it. */
function attackOfDamage(p: PendingDamage): Attack {
  const name = p.actionNamePt || 'Ataque';
  return create(AttackSchema, { key: p.attackKey, name, namePt: name });
}

/** Who the sheet is given for a damage whose attacker left the fight: its id and nothing else. */
export function goneAttacker(id: string): Combatant {
  return create(CombatantSchema, { id });
}

/** The attack the sheet opens with: the damage's own when its attacker left the fight (`gone`), else the options' or the thrown one. */
function attackFor(req: AttackSheetRequest): FoundAttack | null {
  const gone = req.resume && !req.encounter.combatants.some((c) => c.id === req.attacker.id);
  return gone
    ? { attack: attackOfDamage(req.resume!), option: undefined, gone: { attackerGone: true } }
    : findAttack(req.options, req.key, req.thrown);
}

/** The Extra Attack and bonus-attack numbers: the options' own, with the defaults of a combatant that has no economy. */
function economyOf(
  options: GetTurnOptionsResponse | null | undefined,
  option: AttackOption | undefined,
  attack: Attack,
) {
  const economy = options?.options?.economy;
  return {
    bonusRule: option?.bonusRule,
    bonusAttacksLeft: option?.bonusAttacksLeft,
    beamsLeft: option?.beamsLeft || attack.beams,
    attacksLeft: economy?.attacksLeft ?? 0,
    attacksPerAction: economy?.attacksPerAction ?? 1,
  };
}

/** The held roll the sheet reopens at: its question (Lucky's, or the Bardic Inspiration die's) with the target's name. */
function heldOf(e: Encounter, held: HeldRollOffer | undefined) {
  return { held: held ? { offer: held, targetLabel: labelOf(e, held.targetId) } : undefined };
}

/**
 * The table dice a weapon attack may take (`maneuver_dice` of the options): `own` is true when a player rolls it (not the
 * master); then a weapon attack gets the dice the server listed, an opportunity attack included. A spell attack, a roll
 * of the master and the monk's throw back get none. That an NPC or a creature has none is the server's list.
 */
export function maneuverDiceOf(
  options: GetTurnOptionsResponse | null | undefined,
  attack: Attack,
  own: boolean,
): readonly ManeuverDieOption[] {
  const dice = options?.maneuverDice ?? [];
  return own && attack.kind === AttackKind.WEAPON && attack.key !== THROW_BACK_KEY
    ? dice.filter((d) => d.die)
    : [];
}

/** The counting bonus the sheet shows: the option's own; none for the master's roll or a thrown-back attack. */
function sheetMagicBonus(req: AttackSheetRequest, option: AttackOption | undefined): number {
  return req.master || req.thrown ? 0 : magicBonusOf(option);
}

/** The attack of the chain's familiar is one its warlock gives up: the one place that reads it from the creature. */
function givenUpOf(attacker: Combatant): Pick<AttackSheetData, 'givenUpAttack'> {
  return attacker.creatureAttack === CreatureAttack.REACTION ? { givenUpAttack: true } : {};
}

/** What a commanded creature's attack spends. It has no reaction. */
function orderOf(req: AttackSheetRequest): Pick<AttackSheetData, 'order'> {
  // A held roll has spent nothing yet: only a pending damage is of an attack already paid.
  const reopened = !!req.resume;
  const order = req.asReaction
    ? undefined
    : orderSpendOf(req.encounter, req.attacker, req.master, reopened);
  return order ? { order } : {};
}

/** What the attack sheet is handed, or `null` when the attack is not among the options (nothing to open). */
export function attackSheetData(req: AttackSheetRequest): AttackSheetData | null {
  const found = attackFor(req);
  if (!found) {
    return null;
  }
  const e = req.encounter;
  const magicBonus = sheetMagicBonus(req, found.option);
  return {
    campaignId: req.campaignId,
    encounterId: e.id,
    attackerId: req.attacker.id,
    ...found.gone,
    round: e.round,
    attack: found.attack,
    ...(magicBonus > 0 ? { bonus: magicBonus } : {}),
    targets:
      req.thrown?.targets ??
      req.options?.attackTargets.find((t) => t.attackKey === req.key)?.targets ??
      [],
    diceMode: req.diceMode,
    preference: req.preference,
    state: req.state,
    asReaction: req.asReaction,
    ...givenUpOf(req.attacker),
    ...orderOf(req),
    master: req.master,
    ...(req.catchWindowId ? { catchWindowId: req.catchWindowId } : {}),
    ...(req.useExtraAction ? { useExtraAction: req.useExtraAction } : {}),
    ...(req.legendary ? { legendary: req.legendary } : {}),
    ...economyOf(req.options, found.option, found.attack),
    maneuverDice: maneuverDiceOf(
      req.options,
      found.attack,
      !req.master && isPlayer(req.attacker) && !req.thrown,
    ),
    // The trades of the weapon line, the master's roll as the character included; the monk's throw back has no line.
    ...(req.thrown ? {} : { powerAttacks: tradesOf(found.option) }),
    resume: req.resume
      ? { pending: req.resume, targetLabel: labelOf(e, req.resume.targetId) }
      : undefined,
    ...heldOf(e, req.held),
    onHeld: req.onHeld,
  };
}

/** The sheet's accessible name: an opportunity attack says so; a creature's attack names who attacks, and one given up
 * by the warlock says it is made as a reaction. */
export function attackAriaLabel(
  attack: Attack,
  asReaction: boolean,
  creature?: Combatant,
  givenUp = false,
): string {
  const name = attack.namePt || attack.name;
  if (givenUp) {
    return `Atacar com ${name} como reação${creature ? `: ${creature.label}` : ''}`;
  }
  return asReaction
    ? `Ataque de oportunidade com ${name}`
    : `Atacar com ${name}${creature?.label ? `: ${creature.label}` : ''}`;
}

/** The monk's targets for the throw-back: the ones any weapon attack of the options lists, once each (a spell attack lists its caster, a weapon never). */
function throwBackTargets(options: GetTurnOptionsResponse | null | undefined): TargetInReach[] {
  const seen = new Map<string, TargetInReach>();
  const spellKeys = new Set(
    (options?.options?.attacks ?? [])
      .filter((a) => a.attack?.kind === AttackKind.SPELL)
      .map((a) => a.attack?.key),
  );
  for (const list of options?.attackTargets ?? []) {
    if (spellKeys.has(list.attackKey)) {
      continue;
    }
    for (const t of list.targets) {
      if (!seen.has(t.combatantId)) {
        seen.set(t.combatantId, t);
      }
    }
  }
  return [...seen.values()];
}

/**
 * "Devolver (1 de chi)": the ranged attack with the missile the monk caught, part of the same reaction. The server
 * builds the attack from the missile (its dice, Dex, proficiency, 20/60 ft) and ignores the key; the sheet shows what
 * the prompt says. The targets are the ones any of the monk's attacks lists, with the reach re-measured at the long
 * range. `null` when the window is not a throw-back.
 */
export function throwBackAttack(
  window: ReactionWindow | undefined,
  options: GetTurnOptionsResponse | null | undefined,
): ThrownAttack | null {
  const prompt = window?.prompt.case === 'deflectThrow' ? window.prompt.value : null;
  if (!prompt) {
    return null;
  }
  const name = prompt.missileNamePt || 'Projétil';
  const attack = create(AttackSchema, {
    key: THROW_BACK_KEY,
    name,
    namePt: name,
    attackBonus: prompt.attackBonus,
    kind: AttackKind.WEAPON,
    rangeFt: prompt.normalRangeFt,
    longRangeFt: prompt.longRangeFt,
  });
  return { attack, targets: throwBackTargets(options) };
}
