// The master acting for the owner of a commanded creature (#874): the owner's page, with the warning instead of a refusal.
import { Code, ConnectError } from '@connectrpc/connect';
import { create } from '@bufbuild/protobuf';

import {
  CombatantKind,
  CombatantSide,
  type Encounter,
  GetTurnOptionsResponseSchema,
} from '../../../../gen/meurpg/play/v1/combat_pb';
import {
  MasterRule,
  MasterRuleWarningSchema,
} from '../../../../gen/meurpg/play/v1/rule_warning_pb';
import { DisabledReasonCode, TurnOptionsSchema } from '../../../../gen/meurpg/rules/v1/rules_pb';
import { combatant, encounter } from '../../../core/combat/combat-testing';
import { flat } from '../../../core/creatures/creatures-testing';
import { mountCombatView } from './combat-view-testing';

const nadia = (over = {}) =>
  combatant({
    id: 'b',
    label: 'Nádia',
    kind: CombatantKind.PLAYER,
    side: CombatantSide.PARTY,
    characterId: 'char-b',
    initiative: 12,
    ...over,
  });
const canhao = (over = {}) =>
  combatant({
    id: 'c',
    label: 'Canhão',
    kind: CombatantKind.CREATURE,
    ownerCharacterId: 'char-b',
    actsOnOwnerBonus: true,
    hitPointsCurrent: 25,
    monsterKey: 'monster:canhao',
    conditions: ['condition:prone'],
    standUpCostDft: 75,
    movementLeftDft: 150,
    speedDft: 150,
    ...over,
  });
const at = (over = {}, revision = 1) =>
  encounter({ revision, currentCombatantId: 'b', combatants: [nadia(), canhao(over)] });
const spent = { commandBlock: DisabledReasonCode.BONUS_ACTION_USED };
const options = () =>
  create(GetTurnOptionsResponseSchema, {
    options: create(TurnOptionsSchema, {
      featureActions: [
        {
          action: { key: 'x#sinal', namePt: 'Clarão de Aviso' },
          textPt: 'Uma luz sobe.',
          enabled: false,
          reason: { code: DisabledReasonCode.BONUS_ACTION_USED },
        },
      ],
    }),
  });
const warned = () =>
  new ConnectError('past a rule', Code.FailedPrecondition, undefined, [
    {
      desc: MasterRuleWarningSchema,
      value: create(MasterRuleWarningSchema, { rules: [MasterRule.BONUS_ACTION_USED] }),
    },
  ]);
/** Refuses the first call with the warning, then answers the combat. */
const warnsOnce = (enc: Encounter) => {
  let asked = false;
  return () => {
    if (!asked) {
      asked = true;
      throw warned();
    }
    return enc;
  };
};
const settle = async (f: { detectChanges(): void; whenStable(): Promise<unknown> }) => {
  f.detectChanges();
  await f.whenStable();
  f.detectChanges();
};

function mount(enc: Encounter, more: Partial<Parameters<typeof mountCombatView>[0]> = {}) {
  return mountCombatView({
    enc,
    master: true,
    creatures: { statBlock: async () => ({ armorClass: 18 }) },
    turnOptions: (id) => (id === 'c' ? options() : undefined),
    ...more,
  });
}

async function actingOnCannon(m: ReturnType<typeof mount>) {
  m.view.actFor.set('b');
  await settle(m.fixture);
  m.view.tabId.set('c');
  await settle(m.fixture);
  return m.el.querySelector('app-creature-block')!;
}

describe('CombatView: the master acting for the owner of a commanded creature (#874)', () => {
  it('has the tabs only while he acts for the owner', async () => {
    const m = mount(at());
    await settle(m.fixture);
    expect(m.el.querySelector('app-mine-tabs')).toBeNull();
    const block = await actingOnCannon(m);
    const tabs = m.el.querySelector('app-mine-tabs [role="tablist"]')!;
    expect(tabs.getAttribute('aria-label')).toBe('O que Nádia joga');
    expect(flat(tabs)).toContain('Vez de Nádia · 12');
    expect(flat(tabs)).toContain('Com o bônus de Nádia');
    expect(flat(tabs)).not.toMatch(/\bsua\b|\bseu\b/i);
    expect(flat(m.el.querySelector('app-creature-hero')!)).toContain(
      'O Canhão age com a ação bônus de Nádia',
    );
    expect(flat(block)).toContain(
      'Atacar, usar uma ação ou levantar-se gasta a ação bônus de Nádia.',
    );
    expect(flat(block)).not.toMatch(/\bsua\b|\bseu\b/);
    m.view.actFor.set(null);
    await settle(m.fixture);
    expect(m.el.querySelector('app-mine-tabs')).toBeNull();
    expect(m.el.querySelector('app-creature-block')).toBeNull();
  });

  it('keeps the rows on where the server only warns, and confirms the text action', async () => {
    const enc = at(spent);
    const answer = warnsOnce(enc);
    const m = mount(enc, { api: { useCreatureAction: () => ({ encounter: answer() }) } });
    const block = await actingOnCannon(m);
    const use = [...block.querySelectorAll('button')].find((b) => flat(b) === 'Usar')!;
    expect(use.disabled).toBe(false);
    use.click();
    await settle(m.fixture);
    m.opened.at(-1)!.close(true);
    await settle(m.fixture);
    const calls = m.callsOf('useCreatureAction');
    expect(calls).toHaveLength(2);
    expect(calls[0].args[6]).toBeUndefined();
    expect(calls[1].args[6]).toEqual([MasterRule.BONUS_ACTION_USED]);
  });

  it('confirms the warning of standing up', async () => {
    const enc = at(spent);
    const answer = warnsOnce(enc);
    const m = mount(enc, { api: { standUp: answer } });
    await actingOnCannon(m);
    void m.view.standUp('c');
    await settle(m.fixture);
    m.opened.at(-1)!.close(true);
    await settle(m.fixture);
    expect(m.callsOf('standUp').map((c) => c.args[3])).toEqual([
      undefined,
      [MasterRule.BONUS_ACTION_USED],
    ]);
  });

  it('sends no rules for any other combatant', async () => {
    const m = mount(at());
    m.view.actFor.set('b');
    await settle(m.fixture);
    await m.view.standUp('b');
    expect(m.callsOf('standUp')[0].args).toEqual(['c', 'enc', 'b']);
  });
});
