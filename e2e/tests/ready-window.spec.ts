import { expect, type Browser, type Page } from '@playwright/test';
import { test } from './diagnostics';
import { beginAttackCombatRPC, brisa, brisaSheet, getEncounterRPC, passTurnsTo, passTurnsToAndWait, pensantusCasting, tableForCombat, type Encounter } from './combat-support';
import { openCombatPanel } from './combat-layout';
import { duplicateField } from './duplicates-support';
import { endSessionOf } from './feature-use-support';
import { adjacentSquares, chooseReleaseDie, expectReleaseDamage, fireReadiedCase, finishRelease, goblinTrigger, pensantusReadyKit, raysKit, rangedSquares, readiedOf, readyAttackRPC, readySpellRPC, releaseHits, releaseMisses, typeDamage, type FiredCase } from './ready-support';
import { openSessionPage } from './live-session-support';
import { fireReadied, masterQueue, pickSleepPoint, readyMapTable, releaseSheet } from './ready-map-support';
import { setTableRulesRPC } from './table-rules-support';
import { waitForEncounterRevision } from './revision-support';
import { orla, orlaSheet } from './rests-support';
import { callRPC, newSignedInContext, openCombatLog, pensantus } from './support';
import { secondPlayer } from './theatre-support';

/**
 * The windows and prompts of a readied action (#582, boards 582-05 to 582-08) through the real stack: the master fires from the fold, the readier's
 * prompt opens by itself with the trigger quoted and the creatures the attack reaches, the master's queue reads the same window in its own words,
 * and the answer ("Atacar" or "Deixar passar"), the loss at the readier's next turn and the window that closed without them are told as the board says.
 */

/** Pensantus next to the Capitão (so the dagger reaches him), Goblin 1 within the dagger's throw and Goblin 2 beyond it. */
const squares: Record<string, [number, number]> = { Pensantus: [1, 1], 'Capitão Goblin': [2, 1], 'Goblin 1': [9, 9], 'Goblin 2': [14, 10] };
const faces = { Pensantus: 20, 'Capitão Goblin': 15, 'Goblin 1': 5, 'Goblin 2': 4 };

/** The table: Pensantus readied an attack on the Capitão, and the turn is the Capitão's, with both pages open on the session. */
async function readiedTable(browser: Browser, name: string) {
  const master = await newSignedInContext(browser, 'Mestre Teste', { viewport: { width: 1280, height: 900 } });
  const player = await newSignedInContext(browser, 'Jogador Teste', { viewport: { width: 1280, height: 900 } });
  const m = await master.newPage();
  const p = await player.newPage();
  await m.goto('/');
  await p.goto('/');
  const table = await tableForCombat(m, p, `${name} ${Date.now()}`, true, true, { sheet: pensantusCasting });
  const begun = await beginAttackCombatRPC(m, table, faces, squares);
  await openSessionPage(p, table.campaignId);
  await expect(p.getByRole('heading', { name: 'Sua vez, Pensantus' })).toBeVisible();
  await waitForEncounterRevision(p, await readyAttackRPC(p, table.campaignId, begun, 'Pensantus', 'Capitão Goblin'));
  await openSessionPage(m, table.campaignId);
  await passTurnsToAndWait(m, table.campaignId, 'Capitão Goblin', [m, p]);
  return { master, player, m, p, campaignId: table.campaignId };
}

/** "Disparar" of the fold on the master's page. */
async function fire(m: Page): Promise<void> {
  const button = m.locator('app-readied-fold').getByRole('button', { name: 'Disparar a ação de Pensantus' });
  await expect(button).toBeEnabled();
  await button.click();
}

test('o mestre dispara, o jogador lê o gatilho e ataca, e o mestre lê a mesma janela com as palavras dele', { tag: ['@RN-31', '@RN-22'] }, async ({ browser }) => {
  test.setTimeout(240_000);
  const { master, player, m, p, campaignId } = await readiedTable(browser, 'Preparar janela');
  try {
    // The attack misses; the hit has its own test below.
    const die = releaseMisses;
    await chooseReleaseDie(p, die);
    await fire(m);

    // The readier's prompt opens by itself: the trigger quoted, the creature named at Ready chosen, the one out of reach written in its card.
    const prompt = p.getByRole('alertdialog', { name: 'Ação preparada: atacar com Adaga' });
    await expect(prompt).toBeVisible();
    await expect(prompt).toContainText(`O mestre disse que o gatilho aconteceu: “${goblinTrigger}”. Atacar com a Adaga agora?`);
    await expect(prompt).toContainText('Em quem · 2 criaturas ao alcance');
    await expect(prompt.getByRole('radio', { name: /Capitão Goblin/ })).toBeChecked();
    await expect(prompt.locator('label', { hasText: 'Goblin 2' })).toContainText('Fora de alcance: até 18 m');
    // "Deixar passar" has the focus at open. Whether the browser draws a ring on a focus a script sets is its own call (a window opened by the master's word has had no pointer), so only the focus is asserted.
    await expect(prompt.getByRole('button', { name: 'Deixar passar' })).toBeFocused();
    await expect(prompt).toContainText(/Se você não responder, passa sozinho em \d+ s\./);

    // The master reads the same window in his queue: what is held and the trigger, who the table waits for, "Deixar passar" first.
    const queue = m.locator('app-reaction-queue[part="rest"]');
    await expect(queue).toContainText(`Ação preparada: Adaga no Capitão Goblin · “${goblinTrigger}”`);
    await expect(queue).toContainText(/Esperando Pensantus · passa sozinho em \d+ s/);
    await expect(queue.locator('.btns button')).toHaveText(['Deixar passar', 'Atacar por Pensantus']);

    // The attack is the reaction. Where each player chooses, it has a second step; the result (and the damage of a hit) comes in
    // the same sheet, and then the reaction is spent and the log tells the use, then the attack.
    await prompt.getByRole('button', { name: 'Atacar o Capitão Goblin' }).click();
    await expect(prompt).toContainText(/Role 1d20 para Adaga \(\+\d+\)/);
    await expect(prompt.getByRole('button', { name: 'Digitar o resultado' })).toBeVisible();
    await expect(prompt.getByRole('button', { name: 'Voltar' })).toBeVisible();
    await prompt.getByRole('button', { name: 'Rolar no app' }).click();
    await finishRelease(p, prompt, die);
    await expect(prompt).toHaveCount(0);
    const after = await getEncounterRPC(p, campaignId);
    expect(after.reactionWindows ?? []).toHaveLength(0);
    expect(after.combatants.find((c) => c.label === 'Pensantus')?.reactionUsed).toBe(true);
    expect(after.combatants.map(readiedOf).filter((r) => r !== undefined)).toHaveLength(0);
    await waitForEncounterRevision(p, after);
    const log = await openCombatLog(p);
    // The server's line carries the held action and the trigger, no target (the attack's own line follows it).
    await expect(log).toContainText(`Pensantus usou a ação preparada: Adaga, “${goblinTrigger}”`);
    // The readied attack is a reaction but not an opportunity attack: its own line does not say so.
    await expect(log).toContainText('Pensantus ataca o Capitão Goblin com a Adaga');
    await expect(log).not.toContainText('(ataque de oportunidade)');
  } finally {
    await endSessionOf(m, campaignId);
    await master.close();
    await player.close();
  }
});

