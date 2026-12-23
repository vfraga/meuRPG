import { expect, type Browser } from '@playwright/test';
import { test } from './diagnostics';

import { expectScreenPasses } from './a11y-support';
import { pickChoice } from './casting-support';
import { getEncounterRPC, passTurnsToAndWait } from './combat-support';
import { openSessionPage } from './live-session-support';
import { spellsTellTable } from './spells-tell-support';
import { openActionTab } from './support';
import { castZoneRPC, moreZonesTable, zoneCard } from './zones-support';

// The screens of the spells that tell the table what they do: the Cego or Surdo pick, the lines of a spell attack, the
// card of a held creature with how to break free and the zone card's note. Light on a desktop, dark on a phone.

async function scanSheets(browser: Browser, colorScheme: 'light' | 'dark', width: number): Promise<void> {
  const where = `(${colorScheme}, ${width}px)`;
  const t = await spellsTellTable(browser, 'Acessibilidade magias que avisam', width, colorScheme);
  try {
    await openActionTab(t.p, 'Magias');
    await t.p.getByRole('button', { name: 'Conjurar Cegueira/Surdez' }).click();
    const cast = t.p.getByRole('dialog', { name: 'Conjurar Cegueira/Surdez' });
    await pickChoice(cast, 'Surdo');
    await expectScreenPasses(t.p, `Cegueira/Surdez, Cego ou Surdo ${where}`);
    await cast.getByRole('button', { name: 'Cancelar' }).click();
    await expect(cast).toHaveCount(0);

    await openActionTab(t.p, 'Ataques');
    await t.p.getByRole('button', { name: /^Atacar com Toque Arrepiante/ }).click();
    const attack = t.p.getByRole('dialog', { name: /Atacar com Toque Arrepiante/ });
    await expect(attack).toContainText('o alvo não recupera PV');
    await expect(attack).toContainText('Se o alvo for morto-vivo');
    await expectScreenPasses(t.p, `Toque Arrepiante, as linhas do ataque ${where}`);
  } finally {
    await t.done();
  }
}

async function scanBreakFree(browser: Browser, colorScheme: 'light' | 'dark', width: number): Promise<void> {
  const where = `(${colorScheme}, ${width}px)`;
  const t = await moreZonesTable(browser, 'Acessibilidade soltar-se', [{ label: 'Druida', at: [3, 2], face: 20 }], { width, colorScheme });
  const { m, p, campaignId } = t;
  try {
    const me = (await getEncounterRPC(m, campaignId)).combatants.find((c) => c.label === 'Pensantus')!;
    await openSessionPage(p, campaignId);
    await openSessionPage(m, campaignId);
    await passTurnsToAndWait(m, campaignId, 'Druida', p);
    await castZoneRPC(m, t, t.id('Druida'), 'spell:entangle', { col: me.col ?? 0, row: me.row ?? 0 }, 1);
    const save = p.getByRole('dialog', { name: /^Constrição/ });
    await save.getByRole('button', { name: 'Digitar o resultado' }).click();
    await save.getByLabel(/Resultado do d20/).fill('2');
    await save.getByRole('button', { name: 'Confirmar 2' }).click();
    await expect(save).toContainText('Falhou');
    await save.getByRole('button', { name: 'Fechar', exact: true }).last().click();

    await expect(p.locator('app-effect-cards')).toContainText('Para se soltar: use a ação e faça um teste de Força contra a CD da magia.');
    await expectScreenPasses(p, `O cartão de quem está impedido, como se soltar ${where}`);
    await expect(zoneCard(m, 'Constrição · Druida')).toContainText('impedido; para se soltar');
    await expectScreenPasses(m, `A zona que impede, o mestre ${where}`);
  } finally {
    await t.done();
  }
}

for (const [scheme, width] of [['light', 1280], ['dark', 390]] as const) {
  const theme = scheme === 'light' ? 'claro' : 'escuro';
  test(`o Cego ou Surdo e as linhas do Toque Arrepiante passam no axe e nas conferências de layout no tema ${theme}, em ${width}px`, { tag: ['@a11y', '@MR-014'] }, async ({ browser }) => {
    test.setTimeout(400_000);
    await scanSheets(browser, scheme, width);
  });
  test(`o cartão de quem pode se soltar passa no axe e nas conferências de layout no tema ${theme}, em ${width}px`, { tag: ['@a11y', '@RN-37'] }, async ({ browser }) => {
    test.setTimeout(400_000);
    await scanBreakFree(browser, scheme, width);
  });
}
