import { create } from '@bufbuild/protobuf';

import {
  CombatantKind,
  type PendingDamage,
  PendingDamageSchema,
  PendingDamageStatus,
} from '../../../gen/meurpg/play/v1/combat_pb';
import { combatant, encounter } from './combat-testing';
import { endLossLine } from './end-loss';

describe('what ending the fight discards', () => {
  const e = encounter({
    combatants: [
      combatant({ id: 't', label: 'Toren', kind: CombatantKind.PLAYER }),
      combatant({ id: 'g', label: 'Goblin 2' }),
      combatant({ id: 'b', label: 'Brisa', kind: CombatantKind.PLAYER }),
    ],
  });
  const of = (targetId: string, over: Partial<PendingDamage> = {}) =>
    create(PendingDamageSchema, {
      targetId,
      status: PendingDamageStatus.ROLLED,
      amount: 5,
      ...(over as object),
    });

  it('names each one who takes it, in initiative order, with the number that would be applied', () => {
    expect(
      endLossLine(e, [
        of('g', { amount: 9 }),
        of('t', { amount: 9, amountAfterSteps: 4 }),
        of('t'),
      ]),
    ).toBe('Será descartado: 9 de dano em Toren e 9 de dano no Goblin 2.');
  });

  it('says a healing as one, and what is still to roll', () => {
    const waiting = { status: PendingDamageStatus.AWAITING_ROLL, amount: 0 };
    expect(endLossLine(e, [of('b', { ...waiting, healing: true }), of('g', waiting)])).toBe(
      'Será descartado: dano por rolar no Goblin 2 e cura por rolar em Brisa.',
    );
  });

  it('names the number of a damage already rolled that a reaction holds', () => {
    const held = { status: PendingDamageStatus.AWAITING_REACTION };
    expect(endLossLine(e, [of('t', { ...held, amount: 9, trapPointId: 'trap' })])).toBe(
      'Será descartado: 9 de dano em Toren.',
    );
    expect(endLossLine(e, [of('t', { ...held, amount: 0 })])).toBe(
      'Será descartado: dano por rolar em Toren.',
    );
  });

  it("leaves out what is not lost: a closed damage and a trap's rolled one, which the server keeps", () => {
    const applied = of('t', { status: PendingDamageStatus.APPLIED });
    expect(endLossLine(e, [applied, of('t', { trapPointId: 'trap' })])).toBe('');
    expect(
      endLossLine(e, [of('t', { trapPointId: 'trap', status: PendingDamageStatus.AWAITING_ROLL })]),
    ).toBe('Será descartado: dano por rolar em Toren.');
  });
});
