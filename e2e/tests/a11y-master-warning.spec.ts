import { expect, type Locator, type Page } from '@playwright/test';

import { expectScreenPasses } from './a11y-support';
import { castSheet, choiceCard, pickChoice, pickSlotRadio, pickTargetOf } from './casting-support';
import { passTurnsToAndWait } from './combat-support';
import { test } from './diagnostics';
import {
  actAsBrisa,
  aimWightAtBrisa,
  brisaTable,
  castOutTable,
  killCreature,
  logOf,
  markTotalCover,
  npcCardOf,
  npcTable,
  openBane,
  openCastOutAsNpc,
  openGrapple,
  openMace,
  openNpcGrapple,
  revisionOf,
  spendWightAction,
  spendWightAttacks,
  tapFarOnMap,
  warning,
  type WarningTable,
} from './master-warning-support';
import { openSessionPage } from './live-session-support';
import { openActionTab } from './support';
import { waitForEncounterRevision } from './revision-support';

// The master's warning (MR-014): the dialog "Isso quebra uma regra", the master's lists that show a gavel on what is out of
// the rules, and the log line, in the light and the dark theme. The rows share one fight per test.

/**
 * The open warning: "Cancelar" has the focus, the screen passes and Escape closes it. The button that sent the call takes
 * the focus back and is free again, and the combat was not written since `before` (the revision read before that call).
 */
async function refused(t: WarningTable, ask: Locator, sender: Locator, before: number, screen: string): Promise<void> {
  await expect(ask.getByRole('button', { name: 'Cancelar' })).toBeFocused();
  await expectLayout(ask);
  await expectScreenPasses(t.m, screen);
  await t.m.keyboard.press('Escape');
  await expect(ask).toHaveCount(0);
  await expect(sender).toBeFocused();
  await expect(sender).toBeEnabled();
  expect(await revisionOf(t)).toBe(before);
}

/** The open warning keeps the sheet's margin of 16 px at both sides and "Cancelar" first, side by side or one over the other. */
async function expectLayout(ask: Locator): Promise<void> {
  const outside = await ask.boundingBox();
  const list = await ask.getByRole('list').boundingBox();
  expect(list!.x - outside!.x).toBeGreaterThanOrEqual(16);
  expect(outside!.x + outside!.width - list!.x - list!.width).toBeGreaterThanOrEqual(16);
  const cancel = await ask.getByRole('button', { name: 'Cancelar' }).boundingBox();
  const go = await ask.getByRole('button', { name: 'Fazer mesmo assim' }).boundingBox();
  expect(cancel!.y + cancel!.height <= go!.y || (cancel!.y === go!.y && cancel!.x < go!.x)).toBe(true);
}

/** The line of one rule in the open warning. */
const ruleIn = (ask: Locator, rule: string): Locator => ask.getByRole('listitem').filter({ hasText: rule });

/** Closes the sheet or dialog on top with Escape. */
async function closeSheets(t: WarningTable): Promise<void> {
  await t.m.keyboard.press('Escape');
  await expect(t.m.getByRole('dialog')).toHaveCount(0);
}

/** Passos Longos takes one creature at the 1st level: with two picked, the line at the foot says so, on screen. */
async function expectCountAtFoot(m: Page, screen: string): Promise<void> {
  await m.locator('app-casting-panel').getByRole('button', { name: 'Conjurar como NPC' }).click();
  const sheet = castSheet(m);
  await choiceCard(sheet, 'Mago da Estrada').click();
  await choiceCard(sheet, 'Passos Longos').click();
  await pickSlotRadio(sheet, '1º nível');
  await pickTargetOf(sheet, 'Pensantus');
  await pickTargetOf(sheet, 'Mago da Estrada');
  // On a short phone the steps scroll; with the first one on screen again, the line is still there.
  const size = m.viewportSize()!;
  await m.setViewportSize({ width: size.width, height: 600 });
  await sheet.locator('.frame__body').evaluate((body) => body.scrollTo({ top: 0 }));
  await expect(sheet.getByRole('status').filter({ hasText: 'Alvos demais para este espaço: no máximo 1' })).toBeInViewport();
  await expectScreenPasses(m, screen);
  await m.setViewportSize(size);
  await m.keyboard.press('Escape');
  await expect(m.getByRole('dialog')).toHaveCount(0);
}

