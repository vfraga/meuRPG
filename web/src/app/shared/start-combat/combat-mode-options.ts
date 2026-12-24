import type { MonsterHp } from '../../core/combat/combat-client-types';
import type { Segment } from '../segmented/segmented';
import { EncounterMode } from '../../../gen/meurpg/play/v1/combat_pb';
import type { DiceOption } from '../../core/campaigns/dice-labels';

/** "Como este combate é jogado" (RN-25): the two choices, here and in the bestiary's "Pôr no combate". */
export const COMBAT_MODE_OPTIONS: readonly DiceOption<EncounterMode>[] = [
  {
    value: EncounterMode.GRID,
    title: 'Com mapa',
    description: 'Posições, alcance, névoa, armadilhas e portas valem. Pede um mapa com grade.',
  },
  {
    value: EncounterMode.THEATRE,
    title: 'Sem mapa (teatro da mente)',
    description:
      'Só a ordem, o movimento por número e a sua palavra: você decide quem está ao alcance. Não precisa de mapa.',
  },
];

/** The monsters' hit points: the average of each creature, or rolled. */
export const HP_SEGMENTS: readonly Segment<MonsterHp>[] = [
  { value: 'average', label: 'Média' },
  { value: 'rolled', label: 'Rolar' },
];
