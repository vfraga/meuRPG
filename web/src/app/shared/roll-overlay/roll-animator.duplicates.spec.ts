import { trayDice, withDuplicates } from './roll-animator';

const show = {
  label: 'Ataque com Espada longa',
  dice: [{ sides: 20 as const, face: 14, counts: true }],
  line: '14 + 6 = 20',
  critical: true,
  outcome: { word: 'Errou', good: false },
};

describe("the throw of an attack with the duplicates' d20", () => {
  it('throws it first and names it, and the critical stays on the attack die', () => {
    const out = withDuplicates(show, [{ face: 9, destroyed: false }])!;
    expect(out.dice.map((d) => d.face)).toEqual([9, 14]);
    expect(out.line).toBe('d20 dos reflexos: 9 · 14 + 6 = 20');
    expect(trayDice(out).dice.map((d) => d.critical)).toEqual([false, true]);
  });

  it('drops the outcome of a duplicate that was hit, and does nothing without a readable die', () => {
    expect(withDuplicates(show, [{ face: 9, destroyed: true }])!.outcome).toBeUndefined();
    expect(withDuplicates(show, [undefined, { face: 0, destroyed: true }])).toBe(show);
    expect(withDuplicates(null, [{ face: 9, destroyed: false }])).toBeNull();
  });
});
