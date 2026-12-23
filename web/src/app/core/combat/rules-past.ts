import { type Combatant, CombatantKind } from '../../../gen/meurpg/play/v1/combat_pb';
import type { MasterRule } from '../../../gen/meurpg/play/v1/rule_warning_pb';
import { MASTER_RULE_TEXT } from './combat-errors';

/** The small line under a record of a call that went past a rule: what it says and who reads it. */
export interface RulesPast {
  readonly text: string;
  /** "Só você vê"; empty when the screen cannot tell whose call it was. */
  readonly audience: string;
  /** Somebody besides the reader reads it too: an open eye, a struck one otherwise. */
  readonly shared: boolean;
}

/** `rules_passed` as the screen writes it, or `undefined` when there is none (the server sends it only to who may read it).
 * `owner` is only read on the master's screen: the character whose player also reads it, `''` for an NPC's call, and
 * `undefined` when it is not known. A player who gets the rules is the owner. */
export function rulesPast(
  rules: readonly MasterRule[],
  master: boolean,
  owner: string | undefined,
): RulesPast | undefined {
  if (rules.length === 0) {
    return undefined;
  }
  const names = rules.map((r) => {
    const sentence = MASTER_RULE_TEXT.get(r) ?? 'Uma regra do jogo';
    // Only the first letter: "a ação Atacar" keeps the name of the action.
    return sentence.charAt(0).toLowerCase() + sentence.slice(1);
  });
  const text = `O mestre seguiu mesmo assim: ${names.join('; ')}`;
  if (!master) {
    return { text, audience: 'Só você e o mestre veem', shared: true };
  }
  if (owner === undefined) {
    return { text, audience: '', shared: false };
  }
  return owner
    ? { text, audience: `Você e o dono de ${owner} veem`, shared: true }
    : { text, audience: 'Só você vê', shared: false };
}

/** Whose player reads the calls of each combatant, by combatant ID: the character's name, its owner's for one of a
 * character's creatures, and `''` for an NPC, whose calls only the master reads. */
export function ruleOwners(combatants: readonly Combatant[]): ReadonlyMap<string, string> {
  const characters = new Map(
    combatants.filter((c) => c.kind === CombatantKind.PLAYER).map((c) => [c.characterId, c.label]),
  );
  return new Map(
    combatants.map((c) => {
      if (c.kind === CombatantKind.PLAYER) {
        return [c.id, c.label];
      }
      return [
        c.id,
        c.kind === CombatantKind.CREATURE ? (characters.get(c.ownerCharacterId) ?? c.label) : '',
      ];
    }),
  );
}
