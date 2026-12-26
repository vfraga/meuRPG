import { expect, type Page } from '@playwright/test';
import { test } from './diagnostics';

import { masterLog } from './combat-layout';
import { type Combatant, adjustVitalsRPC, brisa, brisaSheet, combatRPC, getEncounterRPC, passTurnsToAndWait } from './combat-support';
import { warning } from './master-warning-support';
import { waitForEncounterRevision } from './revision-support';
import { openSessionPage } from './live-session-support';
import { callRPC } from './support';
import { beginTheatreRPC, openLongShotTyping, secondPlayer, theatreTable } from './theatre-support';

// Who stands beside whom without a map (MR-025, RN-25, RN-20): a melee attack of the master marks the two, the player reads
// their own line only, a shot with the enemy beside is rolled with disadvantage, spending movement parts the two, the undo puts
// them back, and the distance of a shot is said by chips, with the warning beyond the range.

/** The combatant as the screen's own player reads it, with who stands beside it. */
type Beside = Combatant & { besideIds?: string[] };

async function pickTarget(page: Page, label: string): Promise<void> {
  await page.getByRole('combobox', { name: 'Alvo' }).click();
  await page.getByRole('option', { name: new RegExp(`^${label}`) }).click();
}

test(
  'sem mapa, um ataque corpo a corpo junta os dois, o tiro sai com desvantagem, o movimento separa e o desfazer devolve',
  { tag: ['@MR-025', '@RN-25', '@RN-20'] },
  async ({ browser }) => {
    test.setTimeout(300_000);
    const t = await theatreTable(browser, 'Juntos na estrada', { sheet: { weaponKeys: ['equipment:longsword', 'equipment:longbow'], armorKey: 'equipment:chain-mail' } });
    const { m, p, table, campaignId } = t;
    const other = await secondPlayer(browser, m, campaignId, brisa, brisaSheet);
    try {
      const started = await callRPC(m, 'meurpg.play.v1.CombatService/StartEncounter', {
        campaignId,
        idempotencyKey: crypto.randomUUID(),
        name: 'Emboscada na estrada',
        participants: [],
        monsters: [{ creatureKey: 'monster:goblin', count: 1 }],
        monstersHidden: false,
        mode: 'ENCOUNTER_MODE_THEATRE',
      });
      expect(started.ok(), await started.text()).toBeTruthy();
      await openSessionPage(m, campaignId);
      await openSessionPage(p, campaignId);
      const begun = await beginTheatreRPC(m, table, (await started.json()).encounter, { Goblin: 20, Toren: 12, Brisa: 5 });
      const id = (label: string): string => begun.combatants.find((c) => c.label === label)!.id;
      // A pair that is none of Toren's business: the other player's character beside the Goblin.
      const marked = await combatRPC(m, 'SetCombatantCover', {
        campaignId,
        encounterId: begun.id,
        combatantId: id('Brisa'),
        cover: 'COVER_DEGREE_NONE',
        setBeside: true,
        besideIds: [id('Goblin')],
      });
      await waitForEncounterRevision(m, marked);

      const panel = m.locator('app-cover-panel');
      const mine = p.locator('app-no-map-panel');
      await expect(mine.getByText('Ninguém junto de você.')).toBeVisible();

      // On a short phone the editor opens whole, its head under the app bar and not behind it.
      await m.setViewportSize({ width: 390, height: 640 });
      await m.getByRole('button', { name: 'Mudar onde Toren está' }).click();
      const bar = m.getByRole('banner');
      await expect(m.locator('app-where-editor').getByRole('button', { name: 'Salvar', exact: true })).toBeInViewport({ ratio: 1 });
      await expect
        .poll(async () => (await m.locator('app-where-editor').boundingBox())!.y - (await bar.boundingBox())!.height)
        .toBeGreaterThanOrEqual(0);
      await m.getByRole('button', { name: 'Cancelar' }).click();
      await m.setViewportSize({ width: 1280, height: 1000 });

      // The master's melee attack marks the two, and the card and the panel say so.
      await m.locator('label', { hasText: 'Cimitarra' }).click();
      await pickTarget(m, 'Toren');
      await expect(m.getByText('Corpo a corpo: ao rolar, o app marca Goblin e Toren como juntos.')).toBeVisible();
      await m.getByRole('button', { name: 'Rolar ataque' }).click();
      await expect(m.getByText('Goblin e Toren agora estão juntos.')).toBeVisible();
      await expect(mine.getByText('Junto de você: Goblin.')).toBeVisible();
      // The player reads their own line and no pair of another's.
      await expect(mine).not.toContainText('Brisa');
      const seen = (await getEncounterRPC(p, campaignId)).combatants as Beside[];
      expect(seen.find((c) => c.label === 'Toren')!.besideIds).toEqual([id('Goblin')]);
      for (const c of seen.filter((x) => x.label !== 'Toren')) {
        expect(c.besideIds ?? [], c.label).toEqual([]);
      }

      // Toren's turn: the Goblin is beside, so the shot is rolled with two d20s.
      const ended = await combatRPC(m, 'EndTurn', { campaignId, encounterId: begun.id, expectedCombatantId: id('Goblin'), discardPendingDamage: true });
      await waitForEncounterRevision([m, p], ended);
      await expect(panel.getByText('Junto de Toren e Brisa')).toBeVisible();
      await p.getByRole('button', { name: 'Atacar com Arco longo' }).first().click();
      await p.getByRole('radiogroup').getByText('Goblin', { exact: true }).click();
      const sheet = p.getByRole('dialog', { name: /Atacar com Arco longo/ });
      await expect(sheet.getByRole('note')).toContainText('Vocês estão juntos');
      await expect(sheet.getByText('Um inimigo a 1,5 m de quem ataca à distância: desvantagem')).toBeVisible();
      await sheet.getByRole('button', { name: 'Rolar 2d20 no app' }).click();
      await expect(sheet.getByText(/Acertou|Errou|Crítico/).first()).toBeVisible();
      await p.keyboard.press('Escape');
      await expect(sheet).toHaveCount(0);

      // Toren spends movement: out of everybody's side.
      await p.getByRole('button', { name: 'Gastar movimento' }).first().click();
      await p.getByRole('button', { name: 'Gastar 1,5 m' }).click();
      await expect(p.getByText('Toren saiu de perto de Goblin.')).toBeVisible();
      await expect(mine.getByText('Ninguém junto de você.')).toBeVisible();
      await expect(panel.getByText('Junto de Brisa')).toBeVisible();

      // The master takes the movement back, and the mark with it.
      await masterLog(m);
      await m.getByRole('button', { name: 'Desfazer última ação' }).first().click();
      await m.getByRole('button', { name: 'Desfazer', exact: true }).click();
      await expect(mine.getByText('Junto de você: Goblin.')).toBeVisible();
      await expect(panel.getByText('Junto de Toren e Brisa')).toBeVisible();

      // The Goblin's turn again, with the bow: the pair marked opens on "Junto".
      await passTurnsToAndWait(m, campaignId, 'Goblin', [m, p]);
      await m.locator('label', { hasText: 'Arco curto' }).click();
      await pickTarget(m, 'Toren');
      const far = m.getByRole('radiogroup', { name: 'Distância de Toren' });
      await expect(far.getByRole('radio', { name: /^Junto/ })).toBeChecked();

      // Beyond the range the master is warned before the dice.
      await far.getByRole('radio', { name: 'Além do alcance' }).click();
      await expect(m.getByText('Além do alcance. O app avisa antes de rolar.')).toBeVisible();
      // Brisa still stands beside the Goblin, so the bow rolls two d20s at any distance.
      await m.getByRole('button', { name: 'Rolar 2d20 no app' }).click();
      await expect(warning(m)).toContainText('mais de 96 m');
      await warning(m).getByRole('button', { name: 'Cancelar' }).click();
      await expect(warning(m)).toHaveCount(0);

      // "Longe" is rolled with disadvantage, and the two are beside each other no more.
      await far.getByRole('radio', { name: 'Longe' }).click();
      await expect(m.getByText('De 24 m a 96 m: desvantagem.')).toBeVisible();
      await m.getByRole('button', { name: 'Rolar 2d20 no app' }).click();
      await expect(mine.getByText('Ninguém junto de você.')).toBeVisible();
    } finally {
      await other.close();
      await t.done();
    }
  },
);

