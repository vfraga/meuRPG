import { expect, type Browser, type Locator, type Page } from '@playwright/test';
import { test } from './diagnostics';
import { openSheetTab, endOpenSessionRPC, openSessionPage, openLive, startSessionRPC } from './live-session-support';
import { tableForMaps } from './maps-support';
import { beginAttackCombatRPC, startEncounterRPC, tableForCombat, toren, torenSheet } from './combat-support';
import { ELOWEN, sheetQuestionTable, shoveSheetTable } from './sheet-question-support';
import { tableForScenes } from './scene-support';
import { createNoteRPC } from './notes-support';
import { bardSpells, bardWithoutInstruments, tableWithOpenChoices, takeOutInstrumentsRPC } from './choices-support';
import {
  classCard,
  markMilestoneRPC,
  passClassStep,
  tableForLevelUp,
  toren as levelUpToren,
  warlockBuild,
  warlockSheet,
} from './levelup-support';
import { campaignWithEmptyPlayer, setTableRulesRPC } from './table-rules-support';
import { allowRulePickSwapRPC, doran, postureSheetRPC } from './option-swap-support';
import { hitDiceRefusals, spendForRestRPC, takeShortRestRPC } from './rests-support';
import { pickRadio } from './move-support';
import { beginPowerCombatRPC, powerAttackTable, spendBreathRPC } from './power-attack-support';
import {
  authStatePath,
  boxOf,
  callRPC,
  characterRpcBody,
  createCharacterRPC,
  newSignedInContext,
  openActionTab,
  pensantus,
  showAllPicks,
  viaTargetList,
} from './support';
import {
  folhaverde,
  folhaverdeSheet,
  preparedOfRPC,
  setPreparedRPC,
  spellRow,
  takeLongRestRPC,
  toggleSpell,
} from './prepare-support';
import { ATT_WIDTHS, attViewport, attunementScale } from './attunement-support';
import { armorClassOf, bonusCombatSheet, bonusSheet, cropBonus, masterSetsBonuses, masterSetsShieldBonus, readDaggerTwice, shootBonus } from './bonus-support';
import { createPrerequisiteFeatsRPC } from './feat-prerequisites-support';
import { lostPrerequisiteTable, type LostKind, type LostTable } from './lost-prerequisite-support';
import { createCapitaoRPC } from './stage-support';
import { featShotScale, shootFeat } from './feat-options-support';
import { expectScreenPasses, open, sizeOf } from './a11y-support';
import { createSheetRPC, emptyTable, icaroSheetBody, masterSetsAbilityPartsRPC } from './table-sheet-support';

/** The player's sheet: the game numbers first on a phone and a tablet (the combat block before the saves and the
 * skills, the notes last as one row), and the four-column paper sheet from 1200px (docs/design/README.md). */
async function scanSheetOrder(browser: Browser, width: number): Promise<{ combat: number; proficiencies: number; features: number; notes: number; notesX: number; combatX: number }> {
  const player = await browser.newContext({ storageState: authStatePath('Jogador Teste'), viewport: { width, height: 844 } });
  const master = await browser.newContext({ storageState: authStatePath('Mestre Teste'), viewport: { width, height: 844 } });
  const m = await master.newPage();
  const p = await player.newPage();
  let campaignId = '';
  try {
    await m.goto('/');
    await p.goto('/');
    const table = await tableForScenes(m, p, `Ordem da ficha ${Date.now()}`, false);
    campaignId = table.campaignId;
    await createNoteRPC(p, campaignId, 'Brisa me deve 5 PO');
    await p.goto(`/campaigns/${campaignId}/characters/${table.characterId}`);
    await expect(p.getByRole('heading', { name: 'Características e traços' })).toBeVisible();
    const top = async (selector: string) => (await boxOf(p.locator(selector))).y;
    const abilities = await top('app-ability-medallions');
    const combat = await top('app-combat-column');
    const proficiencies = await top('app-proficiency-column');
    const features = await top('app-features-panel');
    const notes = await top('app-notes-panel');
    return {
      combat: combat - abilities,
      proficiencies: proficiencies - abilities,
      features: features - abilities,
      notes: notes - abilities,
      notesX: (await boxOf(p.locator('app-notes-panel'))).x,
      combatX: (await boxOf(p.locator('app-combat-column'))).x,
    };
  } finally {
    if (campaignId) {
      await endOpenSessionRPC(m, campaignId);
    }
    await master.close();
    await player.close();
  }
}

test('a ficha no celular vai dos números do jogo às anotações, que ficam numa linha só', { tag: ['@a11y', '@MR-004', '@MR-030'] }, async ({ browser }) => {
  test.setTimeout(120_000);
  const at = await scanSheetOrder(browser, 390);
  // The abilities come first, then the combat block, then the saves and skills.
  expect(at.combat).toBeGreaterThan(0);
  expect(at.combat).toBeLessThan(at.proficiencies);
  expect(at.proficiencies).toBeLessThan(at.features);
  expect(at.features).toBeLessThan(at.notes);
});

test('a ficha no tablet também põe o combate antes das anotações', { tag: ['@a11y', '@MR-004', '@MR-030'] }, async ({ browser }) => {
  test.setTimeout(120_000);
  const at = await scanSheetOrder(browser, 768);
  expect(at.combat).toBeLessThanOrEqual(at.proficiencies);
  expect(at.features).toBeLessThan(at.notes);
});

test('a ficha no desktop de 1280 mantém as quatro colunas, com as anotações no alto da quarta', { tag: ['@a11y', '@MR-004', '@MR-030'] }, async ({ browser }) => {
  test.setTimeout(120_000);
  const at = await scanSheetOrder(browser, 1280);
  // The notes are the first block of the fourth column: level with the combat block, to its right.
  expect(Math.abs(at.notes - at.combat)).toBeLessThan(2);
  expect(at.notesX).toBeGreaterThan(at.combatX);
});

// Every step of the level-up's stepper is inside the viewport, the last one included: the row is not cut at the page's edge.
async function expectStepperInViewport(p: Page, where: string): Promise<void> {
  const width = p.viewportSize()?.width ?? 0;
  const steps = p.locator('app-steps-bar .step');
  const count = await steps.count();
  expect(count, `o passo a passo tem passos ${where}`).toBeGreaterThan(1);
  for (let i = 0; i < count; i++) {
    const box = await steps.nth(i).boundingBox();
    expect(box, `o passo ${i + 1} tem caixa ${where}`).not.toBeNull();
    expect(box!.x, `o passo ${i + 1} começa dentro da tela ${where}`).toBeGreaterThanOrEqual(0);
    expect(box!.x + box!.width, `o passo ${i + 1} termina dentro da tela ${where}`).toBeLessThanOrEqual(width);
  }
}

// The guided level-up (MR-040, E8-15): the sheet's block, every step and state of the page, the question
// before discarding, the blocked route, and the master's "O que mudou". Pensantus goes from Mago 3 to 4.
async function scanLevelUpScreens(browser: Browser, colorScheme: 'light' | 'dark', width: number): Promise<void> {
  const where = `${colorScheme === 'light' ? 'no tema claro' : 'no tema escuro'}, a ${width} px`;
  const height = width === 320 ? 568 : width === 1024 ? 768 : width < 768 ? 844 : 800;
  const master = await browser.newContext({ storageState: authStatePath('Mestre Teste'), colorScheme, viewport: { width, height } });
  const player = await browser.newContext({ storageState: authStatePath('Jogador Teste'), colorScheme, viewport: { width, height } });
  const m = await master.newPage();
  const p = await player.newPage();
  const row = (name: string) => p.locator('.row__main, .row').filter({ hasText: name }).first();
  let campaignId = '';
  try {
    await m.goto('/');
    await p.goto('/');
    const table = await tableForLevelUp(m, p, `Acessibilidade subida ${Date.now()}`);
    campaignId = table.campaignId;
    const sheet = `/campaigns/${campaignId}/characters/${table.characterId}`;

    // Not `open`: with a session open the page keeps its stream, so the network is never idle.
    await p.goto(sheet);
    await expect(p.getByRole('link', { name: 'Subir para o nível 4' })).toBeVisible();
    await expectScreenPasses(p, `A ficha que pode subir de nível ${where}`);

    await p.getByRole('link', { name: 'Subir para o nível 4' }).click();
    await expect(p.getByText('Passo 1 de 5 · Classe')).toBeVisible();
    await expectStepperInViewport(p, where);
    await expectScreenPasses(p, `Subir em qual classe?, a classe que ele tem ${where}`);
    await classCard(p, /^Uma classe nova/).click();
    await expect(p.getByRole('heading', { name: 'Qual classe nova?' })).toBeVisible();
    await expectScreenPasses(p, `Subir em qual classe?, "Uma classe nova" aberta com os pré-requisitos ${where}`);
    // A new class end to end, before the level goes to the Mago he has: the Guerreiro (Destreza 16 meets "Força ou Destreza").
    await classCard(p, /^Guerreiro/).click();
    await expect(p.getByText('Pensantus · Mago 3 → Mago 3 · Guerreiro 1')).toBeAttached();
    await expectScreenPasses(p, `Subir em qual classe?, a classe nova escolhida ${where}`);
    await p.getByRole('button', { name: 'Próximo' }).click();
    await expect(p.getByRole('heading', { name: 'Pontos de vida de Guerreiro 1' })).toBeVisible();
    await expectScreenPasses(p, `Vida da classe nova ${where}`);
    await p.getByRole('button', { name: 'Próximo' }).click();
    await p.locator('#pick-feature-0').getByRole('radio').first().click();
    await expectScreenPasses(p, `Escolhas da classe nova, o Estilo de Luta ${where}`);
    await p.getByRole('button', { name: 'Próximo' }).click();
    await expect(p.getByText('Passo 4 de 4 · Resumo')).toBeVisible();
    await expectScreenPasses(p, `Resumo da classe nova ${where}`);
    await p.getByRole('button', { name: 'Confirmar o nível 4' }).click();
    await expect(p.getByRole('alertdialog', { name: 'Subir em Guerreiro 1?' })).toBeVisible();
    await expectScreenPasses(p, `A pergunta antes de acrescentar a classe ${where}`);
    await p.getByRole('button', { name: 'Voltar', exact: true }).click();
    for (let i = 0; i < 3; i++) {
      await p.getByRole('button', { name: 'Voltar', exact: true }).click();
    }
    await classCard(p, /^Mago/).click();
    await p.getByRole('button', { name: 'Trocar para o Mago' }).click();
    await expect(p.getByText('Pensantus · Mago 3 → Mago 4')).toBeAttached();
    await p.getByRole('button', { name: 'Próximo' }).click();
    await expect(p.getByText('Passo 2 de 5 · Habilidades')).toBeVisible();
    await expectScreenPasses(p, `Habilidades, com a escolha faltando ${where}`);
    await row('Inteligência').click();
    await expect(p.getByText('18 → 20')).toBeVisible();
    await expectScreenPasses(p, `Habilidades, Inteligência 20 ${where}`);
    // "Cancelar" is the first step's button; the class step is the first one now.
    await p.getByRole('button', { name: 'Voltar', exact: true }).click();
    await expect(p.getByText('Passo 1 de 5 · Classe')).toBeVisible();
    await p.getByRole('button', { name: 'Cancelar' }).click();
    await expect(p.getByText('Descartar as escolhas?')).toBeVisible();
    await expectScreenPasses(p, `A pergunta de descartar ${where}`);
    await p.getByRole('button', { name: 'Continuar escolhendo' }).click();
    await p.getByRole('button', { name: 'Próximo' }).click();
    await expect(p.getByText('Passo 2 de 5 · Habilidades')).toBeVisible();
    await p.getByRole('button', { name: 'Próximo' }).click();

    await expect(p.getByText('Passo 3 de 5 · Vida')).toBeVisible();
    await expectScreenPasses(p, `Vida, a média ${where}`);
    await p.locator('.dice-choice__card').filter({ hasText: 'Rolar 1d6' }).click();
    await expectScreenPasses(p, `Vida, rolar o dado ${where}`);
    await p.getByRole('button', { name: 'Digitar o resultado' }).click();
    await p.getByLabel(/Role 1d6/).fill('4');
    await expectScreenPasses(p, `Vida, o dado físico digitado ${where}`);
    await p.getByRole('button', { name: 'Confirmar 4' }).click();
    await expect(p.getByText('Dado físico: 4 no d6')).toBeVisible();
    await expectScreenPasses(p, `Vida, o resultado do dado ${where}`);
    await p.getByRole('button', { name: 'Próximo' }).click();

    await expect(p.getByText('Passo 4 de 5 · Magias')).toBeVisible();
    await expectScreenPasses(p, `Magias, com a escolha faltando ${where}`);
    await p.getByRole('button', { name: /Ver os outros \d+ truques/ }).click();
    await row('Prestidigitação').click();
    await p.getByLabel('Buscar magia').fill('nebuloso');
    await row('Passo Nebuloso').click();
    await p.getByLabel('Buscar magia').fill('reflexos');
    await row('Reflexos').click();
    await p.getByLabel('Buscar magia').fill('');
    await expectScreenPasses(p, `Magias, o livro completo e as preparadas faltando ${where}`);
    await p.getByRole('button', { name: 'Descrição de Passo Nebuloso' }).first().click();
    await expect(p.getByRole('dialog').first()).toBeVisible();
    await expectScreenPasses(p, `O "?" de uma magia do subir de nível ${where}`);
    await p.keyboard.press('Escape');
    const prepare = p.locator('#pick-prepared');
    await showAllPicks(prepare);
    await prepare.locator('.row__main').filter({ hasText: 'Passo Nebuloso' }).click();
    await prepare.locator('.row__main').filter({ hasText: 'Detectar Magia' }).click();
    await expectScreenPasses(p, `Magias, tudo escolhido ${where}`);
    await p.getByRole('button', { name: 'Próximo' }).click();

    await expect(p.getByText('Passo 5 de 5 · Resumo')).toBeVisible();
    await expectScreenPasses(p, `Resumo ${where}`);
    await p.getByRole('button', { name: 'Confirmar o nível 4' }).click();
    await expect(p.getByText('Pensantus subiu para o nível 4.').first()).toBeVisible();
    await expectScreenPasses(p, `A ficha depois de subir ${where}`);

    await p.goto(`${sheet}/level-up`);
    await expect(p.getByRole('heading', { name: 'Ainda não dá para subir de nível' })).toBeVisible();
    await expectScreenPasses(p, `A rota sem a marca ${where}`);

    await m.goto(`/campaigns/${campaignId}`);
    await expect(m.getByRole('status').filter({ hasText: 'Pensantus subiu para o nível 4.' })).toBeVisible();
    await expectScreenPasses(m, `O mestre, o aviso da subida ${where}`);
    await m.getByRole('button', { name: 'O que mudou: Pensantus' }).click();
    await expect(m.getByRole('region', { name: 'O que Pensantus escolheu no nível 4' })).toBeVisible();
    await expectScreenPasses(m, `O mestre, "O que mudou" aberto ${where}`);
  } finally {
    if (campaignId) {
      await endOpenSessionRPC(m, campaignId);
    }
    await master.close();
    await player.close();
  }
}

test('o subir de nível passa no axe e nas conferências de layout no tema claro, no desktop', { tag: ['@a11y', '@MR-040'] }, async ({ browser }) => {
  test.setTimeout(900_000);
  await scanLevelUpScreens(browser, 'light', 1280);
});

test('o subir de nível passa no axe e nas conferências de layout no tema escuro, no celular', { tag: ['@a11y', '@MR-040'] }, async ({ browser }) => {
  test.setTimeout(900_000);
  await scanLevelUpScreens(browser, 'dark', 390);
});

test('o subir de nível passa no axe e nas conferências de layout no tema claro, no tablet de 768', { tag: ['@a11y', '@MR-040'] }, async ({ browser }) => {
  test.setTimeout(900_000);
  await scanLevelUpScreens(browser, 'light', 768);
});

test('o subir de nível passa no axe e nas conferências de layout no tema escuro, no desktop de 1024', { tag: ['@a11y', '@MR-040'] }, async ({ browser }) => {
  test.setTimeout(900_000);
  await scanLevelUpScreens(browser, 'dark', 1024);
});

test('o subir de nível passa no axe e nas conferências de layout no tema claro, no celular de 320', { tag: ['@a11y', '@MR-040'] }, async ({ browser }) => {
  test.setTimeout(900_000);
  await scanLevelUpScreens(browser, 'light', 320);
});

