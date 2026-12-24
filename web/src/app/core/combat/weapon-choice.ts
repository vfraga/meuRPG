import type {
  Combatant,
  SpellTargets,
  WeaponBonusAtSlot,
  WeaponChoice,
} from '../../../gen/meurpg/play/v1/combat_pb';
import { isPlayer } from './combat-view';
import { isCreature } from './creature-names';

/**
 * A spell cast on a weapon (Magic Weapon, #971): which weapon of the bearer takes it and what bonus it gives. The server
 * says both (`weapon_choices`, `weapon_bonuses`); this only words them, for the two cast sheets.
 */

export const WEAPON_LABEL = 'Qual arma?';
export const WEAPON_MISSING = 'Escolha a arma.';
export const NO_WEAPON_NEAR = 'Ninguém ao alcance tem uma arma que possa receber a magia.';
const NOT_ELIGIBLE = 'Esta arma não pode receber a magia';
export const NO_WEAPON = 'Sem arma que possa receber a magia';
const MASTER_PICKS = 'Só o mestre escolhe a arma de um NPC';

/** The weapons as choice cards: one that cannot take the spell is off, with why. */
export function weaponCardRows(choices: readonly WeaponChoice[]) {
  return choices.map((w) => ({
    id: w.key,
    title: w.namePt,
    detail: '',
    enabled: w.eligible,
    reason: w.eligible ? '' : NOT_ELIGIBLE,
  }));
}

/**
 * Why each target of a cast in a combat cannot bear the spell, for the sheet's rows and the map's taps alike; `''` when it
 * can, and for a spell that is not cast on a weapon. `combatants` is read only for such a spell. To the master an NPC is an
 * ordinary target.
 */
export function weaponWhy(
  targets: SpellTargets | undefined,
  combatants: () => readonly Combatant[],
  master: boolean,
): (id: string) => string {
  if (!targets?.weaponBonuses.length) {
    return () => '';
  }
  return (id) => {
    const c = master ? undefined : combatants().find((x) => x.id === id);
    const t = targets.targets.find((x) => x.combatantId === id);
    return weaponBlock(t?.weaponChoices ?? [], !!c && !isPlayer(c) && !isCreature(c));
  };
}

function weaponBlock(choices: readonly WeaponChoice[], npc: boolean): string {
  if (npc) {
    return MASTER_PICKS;
  }
  return choices.some((w) => w.eligible) ? '' : NO_WEAPON;
}

/** The weapon chosen, or `undefined` when `key` is no weapon of these that can take the spell. */
export function pickedWeapon(
  choices: readonly WeaponChoice[],
  key: string,
): WeaponChoice | undefined {
  return choices.find((w) => w.key === key && w.eligible);
}

/** "Espada longa de Toren: +1 no ataque e no dano"; `''` without a weapon or a bonus listed for the level. */
export function weaponLine(
  weapon: WeaponChoice | undefined,
  bearer: string,
  bonuses: readonly WeaponBonusAtSlot[],
  level: number,
): string {
  const at = bonuses.find((b) => b.slotLevel === level);
  return weapon && at ? `${weapon.namePt} de ${bearer}: +${at.bonus} no ataque e no dano` : '';
}
