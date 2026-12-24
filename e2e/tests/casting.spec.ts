import { expect, type Page } from '@playwright/test';
import { test } from './diagnostics';

import { adjustVitalsRPC, getEncounterRPC } from './combat-support';
import { addEffectRPC } from './effects-support';
import { castSheet, openCastOf, pickChoice, pickSlotRadio, pickTargetOf, tableForCasting, tableForHealing, shareRays, tableForRays } from './casting-support';
import { endOpenSessionRPC, openSessionPage } from './live-session-support';
import { newSignedInContext } from './support';

// MR-048 (casting outside a combat), RN-32 (what a cast does and who reads it) and RN-10 (the master reads every
// cast, a player what they may). Setup goes through the API; every test makes its own campaign.

test(
  'a jogadora conjura Armadura Arcana em si, vê a CA e encerra a magia depois de confirmar',
  { tag: ['@MR-048', '@RN-32'] },
  async ({ browser }) => {
    const masterContext = await newSignedInContext(browser, 'Mestre Teste');
    const playerContext = await newSignedInContext(browser, 'Jogador Teste');
    let campaignId = '';
    const master = await masterContext.newPage();
    try {
      const player = await playerContext.newPage();
      await master.goto('/');
      await player.goto('/');
      const table = await tableForCasting(master, player, `Armadura ${Date.now()}`);
      campaignId = table.campaignId;

      await openSessionPage(player, campaignId);
      const sheet = await openCastOf(player, 'Armadura Arcana');
      await pickSlotRadio(sheet, '1º nível');
      await pickTargetOf(sheet, 'Pensantus');
      await sheet.getByRole('button', { name: 'Conjurar Armadura Arcana em Pensantus' }).click();
      await expect(sheet.getByText(/CA \d+ \(13 \+ Destreza\)/)).toBeVisible();
      await sheet.getByRole('button', { name: 'Fechar' }).last().click();

      // The spell lasts: "dura 8 horas" is game time, and the note says what ends it.
      const panel = player.locator('app-casting-panel');
      await expect(panel.getByText('Magias ativas')).toBeVisible();
      await expect(panel.getByText('dura 8 horas')).toBeVisible();
      await expect(panel.getByText(/descanso longo do mestre/)).toBeVisible();

      // "Encerrar" asks first; Cancelar has the focus.
      await panel.getByRole('button', { name: 'Encerrar' }).click();
      const confirm = player.locator('app-cast-confirm-sheet');
      await expect(confirm.getByText('Encerrar Armadura Arcana de Pensantus?')).toBeVisible();
      await expect(confirm.getByRole('button', { name: 'Cancelar' })).toBeFocused();
      await confirm.getByRole('button', { name: 'Encerrar', exact: true }).click();
      await expect(panel.getByText('Magias ativas')).toBeHidden();
    } finally {
      await endOpenSessionRPC(master, campaignId);
      await masterContext.close();
      await playerContext.close();
    }
  },
);

test(
  'um ritual de 11 minutos fica conjurando até o mestre concluir a conjuração',
  { tag: ['@MR-048', '@RN-32'] },
  async ({ browser }) => {
    const masterContext = await newSignedInContext(browser, 'Mestre Teste');
    const playerContext = await newSignedInContext(browser, 'Jogador Teste');
    let campaignId = '';
    const master = await masterContext.newPage();
    try {
      const player = await playerContext.newPage();
      await master.goto('/');
      await player.goto('/');
      const table = await tableForCasting(master, player, `Ritual ${Date.now()}`);
      campaignId = table.campaignId;

      await openSessionPage(player, campaignId);
      await openSessionPage(master, campaignId, 'grupo');
      const sheet = await openCastOf(player, 'Alarme');
      await pickChoice(sheet, 'Como ritual');
      await expect(sheet.getByText('1 minuto + 10 = 11 minutos')).toBeVisible();
      await expect(sheet.locator('app-slot-picker')).toHaveCount(0);
      await sheet.getByRole('button', { name: 'Começar o ritual' }).click();
      await expect(sheet.getByText(/Um ritual não gasta espaço de magia/)).toBeVisible();
      await sheet.getByRole('button', { name: 'Fechar' }).last().click();

      const mine = player.locator('app-casting-panel');
      await expect(mine.getByText('Esperando o mestre concluir')).toBeVisible();
      await expect(mine.getByRole('button', { name: 'Concluir conjuração' })).toHaveCount(0);

      // The master sees the queue and completes the cast; the player's panel follows on its own.
      const queue = master.locator('app-casting-panel');
      await expect(queue.getByText(/conjura Alarme como ritual\./)).toBeVisible();
      await queue.getByRole('button', { name: 'Concluir conjuração' }).click();
      await expect(mine.getByText('Magias ativas')).toBeVisible();
      await expect(mine.getByText('dura 8 horas')).toBeVisible();
      await expect(castSheet(player)).toHaveCount(0);
    } finally {
      await endOpenSessionRPC(master, campaignId);
      await masterContext.close();
      await playerContext.close();
    }
  },
);