// The level's ability step for a sheet with "Valor com item" (#1120): the row with the own score and the item's line, first
// while the item is the higher ("Nada muda na ficha por enquanto"), then on a sheet whose own score passes it, then the
// summary. Strength and Constitution have an item, so the longest names sit beside the item's line.
async function scanItemScoreLevelUp(browser: Browser, colorScheme: 'light' | 'dark', width: number): Promise<void> {
  const where = `${colorScheme === 'light' ? 'no tema claro' : 'no tema escuro'}, a ${width} px`;
  const height = width < 768 ? 844 : 800;
  const master = await browser.newContext({ storageState: authStatePath('Mestre Teste'), colorScheme, viewport: { width, height } });
  const player = await browser.newContext({ storageState: authStatePath('Jogador Teste'), colorScheme, viewport: { width, height } });
  const m = await master.newPage();
  const p = await player.newPage();
  const row = (name: string) => p.locator('label.row').filter({ hasText: name });
  const campaigns: string[] = [];
  // The Human's +1 is on top of the base: an own Strength of 15, then of 18, beside an item's 19.
  const cases = [
    { base: 14, score: '15 → 17', sheet: 'na ficha continua 19, com o item', own: '17' },
    { base: 17, score: '18 → 20', sheet: 'na ficha, 19 → 20', own: '20' },
  ];
  try {
    await m.goto('/');
    await p.goto('/');
    for (const c of cases) {
      const table = await tableForLevelUp(m, p, `Acessibilidade valor com item ${c.base} ${Date.now()}`, {
        build: { ...levelUpToren, level: 3, scores: { ...levelUpToren.scores, for: c.base } },
        sheet: { itemAbilityScores: { strength: 19, constitution: 19 } },
      });
      campaigns.push(table.campaignId);
      await p.goto(`/campaigns/${table.campaignId}/characters/${table.characterId}/level-up`);
      await passClassStep(p);
      await expect(row('Força')).toContainText('na ficha continua 19, com o item');
      await expectScreenPasses(p, `Habilidades com um valor de item, nada escolhido, próprio ${c.own} ${where}`);
      await row('Força').click();
      await expect(row('Força')).toContainText(c.score);
      await expect(row('Força')).toContainText(c.sheet);
      await expect(p.getByRole('heading', { name: `O que muda com Força ${c.own}` })).toBeVisible();
      const nothing = p.getByText('Nada muda na ficha por enquanto: com o item, Força continua 19.');
      await expect(nothing).toHaveCount(c.own === '17' ? 1 : 0);
      await expectScreenPasses(p, `Habilidades com um valor de item, Força ${c.own} ${where}`);
      await p.getByRole('button', { name: 'Próximo' }).click();
      await p.getByRole('button', { name: 'Próximo' }).click();
      const summary = p.getByRole('region', { name: 'O que muda', exact: true });
      await expect(summary.locator('li').filter({ hasText: 'Força' }).first()).toContainText(c.own);
      await expectScreenPasses(p, `Resumo com um valor de item, Força ${c.own} ${where}`);
    }
  } finally {
    for (const campaignId of campaigns) {
      await endOpenSessionRPC(m, campaignId);
    }
    await master.close();
    await player.close();
  }
}

for (const [scheme, width] of [['light', 1280], ['dark', 390], ['light', 768], ['dark', 1280]] as const) {
  test(`o passo Habilidades do nível com um valor de item passa no axe e nas conferências de layout no tema ${scheme === 'light' ? 'claro' : 'escuro'}, a ${width} px`, { tag: ['@a11y', '@MR-040'] }, async ({ browser }) => {
    test.setTimeout(300_000);
    await scanItemScoreLevelUp(browser, scheme, width);
  });
}

// An ability with a negative manual bonus at a level with an Ability Score Improvement (#1704): the row is off, with the
// server's reason under the name, in both forms.
async function scanBlockedAbilityLevelUp(browser: Browser, colorScheme: 'light' | 'dark', width: number): Promise<void> {
  const where = `${colorScheme === 'light' ? 'no tema claro' : 'no tema escuro'}, a ${width} px`;
  const height = width < 768 ? 844 : 800;
  const master = await browser.newContext({ storageState: authStatePath('Mestre Teste'), colorScheme, viewport: { width, height } });
  const player = await browser.newContext({ storageState: authStatePath('Jogador Teste'), colorScheme, viewport: { width, height } });
  const m = await master.newPage();
  const p = await player.newPage();
  let campaignId = '';
  try {
    await m.goto('/');
    await p.goto('/');
    const table = await tableForLevelUp(m, p, `Acessibilidade bônus negativo ${Date.now()}`, {
      sheet: { extraAbilityBonuses: { strength: -1 } },
    });
    campaignId = table.campaignId;
    await p.goto(`/campaigns/${campaignId}/characters/${table.characterId}/level-up`);
    await passClassStep(p);
    const why = p.getByText('Tem bônus manual negativo. Tire-o antes de aumentar.');
    await expect(why).toBeVisible();
    await expect(p.getByRole('radio', { name: 'Força', exact: true })).toHaveAttribute('aria-disabled', 'true');
    await expectScreenPasses(p, `Habilidades do nível, uma linha apagada com o motivo, +2 em uma ${where}`);
    await p.locator('.mode__opt').filter({ hasText: '+1 em duas' }).click();
    await expect(p.getByRole('checkbox', { name: 'Força', exact: true })).toHaveAttribute('aria-disabled', 'true');
    await expect(why).toBeVisible();
    await expectScreenPasses(p, `Habilidades do nível, uma linha apagada com o motivo, +1 em duas ${where}`);
  } finally {
    await endOpenSessionRPC(m, campaignId);
    await master.close();
    await player.close();
  }
}

for (const [scheme, width] of [['light', 1280], ['dark', 390]] as const) {
  test(`o passo Habilidades do nível com uma habilidade de bônus negativo passa no axe e nas conferências de layout no tema ${scheme === 'light' ? 'claro' : 'escuro'}, a ${width} px`, { tag: ['@a11y', '@RN-33'] }, async ({ browser }) => {
    test.setTimeout(300_000);
    await scanBlockedAbilityLevelUp(browser, scheme, width);
  });
}

// The class's groups at a level with an Ability Score Improvement, beside the table rule's (lu-04, card 8): the one panel
// sits in "Habilidades". A warlock from 3 to 4.
async function scanClassSwapAbilityStep(browser: Browser, colorScheme: 'light' | 'dark', width: number): Promise<void> {
  const where = `${colorScheme === 'light' ? 'no tema claro' : 'no tema escuro'}, a ${width} px`;
  const height = width < 768 ? 844 : 800;
  const master = await browser.newContext({ storageState: authStatePath('Mestre Teste'), colorScheme, viewport: { width, height } });
  const player = await browser.newContext({ storageState: authStatePath('Jogador Teste'), colorScheme, viewport: { width, height } });
  const m = await master.newPage();
  const p = await player.newPage();
  let campaignId = '';
  try {
    await m.goto('/');
    await p.goto('/');
    const table = await tableForLevelUp(m, p, `Acessibilidade trocas no aumento ${Date.now()}`, {
      build: warlockBuild(3),
      sheet: warlockSheet[3],
    });
    campaignId = table.campaignId;
    await allowRulePickSwapRPC(m, campaignId);
    await p.goto(`/campaigns/${campaignId}/characters/${table.characterId}/level-up`);
    await passClassStep(p);
    await expect(p.getByText(/Passo 2 de \d+ · Habilidades/)).toBeVisible();
    await p.locator('label.row').filter({ hasText: 'Carisma' }).click();
    await expect(p.getByText('Escolha uma habilidade para ver o que muda.')).toBeHidden();
    const panel = p.getByRole('region', { name: 'Trocar escolhas' });
    await expect(panel.getByRole('radio', { name: 'Truque' })).toBeVisible();
    await expect(panel.getByRole('radio', { name: 'Magia conhecida' })).toBeVisible();
    await expectScreenPasses(p, `Habilidades, os conjuntos da classe ao lado dos da mesa ${where}`);
    await panel.locator('label.opt').filter({ hasText: 'Magia conhecida' }).click();
    await panel.getByRole('radiogroup', { name: 'Abrir mão de' }).getByText('Enfeitiçar Pessoa').click();
    await expect(p.locator('#foot-reason')).toContainText('Falta escolher o que trocar em Magia conhecida.');
    await expectScreenPasses(p, `Habilidades, a troca de um conjunto da classe pela metade ${where}`);
  } finally {
    if (campaignId) {
      await endOpenSessionRPC(m, campaignId);
    }
    await master.close();
    await player.close();
  }
}

for (const [scheme, width] of [['light', 1280], ['dark', 390]] as const) {
  test(`o passo Habilidades com os conjuntos da classe e os da mesa passa no axe e nas conferências de layout no tema ${scheme === 'light' ? 'claro' : 'escuro'}, a ${width} px`, { tag: ['@a11y', '@MR-040'] }, async ({ browser }) => {
    test.setTimeout(300_000);
    await scanClassSwapAbilityStep(browser, scheme, width);
  });
}

// "Trocar escolhas" with a table feature's group (#715): at a level with no ability step the one panel sits in "Escolhas"
// (closed, a group open, half chosen, whole, then the summary); at an Ability Score Improvement level it holds the table rule's
// group and the feature's together. Doran, Guerreiro 4 of the table's "Mestre das Posturas", goes to 5 and then to 6.
async function scanOptionSwapScreens(browser: Browser, colorScheme: 'light' | 'dark', width: number): Promise<void> {
  const where = `${colorScheme === 'light' ? 'no tema claro' : 'no tema escuro'}, a ${width} px`;
  const height = width < 768 ? 844 : 800;
  const master = await browser.newContext({ storageState: authStatePath('Mestre Teste'), colorScheme, viewport: { width, height } });
  const player = await browser.newContext({ storageState: authStatePath('Jogador Teste'), colorScheme, viewport: { width, height } });
  const m = await master.newPage();
  const p = await player.newPage();
  let campaignId = '';
  try {
    await m.goto('/');
    await p.goto('/');
    const table = await tableForLevelUp(m, p, `Acessibilidade troca de opção ${Date.now()}`, {
      build: doran,
      prepare: (id) => postureSheetRPC(m, id, 4, [5, 6]),
    });
    campaignId = table.campaignId;
    const sheet = `/campaigns/${campaignId}/characters/${table.characterId}`;
    await p.goto(`${sheet}/level-up`);
    await passClassStep(p);
    await p.getByRole('button', { name: 'Próximo' }).click();
    await expect(p.getByText('Passo 3 de 4 · Escolhas')).toBeVisible();
    const panel = p.getByRole('region', { name: 'Trocar escolhas' });
    await expect(panel).toBeVisible();
    await expectScreenPasses(p, `Escolhas, o painel "Trocar escolhas" sem troca ${where}`);
    await panel.getByText('Posturas', { exact: true }).click();
    await expect(panel.getByRole('radiogroup', { name: 'Abrir mão de' })).toBeVisible();
    await expectScreenPasses(p, `Escolhas, a troca da característica aberta ${where}`);
    await panel.getByRole('radiogroup', { name: 'Abrir mão de' }).getByText('Postura da Garça').click();
    await expectScreenPasses(p, `Escolhas, a troca com meia escolha ${where}`);
    await panel.getByRole('radiogroup', { name: 'Pegar no lugar' }).getByText('Postura do Lobo').click();
    await expect(panel.getByRole('status')).toHaveText('Trocar Postura da Garça por Postura do Lobo');
    await expectScreenPasses(p, `Escolhas, a troca escolhida ${where}`);
    await p.getByRole('button', { name: 'Próximo' }).click();
    await expect(p.getByText('Passo 4 de 4 · Resumo')).toBeVisible();
    await expectScreenPasses(p, `Resumo com a troca da característica ${where}`);
    await p.getByRole('button', { name: 'Confirmar o nível 5' }).click();
    await expect(p.getByText('Doran subiu para o nível 5.').first()).toBeVisible();

    // Level 6 has an Ability Score Improvement: the table's rule and the feature offer their groups in one panel.
    await allowRulePickSwapRPC(m, campaignId);
    await markMilestoneRPC(m, campaignId, 'Chegar ao Vale Seco 2', [table.characterId]);
    await p.goto(`${sheet}/level-up`);
    await passClassStep(p);
    await expect(p.getByText('Passo 2 de 4 · Habilidades')).toBeVisible();
    const both = p.getByRole('region', { name: 'Trocar escolhas' });
    await expect(both.getByRole('radio', { name: 'Estilo de luta' })).toBeVisible();
    await expect(both.getByRole('radio', { name: 'Posturas' })).toBeVisible();
    await expectScreenPasses(p, `Habilidades, o painel com o conjunto da regra e o da característica ${where}`);
    await both.locator('label.opt').filter({ hasText: 'Posturas' }).click();
    await both.getByRole('radiogroup', { name: 'Abrir mão de' }).getByText('Postura do Touro').click();
    await both.getByRole('radiogroup', { name: 'Pegar no lugar' }).getByText('Postura do Urso').click();
    await both.getByText('Estilo de luta', { exact: true }).click();
    await both.getByRole('radiogroup', { name: 'Abrir mão de' }).getByText('Defesa').click();
    await both.getByRole('radiogroup', { name: 'Pegar no lugar' }).getByText('Duelismo').click();
    await both.locator('label.opt').filter({ hasText: 'Posturas' }).click();
    await expect(both.getByRole('status')).toHaveText('Trocar Postura do Touro por Postura do Urso');
    await expectScreenPasses(p, `Habilidades, duas trocas, uma de cada tipo ${where}`);
  } finally {
    if (campaignId) {
      await endOpenSessionRPC(m, campaignId);
    }
    await master.close();
    await player.close();
  }
}

for (const [scheme, width] of [['light', 1280], ['dark', 390], ['light', 768], ['dark', 1280]] as const) {
  test(`a troca de uma opção de característica no subir de nível passa no axe e nas conferências de layout no tema ${scheme === 'light' ? 'claro' : 'escuro'}, a ${width} px`, { tag: ['@a11y', '@MR-040'] }, async ({ browser }) => {
    test.setTimeout(300_000);
    await scanOptionSwapScreens(browser, scheme, width);
  });
}

// The choices a locked sheet left open (PM-05): the sheet's banner, the page "Completar escolhas pendentes" with the
// choice missing, half picked and full, the save, the page with nothing left, and the master's tag on the campaign.
async function scanOpenChoicesScreens(browser: Browser, colorScheme: 'light' | 'dark', width: number): Promise<void> {
  const where = `${colorScheme === 'light' ? 'no tema claro' : 'no tema escuro'}, a ${width} px`;
  const height = width === 320 ? 568 : width === 1024 ? 768 : width < 768 ? 844 : 800;
  const master = await browser.newContext({ storageState: authStatePath('Mestre Teste'), colorScheme, viewport: { width, height } });
  const player = await browser.newContext({ storageState: authStatePath('Jogador Teste'), colorScheme, viewport: { width, height } });
  const m = await master.newPage();
  const p = await player.newPage();
  let campaignId = '';
  try {
    await m.goto('/');
    await p.goto('/');
    const table = await tableWithOpenChoices(m, p, `Acessibilidade escolhas ${Date.now()}`);
    campaignId = table.campaignId;
    const sheet = `/campaigns/${campaignId}/characters/${table.characterId}`;

    // Not `open`: with a session open the page keeps its stream, so the network is never idle.
    await m.goto(`/campaigns/${campaignId}`);
    await expect(m.getByText('2 escolhas em aberto')).toBeVisible();
    await expectScreenPasses(m, `O mestre, a marca de escolhas em aberto ${where}`);

    await p.goto(sheet);
    await expect(p.getByText('Esta ficha tem 2 escolhas pendentes.')).toBeVisible();
    await expectScreenPasses(p, `A ficha com escolhas pendentes ${where}`);

    await p.getByRole('link', { name: 'Completar escolhas pendentes' }).click();
    await expect(p.getByRole('heading', { level: 1, name: 'Completar escolhas pendentes' })).toBeVisible();
    const abilities = p.getByRole('region', { name: /\+1 em duas habilidades/ });
    await expect(abilities).toBeVisible();
    await expectScreenPasses(p, `Completar escolhas, com a escolha faltando ${where}`);
    await abilities.getByRole('checkbox', { name: /Destreza/ }).click();
    await expect(abilities.getByText('Destreza 16 → 17')).toBeVisible();
    await expectScreenPasses(p, `Completar escolhas, uma habilidade ${where}`);
    await abilities.getByRole('checkbox', { name: /Constituição/ }).click();
    await expect(abilities.getByText('Constituição 15 → 16')).toBeVisible();
    await expect(abilities.getByText(/Já escolheu 2/).first()).toBeVisible();
    await expectScreenPasses(p, `Completar escolhas, as duas habilidades ${where}`);

    await p.getByRole('button', { name: 'Salvar escolhas' }).click();
    await expect(p).toHaveURL(new RegExp(`${sheet}$`));
    await expect(p.getByText('escolhas pendentes')).toHaveCount(0);
    await expectScreenPasses(p, `A ficha depois de completar as escolhas ${where}`);

    await p.goto(`${sheet}/choices`);
    await expect(p.getByText('Pensantus não tem escolhas pendentes.')).toBeVisible();
    await expectScreenPasses(p, `Completar escolhas, sem nada pendente ${where}`);
  } finally {
    await endOpenSessionRPC(m, campaignId);
    await master.close();
    await player.close();
  }
}