test('deixar passar mantém a reação, e uma janela que o mestre passou diz isso ao jogador', { tag: ['@RN-31', '@RN-22'] }, async ({ browser }) => {
  test.setTimeout(240_000);
  const { master, player, m, p, campaignId } = await readiedTable(browser, 'Preparar passar');
  try {
    await fire(m);
    const prompt = p.getByRole('alertdialog', { name: 'Ação preparada: atacar com Adaga' });
    await expect(prompt).toBeVisible();
    // The master lets it pass from his queue while the readier still reads the prompt: it says so and only closes.
    await m.locator('app-reaction-queue[part="rest"]').getByRole('button', { name: 'Deixar passar' }).click();
    // Nothing on the wire says who closed it (the clock ran for a few seconds only): the text does not claim the 30 s, and the focus goes to Fechar.
    await expect(prompt).toContainText('A janela fechou.');
    await expect(prompt).not.toContainText('Passou sozinho');
    await expect(prompt.getByRole('button', { name: 'Deixar passar' })).toHaveCount(0);
    await expect(prompt.getByRole('button', { name: 'Fechar' })).toBeFocused();
    await prompt.getByRole('button', { name: 'Fechar' }).click();
    await expect(prompt).toHaveCount(0);
    const after = await getEncounterRPC(p, campaignId);
    expect(after.combatants.find((c) => c.label === 'Pensantus')?.reactionUsed ?? false).toBe(false);
    expect(after.combatants.map(readiedOf).filter((r) => r !== undefined)).toHaveLength(0);
    await waitForEncounterRevision(p, after);
    await openCombatPanel(m, 'Registro');
    await expect(m.getByRole('log', { name: 'Registro do combate' })).toContainText('Pensantus deixou passar a ação preparada (Adaga)');
  } finally {
    await endSessionOf(m, campaignId);
    await master.close();
    await player.close();
  }
});

test('o gatilho que não veio perde a ação preparada e o jogador lê o aviso na vez dele', { tag: ['@RN-31', '@RN-22'] }, async ({ browser }) => {
  test.setTimeout(240_000);
  const { master, player, m, p, campaignId } = await readiedTable(browser, 'Preparar perdida');
  try {
    // The trigger never comes: the turns go round and the readier's own turn starts first.
    const enc: Encounter = await passTurnsToAndWait(m, campaignId, 'Pensantus', [m, p]);
    await expect(p.getByRole('heading', { name: 'Sua vez, Pensantus' })).toBeVisible();
    const notice = p.getByTestId('readied-lost');
    await expect(notice).toContainText('A sua ação preparada se perdeu.');
    await expect(notice).toContainText('A ação gasta não volta.');
    expect(enc.combatants.map(readiedOf).filter((r) => r !== undefined && r.status === 'READIED_STATUS_WAITING')).toHaveLength(0);
    await notice.getByRole('button', { name: 'Entendi' }).click();
    await expect(notice).toHaveCount(0);
    const log = await openCombatLog(p);
    await expect(log).toContainText('A Adaga preparada de Pensantus se perdeu');
  } finally {
    await endSessionOf(m, campaignId);
    await master.close();
    await player.close();
  }
});

test('o jogador deixa passar pelo próprio aviso: a reação continua livre e a janela fecha', { tag: ['@RN-31', '@RN-22'] }, async ({ browser }) => {
  test.setTimeout(240_000);
  const { master, player, m, p, campaignId } = await readiedTable(browser, 'Preparar jogador passa');
  try {
    await fire(m);
    const prompt = p.getByRole('alertdialog', { name: 'Ação preparada: atacar com Adaga' });
    await expect(prompt).toBeVisible();
    await prompt.getByRole('button', { name: 'Deixar passar' }).click();
    await expect(prompt).toHaveCount(0);
    const after = await getEncounterRPC(p, campaignId);
    expect(after.reactionWindows ?? []).toHaveLength(0);
    expect(after.combatants.find((c) => c.label === 'Pensantus')?.reactionUsed ?? false).toBe(false);
    await waitForEncounterRevision(p, after);
    const log = await openCombatLog(p);
    await expect(log).toContainText('Pensantus deixou passar a ação preparada (Adaga)');
  } finally {
    await endSessionOf(m, campaignId);
    await master.close();
    await player.close();
  }
});

test('um ataque de magia preparado é solto pelo jogador, na criatura que ele escolhe', { tag: ['@RN-31', '@RN-22'] }, async ({ browser }) => {
  test.setTimeout(240_000);
  const master = await newSignedInContext(browser, 'Mestre Teste', { viewport: { width: 1280, height: 900 } });
  const player = await newSignedInContext(browser, 'Jogador Teste', { viewport: { width: 1280, height: 900 } });
  const m = await master.newPage();
  const p = await player.newPage();
  await m.goto('/');
  await p.goto('/');
  const table = await tableForCombat(m, p, `Preparar magia ${Date.now()}`, true, true, { sheet: pensantusCasting });
  const campaignId = table.campaignId;
  try {
    const begun = await beginAttackCombatRPC(m, table, faces, squares);
    await openSessionPage(p, campaignId);
    await expect(p.getByRole('heading', { name: 'Sua vez, Pensantus' })).toBeVisible();
    await waitForEncounterRevision(p, await readySpellRPC(p, campaignId, begun, 'Pensantus', 'spell:fire-bolt', 0, 'Capitão Goblin'));
    await openSessionPage(m, campaignId);
    await passTurnsToAndWait(m, campaignId, 'Capitão Goblin', [m, p]);
    // A bolt at a creature next to the caster has disadvantage: two dice.
    const die = releaseHits;
    await chooseReleaseDie(p, die, 2);
    await fire(m);

    // A cantrip that attacks is held as a spell and released as an attack: the creatures it reaches, the one named at Ready chosen.
    const prompt = p.getByRole('alertdialog', { name: 'Soltar Raio de Fogo' });
    await expect(prompt).toBeVisible();
    await expect(prompt).toContainText('ao alcance');
    await expect(prompt.getByRole('radio', { name: /Capitão Goblin/ })).toBeChecked();
    await expect(prompt.locator('.pair button')).toHaveText(['Deixar passar', 'Soltar no Capitão Goblin']);
    await prompt.getByRole('button', { name: 'Soltar no Capitão Goblin' }).click();
    // The Capitão is next to the caster: a ranged attack has disadvantage, so the second step takes two d20.
    await expect(prompt).toContainText('Desvantagem');
    await expect(prompt.getByRole('button', { name: 'Digitar o resultado' })).toBeVisible();
    await expect(prompt.getByRole('button', { name: 'Voltar' })).toBeVisible();
    await prompt.getByRole('button', { name: 'Rolar 2d20 no app' }).click();
    await finishRelease(p, prompt, die);
    await expect(prompt).toHaveCount(0);
    const after = await getEncounterRPC(p, campaignId);
    expect(after.reactionWindows ?? []).toHaveLength(0);
    expect(after.combatants.find((c) => c.label === 'Pensantus')?.reactionUsed).toBe(true);
    await waitForEncounterRevision(p, after);
    await expect(p.getByTestId('readied-lost')).toHaveCount(0);
    const log = await openCombatLog(p);
    await expect(log).not.toContainText('(ataque de oportunidade)');
  } finally {
    await endSessionOf(m, campaignId);
    await master.close();
    await player.close();
  }
});

