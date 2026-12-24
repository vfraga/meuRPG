// "Mover" stays to land for a commanded creature, which is in no turn (#874).
import { signal } from '@angular/core';
import { TestBed } from '@angular/core/testing';

import { CombatantKind, EncounterStatus } from '../../../../gen/meurpg/play/v1/combat_pb';
import { combatant, encounter } from '../../../core/combat/combat-testing';
import { nextTurn } from '../../../../test-settle';
import { FlowLanding } from './move-flow-landing';

describe('FlowLanding', () => {
  it('lets a commanded creature in the air with no walk left move to land', async () => {
    const canhao = combatant({
      id: 'c',
      label: 'Canhão',
      kind: CombatantKind.CREATURE,
      controlledByMe: true,
      actsOnOwnerBonus: true,
      placed: true,
      airborne: true,
      speedFt: 15,
      speedFlyFt: 30,
      movementLeftDft: 0,
    });
    const e = signal(
      encounter({
        status: EncounterStatus.ACTIVE,
        combatants: [canhao],
        currentCombatantId: 'b',
        turnGroupIds: ['b'],
      }),
    );
    const landing = TestBed.runInInjectionContext(
      () =>
        new FlowLanding({
          api: { moves: { moveOptions: async () => ({ modeChoice: true }) } } as never,
          campaignId: () => 'camp',
          encounter: e,
          isMaster: () => false,
          own: () => null,
        }),
    );
    TestBed.tick();
    await nextTurn();
    expect(landing.may('c')).toBe(true);
  });
});