test('as escolhas pendentes passam no axe e nas conferências de layout no tema claro, no desktop', { tag: ['@a11y', '@RN-01'] }, async ({ browser }) => {
  test.setTimeout(240_000);
  await scanOpenChoicesScreens(browser, 'light', 1280);
});

test('as escolhas pendentes passam no axe e nas conferências de layout no tema escuro, no celular', { tag: ['@a11y', '@RN-01'] }, async ({ browser }) => {
  test.setTimeout(240_000);
  await scanOpenChoicesScreens(browser, 'dark', 390);
});

test('as escolhas pendentes passam no axe e nas conferências de layout no tema escuro, no desktop de 1024', { tag: ['@a11y', '@RN-01'] }, async ({ browser }) => {
  test.setTimeout(240_000);
  await scanOpenChoicesScreens(browser, 'dark', 1024);
});

test('as escolhas pendentes passam no axe e nas conferências de layout no tema claro, no celular de 320', { tag: ['@a11y', '@RN-01'] }, async ({ browser }) => {
  test.setTimeout(240_000);
  await scanOpenChoicesScreens(browser, 'light', 320);
});

/**
 * The power attack on the player's screens (#586, MR-025): the weapon rows with the trade's line, the roll step with the trade off
 * and on (the before and after box), the bow's trade off for lack of uses, a miss (the +10 does not come in) and a hit (the +10 is
 * an automatic part of the damage). Toren has the feats "Golpe Pesado" and "Disparo Firme" through the content helpers.
 */
async function scanPowerAttackSheet(browser: Browser, colorScheme: 'light' | 'dark', width: number): Promise<void> {
  const viewport = { width, height: width >= 768 ? 900 : 844 };
  const master = await browser.newContext({ storageState: authStatePath('Mestre Teste'), colorScheme, viewport });
  const player = await browser.newContext({ storageState: authStatePath('Jogador Teste'), colorScheme, viewport });
  const m = await master.newPage();
  const p = await player.newPage();
  const where = `(${colorScheme}, ${width}px)`;
  let campaignId = '';
  const openSheet = async (weapon: RegExp) => {
    await p.getByRole('button', { name: weapon }).click();
    const sheet = p.getByRole('dialog');
    await viaTargetList(p, sheet);
    await sheet.locator('label', { hasText: 'Goblin 1' }).click();
    await expect(sheet.getByText('Troca do talento')).toBeVisible();
    return sheet;
  };
  try {
    await m.goto('/');
    await p.goto('/');
    const table = await powerAttackTable(m, p, `Acessibilidade ataque poderoso ${Date.now()}`);
    campaignId = table.campaignId;
    await beginPowerCombatRPC(m, table);
    await openSessionPage(p, campaignId);
    await openActionTab(p, 'Ataques');

    // The weapon rows name the trade each weapon takes, and only those.
    const groups = p.getByRole('region', { name: 'O que você pode fazer' });
    await expect(groups.getByText('Golpe Pesado: −5 no ataque, +10 no dano')).toBeVisible();
    await expect(groups.getByText('Disparo Firme: −5 no ataque, +10 no dano')).toBeVisible();
    await expectScreenPasses(p, `Ataques, as linhas do ataque poderoso ${where}`);

    // The roll step: the trade is off, and the button says what it always said.
    let sheet = await openSheet(/^Atacar com Espada grande/);
    const check = sheet.getByRole('checkbox', { name: /Usar Golpe Pesado/ });
    await expect(check).not.toBeChecked();
    await expectScreenPasses(p, `Atacar, rolar com a troca do talento desligada ${where}`);

    // Ticked: the box with the attack and the damage as they were and as they become.
    await pickRadio(sheet, 'Usar Golpe Pesado');
    await expect(check).toBeChecked();
    await expect(sheet.getByText('1d20 + 1', { exact: true })).toBeVisible();
    await expect(sheet.getByRole('button', { name: 'Rolar 1d20 + 1 no app' })).toBeVisible();
    await expectScreenPasses(p, `Atacar, rolar com a troca do talento ligada ${where}`);

    // A 1 on the d20 typed: a miss, and the +10 does not come in.
    await sheet.getByRole('button', { name: 'Digitar o resultado' }).click();
    await expectScreenPasses(p, `Rolagem física com a troca do talento, vazia ${where}`);
    await sheet.getByLabel(/Role 1d20/).fill('1');
    await sheet.getByRole('button', { name: 'Confirmar 1' }).click();
    await expect(sheet.getByText('sem dano, o +10 não entra')).toBeVisible();
    await expect(sheet.getByText(/contra o Goblin 1/)).toBeVisible();
    await expectScreenPasses(p, `Atacar, o erro com a troca do talento ${where}`);
    await sheet.getByRole('button', { name: 'Fechar' }).last().click();
    await expect(sheet).toHaveCount(0);

    // The pool of the bow's trade is empty: the check is off, with the pool named.
    await spendBreathRPC(m, table);
    await p.reload();
    await openActionTab(p, 'Ataques');
    sheet = await openSheet(/^Atacar com Arco longo$/);
    await expect(sheet.getByRole('checkbox', { name: /Usar Disparo Firme/ })).toBeDisabled();
    // The pool is named by the feature that defines it (a table content resource has no other display name), and says when it
    // comes back (a short-rest pool: a long rest brings it back too).
    await expect(sheet.getByText('Sem usos de Disparo Firme: volta no descanso curto ou longo.')).toBeVisible();
    await expect(sheet.getByText(/gasta 1 de Disparo Firme/)).toBeVisible();
    await expectScreenPasses(p, `Atacar, a troca do talento sem usos ${where}`);
    await sheet.getByRole('button', { name: 'Fechar' }).first().click();
    await expect(sheet).toHaveCount(0);

    // A 19 typed: a hit; the damage shows the +10 as an automatic part, then the roll with its numbers.
    sheet = await openSheet(/^Atacar com Espada grande/);
    await pickRadio(sheet, 'Usar Golpe Pesado');
    await sheet.getByRole('button', { name: 'Digitar o resultado' }).click();
    await sheet.getByLabel(/Role 1d20/).fill('19');
    await sheet.getByRole('button', { name: 'Confirmar 19' }).click();
    await expect(sheet.getByText('Acertou')).toBeVisible();
    await expect(sheet.getByText('automático').first()).toBeVisible();
    await expectScreenPasses(p, `Atacar, o acerto com a troca do talento e o dano com a parte automática ${where}`);
  } finally {
    if (campaignId) {
      await endOpenSessionRPC(m, campaignId);
    }
    await master.close();
    await player.close();
  }
}

for (const [scheme, theme] of [['light', 'claro'], ['dark', 'escuro']] as const) {
  for (const width of [390, 768, 1280]) {
    test(`o ataque poderoso na ficha de ataque passa no axe e nas conferências de layout no tema ${theme}, em ${width}px`, { tag: ['@a11y', '@586', '@MR-025'] }, async ({ browser }) => {
      test.setTimeout(300_000);
      await scanPowerAttackSheet(browser, scheme, width);
    });
  }
}

/**
 * The magic bonus of weapons, armor and shields, through the real stack at one width: the gear rows with their "+N" chips and "⋮",
 * the idle shield and the carried armor, the "Marcas" and "Bônus" sheets for the owner and the master, each save with the armor
 * class the server derives, the saving and the refused states, and the locked sheet. Each state passes axe and the layout checks
 * and is saved (`E2E_SHOTS_DIR`) with 2x crops.
 */
async function scanBonusBoards(browser: Browser, colorScheme: 'light' | 'dark', width: number): Promise<void> {
  const viewport = attViewport(width);
  const master = await browser.newContext({ storageState: authStatePath('Mestre Teste'), colorScheme, viewport, ...attunementScale });
  const player = await browser.newContext({ storageState: authStatePath('Jogador Teste'), colorScheme, viewport, ...attunementScale });
  const m = await master.newPage();
  const p = await player.newPage();
  const where = `(${colorScheme}, ${width}px)`;
  let campaignId = '';
  try {
    await m.goto('/');
    await p.goto('/');
    const table = await tableForMaps(m, p, `Quadros do bônus mágico ${Date.now()}`, false, bonusSheet, toren);
    campaignId = table.campaignId;
    const route = `/campaigns/${campaignId}/characters/${table.characterId}`;
    await openLive(p, route);
    await openLive(m, route);
    const gearOf = (page: Page) => page.getByRole('region', { name: 'Equipamento' });
    const rowOf = (page: Page, name: string) => gearOf(page).locator('.gear-row').filter({ hasText: name });
    const crop = (at: Locator, name: string) => cropBonus(at, name, width, colorScheme);
    const withMaster = width !== 768;
    const who = [[p, 'dono'], ...(withMaster ? [[m, 'mestre']] : [])] as [Page, string][];

    // A sheet of a piece, opened from its "⋮", judged and saved as the owner or the master sees it.
    const openPiece = async (page: Page, title: string) => {
      await gearOf(page).getByRole('button', { name: title, exact: true }).click();
      const sheet = page.getByRole('dialog', { name: title, exact: true });
      await expect(sheet).toBeVisible();
      return sheet;
    };
    const closeSheet = async (page: Page, sheet: Locator) => {
      await page.keyboard.press('Escape');
      await expect(sheet).toBeHidden();
    };
    const pieceSheet = async (page: Page, who: string, title: string, shot: string, check?: (sheet: Locator) => Promise<void>) => {
      const sheet = await openPiece(page, title);
      await check?.(sheet);
      await expectScreenPasses(page, `${title}, ${who} ${where}`);
      await shootBonus(page, `folha-${shot}-${who}`, width, colorScheme, sheet);
      await crop(sheet, `recorte-folha-${shot}-${who}`);
      await closeSheet(page, sheet);
    };
    const choose = async (sheet: Locator, word: string) => {
      await sheet.locator('.bg__opt').filter({ hasText: new RegExp(`^\\s*${word.replace('+', '\\+')}\\s*$`) }).click();
      await expect(sheet.getByRole('radio', { name: word, exact: true })).toBeChecked();
    };
    const save = async (page: Page, sheet: Locator, notice: string) => {
      await sheet.getByRole('button', { name: 'Salvar', exact: true }).click();
      await expect(sheet).toHaveCount(0);
      await expect(gearOf(page).getByRole('status').filter({ hasText: notice })).toBeVisible();
    };

    // State 1: the longsword (marked), the dagger twice, the shield and the armor equipped, the longbow carried.
    for (const [page, name] of who) {
      await expect(gearOf(page).getByRole('heading', { name: 'Equipado', level: 3 })).toBeVisible();
      await expect(gearOf(page).getByRole('heading', { name: 'Carregado', level: 3 })).toBeVisible();
      await expect(gearOf(page).getByRole('button', { name: /^(Marcas|Bônus) · /, exact: false })).toHaveCount(5);
      await expectScreenPasses(page, `A ficha ${name}, as peças com bônus ${where}`);
      await shootBonus(page, `ficha-${name}`, width, colorScheme, gearOf(page));
      if (width !== 768) {
        await crop(rowOf(page, 'Espada longa'), `linha-espada-${name}`);
        await crop(rowOf(page, 'Escudo'), `linha-escudo-${name}`);
        await crop(rowOf(page, 'Arco longo'), `linha-arco-carregado-${name}`);
      }
    }
    await crop(gearOf(p).locator('.gear-group__head').first(), 'cabecalho-equipado');
    await crop(gearOf(p).locator('section.gear-group').nth(1), 'grupo-carregado');
    await crop(gearOf(p).getByRole('list', { name: 'Legenda dos selos' }), 'legenda');

    // The sheets, from each row's "⋮": the weapon with its marks, the one with two copies, the carried one with its reason, the armor, the shield.
    for (const [page, name] of who) {
      await pieceSheet(page, name, 'Marcas · Espada longa', 'arma', async (sheet) => {
        await expect(sheet.getByRole('checkbox', { name: /^Prateada/ })).toBeChecked();
        await expect(sheet.getByRole('radio', { name: '+1', exact: true })).toBeChecked();
      });
      await pieceSheet(page, name, 'Marcas · Arco longo', 'arma-carregada', async (sheet) => {
        await expect(sheet.getByText('Carregado, não equipado.')).toBeVisible();
      });
      await pieceSheet(page, name, 'Bônus · Cota de malha', 'armadura', async (sheet) => {
        await expect(sheet.getByRole('radio', { name: '+2', exact: true })).toBeChecked();
      });
      await pieceSheet(page, name, 'Bônus · Escudo', 'escudo', async (sheet) => {
        await expect(sheet.getByRole('radio', { name: '+1', exact: true })).toBeChecked();
      });
    }

    // State 2: the two-handed longbow is equipped, so the shield is idle, and the armor is carried: their chips are dashed and say why.
    const equipment = gearOf(p);
    await equipment.getByRole('button', { name: /^Equipar .*Arco longo/ }).click();
    await expect(equipment.getByRole('button', { name: /^Guardar .*Arco longo/ })).toBeVisible();
    await equipment.getByRole('button', { name: /^Guardar .*Cota de malha/ }).click();
    await expect(equipment.getByRole('button', { name: /^Equipar .*Cota de malha/ })).toBeVisible();
    const idle = equipment.locator('.gear-row--idle');
    await expect(idle).toContainText('Não conta na CA');
    await expect(idle.locator('.bonus-chip--idle')).toHaveCount(1);
    await expect(rowOf(p, 'Cota de malha').locator('.bonus-chip--idle')).toHaveCount(1);
    await expectScreenPasses(p, `A ficha do dono, o escudo parado e a armadura carregada ${where}`);
    await shootBonus(p, 'ficha-escudo-parado', width, colorScheme, equipment);
    await crop(idle, 'linha-escudo-parado');
    await crop(rowOf(p, 'Cota de malha'), 'linha-armadura-carregada');
    await crop(equipment.locator('.gear-group__head').first(), 'cabecalho-equipado-escudo-parado');
    await pieceSheet(p, 'dono', 'Bônus · Cota de malha', 'armadura-carregada', async (sheet) => {
      await expect(sheet.getByText('Carregado, não equipado.')).toBeVisible();
    });
    await pieceSheet(p, 'dono', 'Bônus · Escudo', 'escudo-parado', async (sheet) => {
      await expect(sheet.getByText('Uma arma de duas mãos equipada deixa o escudo parado.')).toBeVisible();
    });

    // Back to State 1: the longbow carried, the armor on.
    await equipment.getByRole('button', { name: /^Guardar .*Arco longo/ }).click();
    await expect(equipment.getByRole('button', { name: /^Equipar .*Arco longo/ })).toBeVisible();
    await equipment.getByRole('button', { name: /^Equipar .*Cota de malha/ }).click();
    await expect(equipment.getByRole('button', { name: /^Guardar .*Cota de malha/ })).toBeVisible();
    await expect(equipment.locator('.gear-row--idle')).toHaveCount(0);

    // Each save, with the armor class the server derives.
    let ac = await armorClassOf(equipment);
    let sheet = await openPiece(p, 'Bônus · Escudo');
    await choose(sheet, '+2');
    await save(p, sheet, 'Bônus salvo.');
    expect(await armorClassOf(equipment)).toBe(ac + 1);
    ac += 1;
    await expectScreenPasses(p, `A ficha do dono, o bônus do escudo salvo ${where}`);
    await shootBonus(p, 'bonus-salvo', width, colorScheme, equipment.getByRole('status').filter({ hasText: 'Bônus salvo.' }));
    await crop(equipment.getByRole('status').filter({ hasText: 'Bônus salvo.' }), 'aviso-bonus-salvo');
    await expect(equipment.getByRole('button', { name: 'Bônus · Escudo', exact: true })).toBeFocused();

    sheet = await openPiece(p, 'Bônus · Cota de malha');
    await choose(sheet, 'Nenhum');
    await save(p, sheet, 'Bônus salvo.');
    expect(await armorClassOf(equipment)).toBe(ac - 2);
    ac -= 2;
    await expect(rowOf(p, 'Cota de malha').locator('app-bonus-chip')).toHaveCount(0);
    await expectScreenPasses(p, `A ficha do dono, a armadura sem bônus ${where}`);
    sheet = await openPiece(p, 'Bônus · Cota de malha');
    await choose(sheet, '+2');
    await save(p, sheet, 'Bônus salvo.');
    expect(await armorClassOf(equipment)).toBe(ac + 2);
    ac += 2;
    await expect(rowOf(p, 'Cota de malha').locator('app-bonus-chip')).toContainText('+2');

    sheet = await openPiece(p, 'Marcas · Espada longa');
    await choose(sheet, '+2');
    await save(p, sheet, 'Marcas e bônus salvos.');
    expect(await armorClassOf(equipment)).toBe(ac);
    await expect(rowOf(p, 'Espada longa').locator('app-bonus-chip')).toContainText('+2');
    await expectScreenPasses(p, `A ficha do dono, o bônus da espada salvo ${where}`);

    // The saving state: the request is held, the choice and the button wait and the sheet stays open.
    const update = '**/meurpg.characters.v1.CharacterService/UpdateCharacter';
    let release!: () => void;
    const held = new Promise<void>((resolve) => {
      release = resolve;
    });
    await p.route(update, async (r) => {
      await held;
      await r.continue();
    });
    sheet = await openPiece(p, 'Bônus · Escudo');
    await choose(sheet, '+3');
    await sheet.getByRole('button', { name: 'Salvar', exact: true }).click();
    await expect(sheet.getByRole('button', { name: 'Salvando…' })).toBeVisible();
    await expectScreenPasses(p, `Bônus · Escudo, salvando ${where}`);
    await shootBonus(p, 'folha-escudo-salvando', width, colorScheme, sheet);
    await crop(sheet, 'recorte-folha-escudo-salvando');
    release();
    await expect(sheet).toHaveCount(0);
    await p.unroute(update);

    // The refusal: the master changed the shield while the sheet was open, so nothing is saved and the sheet says so.
    sheet = await openPiece(p, 'Bônus · Escudo');
    await masterSetsShieldBonus(m, campaignId, table.characterId, 1);
    await choose(sheet, '+2');
    await sheet.getByRole('button', { name: 'Salvar', exact: true }).click();
    await expect(sheet.getByRole('alert')).toContainText('Não foi possível salvar o bônus.');
    await expectScreenPasses(p, `Bônus · Escudo, a ficha mudou ${where}`);
    await shootBonus(p, 'folha-escudo-recusa', width, colorScheme, sheet);
    await crop(sheet, 'recorte-folha-escudo-recusa');
    await closeSheet(p, sheet);

    // The dagger twice: one row "Adaga ×2" with its bonus, and the sheet says the copies share the marks and the bonus.
    for (const [page, name] of who) {
      const back = await readDaggerTwice(page);
      await openLive(page, route);
      await expect(rowOf(page, 'Adaga').locator('.gear-row__count')).toHaveText('×2');
      await expectScreenPasses(page, `A ficha ${name}, a adaga duas vezes ${where}`);
      await shootBonus(page, `ficha-adaga-duas-${name}`, width, colorScheme, gearOf(page));
      if (width !== 768) {
        await crop(rowOf(page, 'Adaga'), `linha-adaga-${name}`);
      }
      await pieceSheet(page, name, 'Marcas · Adaga', 'arma-duas-copias', async (sheet) => {
        await expect(sheet.getByText('A ficha tem 2 cópias: marcas e bônus valem para as duas.')).toBeVisible();
      });
      await back();
    }

    // The sheet locked by the first session: no "⋮", and the line says who changes what.
    await startSessionRPC(m, campaignId);
    await openLive(p, route);
    await expect(equipment.getByRole('button', { name: /^(Marcas|Bônus) · / })).toHaveCount(0);
    const lock = equipment.getByText('Travada: equipar e guardar continuam valendo; marcas, bônus e itens mágicos, só o mestre muda.');
    await expect(lock).toBeVisible();
    await expect(rowOf(p, 'Espada longa').locator('app-bonus-chip')).toBeVisible();
    await expectScreenPasses(p, `A ficha travada do dono, sem os menus ${where}`);
    await shootBonus(p, 'ficha-travada-dono', width, colorScheme, equipment);
    await crop(lock, 'linha-travada');
  } finally {
    if (campaignId) {
      await endOpenSessionRPC(m, campaignId);
    }
    await master.close();
    await player.close();
  }
}