const themes = [
  ['light', 'claro'],
  ['dark', 'escuro'],
] as const;

for (const [colorScheme, theme] of themes) {
  const where = `(${colorScheme})`;
  const phone = { width: 390, height: 844, colorScheme };
  const laptop = { width: 1280, height: 900, colorScheme };

  test(`o aviso sobre a folha de conjurar, uma regra, no celular, tema ${theme}`, { tag: ['@a11y', '@MR-014', '@MR-053'] }, async ({ browser }) => {
    test.setTimeout(240_000);
    const t = await brisaTable(browser, 'Aviso na folha de conjurar', phone);
    try {
      await actAsBrisa(t);
      const sheet = await openBane(t.m);
      await pickChoice(sheet, 'Capitão Goblin');
      const before = await revisionOf(t);
      const cast = sheet.getByRole('button', { name: 'Conjurar Perdição' });
      await cast.click();
      const ask = warning(t.m);
      await expect(ruleIn(ask, 'Fora do alcance da magia')).toContainText(/Capitão Goblin\s*faltam \d/);
      await expect(ask).toContainText('Se você seguir, o registro guarda a regra. Só você e o dono de Brisa veem.');
      await refused(t, ask, cast, before, `O aviso sobre a folha de conjurar ${where}`);
      await expect(sheet.getByRole('checkbox', { name: /^Capitão Goblin/ })).toBeChecked();
    } finally {
      await t.done();
    }
  });

  test(`o aviso sobre o cartão do NPC, alcance e ação já usada, no computador, tema ${theme}`, { tag: ['@a11y', '@MR-014'] }, async ({ browser }) => {
    test.setTimeout(240_000);
    const t = await npcTable(browser, 'Aviso no cartão do NPC', laptop);
    try {
      await spendWightAction(t);
      await openSessionPage(t.m, t.campaignId);
      const card = await aimWightAtBrisa(t.m);
      const before = await revisionOf(t);
      const roll = card.getByRole('button', { name: 'Rolar ataque' });
      await roll.click();
      const ask = warning(t.m);
      await expect(ask).toHaveAccessibleName('Isso quebra 2 regras');
      await expect(ruleIn(ask, 'Fora do alcance')).toContainText(/Brisa\s*faltam \d/);
      await expect(ask).toContainText('A ação deste turno já foi usada');
      await expect(ask).toContainText('Se você seguir, o registro guarda as regras. Só você vê.');
      await refused(t, ask, roll, before, `O aviso sobre o cartão do NPC ${where}`);
    } finally {
      await t.done();
    }
  });

  test(`passar da conta de alvos de Perdição: a frase na folha e o aviso, tema ${theme}`, { tag: ['@a11y', '@MR-014', '@MR-053'] }, async ({ browser }) => {
    test.setTimeout(240_000);
    const t = await brisaTable(browser, 'Alvos demais', laptop);
    try {
      await actAsBrisa(t);
      const sheet = await openBane(t.m);
      for (const name of ['Goblin 1', 'Goblin 2', 'Wight', 'Gigante do gelo']) {
        await pickChoice(sheet, name);
      }
      // The count is at the foot, so it is on screen with the list scrolled, on a laptop and on a phone.
      const count = sheet.getByRole('status').filter({ hasText: 'Alvos demais para este espaço: no máximo 3' });
      await expect(count).toBeInViewport();
      await expectScreenPasses(t.m, `A folha de conjurar com alvos demais ${where}`);
      await t.m.setViewportSize(phone);
      await expect(count).toBeInViewport();
      await expectScreenPasses(t.m, `A folha de conjurar com alvos demais no celular ${where}`);
      await t.m.setViewportSize(laptop);
      const before = await revisionOf(t);
      const cast = sheet.getByRole('button', { name: 'Conjurar Perdição' });
      await cast.click();
      const ask = warning(t.m);
      await expect(ruleIn(ask, 'Alvos demais para este espaço')).toContainText(/4 escolhidos\s*no máximo 3/);
      await refused(t, ask, cast, before, `O aviso de alvos demais ${where}`);
      await closeSheets(t);

      // On a laptop the card says why the tapped creature is out of the rules.
      const asking = await tapFarOnMap(t.m);
      const why = asking.getByText(/Capitão Goblin: fora de alcance/);
      await expect(why).toBeInViewport();
      await expect(asking.locator('mat-icon', { hasText: 'gavel' })).toBeVisible();
      await expectScreenPasses(t.m, `O alvo fora da regra no cartão do mapa ${where}`);
    } finally {
      await t.done();
    }
  });

  test(`as listas de quem o mestre age e o alvo no mapa marcam o que está fora da regra, no celular, tema ${theme}`, { tag: ['@a11y', '@MR-012', '@MR-014'] }, async ({ browser }) => {
    test.setTimeout(240_000);
    const t = await brisaTable(browser, 'Listas do mestre', phone);
    try {
      await actAsBrisa(t);
      const cast = await openBane(t.m);
      const far = cast.getByRole('checkbox', { name: /^Capitão Goblin/ });
      await expect(far).toBeEnabled();
      await expect(far).toHaveAccessibleDescription(/Longe demais: alcance de/);
      await expect(cast.getByText('Fora da regra:')).toBeVisible();
      await expect(choiceCard(cast, 'Capitão Goblin').locator('mat-icon', { hasText: 'gavel' })).toBeVisible();
      await choiceCard(cast, 'Capitão Goblin').scrollIntoViewIfNeeded();
      await expectScreenPasses(t.m, `Os alvos da magia com o martelo ${where}`);
      await closeSheets(t);

      const attack = await openMace(t.m);
      const farAttack = attack.getByRole('radio', { name: /^Capitão Goblin/ });
      await expect(farAttack).toBeEnabled();
      await expect(farAttack).toHaveAccessibleDescription(/Longe demais/);
      await expect(attack.getByText('Fora da regra:')).toBeVisible();
      await expectScreenPasses(t.m, `Os alvos do ataque com o martelo ${where}`);
      await closeSheets(t);

      const grapple = await openGrapple(t.m);
      const big = grapple.getByRole('radio', { name: /^Gigante do gelo/ });
      await expect(big).toBeEnabled();
      await expect(big).toHaveAccessibleDescription(/Grande demais/);
      await expect(grapple.getByText('Fora da regra:')).toBeVisible();
      await expectScreenPasses(t.m, `Os alvos do agarrão com o martelo ${where}`);
      await closeSheets(t);

      const asking = await tapFarOnMap(t.m);
      // A blocked creature writes the same words: only a picked one is named as the target and can be confirmed.
      await expect(asking).toContainText(/Capitão Goblin: fora de alcance/);
      await expect(asking.getByRole('status').filter({ hasText: 'Capitão Goblin é o alvo' })).toHaveCount(1);
      await expect(asking.getByRole('button', { name: 'Confirmar' })).toBeEnabled();
      await expectScreenPasses(t.m, `O alvo fora da regra tocado no mapa ${where}`);
    } finally {
      await t.done();
    }
  });

  test(`o "Alvo" do NPC, o agarrão e a ação do bloco de estatísticas marcam o que está fora da regra, tema ${theme}`, { tag: ['@a11y', '@MR-014'] }, async ({ browser }) => {
    test.setTimeout(240_000);
    const t = await npcTable(browser, 'Alvos do NPC', laptop);
    try {
      await openSessionPage(t.m, t.campaignId);
      const card = await aimWightAtBrisa(t.m);
      await expect(card.getByText(/O app avisa antes de rolar\./)).toBeVisible();
      await expectScreenPasses(t.m, `O Alvo do NPC fechado, com a frase ${where}`);
      await card.getByRole('combobox', { name: 'Alvo' }).click();
      await expect(t.m.getByRole('option', { name: /^Brisa .*fora do alcance/ })).toBeVisible();
      await expectScreenPasses(t.m, `O Alvo do NPC aberto ${where}`);
      await t.m.keyboard.press('Escape');
      await expect(t.m.getByRole('listbox')).toHaveCount(0);

      const grapple = await openNpcGrapple(t.m);
      await expect(grapple.getByText(/Grande demais: no máximo um tamanho acima do Wight\./)).toBeVisible();
      await expectScreenPasses(t.m, `O agarrão do NPC contra uma criatura grande demais ${where}`);
      await closeSheets(t);

      await passTurnsToAndWait(t.m, t.campaignId, 'Múmia', t.m);
      const mummy = npcCardOf(t.m, 'Múmia');
      const brisa = mummy.getByRole('checkbox', { name: /^Alvo: Brisa,.*fora do alcance/ });
      await expect(brisa).not.toBeChecked();
      const farRow = mummy.locator('.targets__row').filter({ has: t.m.getByRole('checkbox', { name: /^Alvo: Brisa,/ }) });
      await expect(farRow.locator('mat-icon', { hasText: 'gavel' })).toBeVisible();
      await brisa.check();
      await expectScreenPasses(t.m, `Os alvos da ação do bloco, um fora da distância ${where}`);
      const before = await revisionOf(t);
      const use = mummy.getByRole('button', { name: 'Usar Olhar pavoroso' });
      await use.click();
      const ask = warning(t.m);
      await expect(ruleIn(ask, 'Fora do alcance da ação')).toContainText(/Brisa\s*faltam \d/);
      await refused(t, ask, use, before, `O aviso sobre a ação do bloco ${where}`);
    } finally {
      await t.done();
    }
  });

  test(`o aviso no celular baixo, e a cobertura total na lista, na linha do NPC e no aviso, tema ${theme}`, { tag: ['@a11y', '@MR-014', '@MR-034'] }, async ({ browser }) => {
    test.setTimeout(240_000);
    const t = await npcTable(browser, 'Cobertura total no NPC', phone);
    try {
      await spendWightAction(t);
      await openSessionPage(t.m, t.campaignId);
      const card = await aimWightAtBrisa(t.m);
      const roll = card.getByRole('button', { name: 'Rolar ataque' });
      const ask = warning(t.m);

      await t.m.setViewportSize({ width: 390, height: 640 });
      let before = await revisionOf(t);
      await roll.click();
      await expect(ask).toHaveAccessibleName('Isso quebra 2 regras');
      await expect(ask.getByRole('button', { name: 'Cancelar' })).toBeInViewport({ ratio: 1 });
      await expect(ask.getByRole('button', { name: 'Fazer mesmo assim' })).toBeInViewport({ ratio: 1 });
      await refused(t, ask, roll, before, `O aviso de 2 regras num celular baixo ${where}`);

      await t.m.setViewportSize(phone);
      await waitForEncounterRevision(t.m, await markTotalCover(t, 'Brisa'));
      await expect(card.getByText('Fora do alcance · Cobertura total (marcada pelo mestre) · Ação já usada. O app avisa antes de rolar.')).toBeVisible();
      await expectScreenPasses(t.m, `A linha do NPC com cobertura total ${where}`);
      await card.getByRole('combobox', { name: 'Alvo' }).click();
      const option = t.m.getByRole('option', { name: /^Brisa .*Cobertura total \(marcada pelo mestre\)/ });
      await expect(option.locator('mat-icon', { hasText: 'gavel' })).toBeVisible();
      await expectScreenPasses(t.m, `O Alvo do NPC aberto, com cobertura total ${where}`);
      await t.m.keyboard.press('Escape');
      await expect(t.m.getByRole('listbox')).toHaveCount(0);

      before = await revisionOf(t);
      await roll.click();
      await expect(ask).toHaveAccessibleName('Isso quebra 3 regras');
      await expect(ruleIn(ask, 'O alvo está atrás de cobertura total')).toContainText(/Brisa\s*marcada pelo mestre/);
      await refused(t, ask, roll, before, `O aviso com cobertura total no celular ${where}`);
    } finally {
      await t.done();
    }
  });

  test(`uma regra com dois alvos sobre a folha de conjurar, no computador, tema ${theme}`, { tag: ['@a11y', '@MR-014', '@MR-034', '@MR-053'] }, async ({ browser }) => {
    test.setTimeout(240_000);
    const t = await brisaTable(browser, 'Dois alvos cobertos', laptop);
    try {
      await actAsBrisa(t);
      for (const name of ['Goblin 1', 'Goblin 2']) {
        await waitForEncounterRevision(t.m, await markTotalCover(t, name));
      }
      const sheet = await openBane(t.m);
      for (const name of ['Goblin 1', 'Goblin 2']) {
        const covered = sheet.getByRole('checkbox', { name: new RegExp(`^${name}`) });
        await expect(covered).toBeEnabled();
        await expect(covered).toHaveAccessibleDescription(/Cobertura total \(marcada pelo mestre\)/);
        await pickChoice(sheet, name);
      }
      await expect(sheet.getByText('Fora da regra:')).toBeVisible();
      await expectScreenPasses(t.m, `Os alvos da magia com cobertura total ${where}`);
      const before = await revisionOf(t);
      const cast = sheet.getByRole('button', { name: 'Conjurar Perdição' });
      await cast.click();
      const ask = warning(t.m);
      await expect(ask).toHaveAccessibleName('Isso quebra uma regra');
      const covered = ruleIn(ask, 'O alvo está atrás de cobertura total');
      await expect(covered).toContainText(/Goblin 1\s*marcada pelo mestre/);
      await expect(covered).toContainText(/Goblin 2\s*marcada pelo mestre/);
      await refused(t, ask, cast, before, `O aviso de uma regra com dois alvos ${where}`);
    } finally {
      await t.done();
    }
  });

  test(`os ataques múltiplos já feitos e o "Usar" do bloco com a ação gasta, tema ${theme}`, { tag: ['@a11y', '@MR-014'] }, async ({ browser }) => {
    test.setTimeout(240_000);
    const t = await npcTable(browser, 'Ataques e ação gastos', laptop);
    try {
      await spendWightAttacks(t);
      await openSessionPage(t.m, t.campaignId);
      const card = npcCardOf(t.m, 'Wight');
      await expect(card.getByText('Ataques múltiplos concluídos.')).toBeVisible();
      await pickChoice(card, 'Espada longa');
      await card.getByRole('combobox', { name: 'Alvo' }).click();
      await t.m.getByRole('option', { name: /^Capitão Goblin/ }).click();
      await expect(card.getByText('Ataques já feitos. O app avisa antes de rolar.')).toBeVisible();
      await expectScreenPasses(t.m, `O cartão do NPC depois dos ataques múltiplos ${where}`);
      let before = await revisionOf(t);
      const roll = card.getByRole('button', { name: 'Rolar ataque' });
      await roll.click();
      const ask = warning(t.m);
      await expect(ask).toHaveAccessibleName('Isso quebra uma regra');
      await expect(ask).toContainText('Os ataques da ação Atacar já foram feitos');
      await refused(t, ask, roll, before, `O aviso dos ataques já feitos ${where}`);

      await passTurnsToAndWait(t.m, t.campaignId, 'Múmia', t.m);
      const mummy = npcCardOf(t.m, 'Múmia');
      const use = mummy.getByRole('button', { name: 'Usar Olhar pavoroso' });
      await mummy.getByRole('checkbox', { name: /^Alvo: Capitão Goblin/ }).check();
      // The first use is the turn's action and asks nothing; the second one is past it.
      await use.click();
      await expect(use).toBeEnabled();
      await expect(use).toHaveAccessibleDescription(/A ação deste turno já foi usada/);
      await expectScreenPasses(t.m, `O "Usar" do bloco com a ação gasta ${where}`);
      before = await revisionOf(t);
      await use.click();
      await expect(ask).toHaveAccessibleName('Isso quebra uma regra');
      await expect(ask).toContainText('A ação deste turno já foi usada');
      await refused(t, ask, use, before, `O aviso do "Usar" com a ação gasta ${where}`);
    } finally {
      await t.done();
    }
  });

  test(`reviver quem está longe demais: a linha com o martelo e o aviso, no celular, tema ${theme}`, { tag: ['@a11y', '@MR-014'] }, async ({ browser }) => {
    test.setTimeout(240_000);
    const t = await brisaTable(browser, 'Reviver longe', phone);
    try {
      await actAsBrisa(t);
      await waitForEncounterRevision(t.m, await killCreature(t, 'Capitão Goblin'));
      await openActionTab(t.m, 'Magias');
      await t.m.getByRole('button', { name: 'Conjurar Revivificar' }).click();
      const sheet = t.m.getByRole('dialog', { name: 'Revivificar' });
      const far = sheet.getByRole('radio', { name: /^Capitão Goblin/ });
      await expect(far).toBeEnabled();
      await expect(far).toHaveAccessibleDescription(/Longe demais: alcance de 1,5 m/);
      await pickChoice(sheet, 'Capitão Goblin');
      await expectScreenPasses(t.m, `Revivificar com um alvo longe demais ${where}`);
      await sheet.getByRole('button', { name: 'Próximo' }).click();
      await sheet.getByText('Tenho os diamantes').click();
      const before = await revisionOf(t);
      const cast = sheet.getByRole('button', { name: 'Conjurar Revivificar' });
      await cast.click();
      const ask = warning(t.m);
      await expect(ruleIn(ask, 'Fora do alcance')).toContainText(/Capitão Goblin\s*faltam \d/);
      await refused(t, ask, cast, before, `O aviso de reviver longe demais ${where}`);
    } finally {
      await t.done();
    }
  });

  test(`conjurar fora do combate marca o alvo fora do toque, avisa e guarda a linha no registro, no celular, tema ${theme}`, { tag: ['@a11y', '@MR-014', '@MR-048'] }, async ({ browser }) => {
    test.setTimeout(240_000);
    const t = await castOutTable(browser, 'Aviso fora do combate', phone);
    try {
      await openSessionPage(t.m, t.campaignId, 'grupo');
      await expectCountAtFoot(t.m, `A folha de fora do combate com alvos demais ${where}`);
      const sheet = await openCastOutAsNpc(t.m);
      const far = sheet.getByRole('radio', { name: /^Pensantus/ }).or(sheet.getByRole('checkbox', { name: /^Pensantus/ }));
      await expect(far).toBeEnabled();
      await expect(far).toHaveAccessibleDescription(/Fora do alcance do toque/);
      await expect(choiceCard(sheet, 'Pensantus').locator('mat-icon', { hasText: 'gavel' })).toBeVisible();
      await expect(sheet.getByText('Fora da regra:')).toBeVisible();
      await pickTargetOf(sheet, 'Pensantus');
      await expectScreenPasses(t.m, `Os alvos de fora do combate com o martelo ${where}`);

      const cast = sheet.getByRole('button', { name: 'Conjurar Armadura Arcana em Pensantus' });
      await cast.click();
      const ask = warning(t.m);
      await expect(ruleIn(ask, 'Fora do alcance da magia')).toContainText(/Pensantus\s*faltam \d/);
      await expect(ask).toContainText('Se você seguir, o registro guarda a regra. Só você vê.');
      await expect(ask.getByRole('button', { name: 'Cancelar' })).toBeFocused();
      await expectScreenPasses(t.m, `O aviso sobre a folha de fora do combate ${where}`);
      await t.m.keyboard.press('Escape');
      await expect(ask).toHaveCount(0);
      await expect(cast).toBeFocused();
      await expect(cast).toBeEnabled();

      await cast.click();
      await ask.getByRole('button', { name: 'Fazer mesmo assim' }).click();
      await expect(sheet.getByText(/CA \d+ \(13 \+ Destreza\)/)).toBeVisible();
      await sheet.getByRole('button', { name: 'Fechar' }).last().click();
      const panel = t.m.locator('app-casting-panel');
      await panel.getByRole('button', { name: /O que foi conjurado nesta sessão/ }).click();
      // One line only: the cast cancelled above wrote nothing.
      const line = panel.getByRole('listitem').filter({ hasText: 'O mestre seguiu mesmo assim: fora do alcance da magia' });
      await expect(line).toHaveCount(1);
      await expect(line.getByText('Só você vê')).toBeVisible();
      await expectScreenPasses(t.m, `O registro de fora do combate depois de seguir ${where}`);
    } finally {
      await t.done();
    }
  });

  test(`"Fazer mesmo assim" manda o ataque do NPC e o registro guarda as regras, tema ${theme}`, { tag: ['@a11y', '@MR-014'] }, async ({ browser }) => {
    test.setTimeout(240_000);
    const t = await npcTable(browser, 'Seguir mesmo assim', laptop);
    try {
      await spendWightAction(t);
      await openSessionPage(t.m, t.campaignId);
      const card = await aimWightAtBrisa(t.m);
      await card.getByRole('button', { name: 'Rolar ataque' }).click();
      const ask = warning(t.m);
      await ask.getByRole('button', { name: 'Fazer mesmo assim' }).click();
      await expect(ask).toHaveCount(0);
      const log = await logOf(t.m);
      const line = log.getByRole('listitem').filter({ hasText: /O mestre seguiu mesmo assim: .*fora do alcance/ });
      await expect(line).toContainText(/O mestre seguiu mesmo assim: .*a ação deste turno já foi usada/);
      await expect(line.getByText('Só você vê')).toBeVisible();
      await expectScreenPasses(t.m, `O registro depois de seguir mesmo assim ${where}`);
    } finally {
      await t.done();
    }
  });
}
