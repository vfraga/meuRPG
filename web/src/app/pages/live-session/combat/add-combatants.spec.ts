import type { MatDialog } from '@angular/material/dialog';
import { of } from 'rxjs';

import { combatant, encounter } from '../../../core/combat/combat-testing';
import { openAddCombatants } from './add-combatants';

describe('openAddCombatants', () => {
  it('hands the dialog the characters already in the fight', () => {
    let data: unknown;
    const dialog = {
      open: (_c: unknown, config: { data: unknown }) => {
        data = config.data;
        return { afterClosed: () => of(undefined) };
      },
    } as unknown as MatDialog;
    const fight = encounter({
      id: 'enc-1',
      combatants: [
        combatant({ id: 'c1', label: 'Tamsin', characterId: 'p-tamsin' }),
        combatant({ id: 'c2', label: 'Lobo', characterId: '' }),
      ],
    });
    openAddCombatants(dialog, 'camp-1', fight, false);
    expect(data).toMatchObject({ mode: 'add', existing: 2, inFight: ['p-tamsin'] });
  });
});
