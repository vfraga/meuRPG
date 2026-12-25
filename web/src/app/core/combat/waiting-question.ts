import {
  type Encounter,
  EncounterStatus,
  type ReactionWindow,
} from '../../../gen/meurpg/play/v1/combat_pb';
import type { ContestView } from '../../../gen/meurpg/play/v1/contest_types_pb';
import { abilityName } from '../effects/ability-choice';
import { effectSaveTitle } from '../effects/effects';
import { zoneCasterLabel } from '../effects/zone-save';
import { releaseWaits } from './cast-wait';
import { playerLabels, ownCombatant } from './combat-view';
import { firstContestAsk } from './contest-ask';
import {
  defenderAsk,
  defenderTitle,
  named,
  sheetTitleWith,
  shoveChoiceWords,
  whoIs,
} from './contest-view';
import { leavingReachText, offersToAnswer, reactorIsOwn } from './opportunity';
import { featureWindowView, isFeatureWindow } from './reaction-feature';
import { MANEUVER_ASK, THROW_ASK } from './reaction-prompts';
import { REACTION_NAMES } from './reaction-view';
import { isReadiedWindow, readiedOfWindow, readiedPrompt } from './reaction-readied';
import { contestWindows, promptView, sheetWindow } from './reactions';

/**
 * The question of the running fight that waits for this player, as the character sheet says it while they read it: the title
 * of the sheet the live session would open and one line, never a damage, a DC or a time. Pure, tested without a DOM.
 */
export interface WaitingQuestion {
  readonly icon: string;
  readonly title: string;
  readonly line: string;
}

/** The window whose sheet the session opens by itself, or else the first opportunity offer the caller answers. */
export function waitingQuestion(e: Encounter | null): WaitingQuestion | null {
  if (e?.status !== EncounterStatus.ACTIVE) {
    return null;
  }
  const window = sheetWindow(e);
  if (window && releaseWaits(e, window)) {
    return null; // Already answered: the release waits for somebody else, and the session opens no sheet for it.
  }
  return window ? ofWindow(e, window) : ofOffer(e);
}

function ofWindow(e: Encounter, w: ReactionWindow): WaitingQuestion | null {
  if (w.prompt.case === 'effectSave') {
    const p = w.prompt.value;
    return {
      icon: 'wb_twilight',
      title: effectSaveTitle(p, zoneCasterLabel(e, p.zoneId)),
      line: `Teste de resistência de ${abilityName(p.ability, p.abilityNamePt)}`,
    };
  }
  // The second step of Deflect Missiles has no prompt view: its sheet is titled by the reaction and asks to throw back.
  if (w.prompt.case === 'deflectThrow') {
    return { icon: 'swap_calls', title: REACTION_NAMES.deflectMissiles, line: THROW_ASK };
  }
  if (isFeatureWindow(w)) {
    const view = featureWindowView(w, e.round);
    return { icon: 'auto_awesome', title: view.title, line: view.question };
  }
  if (isReadiedWindow(w)) {
    const held = readiedOfWindow(e, w);
    // Without the distance of a held move: the question says no number.
    const view = readiedPrompt(held && { ...held, moveFt: 0 }, e.round, w.reactorLabel);
    return { icon: 'alarm', title: view.title, line: view.question };
  }
  const view = promptView(w, e.round, playerLabels(e));
  if (!view) {
    return null;
  }
  return { icon: view.icon, title: view.title, line: lineOf(w, view.name) };
}

function lineOf(w: ReactionWindow, name: string): string {
  switch (w.prompt.case) {
    case 'concentrationSave':
      return name;
    case 'maneuverReduce':
      return MANEUVER_ASK;
    default:
      return `Usar ${name}?`;
  }
}

function ofOffer(e: Encounter): WaitingQuestion | null {
  const offer = offersToAnswer(e)[0];
  return offer
    ? {
        icon: 'swords',
        title: 'Ataque de oportunidade',
        line: leavingReachText(offer, reactorIsOwn(ownCombatant(e), offer)),
      }
    : null;
}

/**
 * Whether a grapple or a shove may ask the caller something, so that the contests are read: only when neither a window's sheet
 * nor an offer waits (the session opens a contest's sheet after those). The caller's character has a window for it; a
 * creature of theirs has none, and there the fight's own wait is the only sign.
 */
export function contestsMayAsk(e: Encounter | null): boolean {
  if (e?.status !== EncounterStatus.ACTIVE || sheetWindow(e) || offersToAnswer(e).length > 0) {
    return false;
  }
  return (
    contestWindows(e).some((w) => w.forYou) ||
    (!!e.reactionWait && e.combatants.some((c) => c.controlledByMe && !c.mine))
  );
}

/**
 * What a grapple or a shove asks of the caller, from the contests as they read them: the first of the list that asks, as
 * the session opens it (the defender's answer, or the choice of a won shove), in the words of that sheet.
 */
export function contestQuestion(
  e: Encounter,
  contests: readonly ContestView[],
): WaitingQuestion | null {
  const next = firstContestAsk(contests);
  if (!next) {
    return null;
  }
  const { contest, ask } = next;
  const label = (id: string) => e.combatants.find((c) => c.id === id);
  const icon = 'sports_kabaddi';
  if (ask === 'choose') {
    const target = whoIs(label(contest.defenderId));
    const words = shoveChoiceWords(target);
    return {
      icon,
      title: sheetTitleWith(contest.purpose, named(target)),
      line: `${words.won} ${words.lead}`,
    };
  }
  const initiator = label(contest.initiatorId)?.label ?? '';
  const words = defenderAsk(initiator);
  return {
    icon,
    title: defenderTitle(initiator || 'Alguém', contest.purpose),
    line: `${words.lead} ${words.athletics} ${words.or} ${words.acrobatics} ${words.against}.`,
  };
}
