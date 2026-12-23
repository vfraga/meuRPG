/** A saving throw that fails with no die (SRD 5.1, the conditions that fail Strength and Dexterity saves, and 0 hit points). The
 * server says that it fails and why; these functions only put its words on screen. */

/** The ability of the save by its key: only Strength and Dexterity saves ever fail with no die. */
export function saveAbility(key: string): string {
  return key === 'save:str' ? 'Força' : 'Destreza';
}

/** The reason's line: the server's words as the lead ("Paralisado", "A 0 pontos de vida", "Outra fonte"), then the rule. */
export function autoFailSentence(reason: string): { lead: string; rest: string } {
  return {
    lead: `${reason}:`,
    rest: 'falha sem rolar nos testes de resistência de Força e de Destreza.',
  };
}

/** The master's line of a scene roll that failed with no die, in the d20's formula's place. */
export function autoFailLine(reason: string): string {
  return `Falha automática · ${reason}, sem rolagem`;
}
