import { EncounterStatus } from '../../../gen/meurpg/play/v1/combat_pb';

/** The fight that ending the session would take with it (#1626): running, still being set up, or none (an ended one too). */
export type OpenFightVm = 'active' | 'setup' | 'none';

export function openFightOf(status: EncounterStatus | undefined): OpenFightVm {
  switch (status) {
    case EncounterStatus.ACTIVE:
      return 'active';
    case EncounterStatus.SETUP:
      return 'setup';
    default:
      return 'none';
  }
}

/** What both confirms of "Encerrar sessão" say before their question. `unknown`: the combat could not be read. */
export const SESSION_END_WARNING: Record<OpenFightVm | 'unknown', string> = {
  active:
    'O combate acaba com a sessão e não volta na próxima. Para dar o XP, encerre antes com "Encerrar combate".',
  setup: 'O combate que você está montando acaba com a sessão e não volta na próxima.',
  unknown: 'Se houver um combate aberto, ele acaba junto com a sessão.',
  none: '',
};
