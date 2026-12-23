import { create } from '@bufbuild/protobuf';

import { CombatantKind, CombatantSchema } from '../../../gen/meurpg/play/v1/combat_pb';
import { ruleOwners } from './rules-past';

describe('ruleOwners', () => {
  const combatant = (extra: {
    id: string;
    label: string;
    kind: CombatantKind;
    characterId?: string;
    ownerCharacterId?: string;
  }) => create(CombatantSchema, extra);

  it("names who else reads each combatant's calls, a creature by its owner's name", () => {
    const owners = ruleOwners([
      combatant({ id: 'b', label: 'Brisa', kind: CombatantKind.PLAYER, characterId: 'cb' }),
      combatant({ id: 'g', label: 'Goblin 1', kind: CombatantKind.NPC, characterId: 'cg' }),
      combatant({ id: 'o', label: 'Coruja', kind: CombatantKind.CREATURE, ownerCharacterId: 'cb' }),
      combatant({ id: 'l', label: 'Lobo', kind: CombatantKind.CREATURE, ownerCharacterId: 'gone' }),
    ]);
    expect(Object.fromEntries(owners)).toEqual({ b: 'Brisa', g: '', o: 'Brisa', l: 'Lobo' });
  });
});
