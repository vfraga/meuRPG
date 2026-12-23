import { readFileSync } from 'node:fs';
import { resolve } from 'node:path';

import { ATTACK_SPELL_LINES, attackSpellLines } from './attack-spell-lines';
import { SPELL_NOTES } from './spell-notes';

describe('the lines of a spell attack', () => {
  it('has the exact words of each attack spell, as conditions', () => {
    expect(ATTACK_SPELL_LINES).toEqual({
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
    });
    expect(attackSpellLines('attack:longsword')).toEqual([]);
  });

  it('keys lines and notes by spells of the SRD content', () => {
    // A key that is not the server's never gets its line.
    const { names } = JSON.parse(
      readFileSync(
        resolve(process.cwd(), '../backend/internal/rules/srd51/effects/names_pt.json'),
        'utf8',
      ),
    ) as { names: Record<string, string> };
    const keys = [...Object.keys(ATTACK_SPELL_LINES), ...Object.keys(SPELL_NOTES)];
    expect(keys.filter((k) => !(k in names))).toEqual([]);
  });
});
