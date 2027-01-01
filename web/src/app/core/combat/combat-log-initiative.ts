// The lines about the initiative of a running fight: a character that came into it, and a corrected total (#1668).
import {
  type CombatLogEntry,
  type CombatLogInitiative,
  CombatLogKind,
} from '../../../gen/meurpg/play/v1/combat_pb';
import type { LogLine } from './combat-log-types';
import { theMany } from './initiative-fix';
import { listNames } from './conditions';
import { creatureParts } from './left-words';

/** "… teve a iniciativa corrigida pelo mestre, de 9 para 19, a partir da rodada 3". A line that takes the correction back
 * has in `from` the total that stays. */
function initiativeLogText(i: CombatLogInitiative): string {
  const several = i.together > 1;
  if (i.takenBack) {
    return ` ${several ? 'ficam' : 'fica'} com a iniciativa ${i.from}: o mestre desistiu da correção`;
  }
  const later = i.round > 0 ? `, a partir da rodada ${i.round}` : '';
  return ` ${several ? 'tiveram' : 'teve'} a iniciativa corrigida pelo mestre, de ${i.from} para ${i.to}${later}`;
}

/** The creatures of one casting move together and are named together: "Os 3 Lobos Sombrios". */
function movedName(actor: string, together: number): string {
  return together <= 1 ? actor : theMany(actor, together);
}

interface InitiativeArgs {
  readonly e: CombatLogEntry;
  readonly base: { id: string; actor: string; hidden: boolean; undoable: boolean };
}

/** ", com os 3 Lobos Sombrios": the creatures that left with their character; empty with none. */
export function withCreatures(leftWith: readonly string[]): string {
  return leftWith.length > 0 ? `, com ${listNames(creatureParts(leftWith))}` : '';
}

export const INITIATIVE_LINES: readonly (readonly [
  CombatLogKind,
  (args: InitiativeArgs) => LogLine | null,
])[] = [
  // A player's character came into the running fight (RN-19): everyone who sees it reads the line.
  [
    CombatLogKind.COMBATANT_JOINED,
    ({ base }) => ({ ...base, icon: 'person_add', text: ' entrou no combate' }),
  ],
  // A character left it, with its creatures (#1662): the same readers.
  [
    CombatLogKind.COMBATANT_LEFT,
    ({ e, base }) => ({
      ...base,
      icon: 'person_remove',
      text: ` saiu do combate${withCreatures(e.leftWith)}`,
    }),
  ],
  [
    CombatLogKind.INITIATIVE_CORRECTED,
    ({ e, base }) =>
      e.initiative
        ? {
            ...base,
            actor: movedName(base.actor, e.initiative.together),
            icon: e.initiative.takenBack ? 'undo' : 'edit',
            text: initiativeLogText(e.initiative),
          }
        : null,
  ],
];