for (const [colorScheme, theme] of [['light', 'claro'], ['dark', 'escuro']] as const) {
  test(`as telas do bônus mágico das armas, armaduras e escudos passam no axe e nas conferências de layout no tema ${theme}, em 390, 768 e 1280`, { tag: ['@a11y', '@564'] }, async ({ browser }) => {
    test.setTimeout(900_000);
    for (const width of ATT_WIDTHS) {
      await scanBonusBoards(browser, colorScheme, width);
    }
  });
}

/**
 * The magic bonus in the sheet's combat column and in the combat, through the real stack at one width: the "Modificadores de itens"
 * block (a carried piece muted with its reason once, the idle shield said once, nothing without bonuses), the "Ataques" chips for
 * the owner and none for another sheet, the action rows with icon-only marks and the chip, the attack sheet's header with the words,
 * and the fold's warning. Each state passes axe and the layout checks and is saved (`E2E_SHOTS_DIR`) with 2x crops.
 */
async function scanBonusCombatScreens(browser: Browser, colorScheme: 'light' | 'dark', width: number): Promise<void> {
  const viewport = attViewport(width);
  const master = await browser.newContext({ storageState: authStatePath('Mestre Teste'), colorScheme, viewport, ...attunementScale });
  const player = await browser.newContext({ storageState: authStatePath('Jogador Teste'), colorScheme, viewport, ...attunementScale });
  const m = await master.newPage();
  const p = await player.newPage();
  const where = `(${colorScheme}, ${width}px)`;
  let campaignId = '';
  try {
    await m.goto('/');
    await p.goto('/');
    const table = await tableForCombat(m, p, `Bônus mágico no combate ${Date.now()}`, true, true, { build: toren, sheet: bonusCombatSheet });
    campaignId = table.campaignId;
    const route = `/campaigns/${campaignId}/characters/${table.characterId}`;
    const crop = (at: Locator, name: string) => cropBonus(at, name, width, colorScheme);
    const modifiersOf = (page: Page) => page.getByRole('region', { name: 'Modificadores de itens' });
    const attacksOf = (page: Page) => page.getByRole('region', { name: 'Ataques', exact: true });
    const gearOf = (page: Page) => page.getByRole('region', { name: 'Equipamento' });
    const lineOf = (block: Locator, name: string) => block.locator('.modifiers__item').filter({ hasText: name });
    const idleReason = 'Carregado, não equipado.';
    const shieldReason = 'Uma arma de duas mãos equipada deixa o escudo parado.';

    // The sheet with the longbow carried: four lines, the carried piece muted with its reason once, the chip on the longsword only.
    await openLive(p, route);
    const block = modifiersOf(p);
    await expect(block.getByRole('heading', { name: 'Modificadores de itens', level: 3 })).toBeVisible();
    await expect(block.locator('.modifiers__item')).toHaveCount(4);
    await expect(lineOf(block, 'Cota de malha').locator('.modifiers__name')).toHaveText('+2 · Cota de malha');
    await expect(lineOf(block, 'Cota de malha').locator('.modifiers__target')).toHaveText('na CA');
    await expect(lineOf(block, 'Escudo').locator('.modifiers__name')).toHaveText('+1 · Escudo');
    await expect(lineOf(block, 'Escudo').locator('.modifiers__target')).toHaveText('na CA');
    await expect(lineOf(block, 'Espada longa').locator('.modifiers__name')).toHaveText('+1 · Espada longa');
    await expect(lineOf(block, 'Espada longa').locator('.modifiers__target')).toHaveText('no ataque e no dano');
    await expect(lineOf(block, 'Arco longo').locator('.modifiers__name')).toHaveText('+1 · Arco longo');
    await expect(lineOf(block, 'Arco longo').locator('.modifiers__target')).toHaveText('no ataque e no dano');
    await expect(lineOf(block, 'Arco longo')).toHaveClass(/modifiers__item--idle/);
    await expect(block.getByText(idleReason)).toHaveCount(1);
    await expect(p.getByText('O escudo não conta na CA')).toHaveCount(0);
    const attacks = attacksOf(p);
    const swordRow = attacks.getByRole('row').filter({ hasText: 'Espada longa' });
    await expect(swordRow.locator('app-bonus-chip')).toHaveCount(1);
    await expect(swordRow.getByRole('list', { name: 'Marcas da arma' })).toContainText('Prateada');
    await expect(attacks.getByRole('row').filter({ hasText: 'Golpe desarmado' }).locator('app-bonus-chip')).toHaveCount(0);
    await expect(attacks.locator('app-bonus-chip')).toHaveCount(1);
    await expectScreenPasses(p, `A ficha, os modificadores de itens e o ataque com bônus ${where}`);
    await shootBonus(p, 'ficha-modificadores', width, colorScheme, block);
    await crop(block, 'recorte-modificadores');
    await crop(lineOf(block, 'Cota de malha'), 'recorte-modificadores-linha-cota');
    await crop(lineOf(block, 'Espada longa'), 'recorte-modificadores-linha-espada');
    await crop(lineOf(block, 'Arco longo'), 'recorte-modificadores-linha-arco-carregado');
    await shootBonus(p, 'ficha-ataques', width, colorScheme, attacks);
    await crop(swordRow, 'recorte-ataques-linha-espada');
    await crop(attacks.getByRole('row').filter({ hasText: 'Golpe desarmado' }), 'recorte-ataques-linha-sem-bonus');

    // The same column, in order: the block, then the attacks. Narrower than 1200 px the equipment comes under them, in the same
    // column; at 1280 it has the fourth column. From 768 the saves and skills have a column beside (after it at 768, before it at 1280).
    const blockBox = await boxOf(block);
    const attacksBox = await boxOf(attacks);
    const gearBox = await boxOf(gearOf(p));
    const savesBox = await boxOf(p.getByRole('region', { name: 'Testes de resistência' }));
    expect(attacksBox.x, 'the attacks share the block column').toBeCloseTo(blockBox.x, 0);
    expect(attacksBox.width).toBeCloseTo(blockBox.width, 0);
    expect(attacksBox.y).toBeGreaterThanOrEqual(blockBox.y + blockBox.height);
    if (width < 1200) {
      expect(gearBox.x, 'the equipment stays in the column').toBeCloseTo(blockBox.x, 0);
      expect(gearBox.y).toBeGreaterThanOrEqual(attacksBox.y + attacksBox.height);
    } else {
      expect(gearBox.x).toBeGreaterThanOrEqual(blockBox.x + blockBox.width);
    }
    if (width === 390) {
      expect(savesBox.x, 'one column on a phone').toBeCloseTo(blockBox.x, 0);
    } else if (width < 1200) {
      expect(savesBox.x, 'the saves have the column beside').toBeGreaterThanOrEqual(blockBox.x + blockBox.width);
    } else {
      expect(savesBox.x + savesBox.width, 'the saves have the column before').toBeLessThanOrEqual(blockBox.x);
    }

    // The longbow equipped: the shield is idle, and its line says why, once, with no note of the sheet.
    const equipment = gearOf(p);
    await equipment.getByRole('button', { name: /^Equipar .*Arco longo/ }).click();
    await expect(equipment.getByRole('button', { name: /^Guardar .*Arco longo/ })).toBeVisible();
    await expect(block.locator('.modifiers__item')).toHaveCount(4);
    await expect(lineOf(block, 'Escudo')).toHaveClass(/modifiers__item--idle/);
    await expect(block.getByText(shieldReason)).toHaveCount(1);
    await expect(block.getByText(idleReason)).toHaveCount(0);
    await expect(p.getByText('O escudo não conta na CA')).toHaveCount(0);
    await expectScreenPasses(p, `A ficha, o escudo parado nos modificadores ${where}`);
    await shootBonus(p, 'ficha-modificadores-escudo-parado', width, colorScheme, block);
    await crop(block, 'recorte-modificadores-escudo-parado');
    await crop(lineOf(block, 'Escudo'), 'recorte-modificadores-linha-escudo-parado');

    // No bonus on any piece: no block, no chip, and the idle shield is said once, by the line under the armor class.
    await masterSetsBonuses(m, campaignId, table.characterId, () => []);
    await openLive(p, route);
    await expect(p.getByRole('heading', { name: 'Modificadores de itens' })).toHaveCount(0);
    await expect(modifiersOf(p)).toHaveCount(0);
    await expect(attacksOf(p).locator('app-bonus-chip')).toHaveCount(0);
    const note = p.locator('app-combat-stats').getByText(/^O escudo não conta na CA:/);
    await expect(note).toHaveCount(1);
    await expect(note).toBeVisible();
    await expectScreenPasses(p, `A ficha sem bônus, sem o bloco ${where}`);
    await shootBonus(p, 'ficha-sem-bonus', width, colorScheme, attacksOf(p));
    await crop(attacksOf(p).getByRole('row').filter({ hasText: 'Espada longa' }), 'recorte-ataques-linha-espada-sem-bonus');
    await gearOf(p).getByRole('button', { name: /^Guardar .*Arco longo/ }).click();
    await expect(gearOf(p).getByRole('button', { name: /^Equipar .*Arco longo/ })).toBeVisible();
    await masterSetsBonuses(m, campaignId, table.characterId, () => bonusCombatSheet.itemBonuses);

    // The master reads another sheet: a creature with a weapon and no bonus has neither chip nor block.
    await openLive(m, `/campaigns/${campaignId}/characters/${table.captainId}`);
    await expect(attacksOf(m).getByRole('row')).not.toHaveCount(1);
    await expect(attacksOf(m).locator('app-bonus-chip')).toHaveCount(0);
    await expect(modifiersOf(m)).toHaveCount(0);
    await expectScreenPasses(m, `A ficha do mestre, uma criatura sem bônus ${where}`);
    await shootBonus(m, 'ficha-mestre-sem-bonus', width, colorScheme, attacksOf(m));

    // The combat: the action rows with icon-only marks and the chip, and the fold's warning.
    await beginAttackCombatRPC(m, table, { Toren: 20, 'Capitão Goblin': 15, 'Goblin 1': 5, 'Goblin 2': 4 });
    await openSessionPage(p, campaignId);
    const tab = await openActionTab(p, 'Ataques');
    const swordAction = tab.locator('app-action-row').filter({ has: p.getByRole('button', { name: 'Atacar com Espada longa' }) });
    await expect(swordAction.locator('app-bonus-chip')).toHaveCount(1);
    await expect(swordAction.locator('.weapon-tags__chip')).toHaveCount(1);
    await expect(swordAction.locator('.weapon-tags__tag')).toHaveCount(0);
    await expect(swordAction.getByText('Bônus mágico, já somado')).toHaveCount(0);
    const fistAction = tab.locator('app-action-row').filter({ has: p.getByRole('button', { name: 'Atacar com Golpe desarmado' }) });
    await expect(fistAction.locator('app-bonus-chip')).toHaveCount(0);
    await expectScreenPasses(p, `Combate, as linhas de ataque com o chip ${where}`);
    await shootBonus(p, 'combate-ataques', width, colorScheme, swordAction);
    await crop(swordAction, 'recorte-combate-linha-espada');
    await crop(fistAction, 'recorte-combate-linha-sem-bonus');

    const fold = tab.locator('app-fold').filter({ has: p.getByRole('heading', { name: 'Sacar ou guardar' }) });
    const warning = fold.getByText('Sacar o Arco longo desativa o escudo: CA 21 → 18.');
    await expect(warning).toHaveCount(1);
    const gearRow = (name: string) => fold.locator('.gear-row').filter({ hasText: name });
    await expect(gearRow('Escudo').locator('app-bonus-chip')).toHaveCount(1);
    await expect(gearRow('Arco longo').locator('.bonus-chip--idle')).toHaveCount(1);
    await expectScreenPasses(p, `Combate, Sacar ou guardar com o aviso do escudo ${where}`);
    await shootBonus(p, 'combate-gaveta', width, colorScheme, fold);
    await crop(warning, 'recorte-gaveta-aviso');
    await crop(gearRow('Escudo'), 'recorte-gaveta-linha-escudo');
    await crop(gearRow('Espada longa'), 'recorte-gaveta-linha-espada');
    await crop(gearRow('Arco longo'), 'recorte-gaveta-linha-arco-carregado');

    // The legend under the tab: only the chips the rows draw, in the sheet's order, hidden from a screen reader.
    const legend = tab.locator('app-chip-legend ul');
    await expect(tab.locator('app-chip-legend')).toHaveCount(1);
    await expect(legend.locator('li')).toHaveText([/Prateada$/, /Bônus mágico, já somado$/]);
    await expect(legend).toHaveAttribute('aria-hidden', 'true');
    await expect(legend).toHaveAttribute('data-chip-legend', '');
    await expect(fold.locator('app-chip-legend')).toHaveCount(0);
    await expectScreenPasses(p, `Combate, a legenda dos chips sob as abas ${where}`);
    await shootBonus(p, 'combate-legenda', width, colorScheme, legend);
    await crop(legend, 'recorte-combate-legenda');

    // The attack sheet: the header says the words once, after the marks.
    await p.getByRole('button', { name: 'Atacar com Espada longa' }).click();
    const sheet = p.getByRole('dialog', { name: 'Atacar com Espada longa' });
    await viaTargetList(p, sheet);
    await expect(sheet.getByText('Bônus mágico, já somado')).toHaveCount(1);
    await expect(sheet.locator('app-bonus-chip')).toHaveCount(1);
    await expect(sheet.getByRole('list', { name: 'Marcas da arma' })).toContainText('Prateada');
    await expectScreenPasses(p, `Combate, a folha de ataque com o bônus mágico ${where}`);
    await shootBonus(p, 'combate-folha-ataque', width, colorScheme, sheet);
    await crop(sheet.locator('.sheet__head'), 'recorte-folha-ataque-cabecalho');
    await crop(sheet.locator('.sheet__sub'), 'recorte-folha-ataque-chip');
    await sheet.getByRole('button', { name: 'Fechar' }).click();
    await expect(sheet).toHaveCount(0);

    // No chip on any row (no mark, no bonus): the legend is not drawn.
    await masterSetsBonuses(m, campaignId, table.characterId, () => [], []);
    await openSessionPage(p, campaignId);
    const bare = await openActionTab(p, 'Ataques');
    await expect(bare.getByRole('button', { name: 'Atacar com Espada longa' })).toBeVisible();
    await expect(bare.locator('app-bonus-chip')).toHaveCount(0);
    await expect(bare.locator('app-chip-legend ul')).toHaveCount(0);
    await expectScreenPasses(p, `Combate, sem chips e sem a legenda ${where}`);
    await shootBonus(p, 'combate-sem-chips', width, colorScheme, bare.locator('app-action-row').first());
  } finally {
    if (campaignId) {
      await endOpenSessionRPC(m, campaignId);
    }
    await master.close();
    await player.close();
  }
}

