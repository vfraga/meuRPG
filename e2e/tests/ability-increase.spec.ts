import { expect, type Browser, type Page } from '@playwright/test';
import { test } from './diagnostics';
import { authStatePath, callRPC, fillChoicesStep, newSignedInContext } from './support';
import { campaignWithEmptyPlayer } from './table-rules-support';

/** The Ability Score Improvement of a new character (#1704): chosen on the "Habilidades" step, on a phone. */

async function pick(page: Page, label: string, option: string): Promise<void> {
  const control = page.getByRole('combobox', { name: label, exact: true });
  await control.focus();
  await control.press('Enter');
  await page.getByRole('option', { name: option, exact: true }).click();
  await expect(control).toHaveAttribute('aria-expanded', 'false');
}

async function phonePlayer(browser: Browser, master: Page, name: string): Promise<{ page: Page; campaignId: string; close: () => Promise<void> }> {
  const context = await browser.newContext({ storageState: authStatePath('Jogador Teste'), viewport: { width: 390, height: 844 } });
  const page = await context.newPage();
  await Promise.all([master.goto('/'), page.goto('/')]);
  const campaignId = await campaignWithEmptyPlayer(master, page, name);
  return { page, campaignId, close: () => context.close() };
}

async function startFighter(page: Page, campaignId: string, level: number): Promise<void> {
  await page.goto(`/campaigns/${campaignId}/characters/new`);
  await page.getByLabel('Nome do personagem', { exact: true }).fill('Bruna');
  await pick(page, 'Raça', 'Humano');
  await pick(page, 'Classe', 'Guerreiro');
  await page.getByLabel('Nível', { exact: true }).fill(String(level));
  await pick(page, 'Subclasse', 'Campeão');
  await pick(page, 'Antecedente', 'Acólito');
  await page.getByRole('tab', { name: 'Habilidades' }).click();
  await page.locator('.seg__item').filter({ hasText: 'Digitar' }).click();
}

const block = (page: Page, level: number) => page.getByRole('region', { name: `Incremento no Valor de Habilidade, Guerreiro · nível ${level}` });

async function manualBonuses(page: Page, campaignId: string): Promise<Record<string, number>> {
  const res = await callRPC(page, 'meurpg.characters.v1.CharacterService/GetCharacter', {
    campaignId,
    characterId: page.url().split('/').pop()!,
  });
  expect(res.ok(), await res.text()).toBeTruthy();
  return (await res.json()).character.sheet.full.extraAbilityBonuses;
}

interface Asks {
  sent: number;
  answered: number;
}

/** The page's PreviewChoices calls, counted as they leave and as they are answered. */
function countAsks(page: Page): Asks {
  const asks = { sent: 0, answered: 0 };
  const isAsk = (url: string) => url.endsWith('/PreviewChoices');
  page.on('request', (r) => {
    if (isAsk(r.url())) {
      asks.sent++;
    }
  });
  page.on('requestfinished', (r) => {
    if (isAsk(r.url())) {
      asks.answered++;
    }
  });
  return asks;
}

/** Runs the page's own pauses until one round of them asks the server nothing more: a person who stopped to read. */
async function quietPage(page: Page, asks: Asks): Promise<void> {
  let before = -1;
  while (before !== asks.sent) {
    before = asks.sent;
    await page.clock.runFor(2_000);
    await expect.poll(() => asks.answered).toBe(asks.sent);
  }
}

async function create(page: Page): Promise<void> {
  await page.getByRole('button', { name: 'Criar personagem' }).click();
  await expect(page).toHaveURL(/\/campaigns\/[^/]+\/characters\/(?!new$)[^/]+$/);
}