/** The table where Pensantus readied a spell of the kit with a slot of its level, naming `target` if any, and the master fired it: the readier's prompt is open. */
async function heldSpellTable(browser: Browser, name: string, spellKey: string, slotLevel: number, target?: string) {
  const master = await newSignedInContext(browser, 'Mestre Teste', { viewport: { width: 1280, height: 900 } });
  const player = await newSignedInContext(browser, 'Jogador Teste', { viewport: { width: 1280, height: 900 } });
  const m = await master.newPage();
  const p = await player.newPage();
  await m.goto('/');
  await p.goto('/');
  const table = await tableForCombat(m, p, `${name} ${Date.now()}`, true, true, { sheet: pensantusReadyKit });
  const campaignId = table.campaignId;
  const begun = await beginAttackCombatRPC(m, table, faces, squares);
  await openSessionPage(p, campaignId);
  await expect(p.getByRole('heading', { name: 'Sua vez, Pensantus' })).toBeVisible();
  await waitForEncounterRevision(p, await readySpellRPC(p, campaignId, begun, 'Pensantus', spellKey, slotLevel, target));
  await openSessionPage(m, campaignId);
  await passTurnsToAndWait(m, campaignId, 'Capitão Goblin', [m, p]);
  await fire(m);
  return { master, player, m, p, campaignId };
}

/** Mísseis Mágicos at the 1st level, the Capitão named at Ready. */
const missilesTable = (browser: Browser, name: string) => heldSpellTable(browser, name, 'spell:magic-missile', 1, 'Capitão Goblin');

test('uma magia de dardos preparada é solta com os dardos repartidos pelo jogador', { tag: ['@RN-31', '@RN-22'] }, async ({ browser }) => {
  test.setTimeout(240_000);
  const { master, player, m, p, campaignId } = await missilesTable(browser, 'Preparar dardos solta');
  try {
    const prompt = p.getByRole('alertdialog', { name: 'Soltar Mísseis Mágicos' });
    await expect(prompt).toBeVisible();
    // The darts are shared out as the cast screen shares them: the release waits until all three are placed.
    await expect(prompt.getByText('Divida os 3 dardos entre os alvos')).toBeVisible();
    await expect(prompt.getByText('Distribua todos os dardos: 0 de 3.')).toBeVisible();
    const release = prompt.getByRole('button', { name: 'Soltar agora' });
    await expect(release).toHaveAttribute('aria-disabled', 'true');
    await prompt.getByRole('button', { name: 'Pôr um dardo em Capitão Goblin' }).click();
    await prompt.getByRole('button', { name: 'Pôr um dardo em Capitão Goblin' }).click();
    await prompt.getByRole('button', { name: 'Pôr um dardo em Goblin 1' }).click();
    await expect(prompt.getByText('3 de 3 dardos distribuídos.')).toBeVisible();
    await expect(release).not.toHaveAttribute('aria-disabled', 'true');
    await release.click();
    // Darts always hit: the same window shows their damage, and closing it leaves the page's notice.
    await expect(prompt.getByRole('button', { name: /^Rolar .*no app$/ })).toBeVisible();
    await expect(prompt).toContainText('Mísseis Mágicos');
    await expect(p.locator('[role=dialog], [role=alertdialog]')).toHaveCount(1);
    const after = await getEncounterRPC(p, campaignId);
    expect(after.reactionWindows ?? []).toHaveLength(0);
    expect(after.combatants.find((c) => c.label === 'Pensantus')?.reactionUsed).toBe(true);
    await waitForEncounterRevision(p, after);
    await prompt.getByRole('button', { name: 'Fechar' }).first().click();
    await expect(prompt).toHaveCount(0);
    await expect(p.getByTestId('owed-damage')).toContainText('Falta rolar o dano');
    const log = await openCombatLog(p);
    await expect(log).toContainText('Mísseis Mágicos');
  } finally {
    await endSessionOf(m, campaignId);
    await master.close();
    await player.close();
  }
});

test('deixar passar uma magia de dardos preparada não gera o aviso de perda', { tag: ['@RN-31', '@RN-22'] }, async ({ browser }) => {
  test.setTimeout(240_000);
  const { master, player, m, p, campaignId } = await missilesTable(browser, 'Preparar dardos passa');
  try {
    const prompt = p.getByRole('alertdialog', { name: 'Soltar Mísseis Mágicos' });
    await expect(prompt).toBeVisible();
    await prompt.getByRole('button', { name: 'Deixar passar' }).click();
    await expect(prompt).toHaveCount(0);
    const after = await getEncounterRPC(p, campaignId);
    expect(after.combatants.find((c) => c.label === 'Pensantus')?.reactionUsed ?? false).toBe(false);
    await waitForEncounterRevision(p, after);
    const log = await openCombatLog(p);
    await expect(log).toContainText('se perdeu');
    // The readier chose it: the loss is in the log, but nothing interrupts the table with a notice.
    await expect(p.getByTestId('readied-lost')).toHaveCount(0);
  } finally {
    await endSessionOf(m, campaignId);
    await master.close();
    await player.close();
  }
});

test('o mestre escolhe em quem o ataque preparado, sem alvo no gatilho, é feito por um jogador', { tag: ['@RN-31', '@RN-22'] }, async ({ browser }) => {
  test.setTimeout(240_000);
  const master = await newSignedInContext(browser, 'Mestre Teste', { viewport: { width: 1280, height: 900 } });
  const player = await newSignedInContext(browser, 'Jogador Teste', { viewport: { width: 1280, height: 900 } });
  const m = await master.newPage();
  const p = await player.newPage();
  await m.goto('/');
  await p.goto('/');
  const table = await tableForCombat(m, p, `Preparar sem alvo ${Date.now()}`, true, true, { sheet: pensantusCasting });
  const campaignId = table.campaignId;
  try {
    const begun = await beginAttackCombatRPC(m, table, faces, squares);
    await openSessionPage(p, campaignId);
    await expect(p.getByRole('heading', { name: 'Sua vez, Pensantus' })).toBeVisible();
    await waitForEncounterRevision(p, await readyAttackRPC(p, campaignId, begun, 'Pensantus'));
    await openSessionPage(m, campaignId);
    await passTurnsToAndWait(m, campaignId, 'Capitão Goblin', [m, p]);
    const die = releaseHits;
    await chooseReleaseDie(m, die);
    await fire(m);
    const queue = m.locator('app-reaction-queue[part="rest"]');
    // No creature was named: the use waits for the master to pick one (the server refuses an attack with none).
    await expect(queue.getByRole('radio', { name: /Capitão Goblin/ })).toBeVisible();
    const use = queue.getByRole('button', { name: 'Atacar por Pensantus' });
    await expect(use).toHaveClass(/btn--off/);
    await queue.locator('label', { hasText: 'Capitão Goblin' }).click();
    await expect(use).not.toHaveClass(/btn--off/);
    await use.click();
    // The master rolls either way: the step opens in the row, and here the dice are the app's.
    await queue.getByTestId('master-step').getByRole('button', { name: 'Rolar no app' }).click();
    await expect(queue.locator('.row')).toHaveCount(0);
    const after = await getEncounterRPC(m, campaignId);
    expect(after.reactionWindows ?? []).toHaveLength(0);
    expect(after.combatants.find((c) => c.label === 'Pensantus')?.reactionUsed).toBe(true);
    // The readier's prompt, still open, says the window closed (the reaction was used).
    const closed = p.getByRole('alertdialog', { name: 'Ação preparada: atacar com Adaga' });
    await expect(closed).toContainText('A janela fechou e a sua reação foi usada.');
    await closed.getByRole('button', { name: 'Fechar' }).click();
    await expect(closed).toHaveCount(0);
    // The master released it, so the damage is asked in his row; on the readier's page no sheet opens and the notice says it.
    await expectReleaseDamage(p, campaignId, after, 'Pensantus', die);
    await expect(p.getByRole('dialog')).toHaveCount(0);
    // Rolled once, in the row: the notice goes and nothing is left to roll.
    const step = queue.getByTestId('master-step');
    await step.getByRole('button', { name: /^Rolar \d+d4 no app$/ }).click();
    await expect(p.getByTestId('owed-damage')).toHaveCount(0);
    await step.getByRole('button', { name: 'Fechar' }).click();
    await expect(step).toHaveCount(0);
  } finally {
    await endSessionOf(m, campaignId);
    await master.close();
    await player.close();
  }
});

