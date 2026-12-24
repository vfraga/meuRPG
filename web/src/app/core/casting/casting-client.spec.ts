import { TestBed } from '@angular/core/testing';

import { CONNECT_TRANSPORT } from '../connect/transport';
import { CastingClient, type OutsideCastRequest } from './casting-client';

// #1475: the cast outside a combat carries the targets the player marks beyond reach as `beyondReachIds`.

const base: OutsideCastRequest = {
  campaignId: 'c',
  casterId: 'pens',
  spellKey: 'spell:hold-person',
  asRitual: false,
  slot: { level: 2, pact: false },
  targetIds: ['toren', 'brisa'],
  dice: null,
};

function clientSending(): { client: CastingClient; sent: Record<string, unknown>[] } {
  TestBed.configureTestingModule({
    providers: [CastingClient, { provide: CONNECT_TRANSPORT, useValue: {} }],
  });
  const client = TestBed.inject(CastingClient);
  const sent: Record<string, unknown>[] = [];
  (client as unknown as { client: unknown }).client = {
    castSpellOutsideCombat: (req: Record<string, unknown>) => {
      sent.push(req);
      return Promise.resolve({});
    },
  };
  return { client, sent };
}

describe('CastingClient.cast, the mark "beyond reach"', () => {
  it('sends the marked ids as beyondReachIds', async () => {
    const { client, sent } = clientSending();
    await client.cast({ ...base, beyondIds: ['toren'] }, 'k');
    expect(sent[0]['beyondReachIds']).toEqual(['toren']);
    expect(sent[0]['targetIds']).toEqual(['toren', 'brisa']);
  });

  it('sends none when no target is marked', async () => {
    const { client, sent } = clientSending();
    await client.cast(base, 'k');
    await client.cast({ ...base, beyondIds: [] }, 'k2');
    expect(sent[0]['beyondReachIds']).toBeUndefined();
    expect(sent[1]['beyondReachIds']).toBeUndefined();
  });

  it('sends the creature of the caster as targetCreatureIds', async () => {
    const { client, sent } = clientSending();
    const req = { ...base, targetIds: [], creatureIds: ['cr-a'] } as OutsideCastRequest;
    await client.cast(req, 'k');
    expect(sent[0]['targetCreatureIds']).toEqual(['cr-a']);
  });
});

describe('CastingClient.cast, the weapon of Magic Weapon (#971)', () => {
  it('sends weaponKey, and none when there is none', async () => {
    const { client, sent } = clientSending();
    await client.cast({ ...base, weaponKey: 'longsword' }, 'k');
    await client.cast(base, 'k2');
    expect(sent[0]['weaponKey']).toBe('longsword');
    expect(sent[1]['weaponKey']).toBeUndefined();
  });
});
