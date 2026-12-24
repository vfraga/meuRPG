import { create } from '@bufbuild/protobuf';

import { AttackOutcome, CombatLogEntrySchema } from '../../../gen/meurpg/play/v1/combat_pb';
import { DuplicateRollSchema } from '../../../gen/meurpg/play/v1/combat_rolls_pb';
import { attackText, castText } from './combat-log-attack';
import { creatureActionText } from './combat-log-creature';
import type { LogContext } from './combat-log-types';

const ctx = { players: new Set(['Pensantus']), master: false } as unknown as LogContext;
const attack = (duplicateRoll?: object) =>
  create(CombatLogEntrySchema, {
    key: 'attack:longsword',
    keyNamePt: 'Espada longa',
    targetLabel: 'Pensantus',
    outcome: AttackOutcome.MISS,
    duplicateRoll: duplicateRoll ? create(DuplicateRollSchema, duplicateRoll) : undefined,
  });

describe('the log of an attack on a creature with duplicates', () => {
  it('says a duplicate was hit, how many are left, and no number of the die', () => {
    expect(attackText(attack({ struck: true, destroyed: true, left: 2 }), false, ctx)).toBe(
      ' atacou Pensantus com Espada longa e acertou um reflexo, que se desfez. Restam 2 reflexos.',
    );
    expect(attackText(attack({ struck: true, destroyed: true, left: 1 }), false, ctx)).toContain(
      'Resta 1 reflexo.',
    );
    expect(attackText(attack({ struck: true, destroyed: true, left: 0 }), false, ctx)).toContain(
      'Era o último reflexo: a magia acabou.',
    );
  });

  it('says a struck duplicate that was missed', () => {
    expect(attackText(attack({ struck: true, left: 2 }), false, ctx)).toBe(
      ' atacou Pensantus com Espada longa: o ataque foi num reflexo e errou.',
    );
  });

  it('writes an ordinary line when no duplicate was struck or none may be read', () => {
    expect(attackText(attack({ left: 2 }), false, ctx)).toContain(': errou');
    expect(attackText(attack(), false, ctx)).toContain(': errou');
  });

  it('says who cast Reflexos', () => {
    const e = create(CombatLogEntrySchema, { key: 'spell:mirror-image', keyNamePt: 'Reflexos' });
    expect(castText(e, ctx).text).toBe(' conjurou Reflexos.');
  });

  const hit = { struck: true, destroyed: true, left: 2 };
  const missed = { struck: true, left: 2 };
  const ray = (duplicateRoll?: object) => ({
    targetLabel: 'Arquimago',
    outcome: AttackOutcome.MISS,
    duplicateRoll,
  });
  const spell = (targets: object[], more: object = {}) =>
    create(CombatLogEntrySchema, {
      key: 'spell:fire-bolt',
      keyNamePt: 'Raio de Fogo',
      spell: { targets },
      ...more,
    });

  it('writes a spell attack on a duplicate as one sentence', () => {
    expect(castText(spell([ray(hit)]), ctx).text).toBe(
      ' conjurou Raio de Fogo no Arquimago e acertou um reflexo, que se desfez. Restam 2 reflexos.',
    );
    expect(castText(spell([ray(missed)]), ctx).text).toBe(
      ' conjurou Raio de Fogo no Arquimago: o ataque foi num reflexo e errou.',
    );
  });

  it('lists several rays without a second colon before the target', () => {
    expect(castText(spell([ray(hit), ray(missed), ray()]), ctx).text).toBe(
      ' conjura Raio de Fogo: no Arquimago: acertou um reflexo, que se desfez. Restam 2 reflexos; ' +
        'no Arquimago: o ataque foi num reflexo e errou; no Arquimago: errou',
    );
  });

  it("writes a creature's action on a duplicate the same way", () => {
    const e = create(CombatLogEntrySchema, {
      creatureAction: { actionNamePt: 'Raio' },
      spell: { targets: [ray(hit)] },
    });
    expect(creatureActionText(e, ctx)).toBe(
      ' usou Raio no Arquimago e acertou um reflexo, que se desfez. Restam 2 reflexos.',
    );
  });

  it('keeps the Bardic die and the power attack on a struck line', () => {
    const e = create(CombatLogEntrySchema, {
      key: 'attack:longsword',
      keyNamePt: 'Espada longa',
      targetLabel: 'Pensantus',
      outcome: AttackOutcome.MISS,
      duplicateRoll: create(DuplicateRollSchema, hit),
      bonusDice: [{ sides: 8, face: 6, used: true }],
      powerAttack: { key: 'k', penalty: 5, damageBonus: 10 },
    });
    expect(attackText(e, false, ctx)).toBe(
      ' atacou Pensantus com Espada longa, com o d8 da Inspiração de Bardo (+6), com ataque poderoso (−5 no ataque, +10 no dano) e acertou um reflexo, que se desfez. Restam 2 reflexos.',
    );
  });
});
