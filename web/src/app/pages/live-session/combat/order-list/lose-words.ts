// The words of the question "perdeu a concentração?" and of what goes with the spell.
import type { Combatant } from '../../../../../gen/meurpg/play/v1/combat_pb';
import { article } from '../../../../core/combat/combat-log';
import { isPlayer } from '../../../../core/combat/combat-view';
import { groupFeminine, groupName, isCreature } from '../../../../core/combat/creature-names';

/** The creatures a player's character keeps with its concentration: its own creatures of a casting (they carry the group the combat made), whatever the spell. */
export function heldBy(c: Combatant, rows: readonly Combatant[]): readonly Combatant[] {
  return isPlayer(c) && c.concentrationSpell
    ? rows.filter(
        (x) =>
          isCreature(x) && x.ownerCharacterId === c.characterId && !!x.summonGroupId && !x.defeated,
      )
    : [];
}

/** "· 2 Lobos atrozes" after the spell, in the line under the name. */
export function heldSuffix(held: readonly Combatant[]): string {
  return held.length > 0
    ? ` · ${held.length === 1 ? held[0].label : `${held.length} ${groupName(held)}`}`
    : '';
}

/** What losing it does, for the question: "Conjurar Animais acaba e os 2 Lobos atrozes somem do combate, da ordem e do mapa.". */
export function loseText(c: Combatant, held: readonly Combatant[]): string {
  const spell = c.concentrationSpellNamePt || 'A magia';
  return held.length > 0
    ? `${spell} acaba e ${held.length === 1 ? held[0].label : `${groupFeminine(held) ? 'as' : 'os'} ${held.length} ${groupName(held)}`} ${held.length === 1 ? 'some' : 'somem'} do combate, da ordem e do mapa.`
    : `${spell} acaba.`;
}

/** "Dispensar os Lobos", "Dispensar o Nanquim": the button says what it sends away. */
export function dismissText(held: readonly Combatant[]): string {
  if (held.length === 1) {
    return `Dispensar ${article(held[0].label) === 'a' ? 'a' : 'o'} ${held[0].label}`;
  }
  const kinds = new Set(held.map((x) => x.monsterKey));
  return kinds.size === 1
    ? `Dispensar ${groupFeminine(held) ? 'as' : 'os'} ${groupName(held).split(' ')[0]}`
    : 'Dispensar as criaturas';
}

/** "A Sálvia perdeu a concentração?". */
export function loseQuestion(c: Combatant): string {
  return `${article(c.label) === 'a' ? 'A' : 'O'} ${c.label} perdeu a concentração?`;
}
