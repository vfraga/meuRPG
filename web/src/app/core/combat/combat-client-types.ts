import type { DamageFigureKind } from '../../../gen/meurpg/rules/v1/rules_pb';
import type { MasterRule } from '../../../gen/meurpg/play/v1/rule_warning_pb';
import {
  type AttackRoll,
  type ConcentrationSaveResult,
  type ReactionResult as GenReactionResult,
  type DeathSave,
  type DiceRoll,
  type Encounter,
  EncounterMode,
  type HeldRollOffer,
  type PendingDamage,
  type SpellCast,
} from '../../../gen/meurpg/play/v1/combat_pb';
import { type RollMode } from '../../../gen/meurpg/play/v1/combat_rolls_pb';
import type { Square } from './combat-grid';
import type { WallChoice } from './spell-wall';

/** Who joins a combat: a character, how many copies (NPCs) and whether the
 * copies start hidden (unset: the server's default, hidden for an NPC). */
export interface JoinSpec {
  readonly characterId: string;
  readonly count?: number;
  readonly hidden?: boolean;
}

/** One creature of the bestiary, with how many come and the base name (empty: the creature's Portuguese name). */
export interface MonsterGroupSpec {
  readonly creatureKey: string;
  readonly count: number;
  readonly name?: string;
  /** Whether this kind starts hidden; left out, it takes `monstersHidden`. Only a start reads it. */
  readonly hidden?: boolean;
}

/** The hit points of monsters: the creature's average, or each one rolls its dice (RN-29). */
export type MonsterHp = 'average' | 'rolled';

/** What a start brings besides the party: the monsters of a saved encounter ("Começar este combate", MR-043) and the
 * battle point it was started from. Hit points apply to every group; `monstersHidden` to the groups that say nothing. */
export interface StartExtras {
  readonly monsters?: readonly MonsterGroupSpec[];
  readonly monsterHp?: MonsterHp;
  readonly monstersHidden?: boolean;
  /** A BATTLE point of the campaign the combat starts from (never with the combat without a map). */
  readonly mapPointId?: string;
  /** "Com mapa" or "Sem mapa (teatro da mente)" (RN-25). Left out, the server reads the table's "combate com mapa" rule
   * (RN-24); THEATRE sends no map point, and the monsters have no squares. */
  readonly mode?: EncounterMode;
}

/** What `AddMonsters` answers: the combat and the ids of the new combatants, in the order of their names. */
export interface AddMonstersResult {
  readonly encounter: Encounter;
  readonly combatantIds: readonly string[];
}

/** How a combatant's d20 comes (`SubmitInitiative`): the app rolls it, or a
 * face typed from a physical die. */
export type InitiativeRoll = { readonly inApp: true } | { readonly face: number };

/** A table die added to the initiative: its key, and its face when the dice are physical. */
export interface InitiativeManeuver {
  readonly key: string;
  readonly face?: number;
}

/** How a d20 of an attack comes: the app rolls it, or a typed face. */
export type AttackDie = InitiativeRoll;

/** Two physical d20 (advantage or disadvantage), in the order they were rolled. */
export interface PairDie {
  readonly faces: readonly number[];
}

/** The physical d20 of each attack roll (ray) of a spell with several: one face, or the two of advantage or
 * disadvantage, for each ray, in the order of the targets and of the rays each takes. */
export interface RayDie {
  readonly rays: readonly (readonly number[])[];
  /** The duplicates' d20 of each ray (`RayRoll.duplicate_d20_face`), aligned with `rays`, 0 for one that meets none. */
  readonly duplicates?: readonly number[];
}

/** How the d20 of a death save comes: as an attack's, or the two faces typed with advantage or disadvantage. */
export type DeathSaveDie = AttackDie | PairDie;

/** The mode a d20 is rolled with when it is not the server's suggestion: the reason, and the answered request that allows a better one. */
export interface ModeChoice {
  readonly mode: RollMode;
  readonly reason: string;
  readonly requestId?: string;
}

import type { TypedEntry } from './typed-fields';

/** What the player marked in the damage sheet: the extras with Divine Smite's slot, and the sums typed for physical dice. */
export interface DamageChoice {
  /** The whole choice of extras (even none); absent leaves the server's marks. */
  readonly extras?: readonly {
    readonly key: string;
    readonly slotLevel: number;
    readonly pact: boolean;
  }[];
  /** Each sum under one damage type or one part, never both (`TypedPart`). */
  readonly typedParts?: readonly TypedEntry[];
}

