import { create } from '@bufbuild/protobuf';

import { ReplacedCreatureSchema } from '../../../gen/meurpg/characters/v1/characters_pb';
import { castNotice, castVerb, replacesText } from './summon-labels';

/** The words, with the no-break spaces `tight()` puts in written as plain ones (`text.spec.ts` covers those). */
const plain = (t: string) => t.replace(/\u00a0/g, ' ');
const wolf = (n: number) =>
  create(ReplacedCreatureSchema, { id: `w${n}`, name: `Lobo ${n}`, monsterNamePt: 'Lobo' });

describe('what the casting sheet says in words', () => {
  it('one verb for each spell, the same in every state', () => {
    expect(castVerb('spell:find-familiar', 'Convocar Familiar')).toBe('Convocar o familiar');
    expect(castVerb('spell:animate-dead', 'Animar Mortos')).toBe('Animar os mortos');
    // The spell's own name: "Conjurar Animais" is already a verb phrase, so the button says just that.
    expect(castVerb('spell:conjure-animals', 'Conjurar Animais')).toBe('Conjurar Animais');
    expect(castVerb('spell:other', 'Outra')).toBe('Conjurar Outra');
  });

  it("a new familiar takes the old one's place; a new concentration ends the old one's creatures", () => {
    expect(
      plain(
        replacesText('Convocar Familiar', false, [
          create(ReplacedCreatureSchema, { name: 'Nanquim' }),
        ]),
      ),
    ).toBe('Nanquim sai da ficha: um novo familiar toma o lugar.');
    expect(plain(replacesText('Conjurar Animais', true, [wolf(1), wolf(2)]))).toBe(
      'Isso encerra Conjurar Animais e dispensa 2 criaturas: Lobo 1 e Lobo 2.',
    );
    expect(plain(replacesText('Conjurar Animais', true, [1, 2, 3, 4, 5, 6, 7, 8].map(wolf)))).toBe(
      'Isso encerra Conjurar Animais e dispensa 8 criaturas: Lobo 1, Lobo 2, Lobo 3 e mais 5.',
    );
    expect(plain(replacesText('Conjurar Animais', true, []))).toBe('');
  });

  it('the notice of Animate Dead says what it needs and how long the undead obey', () => {
    const notice = (key: string) =>
      plain(castNotice('A criatura chegou.', 'Animar Mortos', false, '1 minuto', 0, key));
    expect(notice('spell:animate-dead')).toContain(
      'Precisa de um cadáver ou de uma pilha de ossos de um humanoide Médio ou Pequeno. Os mortos-vivos obedecem por 24 horas; conjurar a magia de novo antes disso mantém o controle de até quatro deles.',
    );
    expect(notice('spell:find-familiar')).not.toContain('cadáver');
  });

  it('the notice after a cast says what arrived, what it cost and what left', () => {
    expect(plain(castNotice('Nanquim chegou.', 'Convocar Familiar', true, '1 hora', 0))).toBe(
      'Nanquim chegou. Convocar Familiar, ritual de 1 hora. Nenhum espaço de magia foi gasto.',
    );
    expect(
      plain(castNotice('8 criaturas chegaram.', 'Conjurar Animais', false, '1 ação', 2)),
    ).toContain('2 criaturas foram dispensadas no lugar.');
    expect(
      plain(castNotice('A criatura chegou.', 'Conjurar Animais', false, '1 ação', 1)),
    ).toContain('Uma criatura foi dispensada no lugar.');
  });

  it("says a use was spent, not a slot, after a feature's summon paid with a use", () => {
    expect(
      plain(castNotice('O Lobo chegou.', 'Chamado da Matilha', false, '1 ação', 0, '', true)),
    ).toBe('O Lobo chegou. Chamado da Matilha: 1 uso foi gasto.');
  });
});
