/**
 * What a spell attack does beyond its damage, by the attack's key: shown on the attack sheet and on the log line of the
 * attack, to every reader, hit or miss. Static Portuguese, worded as a condition; it never says what happened to a
 * creature. The spells that are casts keep theirs in `spell-notes.ts`.
 */
export const ATTACK_SPELL_LINES: Readonly<Record<string, readonly string[]>> = {
  'spell:chill-touch': [
    'Se acertar, o alvo não recupera PV até o início do próximo turno de quem conjurou.',
    'Se o alvo for morto-vivo, ele também tem desvantagem nas jogadas de ataque contra quem conjurou até o fim do próximo turno de quem conjurou: o mestre aplica isso.',
  ],
  'spell:fire-bolt': [
    'Se acertar um objeto inflamável que ninguém veste nem carrega, ele pega fogo: o mestre aplica isso.',
  ],
  'spell:ray-of-frost': [
    'Se acertar, o deslocamento do alvo diminui 3 m até o início do próximo turno de quem conjurou.',
  ],
  'spell:shocking-grasp': [
    'Se acertar, o alvo não pode usar reações até o início do próximo turno dele.',
    'O ataque tem vantagem se o alvo usar armadura de metal: o mestre aplica isso.',
  ],
};

/** The lines of an attack, empty for one that has none. */
export function attackSpellLines(key: string): readonly string[] {
  return ATTACK_SPELL_LINES[key] ?? [];
}