/** How the damage comes: the app rolls it, or the sum of the physical dice
 * (without the modifier; the server adds it). */
export type DamageDie = { readonly inApp: true } | { readonly sum: number };
/** How the pool of Sono or Leque Cromático comes: rolled by the server, or the sum of the physical dice. */
export type PoolDie = { readonly inApp: true } | { readonly poolSum: number };

/** What an attack answers: the combat, the roll and the damage it opened. */
export interface AttackResult {
  readonly encounter: Encounter;
  readonly roll: AttackRoll;
  readonly pending: PendingDamage | undefined;
  /** The roll waits for a question (the halfling's Lucky about a 1, which comes first, or the attacker's Bardic
   * Inspiration die): the d20 is rolled and the result is held until the player answers (`AnswerHeldRoll`). `roll`
   * then carries only the d20, with no outcome. */
  readonly held?: HeldRollOffer;
}

/** What a move answers: the combat, and whether it stopped short or provoked. */
export interface MoveResult {
  readonly encounter: Encounter;
  readonly stoppedEarly: boolean;
  /** The move stopped before a locked door (RN-26): the page says "A porta está trancada." */
  readonly lockedDoor: boolean;
  readonly provoked: boolean;
}

/** What "Gastar movimento" answers: the combat, and what the combatant has left (tenths of a foot). */
export interface SpendResult {
  readonly encounter: Encounter;
  readonly movementLeftDft: number;
}

/** What a damage call answers: the combat and the damage as it is now. For an
 * area spell's one roll, `cast` has the other damages of the same cast that
 * the roll settled too. */
export interface DamageResult {
  readonly encounter: Encounter;
  readonly pending: PendingDamage;
  readonly cast: readonly PendingDamage[];
}

/** The slot a spell is cast with (`SpellSlot`); `null` for a cantrip. */
export interface SlotRef {
  readonly level: number;
  readonly pact: boolean;
  /** The resource of an innate spell's uses a day, when the spell is cast with one of them and not with a slot. */
  readonly resource?: string;
}

export type { MetamagicSpec } from '../resources/metamagic';

/** One target of a cast; `darts` is Magic Missile's, 0 for any other spell. */
export interface CastTarget {
  readonly combatantId: string;
  readonly darts: number;
  /** The player marks the target as beyond the spell's reach, where no map says how far it is (#1475). */
  readonly beyondReach?: boolean;
}

/** What a cast answers: the combat and what the spell did. */
export interface CastResult {
  readonly encounter: Encounter;
  readonly cast: SpellCast;
  /** A summoning spell: the combatants that joined the combat, in the order of the creatures chosen. */
  readonly summoned: readonly string[];
  /** An area placed on the map: where it landed and the squares it covers, as the caller knows the map. */
  readonly area: { readonly origin: Square | null; readonly squares: readonly Square[] } | null;
  /** The hidden creatures the area hit: the master's only (empty for a player). */
  readonly hiddenHits: readonly string[];
  /** The question the cast opened for the master ("Perguntar a cada vez"): the master's only. */
  readonly pendingRevealId: string;
}

/** Where an area spell is placed: a point for a sphere or a cylinder, a direction for a cone, a line or a cube. */
export type AreaChoice =
  | { readonly origin: Square }
  | { readonly direction: { readonly dx: number; readonly dy: number } };

/** What else a cast may carry: the placed area, and the master's choice on the hidden creatures it hits. */
export interface CastExtras {
  /** The rules the master confirmed after a warning (`MasterRuleWarning`). */
  readonly confirmedRules?: readonly MasterRule[];
  readonly area?: AreaChoice | null;
  /** A spell that lays a wall (Wall of Fire): its shape, direction, length and burning side. */
  readonly wall?: WallChoice | null;
  /** The master only: whether the hidden creatures the area hits appear to the players. */
  readonly revealHidden?: boolean;
  /** Aprimorar Habilidade only: the ability it is cast for ("str" to "cha"). */
  readonly abilityKey?: string;
  /** Cegueira/Surdez only: `condition:blinded` or `condition:deafened`. */
  readonly conditionKey?: string;
  /** Sculpt Spells: the creatures of the area the caster spares. */
  readonly sculptedIds?: readonly string[];
  /** A teleport spell on a map with a grid (Passo Nebuloso): the square the caster lands on. */
  readonly destination?: { readonly col: number; readonly row: number };
  /** The cast options of the character's table features that were ticked (`SpellOptionChoice`). */
  readonly spellOptions?: readonly { readonly key: string; readonly damageTypeKey: string }[];
  /** A granted spell: the source of the grant it is cast through (`SpellGrantOption.source_key`). */
  readonly grantedBy?: string;
  /** The caster spends the master's Inspiração on the spell attack's d20 (`CastSpellRequest.spend_favor`); no `rollMode` goes with it. */
  readonly spendFavor?: boolean;
  /** The duplicates' d20 typed with a single spell attack's (`CastSpellRequest.duplicate_d20_face`). */
  readonly duplicateD20Face?: number;
  /** A spell cast on a weapon (Magic Weapon): the bearer's weapon that takes it. */
  readonly weaponKey?: string;
}