for (const [colorScheme, theme] of [['light', 'claro'], ['dark', 'escuro']] as const) {
  test(`o bônus mágico na ficha e no combate (modificadores, ataques, linhas de ação, folha de ataque e gaveta) passa no axe e nas conferências de layout no tema ${theme}, em 390, 768 e 1280`, { tag: ['@a11y', '@564'] }, async ({ browser }) => {
    test.setTimeout(900_000);
    for (const width of ATT_WIDTHS) {
      await scanBonusCombatScreens(browser, colorScheme, width);
    }
  });
}

/**
 * The sheet of a druid of the Circle of the Land with an attuned Ring of Protection, at one width: the spells the circle always
 * prepares with their tag, the counter that leaves them out of the limit and the ring's two "Modificadores de itens" lines. It
 * passes axe and the layout checks and is saved (`E2E_SHOTS_DIR`).
 */
async function scanCircleSpellsSheet(browser: Browser, colorScheme: 'light' | 'dark', width: number): Promise<void> {
  const viewport = attViewport(width);
  const master = await browser.newContext({ storageState: authStatePath('Mestre Teste'), colorScheme, viewport, ...attunementScale });
  const player = await browser.newContext({ storageState: authStatePath('Jogador Teste'), colorScheme, viewport, ...attunementScale });
  const m = await master.newPage();
  const p = await player.newPage();
  const where = `(${colorScheme}, ${width}px)`;
  try {
    await m.goto('/');
    await p.goto('/');
    const { campaignId } = await emptyTable(m, p, `Círculo da Terra ${Date.now()}`);
    const characterId = await createSheetRPC(p, campaignId, {
      kind: 'CHARACTER_KIND_PLAYER',
      name: 'Folhaverde',
      sheet: {
        full: {
          baseScores: { strength: 10, dexterity: 14, constitution: 13, intelligence: 12, wisdom: 15, charisma: 8 },
          raceKey: 'race:human',
          classes: [{ classKey: 'class:druid', level: 3, subclassKey: 'subclass:land' }],
          backgroundKey: 'background:acolyte',
          skillProficiencyKeys: ['skill:nature', 'skill:perception'],
          featureChoiceKeys: ['feature:circle-of-the-land-forest', 'feature:bonus-cantrip=spell:mending'],
          preparedSpellKeys: ['spell:entangle', 'spell:goodberry'],
          hitPoints: { method: 'HIT_POINTS_METHOD_AVERAGE' },
          magicItems: [{ key: 'item:ring-of-protection' }],
        },
      },
    });
    const read = await callRPC(m, 'meurpg.characters.v1.CharacterService/GetCharacter', { campaignId, characterId });
    expect(read.ok(), await read.text()).toBeTruthy();
    const entryId = (await read.json()).character.sheet.full.magicItems[0].id as string;
    const attuned = await callRPC(m, 'meurpg.characters.v1.CharacterService/SetAttunement', { campaignId, characterId, entryId, attuned: true });
    expect(attuned.ok(), await attuned.text()).toBeTruthy();

    await openLive(p, `/campaigns/${campaignId}/characters/${characterId}`);
    const block = p.getByRole('region', { name: 'Modificadores de itens' });
    const saveLine = block.locator('.modifiers__item').filter({ hasText: 'nos testes de resistência' });
    await expect(saveLine.locator('.modifiers__name')).toHaveText('+1 · Anel de proteção');
    await expect(block.locator('.modifiers__item')).toHaveCount(2);
    const magic = p.getByRole('region', { name: /^Magias de druida/ });
    const counter = magic.getByText('2 de 6 preparadas', { exact: true });
    await expect(counter).toBeVisible();
    await expect(magic.getByText('Mais 2 sempre preparadas, do Círculo da Terra, fora do limite.')).toBeVisible();
    await expect(p.locator('.spell__tag').filter({ hasText: 'Sempre preparada' })).toHaveCount(2);
    await expectScreenPasses(p, `A ficha do druida com magias do círculo e o anel ${where}`);
    await shootBonus(p, 'ficha-druida-circulo', width, colorScheme, counter);
  } finally {
    await master.close();
    await player.close();
  }
}

for (const [colorScheme, theme] of [['light', 'claro'], ['dark', 'escuro']] as const) {
  test(`a ficha de um druida com magias do círculo e o anel de proteção passa no axe e nas conferências de layout no tema ${theme}, em 390, 768 e 1280`, { tag: ['@a11y', '@1705', '@1017'] }, async ({ browser }) => {
    test.setTimeout(300_000);
    for (const width of ATT_WIDTHS) {
      await scanCircleSpellsSheet(browser, colorScheme, width);
    }
  });
}

/**
 * "Descansos e dados de vida" (PM-07b 9, 10): the master's rest card (idle, the short and the long rest asking, done, and the
 * long rest's warning once one was taken), and the player's "Gastar dados de vida" sheet (the app and the typed roll, the typed
 * number out of range and valid, a die spent, and no dice left), then the "Recursos" counters on the character sheet.
 */
async function scanRestScreens(browser: Browser, colorScheme: 'light' | 'dark', width: number): Promise<void> {
  const viewport = { width, height: width <= 390 ? 700 : 900 };
  const master = await newSignedInContext(browser, 'Mestre Teste', { colorScheme, viewport });
  const player = await newSignedInContext(browser, 'Jogador Teste', { colorScheme, viewport });
  const m = await master.newPage();
  const p = await player.newPage();
  m.setDefaultTimeout(20_000);
  p.setDefaultTimeout(20_000);
  const where = `(${colorScheme}, ${width}px)`;
  let campaignId = '';
  try {
    await m.goto('/');
    await p.goto('/');
    const table = await tableForLevelUp(m, p, `Acessibilidade descansos ${Date.now()}`, { build: toren, sheet: torenSheet, milestone: false });
    campaignId = table.campaignId;
    // Toren: 10 of 46 hit points, 3 of 5 d10 spent, Second Wind and Action Surge used.
    await spendForRestRPC(m, campaignId, table.characterId);

    // The master's card: idle, then the two questions, each with the focus on the button that was tapped.
    await openSessionPage(m, campaignId, 'grupo');
    const card = m.getByRole('region', { name: 'Descanso' });
    await expect(card.getByRole('button', { name: 'Descanso curto' })).toBeVisible();
    await expectScreenPasses(m, `Descanso, o cartão do mestre ${where}`);
    await card.getByRole('button', { name: 'Descanso curto' }).click();
    const question = card.getByRole('alertdialog', { name: 'Começar o descanso curto?' });
    await expect(question).toContainText('Retomar o Fôlego: Toren 1 de 1');
    await expectScreenPasses(m, `Descanso curto, a confirmação ${where}`);
    await card.getByRole('button', { name: 'Descanso longo' }).click();
    await expect(card.getByRole('alertdialog', { name: 'Começar o descanso longo?' })).toContainText('Metade dos dados de vida');
    await expectScreenPasses(m, `Descanso longo, a confirmação ${where}`);
    await card.getByRole('button', { name: 'Cancelar' }).click();
    await expect(card.getByRole('alertdialog')).toHaveCount(0);

    // The player's sheet of hit dice: the two ways to roll, the typed number, a die spent, no dice left. The dice are
    // spent at the end of a short rest.
    await takeShortRestRPC(m, campaignId);
    await openSessionPage(p, campaignId);
    await openSheetTab(p);
    await p.getByRole('button', { name: 'Gastar dados de vida' }).click();
    const dice = p.getByRole('dialog', { name: 'Gastar dados de vida' });
    await expect(dice.getByRole('button', { name: 'Digitar o resultado' })).toBeVisible();
    await expectScreenPasses(p, `Gastar dados de vida, escolher como rolar ${where}`);
    await dice.getByRole('button', { name: 'Digitar o resultado' }).click();
    await expectScreenPasses(p, `Gastar dados de vida, número a digitar ${where}`);
    await dice.getByLabel(/Role 1d10/).fill('27');
    await expect(dice.getByRole('alert').filter({ hasText: 'Digite um número de 1 a 10' })).toBeVisible();
    await expectScreenPasses(p, `Gastar dados de vida, número fora de 1 a 10 ${where}`);
    await dice.getByLabel(/Role 1d10/).fill('6');
    await dice.getByRole('button', { name: 'Confirmar 6' }).click();
    await expect(dice.getByRole('list', { name: 'Dados gastos agora' })).toContainText('Rolou 6 + 3 = 9 · recuperou 9 PV');
    await expectScreenPasses(p, `Gastar dados de vida, um dado gasto ${where}`);
    await dice.getByRole('button', { name: /^Rolar d10 no app/ }).click();
    await expect(dice.getByRole('list', { name: 'Dados gastos agora' }).getByRole('listitem')).toHaveCount(2);
    await expect(dice.getByText('Não há dados de vida para gastar.')).toBeVisible();
    await expectScreenPasses(p, `Gastar dados de vida, nenhum dado sobrando ${where}`);
    await dice.locator('button', { hasText: 'Fechar' }).click();
    await expect(p.getByRole('dialog')).toHaveCount(0);

    // The rests taken: the done line, and the long rest's warning once one was taken.
    await card.getByRole('button', { name: 'Descanso curto' }).click();
    await card.getByRole('button', { name: 'Descansar' }).click();
    await expect(card.getByText('Descanso curto feito.').first()).toBeVisible();
    await expectScreenPasses(m, `Descanso curto, feito ${where}`);
    await card.getByRole('button', { name: 'Descanso longo' }).click();
    await card.getByRole('button', { name: 'Descansar' }).click();
    await expect(card.getByText('Descanso longo feito.').first()).toBeVisible();
    // The numbers from before the rest, folded, for a rest taken by mistake (RN-02).
    const before = card.getByRole('button', { name: /Como estava antes/ });
    await expect(before).toHaveAttribute('aria-expanded', 'false');
    await expectScreenPasses(m, `Descanso longo, feito, com "Como estava antes" fechado ${where}`);
    await before.click();
    await expect(card.getByText('Volte a estes números em')).toBeVisible();
    await expectScreenPasses(m, `Descanso longo, "Como estava antes" aberto ${where}`);
    await card.getByRole('button', { name: 'Descanso longo' }).click();
    await expect(card.getByText('Já houve um descanso longo nesta sessão.')).toBeVisible();
    await expectScreenPasses(m, `Descanso longo, com o aviso do outro descanso ${where}`);
    await card.getByRole('button', { name: 'Cancelar' }).click();

    // "Recursos" on the character sheet (a fighter has no spell slots), live while the session is open.
    await open(p, `/campaigns/${campaignId}/characters/${table.characterId}`);
    await expect(p.getByRole('region', { name: 'Recursos' }).getByRole('listitem').filter({ hasText: 'Retomar o Fôlego' })).toContainText('1 de 1');
    await expectScreenPasses(p, `Ficha, os recursos ${where}`);
  } finally {
    if (campaignId) {
      await endOpenSessionRPC(m, campaignId);
    }
    await master.close();
    await player.close();
  }
}

test('os descansos e os dados de vida passam no axe e nas conferências de layout no tema claro, no desktop', { tag: ['@a11y', '@MR-012', '@RN-02'] }, async ({ browser }) => {
  test.setTimeout(240_000);
  await scanRestScreens(browser, 'light', 1280);
});

test('os descansos e os dados de vida passam no axe e nas conferências de layout no tema escuro, no desktop de 1024', { tag: ['@a11y', '@MR-012', '@RN-02'] }, async ({ browser }) => {
  test.setTimeout(240_000);
  await scanRestScreens(browser, 'dark', 1024);
});

test('os descansos e os dados de vida passam no axe e nas conferências de layout no tema escuro, no celular', { tag: ['@a11y', '@MR-012', '@RN-02'] }, async ({ browser }) => {
  test.setTimeout(240_000);
  await scanRestScreens(browser, 'dark', 390);
});

test('os descansos e os dados de vida passam no axe e nas conferências de layout no tema claro, no celular de 320', { tag: ['@a11y', '@MR-012', '@RN-02'] }, async ({ browser }) => {
  test.setTimeout(240_000);
  await scanRestScreens(browser, 'light', 320);
});

/**
 * The sheet that keeps a feat, then one that keeps an option, whose prerequisite is a class the master switched off (#580, board
 * 580-05, RN-23): the owner reads "uma condição que a mesa não mostra" and the row says "Não vale agora"; the master reads the
 * class by its name.
 */
/**
 * The rows and the banner of a sheet that keeps a lost feat or option (#580, board 580-05): the option row has no label on the right
 * and says "Opção de <feature>" under its name, 16 px in; the lost name is muted; the tag is the dashed pending tag, 22 px high with
 * 12 px text; "Pré-requisito perdido." has 16 px above and below it (the empty banners and the live region add nothing).
 */
