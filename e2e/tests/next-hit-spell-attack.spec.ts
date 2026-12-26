import { expect, type Locator } from '@playwright/test';
import { test } from './diagnostics';

import { beginAttackCombatRPC, combatRPC, passTurnsToAndWait, pensantusCasting, tableForCombat } from './combat-support';
import { createEntryRPC, hitSpellBody, spellBody } from './content-support';
import { endOpenSessionRPC, openSessionPage } from './live-session-support';
import { newSignedInContext, openActionTab, pensantus, viaTargetList } from './support';

// A marked-target hit effect that says `spellAttacks` counts on the caster's spell attacks. "Selo de Penumbra" (1d6 necrotic, an hour of
// concentration) marks Goblin 1; on later turns Raio de Fogo (the attack sheet, as the app offers an attack cantrip in a combat) and a
// table spell with a ranged attack (the cast sheet) hit it, and the damage rolled in the app lists the mark's part beside the spell's own.

test.describe.configure({ timeout: 240_000 });

/** The big number of a damage and the totals written on its part lines, read from the page. */
async function numbersOf(big: Locator, parts: Locator[]): Promise<{ total: number; sum: number }> {
  const written = await Promise.all(parts.map((line) => line.innerText()));
  const sum = written.reduce((n, text) => n + Number(/= (\d+)\s*$/.exec(text)![1]), 0);
  return { total: Number(/^\s*(\d+)/.exec(await big.innerText())![1]), sum };
}