/** What a summoning spell brings (`SummonChoice`): the option, a content key per creature and, optionally, a name each. */
export interface SummonRequest {
  readonly option: number;
  readonly creatureKeys: readonly string[];
  readonly names?: readonly string[];
}

/** What an initiative answers: the combat, and the question when the d20 was kept for one (the halfling's Lucky about a 1, a Bardic
 * Inspiration die the character holds); the initiative stays unset until it is answered. */
export interface InitiativeResult {
  readonly encounter: Encounter;
  readonly held: HeldRollOffer | undefined;
}

/** What a death save answers: the combat and the save, or, when the d20 was kept for a question (the halfling's Lucky about a
 * 1, a Bardic Inspiration die), the question and no save yet. */
export interface DeathSaveResult {
  readonly encounter: Encounter;
  readonly save: DeathSave | undefined;
  readonly held: HeldRollOffer | undefined;
}

/** What a standard or feature action answers: the combat, the roll of an
 * action that rolls (Retomar o Fôlego) and the hit points it healed. */
export interface ActionResult {
  readonly encounter: Encounter;
  readonly roll: DiceRoll | undefined;
  readonly healed: number | undefined;
  /** A table feature's action: the points it spent and the temporary hit points the target gained. */
  readonly spent: number | undefined;
  readonly tempHpGained: number | undefined;
}

/** What the master changes in "Condições…": the new set of conditions (unset
 * leaves them) and whether the concentration ends. */
export interface ConditionChange {
  readonly keys?: readonly string[];
  readonly endConcentration?: boolean;
}

/** How a window is answered (`AnswerReaction`): "Usar ..." with what it needs, or "Deixar passar". */
export interface ReactionAnswer {
  readonly use: boolean;
  /** The slot of a spell reaction (`pact` for the pact slot). */
  readonly slot?: SlotRef;
  /** Hellish Rebuke paid with the Infernal Legacy. */
  readonly useRacial?: boolean;
  /** Feather Fall: the falling creatures to save. */
  readonly creatureIds?: readonly string[];
  /** A readied spell: the targets with their darts, as a cast names them (`targets`); not with `creatureIds`. */
  readonly targets?: readonly CastTarget[];
  /** The die the answer needs, when it needs one: the app rolls it, or the face typed from a physical die. */
  readonly die?:
    | { readonly inApp: true }
    | { readonly typed: number }
    /** A readied release's d20 pair (advantage or disadvantage), in the order they were rolled (`d20_faces`). */
    | { readonly d20Faces: readonly number[] }
    /** A readied pool spell's sum of physical dice (`pool_sum`). */
    | { readonly poolSum: number }
    /** A readied spell with several attack rolls typed from physical dice: the d20 or the pair of each ray (`ray_rolls`). */
    | RayDie;
  /** A readied attack released with physical dice: the faces of the dice an effect adds to the roll (Bênção, Perdição). */
  readonly extraDieFaces?: readonly number[];
  /** A readied attack or spell of one attack roll, physical dice: the duplicates' d20 (`duplicate_d20_face`). */
  readonly duplicateD20Face?: number;
  /** A maneuver reduction: the option of the prompt the player uses. */
  readonly maneuverKey?: string;
  /** The rules the master confirmed after a warning. */
  readonly confirmedRules?: readonly MasterRule[];
}

/** The answer to a Legendary Resistance window: the creatures whose failed save becomes a success (none: leave them as rolled). */
export interface LegendaryResistanceAnswer {
  readonly creatureIds: readonly string[];
}

