import type { WritableSignal } from '@angular/core';

import type { SpellDetails } from '../../../../../gen/meurpg/rules/v1/rules_pb';
import {
  type Encounter,
  type PendingDamage,
  PendingDamageStatus,
  type ReactionWindow,
  type ReadiedAction,
  ReadiedKind,
  ReadiedStatus,
} from '../../../../../gen/meurpg/play/v1/combat_pb';
import { openPendingDamages } from '../../../../core/combat/attack-flow';
import type { CombatClient } from '../../../../core/combat/combat-client';
import { readiedAim } from '../../../../core/combat/readied-aim';
import { releaseComplete, releaseStart } from '../../../../core/combat/readied-release';
import type { GoneView } from '../../../../core/combat/release-text';
import { heldOfferOf } from '../../../../core/held-rolls/held-roll-offer';
import { heldWaitText } from './reaction-queue-text';
import type { MasterReleasePicked } from './master-release-picked';

// What a step of the master reads from the server for itself (#938).

/** Which release the reads are of. */
export interface ReleaseOf {
  readonly api: Pick<CombatClient, 'moves'>;
  readonly campaignId: string;
  readonly encounterId: string;
  readonly reactorId: string;
}

/** The damages the release left to roll: the readier's, of the held action, not the ones owed before the use was sent. */
export async function damagesLeft(
  of: ReleaseOf,
  actionKey: string,
  owedBefore: readonly string[],
): Promise<readonly PendingDamage[]> {
  const res = await of.api.moves.turnOptions(of.campaignId, of.encounterId, of.reactorId);
  return openPendingDamages(res.pendingDamages).filter(
    (p) =>
      p.status !== PendingDamageStatus.ROLLED &&
      p.attackerId === of.reactorId &&
      p.attackKey === actionKey &&
      !owedBefore.includes(p.id),
  );
}

/** What the master reads of an action that was used and left nothing this screen can show: a miss, a pool, a countered spell, or
 * a hit whose damage the player still rolls. */
export function usedText(reactor: string): string {
  return `A ação preparada de ${reactor} foi usada. O resultado está no registro do combate.`;
}

/** What the master reads while the roll waits for other reactions. */
export function othersText(reactor: string): string {
  return `A jogada de ${reactor} espera as reações de outros. Assim que responderem, ela acontece.`;
}

/** Whether the readied action was used: the reaction is spent and its row no longer waits. */
export function wasUsed(encounter: Encounter, reactorId: string, readiedId: string): boolean {
  const reactor = encounter.combatants.find((c) => c.id === reactorId);
  return !!reactor?.reactionUsed && reactor.readied?.id !== readiedId;
}

/** Whether the log has the pass of the readied action ("Deixar passar"); `false` when it cannot be read. */
export async function passWasLogged(
  api: Pick<CombatClient, 'turn'>,
  campaignId: string,
  encounterId: string,
  readiedId: string,
): Promise<boolean> {
  try {
    const res = await api.turn.log(campaignId, encounterId);
    return res.rounds
      .flatMap((r) => r.entries)
      .some(
        (e) =>
          e.readiedFired?.readiedId === readiedId &&
          e.readiedFired.status === ReadiedStatus.IGNORED,
      );
  } catch {
    return false;
  }
}

/** The ids of the damages owed now for the held action; `null` when they cannot be read. */
export async function damageIdsNow(
  of: ReleaseOf,
  actionKey: string,
): Promise<readonly string[] | null> {
  try {
    return (await damagesLeft(of, actionKey, [])).map((p) => p.id);
  } catch {
    return null;
  }
}

/** The readier's turn options read again, with what they say of the held action. */
export async function pickedWithOptions(
  of: ReleaseOf,
  picked: MasterReleasePicked,
  encounter: Encounter,
): Promise<MasterReleasePicked> {
  const options = await of.api.moves.turnOptions(of.campaignId, of.encounterId, of.reactorId);
  const aim = readiedAim(options, picked.readied, encounter, of.reactorId, true);
  return {
    ...picked,
    options,
    plan: aim.plan,
    pick: aim.plan ? releaseStart(aim.plan, picked.readied.targetCombatantId) : picked.pick,
    target: picked.target ?? aim.chosen,
  };
}

/** Whether the held spell's details say what it rolls: a move, a spell on the map and the darts need none. */
export function needsDetails({ readied, plan }: MasterReleasePicked): boolean {
  return readied.kind === ReadiedKind.SPELL && !!plan && !plan.onMap && plan.rule.kind !== 'darts';
}

/**
 * "Tentar de novo": reads what did not load, keeping each part as it arrives. `failed`: it still did not; `pick`: there is a pick to
 * make, so the row takes over; `read`: nothing of the lists is missing.
 */
export async function readAgain(r: {
  readonly of: ReleaseOf;
  readonly chosen: WritableSignal<MasterReleasePicked>;
  readonly unread: WritableSignal<'options' | 'spell' | null>;
  readonly combat: Encounter;
  readonly details: (actionKey: string) => Promise<SpellDetails | null>;
}): Promise<'failed' | 'pick' | 'read'> {
  let picked = r.chosen();
  if (r.unread() === 'options') {
    picked = await pickedWithOptions(r.of, picked, r.combat);
    // Kept even if the details then fail: the next try and "Rolar no app" start from what was read.
    r.chosen.set(picked);
  }
  if (needsDetails(picked)) {
    r.unread.set('spell');
    picked = { ...picked, details: await r.details(picked.readied.actionKey) };
    if (!picked.details) {
      return 'failed';
    }
  }
  r.chosen.set(picked);
  return picked.plan && !releaseComplete(picked.plan, picked.pick) ? 'pick' : 'read';
}

/**
 * What a roll that waits is waiting for, as the combat has it: the roller's question (`held`, its words), others (the window takes
 * no answer), nothing because the server dropped it (`back`: the window takes an answer again), or `gone` with its window.
 * `takesAnswer` says whether the listed window does: the server says `answer_now` to the master only, so a player's screen
 * reads it from the combat having nothing else to wait for.
 */
export function waitingNow(
  encounter: Encounter,
  window: ReactionWindow,
  readied: ReadiedAction,
  takesAnswer: (open: ReactionWindow) => boolean = (open) => open.answerNow,
): 'gone' | 'back' | 'others' | { readonly held: string } {
  const reactor = encounter.combatants.find((c) => c.id === window.reactorId);
  const offer = reactor ? heldOfferOf(reactor) : undefined;
  const mine =
    !!offer &&
    (offer.attackKey ? offer.attackKey === readied.actionKey : readied.kind === ReadiedKind.SPELL);
  if (offer && mine) {
    return { held: heldWaitText(offer) };
  }
  const open = encounter.reactionWindows.find((w) => w.id === window.id);
  if (!open) {
    return 'gone';
  }
  return takesAnswer(open) ? 'back' : 'others';
}

/** A window that went away, in one sentence. */
export function goneSentence(view: GoneView | null, spell: boolean): string {
  if (!view) {
    return '';
  }
  // The words of a spell or a move that did not happen do not fit a weapon: the sentence stops at "A janela fechou.".
  const rest = !spell && view.lead === 'A janela fechou.' ? '' : view.rest;
  return rest ? `${view.lead} ${rest}` : view.lead;
}