test('o seletor de dardos, só com o teclado, mantém o foco dentro do aviso quando o último dardo é posto e quando o último é tirado', { tag: ['@RN-31', '@RN-22', '@a11y'] }, async ({ browser }) => {
  test.setTimeout(240_000);
  const { master, player, m, p, campaignId } = await missilesTable(browser, 'Preparar dardos teclado');
  try {
    const prompt = p.getByRole('alertdialog', { name: 'Soltar Mísseis Mágicos' });
    await expect(prompt).toBeVisible();
    const add = prompt.getByRole('button', { name: 'Pôr um dardo em Capitão Goblin' });
    const take = prompt.getByRole('button', { name: 'Tirar um dardo de Capitão Goblin' });
    /** Where the focus is after the page drew twice: inside the prompt, on a control, never on the page behind it (the body). */
    const focusNow = async () => {
      await p.evaluate(() => new Promise<void>((done) => requestAnimationFrame(() => requestAnimationFrame(() => done()))));
      return prompt.evaluate((el) => {
        const on = document.activeElement;
        return { inside: !!on && on !== document.body && el.contains(on), label: on?.getAttribute('aria-label') ?? on?.tagName ?? '' };
      });
    };

    // Three darts with Enter from the "+" of the Capitão: after the third the "+" has no dart left to place, and the focus stays on it.
    await add.focus();
    for (let i = 1; i <= 3; i++) {
      await p.keyboard.press('Enter');
      await expect(prompt.getByText(i === 3 ? '3 de 3 dardos distribuídos.' : `Distribua todos os dardos: ${i} de 3.`)).toBeVisible();
      expect(await focusNow(), `depois do dardo ${i}`).toEqual({ inside: true, label: 'Pôr um dardo em Capitão Goblin' });
    }
    await expect(add).toHaveAttribute('aria-disabled', 'true');
    // Pressed again at the limit it does nothing: no fourth dart.
    await p.keyboard.press('Enter');
    await expect(prompt.getByText('3 de 3 dardos distribuídos.')).toBeVisible();

    // And back down with Enter from the "−": after the last dart is taken the "−" is off, and the focus stays on it.
    await take.focus();
    for (let i = 2; i >= 0; i--) {
      await p.keyboard.press('Enter');
      await expect(prompt.getByText(`Distribua todos os dardos: ${i} de 3.`)).toBeVisible();
      expect(await focusNow(), `ao tirar até ${i}`).toEqual({ inside: true, label: 'Tirar um dardo de Capitão Goblin' });
    }
    await expect(take).toHaveAttribute('aria-disabled', 'true');
    await prompt.getByRole('button', { name: 'Deixar passar' }).click();
    await expect(prompt).toHaveCount(0);
  } finally {
    await endSessionOf(m, campaignId);
    await master.close();
    await player.close();
  }
});

test('uma magia de uma criatura preparada é solta na criatura que o jogador escolhe da lista', { tag: ['@RN-31', '@RN-22'] }, async ({ browser }) => {
  test.setTimeout(240_000);
  const { master, player, m, p, campaignId } = await heldSpellTable(browser, 'Preparar criatura solta', 'spell:charm-person', 1);
  try {
    const prompt = p.getByRole('alertdialog', { name: 'Soltar Enfeitiçar Pessoa' });
    await expect(prompt).toBeVisible();
    // No creature was named at Ready: the list asks for one and the release waits.
    await expect(prompt.getByText('Escolha o alvo (só quem você vê)')).toBeVisible();
    await expect(prompt.getByRole('radio', { name: /Capitão Goblin/ })).not.toBeChecked();
    const release = prompt.getByRole('button', { name: 'Soltar agora' });
    await expect(release).toHaveAttribute('aria-disabled', 'true');
    await prompt.locator('label', { hasText: 'Capitão Goblin' }).click();
    await expect(prompt.getByRole('radio', { name: /Capitão Goblin/ })).toBeChecked();
    // The first touch on the list told the table the player is choosing: their prompt says so, and the master's clock now counts the longer wait.
    await expect(prompt).toContainText(/Você está escolhendo: a mesa espera 1 min \d+ s\. Depois disso, passa sozinho\./);
    const queue = m.locator('app-reaction-queue[part="rest"]');
    await expect
      .poll(
        async () => {
          const left = /passa sozinho em (?:(\d+) min)?\s*(?:(\d+) s)?/.exec(await queue.innerText());
          return Number(left?.[1] ?? 0) * 60 + Number(left?.[2] ?? 0);
        },
        { message: 'os segundos do relógio do mestre' },
      )
      .toBeGreaterThan(30);
    await release.click();
    await expect(prompt).toHaveCount(0);
    const after = await getEncounterRPC(p, campaignId);
    expect(after.reactionWindows ?? []).toHaveLength(0);
    expect(after.combatants.find((c) => c.label === 'Pensantus')?.reactionUsed).toBe(true);
    await waitForEncounterRevision(p, after);
    await expect(p.getByTestId('readied-lost')).toHaveCount(0);
    const log = await openCombatLog(p);
    await expect(log).toContainText('Enfeitiçar Pessoa');
  } finally {
    await endSessionOf(m, campaignId);
    await master.close();
    await player.close();
  }
});

// The release with typed dice (#938): at a table whose dice are physical the held action has a second step in the same sheet.
// A 20 on the d20 hits and a 1 misses, so each outcome below is sure.

/** A readied table of physical dice, with both pages open on the session and the readier's window open. */
async function physicalTable(browser: Browser, name: string, c: Omit<FiredCase, 'physical'>) {
  const master = await newSignedInContext(browser, 'Mestre Teste', { viewport: { width: 1280, height: 900 } });
  const player = await newSignedInContext(browser, 'Jogador Teste', { viewport: { width: 1280, height: 900 } });
  const m = await master.newPage();
  const p = await player.newPage();
  await m.goto('/');
  await p.goto('/');
  const { campaignId } = await fireReadiedCase(m, p, name, { ...c, physical: true });
  const done = async (): Promise<void> => {
    await endSessionOf(m, campaignId);
    await master.close();
    await player.close();
  };
  return { player, m, p, campaignId, done };
}

