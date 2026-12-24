import { NO_LAYERS } from '../maps/layers';
import { combatant } from './combat-testing';
import { type ChoiceQuestion, chosenSpace } from './space-choice';

const bear = combatant({ id: 'u', label: 'Urso', col: 1, row: 1, spaceSquares: 2 });
const passage = {
  ...NO_LAYERS,
  columns: 10,
  rows: 8,
  walls: [
    { col: 6, row: 4 },
    { col: 7, row: 4 },
  ],
};

function ask(over: Partial<ChoiceQuestion> = {}) {
  return chosenSpace({
    mover: bear,
    at: { col: 6, row: 3 },
    columns: 10,
    rows: 8,
    layers: passage,
    combatants: [bear],
    refused: false,
    squeezes: true,
    ...over,
  });
}

const keys = (s: readonly { col: number; row: number }[]) => s.map((q) => `${q.col},${q.row}`);

describe('chosenSpace: the space of the square chosen on "Mover"', () => {
  it('is nothing for a creature of one square', () => {
    expect(ask({ mover: combatant({ id: 'a', label: 'Aria' }) })).toBeNull();
  });

  it('is solid on the whole space of a square it can move to', () => {
    const space = ask({ at: { col: 2, row: 2 }, squeezes: false })!;
    expect(keys(space.solid)).toEqual(['2,2', '3,2', '2,3', '3,3']);
    expect([space.dashed, space.hatched]).toEqual([[], []]);
  });

  it('is divided for one that ends squeezed: solid where it holds, dashed and hatched on the rest', () => {
    const space = ask()!;
    expect(keys(space.solid)).toEqual(['6,3', '7,3']);
    expect(keys(space.dashed)).toEqual(['6,4', '7,4']);
    expect(keys(space.hatched)).toEqual(['6,4', '7,4']);
  });

  it("takes the server's word over the page's: solid when it says the move does not squeeze", () => {
    expect(keys(ask({ squeezes: false })!.solid)).toHaveLength(4);
  });

  it('judges by itself when the server said nothing', () => {
    expect(keys(ask({ squeezes: null })!.solid)).toEqual(['6,3', '7,3']);
  });

  it('is dashed on the whole space of a refused square, the creature in the way hatched', () => {
    const ubaldo = combatant({ id: 't', label: 'Ubaldo', col: 4, row: 3 });
    const space = ask({
      at: { col: 3, row: 2 },
      refused: true,
      squeezes: null,
      combatants: [bear, ubaldo],
    })!;
    expect(space.solid).toEqual([]);
    expect(keys(space.dashed)).toHaveLength(4);
    expect(keys(space.hatched)).toEqual(['4,3']);
  });

  it('does not count the creature the mover drags as in the way', () => {
    const ubaldo = combatant({ id: 't', label: 'Ubaldo', col: 6, row: 3 });
    const space = ask({ combatants: [bear, ubaldo], dragged: 't' })!;
    expect(keys(space.solid)).toEqual(['6,3', '7,3']);
    expect(keys(space.dashed)).toEqual(['6,4', '7,4']);
  });

  it('is solid where the creature already stands, not dashed', () => {
    const space = ask({ at: { col: 1, row: 1 }, refused: true, squeezes: null })!;
    expect(keys(space.solid)).toEqual(['1,1', '2,1', '1,2', '2,2']);
    expect(space.dashed).toEqual([]);
  });
});