test(
  'sem mapa, com dois personagens junto do monstro, o "Alvo" dele começa no que está de pé e troca quando esse cai',
  { tag: ['@MR-014', '@MR-025'] },
  async ({ browser }) => {
    test.setTimeout(180_000);
    const t = await theatreTable(browser, 'Alvo de pé');
    const { m, table, campaignId } = t;
    const other = await secondPlayer(browser, m, campaignId, brisa, brisaSheet);
    try {
      const started = await callRPC(m, 'meurpg.play.v1.CombatService/StartEncounter', {
        campaignId,
        idempotencyKey: crypto.randomUUID(),
        name: 'Emboscada na estrada',
        participants: [],
        monsters: [{ creatureKey: 'monster:goblin', count: 1 }],
        monstersHidden: false,
        mode: 'ENCOUNTER_MODE_THEATRE',
      });
      expect(started.ok(), await started.text()).toBeTruthy();
      const begun = await beginTheatreRPC(m, table, (await started.json()).encounter, { Goblin: 20, Toren: 12, Brisa: 5 });
      const id = (label: string): string => begun.combatants.find((c) => c.label === label)!.id;
      // Toren is the first of the list and at 0 hit points. The fall takes him from everybody's side, so the master's word comes after it.
      await adjustVitalsRPC(m, campaignId, table.characterId, { hitPointsCurrent: 0 });
      for (const label of ['Toren', 'Brisa']) {
        await combatRPC(m, 'SetCombatantCover', {
          campaignId,
          encounterId: begun.id,
          combatantId: id(label),
          cover: 'COVER_DEGREE_NONE',
          setBeside: true,
          besideIds: [id('Goblin')],
        });
      }
      await openSessionPage(m, campaignId);
      const target = m.locator('app-npc-card').getByRole('combobox', { name: 'Alvo' });
      await expect(target).toContainText('Brisa');
      await expect(m.locator('app-cover-panel').getByText('Junto de Goblin')).toHaveCount(2);
      // Toren stands again and Brisa falls: the target goes with the combat.
      await adjustVitalsRPC(m, campaignId, table.characterId, { hitPointsCurrent: 10 });
      await adjustVitalsRPC(m, campaignId, other.characterId, { hitPointsCurrent: 0 });
      await expect(target).toContainText('Toren');
    } finally {
      await other.close();
      await t.done();
    }
  },
);