async function expectLostRows(page: Page, table: LostTable, kind: LostKind, where: string): Promise<void> {
  const row = page.locator('details.feature', { has: page.locator('.feature__lost') }).filter({ hasText: table.entryName });
  await expect(row, `uma linha perdida ${where}`).toHaveCount(1);
  await expect(row.locator('.feature__name')).toHaveText(table.entryName);
  const look = await row.evaluate((el) => {
    const css = (node: Element) => getComputedStyle(node);
    const tag = el.querySelector('.feature__lost')!;
    const name = el.querySelector('.feature__name')!;
    const list = el.closest('ul')!.getBoundingClientRect();
    const muted = document.querySelector('details.feature:not(.feature--option) .feature__source');
    const optionRows = [...document.querySelectorAll('details.feature--option')];
    return {
      tagHeight: tag.getBoundingClientRect().height,
      tagFont: css(tag).fontSize,
      tagBorder: css(tag).borderTopStyle,
      tagInk: css(tag).color,
      tagLine: css(tag).borderTopColor,
      nameInk: css(name).color,
      mutedInk: muted ? css(muted).color : '',
      option: el.classList.contains('feature--option'),
      source: !!el.querySelector('.feature__source'),
      sub: el.querySelector('.feature__sub')?.textContent?.trim() ?? '',
      indent: name.getBoundingClientRect().left - list.left,
      optionRows: optionRows.map((r) => ({
        source: !!r.querySelector('.feature__source'),
        sub: r.querySelector('.feature__sub')?.textContent?.trim() ?? '',
        indent: r.querySelector('.feature__name')!.getBoundingClientRect().left - r.closest('ul')!.getBoundingClientRect().left,
      })),
    };
  });
  expect(look.tagHeight, `a etiqueta "Não vale agora" tem 22 px de altura ${where}`).toBe(22);
  expect(look.tagFont, `a etiqueta tem texto de 12 px ${where}`).toBe('12px');
  expect(look.tagBorder, `a etiqueta tem borda tracejada ${where}`).toBe('dashed');
  expect(look.tagInk, `a etiqueta na cor de aviso ${where}`).toBe(look.tagLine);
  expect(look.nameInk, `o nome da linha perdida em tinta suave ${where}`).toBe(look.mutedInk);
  if (kind !== 'feat') {
    expect(look.option && !look.source, `a linha da opção não tem rótulo à direita ${where}`).toBe(true);
    expect(look.sub, `a linha da opção diz de quem ela é ${where}`).toBe('Opção de ' + table.featName);
  } else {
    expect(look.option, `o talento não é uma linha de opção ${where}`).toBe(false);
    expect(look.sub).toBe('');
  }
  // Every option row, lost or not (the fighting style the sheet picked too): no label on the right, "Opção de ...", 16 px in.
  for (const [i, option] of look.optionRows.entries()) {
    expect(option.source, `a opção ${i + 1} sem rótulo à direita ${where}`).toBe(false);
    expect(option.sub.startsWith('Opção de '), `a opção ${i + 1} diz "Opção de ..." ${where}`).toBe(true);
    expect(option.indent, `a opção ${i + 1} entra 16 px ${where}`).toBe(16);
  }
  const banner = await page.getByRole('note', { name: 'Pendências de regra' }).evaluate((el) => {
    const box = el.getBoundingClientRect();
    const seen = (node: Element) => {
      const r = node.getBoundingClientRect();
      return r.height > 1 && getComputedStyle(node).position !== 'absolute';
    };
    let before = el.previousElementSibling;
    while (before && !seen(before)) {
      before = before.previousElementSibling;
    }
    let after = el.nextElementSibling;
    while (after && !seen(after)) {
      after = after.nextElementSibling;
    }
    return { above: before ? box.top - before.getBoundingClientRect().bottom : -1, below: after ? after.getBoundingClientRect().top - box.bottom : -1 };
  });
  expect(banner.above, `16 px acima de "Pré-requisito perdido." ${where}`).toBe(16);
  expect(banner.below, `16 px abaixo de "Pré-requisito perdido." ${where}`).toBe(16);
}

async function scanLostPrerequisite(browser: Browser, colorScheme: 'light' | 'dark', width: number, reader: 'owner' | 'master' | 'locked-owner'): Promise<void> {
  const master = await browser.newContext({ storageState: authStatePath('Mestre Teste'), colorScheme, viewport: sizeOf(width) });
  const player = await browser.newContext({ storageState: authStatePath('Jogador Teste'), colorScheme, viewport: sizeOf(width) });
  const m = await master.newPage();
  const p = await player.newPage();
  const where = `(${reader === 'owner' ? 'dono' : 'mestre'}, ${colorScheme}, ${width}px)`;
  try {
    await Promise.all([m.goto('/'), p.goto('/')]);
    for (const kind of ['feat', 'option', 'both'] as const) {
      const table = await lostPrerequisiteTable(m, p, `Acessibilidade pré-requisito perdido ${Date.now()}`, kind, true);
      const page = reader === 'owner' ? p : m;
      await open(page, `/campaigns/${table.campaignId}/characters/${table.characterId}`);
      const asked = reader === 'owner' ? 'uma condição que a mesa não mostra' : 'Ordem Esquecida 3, e Toren não tem nível de Ordem Esquecida';
      await expect(page.getByText(`${table.entryName} pede ${asked}:`)).toBeVisible();
      await expect(page.getByText('Pré-requisito perdido.').first()).toBeVisible();
      await expect(page.getByText('Não vale agora')).toHaveCount(kind === 'both' ? 2 : 1);
      if (kind === 'both') {
        // The feat and its option, lost together, are two lines of one list in "Pendências de regra".
        await expect(page.getByRole('note', { name: 'Pendências de regra' }).locator('li')).toHaveCount(2);
        await expect(page.getByText(`${table.alsoName} pede ${asked}:`)).toBeVisible();
      }
      await expectLostRows(page, table, kind, where);
      // The story sits beside the features on a tablet, never over them: the heading of the features stays in sight.
      const features = await page.locator('app-features-panel').boundingBox();
      const story = await page.locator('app-story-panel').boundingBox();
      expect(features && story && features.x < story.x + story.width && story.x < features.x + features.width && features.y < story.y + story.height && story.y < features.y + features.height, `a história cobre as características ${where}`).toBe(false);
      await expectScreenPasses(page, `Ficha com ${{ feat: 'o talento', option: 'a opção', both: 'o talento e a opção' }[kind]} de pré-requisito perdido ${where}`);
    }
  } finally {
    await Promise.all([master.close(), player.close()]);
  }
}

test('a ficha com o talento e a opção de pré-requisito perdido, que o dono lê sem o nome escondido, passa no axe e nas conferências de layout no tema claro, no celular', { tag: ['@a11y', '@MR-025', '@MR-040'] }, async ({ browser }) => {
  test.setTimeout(240_000);
  await scanLostPrerequisite(browser, 'light', 390, 'owner');
});

test('a ficha com o talento e a opção de pré-requisito perdido, que o dono lê sem o nome escondido, passa no axe e nas conferências de layout no tema escuro, no desktop', { tag: ['@a11y', '@MR-025', '@MR-040'] }, async ({ browser }) => {
  test.setTimeout(240_000);
  await scanLostPrerequisite(browser, 'dark', 1280, 'owner');
});

test('a ficha com o talento e a opção de pré-requisito perdido, que o mestre lê com o nome, passa no axe e nas conferências de layout no tema escuro, no tablet', { tag: ['@a11y', '@MR-025', '@MR-040'] }, async ({ browser }) => {
  test.setTimeout(240_000);
  await scanLostPrerequisite(browser, 'dark', 768, 'master');
});

// The level-up's "Falta escolher" chip and its stepper on a tablet (#580, board 580-04): the five steps end inside the card's right edge
// (the viewport's edge is not enough: the page's gutter is 48 px there), the chip is the pending tag in the colour of the footer line,
// and it sits 12 px above the "Aumentar habilidades / Um talento" control.
async function scanLevelUpFeatChip(browser: Browser, colorScheme: 'light' | 'dark', width: number): Promise<void> {
  const master = await browser.newContext({ storageState: authStatePath('Mestre Teste'), colorScheme, viewport: sizeOf(width) });
  const player = await browser.newContext({ storageState: authStatePath('Jogador Teste'), colorScheme, viewport: sizeOf(width) });
  const m = await master.newPage();
  const p = await player.newPage();
  const where = `(${colorScheme}, ${width}px)`;
  try {
    await Promise.all([m.goto('/'), p.goto('/')]);
    const table = await tableForLevelUp(m, p, `Acessibilidade chip ${Date.now()}`, { session: false });
    await createPrerequisiteFeatsRPC(m, table.campaignId);
    await open(p, `/campaigns/${table.campaignId}/characters/${table.characterId}/level-up`);
    await passClassStep(p);
    await pickRadio(p, 'Um talento');
    const chip = p.locator('app-abilities-step .asi-head .mr-tag');
    await expect(chip).toHaveText('Falta escolher');

    const geometry = await p.evaluate(() => {
      const rect = (selector: string) => document.querySelector(selector)!.getBoundingClientRect();
      const bar = rect('app-steps-bar');
      const card = rect('#pick-abilities');
      return {
        steps: [...document.querySelectorAll('app-steps-bar .step')].map((s) => s.getBoundingClientRect().right),
        barRight: bar.right,
        cardRight: card.right,
        headBottom: rect('.asi-head').bottom,
        chipBottom: rect('.asi-head .mr-tag').bottom,
        modeTop: rect('#pick-abilities .mode').top,
        overflow: document.documentElement.scrollWidth - window.innerWidth,
      };
    });
    expect(geometry.steps, `o passo a passo tem os cinco passos ${where}`).toHaveLength(5);
    for (const [i, right] of geometry.steps.entries()) {
      expect(right, `o passo ${i + 1} termina dentro do cartão ${where}`).toBeLessThanOrEqual(Math.min(geometry.barRight, geometry.cardRight) + 0.5);
    }
    expect(geometry.overflow, `a página sem rolagem lateral ${where}`).toBeLessThanOrEqual(0);
    expect(geometry.modeTop - Math.max(geometry.headBottom, geometry.chipBottom), `o chip a 12 px do controle ${where}`).toBeCloseTo(12, 0);

    const inkOf = (locator: Locator) => locator.evaluate((el) => getComputedStyle(el).color);
    await expect(chip).toHaveClass(/mr-tag--pending/);
    await expect(chip).not.toHaveClass(/mr-tag--danger/);
    expect(await inkOf(chip), `o chip na cor da linha "Falta escolher o talento." ${where}`).toBe(await inkOf(p.locator('.foot__reason')));
    await expectScreenPasses(p, `Subir de nível, o chip "Falta escolher" e o passo a passo ${where}`);
  } finally {
    await Promise.all([master.close(), player.close()]);
  }
}

test('o chip "Falta escolher" do subir de nível e o passo a passo cabem no cartão no tema escuro, no tablet', { tag: ['@a11y', '@MR-025', '@MR-040'] }, async ({ browser }) => {
  test.setTimeout(180_000);
  await scanLevelUpFeatChip(browser, 'dark', 768);
});

test('o chip "Falta escolher" do subir de nível e o passo a passo cabem no cartão no tema claro, no tablet', { tag: ['@a11y', '@MR-025', '@MR-040'] }, async ({ browser }) => {
  test.setTimeout(180_000);
  await scanLevelUpFeatChip(browser, 'light', 768);
});

/** "Habilidade acima de 20" on the sheet (#1240): the owner who can edit, an item score on the sheet, an item alone and a locked sheet. */
async function scanScoreAbove20(browser: Browser, colorScheme: 'light' | 'dark', width: number): Promise<void> {
  const master = await browser.newContext({ storageState: authStatePath('Mestre Teste'), colorScheme, viewport: sizeOf(width) });
  const player = await browser.newContext({ storageState: authStatePath('Jogador Teste'), colorScheme, viewport: sizeOf(width) });
  const m = await master.newPage();
  const p = await player.newPage();
  const where = `(${colorScheme}, ${width}px)`;
  const wayOut = 'O valor que um item dá vai em “Valor com item”, no editor.';
  let campaignId = '';
  try {
    await Promise.all([m.goto('/'), p.goto('/')]);
    campaignId = (await emptyTable(m, p, `Acessibilidade acima de 20 ${Date.now()}`)).campaignId;
    const characterId = await createSheetRPC(p, campaignId, icaroSheetBody('class:fighter'));
    const route = `/campaigns/${campaignId}/characters/${characterId}`;
    const notice = p.getByRole('note', { name: 'Pendências de regra' });
    const sixMore = { strength: 6 };

    await masterSetsAbilityPartsRPC(m, campaignId, characterId, { extraAbilityBonuses: sixMore });
    await open(p, route);
    await expect(notice).toContainText('Habilidade acima de 20.');
    await expect(notice).toContainText(wayOut);
    await expectScreenPasses(p, `Ficha acima de 20, quem pode editar ${where}`);

    await masterSetsAbilityPartsRPC(m, campaignId, characterId, { extraAbilityBonuses: sixMore, itemAbilityScores: { strength: 23 } });
    await open(p, route);
    await expect(notice).toContainText('Habilidade acima de 20.');
    await expect(notice).not.toContainText(wayOut);
    await expectScreenPasses(p, `Ficha acima de 20, com valor de item ${where}`);

    await masterSetsAbilityPartsRPC(m, campaignId, characterId, { itemAbilityScores: { strength: 21 } });
    await open(p, route);
    await expect(p.locator('app-ability-medallions')).toContainText('21');
    await expect(notice).toHaveCount(0);
    await expectScreenPasses(p, `Ficha com 21 só pelo item, sem aviso ${where}`);

    await masterSetsAbilityPartsRPC(m, campaignId, characterId, { extraAbilityBonuses: sixMore });
    await startSessionRPC(m, campaignId);
    await open(p, route);
    await expect(notice).toContainText('Habilidade acima de 20.');
    await expect(notice).not.toContainText(wayOut);
    await expectScreenPasses(p, `Ficha travada acima de 20, só a primeira frase ${where}`);
  } finally {
    if (campaignId) {
      await endOpenSessionRPC(m, campaignId);
    }
    await Promise.all([master.close(), player.close()]);
  }
}

test('o aviso de habilidade acima de 20 passa no axe e nas conferências de layout no tema claro, no desktop', { tag: ['@a11y', '@MR-004'] }, async ({ browser }) => {
  test.setTimeout(180_000);
  await scanScoreAbove20(browser, 'light', 1280);
});

test('o aviso de habilidade acima de 20 passa no axe e nas conferências de layout no tema escuro, no celular', { tag: ['@a11y', '@MR-004'] }, async ({ browser }) => {
  test.setTimeout(180_000);
  await scanScoreAbove20(browser, 'dark', 390);
});

