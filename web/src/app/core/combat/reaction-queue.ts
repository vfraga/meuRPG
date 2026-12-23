import { type Encounter, type ReactionWindow } from '../../../gen/meurpg/play/v1/combat_pb';
import { legendaryCards, type LegendaryCard, windowsAbove } from './legendary-card';
import { type ReactionCard, reactionCards } from './reaction-master';
import { cameToMaster, holdingWindows } from './reactions';

/**
 * The master's "Esperando você" queue (#557): the cards he must answer, one at a time, and the legendary cards after them.
 * Of the cards that hold the combat, exactly one is "Agora" (the first the master answers) and the others read "Depois",
 * as the legendary cards do; a card that holds nothing is "Agora" too. A card that waits on a player is not counted: it is not his to answer. Pure functions, no DOM.
 */
export interface QueueItem {
  readonly card: ReactionCard;
  /** `null` for a card that waits on a player. */
  readonly badge: 'Agora' | 'Depois' | null;
  /** "Depois da janela acima.", "Depois das duas janelas acima.", or `''`. */
  readonly waiting: string;
}

export interface MasterQueue {
  /** "Esperando você". */
  readonly title: string;
  /** How many blocking cards are the master's to answer. */
  readonly count: number;
  /** "Esperando você (2)", or `''` when nothing blocks the table. */
  readonly header: string;
  /** "trava a mesa" for one window, "uma de cada vez" for several. */
  readonly hint: string;
  readonly items: readonly QueueItem[];
  /** After the windows; "Opcional" when nothing blocks the table. */
  readonly legendary: readonly LegendaryCard[];
}

/** Whether the master has to answer the card (a player's own question is the player's). */
export function isMasterTurn(card: ReactionCard): boolean {
  switch (card.type) {
    case 'queue':
      return card.rows.some((r) => !r.isPlayer || cameToMaster(r.window));
    case 'concentration':
      return !card.player;
    default:
      return true;
  }
}

function waitingNote(position: number): string {
  return position <= 0 ? '' : `Depois ${windowsAbove(position)}.`;
}

/** The windows a card answers: its rows', or its own. */
function cardWindows(c: ReactionCard): readonly ReactionWindow[] {
  switch (c.type) {
    case 'queue':
      return c.rows.map((r) => r.window);
    case 'single':
    case 'unanswered':
      return [c.row.window];
    default:
      return [c.window];
  }
}

/** Whether the card is the one to answer now: one of its windows has `answerNow`. */
function answersNow(c: ReactionCard): boolean {
  return cardWindows(c).some((w) => w.answerNow);
}

/** Whether none of the card's windows holds the combat (`holdsNothing`), whatever the card's kind. */
function holdsNothing(c: ReactionCard): boolean {
  return cardWindows(c).every((w) => w.holdsNothing);
}

/** The master's queue of the combat. */
export function masterQueue(e: Encounter): MasterQueue {
  const cards = reactionCards(e);
  // A window that holds nothing is answered at any time: it waits behind no card and no card waits behind it.
  const mine = cards.filter((c) => isMasterTurn(c) && !holdsNothing(c));
  const first = mine.find(answersNow) ?? mine[0];
  const ordered = first ? [first, ...mine.filter((c) => c !== first)] : [];
  const items: QueueItem[] = [...ordered, ...cards.filter((c) => !ordered.includes(c))].map(
    (card) => {
      const at = ordered.indexOf(card);
      const turn = at < 0 ? null : at === 0 ? 'Agora' : 'Depois';
      return {
        card,
        badge: holdsNothing(card) ? 'Agora' : turn,
        waiting: at < 0 ? '' : waitingNote(at),
      };
    },
  );
  return {
    title: 'Esperando você',
    count: mine.length,
    header: mine.length > 0 ? `Esperando você (${mine.length})` : '',
    hint: mine.length > 1 ? 'uma de cada vez' : 'trava a mesa',
    items,
    legendary: legendaryCards(e, { ahead: mine.length, playerWaits: holdingWindows(e).length > 0 }),
  };
}
