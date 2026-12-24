// Where a commanded creature stands in the order and who is told whose it is (#874).
import { commandedLine, commandedOf } from './commanded';
import { orderWithoutCommanded } from './order-rows';
import { nextCombatant } from './combat-view';
import { orderItems, playsBefore } from './joint-turn';
import { nadia, canhao, fight, goblin } from './commanded-testing';

describe('a commanded creature in the order', () => {
  it('stands under its owner, not in a row of the order of its own', () => {
    const e = fight();
    expect(commandedOf(e, nadia()).map((c) => c.id)).toEqual(['c']);
    expect(orderWithoutCommanded(e).map((c) => c.id)).toEqual(['b', 'g']);
    expect(orderItems(e, true).map((i) => i.kind === 'single' && i.combatant.id)).toEqual([
      'b',
      'g',
    ]);
  });

  it('stands alone when its owner is not in the list, and leaves it at 0 hit points', () => {
    expect(orderWithoutCommanded(fight([canhao(), goblin()])).map((c) => c.id)).toEqual(['c', 'g']);
    const down = fight([nadia(), canhao({ defeated: true }), goblin()]);
    expect(commandedOf(down, nadia())).toEqual([]);
    expect(orderWithoutCommanded(down).map((c) => c.id)).toEqual(['b', 'g']);
  });

  it('does not split a box of equal totals', () => {
    const toren = goblin({ id: 't', label: 'Toren', initiative: 12 });
    const items = orderItems(fight([nadia(), canhao(), toren]), true);
    expect(items.map((i) => i.kind)).toEqual(['group']);
  });

  it("says whose it is, and to the master alone that the owner isn't there", () => {
    expect(commandedLine(fight(), canhao(), false)).toBe('Age com a ação bônus de Nádia');
    const alone = fight([canhao()]);
    expect(commandedLine(alone, canhao(), true)).toBe('Age com a ação bônus de quem comanda');
    expect(commandedLine(alone, canhao(), false)).toBe('');
    expect(commandedLine(fight(), goblin(), true)).toBe('');
  });

  it('is never who plays next or before', () => {
    expect(nextCombatant(fight())?.id).toBe('g');
    expect(playsBefore(fight([canhao(), nadia(), goblin({ mine: true })]))).toBe('da Nádia');
  });
});
