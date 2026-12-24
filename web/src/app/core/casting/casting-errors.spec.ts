import { create } from '@bufbuild/protobuf';
import { Code, ConnectError } from '@connectrpc/connect';

import { CastingBlockedReason, CastingBlockedSchema } from '../../../gen/meurpg/play/v1/casting_pb';
import {
  EncounterBlockedReason,
  EncounterBlockedSchema,
} from '../../../gen/meurpg/play/v1/combat_pb';

import { castingErrorText } from './casting-errors';

const REFUSAL = 'Com armadura ou escudo sem proficiência não dá para conjurar.';

describe('the refusal of a cast by armor without proficiency', () => {
  it('reads the casting reason', () => {
    const err = new ConnectError('x', Code.FailedPrecondition, undefined, [
      {
        desc: CastingBlockedSchema,
        value: create(CastingBlockedSchema, { reason: CastingBlockedReason.ARMOR_NOT_PROFICIENT }),
      },
    ]);
    expect(castingErrorText(err)).toBe(REFUSAL);
  });

  it('reads the encounter reason of a summon or a cast in a combat', () => {
    const err = new ConnectError('x', Code.FailedPrecondition, undefined, [
      {
        desc: EncounterBlockedSchema,
        value: create(EncounterBlockedSchema, {
          reason: EncounterBlockedReason.ARMOR_NOT_PROFICIENT,
        }),
      },
    ]);
    expect(castingErrorText(err)).toBe(REFUSAL);
  });
});

describe('the refusal of a granted spell with no use left', () => {
  it('reads the casting reason', () => {
    const err = new ConnectError('x', Code.FailedPrecondition, undefined, [
      {
        desc: CastingBlockedSchema,
        value: create(CastingBlockedSchema, { reason: CastingBlockedReason.NO_USES }),
      },
    ]);
    expect(castingErrorText(err)).toBe('A concessão não tem mais usos.');
  });
});

describe('the refusal of a cast at a target behind total cover', () => {
  it('says why, in the words the combat uses for the same reason', () => {
    const err = new ConnectError('x', Code.FailedPrecondition, undefined, [
      {
        desc: EncounterBlockedSchema,
        value: create(EncounterBlockedSchema, {
          reason: EncounterBlockedReason.TARGET_COVER_TOTAL,
        }),
      },
    ]);
    expect(castingErrorText(err)).toBe('O alvo está atrás de cobertura total.');
  });

  it('says how far a target out of reach is, and that a marked one is out of reach', () => {
    const far = new ConnectError('x', Code.FailedPrecondition, undefined, [
      {
        desc: CastingBlockedSchema,
        value: create(CastingBlockedSchema, {
          reason: CastingBlockedReason.TARGET_OUT_OF_REACH,
          missingFt: 10,
        }),
      },
    ]);
    const marked = new ConnectError('x', Code.FailedPrecondition, undefined, [
      {
        desc: CastingBlockedSchema,
        value: create(CastingBlockedSchema, { reason: CastingBlockedReason.TARGET_OUT_OF_REACH }),
      },
    ]);
    expect(castingErrorText(far)).toContain('faltam');
    expect(castingErrorText(marked)).toBe('Um alvo está fora do alcance.');
  });
});

describe('the refusal of a weapon that cannot take the spell (#971)', () => {
  it('reads the encounter reason outside a combat', () => {
    const err = new ConnectError('x', Code.FailedPrecondition, undefined, [
      {
        desc: EncounterBlockedSchema,
        value: create(EncounterBlockedSchema, {
          reason: EncounterBlockedReason.WEAPON_NOT_ELIGIBLE,
        }),
      },
    ]);
    expect(castingErrorText(err)).toBe('Esta arma não pode receber a magia. Nada foi gasto.');
  });
});