// #944: the dice a physical-dice table rolls follow the level of the slot, not the spell's own.
test(
  'numa mesa de dados físicos, Curar Ferimentos com um espaço de 3º nível pede 3d8 e aplica a soma digitada',
  { tag: ['@MR-048', '@RN-32'] },
  async ({ browser }) => {
    const masterContext = await newSignedInContext(browser, 'Mestre Teste');
    const playerContext = await newSignedInContext(browser, 'Jogador Teste');
    let campaignId = '';
    const master = await masterContext.newPage();
    try {
      const player = await playerContext.newPage();
      await master.goto('/');
      await player.goto('/');
      const table = await tableForHealing(master, player, `Cura ${Date.now()}`);
      campaignId = table.campaignId;
      await adjustVitalsRPC(master, campaignId, table.characterId, { hitPointsCurrent: 1 });

      await openSessionPage(player, campaignId);
      const sheet = await openCastOf(player, 'Curar Ferimentos');
      await pickSlotRadio(sheet, '1º nível');
      await expect(sheet.getByText('Role 1d8 para Curar Ferimentos: some os dados')).toBeVisible();
      await expect(sheet.getByText('Digite a soma dos dados, de 1 a 8.')).toBeVisible();
      await pickSlotRadio(sheet, '3º nível');
      await expect(sheet.getByText('Role 3d8 para Curar Ferimentos: some os dados')).toBeVisible();
      await expect(sheet.getByText('Digite a soma dos dados, de 3 a 24.')).toBeVisible();
      await pickTargetOf(sheet, 'Brisa');

      // 20 is above the 1d8 maximum, so only the 3d8 of the 3rd-level slot accepts it. Healed: 20 + Wisdom 3 + Disciple of Life (2 + 3).
      await sheet.getByLabel('Role 3d8 para Curar Ferimentos: some os dados').fill('20');
      await sheet.getByRole('button', { name: 'Confirmar' }).click();
      await expect(sheet.getByText('Brisa recuperou 28 PV.')).toBeVisible();
    } finally {
      await endOpenSessionRPC(master, campaignId);
      await masterContext.close();
      await playerContext.close();
    }
  },
);

/** The result of three rays typed 20 and 20 at Goblin 1 and 1 at Goblin 2, under the dialog's name once the spell is cast. */
async function expectTwoCritsAndANaturalOne(player: Page): Promise<void> {
  const done = player.getByRole('dialog', { name: 'Você conjurou Raio Ardente' });
  const first = done.getByRole('region', { name: 'Goblin 1', exact: true });
  await expect(first.locator('.pill')).toHaveText([/Crítico\s*$/, /Crítico\s*$/]);
  await expect(first.getByText('20 + 6 = 26', { exact: true })).toHaveCount(2);
  const second = done.getByRole('region', { name: 'Goblin 2', exact: true });
  await expect(second.locator('.pill')).toHaveText([/Errou · 1 natural\s*$/]);
  await expect(second.getByText('1 + 6 = 7', { exact: true })).toHaveCount(1);
}

