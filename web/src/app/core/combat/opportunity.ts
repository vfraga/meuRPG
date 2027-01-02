import {
  type Combatant,
  CombatantKind,
  type Encounter,
  HeldRollKind,
  JumpKind,
  type OpportunityOffer,
  ReactionRollKind,
} from '../../../gen/meurpg/play/v1/combat_pb';
import { type Attack, AttackKind } from '../../../gen/meurpg/rules/v1/rules_pb';
import type { GetTurnOptionsResponse } from '../../../gen/meurpg/play/v1/combat_pb';
import { joinDots, tight, upFirst } from '../format/text';
import { article } from './combat-log';
import { attackName, attackTitle, damageText, takesWholeAction } from './combat-options';
import { listNames } from './joint-turn';
import { ofThe } from './move-plan';
import { holdingWindows } from './reactions';
import { turnHolder } from './turn-stand';

/**
 * Opportunity attacks on screen (MR-034, RN-21, E9-13): what the server's
 * `Encounter.opportunity_offers` say, in words. The server detects the exit
 * from a reach, makes the offer and decides who may answer; the browser reads
 * the list it was sent (a player gets only the offers on their own character or
 * that they answer, and never a reactor they do not see) and never works out
 * who provokes whom. Pure functions, tested without a DOM.
 */

/** The offers the caller answers: the reactor's controller, and the master for all. */
export function offersToAnswer(e: Encounter): OpportunityOffer[] {
  return e.opportunityOffers.filter((o) => o.forYou);
}

/** Whether the one who would react is the player's own character, not one of their creatures (`own`: their combatant). */
export function reactorIsOwn(own: Combatant | null, offer: OpportunityOffer): boolean {
  return !own || own.id === offer.reactorId;
}

/** The offers that hold a combatant's turn: it moved, and each is not answered yet. */
export function offersOn(e: Encounter, moverId: string): OpportunityOffer[] {
  return e.opportunityOffers.filter((o) => o.moverId === moverId);
}

/** The offers that hold a player's turn: the server makes the whole turn group of the same
 * player wait (their character and their creatures that act in it), not only the one who moved. A commanded creature
 * goes with its owner (`turnHolder`). */
export function offersHolding(e: Encounter, ownId: string): OpportunityOffer[] {
  const group = new Set([
    ownId,
    ...e.turnGroupIds.filter((id) =>
      e.combatants.some((c) => c.id === id && (c.mine || c.controlledByMe)),
    ),
  ]);
  return e.opportunityOffers.filter((o) => {
    const mover = combatant(e, o.moverId);
    return group.has(mover ? turnHolder(e, mover).id : o.moverId);
  });
}

function combatant(e: Encounter, id: string): Combatant | undefined {
  return id ? e.combatants.find((c) => c.id === id) : undefined;
}

/** Whether the reactor is the master's (an NPC, not a player's character or its creature). */
export function reactorIsMasters(e: Encounter, offer: OpportunityOffer): boolean {
  const reactor = combatant(e, offer.reactorId);
  return !reactor || reactor.kind === CombatantKind.NPC;
}

/** Whether the offer's attack was rolled and waits, on the reactor's own question or on a window of its roll:
 * the server refuses to pass such an offer, so no clock may count down on it. */
export function attackWaits(e: Encounter, offer: OpportunityOffer): boolean {
  const held = combatant(e, offer.reactorId)?.heldRollOffer;
  if (held?.kind === HeldRollKind.WEAPON_ATTACK && held.targetId === offer.moverId) {
    return true;
  }
  return rolledOnWindow(e, offer);
}

/** Whether the offer's attack was rolled and waits on a window of its roll: the one who attacks has acted. */
export function rolledOnWindow(e: Encounter, offer: OpportunityOffer): boolean {
  return holdingWindows(e).some(
    (w) =>
      w.trigger?.actorId === offer.reactorId &&
      w.trigger.targetId === offer.moverId &&
      w.trigger.rollKind === ReactionRollKind.ATTACK,
  );
}

/** Whose movement the offers wait on: the reader's own, or, when a commanded creature walked, that creature's by name. */
function movedText(e: Encounter, offers: readonly OpportunityOffer[]): string {
  const creature = offers.every((o) => combatant(e, o.moverId)?.actsOnOwnerBonus);
  return creature
    ? `O movimento ${ofThe([offers[0]!.moverLabel])} já valeu`
    : 'Seu movimento já valeu';
}

/** What the waiting mover reads: the title (a live region) and the line under it.
 * A reactor they do not see is not named: "Esperando o mestre". */
export function waitingText(
  e: Encounter,
  offers: readonly OpportunityOffer[],
): { title: string; detail: string } | null {
  if (offers.length === 0) {
    return null;
  }
  const seen = offers.filter((o) => o.reactorId !== '');
  const unseen = offers.length - seen.length;
  const moved = movedText(e, offers);
  const trail = `${moved}; a sua vez continua quando responderem.`;
  if (seen.length === 0) {
    return {
      title: 'Esperando o mestre',
      detail: `${moved}; a sua vez continua quando ele responder.`,
    };
  }
  const masters = seen.filter((o) => reactorIsMasters(e, o));
  const players = seen.filter((o) => !reactorIsMasters(e, o));
  const who = [
    ...(masters.length > 0 || unseen > 0 ? ['do mestre'] : []),
    ...players.map((o) => `do jogador de ${o.reactorLabel}`),
  ];
  const names = listNames(masters.map((o) => `${article(o.reactorLabel)} ${o.reactorLabel}`));
  const detail =
    masters.length > 0
      ? `${upFirst(names)} ${masters.length === 1 ? 'pode fazer um ataque' : 'podem fazer ataques'} de oportunidade. ${trail}`
      : trail;
  return { title: `Esperando a reação ${listNames(who)}`, detail };
}

