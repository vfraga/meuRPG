import { create } from '@bufbuild/protobuf';
import { Code, ConnectError } from '@connectrpc/connect';

import { EncounterSchema, HeldRollOfferSchema } from '../../../gen/meurpg/play/v1/combat_pb';
import { HeldRollAsked } from '../held-rolls/held-roll-offer';
import { ActionKey, answerLost, newKey } from './idempotency';

describe('answerLost', () => {
  it('is true for a call that got no answer', () => {
    expect(answerLost(new ConnectError('gone', Code.Unavailable))).toBe(true);
    expect(answerLost(new TypeError('Failed to fetch'))).toBe(true);
  });

  it('is false for a refusal and for a roll that waits for its question', () => {
    expect(answerLost(new ConnectError('no', Code.FailedPrecondition))).toBe(false);
    const asked = new HeldRollAsked(create(HeldRollOfferSchema), create(EncounterSchema));
    expect(answerLost(asked)).toBe(false);
  });
});

describe('ActionKey', () => {
  it('makes UUIDs', () => {
    expect(newKey()).toMatch(/^[0-9a-f-]{36}$/);
  });

  it('keeps the key for the same values, so a retry sends the same key', () => {
    const k = new ActionKey();
    const first = k.keyFor(['Mirathel', 1]);
    expect(k.keyFor(['Mirathel', 1])).toBe(first);
    expect(k.keyFor(['Mirathel', 1])).toBe(first);
  });

  it('makes a new key when the values changed: it is another action', () => {
    const k = new ActionKey();
    const first = k.keyFor('a');
    const second = k.keyFor('b');
    expect(second).not.toBe(first);
    // Going back to the first values is again another action: the first key was used for 'a'.
    expect(k.keyFor('a')).not.toBe(first);
  });

  it('makes a new key after the action worked, even for the same values', () => {
    const k = new ActionKey();
    const first = k.keyFor('same');
    k.renew();
    expect(k.keyFor('same')).not.toBe(first);
  });

  it('mints its keys with the factory it is given', () => {
    let n = 0;
    const k = new ActionKey(() => `key-${n++}`);
    expect(k.keyFor('a')).toBe('key-0');
    expect(k.keyFor('a')).toBe('key-0');
    k.renew();
    expect(k.keyFor('a')).toBe('key-1');
  });
});
