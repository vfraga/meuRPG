import { expect, type Page } from '@playwright/test';
import { createEntryRPC } from './content-support';

/**
 * A table feature of the druid whose summon acts with its owner's bonus action (#874), with its creature: a "Canhão"
 * with one attack ("Disparo") and one action of text ("Clarão de Aviso"). Every name is invented. `player` is on the
 * character's page with the session open, and casts the feature there: the creature is theirs when this returns.
 */
export async function summonCannon(
  master: Page,
  player: Page,
  campaignId: string,
  characterId: string,
  // The feature's uses and the summon's own fields, for a spec that needs other numbers.
  { uses = '2', summon = {} }: { uses?: string; summon?: Record<string, unknown> } = {},
): Promise<void> {
  const cannon = await createEntryRPC(master, campaignId, 'tableCreature', {
    namePt: 'Canhão',
    baseKey: 'monster:animated-armor',
    hitPoints: 25,
    attacks: [{ namePt: 'Disparo', rangeFt: 120, diceCount: 2, diceSides: 8, damageType: 'damage-type:force', toHit: 'prof()', damageBonus: '' }],
    textActions: [{ namePt: 'Clarão de Aviso', textPt: 'O canhão acende uma luz que todos veem.' }],
  });
  await createEntryRPC(master, campaignId, 'tableClassFeature', {
    namePt: 'Canhão de Guarda',
    descPt: ['Um canhão atende ao seu chamado.'],
    classKey: 'class:druid',
    level: 1,
    effects: [{ type: 'resource', resource: 'cargas', max: uses, recharge: 'long_rest' }],
    summon: {
      creatureKeys: [cannon],
      count: '1',
      maxLive: 1,
      resourceKey: 'cargas',
      commandRangeFt: 60,
      turnMode: 'TABLE_SUMMON_TURN_MODE_OWNER_BONUS_ACTION',
      replaces: 'TABLE_SUMMON_REPLACES_NONE',
      duration: { kind: 'SPELL_DURATION_KIND_TIMED', amount: 1, unit: 'SPELL_DURATION_UNIT_HOUR' },
      ...summon,
    },
  });
  await player.goto(`/campaigns/${campaignId}/characters/${characterId}`);
  const panel = player.locator('app-creatures-panel');
  await panel.getByRole('button', { name: 'Canhão de Guarda' }).click();
  const sheet = player.getByRole('dialog', { name: 'Canhão de Guarda' }).or(player.locator('mat-bottom-sheet-container'));
  await sheet.locator('app-creature-choice-list label.row', { hasText: 'Canhão' }).click();
  await sheet.getByRole('button', { name: 'Conjurar Canhão de Guarda', exact: true }).click();
  await expect(panel.getByRole('status')).toContainText('A criatura chegou.');
}