test(
  'o dano de um ataque de magia no alvo marcado lista a parte da marca, e as partes somam o total',
  { tag: ['@MR-025', '@MR-048', '@RN-22', '@RN-23'] },
  async ({ browser }) => {
    const master = await newSignedInContext(browser, 'Mestre Teste', { viewport: { width: 1280, height: 900 } });
    const player = await newSignedInContext(browser, 'Jogador Teste', { viewport: { width: 1280, height: 900 } });
    const m = await master.newPage();
    const p = await player.newPage();
    let campaignId = '';
    try {
      await Promise.all([m.goto('/'), p.goto('/')]);
      const sheet: Record<string, unknown> = { ...pensantusCasting };
      const table = await tableForCombat(m, p, `Marca no ataque de magia ${Date.now()}`, true, true, {
        sheet,
        // The goblin lives through both hits.
        goblinHitPoints: 60,
        before: async (id, owner) => {
          const mark = await createEntryRPC(
            owner,
            id,
            'tableSpell',
            hitSpellBody(
              'Selo de Penumbra',
              { trigger: 'TABLE_HIT_TRIGGER_MARKED_TARGET', spellAttacks: true, die: 6, dice: 1, perSlotDice: 0, maxDice: 0, damageType: 'damage-type:necrotic', save: '', onFailConditions: [], conditionDuration: '' },
              {
                level: 1,
                duration: { kind: 'SPELL_DURATION_KIND_TIMED', amount: 1, unit: 'SPELL_DURATION_UNIT_HOUR', upTo: true },
                target: { kind: 'TABLE_SPELL_TARGET_KIND_CREATURE' },
                range: { kind: 'SPELL_RANGE_KIND_RANGED', distanceFt: 60 },
              },
            ),
          );
          const shard = await createEntryRPC(owner, id, 'tableSpell', spellBody('Farpa de Breu'));
          sheet.knownSpellKeys = [...pensantusCasting.knownSpellKeys, mark, shard];
          sheet.preparedSpellKeys = [...pensantusCasting.preparedSpellKeys, mark, shard];
          return pensantus;
        },
      });
      campaignId = table.campaignId;
      const enc = await beginAttackCombatRPC(m, table, { Pensantus: 20, 'Capitão Goblin': 15, 'Goblin 1': 5, 'Goblin 2': 4 });
      const endTurn = async () => {
        const casterId = enc.combatants.find((c) => c.label === 'Pensantus')!.id;
        await combatRPC(m, 'EndTurn', { campaignId, encounterId: enc.id, expectedCombatantId: casterId, discardPendingDamage: true });
        await passTurnsToAndWait(m, campaignId, 'Pensantus', p);
      };

      // Turn 1: the mark on Goblin 1.
      await openSessionPage(p, campaignId);
      await openActionTab(p, 'Magias');
      await p.getByRole('button', { name: 'Conjurar Selo de Penumbra' }).click();
      const marking = p.getByRole('dialog', { name: 'Conjurar Selo de Penumbra' });
      await viaTargetList(p, marking);
      await marking.locator('label', { hasText: 'Goblin 1' }).click();
      await marking.getByRole('button', { name: 'Conjurar Selo de Penumbra' }).click();
      await p.getByRole('dialog', { name: 'Você conjurou Selo de Penumbra' }).getByRole('button', { name: 'Voltar à sua vez' }).click();
      await openActionTab(p, 'Ataques');
      const card = p.getByTestId('hit-effect-card').filter({ has: p.getByRole('heading', { name: 'Selo de Penumbra no Goblin 1' }) });
      await expect(card).toContainText('Cada golpe com arma ou ataque de magia no Goblin 1: +1d6 necrótico.');

      // Turn 2: Raio de Fogo.
      await endTurn();
      await openActionTab(p, 'Ataques');
      await p.getByRole('button', { name: /^Atacar com Raio de Fogo/ }).click();
      const bolt = p.getByRole('dialog', { name: /Atacar com Raio de Fogo/ });
      await viaTargetList(p, bolt);
      await bolt.locator('label', { hasText: 'Goblin 1' }).click();
      await p.getByRole('button', { name: 'Digitar o resultado' }).click();
      await p.getByLabel(/Role 1d20/).fill('15');
      await p.getByRole('button', { name: 'Confirmar 15' }).click();
      await p.getByRole('button', { name: /^Rolar .+ no app$/ }).click();
      const struck = p.locator('app-attack-result');
      const boltPart = struck.getByRole('listitem').filter({ hasText: /^\s*Raio de Fogo 1d10/ });
      const boltMark = struck.getByRole('listitem').filter({ hasText: /^\s*Selo de Penumbra 1d6/ });
      await expect(boltPart).toHaveCount(1);
      await expect(boltMark).toHaveCount(1);
      const boltTotal = struck.locator('.part').filter({ has: p.locator('.part__cap', { hasText: /^Dano$/ }) }).locator('.part__num');
      const first = await numbersOf(boltTotal, [boltPart, boltMark]);
      expect(first.sum).toBe(first.total);
      await p.getByRole('button', { name: 'Voltar à sua vez' }).click();

      // Turn 3: a spell with an attack roll, on the cast sheet.
      await endTurn();
      await openActionTab(p, 'Magias');
      await p.getByRole('button', { name: 'Conjurar Farpa de Breu' }).click();
      const casting = p.getByRole('dialog', { name: 'Conjurar Farpa de Breu' });
      await viaTargetList(p, casting);
      await casting.locator('label', { hasText: 'Goblin 1' }).click();
      await p.getByRole('button', { name: 'Digitar o resultado' }).click();
      await p.getByLabel(/Role 1d20 para Farpa de Breu/).fill('15');
      await p.getByRole('button', { name: 'Confirmar 15' }).click();
      await p.getByRole('button', { name: /^Rolar .+ no app$/ }).click();
      const result = p.locator('app-cast-result').getByRole('region', { name: 'Goblin 1', exact: true });
      const shardPart = result.locator('.tg__line', { hasText: /^\s*Farpa de Breu 2d8/ });
      const shardMark = result.locator('.tg__line', { hasText: /^\s*Selo de Penumbra 1d6/ });
      await expect(shardPart).toHaveCount(1);
      await expect(shardMark).toHaveCount(1);
      const second = await numbersOf(result.locator('.tg__sum'), [shardPart, shardMark]);
      expect(second.sum).toBe(second.total);
    } finally {
      await endOpenSessionRPC(m, campaignId);
      await master.close();
      await player.close();
    }
  },
);