test(
  'um jogador cria no celular um guerreiro de nível 5: o botão espera o incremento, leva ao bloco e a ficha guarda o +2 @RN-33',
  { tag: '@RN-33' },
  async ({ browser }) => {
    const master = await newSignedInContext(browser, 'Mestre Teste');
    const m = await master.newPage();
    const { page: p, campaignId, close } = await phonePlayer(browser, m, `Incremento ${Date.now()}`);
    try {
      await startFighter(p, campaignId, 5);
      await expect(block(p, 4)).toContainText('Falta escolher');
      await fillChoicesStep(p);

      const button = p.getByRole('button', { name: 'Criar personagem' });
      await expect(button).toHaveAttribute('aria-disabled', 'true');
      await expect(p.locator('#choices-missing')).toContainText('Habilidades: falta o incremento do nível 4.');
      // The button is aria-disabled, so a person can reach it and press it; Playwright's click would wait for it.
      await button.focus();
      await button.press('Enter');
      await expect(block(p, 4).getByRole('heading', { name: 'Incremento no Valor de Habilidade' })).toBeFocused();

      await block(p, 4).getByRole('radio', { name: 'Força (incremento)' }).check();
      await expect(block(p, 4)).toContainText('Feito');
      await expect(block(p, 4).getByText(/\d+ → \d+/)).toBeVisible();
      await expect(button).toHaveAttribute('aria-disabled', 'false');

      await create(p);
      expect((await manualBonuses(p, campaignId)).strength).toBe(2);
    } finally {
      await close();
      await master.close();
    }
  },
);

test(
  'um guerreiro de nível 8 tem um bloco por incremento, e o segundo parte do que o primeiro deixou @RN-33',
  { tag: '@RN-33' },
  async ({ browser }) => {
    const master = await newSignedInContext(browser, 'Mestre Teste');
    const m = await master.newPage();
    const { page: p, campaignId, close } = await phonePlayer(browser, m, `Incrementos ${Date.now()}`);
    try {
      await startFighter(p, campaignId, 8);
      await fillChoicesStep(p);
      await expect(p.locator('#choices-missing')).toContainText('faltam os incrementos dos níveis 4, 6 e 8.');
      await p.getByRole('tab', { name: /Habilidades/ }).click();

      await block(p, 4).getByRole('radio', { name: 'Força (incremento)' }).check();
      // Digitar starts every score at 10, a human adds 1: the next block reads what the first left.
      await expect(block(p, 6).getByText('13', { exact: true })).toBeVisible();

      await block(p, 6).getByRole('radio', { name: '+1 em duas' }).check();
      await block(p, 6).getByRole('checkbox', { name: 'Destreza (incremento)' }).check();
      await block(p, 6).getByRole('checkbox', { name: 'Constituição (incremento)' }).check();
      await block(p, 8).getByRole('radio', { name: 'Sabedoria (incremento)' }).check();
      await expect(p.locator('#choices-missing')).toHaveCount(0);

      await create(p);
      expect(await manualBonuses(p, campaignId)).toMatchObject({ strength: 2, dexterity: 1, constitution: 1, wisdom: 2 });
    } finally {
      await close();
      await master.close();
    }
  },
);

test(
  'o incremento escolhido com a página parada é o que o botão e a ficha mostram @RN-33',
  { tag: '@RN-33' },
  async ({ browser }) => {
    const master = await newSignedInContext(browser, 'Mestre Teste');
    const m = await master.newPage();
    const { page: p, campaignId, close } = await phonePlayer(browser, m, `Incremento quieto ${Date.now()}`);
    try {
      const asks = countAsks(p);
      await p.clock.install();
      await startFighter(p, campaignId, 4);
      await fillChoicesStep(p);
      await p.getByRole('tab', { name: 'Básico' }).click();
      await p.getByLabel('Nível', { exact: true }).fill('5');
      await quietPage(p, asks);

      await p.getByRole('tab', { name: /Habilidades/ }).click();
      await block(p, 4).getByRole('radio', { name: 'Força (incremento)' }).check();

      await expect(p.getByRole('button', { name: 'Criar personagem' })).toHaveAttribute('aria-disabled', 'false');
      await create(p);
      expect((await manualBonuses(p, campaignId)).strength).toBe(2);
    } finally {
      await close();
      await master.close();
    }
  },
);