const dagger: Omit<FiredCase, 'physical'> = { held: { kind: 'attack' }, target: 'Capitão Goblin' };
const daggerPrompt = (p: Page) => p.getByRole('alertdialog', { name: 'Ação preparada: atacar com Adaga' });
const rolling = /Você está rolando: a mesa espera 1 min \d+ s\. Depois disso a reação passa sozinha\./;

async function expectReactionUsed(page: Page, campaignId: string, who: string): Promise<void> {
  const after = await getEncounterRPC(page, campaignId);
  expect(after.reactionWindows ?? []).toHaveLength(0);
  expect(after.combatants.find((c) => c.label === who)?.reactionUsed).toBe(true);
}

test('com dados físicos e desvantagem, a arma preparada é solta com os dois d20 digitados e o dano na mesma folha', { tag: ['@RN-31', '@RN-18'] }, async ({ browser }) => {
  test.setTimeout(240_000);
  const t = await physicalTable(browser, 'Preparar dados par', { ...dagger, conditions: ['condition:poisoned'] });
  try {
    const prompt = daggerPrompt(t.p);
    await prompt.getByRole('button', { name: 'Atacar o Capitão Goblin' }).click();
    await expect(prompt).toContainText(/Role 2d20 para Adaga \(\+\d+\)/);
    await expect(prompt).toContainText('Desvantagem');
    await expect(prompt).toContainText('Conta o menor.');
    await expect(prompt.getByTestId('readied-clock')).toContainText(rolling);
    await expect(prompt.getByRole('button', { name: /no app$/ })).toHaveCount(0);
    const confirm = prompt.getByRole('button', { name: 'Confirmar', exact: true });
    await expect(confirm).toHaveAttribute('aria-disabled', 'true');
    await prompt.getByLabel('Primeiro d20').fill('19');
    await prompt.getByLabel('Segundo d20').fill('18');
    await confirm.click();

    const result = prompt.locator('app-attack-result');
    await expect(result.locator('.part__num').first()).toHaveText(/^\d+$/);
    await expect(result).toContainText('dado físico');
    await expect(result.locator('.pill')).toHaveText(/Acertou\s*$/);
    await expect(prompt).toContainText('Acertou: role o dano.');
    await expect(prompt).toContainText('O ataque já saiu e a reação foi usada. O dano não tem relógio.');
    await typeDamage(prompt, /Role 1d4 para o dano/, '3');
    await expect(result.locator('.part', { hasText: 'Dano' })).toContainText('dado físico');
    await prompt.getByRole('button', { name: 'Voltar à sessão' }).click();
    await expect(prompt).toHaveCount(0);
    await expectReactionUsed(t.p, t.campaignId, 'Pensantus');
  } finally {
    await t.done();
  }
});

test('com Bênção e dados físicos, o d4 do efeito é digitado e entra no total do ataque preparado', { tag: ['@RN-31', '@RN-18', '@RN-22'] }, async ({ browser }) => {
  test.setTimeout(240_000);
  const t = await physicalTable(browser, 'Preparar dados bênção', { ...dagger, bless: true });
  try {
    const prompt = daggerPrompt(t.p);
    await prompt.getByRole('button', { name: 'Atacar o Capitão Goblin' }).click();
    await prompt.getByLabel('Resultado do d4 (Bênção)').fill('3');
    await prompt.getByLabel(/Role 1d20 para Adaga/).fill('14');
    await expect(prompt).toContainText(/14 \+ \d+ \+ 3 = \d+/);
    // With one more die the button reads the total.
    const confirm = prompt.getByRole('button', { name: /^Confirmar \d+$/ });
    const total = (await confirm.innerText()).replace(/\D/g, '');
    await confirm.click();
    const result = prompt.locator('app-attack-result');
    await expect(result.locator('.part__num').first()).toHaveText(total);
    await expect(result.locator('.pill')).toHaveText(/Acertou\s*$/);
    await typeDamage(prompt, /Role 1d4 para o dano/, '2');
    await prompt.getByRole('button', { name: 'Voltar à sessão' }).click();
    await expect(prompt).toHaveCount(0);
    await expectReactionUsed(t.p, t.campaignId, 'Pensantus');
  } finally {
    await t.done();
  }
});

test('um Raio Ardente preparado é solto com um d20 digitado por raio, e cada raio que acertou pede o dano', { tag: ['@RN-31', '@RN-18'] }, async ({ browser }) => {
  test.setTimeout(240_000);
  const t = await physicalTable(browser, 'Preparar dados raios', {
    build: { ...pensantus, level: 3 },
    sheet: raysKit,
    held: { kind: 'spell', key: 'spell:scorching-ray', slot: 2 },
    squares: rangedSquares,
  });
  try {
    const prompt = t.p.getByRole('alertdialog', { name: 'Soltar Raio Ardente' });
    for (const who of ['Capitão Goblin', 'Goblin 1', 'Goblin 2']) {
      await prompt.getByRole('button', { name: `Pôr um raio em ${who}` }).click();
    }
    await prompt.getByRole('button', { name: 'Soltar agora' }).click();
    await expect(prompt).toContainText(/Role 3d20 para Raio Ardente \(\+\d+\)/);
    const confirm = prompt.getByRole('button', { name: 'Confirmar os 3 raios' });
    await expect(confirm).toHaveAttribute('aria-disabled', 'true');
    await expect(prompt).toContainText('Faltam o d20 do raio 1, o do raio 2 e o do raio 3.');
    const rays = prompt.getByRole('list', { name: 'O d20 de cada raio' }).getByRole('listitem');
    await expect(rays).toHaveCount(3);
    // Each field by its whole name: a row's text ("Capitão Goblin" and "20 + 6") can read as another ray's target.
    for (const [ray, who, face] of [[1, 'Capitão Goblin', '20'], [2, 'Goblin 1', '1'], [3, 'Goblin 2', '20']] as const) {
      await prompt.getByRole('textbox', { name: `d20 do raio ${ray}, ${who}`, exact: true }).fill(face);
    }
    await confirm.click();

    const cast = prompt.locator('app-cast-result');
    await expect(cast.getByRole('region', { name: 'Capitão Goblin' }).locator('.pill')).toHaveText(/Crítico\s*$/);
    await expect(cast.getByRole('region', { name: 'Goblin 1' }).locator('.pill')).toContainText('Errou');
    await expect(cast.getByRole('region', { name: 'Goblin 2' }).locator('.pill')).toHaveText(/Crítico\s*$/);
    // One damage at a time, in the order of the rays.
    await expect(prompt).toContainText('Dano em Capitão Goblin.');
    await typeDamage(prompt, /para o dano/, '12');
    await expect(prompt).toContainText('Dano em Goblin 2.');
    await typeDamage(prompt, /para o dano/, '13');
    await prompt.getByRole('button', { name: 'Voltar à sessão' }).click();
    await expect(prompt).toHaveCount(0);
    await expectReactionUsed(t.p, t.campaignId, 'Pensantus');
  } finally {
    await t.done();
  }
});

