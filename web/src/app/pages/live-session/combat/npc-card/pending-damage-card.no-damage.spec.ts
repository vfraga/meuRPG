// The master's card of the damage an NPC's spell attack with no damage of its own opened: it names the die of the mark.
import { combatant, encounter } from '../../../../core/combat/combat-testing';
import { noDamagePending } from '../../../../core/combat/no-damage-testing';
import { pendingCard } from './pending-damage-card';

describe('pending damage card: a spell attack with no damage of its own', () => {
  const e = encounter({
    combatants: [combatant({ id: 's', label: 'Goblin' }), combatant({ id: 't', label: 'Ana' })],
  });

  it.each([
    [false, '1d8', 1, 8, ''],
    [true, '2d8', 2, 16, 'Acerto crítico: role os dados duas vezes (2d8 no total).'],
  ])('names the die and asks it in its field (critical: %s)', (critical, dice, min, max, crit) => {
    const card = pendingCard(noDamagePending(critical), e, []);
    expect(card).toMatchObject({ dice, range: { min, max }, crit });
    expect(card.label).toContain(`Role ${dice} para o dano`);
    expect(card.fields.map((f) => f.label)).toEqual([`Marca de Nanquim, necrótico: ${dice}`]);
    expect(JSON.stringify([card.label, card.typedHint, card.crit])).not.toContain('0d0');
    expect(card.typedHint).toContain(`de ${min} a ${max}`);
  });
});
