import { Code, ConnectError } from '@connectrpc/connect';

import { combatErrorMessage } from './combat-errors';

const CLOSED = 'Você não pode mais responder a essa pergunta.';
const ASKED = 'Essa pergunta não existe mais.';

/**
 * What a call was about, when it is something inside the fight, and the words of the code the server sends for that thing gone.
 * A code that may mean something else at the call has words that are true for both, or none.
 */
const GONE = {
  /** The master's calls on a pending damage. */
  damage: { [Code.NotFound]: 'Esse dano não existe mais.' },
  healing: { [Code.NotFound]: 'Essa cura não existe mais.' },
  /** The roll of its damage by who hit: a target hidden after the hit is "not found" too. */
  roll: { [Code.NotFound]: 'Você não pode mais rolar esse dano.' },
  offer: { [Code.Aborted]: 'Essa oferta não existe mais.' },
  /** A player is refused a question that is gone and one that is not theirs in the same way (RN-10): one sentence for both. */
  question: { [Code.NotFound]: ASKED, [Code.PermissionDenied]: CLOSED },
  /** An answer that may name creatures: one out of sight is "not found", with the question still open. */
  aimed: { [Code.PermissionDenied]: CLOSED },
  /** The player's own request, taken back. */
  request: { [Code.NotFound]: ASKED },
} satisfies Record<string, Partial<Record<Code, string>>>;

/** The words of a refused call about a thing of the fight; `reread` when the caller reads the combat again. */
export function goneError(
  about: keyof typeof GONE,
  err: unknown,
  what?: string,
  reread = false,
): string {
  const words: Partial<Record<Code, string>> = GONE[about];
  const gone = words[ConnectError.from(err, Code.Unavailable).code];
  if (!gone) {
    return combatErrorMessage(err, what);
  }
  return reread ? `${gone} A tela foi atualizada.` : gone;
}
