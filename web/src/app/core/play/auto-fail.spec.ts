import { autoFailLine, autoFailSentence, saveAbility } from './auto-fail';

describe('a save that fails with no die', () => {
  it('writes the reason as the lead and the rule after it, for every kind of reason', () => {
    for (const reason of ['Paralisado', 'A 0 pontos de vida', 'Outra fonte']) {
      expect(autoFailSentence(reason)).toEqual({
        lead: `${reason}:`,
        rest: 'falha sem rolar nos testes de resistência de Força e de Destreza.',
      });
    }
  });

  it('names the ability by the save and writes the master’s line', () => {
    expect(saveAbility('save:str')).toBe('Força');
    expect(saveAbility('save:dex')).toBe('Destreza');
    expect(autoFailLine('Paralisado')).toBe('Falha automática · Paralisado, sem rolagem');
  });
});
