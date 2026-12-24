import { EncounterBlockedReason } from '../../../gen/meurpg/play/v1/combat_pb';

/** The refusals of what a character's creature does in a fight: why it may not, and when it may. */
export const CREATURE_BLOCKED_TEXT: ReadonlyMap<EncounterBlockedReason, string> = new Map([
  [
    EncounterBlockedReason.CREATURE_CANNOT_ATTACK,
    'Essa criatura não ataca assim: um familiar não ataca, e o do Pacto da Corrente só quando o bruxo cede um ataque.',
  ],
  [
    EncounterBlockedReason.FAMILIAR_NOT_OWNER_TURN,
    'O familiar só ataca na vez do bruxo, no lugar de um ataque dele.',
  ],
  [
    EncounterBlockedReason.FAMILIAR_NO_ATTACK_LEFT,
    'O bruxo não tem um ataque da ação Atacar para ceder ao familiar agora.',
  ],
]);