test(
  'sem mapa, num celular curto, quem digita os dois d20 vê a distância, o modo, os campos e o "Confirmar"',
  { tag: ['@MR-025', '@RN-25'] },
  async ({ browser }) => {
    test.setTimeout(180_000);
    const { sheet, done } = await openLongShotTyping(browser, 'Tiro no celular curto');
    try {
      const fields = sheet.getByRole('textbox');
      await fields.nth(0).fill('14');
      await fields.nth(1).fill('9');

      const confirm = sheet.getByRole('button', { name: /^Confirmar/ });
      await expect(confirm).toBeInViewport({ ratio: 1 });
      // The end of the chips' line: the target and the first chips are above the body's shadow (nm-05 state 13).
      await expect(sheet.getByRole('radio', { name: 'Além do alcance' })).toBeInViewport();
      for (const shown of [
        sheet.getByText('De 45 m a 180 m: desvantagem.'),
        sheet.locator('label', { hasText: 'Desvantagem' }),
        fields.nth(0),
        fields.nth(1),
      ]) {
        await expect(shown).toBeInViewport({ ratio: 1 });
      }
      // The fields are above the buttons that stay at the foot, not under them.
      const field = (await fields.nth(1).boundingBox())!;
      expect(field.y + field.height).toBeLessThanOrEqual((await confirm.boundingBox())!.y);
    } finally {
      await done();
    }
  },
);
