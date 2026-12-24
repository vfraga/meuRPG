// The fight of the order's specs (#874): Nádia, her Canhão right after her and a Goblin.
import { CombatantKind, CombatantState } from '../../../gen/meurpg/play/v1/combat_pb';
import { combatant, encounter } from './combat-testing';

export const nadia = (over = {}) =>
  combatant({
    id: 'b',
    label: 'Nádia',
    kind: CombatantKind.PLAYER,
    characterId: 'char-b',
    initiative: 12,
    ...over,
  });
export const canhao = (over = {}) =>
  combatant({
    id: 'c',
    label: 'Canhão',
    kind: CombatantKind.CREATURE,
    ownerCharacterId: 'char-b',
    actsOnOwnerBonus: true,
    state: CombatantState.HURT,
    ...over,
  });
export const goblin = (over = {}) => combatant({ id: 'g', label: 'Goblin 1', ...over });

export const fight = (list = [nadia(), canhao(), goblin()], over = {}) =>
  encounter({ currentCombatantId: 'b', combatants: list, ...over });