/** `rangedSquares` with Brisa where Pensantus stands. */
const imagesNotice = 'Capitão Goblin tem 3 reflexos. O d20 dos reflexos vem antes do ataque: com 6 ou mais, o ataque vai num reflexo.';

test('com dados físicos e um alvo com Reflexos, o ataque preparado pede antes o d20 dos reflexos', { tag: ['@RN-31', '@RN-18', '@MR-048'] }, async ({ browser }) => {
  test.setTimeout(240_000);
  const t = await physicalTable(browser, 'Preparar dados reflexos', { ...dagger, mirrored: 'Capitão Goblin' });
  try {
    const prompt = daggerPrompt(t.p);
    await prompt.getByRole('button', { name: 'Atacar o Capitão Goblin' }).click();
    await expect(prompt.locator('app-duplicates-notice')).toContainText(imagesNotice);
    const confirm = prompt.getByRole('button', { name: /^Confirmar/ });
    await prompt.getByLabel(/Role 1d20 para Adaga/).fill('19');
    await expect(confirm).toHaveClass(/pick__main--off/);
    await expect(duplicateField(prompt)).toHaveCount(1);
    await duplicateField(prompt).fill('14');
    await confirm.click();
    const result = prompt.locator('app-attack-result');
    for (const says of ['d20 dos reflexos: 14. O ataque foi num reflexo.', 'O reflexo se desfez. Restam 2.', 'Sem dano: o ataque foi num reflexo.']) {
      await expect(result).toContainText(says);
    }
    await prompt.getByRole('button', { name: 'Voltar à sessão' }).click();
    await expect(prompt).toHaveCount(0);
    await expectReactionUsed(t.p, t.campaignId, 'Pensantus');
  } finally {
    await t.done();
  }
});

test('com dados físicos, o mestre digita pelo jogador o d20 dos reflexos na linha da fila', { tag: ['@RN-31', '@RN-18', '@MR-048'] }, async ({ browser }) => {
  test.setTimeout(240_000);
  const t = await physicalTable(browser, 'Preparar mestre reflexos', { ...dagger, mirrored: 'Capitão Goblin' });
  try {
    const queue = masterQueueOf(t.m);
    const use = queue.getByRole('button', { name: 'Atacar por Pensantus' });
    await expect(use).not.toHaveClass(/btn--off/);
    await use.click();
    const step = queue.getByTestId('master-step');
    await expect(step.locator('app-duplicates-notice')).toContainText(imagesNotice);
    await step.getByRole('button', { name: 'Digitar por Pensantus' }).click();
    await step.getByLabel(/Role 1d20 para Adaga/).fill('19');
    const confirm = step.getByRole('button', { name: /^Confirmar/ });
    await expect(confirm).toHaveClass(/pick__main--off/);
    await duplicateField(step).fill('2');
    await confirm.click();
    const result = step.locator('app-attack-result');
    await expect(result).toContainText('d20 dos reflexos: 2. O ataque foi no alvo.');
    await expect(result.locator('.pill')).toHaveText(/Acertou\s*$/);
    await step.getByRole('button', { name: 'Digitar por Pensantus' }).click();
    await typeDamage(step, /para o dano/, '3');
    await step.getByRole('button', { name: 'Fechar' }).click();
    await expectReactionUsed(t.m, t.campaignId, 'Pensantus');
  } finally {
    await t.done();
  }
});

test('um Raio Ardente preparado pede o d20 dos reflexos só para os raios no alvo que os tem', { tag: ['@RN-31', '@RN-18', '@MR-048'] }, async ({ browser }) => {
  test.setTimeout(240_000);
  const t = await physicalTable(browser, 'Preparar raios reflexos', {
    build: { ...pensantus, level: 3 },
    sheet: raysKit,
    held: { kind: 'spell', key: 'spell:scorching-ray', slot: 2 },
    squares: rangedSquares,
    mirrored: 'Capitão Goblin',
  });
  try {
    const prompt = t.p.getByRole('alertdialog', { name: 'Soltar Raio Ardente' });
    for (const who of ['Capitão Goblin', 'Capitão Goblin', 'Goblin 1']) {
      await prompt.getByRole('button', { name: `Pôr um raio em ${who}` }).click();
    }
    await prompt.getByRole('button', { name: 'Soltar agora' }).click();
    await expect(prompt.locator('app-duplicates-notice')).toHaveCount(1);
    await expect(prompt.getByRole('textbox')).toHaveCount(5);
    const type = (name: string, face: string) => prompt.getByRole('textbox', { name, exact: true }).fill(face);
    await type('d20 dos reflexos do raio 1, Capitão Goblin', '14');
    await type('d20 do raio 1, Capitão Goblin', '19');
    await type('d20 do raio 2, Capitão Goblin', '1');
    await type('d20 do raio 3, Goblin 1', '1');
    const confirm = prompt.getByRole('button', { name: 'Confirmar os 3 raios' });
    await expect(confirm).toHaveAttribute('aria-disabled', 'true');
    await type('d20 dos reflexos do raio 2, Capitão Goblin', '2');
    await confirm.click();
    const cast = prompt.locator('app-cast-result');
    await expect(cast).toContainText('d20 dos reflexos: 14, foi num reflexo');
    await expect(cast).toContainText('d20 dos reflexos: 2, foi no alvo');
    await prompt.getByRole('button', { name: 'Voltar à sessão' }).click();
    await expect(prompt).toHaveCount(0);
    await expectReactionUsed(t.p, t.campaignId, 'Pensantus');
  } finally {
    await t.done();
  }
});

const brisaSquares = Object.fromEntries(Object.entries(rangedSquares).map(([label, at]) => [label === 'Pensantus' ? 'Brisa' : label, at]));

test('um Raio Guiador preparado é solto com o d20 e o dano digitados', { tag: ['@RN-31', '@RN-18'] }, async ({ browser }) => {
  test.setTimeout(240_000);
  const t = await physicalTable(browser, 'Preparar dados guiador', {
    build: brisa,
    sheet: { ...brisaSheet, preparedSpellKeys: [...brisaSheet.preparedSpellKeys, 'spell:guiding-bolt'] },
    who: 'Brisa',
    held: { kind: 'spell', key: 'spell:guiding-bolt', slot: 1 },
    squares: brisaSquares,
  });
  try {
    const prompt = t.p.getByRole('alertdialog', { name: 'Soltar Raio Guiador' });
    await prompt.locator('label', { hasText: 'Capitão Goblin' }).click();
    await prompt.getByRole('button', { name: 'Soltar agora' }).click();
    await expect(prompt).toContainText(/Role 1d20 para Raio Guiador \(\+\d+\)/);
    await prompt.getByLabel(/Role 1d20 para Raio Guiador/).fill('20');
    await prompt.getByRole('button', { name: 'Confirmar 20' }).click();
    await expect(prompt.locator('app-cast-result').getByRole('region', { name: 'Capitão Goblin' }).locator('.pill')).toHaveText(/Crítico\s*$/);
    await typeDamage(prompt, /Role 8d6 para o dano: some os dados/, '20');
    await prompt.getByRole('button', { name: 'Voltar à sessão' }).click();
    await expect(prompt).toHaveCount(0);
    await expectReactionUsed(t.p, t.campaignId, 'Brisa');
  } finally {
    await t.done();
  }
});

