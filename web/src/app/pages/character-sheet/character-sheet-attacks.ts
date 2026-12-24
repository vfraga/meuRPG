import {
  Attack as GenAttack,
  AttackKind as GenAttackKind,
} from '../../../gen/meurpg/rules/v1/rules_pb';
import { ABILITY_FROM_GEN } from '../../core/characters/ability-gen';
import {
  bonusPartsText,
  gripDice,
  throwLine,
  versatileLine,
} from '../../core/combat/combat-options';
import { marksOf } from './character-sheet-marks';
import { AttackVm } from './character-sheet.types';

/** An attack of the derived sheet as the sheet lists it. */
export function toAttackVm(attack: GenAttack): AttackVm {
  return {
    key: attack.key,
    namePt: attack.namePt,
    kind: attack.kind === GenAttackKind.SPELL ? 'spell' : 'weapon',
    attackBonus: attack.attackBonus,
    damage: gripDice(attack),
    damageTypePt: attack.damageTypePt,
    bonusText: bonusPartsText(attack),
    versatileLine: versatileLine(attack),
    throwText: throwLine(attack),
    damageNotePt: attack.damageNotePt,
    saveDc: attack.saveDc,
    saveAbility: attack.saveDc > 0 ? ABILITY_FROM_GEN[attack.saveAbility] : null,
    beams: attack.beams,
    magicBonus: attack.magicBonus,
    marks: attack.kind === GenAttackKind.SPELL ? undefined : marksOf(attack),
  };
}
