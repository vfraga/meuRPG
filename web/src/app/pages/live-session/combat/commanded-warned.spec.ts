// "Gastar movimento" on a commanded creature, past a rule (#874).
import { MasterRule } from '../../../../gen/meurpg/play/v1/rule_warning_pb';
import { nadia, canhao, fight } from '../../../core/combat/commanded-testing';
import { CombatState } from '../../../core/combat/combat-state';
import type { MasterWarning } from '../../../shared/rule-warning/master-warning';
import { spendWarned } from './commanded-warned';

/** A warning that the master confirms: the call goes once, then again with the rules and another key. */
const confirms = {
  send: async (_s: unknown, key: string, send: (r: unknown, k: string) => Promise<unknown>) => {
    await send(undefined, key);
    return send([MasterRule.BONUS_ACTION_USED], 'other');
  },
} as unknown as MasterWarning;

async function spend(id: string) {
  const state = new CombatState();
  state.apply(fight([nadia(), canhao()]));
  const sent: unknown[][] = [];
  const moves = {
    spendMovement: async (...args: unknown[]) => {
      sent.push(args);
      return {} as never;
    },
  };
  const at = { campaignId: 'camp', encounterId: 'enc', combatantId: id, state };
  await spendWarned(confirms, moves, at, { distanceFt: 5, key: 'k' });
  return sent;
}

describe('spendWarned', () => {
  it('confirms the rules of a commanded creature', async () => {
    const sent = await spend('c');
    expect(sent.map((a) => a.slice(4))).toEqual([
      ['k', undefined],
      ['other', undefined, [MasterRule.BONUS_ACTION_USED]],
    ]);
  });

  it('sends any other combatant as before, with no rules', async () => {
    const sent = await spend('b');
    expect(sent.map((a) => a.slice(4))).toEqual([['k', undefined]]);
  });
});
