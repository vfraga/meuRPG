import { create } from '@bufbuild/protobuf';
import { of } from 'rxjs';

import { DiceMode, DicePreference } from '../../../../gen/meurpg/campaigns/v1/campaigns_pb';
import {
  GetTurnOptionsResponseSchema,
  OpportunityOfferSchema,
  TargetInReachSchema,
} from '../../../../gen/meurpg/play/v1/combat_pb';
import {
  AttackKind,
  AttackSchema,
  TurnOptionsSchema,
} from '../../../../gen/meurpg/rules/v1/rules_pb';
import { CombatState } from '../../../core/combat/combat-state';
import { combatant, encounter } from '../../../core/combat/combat-testing';
import type { AttackSheetData } from './attack-sheet/attack-sheet';
import type { CombatSheetsContext } from './combat-sheets-context';
import { ReactionSheets } from './reaction-sheets';

const sword = create(AttackSchema, {
  key: 'attack:sword',
  name: 'Sword',
  namePt: 'Espada longa',
  kind: AttackKind.WEAPON,
});
const offer = create(OpportunityOfferSchema, {
  id: 'o1',
  reactorId: 't',
  moverId: 'm',
  moverLabel: 'Arquimago',
});
const row = (combatantId: string) =>
  create(TargetInReachSchema, { combatantId, duplicates: 2, duplicateFrom: 8 });

function opened(attackTargets: { attackKey: string; ids: string[] }[]): AttackSheetData {
  const configs: { data: AttackSheetData }[] = [];
  const dialog = {
    open: (_c: unknown, config: { data: AttackSheetData }) => {
      configs.push(config);
      return { afterClosed: () => of(undefined) };
    },
  };
  const enc = encounter({ combatants: [combatant({ id: 't', label: 'Toren' })] });
  const ctx = {
    dialog,
    bottomSheet: {},
    campaignId: () => 'c',
    encounter: () => enc,
    isMaster: () => false,
    state: () => new CombatState(),
    diceMode: () => DiceMode.PLAYERS_CHOOSE,
    preference: () => DicePreference.APP,
  } as unknown as CombatSheetsContext;
  const options = create(GetTurnOptionsResponseSchema, {
    options: create(TurnOptionsSchema, { attacks: [{ attack: sword }] }),
    attackTargets: attackTargets.map((a) => ({ attackKey: a.attackKey, targets: a.ids.map(row) })),
  });
  new ReactionSheets(ctx, () => undefined).opportunityAttack(offer, sword.key, options, false);
  return configs[0].data;
}

describe("ReactionSheets.opportunityAttack: the mover's row", () => {
  it('hands the row of the mover in this attack, so its duplicates are known', () => {
    const data = opened([
      { attackKey: 'attack:bow', ids: ['m'] },
      { attackKey: sword.key, ids: ['x', 'm'] },
    ]);
    expect(data.targets.map((t) => [t.combatantId, t.duplicates])).toEqual([['m', 2]]);
  });

  it('hands none when the row is missing', () => {
    expect(opened([{ attackKey: sword.key, ids: ['x'] }]).targets).toEqual([]);
  });
});