// #947: a spell of several attack rolls takes a typed d20 for each ray.
test(
  'numa mesa de dados físicos, o Raio Ardente pede o d20 de cada raio, em dois alvos, e um deles erra',
  { tag: ['@MR-048', '@RN-18'] },
  async ({ browser }) => {
    const masterContext = await newSignedInContext(browser, 'Mestre Teste');
    const playerContext = await newSignedInContext(browser, 'Jogador Teste');
    let campaignId = '';
    const master = await masterContext.newPage();
    try {
      const player = await playerContext.newPage();
      await master.goto('/');
      await player.goto('/');
      const table = await tableForRays(master, player, `Raios ${Date.now()}`);
      campaignId = table.campaignId;
      await openSessionPage(player, campaignId);

      const sheet = await shareRays(player);
      await expect(sheet.getByText('Um d20 para cada raio, na ordem dos raios (1 a 20 cada).')).toBeVisible();
      await expect(sheet.getByText('Faltam o d20 do raio 1, o do raio 2 e o do raio 3.')).toBeVisible();
      const confirm = sheet.getByRole('button', { name: 'Confirmar os 3 raios' });
      await expect(confirm).toHaveAttribute('aria-disabled', 'true');

      // A 20 always hits and a 1 always misses, whatever the target's armour.
      await sheet.getByLabel('d20 do raio 1, Goblin 1').fill('20');
      await sheet.getByLabel('d20 do raio 2, Goblin 1').fill('20');
      await sheet.getByLabel('d20 do raio 3, Goblin 2').fill('1');
      await confirm.click();

      await expectTwoCritsAndANaturalOne(player);
    } finally {
      await endOpenSessionRPC(master, campaignId);
      await masterContext.close();
      await playerContext.close();
    }
  },
);

// #947: Zombaria Viciosa gives disadvantage to the caster's next attack roll alone, so the rays after the first take one d20,
// which the sheet learns from the server's refusal.
test(
  'numa mesa de dados físicos, com Zombaria Viciosa no conjurador, os raios depois do primeiro pedem um d20 só',
  { tag: ['@MR-048', '@RN-18'] },
  async ({ browser }) => {
    const masterContext = await newSignedInContext(browser, 'Mestre Teste');
    const playerContext = await newSignedInContext(browser, 'Jogador Teste');
    let campaignId = '';
    const master = await masterContext.newPage();
    try {
      const player = await playerContext.newPage();
      await master.goto('/');
      await player.goto('/');
      const table = await tableForRays(master, player, `Zombaria ${Date.now()}`);
      campaignId = table.campaignId;
      const encounter = await getEncounterRPC(master, campaignId);
      const caster = encounter.combatants.find((c) => c.label === 'Pensantus')!;
      await addEffectRPC(master, campaignId, encounter.id, 'spell:vicious-mockery', [caster.id]);
      await openSessionPage(player, campaignId);

      const sheet = await shareRays(player);
      await expect(sheet.getByText('Dois d20 para cada raio, na ordem em que saíram (1 a 20 cada).')).toBeVisible();
      const fields = sheet.getByRole('list', { name: 'O d20 de cada raio' }).getByRole('textbox');
      await expect(fields).toHaveCount(6);
      // Tapped away and back to the suggestion: it goes as no mode, so no ray after the first is asked a reason.
      const modes = sheet.getByRole('radiogroup', { name: 'Como rolar o d20' });
      await modes.getByText('Normal', { exact: true }).click();
      await modes.getByText('Desvantagem', { exact: true }).click();
      await expect(fields).toHaveCount(6);
      for (const [i, face] of ['20', '20', '20', '20', '1', '1'].entries()) {
        await fields.nth(i).fill(face);
      }
      const confirm = sheet.getByRole('button', { name: 'Confirmar os 3 raios' });
      await confirm.click();

      await expect(sheet.getByRole('alert')).toHaveText(/Os raios 2 e 3 levam só um d20 cada: digite de novo\.$/);
      await expect(fields).toHaveCount(4);
      await expect(fields.nth(2)).toBeFocused();
      await sheet.getByLabel('d20 do raio 2, Goblin 1', { exact: true }).fill('20');
      await sheet.getByLabel('d20 do raio 3, Goblin 2', { exact: true }).fill('1');
      await confirm.click();

      await expectTwoCritsAndANaturalOne(player);
    } finally {
      await endOpenSessionRPC(master, campaignId);
      await masterContext.close();
      await playerContext.close();
    }
  },
);