// "Trocar escolhas" with the class's own groups (#1241, #1124): a warlock from 5 to 6, at a level with no ability step, one
// screen for each state of the panel, then the new spell's list and the summary.
async function scanClassSwapScreens(browser: Browser, colorScheme: 'light' | 'dark', width: number): Promise<void> {
  const where = `${colorScheme === 'light' ? 'no tema claro' : 'no tema escuro'}, a ${width} px`;
  const height = width < 768 ? 844 : 800;
  const master = await browser.newContext({ storageState: authStatePath('Mestre Teste'), colorScheme, viewport: { width, height } });
  const player = await browser.newContext({ storageState: authStatePath('Jogador Teste'), colorScheme, viewport: { width, height } });
  const m = await master.newPage();
  const p = await player.newPage();
  let campaignId = '';
  try {
    await m.goto('/');
    await p.goto('/');
    const table = await tableForLevelUp(m, p, `Acessibilidade trocas da classe ${Date.now()}`, {
      build: warlockBuild(5),
      sheet: warlockSheet[5],
    });
    campaignId = table.campaignId;
    await p.goto(`/campaigns/${campaignId}/characters/${table.characterId}/level-up`);
    await passClassStep(p);
    await p.getByRole('button', { name: 'Próximo' }).click();
    const panel = p.getByRole('region', { name: 'Trocar escolhas' });
    const from = panel.getByRole('radiogroup', { name: 'Abrir mão de' });
    const to = panel.getByRole('radiogroup', { name: 'Pegar no lugar' });
    const group = (name: string) => panel.locator('label.opt').filter({ hasText: name }).click();
    await expect(panel).toBeVisible();
    await expectScreenPasses(p, `Trocar escolhas com os conjuntos da classe, sem troca ${where}`);

    await group('Invocação mística');
    await from.getByText('Visão Diabólica').click();
    await panel.getByRole('button', { name: /Ver as outras \d+ opções/ }).click();
    await expectScreenPasses(p, `Troca de invocação pela metade, com as opções bloqueadas ${where}`);
    await to.getByText('Encharcar a Mente').click();
    await expectScreenPasses(p, `Troca de invocação escolhida ${where}`);

    await group('Magia conhecida');
    await panel.getByRole('button', { name: /Descrição de Enfeitiçar Pessoa/ }).first().click();
    await expect(p.getByRole('dialog')).toBeVisible();
    await expectScreenPasses(p, `Troca de magia, o texto de uma magia ${where}`);
    await p.getByRole('dialog').getByRole('button', { name: 'Fechar' }).first().click();
    await from.getByText('Enfeitiçar Pessoa').click();
    await expectScreenPasses(p, `Troca de magia pela metade ${where}`);
    const search = panel.getByRole('searchbox', { name: 'Buscar magia' });
    await search.fill('nada disso');
    await expectScreenPasses(p, `Troca de magia, busca sem resultado ${where}`);
    await search.fill('Padrão');
    await to.getByText('Padrão Hipnótico').click();
    await expectScreenPasses(p, `Duas trocas escolhidas ${where}`);

    await p.getByRole('button', { name: 'Próximo' }).click();
    const spells = p.locator('#pick-spells');
    await spells.getByRole('searchbox', { name: 'Buscar magia' }).fill('Padrão');
    await expect(spells).toContainText('Já entra pela troca deste nível');
    await expectScreenPasses(p, `Magias, a magia que já entra pela troca ${where}`);
    await spells.getByRole('searchbox', { name: 'Buscar magia' }).fill('Voo');
    await spells.locator('label.row__main').filter({ hasText: 'Voo' }).click();
    await p.getByRole('button', { name: 'Próximo' }).click();
    await expect(p.getByRole('region', { name: 'O que muda', exact: true })).toContainText('Padrão Hipnótico');
    await expectScreenPasses(p, `Resumo com as duas trocas da classe ${where}`);

    // Back at the panel with another spell swapped in: the one picked as new is off, with why.
    await p.getByRole('button', { name: 'Voltar', exact: true }).click();
    await p.getByRole('button', { name: 'Voltar', exact: true }).click();
    await expect(panel).toBeVisible();
    await panel.getByRole('searchbox', { name: 'Buscar magia' }).fill('Voo');
    await expect(to).toContainText('Já escolhida como magia nova');
    await expectScreenPasses(p, `Troca de magia, a magia já escolhida como nova ${where}`);
  } finally {
    await endOpenSessionRPC(m, campaignId);
    await master.close();
    await player.close();
  }
}

for (const [scheme, width] of [['light', 1280], ['dark', 390], ['light', 390], ['dark', 1280]] as const) {
  test(`o painel "Trocar escolhas" com os conjuntos da classe passa no axe e nas conferências de layout no tema ${scheme === 'light' ? 'claro' : 'escuro'}, a ${width} px`, { tag: ['@a11y', '@MR-040'] }, async ({ browser }) => {
    test.setTimeout(300_000);
    await scanClassSwapScreens(browser, scheme, width);
  });
}

// The level-up's states that a refusal or a new class reaches: each row signs in the two of them at the theme and
// width, makes its table and ends the session after.
async function scanLevelUpState(
  browser: Browser,
  colorScheme: 'light' | 'dark',
  width: number,
  name: string,
  options: Parameters<typeof tableForLevelUp>[3],
  body: (m: Page, p: Page, campaignId: string, where: string) => Promise<void>,
): Promise<void> {
  const where = `${colorScheme === 'light' ? 'no tema claro' : 'no tema escuro'}, a ${width} px`;
  const viewport = { width, height: width < 768 ? 844 : 800 };
  const master = await browser.newContext({ storageState: authStatePath('Mestre Teste'), colorScheme, viewport });
  const player = await browser.newContext({ storageState: authStatePath('Jogador Teste'), colorScheme, viewport });
  const m = await master.newPage();
  const p = await player.newPage();
  let campaignId = '';
  try {
    await m.goto('/');
    await p.goto('/');
    const table = await tableForLevelUp(m, p, `${name} ${Date.now()}`, options);
    campaignId = table.campaignId;
    await p.goto(`/campaigns/${campaignId}/characters/${table.characterId}/level-up`);
    await body(m, p, campaignId, where);
  } finally {
    if (campaignId) {
      await endOpenSessionRPC(m, campaignId);
    }
    await master.close();
    await player.close();
  }
}

for (const [scheme, width] of [['light', 1280], ['dark', 390]] as const) {
  const theme = `${scheme === 'light' ? 'claro' : 'escuro'}, a ${width} px`;

  // SRD 5.1 "Multiclassing": Doran, a fighter with Carisma 14, takes the Bardo, whose multiclass table gives one instrument.
  test(`o instrumento musical de um Bardo como classe nova passa no axe e nas conferências de layout no tema ${theme}`, { tag: ['@a11y', '@MR-040'] }, async ({ browser }) => {
    test.setTimeout(300_000);
    const build = { ...levelUpToren, name: 'Doran', level: 3, scores: { for: 15, des: 13, con: 13, int: 12, sab: 10, car: 14 } };
    await scanLevelUpState(browser, scheme, width, 'Acessibilidade instrumento', { build }, async (_m, p, _campaignId, where) => {
      await classCard(p, /^Uma classe nova/).click();
      await classCard(p, /^Bardo/).click();
      await expect(p.getByText('Doran · Guerreiro 3 → Guerreiro 3 · Bardo 1')).toBeAttached();
      await p.getByRole('button', { name: 'Próximo' }).click();
      await expect(p.getByRole('heading', { name: 'Pontos de vida de Bardo 1' })).toBeVisible();
      await p.getByRole('button', { name: 'Próximo' }).click();
      const instrument = p.locator('#pick-instrument');
      await expect(instrument.getByRole('heading', { name: 'Instrumento musical' })).toBeVisible();
      await expect(instrument).toContainText('Escolha 1 instrumento. A tabela de multiclasse do Bardo dá um instrumento à escolha.');
      await showAllPicks(instrument);
      await expect(instrument.getByRole('radio', { name: /^Alaúde/ })).not.toBeChecked();
      await expectScreenPasses(p, `Escolhas, o instrumento musical aberto ${where}`);
      await instrument.locator('label.row__main').filter({ hasText: 'Alaúde' }).click();
      await expect(instrument.getByRole('radio', { name: /^Alaúde/ })).toBeChecked();
      await expectScreenPasses(p, `Escolhas, o instrumento musical escolhido ${where}`);
    });
  });

  // lu-04, card 3: the server judges the choices again at "Confirmar". The master turns the table's swap off after the
  // page read its options (a rule of the table sends no hint to the page).
  test(`a troca recusada ao confirmar o nível passa no axe e nas conferências de layout no tema ${theme}`, { tag: ['@a11y', '@MR-040'] }, async ({ browser }) => {
    test.setTimeout(300_000);
    const build = { ...levelUpToren, name: 'Doran', level: 3 };
    const sheet = { featureChoiceKeys: ['feature:fighter-fighting-style-defense'] };
    await scanLevelUpState(browser, scheme, width, 'Acessibilidade troca recusada', { build, sheet }, async (m, p, campaignId, where) => {
      await allowRulePickSwapRPC(m, campaignId);
      await p.reload();
      await passClassStep(p);
      await expect(p.getByText(/Passo 2 de \d+ · Habilidades/)).toBeVisible();
      await p.locator('label.row').filter({ hasText: 'Força' }).click();
      const panel = p.getByRole('region', { name: 'Trocar escolhas' });
      await panel.locator('label.opt').filter({ hasText: 'Estilo de luta' }).click();
      await panel.getByRole('radiogroup', { name: 'Abrir mão de' }).getByText('Defesa').click();
      await panel.getByRole('radiogroup', { name: 'Pegar no lugar' }).getByText('Duelismo').click();
      await expect(panel.getByRole('status')).toHaveText('Trocar Defesa por Duelismo');
      await p.getByRole('button', { name: 'Próximo' }).click();
      await p.getByRole('button', { name: 'Próximo' }).click();
      await expect(p.getByRole('region', { name: 'O que muda', exact: true })).toContainText('Duelismo');
      await setTableRulesRPC(m, campaignId, { pickSwapAllowed: false });
      await p.getByRole('button', { name: 'Confirmar o nível 4' }).click();
      await expect(p.getByRole('alert').filter({ hasText: 'Essa troca de escolha não vale neste nível ou nesta mesa. Tire a troca e confirme o nível.' })).toBeVisible();
      await expect(p.getByRole('button', { name: 'Ir para Habilidades' })).toBeVisible();
      await expectScreenPasses(p, `A troca recusada ao confirmar o nível ${where}`);
    });
  });

  // #1241: a warlock from 2 to 3 asks for the Pacto da Lâmina and, by the swap, an invocation of another boon.
  test(`o aviso da Dádiva e da invocação trocada passa no axe e nas conferências de layout no tema ${theme}`, { tag: ['@a11y', '@MR-040'] }, async ({ browser }) => {
    test.setTimeout(300_000);
    const options = { build: warlockBuild(2), sheet: warlockSheet[2] };
    await scanLevelUpState(browser, scheme, width, 'Acessibilidade Dádiva e troca', options, async (_m, p, _campaignId, where) => {
      await passClassStep(p);
      await p.getByRole('button', { name: 'Próximo' }).click();
      await p.locator('app-picks-step label.row__main').filter({ hasText: 'Pacto da Lâmina' }).click();
      const panel = p.getByRole('region', { name: 'Trocar escolhas' });
      await panel.locator('label.opt').filter({ hasText: 'Invocação mística' }).click();
      await panel.getByRole('radiogroup', { name: 'Abrir mão de' }).getByText('Armadura de Sombras').click();
      await panel.getByRole('button', { name: /Ver as outras \d+ opções/ }).click();
      await panel.getByRole('radiogroup', { name: 'Pegar no lugar' }).getByText('Voz do Mestre das Correntes').click();
      await p.getByRole('button', { name: 'Próximo' }).click();
      await p.locator('#pick-spells label.row__main').first().click();
      await p.getByRole('button', { name: 'Próximo' }).click();
      await p.getByRole('button', { name: 'Confirmar o nível 3' }).click();
      await expect(p.getByRole('alert').filter({ hasText: 'A invocação que entra pela troca exige outra Dádiva do Pacto. Mude uma das duas escolhas.' })).toBeVisible();
      await expect(p.getByRole('button', { name: 'Ir para Escolhas' })).toBeVisible();
      await expectScreenPasses(p, `O aviso da Dádiva e da invocação trocada ${where}`);
    });
  });
}

// A bard locked by a session without its three instruments (RN-33): the page "Completar escolhas pendentes" asks for
// them. The level-up does not: its "Escolhas que ficaram para trás" leaves out the choices that only warn.
async function scanLockedBardInstruments(browser: Browser, colorScheme: 'light' | 'dark', width: number): Promise<void> {
  const where = `${colorScheme === 'light' ? 'no tema claro' : 'no tema escuro'}, a ${width} px`;
  const master = await browser.newContext({ storageState: authStatePath('Mestre Teste'), colorScheme, viewport: sizeOf(width) });
  const player = await browser.newContext({ storageState: authStatePath('Jogador Teste'), colorScheme, viewport: sizeOf(width) });
  const m = await master.newPage();
  const p = await player.newPage();
  let campaignId = '';
  try {
    await Promise.all([m.goto('/'), p.goto('/')]);
    const table = await tableForLevelUp(m, p, `Acessibilidade bardo travado ${Date.now()}`, { build: bardWithoutInstruments, sheet: bardSpells, session: false, milestone: false });
    campaignId = table.campaignId;
    await takeOutInstrumentsRPC(m, campaignId, table.characterId);
    await startSessionRPC(m, campaignId);
    const sheet = `/campaigns/${campaignId}/characters/${table.characterId}`;

    // Not `open`: with a session open the page keeps its stream, so the network is never idle.
    await p.goto(`${sheet}/choices`);
    await expect(p.getByRole('heading', { level: 1, name: 'Completar escolhas pendentes' })).toBeVisible();
    const tools = p.getByRole('region', { name: /Ferramentas/ });
    await expect(tools).toContainText('Falta escolher');
    await expect(tools).toContainText('0 de 3');
    await expectScreenPasses(p, `Completar escolhas, os três instrumentos do bardo em aberto ${where}`);
    for (const name of ['Alaúde', 'Flauta', 'Tambor']) {
      await tools.getByRole('checkbox', { name, exact: true }).click();
    }
    await expect(tools).toContainText('Feito');
    await expect(tools).toContainText('Já escolheu 3');
    // The counter and the button follow the server's answer to the picks.
    await expect(p.getByText('Escolhas feitas: 4 de 4')).toBeVisible();
    await expect(p.getByRole('button', { name: 'Salvar escolhas' })).toBeEnabled();
    await expectScreenPasses(p, `Completar escolhas, os três instrumentos do bardo escolhidos ${where}`);
  } finally {
    if (campaignId) {
      await endOpenSessionRPC(m, campaignId);
    }
    await master.close();
    await player.close();
  }
}

for (const [scheme, width] of [['light', 1280], ['dark', 390]] as const) {
  test(`os instrumentos do bardo numa ficha travada passam no axe e nas conferências de layout no tema ${scheme === 'light' ? 'claro' : 'escuro'}, a ${width} px`, { tag: ['@a11y', '@RN-01', '@RN-33'] }, async ({ browser }) => {
    test.setTimeout(180_000);
    await scanLockedBardInstruments(browser, scheme, width);
  });
}

/** The sheet of hit dice with each of the two refusals of a die (#1248). */
async function scanHitDiceRefusalScreens(browser: Browser, colorScheme: 'light' | 'dark', width: number): Promise<void> {
  await hitDiceRefusals(browser, colorScheme, width, (page, what) => expectScreenPasses(page, `${what} (${colorScheme}, ${width}px)`));
}

test('as recusas de gastar dados de vida passam no axe e nas conferências de layout no tema claro, no desktop', { tag: ['@a11y', '@RN-02'] }, async ({ browser }) => {
  await scanHitDiceRefusalScreens(browser, 'light', 1280);
});

test('as recusas de gastar dados de vida passam no axe e nas conferências de layout no tema escuro, no celular', { tag: ['@a11y', '@RN-02'] }, async ({ browser }) => {
  await scanHitDiceRefusalScreens(browser, 'dark', 390);
});

/** The target is at least 44 px tall, and nothing of the page runs past its right edge. */
async function expectTargetAndNoOverflow(page: Page, target: Locator): Promise<void> {
  expect((await boxOf(target)).height).toBeGreaterThanOrEqual(44);
  expect(await page.evaluate(() => document.documentElement.scrollWidth - document.documentElement.clientWidth)).toBeLessThanOrEqual(0);
}

/**
 * "Preparar magias" (#1125): the sheet's "Magias" line closed and open, the notice on the session's
 * "Ficha" and the line that says it was saved, the sheet with places missing, the search, the list full, the always-prepared
 * spells open, the spell concentrated on taken out, the two refusals, and the master's sheet for a player.
 */
