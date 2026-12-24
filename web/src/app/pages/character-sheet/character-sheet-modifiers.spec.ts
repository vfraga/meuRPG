import { attackMarksFor } from '../../core/characters/gear';
import type { ItemModifierVm } from './character-sheet.types';
import { itemModifierLines } from './character-sheet-modifiers';

function mod(
  target: string,
  sourceKey: string,
  over: Partial<ItemModifierVm> = {},
): ItemModifierVm {
  return {
    target,
    value: 1,
    sourceKey,
    sourceNamePt: sourceKey,
    counts: true,
    reasonPt: '',
    ...over,
  };
}

describe('itemModifierLines', () => {
  it("makes one line of a weapon's two entries, in the order of the entries", () => {
    const lines = itemModifierLines([
      mod('ac', 'armor'),
      mod('attack:sword', 'sword', { value: 2, sourceNamePt: 'Espada longa' }),
      mod('damage:sword', 'sword', { value: 2, sourceNamePt: 'Espada longa' }),
    ]);
    expect(lines.map((l) => [l.sourceKey, l.value, l.namePt, l.targetPt])).toEqual([
      ['armor', 1, 'armor', 'na CA'],
      ['sword', 2, 'Espada longa', 'no ataque e no dano'],
    ]);
  });

  it('keeps the reason of a piece that does not count', () => {
    const [line] = itemModifierLines([mod('ac', 'shield', { counts: false, reasonPt: 'Parado.' })]);
    expect(line).toMatchObject({ counts: false, reasonPt: 'Parado.' });
  });

  it('names once two weapons that share a name', () => {
    const [line] = itemModifierLines(
      [mod('damage:a', 'bracers'), mod('damage:b', 'bracers')],
      [
        { key: 'a', namePt: 'Arco longo' },
        { key: 'b', namePt: 'Arco longo' },
      ],
    );
    expect(line.targetPt).toBe('no dano com Arco longo');
  });

  it('is empty without entries', () => {
    expect(itemModifierLines([])).toEqual([]);
  });
});

describe('attackMarksFor', () => {
  const marks = { silvered: true, adamantine: false, magical: true };

  it('swaps "Mágica" for the +N, and keeps it without one', () => {
    expect(attackMarksFor(marks, 1)).toEqual({ silvered: true, adamantine: false, magical: false });
    expect(attackMarksFor(marks, 0)).toBe(marks);
    expect(attackMarksFor(undefined, 1)).toBeUndefined();
  });
});