/** What `AnswerReaction` answers: the combat and what the answer did. */
export interface AnswerResult {
  readonly encounter: Encounter;
  readonly result: GenReactionResult | undefined;
  /** The question the d20 of a Counterspell's check waits on (the halfling's Lucky about a 1, a Bardic Inspiration die): the
   * window stays open and nothing is spent until it is answered. */
  readonly held: HeldRollOffer | undefined;
  /** What the release of a readied action rolled (#938): the attack roll and the damage it opened, or the cast. Unset for any other answer. */
  readonly attackRoll: AttackRoll | undefined;
  readonly pendingDamage: PendingDamage | undefined;
  readonly cast: SpellCast | undefined;
}

/** What an effect changes in an attack roll: the faces of the d4 it adds from physical dice, and the extra action it gives. */
export interface AttackEffects {
  /** The master's damage figure of a stat block's attack (#1034). */
  readonly figure?: DamageFigureKind;
  readonly confirmedRules?: readonly MasterRule[];
  readonly extraDieFaces?: readonly number[];
  /** The duplicates' d20 typed from a physical die (`RollAttackRequest.duplicate_d20_face`). */
  readonly duplicateD20Face?: number;
  readonly useExtraAction?: boolean;
  /** The weapon-attack table die ticked (`RollAttackRequest.maneuver_key`); empty for none. */
  readonly maneuverKey?: string;
  /** The power attack trade ticked (`RollAttackRequest.power_attack_key`, one of the weapon line's `power_attacks`); empty for none. */
  readonly powerAttackKey?: string;
  /** The master only: the key of the legendary option of kind "attack" the attack is made with (`LegendaryOption.key`). */
  readonly legendaryOption?: string;
  /** The roller spends the master's Inspiração on this d20 (`RollAttackRequest.spend_favor`); then no `rollMode` goes with it. */
  readonly spendFavor?: boolean;
}

/** How a concentration window is settled: the d20 in the app, a typed face, "Deixar o mestre rolar por mim", or the
 * master keeping the concentration. */
export type ConcentrationAnswer =
  | {
      readonly kind: 'app';
      readonly maneuverKey?: string;
      /** The master's choice: if the save fails, Legendary Resistance turns it into a success. */
      readonly useLegendaryResistance?: boolean;
      /** The player spends the master's Inspiração on this save (`spend_favor`). */
      readonly spendFavor?: boolean;
    }
  | {
      readonly kind: 'typed';
      readonly face: number;
      /** The second d20, when the save has advantage or disadvantage. */
      readonly second?: number;
      readonly extra?: readonly number[];
      /** A table die added to the roll: its face is the last of `extra`. */
      readonly maneuverKey?: string;
      readonly useLegendaryResistance?: boolean;
      readonly spendFavor?: boolean;
    }
  | { readonly kind: 'hand' }
  | { readonly kind: 'keep' };

/** What `ResolveConcentrationSave` answers: the combat and the save (unset when handed to the master or kept). */
export interface ConcentrationOutcome {
  readonly encounter: Encounter;
  readonly result: ConcentrationSaveResult | undefined;
  /** The d20 was rolled and kept and the save waits for a question (the halfling's Lucky about a 1, which comes first,
   * or the Bardic Inspiration die): the player decides before the result is told (`AnswerHeldRoll`). */
  readonly held?: HeldRollOffer;
}

/** One adjustment of an NPC's hit points ("Dano/Cura"): at most one of the
 * three, and, apart or together, new temporary hit points. */
export interface HpAdjust {
  readonly change?: { readonly kind: 'damage' | 'heal' | 'exact'; readonly value: number };
  readonly temporary?: number;
}

/**
 * Thin wrapper around the generated `CombatService` client (MR-013), in the
 * same shape as `MapsClient`. `providedIn: 'root'`, and only lazy code
 * imports it, so the generated combat code stays out of the initial bundle.
 * Every write sends an idempotency key made for that call: a double tap
 * never runs twice, and a call the app repeats on purpose is a new action.
 * Callers map errors to Portuguese with `combat-errors.ts`.
 */

/** A jump spent without a map (`SpendMovement`): its length or height, the running start the player says, the landing. */
export interface SpendJump {
  readonly kind: 'long' | 'high';
  readonly dft: number;
  readonly runningStart: boolean;
  readonly landingDifficult: boolean;
}