test('o ataque preparado espera o dado de Inspiração de Bardo e depois mostra o resultado na mesma folha', { tag: ['@RN-31', '@RN-18'] }, async ({ browser }) => {
  test.setTimeout(300_000);
  let bard: Awaited<ReturnType<typeof secondPlayer>> | undefined;
  const t = await physicalTable(browser, 'Preparar dados inspiração', {
    ...dagger,
    faces: { Orla: 20, Pensantus: 14 },
    squares: { ...adjacentSquares, Orla: [1, 2] },
    // Orla, a bard, gives Pensantus the die on the first turn, hers.
    join: async (campaignId, master) => {
      const joined = await secondPlayer(browser, master, campaignId, orla, orlaSheet);
      bard = joined;
      return async (encounter) => {
        const id = (label: string): string => encounter.combatants.find((c) => c.label === label)!.id;
        const gift = await callRPC(joined.page, 'meurpg.play.v1.ResourceService/GiveBardicInspiration', {
          campaignId,
          encounterId: encounter.id,
          actorId: id('Orla'),
          targetId: id('Pensantus'),
          idempotencyKey: crypto.randomUUID(),
        });
        expect(gift.ok(), await gift.text()).toBeTruthy();
        await passTurnsTo(master, campaignId, 'Pensantus');
      };
    },
  });
  try {
    const prompt = daggerPrompt(t.p);
    await prompt.getByRole('button', { name: 'Atacar o Capitão Goblin' }).click();
    await prompt.getByLabel(/Role 1d20 para Adaga/).fill('1');
    await prompt.getByRole('button', { name: 'Confirmar 1' }).click();
    await expect(prompt.getByRole('heading', { name: 'Usar a Inspiração de Bardo (d6)?' })).toBeVisible();
    // No outcome before the question is answered.
    await expect(prompt.locator('app-attack-result')).toHaveCount(0);
    await prompt.getByRole('button', { name: 'Digitar o dado' }).click();
    await prompt.getByLabel(/Número que saiu no d6/).fill('4');
    await prompt.getByRole('button', { name: 'Usar o dado digitado' }).click();
    await expect(prompt.locator('app-attack-result .pill')).toContainText('Errou');
    await expect(prompt).toContainText('A reação foi usada; ela volta no começo da sua vez.');
    await prompt.getByRole('button', { name: 'Voltar à sessão' }).click();
    await expect(prompt).toHaveCount(0);
    await expectReactionUsed(t.p, t.campaignId, 'Pensantus');
  } finally {
    await t.done();
    await bard?.close();
  }
});

test('o segundo aparelho do jogador lê que a rolagem está em outro, até ele voltar ao primeiro passo', { tag: ['@RN-31', '@RN-18'] }, async ({ browser }) => {
  test.setTimeout(240_000);
  const t = await physicalTable(browser, 'Preparar dados aparelho', dagger);
  try {
    const prompt = daggerPrompt(t.p);
    await prompt.getByRole('button', { name: 'Atacar o Capitão Goblin' }).click();
    await expect(prompt.getByTestId('readied-clock')).toContainText(rolling);
    const other = await t.player.newPage();
    await openSessionPage(other, t.campaignId);
    const second = daggerPrompt(other);
    await expect(second.getByTestId('readied-clock')).toContainText(/Você está rolando em outro aparelho\. Passa sozinho em 1 min \d+ s\./);
    await expect(second.getByRole('button', { name: 'Atacar o Capitão Goblin' })).toBeVisible();
    // "Voltar" sends nothing: the window stays, and the other device no longer reads it.
    await prompt.getByRole('button', { name: 'Voltar' }).click();
    await expect(prompt.getByRole('button', { name: 'Atacar o Capitão Goblin' })).toBeFocused();
    await expect(second.getByTestId('readied-clock')).not.toContainText('outro aparelho');
    await prompt.getByRole('button', { name: 'Deixar passar' }).click();
    await expect(prompt).toHaveCount(0);
  } finally {
    await t.done();
  }
});

const masterQueueOf = (m: Page) => m.locator('app-reaction-queue[part="rest"]');

test('com dados físicos, o mestre ataca pelo jogador digitando o d20 na linha da fila e rola o dano ali mesmo', { tag: ['@RN-31', '@RN-18'] }, async ({ browser }) => {
  test.setTimeout(240_000);
  const t = await physicalTable(browser, 'Preparar dados mestre', dagger);
  try {
    const queue = masterQueueOf(t.m);
    const use = queue.getByRole('button', { name: 'Atacar por Pensantus' });
    await expect(use).not.toHaveClass(/btn--off/);
    await use.click();
    const step = queue.getByTestId('master-step');
    const wait = queue.getByTestId('readied-wait');
    await expect(wait).toContainText('Você responde por Pensantus');
    await expect(wait).not.toContainText('passa sozinho');
    await expect(queue).toContainText('Pensantus ainda pode responder no próprio aparelho: vale a primeira resposta.');
    // With the step closed the count is on the row again.
    await step.getByRole('button', { name: 'Voltar' }).click();
    await expect(wait).toContainText(/Esperando Pensantus · passa sozinho em \d+ (s|min)/);
    await use.click();
    await step.getByRole('button', { name: 'Digitar por Pensantus' }).click();
    await step.getByLabel(/Role 1d20 para Adaga/).fill('20');
    await step.getByRole('button', { name: 'Confirmar 20' }).click();
    await expect(step.locator('app-attack-result .pill')).toHaveText(/Crítico\s*$/);
    // The damage opens with the same two ways as the d20.
    await step.getByRole('button', { name: 'Digitar por Pensantus' }).click();
    await typeDamage(step, /para o dano/, '5');
    await expect(step.locator('app-attack-result .part', { hasText: 'Dano' })).toContainText('dado físico');
    await step.getByRole('button', { name: 'Fechar' }).click();
    await expect(step).toHaveCount(0);
    await expectReactionUsed(t.m, t.campaignId, 'Pensantus');
    await expect(daggerPrompt(t.p)).toContainText('A janela fechou e a sua reação foi usada.');
  } finally {
    await t.done();
  }
});

test('o passo do mestre continua na fila quando o ataque preparado abre o Escudo de um NPC, e pede o dano depois', { tag: ['@RN-31', '@RN-18'] }, async ({ browser }) => {
  test.setTimeout(240_000);
  const t = await physicalTable(browser, 'Preparar dados escudo', { held: { kind: 'attack' }, target: 'Mago', monsters: ['monster:mage'], squares: { ...adjacentSquares, Mago: [1, 2] }, faces: { Mago: 1 } });
  try {
    const queue = masterQueueOf(t.m);
    const use = queue.getByRole('button', { name: 'Atacar por Pensantus' });
    await expect(use).not.toHaveClass(/btn--off/);
    await use.click();
    const step = queue.getByTestId('master-step');
    await step.getByRole('button', { name: 'Digitar por Pensantus' }).click();
    await step.getByLabel(/Role 1d20 para Adaga/).fill('19');
    await step.getByRole('button', { name: /^Confirmar \d+$/ }).click();
    // The Mago's Escudo is the master's own window: it takes the queue to the top of the column, and the step goes with it.
    await expect(queue.getByRole('button', { name: /^Usar Escudo Arcano pelo Mago/ })).toBeVisible();
    await expect(step).toBeVisible();
    await expect(step.getByRole('button', { name: 'Fechar' })).toHaveCount(0);
    await queue.getByRole('button', { name: 'Deixar passar' }).click();
    await step.getByRole('button', { name: 'Digitar por Pensantus' }).click();
    await typeDamage(step, /para o dano/, '3');
    await step.getByRole('button', { name: 'Fechar' }).click();
    await expect(step).toHaveCount(0);
  } finally {
    await t.done();
  }
});

