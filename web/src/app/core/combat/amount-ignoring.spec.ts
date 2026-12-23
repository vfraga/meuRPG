import { create } from '@bufbuild/protobuf';

import { PendingDamageSchema } from '../../../gen/meurpg/play/v1/combat_pb';
import { DamageStepKind, DamageStepSchema } from '../../../gen/meurpg/play/v1/combat_rolls_pb';
import { amountIgnoring } from './amount-ignoring';

const step = (kind: DamageStepKind, key: string, before: number, after: number, type = 'fire') =>
  create(DamageStepSchema, { kind, sourceKeys: [key], before, after, damageTypeKey: type });
const pending = (amount: number, amountAfterSteps: number, steps: ReturnType<typeof step>[]) =>
  create(PendingDamageSchema, { amount, amountAfterSteps, steps });

const { RESISTANCE, VULNERABILITY, IMMUNITY, REDUCTION } = DamageStepKind;

describe('amountIgnoring', () => {
  it('is the server number with nothing ignored', () => {
    expect(amountIgnoring(pending(30, 15, [step(RESISTANCE, 'r', 30, 15)]), [])).toBe(15);
  });

  it('works the steps of a type again without the ignored ones, rounding down', () => {
    const p = pending(31, 30, [step(RESISTANCE, 'r', 31, 15), step(VULNERABILITY, 'v', 15, 30)]);
    expect(amountIgnoring(p, ['r'])).toBe(62);
    expect(amountIgnoring(p, ['v'])).toBe(15);
    expect(amountIgnoring(p, ['r', 'v'])).toBe(31);
  });

  it('keeps a step while one of its sources still counts', () => {
    const both = create(DamageStepSchema, {
      kind: RESISTANCE,
      sourceKeys: ['a', 'b'],
      before: 30,
      after: 15,
      damageTypeKey: 'fire',
    });
    expect(amountIgnoring(pending(30, 15, [both]), ['a'])).toBe(15);
  });

  it('changes only the type whose step is ignored', () => {
    const p = pending(30, 10, [step(IMMUNITY, 'i', 20, 0, 'poison'), step(RESISTANCE, 'r', 10, 5)]);
    expect(amountIgnoring(p, ['i'])).toBe(25);
    expect(amountIgnoring(p, ['r'])).toBe(10 + 0);
  });

  it('takes a counted reduction once, and gives an ignored one back before the only type', () => {
    const p = pending(30, 13, [step(REDUCTION, 'h', 30, 27, ''), step(RESISTANCE, 'r', 27, 13)]);
    expect(amountIgnoring(p, ['r'])).toBe(27);
    expect(amountIgnoring(p, ['h'])).toBe(15);
  });

  it('adds an ignored reduction on top when the types cannot be told apart', () => {
    const p = pending(30, 17, [step(REDUCTION, 'h', 30, 27, ''), step(RESISTANCE, 'r', 20, 10)]);
    expect(amountIgnoring(p, ['h'])).toBe(20);
  });
});