/** The player's question: "O Goblin 2 está saindo do seu alcance. Ataque de oportunidade?"; when the one who would react is one of
 * their creatures, it is named ("…do alcance do Lobo atroz 1"), never "seu". */
export function playerQuestion(offer: OpportunityOffer, reactorIsCharacter = true): string {
  return `${leavingReachText(offer, reactorIsCharacter)} Ataque de oportunidade?`;
}

/** The first sentence of that question: "O Goblin 2 está saindo do seu alcance." */
export function leavingReachText(offer: OpportunityOffer, reactorIsCharacter = true): string {
  const reach = reactorIsCharacter ? 'seu alcance' : `alcance ${ofThe([offer.reactorLabel])}`;
  return `${upFirst(`${article(offer.moverLabel)} ${offer.moverLabel}`)} está saindo do ${reach}.`;
}

/** What the answer spends: "Gasta a sua reação." or "Gasta a reação do Lobo atroz 1.". */
export function spendText(offer: OpportunityOffer, reactorIsCharacter = true): string {
  const cost = reactorIsCharacter
    ? 'Gasta a sua reação: ela só volta no começo do seu próximo turno.'
    : `Gasta a reação ${ofThe([offer.reactorLabel])}: ela só volta no começo do próximo turno ${ofThe([offer.reactorLabel])}.`;
  // The master offered it by hand (a combat without a map): nobody has a square, so the prompt says who judged the reach.
  if (!offer.byHand) {
    return cost;
  }
  const he = article(offer.moverLabel) === 'a' ? 'ela' : 'ele';
  return `${cost} O mestre disse que ${he} saiu do ${reactorIsCharacter ? 'seu alcance' : `alcance ${ofThe([offer.reactorLabel])}`}.`;
}

/** The master's: "O Toren saiu do alcance do Goblin 2.", or "O Toren saltou para fora do alcance do Goblin 2." when the mover
 * left it by a long jump. */
export function masterNews(offer: OpportunityOffer): string {
  const who = upFirst(`${article(offer.moverLabel)} ${offer.moverLabel}`);
  return offer.jump === JumpKind.LONG
    ? `${who} saltou para fora do alcance ${ofThe([offer.reactorLabel])}.`
    : `${who} saiu do alcance ${ofThe([offer.reactorLabel])}.`;
}

/** "Goblin 2 ataca o Toren?" */
export function masterAsk(offer: OpportunityOffer): string {
  return `${offer.reactorLabel} ataca ${article(offer.moverLabel)} ${offer.moverLabel}?`;
}

/** An attack of the offer, with what the sheet knows of it. */
export interface ReactorAttack {
  readonly key: string;
  readonly name: string;
  /** "Cimitarra +4 · 1d6 + 2 cortante". */
  readonly detail: string;
  readonly attack: Attack | null;
}

/** The offer's attacks with their numbers, from the reactor's options (its own
 * `GetTurnOptions`: the player's, or the master's read of an NPC). An attack the
 * options do not list is still offered by name. */
export function reactorAttacks(
  offer: OpportunityOffer,
  attacks: readonly Attack[],
): ReactorAttack[] {
  return offer.attacks.map((a) => {
    const attack = attacks.find((x) => x.key === a.key) ?? null;
    return {
      key: a.key,
      name: a.namePt || a.key,
      detail: attack ? tight(joinDots([attackTitle(attack), damageText(attack)])) : a.namePt,
      attack,
    };
  });
}

/** "Atacar com Espada longa". */
export function attackLabel(a: ReactorAttack): string {
  return `Atacar com ${a.attack ? attackName(a.attack) : a.name}`;
}

/** The reach of a melee attack that says none, in feet. */
const MELEE_REACH_FT = 5;

/** The melee weapon attacks a player can make off turn as an opportunity attack: the ones with a target the server
 * says is within the weapon's reach (`tooFar`: 10 ft for a glaive or a whip, not only 5). A thrown weapon (it has a
 * long range) reaches only its melee reach (5 ft, or the `reachFt` a weapon rule gives it), whatever range it has
 * when thrown. */
export function reachingAttacks(opts: GetTurnOptionsResponse): { key: string; name: string }[] {
  return (opts.options?.attacks ?? []).flatMap((a) => {
    const atk = a.attack;
    if (
      !atk ||
      atk.kind !== AttackKind.WEAPON ||
      takesWholeAction(atk) ||
      atk.saveDc !== 0 ||
      !atk.melee
    ) {
      return [];
    }
    const inReach = opts.attackTargets
      .find((t) => t.attackKey === atk.key)
      ?.targets.some(
        (t) =>
          t.distanceFt !== undefined &&
          !t.tooFar &&
          (atk.longRangeFt === 0 || t.distanceFt <= Math.max(MELEE_REACH_FT, atk.reachFt)),
      );
    return inReach ? [{ key: atk.key, name: atk.namePt || atk.name }] : [];
  });
}