async function scanPrepareSpells(browser: Browser, colorScheme: 'light' | 'dark', width: number): Promise<void> {
  const viewport = { width, height: width <= 390 ? 844 : 900 };
  const master = await newSignedInContext(browser, 'Mestre Teste', { colorScheme, viewport });
  const player = await newSignedInContext(browser, 'Jogador Teste', { colorScheme, viewport });
  const m = await master.newPage();
  const p = await player.newPage();
  m.setDefaultTimeout(20_000);
  p.setDefaultTimeout(20_000);
  const where = `(${colorScheme}, ${width}px)`;
  let campaignId = '';
  try {
    await m.goto('/');
    await p.goto('/');
    const table = await tableForLevelUp(m, p, `Acessibilidade preparar ${Date.now()}`, { build: folhaverde, sheet: folhaverdeSheet, milestone: false });
    campaignId = table.campaignId;
    const route = `/campaigns/${campaignId}/characters/${table.characterId}`;
    const magic = (page: Page) => page.getByRole('region', { name: /^Magias de druida/ });

    await open(p, route);
    await expect(magic(p).getByText('Muda num descanso longo')).toBeVisible();
    await expectScreenPasses(p, `Ficha, as magias fora da janela ${where}`);

    // Constrição is concentrated on, then the rest (an entangle of one minute ends with it): the casting comes after.
    await takeLongRestRPC(m, campaignId);
    const cast = await callRPC(p, 'meurpg.play.v1.CastingService/CastSpellOutsideCombat', {
      campaignId,
      casterCharacterId: table.characterId,
      spellKey: 'spell:entangle',
      slot: { level: 1 },
      idempotencyKey: crypto.randomUUID(),
    });
    expect(cast.ok(), await cast.text()).toBeTruthy();

    const change = magic(p).getByRole('button', { name: 'Mudar as magias preparadas' });
    await expect(change).toBeVisible();
    await expectTargetAndNoOverflow(p, change);
    await expectScreenPasses(p, `Ficha, as magias com a janela aberta ${where}`);

    await openSessionPage(p, campaignId);
    const ficha = await openSheetTab(p);
    const offer = ficha.getByRole('button', { name: 'Preparar magias' });
    await expect(ficha.getByText('Descanso longo feito.')).toBeVisible();
    await expectTargetAndNoOverflow(p, offer);
    await expectScreenPasses(p, `Ficha da sessão, o aviso do descanso longo ${where}`);

    await offer.click();
    const sheet = p.getByRole('dialog', { name: 'Preparar magias' });
    await expect(sheet).toContainText('2 de 6 preparadas. Faltam 4.');
    await expectTargetAndNoOverflow(p, sheet.getByRole('button', { name: 'Salvar magias' }));
    await expectScreenPasses(p, `Preparar magias, faltam ${where}`);

    await spellRow(sheet, 'Constrição').click();
    await expect(sheet).toContainText('Constrição continua até a concentração acabar.');
    await expectScreenPasses(p, `Preparar magias, a concentração tirada ${where}`);
    await spellRow(sheet, 'Constrição').click();

    await sheet.getByLabel('Buscar magia').fill('Curar');
    await expect(spellRow(sheet, 'Curar Ferimentos')).toContainText('1º nível · ');
    await expectScreenPasses(p, `Preparar magias, a busca ${where}`);
    await sheet.getByLabel('Buscar magia').fill('');

    const always = sheet.getByRole('button', { name: /Sempre preparadas · 2/ });
    await expectTargetAndNoOverflow(p, always);
    await always.click();
    await expect(spellRow(sheet, 'Pele de Árvore')).toContainText('Sempre preparada');
    await expectScreenPasses(p, `Preparar magias, as sempre preparadas abertas ${where}`);
    await always.click();

    await sheet.getByRole('button', { name: /^Ver as outras \d+ magias de 1º nível/ }).click();
    const free = sheet.locator('label.row__main:not(.row__main--on):not(.row__main--off)');
    for (let marked = 2; marked < 6; marked++) {
      await free.first().click();
      await expect(sheet).toContainText(`${marked + 1} de 6 preparadas.`);
    }
    await expect(sheet).toContainText('Limite de 6: desmarque uma para pôr outra.');
    await expect(sheet.getByText('Limite de 6 preparadas').first()).toBeVisible();
    await expectScreenPasses(p, `Preparar magias, a lista cheia ${where}`);

    const before = await preparedOfRPC(m, campaignId, table.characterId);
    const changed = await setPreparedRPC(m, campaignId, table.characterId, before.revision, ['spell:entangle']);
    expect(changed.ok(), await changed.text()).toBeTruthy();
    await sheet.getByRole('button', { name: 'Salvar magias' }).click();
    await expect(sheet.getByRole('alert')).toContainText('A ficha mudou enquanto você escolhia.');
    await expectScreenPasses(p, `Preparar magias, a ficha mudou ${where}`);

    const now = await preparedOfRPC(p, campaignId, table.characterId);
    const spent = await setPreparedRPC(p, campaignId, table.characterId, now.revision, now.keys);
    expect(spent.ok(), await spent.text()).toBeTruthy();
    await sheet.getByRole('button', { name: 'Salvar magias' }).click();
    await expect(sheet.getByRole('alert')).toContainText('Você já trocou as magias');
    await expectScreenPasses(p, `Preparar magias, a troca já usada ${where}`);
    await sheet.getByRole('button', { name: 'Cancelar' }).click();

    // A second rest opens the window again: saved, the notice gives way to its sentence.
    await takeLongRestRPC(m, campaignId);
    await offer.click();
    await toggleSpell(sheet, 'Curar Ferimentos');
    await sheet.getByRole('button', { name: 'Salvar magias' }).click();
    await expect(ficha.getByText('Magias preparadas salvas.')).toBeVisible();
    await expectScreenPasses(p, `Ficha da sessão, as magias salvas ${where}`);

    await open(m, route);
    await magic(m).getByRole('button', { name: 'Mudar as magias preparadas' }).click();
    const masters = m.getByRole('dialog', { name: 'Preparar magias · Folhaverde' });
    await expect(masters).toContainText('o mestre troca a qualquer momento');
    await expectScreenPasses(m, `Preparar magias, o mestre por um jogador ${where}`);
  } finally {
    if (campaignId) {
      await endOpenSessionRPC(m, campaignId);
    }
    await master.close();
    await player.close();
  }
}

/** The wizard's sheet says that only the spellbook's spells are offered. */
async function scanPrepareSpellbook(browser: Browser, colorScheme: 'light' | 'dark', width: number): Promise<void> {
  const viewport = { width, height: width <= 390 ? 844 : 900 };
  const master = await newSignedInContext(browser, 'Mestre Teste', { colorScheme, viewport });
  const player = await newSignedInContext(browser, 'Jogador Teste', { colorScheme, viewport });
  const m = await master.newPage();
  const p = await player.newPage();
  let campaignId = '';
  try {
    await m.goto('/');
    await p.goto('/');
    const table = await tableForLevelUp(m, p, `Acessibilidade grimório ${Date.now()}`, { milestone: false });
    campaignId = table.campaignId;
    await takeLongRestRPC(m, campaignId);
    await openSessionPage(p, campaignId);
    const ficha = await openSheetTab(p);
    await ficha.getByRole('button', { name: 'Preparar magias' }).click();
    const sheet = p.getByRole('dialog', { name: 'Preparar magias' });
    await expect(sheet).toContainText(/Só as magias do grimório: \d+\./);
    await expectScreenPasses(p, `Preparar magias, o grimório (${colorScheme}, ${width}px)`);
  } finally {
    if (campaignId) {
      await endOpenSessionRPC(m, campaignId);
    }
    await master.close();
    await player.close();
  }
}

for (const [colorScheme, theme] of [['light', 'claro'], ['dark', 'escuro']] as const) {
  for (const width of [390, 1280]) {
    test(`"Preparar magias" e as duas entradas passam no axe e nas conferências de layout no tema ${theme}, em ${width}px`, { tag: ['@a11y', '@1125'] }, async ({ browser }) => {
      test.setTimeout(300_000);
      await scanPrepareSpells(browser, colorScheme, width);
      await scanPrepareSpellbook(browser, colorScheme, width);
    });
  }
}

// In a combat the player keeps a "Ficha" only on a phone: the notice there is dashed, with its reason.
async function scanPrepareInCombat(browser: Browser, colorScheme: 'light' | 'dark'): Promise<void> {
  const viewport = { width: 390, height: 844 };
  const master = await newSignedInContext(browser, 'Mestre Teste', { colorScheme, viewport: { width: 1280, height: 900 } });
  const player = await newSignedInContext(browser, 'Jogador Teste', { colorScheme, viewport });
  const m = await master.newPage();
  const p = await player.newPage();
  let campaignId = '';
  try {
    await m.goto('/');
    await p.goto('/');
    const table = await tableForCombat(m, p, `Acessibilidade preparar em combate ${Date.now()}`, true, false, { build: folhaverde, sheet: folhaverdeSheet });
    campaignId = table.campaignId;
    await takeLongRestRPC(m, campaignId);
    await startEncounterRPC(m, table, [{ characterId: table.goblinId, count: 1 }]);
    await openSessionPage(p, campaignId);
    const ficha = await openSheetTab(p);
    const offer = ficha.getByRole('button', { name: 'Preparar magias' });
    await expect(offer).toHaveAttribute('aria-disabled', 'true');
    await expect(ficha.getByText('Só fora do combate')).toBeVisible();
    await expectTargetAndNoOverflow(p, offer);
    await expectScreenPasses(p, `Ficha da sessão, o aviso num combate (${colorScheme}, 390px)`);
  } finally {
    if (campaignId) {
      await endOpenSessionRPC(m, campaignId);
    }
    await master.close();
    await player.close();
  }
}

for (const [colorScheme, theme] of [['light', 'claro'], ['dark', 'escuro']] as const) {
  test(`o aviso das magias preparadas num combate passa no axe e nas conferências de layout no tema ${theme}, no celular`, { tag: ['@a11y', '@1125'] }, async ({ browser }) => {
    test.setTimeout(240_000);
    await scanPrepareInCombat(browser, colorScheme);
  });
}

/** "Completar escolhas pendentes" with an Ability Score Improvement open (#1704): the master raised a sheet to level 4. */
async function scanOpenIncrease(browser: Browser, colorScheme: 'light' | 'dark', width: number): Promise<void> {
  const where = `${colorScheme === 'light' ? 'no tema claro' : 'no tema escuro'}, a ${width} px`;
  const height = width === 320 ? 568 : 844;
  const master = await browser.newContext({ storageState: authStatePath('Mestre Teste'), colorScheme, viewport: { width, height } });
  const player = await browser.newContext({ storageState: authStatePath('Jogador Teste'), colorScheme, viewport: { width, height } });
  const m = await master.newPage();
  const p = await player.newPage();
  try {
    await Promise.all([m.goto('/'), p.goto('/')]);
    const campaignId = await campaignWithEmptyPlayer(m, p, `Acessibilidade incremento pendente ${Date.now()}`);
    const created = await createCharacterRPC(p, campaignId, characterRpcBody('PLAYER', pensantus));
    expect(created.ok(), await created.text()).toBeTruthy();
    const { character } = await created.json();
    const sheet = character.sheet;
    sheet.full.classes[0].level = 4;
    const raised = await callRPC(m, 'meurpg.characters.v1.CharacterService/UpdateCharacter', {
      campaignId,
      characterId: character.id,
      revision: character.revision,
      name: character.name,
      sheet,
    });
    expect(raised.ok(), await raised.text()).toBeTruthy();

    await p.goto(`/campaigns/${campaignId}/characters/${character.id}/choices`);
    const block = p.getByRole('region', { name: /^Incremento no Valor de Habilidade, .* nível 4$/ });
    await expect(block).toContainText('Falta escolher');
    await expectScreenPasses(p, `Completar escolhas, o incremento por escolher ${where}`);
    await block.getByRole('radio', { name: 'Força (incremento)' }).check();
    await expect(block.getByText(/\d+ → \d+/)).toBeVisible();
    await expectScreenPasses(p, `Completar escolhas, o incremento escolhido ${where}`);
    await p.getByRole('button', { name: 'Salvar escolhas' }).click();
    await expect(p).toHaveURL(new RegExp(`/characters/${character.id}$`));
  } finally {
    await Promise.all([master.close(), player.close()]);
  }
}

for (const [colorScheme, width] of [['light', 390], ['dark', 320]] as const) {
  test(`o incremento pendente passa no axe e nas conferências de layout no tema ${colorScheme === 'light' ? 'claro' : 'escuro'}, a ${width} px`, { tag: ['@a11y', '@RN-33'] }, async ({ browser }) => {
    test.setTimeout(180_000);
    await scanOpenIncrease(browser, colorScheme, width);
  });
}

/** "Sair sem salvar?" on a sheet page with "Notas do mestre" typed (#1641), at 390 and 1280. */
for (const [colorScheme, theme] of [['light', 'claro'], ['dark', 'escuro']] as const) {
  test(`a pergunta antes de sair com as notas não salvas passa no axe e nas conferências de layout no tema ${theme}`, { tag: ['@a11y', '@MR-004'] }, async ({ browser }) => {
    test.setTimeout(180_000);
    const masterContext = await newSignedInContext(browser, 'Mestre Teste', { colorScheme, ...featShotScale });
    const playerContext = await newSignedInContext(browser, 'Jogador Teste');
    try {
      const m = await masterContext.newPage();
      await m.goto('/');
      const table = await tableForMaps(m, await playerContext.newPage(), `Acessibilidade notas ${Date.now()}`);
      const captain = await createCapitaoRPC(m, table.campaignId);
      for (const width of [390, 1280]) {
        await m.setViewportSize(sizeOf(width));
        await open(m, `/campaigns/${table.campaignId}/characters/${captain}`);
        await m.getByRole('textbox', { name: 'Notas' }).fill('Foge quando o bando cai.');
        await m.getByRole('link', { name: 'Voltar para a campanha' }).click();
        const ask = m.getByRole('dialog', { name: 'Sair sem salvar?' });
        await expect(ask.getByRole('button', { name: 'Sair e descartar' })).toBeEnabled();
        await expectScreenPasses(m, `Sair sem salvar? na ficha (${colorScheme}, ${width}px)`);
        await shootFeat(m, '1641-notas-da-ficha', width, colorScheme);
        await ask.getByRole('button', { name: 'Sair e descartar' }).click();
        await expect(ask).toBeHidden();
      }
    } finally {
      await masterContext.close();
      await playerContext.close();
    }
  });
}

// RN-31: the question of the fight that waits for the player, pinned under the app bar over their sheet: at the top of the page, where
// it takes room, and over the spells of a page already scrolled.
async function scanQuestionOverSheet(browser: Browser, colorScheme: 'light' | 'dark', width: number): Promise<void> {
  const where = `(${colorScheme}, ${width}px)`;
  const t = await sheetQuestionTable(browser, 'Acessibilidade pergunta na ficha', sizeOf(width), colorScheme);
  const { p } = t;
  try {
    await p.goto(t.sheet);
    await expect(p.getByRole('heading', { level: 1, name: ELOWEN })).toBeVisible();
    await t.hit();
    const answer = p.getByRole('link', { name: 'Responder' });
    await expect(answer).toBeVisible();
    await expectScreenPasses(p, `Ficha, a pergunta que espera ${where}`);
    expect((await boxOf(answer)).height, 'o alvo de "Responder"').toBeGreaterThanOrEqual(44);
    await p.getByRole('heading', { name: 'Magias de mago' }).evaluate((el) => el.scrollIntoView({ block: 'center' }));
    await expect(answer).toBeInViewport();
    await expectScreenPasses(p, `Ficha rolada, a pergunta que espera ${where}`);
    expect(await p.evaluate(() => document.documentElement.scrollWidth - window.innerWidth), `rolagem lateral ${where}`).toBeLessThanOrEqual(0);
  } finally {
    await t.done();
  }
}

for (const [colorScheme, theme] of [['light', 'claro'], ['dark', 'escuro']] as const) {
  for (const width of [320, 390, 1280]) {
    test(`a pergunta que espera, sobre a ficha, passa no axe e nas conferências de layout no tema ${theme}, a ${width} px`, { tag: ['@a11y', '@RN-31'] }, async ({ browser }) => {
      test.setTimeout(180_000);
      await scanQuestionOverSheet(browser, colorScheme, width);
    });
  }
}

/** The strip with the choice of a won shove, over the player's sheet. */
async function scanChoiceOverSheet(browser: Browser, colorScheme: 'light' | 'dark', width: number): Promise<void> {
  const where = `no tema ${colorScheme} em ${width}`;
  const t = await shoveSheetTable(browser, 'Acessibilidade empurrão na ficha', width, colorScheme);
  const { p } = t;
  try {
    await p.goto(t.sheet);
    await expect(p.getByRole('heading', { level: 1, name: 'Grog' })).toBeVisible();
    await t.win();
    const answer = p.getByRole('link', { name: 'Responder' });
    await expect(p.getByRole('status').filter({ hasText: 'Você venceu a disputa.' })).toBeVisible();
    await expectScreenPasses(p, `Ficha, a escolha do empurrão ${where}`);
    expect((await boxOf(answer)).height, 'o alvo de "Responder"').toBeGreaterThanOrEqual(44);
    expect(await p.evaluate(() => document.documentElement.scrollWidth - window.innerWidth), `rolagem lateral ${where}`).toBeLessThanOrEqual(0);
  } finally {
    await t.done();
  }
}

for (const [colorScheme, theme] of [['light', 'claro'], ['dark', 'escuro']] as const) {
  for (const width of [390, 768, 1280]) {
    test(`a escolha do empurrão vencido, sobre a ficha, passa no axe e nas conferências de layout no tema ${theme}, a ${width} px`, { tag: ['@a11y', '@RN-31'] }, async ({ browser }) => {
      test.setTimeout(180_000);
      await scanChoiceOverSheet(browser, colorScheme, width);
    });
  }
}