test('a linha do mestre diz que o jogador rola o dado, e a resposta do jogador fecha o passo aberto do mestre', { tag: ['@RN-31', '@RN-18'] }, async ({ browser }) => {
  test.setTimeout(240_000);
  const t = await physicalTable(browser, 'Preparar dados os dois', dagger);
  try {
    const prompt = daggerPrompt(t.p);
    await prompt.getByRole('button', { name: 'Atacar o Capitão Goblin' }).click();
    const queue = masterQueueOf(t.m);
    await expect(queue.getByTestId('readied-wait')).toContainText(/Pensantus rola o dado · passa sozinho em/);
    const use = queue.getByRole('button', { name: 'Atacar por Pensantus' });
    await expect(use).not.toHaveClass(/btn--off/);
    await use.click();
    const step = queue.getByTestId('master-step');
    await step.getByRole('button', { name: 'Digitar por Pensantus' }).click();
    await step.getByLabel(/Role 1d20 para Adaga/).fill('14');
    await prompt.getByLabel(/Role 1d20 para Adaga/).fill('1');
    await prompt.getByRole('button', { name: 'Confirmar 1' }).click();
    await expect(step).toContainText('A ação preparada de Pensantus foi usada. O resultado está no registro do combate.');
    await expect(step.getByRole('textbox')).toHaveCount(0);
    await step.getByRole('button', { name: 'Fechar' }).click();
    await expect(step).toHaveCount(0);
  } finally {
    await t.done();
  }
});

test('a criatura que o mestre escolheu fica escolhida quando a fila é desenhada de novo, e é nela que o passo rola', { tag: ['@RN-31', '@RN-22'] }, async ({ browser }) => {
  test.setTimeout(240_000);
  const t = await physicalTable(browser, 'Preparar dados escolha', { ...dagger, squares: rangedSquares });
  try {
    const queue = masterQueueOf(t.m);
    const other = queue.getByRole('radio', { name: /Goblin 1/ });
    // The trigger named the Capitão Goblin; the master picks another creature within the dagger's range.
    await expect(queue.getByRole('radio', { name: /Capitão Goblin/ })).toBeChecked();
    await queue.locator('label', { hasText: 'Goblin 1' }).click();
    await expect(other).toBeChecked();
    const use = queue.getByRole('button', { name: 'Atacar por Pensantus' });
    await use.click();
    const step = queue.getByTestId('master-step');
    await expect(step.getByRole('button', { name: 'Rolar no app' })).toBeVisible();
    // The phone's layout draws its own queue, and so does the desktop's when it comes back.
    await t.m.setViewportSize({ width: 390, height: 844 });
    await t.m.setViewportSize({ width: 1280, height: 900 });
    await step.getByRole('button', { name: 'Voltar' }).click();
    await expect(other).toBeChecked();
    await use.click();
    const sent = t.m.waitForRequest((r) => r.url().endsWith('/AnswerReaction'));
    await step.getByRole('button', { name: 'Rolar no app' }).click();
    const picked = (await getEncounterRPC(t.m, t.campaignId)).combatants.find((c) => c.label === 'Goblin 1')!;
    expect((await sent).postDataJSON().creatureIds).toEqual([picked.id]);
  } finally {
    await t.done();
  }
});


test('com dados físicos, o mestre solta o Sono do jogador no mapa digitando a soma dos dados', { tag: ['@RN-31', '@RN-18'] }, async ({ browser }) => {
  test.setTimeout(240_000);
  const { m, campaignId, done } = await readyMapTable(browser, 'Preparar Sono digitado', 'sleep', { width: 1280, height: 900, both: true });
  try {
    await setTableRulesRPC(m, campaignId, { diceMode: 'DICE_MODE_PHYSICAL' });
    await fireReadied(m);
    await masterQueue(m).getByRole('button', { name: 'Soltar por Pensantus' }).click();
    const sheet = releaseSheet(m, true, 'Sono');
    await pickSleepPoint(sheet);
    await expect(sheet.getByRole('button', { name: 'Conjurar Sono' })).toHaveCount(0);
    await expect(sheet.getByRole('button', { name: 'Rolar no app' })).toBeVisible();
    await sheet.getByRole('button', { name: 'Digitar por Pensantus' }).click();
    await expect(sheet).toContainText('Digite a soma dos dados de Pensantus, de 5 a 40.');
    await sheet.getByLabel(/Role 5d8 para Sono/).fill('23');
    const cast = m.waitForRequest('**/meurpg.play.v1.CombatService/CastSpell');
    await sheet.getByRole('button', { name: 'Confirmar 23' }).click();
    expect((await cast).postDataJSON().poolSum).toBe(23);
    await expect(sheet).toHaveCount(0);
    const after = await getEncounterRPC(m, campaignId);
    expect(after.reactionWindows ?? []).toHaveLength(0);
    expect(after.combatants.find((c) => c.label === 'Pensantus')?.reactionUsed).toBe(true);
  } finally {
    await done();
  }
});

test('o ataque preparado que acerta pede o dano na mesma folha, e fechar sem rolar deixa o aviso', { tag: ['@RN-31', '@RN-02'] }, async ({ browser }) => {
  test.setTimeout(240_000);
  const { master, player, m, p, campaignId } = await readiedTable(browser, 'Preparar dano');
  try {
    await chooseReleaseDie(p, releaseHits);
    await fire(m);
    const prompt = p.getByRole('alertdialog', { name: 'Ação preparada: atacar com Adaga' });
    await prompt.getByRole('button', { name: 'Atacar o Capitão Goblin' }).click();
    await prompt.getByRole('button', { name: 'Rolar no app' }).click();
    await expect(prompt).toContainText('Acertou: role o dano.');
    // One sheet asks for the damage: nothing opens over it, nor after it is closed.
    const sheets = p.locator('[role=dialog], [role=alertdialog]');
    await expect(sheets).toHaveCount(1);
    await p.keyboard.press('Escape');
    await expect(sheets).toHaveCount(0);

    // Closed without a roll, the notice says the damage and opens its sheet; rolled there, nothing is left.
    const notice = p.getByTestId('owed-damage');
    await expect(notice).toContainText('Falta rolar o dano');
    await notice.getByRole('button', { name: 'Rolar o dano' }).click();
    const sheet = p.getByRole('dialog', { name: 'Atacar com Adaga' });
    await expect(sheets).toHaveCount(1);
    await sheet.getByRole('button', { name: /^Rolar .+ no app$/ }).click();
    await expect(notice).toHaveCount(0);
  } finally {
    await endSessionOf(m, campaignId);
    await master.close();
    await player.close();
  }
});
