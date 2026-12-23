import { TestBed } from '@angular/core/testing';
import { Code, ConnectError } from '@connectrpc/connect';

import { EncounterBlockedReason } from '../../../gen/meurpg/play/v1/combat_pb';
import { MasterRule } from '../../../gen/meurpg/play/v1/rule_warning_pb';
import { CONNECT_TRANSPORT } from '../connect/transport';
import { CombatClient } from './combat-client';
import { blockedMessage } from './combat-errors';

function withRequests() {
  TestBed.configureTestingModule({
    providers: [CombatClient, { provide: CONNECT_TRANSPORT, useValue: {} }],
  });
  const client = TestBed.inject(CombatClient);
  const requests: Record<string, unknown>[] = [];
  const answers: (Error | null)[] = [];
  (client as unknown as { base: { client: unknown } }).base.client = {
    takeAction: (req: Record<string, unknown>) => {
      requests.push(req);
      const failure = answers.shift();
      return failure ? Promise.reject(failure) : Promise.resolve({ encounter: { id: 'enc' } });
    },
    useCreatureAction: (req: Record<string, unknown>) => {
      requests.push(req);
      const failure = answers.shift();
      return failure
        ? Promise.reject(failure)
        : Promise.resolve({
            encounter: { id: 'enc' },
            result: { castId: 'cast', targets: [] },
            area: { origin: { col: 6, row: 4 }, squares: [{ col: 6, row: 4 }] },
          });
    },
  };
  return { client, requests, answers };
}

describe('CombatClient.useCreatureAction', () => {
  it('names the NPC, the action and the targets, and reads where an area landed', async () => {
    const { client, requests } = withRequests();
    const res = await client.casts.useCreatureAction('c', 'e', 'hound', 'm#fire-breath', [
      't1',
      't2',
    ]);
    expect(requests[0]).toMatchObject({
      campaignId: 'c',
      encounterId: 'e',
      combatantId: 'hound',
      actionKey: 'm#fire-breath',
      targetIds: ['t1', 't2'],
      area: { case: undefined },
    });
    expect(requests[0]['idempotencyKey']).toEqual(expect.any(String));
    expect(res.result.castId).toBe('cast');
    expect(res.area?.origin).toEqual({ col: 6, row: 4 });
  });

  it('places a cone with a direction and a sphere with a point', async () => {
    const { client, requests } = withRequests();
    await client.casts.useCreatureAction('c', 'e', 'hound', 'm#a', [], {
      direction: { dx: 1, dy: 0 },
    });
    await client.casts.useCreatureAction('c', 'e', 'hound', 'm#b', [], {
      origin: { col: 3, row: 2 },
    });
    expect(requests[0]['area']).toEqual({ case: 'direction', value: { dx: 1, dy: 0 } });
    expect(requests[1]['area']).toEqual({ case: 'origin', value: { col: 3, row: 2 } });
  });

  it('keeps the key on a retry of the same use, and takes a new one for another action', async () => {
    const { client, requests, answers } = withRequests();
    answers.push(new ConnectError('lost', Code.Unavailable), null, null);
    await expect(
      client.casts.useCreatureAction('c', 'e', 'hound', 'm#a', ['t1']),
    ).rejects.toBeInstanceOf(ConnectError);
    await client.casts.useCreatureAction('c', 'e', 'hound', 'm#a', ['t1']);
    await client.casts.useCreatureAction('c', 'e', 'hound', 'm#b', ['t1']);
    expect(requests[1]['idempotencyKey']).toBe(requests[0]['idempotencyKey']);
    expect(requests[2]['idempotencyKey']).not.toBe(requests[0]['idempotencyKey']);
  });
});

describe('a confirmed call of the client whose answer was lost', () => {
  const rules = [MasterRule.REACH];
  const lost = () => new ConnectError('lost', Code.Unavailable);
  type Client = ReturnType<typeof withRequests>['client'];
  const calls = [
    [
      'useCreatureAction',
      (c: Client, confirmed?: MasterRule[], action = 'm#a') =>
        c.casts.useCreatureAction('c', 'e', 'hound', action, ['t1'], null, confirmed),
    ],
    [
      'takeAction',
      (c: Client, confirmed?: MasterRule[], action = 'standard:dash') =>
        c.turn.takeAction(
          'c',
          'e',
          'hound',
          action,
          undefined,
          undefined,
          false,
          false,
          0,
          '',
          false,
          confirmed,
        ),
    ],
  ] as const;

  describe.each(calls)('%s', (_name, call) => {
    const sent = (r: Record<string, unknown>) => [r['confirmedRules'], r['idempotencyKey']];

    it('repeats the confirmed request with the same key, until it is answered', async () => {
      const { client, requests, answers } = withRequests();
      answers.push(lost(), new ConnectError('x', Code.DeadlineExceeded));
      await expect(call(client, rules)).rejects.toThrow();
      await expect(call(client)).rejects.toThrow();
      await call(client);
      expect(sent(requests[1])).toEqual(sent(requests[0]));
      expect(sent(requests[2])).toEqual(sent(requests[0]));
      await call(client);
      expect(requests[3]['confirmedRules'] ?? []).toEqual([]);
      expect(requests[3]['idempotencyKey']).not.toBe(requests[0]['idempotencyKey']);
    });

    it('leaves another action unconfirmed', async () => {
      const { client, requests, answers } = withRequests();
      answers.push(lost());
      await expect(call(client, rules)).rejects.toThrow();
      await call(client, undefined, 'm#other');
      expect(requests[1]['confirmedRules'] ?? []).toEqual([]);
    });

    it('is forgotten after a refusal of the server', async () => {
      const { client, requests, answers } = withRequests();
      answers.push(lost(), new ConnectError('no', Code.FailedPrecondition));
      await expect(call(client, rules)).rejects.toThrow();
      await expect(call(client)).rejects.toThrow();
      await call(client);
      expect(requests[2]['confirmedRules'] ?? []).toEqual([]);
    });
  });
});

describe('the refusal of a creature action', () => {
  it('says the creature has no such action, or that it is made with the sheet attack', () => {
    expect(
      blockedMessage({ reason: EncounterBlockedReason.CREATURE_ACTION_UNAVAILABLE } as never),
    ).toBe('A criatura não tem essa ação, ou ela se faz com ataque: use o ataque da ficha.');
  });
});
