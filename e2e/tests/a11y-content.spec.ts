import { mkdirSync } from 'node:fs';
import { join } from 'node:path';
import { expect, type Browser, type Locator, type Page } from '@playwright/test';
import { test } from './diagnostics';
import { openSheetTab, endOpenSessionRPC, openSessionPage, clickStartCombat, expectStartCombatOffered } from './live-session-support';
import { beginAttackCombatRPC, combatRPC, passTurnsToAndWait, pensantusCasting, tableForCombat } from './combat-support';
import { openSceneRPC, tableForScenes } from './scene-support';
import { pickRadio } from './move-support';
import { authStatePath, boxOf, callRPC, newSignedInContext, pensantus, openActionTab, openCombatLog, viaTargetList } from './support';
import { campaignWithEmptyPlayer, masterCampaign } from './table-rules-support';
import { LEFT_OUT_VIEWPORTS, leftOutShotScale, refuseEntries, shootLeftOut, targetLeftTheMenu } from './left-out-support';
import { featShotScale } from './feat-options-support';
import { archiveEntryRPC, checkMinimumFeatBody, costsRaceBody, createEntryRPC, creatureBody, criticalFeatureBody, damageCreatureBody, entryRoute, expectCardsHoldTheirText, giveFeatRPC, heavyBlowFeatBody, hitModifier, hitSpellBody, minimumFeatBody, raceBody, rerollFeatBody, spellBody, steadyShotFeatBody, updateEntryRPC } from './content-support';
import { createClassRPC, createSubclassRPC, halfCasterBody, listEntries } from './classes-support';
import { changeGuardianSkillListRPC, createGuardianRPC, createSheetRPC, emptyTable, icaroSheetWith, skillTraitRaceBody } from './table-sheet-support';
import { openCombatPanel } from './combat-layout';
import { waitForEncounterRevision } from './revision-support';
import { expectScreenPasses, open } from './a11y-support';
import { leaveAnyway } from './leave-support';

/**
 * The character editor's rolls and the spell "?" (MR-004, E6-20 to E6-23):
 * the "Habilidades" step with "Rolar 4d6" (half placed, and on the phone with a
 * result chosen), the rolled hit points, the "Magias" step with its search
 * fields, and the spell dialog (a bottom sheet on the phone).
 */
async function scanEditorRolls(browser: Browser, colorScheme: 'light' | 'dark', width: number): Promise<void> {
  test.setTimeout(90_000);
  const context = await browser.newContext({ storageState: authStatePath('Mestre Teste'), colorScheme, viewport: { width, height: 900 } });
  const page = await context.newPage();
  const where = `(${colorScheme}, ${width}px)`;
  try {
    await page.goto('/');
    const created = await callRPC(page, 'meurpg.campaigns.v1.CampaignService/CreateCampaign', { name: `Acessibilidade rolagens ${Date.now()}`, xpMode: 'XP_MODE_ENEMIES' });
    expect(created.ok()).toBeTruthy();
    const campaignId = (await created.json()).campaign.id as string;
    await open(page, `/campaigns/${campaignId}/characters/new`);
    await page.getByLabel('Nome do personagem', { exact: true }).fill('Zézinho');
    const classSelect = page.getByRole('combobox', { name: 'Classe', exact: true });
    await classSelect.focus();
    await classSelect.press('Enter');
    await page.getByRole('option', { name: 'Mago', exact: true }).click();
    await page.getByLabel('Nível', { exact: true }).fill('3');

    await page.getByRole('tab', { name: 'Habilidades' }).click();
    await page.getByRole('radio', { name: /Rolar 4d6/ }).check();
    if (width < 768) {
      await page.getByRole('button', { name: /^\d+ [\d ]*Livre$/ }).first().click();
      await page.getByRole('button', { name: /^Força: colocar o/ }).click();
      await page.getByRole('button', { name: /^\d+ [\d ]*Livre$/ }).first().click();
    } else {
      await page.getByRole('combobox', { name: 'Força', exact: true }).selectOption({ index: 1 });
    }
    await expectScreenPasses(page, `Habilidades, Rolar 4d6 ${where}`);

    await page.getByRole('radio', { name: /Rolado/ }).check();
    await page.getByRole('button', { name: 'Rolar os níveis que faltam' }).click();
    await expectScreenPasses(page, `Pontos de vida rolados ${where}`);

    await page.getByRole('tab', { name: 'Magias' }).click();
    await expectScreenPasses(page, `Magias ${where}`);
    await page.getByRole('group', { name: 'Magias conhecidas', exact: true }).getByRole('button', { name: 'Descrição de Mísseis Mágicos' }).click();
    // Portuguese first, then the English the button flips to (the choice holds for the whole app until reload).
    await expect(page.getByText('Texto do SRD 5.1', { exact: true })).toBeVisible();
    await expectScreenPasses(page, `Descrição da magia ${where}`);
    await page.getByRole('button', { name: 'Ver em inglês' }).click();
    await expect(page.getByText('Texto do SRD 5.1 (em inglês)')).toBeVisible();
    await expectScreenPasses(page, `Descrição da magia, em inglês ${where}`);
  } finally {
    await context.close();
  }
}

test('as rolagens e a descrição da magia passam no axe no tema claro, no desktop', { tag: ['@a11y', '@MR-004'] }, async ({ browser }) => {
  await scanEditorRolls(browser, 'light', 1280);
});

test('as rolagens e a descrição da magia passam no axe no tema escuro, no celular', { tag: ['@a11y', '@MR-004'] }, async ({ browser }) => {
  await scanEditorRolls(browser, 'dark', 390);
});

/**
 * "Conteúdo da mesa" (MR-025, RN-23; E10-01): the master's list and editors (a spell, a race, a background), the question to
 * archive, a refusal on its field; the same list on a phone with the sheet that asks to archive; and what a player reads. The
 * entries come through the API, with one archived so its state shows.
 */
/** The feature editor with an Aura de Proteção (SRD: the Charisma modifier, at least +1, on saving throws): the block as the feature has it, before any change. */
async function openFeatureAura(m: Page, campaignId: string): Promise<void> {
  await open(m, `/campaigns/${campaignId}/content/new/classfeature`);
  await m.getByLabel('Classe', { exact: true }).selectOption({ label: 'Paladino' });
  await m.getByLabel('Nível na classe (1 a 20)').fill('6');
  await m.getByLabel('Nome da característica').fill('Aura de Proteção');
  await m.getByLabel('Efeito', { exact: true }).selectOption({ label: 'Aura' });
  await expect(m.getByText('Vale em todo combate, enquanto quem leva a aura estiver de pé e consciente.')).toBeVisible();
}

/** A bonus on saving throws only, taken from the bearer's Charisma. */
async function addAbilityBonus(m: Page): Promise<void> {
  await m.getByRole('button', { name: 'Adicionar o que muda' }).click();
  await m.getByLabel('Tipo', { exact: true }).selectOption({ label: 'Bônus nas jogadas' });
  await m.locator('app-spell-effect label', { hasText: 'De uma habilidade' }).click();
  await expect(m.getByLabel('Habilidade de quem leva a aura')).toHaveValue('cha');
  await m.locator('app-spell-effect app-check-group label', { hasText: 'Ataque' }).click();
  await expect(m.getByText('Modificador de CAR (mín. +1) em resistências', { exact: true })).toBeVisible();
}

/** Saves the viewport of the feature aura row as `579-aura-feature-<width>-<scheme>.png` when `E2E_SHOTS_DIR` names a folder. */
async function shootAura(page: Page, width: number, scheme: string): Promise<void> {
  const dir = process.env.E2E_SHOTS_DIR;
  if (!dir) {
    return;
  }
  await page.getByLabel('Habilidade de quem leva a aura').scrollIntoViewIfNeeded();
  await page.screenshot({ path: `${dir}/579-aura-feature-${width}-${scheme}.png` });
}

/** The segments of each group of the effect block are equal in width (±1 px), and no word of a label breaks across lines. */
async function expectEqualSegments(page: Page): Promise<void> {
  const groups = await page.locator('app-spell-effect app-segmented').evaluateAll((hosts) =>
    hosts.map((h) => {
      const items = Array.from(h.querySelectorAll<HTMLElement>('.seg__item'));
      return {
        label: h.querySelector('.seg')?.getAttribute('aria-label') ?? '',
        widths: items.map((i) => i.getBoundingClientRect().width),
        broken: items.flatMap((i) => {
          const out: string[] = [];
          const walker = document.createTreeWalker(i, NodeFilter.SHOW_TEXT);
          for (let n = walker.nextNode(); n; n = walker.nextNode()) {
            for (const m of (n.textContent ?? '').matchAll(/\S+/g)) {
              const r = document.createRange();
              r.setStart(n, m.index ?? 0);
              r.setEnd(n, (m.index ?? 0) + m[0].length);
              if (r.getClientRects().length > 1) {
                out.push(m[0]);
              }
            }
          }
          return out;
        }),
      };
    }),
  );
  for (const g of groups) {
    expect.soft(Math.max(...g.widths) - Math.min(...g.widths), `${g.label}: the segments are equal in width (${g.widths.map(Math.round).join(', ')})`).toBeLessThanOrEqual(1);
    expect.soft(g.broken, `${g.label}: no word of a label breaks`).toEqual([]);
  }
}

/** The 2x crop of the roll mode's three segments, as `579-aura-feature-segmentos-390-<scheme>.png`, when `E2E_SHOTS_DIR` names a folder. */
async function shootSegments(page: Page, scheme: string): Promise<void> {
  const dir = process.env.E2E_SHOTS_DIR;
  if (!dir) {
    return;
  }
  await page.locator('app-spell-effect app-segmented', { hasText: 'De uma habilidade' }).screenshot({ path: `${dir}/579-aura-feature-segmentos-390-${scheme}.png` });
}

async function scanTableContent(browser: Browser, colorScheme: 'light' | 'dark', width: number): Promise<void> {
  test.setTimeout(180_000);
  const mContext = await browser.newContext({ storageState: authStatePath('Mestre Teste'), colorScheme, viewport: { width, height: 900 } });
  const pContext = await browser.newContext({ storageState: authStatePath('Jogador Teste'), colorScheme, viewport: { width, height: 900 } });
  try {
    const m = await mContext.newPage();
    const p = await pContext.newPage();
    await Promise.all([m.goto('/'), p.goto('/')]);
    const campaignId = await campaignWithEmptyPlayer(m, p, `Acessibilidade conteúdo ${Date.now()}`);
    const where = `(${colorScheme}, ${width}px)`;
    const spell = await createEntryRPC(m, campaignId, 'tableSpell', spellBody('Lâmina de Nanquim'));
    await createEntryRPC(m, campaignId, 'tableSpell', spellBody('Sopro de Nanquim', {
      range: { kind: 'SPELL_RANGE_KIND_SELF' },
      target: { kind: 'TABLE_SPELL_TARGET_KIND_AREA', shape: 'TABLE_AREA_SHAPE_CONE', sizeFt: 15 },
      attack: '',
      save: { ability: 'ABILITY_DEXTERITY', onSuccess: 'SPELL_SAVE_SUCCESS_HALF' },
      damage: [{ damageTypeKey: 'damage-type:necrotic', dice: '3d6', perSlotLevel: '1d6' }],
    }));
    const archived = await createEntryRPC(m, campaignId, 'tableSpell', spellBody('Rascunho de Tinta'));
    const race = await createEntryRPC(m, campaignId, 'tableRace', raceBody());
    const background = await createEntryRPC(m, campaignId, 'tableBackground', {
      namePt: 'Cartógrafo do Vale',
      skills: ['skill:investigation', 'skill:survival'],
      tools: ['proficiency:thieves-tools'],
      equipmentPt: 'Um estojo de mapas, tinta e 10 PO',
      feature: { namePt: 'Mapas na memória', descPt: ['Você lembra o desenho de qualquer lugar que já mapeou.'], effects: [{ type: 'note', textPt: 'Lembra qualquer lugar mapeado.' }] },
    });
    await archiveEntryRPC(m, campaignId, archived);

    await open(m, `/campaigns/${campaignId}/content?kind=spells`);
    await expectScreenPasses(m, `Conteúdo da mesa, as magias ${where}`);
    // On a phone the button of the players' options takes the full width of the page content (580-15).
    if (width < 768) {
      const [button, title] = await m.evaluate(() => [
        document.querySelector('a.head__action')!.getBoundingClientRect().width,
        document.querySelector('h1.mr-page-title')!.getBoundingClientRect().width,
      ]);
      expect(button, `"Opções para os jogadores" com a largura toda ${where}`).toBeGreaterThanOrEqual(title - 1);
    }
    if (width >= 768) {
      await open(m, `/campaigns/${campaignId}/content`);
      await expectScreenPasses(m, `Conteúdo da mesa, a lista inicial ${where}`);
      await open(m, entryRoute(campaignId, spell));
      await expect(m.getByLabel('Nome', { exact: true })).toHaveValue('Lâmina de Nanquim');
      await expectScreenPasses(m, `Editor de magia ${where}`);
      await open(m, entryRoute(campaignId, race));
      await expect(m.getByLabel('Nome', { exact: true })).toHaveValue('Corujeiro');
      await expectScreenPasses(m, `Editor de raça ${where}`);
      await m.getByRole('button', { name: 'Mais opções' }).first().click();
      await expect(m.getByRole('button', { name: 'Menos opções' }).first()).toBeVisible();
      await expectScreenPasses(m, `Editor de raça, "Mais opções" aberto ${where}`);
      await m.getByRole('button', { name: 'Arquivar', exact: true }).click();
      await expect(m.getByRole('region', { name: 'Arquivar Corujeiro?' })).toBeVisible();
      await expectScreenPasses(m, `Arquivar a raça, a pergunta no lugar ${where}`);
      await m.getByRole('button', { name: 'Arquivar Corujeiro' }).click();
      await expect(m.getByText('A raça Corujeiro está arquivada.')).toBeVisible();
      await expectScreenPasses(m, `A raça arquivada, com "Desarquivar" ${where}`);
      // It comes back at once, so the player's screens below still have it.
      await m.getByRole('button', { name: 'Desarquivar' }).click();
      await expect(m.getByText('A raça Corujeiro está arquivada.')).toHaveCount(0);
      await open(m, `/campaigns/${campaignId}/content/new/subrace`);
      await expectScreenPasses(m, `Editor de sub-raça, a raça a escolher ${where}`);
      await open(m, entryRoute(campaignId, background));
      await expect(m.getByLabel('Nome', { exact: true })).toHaveValue('Cartógrafo do Vale');
      await expectScreenPasses(m, `Editor de antecedente ${where}`);
      const weapon = await createEntryRPC(m, campaignId, 'tableWeapon', {
        namePt: 'Boleadeira de Vale',
        category: 'WEAPON_CATEGORY_SIMPLE',
        damage: '1d4',
        damageType: 'damage-type:bludgeoning',
        properties: ['weapon-property:thrown'],
        normalRangeFt: 20,
        longRangeFt: 60,
        weightOz: 32,
        priceCp: 500,
      });
      await open(m, `/campaigns/${campaignId}/content?kind=weapons`);
      await expectScreenPasses(m, `Conteúdo da mesa, as armas ${where}`);
      // The header wraps and the kinds strip scrolls inside its card: the page never scrolls sideways (#580, 580-12).
      expect(await m.evaluate(() => document.documentElement.scrollWidth - window.innerWidth), `a lista de armas sem rolagem lateral ${where}`).toBeLessThanOrEqual(0);
      expect(await m.evaluate(() => document.querySelector('h1.mr-page-title')!.getBoundingClientRect().width), `o título da lista com largura ${where}`).toBeGreaterThan(200);
      await open(m, entryRoute(campaignId, weapon));
      await expect(m.getByLabel('Nome da arma', { exact: true })).toHaveValue('Boleadeira de Vale');
      await expectScreenPasses(m, `Editor de arma ${where}`);
      await open(m, `/campaigns/${campaignId}/content/new/weapon`);
      await expectScreenPasses(m, `Editor de arma, nova ${where}`);
      await open(m, `/campaigns/${campaignId}/content/new/option`);
      await expectScreenPasses(m, `Editor de opção, o conjunto a escolher ${where}`);
      const option = await createEntryRPC(m, campaignId, 'tableOption', {
        namePt: 'Olhar do Corvo',
        descPt: ['Você enxerga o que o corvo vê.'],
        set: 'invocation',
        prerequisite: { classLevel: { classKey: 'class:warlock', level: 5 }, requiresPact: 'feature:pact-of-the-tome' },
        effects: [{ type: 'note', textPt: 'Enxerga pelos olhos de um corvo.' }],
      });
      await open(m, entryRoute(campaignId, option));
      await expect(m.getByLabel('Nome da opção')).toHaveValue('Olhar do Corvo');
      await expectScreenPasses(m, `Editor de opção ${where}`);
      await open(m, `/campaigns/${campaignId}/content/new/classfeature`);
      await expectScreenPasses(m, `Editor de característica de classe, a classe a escolher ${where}`);
      const classFeature = await createEntryRPC(m, campaignId, 'tableClassFeature', {
        namePt: 'Rastro do Corvo',
        descPt: ['Você segue o rastro de um corvo.'],
        classKey: 'class:ranger',
        level: 1,
        replacesFeatureKey: 'feature:favored-enemy-1-type',
        effects: [{ type: 'note', textPt: 'Segue o rastro de um corvo.' }],
      });
      await open(m, entryRoute(campaignId, classFeature));
      await expect(m.getByLabel('Nome da característica')).toHaveValue('Rastro do Corvo');
      await expectScreenPasses(m, `Editor de característica de classe ${where}`);
      // A trait with a pool that comes back on initiative, an action that spends 1 to 3 of it to heal, and a long-rest hook.
      const costs = await createEntryRPC(m, campaignId, 'tableRace', costsRaceBody());
      await open(m, entryRoute(campaignId, costs));
      await expect(m.getByLabel('Nome', { exact: true })).toHaveValue('Brasa de Teste');
      await expect(m.getByLabel('Custo máximo (o jogador escolhe)')).toHaveValue('3');
      await expectScreenPasses(m, `Editor de raça, a ação com custo e cura, o recurso que volta na iniciativa e o gatilho ${where}`);
      // A refusal at the field: the most the player may spend is below the cost.
      await m.getByLabel('Custo máximo (o jogador escolhe)').fill('0');
      await m.getByRole('button', { name: 'Salvar raça' }).click();
      await expect(m.getByLabel('Custo máximo (o jogador escolhe)')).toHaveAttribute('aria-invalid', 'true');
      await expectScreenPasses(m, `Editor de raça, a recusa no custo máximo ${where}`);
      await open(m, `/campaigns/${campaignId}/content/new/spell`);
      await m.getByLabel('Nome', { exact: true }).fill('Lâmina de Nanquim');
      await m.getByLabel('Distância').fill('18');
      await m.getByRole('button', { name: 'Salvar magia' }).click();
      await expect(m.getByText('Já existe uma magia da mesa com este nome. Escolha outro.')).toBeVisible();
      await expectScreenPasses(m, `Editor de magia, a recusa no campo ${where}`);
      // Another tab saves first: the stale alert, with "Recarregar".
      await open(m, entryRoute(campaignId, spell));
      await expect(m.getByLabel('Nome', { exact: true })).toHaveValue('Lâmina de Nanquim');
      await updateEntryRPC(m, campaignId, spell, 'tableSpell', spellBody('Lâmina de Nanquim', { descPt: ['Outro texto.'] }));
      await m.getByRole('button', { name: 'Salvar magia' }).click();
      await expect(m.getByRole('alert').filter({ hasText: 'Esta entrada mudou enquanto você editava.' })).toBeVisible();
      await expectScreenPasses(m, `Editor de magia, a entrada mudou enquanto se editava ${where}`);
      // A creature of the table (#578): the base to pick first, the numbers with their formulas, a trait and an attack open, the damage lines
      // (a resistance, a vulnerability with "Vale contra" off, an immunity) and the refusal of a line with no damage type.
      await open(m, `/campaigns/${campaignId}/content/new/creature`);
      await expect(m.getByLabel('Criatura do SRD que serve de base')).toBeVisible();
      await expectScreenPasses(m, `Editor de criatura, a base a escolher ${where}`);
      const wolf = await createEntryRPC(m, campaignId, 'tableCreature', creatureBody('Lobo do Vale', { hitPoints: 30, armorClass: 14, damageBonus: 2 }));
      await open(m, entryRoute(campaignId, wolf));
      await expect(m.getByLabel('Nome', { exact: true })).toHaveValue('Lobo do Vale');
      await expect(m.getByLabel('Pontos de vida, valor fixo')).toHaveValue('30');
      await expectScreenPasses(m, `Editor de criatura, os números, o traço e o ataque ${where}`);
      await m.getByRole('button', { name: /^Faro do Vale/ }).click();
      await m.getByRole('button', { name: /^Mordida Sombria/ }).click();
      await expect(m.getByLabel('Texto do traço')).toBeVisible();
      await expect(m.getByLabel('Nome do ataque')).toBeVisible();
      await expectScreenPasses(m, `Editor de criatura, o traço e o ataque abertos ${where}`);
      // The feature that summons (#578): the switch off, then on with the creatures and the resource it spends; a spell with "Invocar".
      await open(m, `/campaigns/${campaignId}/content/new/classfeature`);
      await m.getByLabel('Classe', { exact: true }).selectOption({ label: 'Druida' });
      await m.getByLabel('Nível na classe (1 a 20)').fill('1');
      await m.getByLabel('Nome da característica').fill('Companheiro do Vale');
      await m.getByLabel('Efeito', { exact: true }).selectOption({ label: 'Recurso' });
      await m.getByLabel('Nome do recurso').fill('chamados');
      await m.getByLabel('Usos (máximo)').fill('2');
      await m.getByLabel('Volta em').selectOption({ label: 'Descanso longo' });
      await expectScreenPasses(m, `Característica de classe, a invocação desligada ${where}`);
      await m.getByRole('switch', { name: 'Invoca criaturas' }).click();
      await m.getByRole('combobox', { name: 'Criaturas' }).fill('Lobo do Vale');
      await m.getByRole('option').filter({ has: m.locator('.pick__pt', { hasText: /^Lobo do Vale$/ }) }).click();
      await m.getByLabel('Quantas vêm').fill('1');
      await expect(m.getByLabel('Gasta 1 uso de')).toBeVisible();
      await expectCardsHoldTheirText(m);
      await expectScreenPasses(m, `Característica de classe, a invocação ligada ${where}`);
      await m.getByRole('button', { name: 'Salvar característica' }).click();
      await expect(m.getByText('A característica de classe Companheiro do Vale foi salva.')).toBeVisible();
      await expectScreenPasses(m, `Característica de classe, depois de salvar a invocação ${where}`);
      await open(m, `/campaigns/${campaignId}/content/new/spell`);
      await m.getByLabel('Nome', { exact: true }).fill('Chamado do Vale');
      await m.locator('[aria-label="Mecânica"] label', { hasText: 'Invocar' }).click();
      await expect(m.getByText('Sem recurso, tempo nem duração: a magia tem os seus.')).toBeVisible();
      await expectCardsHoldTheirText(m);
      await expectScreenPasses(m, `Editor de magia, Invocar ${where}`);
      // The effect a spell leaves (#579, boards 579-01, 579-02 and 579-04): off on a spell that does not last, on and empty, a change of each
      // shape, the aura, and the refusals that land on the row that wrote them.
      await open(m, `/campaigns/${campaignId}/content/new/spell`);
      await m.getByLabel('Nome', { exact: true }).fill('Bênção da Mesa');
      await expect(m.getByRole('switch', { name: 'Deixa um efeito nos alvos' })).toBeDisabled();
      await expectScreenPasses(m, `Editor de magia, o efeito desligado numa magia instantânea ${where}`);
      await m.getByLabel('Duração', { exact: true }).selectOption({ label: 'Até ser dissipada' });
      await m.getByRole('switch', { name: 'Deixa um efeito nos alvos' }).click();
      await expect(m.getByText('Ponha ao menos uma condição ou uma mudança. Um efeito vazio não é salvo.')).toBeVisible();
      await expectScreenPasses(m, `Editor de magia, o efeito ligado e vazio ${where}`);
      await m.getByRole('button', { name: 'Adicionar o que muda' }).click();
      await m.getByLabel('Tipo', { exact: true }).selectOption({ label: 'Bônus nas jogadas' });
      await m.locator('app-spell-effect label', { hasText: 'Um dado' }).click();
      await expect(m.getByText('+1d4 em ataques e resistências', { exact: true })).toBeVisible();
      await expectCardsHoldTheirText(m);
      await expectScreenPasses(m, `Editor de magia, o efeito com um dado nas jogadas ${where}`);
      await m.getByRole('button', { name: 'Adicionar o que muda' }).click();
      await m.getByLabel('Tipo', { exact: true }).last().selectOption({ label: 'Vantagem ou desvantagem' });
      await expectScreenPasses(m, `Editor de magia, o efeito com vantagem ${where}`);
      await m.getByRole('button', { name: 'Adicionar o que muda' }).click();
      await m.getByLabel('Tipo', { exact: true }).last().selectOption({ label: 'PV temporários' });
      await m.getByLabel('Quantos', { exact: true }).fill('1500');
      await m.getByRole('button', { name: 'Salvar magia' }).click();
      await expect(m.getByLabel('Quantos', { exact: true })).toHaveAttribute('aria-invalid', 'true');
      await expectScreenPasses(m, `Editor de magia, a recusa de um número fora da faixa ${where}`);
      await m.locator('app-spell-effect label', { hasText: 'Só o dono do alvo e você' }).click();
      await expectScreenPasses(m, `Editor de magia, o efeito só para o dono ${where}`);
      await m.locator('app-segmented label', { hasText: 'Só quem conjura' }).first().click();
      await m.getByRole('switch', { name: 'Em volta de quem conjura (aura)' }).click();
      await expect(m.getByLabel('Até onde alcança')).toHaveValue('9');
      await expectCardsHoldTheirText(m);
      await expectScreenPasses(m, `Editor de magia, a aura ${where}`);
      // The two blocks that write one effect, "Deixa um efeito nos alvos" (#579) and "Efeito no próximo golpe" (#577), on at once: the seam between them.
      await m.getByRole('switch', { name: 'Efeito no próximo golpe' }).click();
      await expect(m.getByRole('switch', { name: 'Efeito no próximo golpe' })).toHaveAttribute('aria-checked', 'true');
      await expectCardsHoldTheirText(m);
      await expectScreenPasses(m, `Editor de magia, os dois blocos de efeito ligados juntos ${where}`);
      // A feature's aura (#579 slice 3): the block with no switch, the bonus taken from an ability, and the refusal of a least out of range.
      await openFeatureAura(m, campaignId);
      await expectScreenPasses(m, `Característica de classe, a aura sem mudança ${where}`);
      await addAbilityBonus(m);
      await expectCardsHoldTheirText(m);
      await expectEqualSegments(m);
      await expectScreenPasses(m, `Característica de classe, a aura com o bônus de uma habilidade ${where}`);
      await shootAura(m, width, colorScheme);
      await m.getByLabel('No mínimo').fill('9');
      await m.getByRole('button', { name: 'Salvar característica' }).click();
      await expect(m.getByLabel('No mínimo')).toHaveAttribute('aria-invalid', 'true');
      await expectScreenPasses(m, `Característica de classe, a recusa do mínimo da aura ${where}`);
      const undead = await createEntryRPC(m, campaignId, 'tableCreature', damageCreatureBody());
      await open(m, entryRoute(campaignId, undead));
      await expect(m.getByLabel('Nome', { exact: true })).toHaveValue('Defunto do Vale');
      await expect(m.getByRole('combobox', { name: 'Vale contra da linha 2', exact: true })).toHaveAttribute('aria-disabled', 'true');
      await expectScreenPasses(m, `Editor de criatura, as linhas de dano ${where}`);
      await m.getByRole('button', { name: 'Adicionar linha' }).click();
      await m.getByRole('button', { name: 'Salvar criatura' }).click();
      await expect(m.getByRole('combobox', { name: 'Tipos de dano da linha 4', exact: true })).toHaveAttribute('aria-invalid', 'true');
      await expect(m.getByText('Escolha ao menos um tipo de dano.')).toBeVisible();
      await expectScreenPasses(m, `Editor de criatura, a recusa numa linha de dano ${where}`);
    } else {
      await m.getByRole('button', { name: 'Ações de Lâmina de Nanquim' }).click();
      await m.getByRole('menuitem', { name: 'Arquivar' }).click();
      await expect(m.getByRole('heading', { name: 'Arquivar Lâmina de Nanquim?' })).toBeVisible();
      await expectScreenPasses(m, `Arquivar, a folha de baixo ${where}`);
      await m.getByRole('button', { name: 'Voltar', exact: true }).click();
      await open(m, entryRoute(campaignId, race));
      await expectScreenPasses(m, `Raça lida pelo mestre no celular ${where}`);
      // The creature on a phone: the board with its damage lines, and the card of traits and attacks.
      const undead = await createEntryRPC(m, campaignId, 'tableCreature', damageCreatureBody());
      await open(m, entryRoute(campaignId, undead));
      await expect(m.getByText('Só você muda estas linhas. Quem tem a criatura as lê na ficha dela.')).toBeVisible();
      await expect(m.getByText('Cheiro de cripta')).toBeVisible();
      await expectScreenPasses(m, `Criatura lida pelo mestre no celular ${where}`);
    }

    await open(p, `/campaigns/${campaignId}/content`);
    await expect(p.getByText('Da mesa').first()).toBeVisible();
    await expectScreenPasses(p, `Conteúdo da mesa, visto por um jogador ${where}`);
    await open(p, entryRoute(campaignId, race));
    await expect(p.getByText('Olhos de caçador.')).toBeVisible();
    await expectScreenPasses(p, `Raça, vista por um jogador ${where}`);
    await open(p, entryRoute(campaignId, spell));
    await expectScreenPasses(p, `Magia, vista por um jogador ${where}`);
    await open(p, entryRoute(campaignId, background));
    await expect(p.getByText('Ferramentas de ladrão')).toBeVisible();
    await expectScreenPasses(p, `Antecedente, visto por um jogador ${where}`);
  } finally {
    await Promise.all([mContext.close(), pContext.close()]);
  }
}

test('o conteúdo da mesa passa no axe e nas conferências de layout no tema claro, no desktop', { tag: ['@a11y', '@MR-025', '@RN-23'] }, async ({ browser }) => {
  await scanTableContent(browser, 'light', 1280);
});

test('o conteúdo da mesa passa no axe e nas conferências de layout no tema claro, no tablet de 768', { tag: ['@a11y', '@MR-025', '@RN-23'] }, async ({ browser }) => {
  await scanTableContent(browser, 'light', 768);
});

test('o conteúdo da mesa passa no axe e nas conferências de layout no tema escuro, no desktop de 1024', { tag: ['@a11y', '@MR-025'] }, async ({ browser }) => {
  await scanTableContent(browser, 'dark', 1024);
});

// The feature aura block on a phone (#579 slice 3). The editor is not offered below 768, so only the script's own phone query is forced off:
// the block's CSS still runs at 390, which is what this looks at. Three equal segments and two fields that stack when they do not fit.
for (const scheme of ['light', 'dark'] as const) {
  test(`o bloco da aura de uma característica passa no axe e nas conferências de layout, no celular, no tema ${scheme === 'light' ? 'claro' : 'escuro'}`, { tag: ['@a11y', '@MR-025', '@RN-23'] }, async ({ browser }) => {
    test.setTimeout(180_000);
    const mContext = await browser.newContext({ storageState: authStatePath('Mestre Teste'), colorScheme: scheme, viewport: { width: 390, height: 900 }, deviceScaleFactor: 2 });
    const pContext = await browser.newContext({ storageState: authStatePath('Jogador Teste') });
    try {
      const m = await mContext.newPage();
      const p = await pContext.newPage();
      await mContext.addInitScript(() => {
        const real = window.matchMedia.bind(window);
        window.matchMedia = (q: string) => real(q === '(max-width: 767.98px)' ? 'not all' : q);
      });
      await Promise.all([m.goto('/'), p.goto('/')]);
      const campaignId = await campaignWithEmptyPlayer(m, p, `Aura no celular ${Date.now()}`);
      await openFeatureAura(m, campaignId);
      await addAbilityBonus(m);
      await expectCardsHoldTheirText(m);
      await expectEqualSegments(m);
      await expectScreenPasses(m, `Característica de classe, a aura com o bônus de uma habilidade (${scheme}, 390px)`);
      await shootAura(m, 390, scheme);
      await shootSegments(m, scheme);
    } finally {
      await Promise.all([mContext.close(), pContext.close()]);
    }
  });
}

test('o conteúdo da mesa passa no axe e nas conferências de layout no tema escuro, no celular', { tag: ['@a11y', '@MR-025', '@RN-23'] }, async ({ browser }) => {
  await scanTableContent(browser, 'dark', 390);
});

test('o conteúdo da mesa passa no axe e nas conferências de layout no tema claro, no celular de 320', { tag: ['@a11y', '@MR-025'] }, async ({ browser }) => {
  await scanTableContent(browser, 'light', 320);
});

/** "Como funciona" shares the row of the switch's title (it is not stranded alone on a line of its own), whatever the width. */
async function expectHeadNotStranded(block: Locator, where: string): Promise<void> {
  const title = await boxOf(block.getByRole('switch', { name: 'Efeito no próximo golpe' }));
  const button = await boxOf(block.getByRole('button', { name: 'Como funciona' }));
  expect.soft(Math.abs(button.y + button.height / 2 - (title.y + title.height / 2)), `"Como funciona" na linha do título ${where}`).toBeLessThan(6);
}

/**
 * The next-hit block and the audience card hold at a narrow width (#577): the four "Quando vale" cards, the audience cards and
 * "Como funciona" stay inside the viewport, none is cut by its container, the page does not scroll sideways, and each is a hit area
 * of at least 44 px (the card is a label, so its whole box is the target).
 */
async function expectNextHitTouchable(page: Page, where: string): Promise<void> {
  const block = page.locator('app-hit-effect-block');
  const targets = [
    ...(await block.locator('.when .card').all()),
    ...(await page.locator('app-hit-audience app-radio-cards .card').all()),
    block.getByRole('button', { name: 'Como funciona' }),
  ];
  expect(targets.length, `os cartões e o botão do efeito ${where}`).toBeGreaterThanOrEqual(5);
  const view = await page.evaluate(() => ({ width: document.documentElement.clientWidth, scroll: document.documentElement.scrollWidth }));
  expect.soft(view.scroll, `a página não rola de lado ${where}`).toBeLessThanOrEqual(view.width);
  for (const target of targets) {
    const box = await boxOf(target);
    const label = (await target.textContent())?.trim().replace(/\s+/g, ' ').slice(0, 40);
    expect.soft(box.height, `"${label}" tem pelo menos 44 px de altura ${where}`).toBeGreaterThanOrEqual(44);
    expect.soft(box.x, `"${label}" não passa da borda esquerda ${where}`).toBeGreaterThanOrEqual(-0.5);
    expect.soft(box.x + box.width, `"${label}" não passa da borda direita ${where}`).toBeLessThanOrEqual(view.width + 0.5);
  }
  const cut = await page.locator('app-hit-effect-block .when .card, app-hit-audience .card').evaluateAll((cards) =>
    cards.filter((c) => c.scrollWidth > c.clientWidth + 1 || c.scrollHeight > c.clientHeight + 1).map((c) => c.textContent?.trim().replace(/\s+/g, ' ')),
  );
  expect.soft(cut, `cartões cujo conteúdo é cortado ${where}`).toEqual([]);
}

/** From 1100 px the audience card sits under the preview card with the gap the cards of the side column have, no less (#577). */
async function expectAudienceGap(page: Page, where: string): Promise<void> {
  // Scrolled into the form, the sticky column stays inside the window: what does not fit scrolls in it, no card is cut off.
  await page.evaluate(() => window.scrollTo(0, 400));
  const side = await boxOf(page.locator('.editor__side'));
  const innerHeight = await page.evaluate(() => window.innerHeight);
  expect.soft(side.y + side.height, `a coluna do lado cabe na janela ao rolar ${where}`).toBeLessThanOrEqual(innerHeight + 0.5);
  await page.evaluate(() => window.scrollTo(0, 0));
  const preview = await boxOf(page.locator('.editor__side .preview'));
  const audience = await boxOf(page.locator('app-hit-audience .panel'));
  expect.soft(audience.y - (preview.y + preview.height), `"Quem vê o efeito" não encosta no cartão de cima ${where}`).toBeGreaterThanOrEqual(15);
  const next = page.locator('app-players-switch .panel');
  if (await next.count()) {
    const below = await boxOf(next);
    const gapAbove = audience.y - (preview.y + preview.height);
    const gapBelow = below.y - (audience.y + audience.height);
    expect.soft(Math.abs(gapAbove - gapBelow), `o espaço acima e abaixo de "Quem vê o efeito" é o mesmo ${where}`).toBeLessThanOrEqual(1);
  }
}

/**
 * "Efeito no próximo golpe" of a table spell (#577): the editor's block with each of the four triggers picked, the marked target's card
 * locked (a spell of the caster alone), the switch off with the reason of a spell that does not last, a refusal and a missing cap at
 * their fields, "Como funciona" open, and what a player reads of the spell. The editor is judged from 768 px up (a phone only reads).
 */
async function scanNextHit(browser: Browser, colorScheme: 'light' | 'dark', width: number): Promise<void> {
  test.setTimeout(180_000);
  const mContext = await browser.newContext({ storageState: authStatePath('Mestre Teste'), colorScheme, viewport: { width, height: 900 } });
  const pContext = await browser.newContext({ storageState: authStatePath('Jogador Teste'), colorScheme, viewport: { width, height: 900 } });
  try {
    const m = await mContext.newPage();
    const p = await pContext.newPage();
    await Promise.all([m.goto('/'), p.goto('/')]);
    const campaignId = await campaignWithEmptyPlayer(m, p, `Acessibilidade próximo golpe ${Date.now()}`);
    const where = `(${colorScheme}, ${width}px)`;
    const editorOn = width >= 390;
    if (editorOn && width < 768) {
      // The editor is not offered under 768 (the master reads there); only the script's own phone query is forced off, so the
      // CSS that runs at this width is the one judged, as the feature aura block's check does.
      await mContext.addInitScript(() => {
        const real = window.matchMedia.bind(window);
        window.matchMedia = (q: string) => real(q === '(max-width: 767.98px)' ? 'not all' : q);
      });
    }
    const fist = await createEntryRPC(m, campaignId, 'tableSpell', hitSpellBody('Geada no Punho'));
    const mark = await createEntryRPC(m, campaignId, 'tableSpell', hitSpellBody('Marca do Caçador', { trigger: 'TABLE_HIT_TRIGGER_MARKED_TARGET', save: '', onFailConditions: [], conditionDuration: '' }, { target: { kind: 'TABLE_SPELL_TARGET_KIND_CREATURE' }, range: { kind: 'SPELL_RANGE_KIND_RANGED', distanceFt: 60 } }));

    const twinMod = { save: '', onFailConditions: [], conditionDuration: '', damageType: 'damage-type:radiant', die: 6, dice: 1, maxDice: 6 };
    const twin = await createEntryRPC(m, campaignId, 'tableSpell', hitSpellBody('Chama Gêmea', twinMod, { effect: { visibility: 'TABLE_EFFECT_AUDIENCE_OWNER', conditions: ['condition:blinded'], modifiers: [hitModifier(twinMod)] } }));

    if (editorOn) {
      await open(m, entryRoute(campaignId, fist));
      await expect(m.getByLabel('Nome', { exact: true })).toHaveValue('Geada no Punho');
      const block = m.locator('app-hit-effect-block');
      await expect(block.getByRole('switch', { name: 'Efeito no próximo golpe' })).toHaveAttribute('aria-checked', 'true');
      await expect(m.locator('app-hit-audience').getByRole('heading', { name: 'Quem vê o efeito' })).toBeVisible();
      await expectScreenPasses(m, `Editor de magia, o efeito no próximo golpe ligado, o alvo marcado travado ${where}`);
      if (width >= 768) {
        await expectHeadNotStranded(block, where);
      }
      await expectNextHitTouchable(m, where);
      if (width >= 1100) {
        await expectAudienceGap(m, where);
      }
      for (const card of ['Próximo golpe com arma', 'Cada golpe enquanto durar', 'Próximo golpe corpo a corpo']) {
        await pickRadio(block, card);
        await expect(block.getByRole('radio', { name: new RegExp(`^${card}`) })).toBeChecked();
        await expectScreenPasses(m, `Editor de magia, o gatilho "${card}" ${where}`);
      }
      const audience = m.locator('app-hit-audience');
      await pickRadio(audience, 'Todos na mesa');
      await expect(audience.getByRole('radio', { name: /^Todos na mesa/ })).toBeChecked();
      await expect(audience.getByLabel('O que os outros jogadores leem')).toBeVisible();
      await expectNextHitTouchable(m, `${where}, com a escolha "Todos na mesa"`);
      await expectScreenPasses(m, `Editor de magia, a escolha de quem vê o efeito ${where}`);
      await block.getByLabel('No máximo').fill('');
      await expect(block.getByText('Sem limite')).toBeVisible();
      await expectScreenPasses(m, `Editor de magia, o limite de dados vazio ("Sem limite") ${where}`);
      await block.getByRole('button', { name: 'Como funciona' }).click();
      await expect(block.getByRole('button', { name: 'Como funciona' })).toHaveAttribute('aria-expanded', 'true');
      await expectNextHitTouchable(m, `${where}, com "Como funciona" aberto`);
      await expectScreenPasses(m, `Editor de magia, "Como funciona" aberto ${where}`);

      await open(m, entryRoute(campaignId, mark));
      await expect(m.getByLabel('Nome', { exact: true })).toHaveValue('Marca do Caçador');
      await expect(block.getByRole('radio', { name: /^Cada golpe no alvo marcado/ })).toBeChecked();
      await expectScreenPasses(m, `Editor de magia, o gatilho "Cada golpe no alvo marcado" ${where}`);
      if (width >= 768) {
        await expectHeadNotStranded(block, where);
      }
      await block.locator('app-check-row', { hasText: 'Vale também em ataque de magia' }).click();
      await expect(block.getByRole('checkbox', { name: /^Vale também em ataque de magia/ })).toBeChecked();
      await expect(m.getByRole('complementary', { name: 'Como os jogadores veem' })).toContainText('Em cada golpe com arma ou ataque de magia no alvo marcado:');
      const damageType = block.getByLabel('Tipo de dano');
      await damageType.selectOption({ value: '' });
      await expect(damageType).toHaveValue('');
      await expect(damageType.locator('option', { hasText: 'O do ataque' })).toHaveCount(1);
      await expectNextHitTouchable(m, `${where}, com o alvo marcado em ataque de magia`);
      await expectScreenPasses(m, `Editor de magia, o alvo marcado que vale em ataque de magia ${where}`);

      // The two blocks that write one effect, both on: each head sums itself up and one line says the concentration ends both.
      await open(m, entryRoute(campaignId, twin));
      await expect(m.getByLabel('Nome', { exact: true })).toHaveValue('Chama Gêmea');
      await expect(block.getByText('Uma concentração: quando acaba, os dois efeitos acabam juntos.')).toBeVisible();
      // The condition is named in Portuguese in the preview, never by its key.
      const preview = m.locator('.editor__side .preview');
      await expect(preview).toContainText('Nos alvos: Cego');
      await expect(preview).not.toContainText('condition:');
      await expectNextHitTouchable(m, `${where}, com os dois blocos`);
      await expectScreenPasses(m, `Editor de magia, os dois blocos ligados ${where}`);

      // A spell that does not last keeps no effect: the switch is off and says why.
      await open(m, `/campaigns/${campaignId}/content/new/spell`);
      const fresh = m.locator('app-hit-effect-block');
      await expect(fresh.getByRole('switch', { name: 'Efeito no próximo golpe' })).toBeDisabled();
      await expect(fresh.getByText('Uma magia instantânea não guarda efeito para o golpe.')).toBeVisible();
      await expectScreenPasses(m, `Editor de magia, o efeito no próximo golpe que a magia instantânea não guarda ${where}`);

      // Dice at 0, extra dice at 7 and a cap of 30: the form refuses all three at once, each at its field.
      await open(m, entryRoute(campaignId, fist));
      await expect(m.getByLabel('Nome', { exact: true })).toHaveValue('Geada no Punho');
      await block.getByLabel('Dados', { exact: true }).fill('0');
      await block.getByLabel('A mais por nível').fill('7');
      await block.getByLabel('No máximo').fill('30');
      await m.getByRole('button', { name: 'Salvar magia' }).click();
      await expect(block.getByLabel('No máximo')).toHaveAttribute('aria-invalid', 'true');
      await expect(block.getByLabel('Dados', { exact: true })).toHaveAttribute('aria-invalid', 'true');
      await expect(block.getByLabel('A mais por nível')).toHaveAttribute('aria-invalid', 'true');
      await expect(block.getByLabel('Dados', { exact: true }).locator('xpath=ancestor::app-text-field').getByText('De 1 a 10 dados.', { exact: true })).toBeVisible();
      await expectNextHitTouchable(m, `${where}, com as recusas`);
      await expectScreenPasses(m, `Editor de magia, as recusas dos números no campo ${where}`);
    }

    if (width < 768) {
      // What the app really shows a master on a phone: the read and the banner, no editor.
      const real = await browser.newContext({ storageState: authStatePath('Mestre Teste'), colorScheme, viewport: { width, height: 900 } });
      try {
        const r = await real.newPage();
        await open(r, entryRoute(campaignId, fist));
        await expect(r.getByText('Para criar ou editar, abra o conteúdo da mesa no notebook.')).toBeVisible();
        await expect(r.getByRole('heading', { name: 'Efeito no próximo golpe' })).toBeVisible();
        await expect(r.getByRole('button', { name: 'Salvar magia' })).toHaveCount(0);
        await expectScreenPasses(r, `Magia com efeito no próximo golpe, lida pelo mestre no celular ${where}`);
      } finally {
        await real.close();
      }
    }

    await open(p, entryRoute(campaignId, fist));
    await expect(p.getByRole('heading', { name: 'Efeito no próximo golpe' })).toBeVisible();
    await expect(p.getByText('Só quem conjura e você')).toBeVisible();
    expect.soft((await boxOf(p.getByText('Quem vê o efeito'))).height, `"Quem vê o efeito" numa linha só ${where}`).toBeLessThan(26);
    await expect(p.locator('.hit__who dt mat-icon')).toHaveText('visibility_off');
    await expectScreenPasses(p, `Magia com efeito no próximo golpe, vista por um jogador ${where}`);
    await open(p, entryRoute(campaignId, mark));
    await expect(p.getByText('Em quem conjura: cada golpe com arma no alvo marcado, por até 1 minuto.')).toBeVisible();
    await expectScreenPasses(p, `Magia do alvo marcado, vista por um jogador ${where}`);
    // The condition of the effect on the targets is read by its name, never by its key.
    const shown = await createEntryRPC(m, campaignId, 'tableSpell', hitSpellBody('Chama Aberta', twinMod, { effect: { visibility: 'TABLE_EFFECT_AUDIENCE_PUBLIC', playerLabelPt: 'Chama Aberta', conditions: ['condition:blinded'], modifiers: [hitModifier(twinMod)] } }));
    await open(p, entryRoute(campaignId, shown));
    await expect(p.locator('body')).toContainText('Nos alvos: Cego, enquanto durar.');
    await expect(p.locator('.hit__who dt mat-icon')).toHaveText('visibility');
    await expect(p.locator('body')).not.toContainText('condition:');
  } finally {
    await Promise.all([mContext.close(), pContext.close()]);
  }
}

test('o efeito no próximo golpe passa no axe e nas conferências de layout no tema claro, no desktop', { tag: ['@a11y', '@MR-025', '@RN-23'] }, async ({ browser }) => {
  await scanNextHit(browser, 'light', 1280);
});

test('o efeito no próximo golpe passa no axe e nas conferências de layout no tema escuro, no tablet de 768', { tag: ['@a11y', '@MR-025', '@RN-23'] }, async ({ browser }) => {
  await scanNextHit(browser, 'dark', 768);
});

test('o efeito no próximo golpe passa no axe e nas conferências de layout no tema claro, no celular de 390', { tag: ['@a11y', '@MR-025', '@RN-23'] }, async ({ browser }) => {
  await scanNextHit(browser, 'light', 390);
});

test('o efeito no próximo golpe passa no axe e nas conferências de layout no tema claro, no tablet de 768', { tag: ['@a11y', '@MR-025', '@RN-23'] }, async ({ browser }) => {
  await scanNextHit(browser, 'light', 768);
});

test('o efeito no próximo golpe passa no axe e nas conferências de layout no tema escuro, no desktop de 1024', { tag: ['@a11y', '@MR-025', '@RN-23'] }, async ({ browser }) => {
  await scanNextHit(browser, 'dark', 1024);
});

test('o efeito no próximo golpe passa no axe e nas conferências de layout no tema escuro, no celular', { tag: ['@a11y', '@MR-025', '@RN-23'] }, async ({ browser }) => {
  await scanNextHit(browser, 'dark', 390);
});

test('o efeito no próximo golpe passa no axe e nas conferências de layout no tema claro, no celular de 320', { tag: ['@a11y', '@MR-025', '@RN-23'] }, async ({ browser }) => {
  await scanNextHit(browser, 'light', 320);
});

/**
 * The card of the effect waiting for the caster's next weapon hit (#577), at the top of "Ataques" under the economy row: "Clarão na
 * Lâmina" (next hit, with a saving throw, no concentration) alone, then also "Sinal da Presa" (a marked target, concentration, an hour
 * long) with the creature it marks named in its title. The player casts both through the API, as the table does, so the screens are the
 * real ones. Both spells are the table's own, put in Pensantus's list before the sheet is made.
 */
async function scanHitEffectCard(browser: Browser, colorScheme: 'light' | 'dark', width: number): Promise<void> {
  test.setTimeout(300_000);
  const viewport = { width, height: 900 };
  const master = await browser.newContext({ storageState: authStatePath('Mestre Teste'), colorScheme, viewport });
  const player = await browser.newContext({ storageState: authStatePath('Jogador Teste'), colorScheme, viewport });
  const m = await master.newPage();
  const p = await player.newPage();
  const where = `(${colorScheme}, ${width}px)`;
  let campaignId = '';
  try {
    await Promise.all([m.goto('/'), p.goto('/')]);
    // The sheet is filled by `before`, which runs once the campaign exists and before the character is made.
    const sheet: Record<string, unknown> = { ...pensantusCasting };
    const keys: { flare: string; sign: string } = { flare: '', sign: '' };
    const table = await tableForCombat(m, p, `Acessibilidade golpe pendente ${Date.now()}`, true, true, {
      sheet,
      before: async (id, master) => {
        keys.flare = await createEntryRPC(
          master,
          id,
          'tableSpell',
          hitSpellBody(
            'Clarão na Lâmina',
            { trigger: 'TABLE_HIT_TRIGGER_NEXT_HIT', die: 6, dice: 2, perSlotDice: 0, maxDice: 2, damageType: 'damage-type:radiant', save: 'con', onFailConditions: ['condition:blinded'] },
            { concentration: false },
          ),
        );
        keys.sign = await createEntryRPC(
          master,
          id,
          'tableSpell',
          hitSpellBody(
            'Sinal da Presa',
            { trigger: 'TABLE_HIT_TRIGGER_MARKED_TARGET', die: 6, dice: 1, perSlotDice: 0, maxDice: 1, damageType: '', save: '', onFailConditions: [], conditionDuration: '' },
            {
              level: 1,
              castingTime: { unit: 'CASTING_TIME_UNIT_ACTION', amount: 1 },
              duration: { kind: 'SPELL_DURATION_KIND_TIMED', amount: 1, unit: 'SPELL_DURATION_UNIT_HOUR', upTo: true },
              target: { kind: 'TABLE_SPELL_TARGET_KIND_CREATURE' },
              range: { kind: 'SPELL_RANGE_KIND_RANGED', distanceFt: 60 },
              effect: { visibility: 'TABLE_EFFECT_AUDIENCE_PUBLIC', modifiers: [hitModifier({ trigger: 'TABLE_HIT_TRIGGER_MARKED_TARGET', die: 6, dice: 1, perSlotDice: 0, maxDice: 1, damageType: '', save: '', onFailConditions: [], conditionDuration: '' })] },
            },
          ),
        );
        sheet.knownSpellKeys = [...pensantusCasting.knownSpellKeys, keys.flare, keys.sign];
        sheet.preparedSpellKeys = [...pensantusCasting.preparedSpellKeys, keys.flare, keys.sign];
        return pensantus;
      },
    });
    campaignId = table.campaignId;
    const enc = await beginAttackCombatRPC(m, table, { Pensantus: 20, 'Capitão Goblin': 15, 'Goblin 1': 5, 'Goblin 2': 4 });
    const id = (label: string) => enc.combatants.find((c) => c.label === label)!.id;
    const cast = async (spellKey: string, slotLevel: number, targets: object[]) => {
      const res = await callRPC(p, 'meurpg.play.v1.CombatService/CastSpell', {
        campaignId,
        encounterId: enc.id,
        casterId: id('Pensantus'),
        spellKey,
        slot: { level: slotLevel },
        targets,
        idempotencyKey: crypto.randomUUID(),
      });
      expect(res.ok(), await res.text()).toBeTruthy();
    };
    const card = (name: string) => p.getByTestId('hit-effect-card').filter({ has: p.getByRole('heading', { name, exact: false }) });

    await openSessionPage(p, campaignId);
    await cast(keys.flare, 2, []);
    await openActionTab(p, 'Ataques');
    const flare = card('Clarão na Lâmina');
    await expect(flare).toBeVisible();
    await expect(flare).toContainText('No próximo golpe com arma: +2d6 radiante; teste de resistência de Constituição ou fica Cego até o fim do próximo turno dele.');
    await expect(flare.getByText('Concentração')).toHaveCount(0);
    await expectScreenPasses(p, `O efeito que espera o próximo golpe, sem concentração ${where}`);

    // A spell cast with a bonus action leaves no other spell this turn but a cantrip: "Sinal da Presa" is cast on the next turn.
    await combatRPC(m, 'EndTurn', { campaignId, encounterId: enc.id, expectedCombatantId: id('Pensantus'), discardPendingDamage: true });
    await passTurnsToAndWait(m, campaignId, 'Pensantus', p);
    await cast(keys.sign, 1, [{ combatantId: id('Goblin 1') }]);
    const sign = card('Sinal da Presa no Goblin 1');
    await expect(sign).toBeVisible();
    await expect(sign).toContainText('Cada golpe com arma no Goblin 1: +1d6 do tipo da arma.');
    await expect(sign.getByText('Concentração')).toBeVisible();
    await expect(p.getByTestId('hit-effect-card')).toHaveCount(2);
    await expectScreenPasses(p, `O efeito que espera o próximo golpe, o alvo marcado e a concentração ${where}`);

    // "Seus efeitos" of the sheet lists the same sentences.
    // In a combat the player has no rail "Conversa · Ficha" (the combat takes the column): from 768 px the sheet is the block under
    // the scene, and only the phone has "Ficha" in its pinned nav.
    if (width < 768) {
      await openSheetTab(p);
    }
    await expect(p.getByRole('heading', { name: 'Seus efeitos' })).toBeVisible();
    await expectScreenPasses(p, `Seus efeitos com o efeito que espera o golpe ${where}`);
  } finally {
    if (campaignId) {
      await endOpenSessionRPC(m, campaignId);
    }
    await master.close();
    await player.close();
  }
}

for (const [scheme, width] of [['light', 390], ['light', 1280], ['dark', 390], ['dark', 1280]] as const) {
  test(`o efeito que espera o próximo golpe passa no axe e nas conferências de layout no tema ${scheme === 'light' ? 'claro' : 'escuro'}, em ${width}px`, { tag: ['@a11y', '@MR-048', '@RN-22'] }, async ({ browser }) => {
    await scanHitEffectCard(browser, scheme, width);
  });
}

/**
 * The attack sheet and the log with a spell's hit effect (#577, boards 577-06 and 577-07): Pensantus keeps "Geada no Punho" (a
 * melee-only effect) and shoots the short bow, so the effect is listed off with its reason and never in the roll button; then he
 * casts "Clarão na Lâmina" (next hit, a Constitution save) and critically hits with the dagger, so both effects ride on the hit, alone
 * and automatic, with the dice of every part doubled and the button listing them. The log is read by the player who rolled and by the
 * master. The miss with the effect still waiting has no line in the sheet (the result card does not say it), so it is not scanned.
 */
async function scanHitEffectSheet(browser: Browser, colorScheme: 'light' | 'dark', width: number): Promise<void> {
  test.setTimeout(300_000);
  const viewport = { width, height: 900 };
  const master = await browser.newContext({ storageState: authStatePath('Mestre Teste'), colorScheme, viewport });
  const player = await browser.newContext({ storageState: authStatePath('Jogador Teste'), colorScheme, viewport });
  const m = await master.newPage();
  const p = await player.newPage();
  const where = `(${colorScheme}, ${width}px)`;
  let campaignId = '';
  try {
    await Promise.all([m.goto('/'), p.goto('/')]);
    const sheet: Record<string, unknown> = { ...pensantusCasting, weaponKeys: ['equipment:dagger', 'equipment:shortbow'] };
    const keys: { frost: string; flare: string } = { frost: '', flare: '' };
    const table = await tableForCombat(m, p, `Acessibilidade folha golpe ${Date.now()}`, true, true, {
      sheet,
      // The goblin lives through the critical: an NPC the hit kills rolls no save of the effect (#577), and this spec reads that line.
      goblinHitPoints: 60,
      before: async (id, master) => {
        keys.frost = await createEntryRPC(master, id, 'tableSpell', hitSpellBody('Geada no Punho', { dice: 2, perSlotDice: 0, maxDice: 2 }));
        keys.flare = await createEntryRPC(
          master,
          id,
          'tableSpell',
          hitSpellBody(
            'Clarão na Lâmina',
            { trigger: 'TABLE_HIT_TRIGGER_NEXT_HIT', die: 6, dice: 2, perSlotDice: 0, maxDice: 2, damageType: 'damage-type:radiant', save: 'con', onFailConditions: ['condition:blinded'] },
            // Public: the save of a spell whose effect only its owner sees is a line of the master's alone (effectHiddenFrom).
            { concentration: false, effect: { visibility: 'TABLE_EFFECT_AUDIENCE_PUBLIC', modifiers: [hitModifier({ trigger: 'TABLE_HIT_TRIGGER_NEXT_HIT', die: 6, dice: 2, perSlotDice: 0, maxDice: 2, damageType: 'damage-type:radiant', save: 'con', onFailConditions: ['condition:blinded'] })] } },
          ),
        );
        sheet.knownSpellKeys = [...pensantusCasting.knownSpellKeys, keys.frost, keys.flare];
        sheet.preparedSpellKeys = [...pensantusCasting.preparedSpellKeys, keys.frost, keys.flare];
        return pensantus;
      },
    });
    campaignId = table.campaignId;
    const enc = await beginAttackCombatRPC(m, table, { Pensantus: 20, 'Capitão Goblin': 15, 'Goblin 1': 5, 'Goblin 2': 4 });
    const id = (label: string) => enc.combatants.find((c) => c.label === label)!.id;
    const cast = async (spellKey: string) => {
      const res = await callRPC(p, 'meurpg.play.v1.CombatService/CastSpell', {
        campaignId,
        encounterId: enc.id,
        casterId: id('Pensantus'),
        spellKey,
        slot: { level: 2 },
        targets: [],
        idempotencyKey: crypto.randomUUID(),
      });
      expect(res.ok(), await res.text()).toBeTruthy();
    };
    const moveTo = async (col: number, row: number) => {
      await combatRPC(m, 'MoveCombatant', { campaignId, encounterId: enc.id, combatantId: id('Pensantus'), col, row });
    };
    // Attack with a weapon on a target and type the d20: the sheet stops at the damage.
    const hit = async (weapon: RegExp, sheetName: RegExp, target: string, d20: string) => {
      await openActionTab(p, 'Ataques');
      await p.getByRole('button', { name: weapon }).click();
      const dialog = p.getByRole('dialog', { name: sheetName });
      await viaTargetList(p, dialog);
      await dialog.locator('label', { hasText: target }).click();
      await p.getByRole('button', { name: 'Digitar o resultado' }).click();
      await p.getByLabel(/Role 1d20/).fill(d20);
      await p.getByRole('button', { name: `Confirmar ${d20}` }).click();
    };

    await cast(keys.frost);
    await moveTo(4, 9);
    // The page opens after the move, here and on the next turn: the attack sheet takes the turn's options as they are when it opens, and
    // nothing on an open page tells options read before the move from those read after it. A new page has none, so it lists no attack yet.
    await openSessionPage(p, campaignId);
    await hit(/^Atacar com Arco curto(?!, corpo a corpo)/, /Atacar com Arco curto/, 'Goblin 2', '18');
    const parts = p.getByRole('region', { name: 'O que entra no dano' });
    await expect(parts).toContainText('Geada no Punho');
    await expect(parts).toContainText('Indisponível: só num golpe corpo a corpo. Continua esperando.');
    await expect(parts.getByRole('checkbox')).toHaveCount(0);
    const bowRoll = p.getByRole('button', { name: /^Rolar 1d6( \+ \d+)? no app$/ });
    await expect(bowRoll).toBeVisible();
    await expectScreenPasses(p, `Atacar, o efeito que não vale neste golpe, fica de fora ${where}`);
    await bowRoll.click();
    await p.getByRole('button', { name: 'Voltar à sua vez' }).click();

    // The next turn: both effects ride on a critical hit with the dagger.
    await combatRPC(m, 'EndTurn', { campaignId, encounterId: enc.id, expectedCombatantId: id('Pensantus'), discardPendingDamage: true });
    await passTurnsToAndWait(m, campaignId, 'Pensantus', p);
    await cast(keys.flare);
    await moveTo(8, 9);
    await openSessionPage(p, campaignId);
    await hit(/^Atacar com Adaga/, /Atacar com Adaga/, 'Goblin 1', '20');
    await expect(parts).toContainText('Geada no Punho');
    await expect(parts).toContainText('Clarão na Lâmina');
    await expect(parts).toContainText('O efeito acaba com este golpe.');
    await expect(parts.getByText('automático')).toHaveCount(2);
    await expect(parts.getByText('dados dobrados')).toHaveCount(3);
    await expect(parts.getByRole('checkbox')).toHaveCount(0);
    const roll = p.getByRole('button', { name: /^Rolar .*4d6.* no app$/ });
    await expect(roll).toContainText('2d4');
    await expect(roll).toContainText('4d8');
    await expect(roll).toContainText('4d6');
    await expectScreenPasses(p, `Atacar, os efeitos entram sozinhos no crítico ${where}`);
    await p.getByRole('button', { name: 'Digitar o resultado' }).click();
    await expectScreenPasses(p, `Atacar, digitar a soma com as partes dos efeitos ${where}`);
    // One field for each damage type (a resistance counts by type): named by part and type, its range tied to it as the hint, and
    // an error state in words when the sum is out of that range. The bonus is not typed, and the answer names the total.
    const typedForm = p.getByRole('form', { name: 'Resultado dos dados físicos' });
    for (const [label, hint] of [
      ['Adaga, perfurante: 2d4', 'De 2 a 8.'],
      ['Geada no Punho, frio: 4d8', 'De 4 a 32.'],
      ['Clarão na Lâmina, radiante: 4d6', 'De 4 a 24.'],
    ] as const) {
      const field = typedForm.getByLabel(label, { exact: true });
      await expect(field).toBeVisible();
      await expect(field).not.toHaveAttribute('aria-invalid', 'true');
      await expect(field, `${label} has its hint tied by aria-describedby`).toHaveAccessibleDescription(hint);
    }
    await expect(typedForm.getByText(/^Sem o [+−] \d+: o app soma o bônus\.$/)).toBeVisible();
    await expect(typedForm.getByRole('button', { name: 'Aplicar dano' })).toHaveAttribute('aria-disabled', 'true');
    const flareField = typedForm.getByLabel('Clarão na Lâmina, radiante: 4d6', { exact: true });
    await flareField.fill('25');
    await expect(flareField).toHaveAttribute('aria-invalid', 'true');
    await expect(flareField).toHaveAccessibleDescription(/Digite um número de 4 a 24/);
    await expectScreenPasses(p, `Atacar, digitar a soma, um campo fora da faixa ${where}`);
    await typedForm.getByLabel('Adaga, perfurante: 2d4', { exact: true }).fill('5');
    await typedForm.getByLabel('Geada no Punho, frio: 4d8', { exact: true }).fill('18');
    await flareField.fill('14');
    await expect(flareField).not.toHaveAttribute('aria-invalid', 'true');
    await expect(typedForm.getByRole('button', { name: /^Aplicar \d+ de dano$/ })).toBeEnabled();
    await expectScreenPasses(p, `Atacar, digitar a soma, todos os campos válidos ${where}`);
    await typedForm.getByRole('button', { name: /^Aplicar \d+ de dano$/ }).click();
    await expect(p.getByRole('button', { name: 'Voltar à sua vez' })).toBeFocused();
    await p.getByRole('button', { name: 'Voltar à sua vez' }).click();

    // The log: the player who rolled reads the save and the effect named in the damage; the master reads the same.
    const log = await openCombatLog(p);
    await expect(log).toContainText('no teste de resistência');
    await expect(log).toContainText('incluíd');
    await expectScreenPasses(p, `Registro do combate, o efeito do golpe e o teste de resistência, visto por quem rolou ${where}`);
    if (width < 768) {
      await p.keyboard.press('Escape');
    }
    await openSessionPage(m, campaignId);
    await openCombatPanel(m, 'Registro');
    await expect(m.getByRole('log', { name: 'Registro do combate' })).toContainText('no teste de resistência');
    await expectScreenPasses(m, `Registro do combate, o efeito do golpe e o teste de resistência, visto pelo mestre ${where}`);
  } finally {
    if (campaignId) {
      await endOpenSessionRPC(m, campaignId);
    }
    await master.close();
    await player.close();
  }
}

for (const [scheme, width] of [['light', 390], ['light', 1280], ['dark', 390], ['dark', 1280]] as const) {
  test(`a folha de ataque e o registro com o efeito do golpe passam no axe e nas conferências de layout no tema ${scheme === 'light' ? 'claro' : 'escuro'}, em ${width}px`, { tag: ['@a11y', '@MR-048', '@RN-22'] }, async ({ browser }) => {
    await scanHitEffectSheet(browser, scheme, width);
  });
}

/**
 * The entries the rules refuse (#736): the master's list with the left-out panel, the "⋮" menu and the question to remove, the
 * editor of an entry with the marked field and the target that left the menu, the notice on the campaign's "Regras" tab, and
 * the player's list that says nothing of it. Each screen is judged at 390, 768 and 1280 px; E2E_SHOTS_DIR, when set, also
 * saves the screenshots (left-out-support.ts).
 */
async function scanLeftOut(browser: Browser, colorScheme: 'light' | 'dark'): Promise<void> {
  const viewport = { width: 1280, height: 800 };
  const mContext = await browser.newContext({ storageState: authStatePath('Mestre Teste'), colorScheme, viewport, ...leftOutShotScale });
  const pContext = await browser.newContext({ storageState: authStatePath('Jogador Teste'), colorScheme, viewport, ...leftOutShotScale });
  let doneRefusing = async (): Promise<void> => undefined;
  try {
    const m = await mContext.newPage();
    const p = await pContext.newPage();
    await Promise.all([m.goto('/'), p.goto('/')]);
    const campaignId = await campaignWithEmptyPlayer(m, p, `Acessibilidade fora ${Date.now()}`);
    const spell = await createEntryRPC(m, campaignId, 'tableSpell', spellBody('Lâmina de Nanquim'));
    const race = await createEntryRPC(m, campaignId, 'tableRace', {
      ...raceBody('Corujeiro'),
      traits: [{ namePt: 'Olhos de caçador', descPt: ['Enxergam longe.'], effects: [{ type: 'modifier', target: 'critical_range', mode: 'set', value: '19', applies: 'both' }] }],
    });
    doneRefusing = await refuseEntries(
      m,
      [
        { key: spell, field: 'table_spell.damage[0].dice', reason: 'bad_formula' },
        { key: race, field: 'table_race.traits[0].effects[0].target', reason: 'bad_value' },
      ],
      { [race]: (e) => targetLeftTheMenu(e) },
    );
    for (const width of Object.keys(LEFT_OUT_VIEWPORTS).map(Number)) {
      const where = `(${colorScheme}, ${width}px)`;
      for (const page of [m, p]) {
        await page.setViewportSize({ width, height: LEFT_OUT_VIEWPORTS[width] });
      }
      await open(m, `/campaigns/${campaignId}/content`);
      const panel = m.getByRole('region', { name: '2 entradas fora da campanha' });
      await expect(panel).toBeVisible();
      await expectScreenPasses(m, `Conteúdo da mesa, fora da campanha ${where}`);
      await shootLeftOut(m, 'lista', width, colorScheme);
      if (width !== 768) {
        // K1's row of the entry itself, with its tag, in the list of its kind.
        await open(m, `/campaigns/${campaignId}/content?kind=spells`);
        const tag = m.locator('.mr-tag--danger', { hasText: 'Fora da campanha' }).first();
        await expect(tag).toBeVisible();
        await expectScreenPasses(m, `Conteúdo da mesa, a linha fora da campanha ${where}`);
        await shootLeftOut(m, 'linha', width, colorScheme, tag);
        await open(m, `/campaigns/${campaignId}/content`);
        await expect(panel).toBeVisible();
      }

      await m.getByRole('button', { name: 'Mais ações de Lâmina de Nanquim' }).click();
      await expect(m.getByRole('menuitem', { name: 'Remover' })).toBeVisible();
      await expectScreenPasses(m, `Conteúdo da mesa, fora da campanha, o menu ${where}`);
      await shootLeftOut(m, 'menu', width, colorScheme);
      await m.getByRole('menuitem', { name: 'Remover' }).click();
      await expect(m.getByRole('dialog')).toBeVisible();
      await expectScreenPasses(m, `Conteúdo da mesa, fora da campanha, a pergunta para remover ${where}`);
      await shootLeftOut(m, 'remover', width, colorScheme);
      await m.getByRole('dialog').getByRole('button', { name: 'Voltar' }).click();
      await expect(m.getByRole('dialog')).toHaveCount(0);

      await open(m, entryRoute(campaignId, race));
      // The phone reads and archives only (K3): the note says why and sends to the computer; the field is on the wider screens.
      await expect(m.getByText('Esta raça está fora da campanha.')).toBeVisible();
      await shootLeftOut(m, 'editor-nota', width, colorScheme);
      if (width >= 768) {
        const target = m.getByLabel('O que muda');
        await expect(target).toHaveValue('alvo_antigo');
        await expectScreenPasses(m, `Conteúdo da mesa, a raça fora da campanha ${where}`);
        await shootLeftOut(m, 'editor', width, colorScheme, m.getByRole('heading', { level: 1 }));
      } else {
        await expectScreenPasses(m, `Conteúdo da mesa, a raça fora da campanha ${where}`);
        await shootLeftOut(m, 'editor', width, colorScheme);
      }

      await open(m, `/campaigns/${campaignId}/setup`);
      const content = m.getByRole('region', { name: 'Conteúdo da mesa' });
      await expect(content).toContainText('estão fora da campanha');
      await expectScreenPasses(m, `A campanha, o aviso do conteúdo fora ${where}`);
      await shootLeftOut(m, 'campanha', width, colorScheme, content);

      await open(p, `/campaigns/${campaignId}/content`);
      await expect(p.getByRole('heading', { level: 1, name: 'Conteúdo da mesa' })).toBeVisible();
      await expectScreenPasses(p, `Conteúdo da mesa, o jogador não vê o que ficou fora ${where}`);
      await shootLeftOut(p, 'jogador', width, colorScheme);
    }
  } finally {
    await doneRefusing(); // a read the page started is answered before the page closes
    await Promise.all([mContext.close(), pContext.close()]);
  }
}

/**
 * The notice above the log when the caster's concentration ends before the next hit spent the effect (#577, board 577-07 state 6):
 * Pensantus casts "Clarão na Lâmina" (concentration, next hit) and ends his concentration with no hit. His player reads the notice
 * above the log, in a polite status region, with an icon and the words; the master reads it with the caster named; both still read
 * the log's line. E2E_SHOTS_DIR, when set, also saves the player's screen (dsf 2) as `577-roll-concentracao-acabou-<w>-<theme>.png`.
 */
async function scanLapseNotice(browser: Browser, colorScheme: 'light' | 'dark', width: number): Promise<void> {
  test.setTimeout(300_000);
  const shots = process.env.E2E_SHOTS_DIR;
  const viewport = { width, height: 900 };
  const scale = shots ? { deviceScaleFactor: 2 } : {};
  const master = await browser.newContext({ storageState: authStatePath('Mestre Teste'), colorScheme, viewport, ...scale });
  const player = await browser.newContext({ storageState: authStatePath('Jogador Teste'), colorScheme, viewport, ...scale });
  const m = await master.newPage();
  const p = await player.newPage();
  const where = `(${colorScheme}, ${width}px)`;
  let campaignId = '';
  try {
    await Promise.all([m.goto('/'), p.goto('/')]);
    const sheet: Record<string, unknown> = { ...pensantusCasting, weaponKeys: ['equipment:dagger'] };
    let flare = '';
    const table = await tableForCombat(m, p, `Acessibilidade concentração ${Date.now()}`, true, true, {
      sheet,
      before: async (id, master) => {
        const body = { trigger: 'TABLE_HIT_TRIGGER_NEXT_HIT', die: 6, dice: 2, perSlotDice: 0, maxDice: 2, damageType: 'damage-type:radiant', save: 'con', onFailConditions: ['condition:blinded'] };
        flare = await createEntryRPC(master, id, 'tableSpell', hitSpellBody('Clarão na Lâmina', body, { effect: { visibility: 'TABLE_EFFECT_AUDIENCE_PUBLIC', modifiers: [hitModifier(body)] } }));
        sheet.knownSpellKeys = [...pensantusCasting.knownSpellKeys, flare];
        sheet.preparedSpellKeys = [...pensantusCasting.preparedSpellKeys, flare];
        return pensantus;
      },
    });
    campaignId = table.campaignId;
    const enc = await beginAttackCombatRPC(m, table, { Pensantus: 20, 'Capitão Goblin': 15, 'Goblin 1': 5, 'Goblin 2': 4 });
    const caster = enc.combatants.find((c) => c.label === 'Pensantus')!.id;
    await openSessionPage(p, campaignId);
    await openSessionPage(m, campaignId);
    await openCombatPanel(m, 'Registro');
    const cast = await callRPC(p, 'meurpg.play.v1.CombatService/CastSpell', {
      campaignId,
      encounterId: enc.id,
      casterId: caster,
      spellKey: flare,
      slot: { level: 2 },
      targets: [],
      idempotencyKey: crypto.randomUUID(),
    });
    expect(cast.ok(), await cast.text()).toBeTruthy();
    // No hit: the player ends his own concentration (the server writes "acabou sem golpe", reason concentration).
    const ended = await combatRPC(p, 'SetCombatantConditions', { campaignId, encounterId: enc.id, combatantId: caster, endConcentration: true });
    await waitForEncounterRevision([m, p], ended);

    const mine = p.getByTestId('lapse-notice');
    await expect(mine).toBeVisible();
    await expect(mine).toContainText('A sua concentração acabou.');
    await expect(mine).toContainText('O Clarão na Lâmina acabou sem golpe.');
    // A polite status region that was there first, the words with an icon: never colour alone.
    await expect(mine.locator('xpath=ancestor::*[@role="status"][1]')).toHaveAttribute('aria-live', 'polite');
    await expect(mine.locator('mat-icon[aria-hidden="true"]')).toHaveCount(1);
    await expectScreenPasses(p, `A concentração acabou sem golpe, vista por quem conjurou ${where}`);
    if (shots) {
      mkdirSync(shots, { recursive: true });
      await mine.scrollIntoViewIfNeeded();
      await p.screenshot({ path: join(shots, `577-roll-concentracao-acabou-${width}-${colorScheme}.png`) });
    }
    const theirs = m.getByTestId('lapse-notice');
    await expect(theirs).toBeVisible();
    await expect(theirs).toContainText('A concentração de Pensantus acabou.');
    await expect(m.getByRole('log', { name: 'Registro do combate' })).toContainText('acabou sem golpe');
    await expectScreenPasses(m, `A concentração acabou sem golpe, vista pelo mestre ${where}`);

    // Touched, it goes away and the log's line stays, for the notice's reader too.
    await mine.getByRole('button', { name: 'Entendi' }).click();
    await expect(mine).toHaveCount(0);
    const log = await openCombatLog(p);
    await expect(log).toContainText('acabou sem golpe');
  } finally {
    if (campaignId) {
      await endOpenSessionRPC(m, campaignId);
    }
    await master.close();
    await player.close();
  }
}

for (const [scheme, width] of [['light', 390], ['light', 768], ['light', 1280], ['dark', 390], ['dark', 768], ['dark', 1280]] as const) {
  test(`o aviso da concentração que acabou sem golpe passa no axe e nas conferências de layout no tema ${scheme === 'light' ? 'claro' : 'escuro'}, em ${width}px`, { tag: ['@a11y', '@MR-048', '@RN-22'] }, async ({ browser }) => {
    await scanLapseNotice(browser, scheme, width);
  });
}

test('as entradas fora da campanha passam no axe e nas conferências de layout no tema claro, em 390, 768 e 1280', { tag: ['@a11y', '@MR-025', '@RN-23'] }, async ({ browser }) => {
  test.setTimeout(300_000);
  await scanLeftOut(browser, 'light');
});

test('as entradas fora da campanha passam no axe e nas conferências de layout no tema escuro, em 390, 768 e 1280', { tag: ['@a11y', '@MR-025', '@RN-23'] }, async ({ browser }) => {
  test.setTimeout(300_000);
  await scanLeftOut(browser, 'dark');
});

/**
 * The master's effect editor for the rolls (MR-025, RN-23): "Rolar de novo" empty and with its resource, "Valor mínimo no
 * dado" with the damage type that goes away when another roll is checked, a refusal on the rolls, the critical range with its lock and
 * the scope cards, and what the master reads on a phone and a player reads. The entries come through the API.
 */
async function scanRollEffects(browser: Browser, colorScheme: 'light' | 'dark', width: number): Promise<void> {
  test.setTimeout(240_000);
  const mContext = await browser.newContext({
    storageState: authStatePath('Mestre Teste'),
    colorScheme,
    viewport: { width, height: 900 },
  });
  const pContext = await browser.newContext({
    storageState: authStatePath('Jogador Teste'),
    colorScheme,
    viewport: { width, height: 900 },
  });
  try {
    const m = await mContext.newPage();
    const p = await pContext.newPage();
    await Promise.all([m.goto('/'), p.goto('/')]);
    const campaignId = await campaignWithEmptyPlayer(m, p, `Acessibilidade rolagens ${Date.now()}`);
    const where = `(${colorScheme}, ${width}px)`;
    const reroll = await createEntryRPC(m, campaignId, 'tableFeat', rerollFeatBody());
    const minimum = await createEntryRPC(m, campaignId, 'tableFeat', minimumFeatBody());
    const critical = await createEntryRPC(m, campaignId, 'tableClassFeature', criticalFeatureBody());

    if (width >= 768) {
      // Just chosen: no roll checked, and "Gasta usos de" a text (the entry defines no resource; the class's and the SRD's are taken too).
      await open(m, `/campaigns/${campaignId}/content/new/feat`);
      await m.getByLabel('Efeito', { exact: true }).selectOption({ label: 'Rolar de novo' });
      await expect(m.getByRole('group', { name: 'Vale nas jogadas' })).toBeVisible();
      await expect(m.getByLabel('Gasta usos de', { exact: true })).toBeEnabled();
      await expectScreenPasses(m, `Editor de talento, "Rolar de novo" vazio e sem recurso na entrada ${where}`);
      // Refused: nothing checked and no face; the messages sit on their fields and the typed name stays.
      await m.getByLabel('Nome do talento').fill('Sorte Vazia');
      await m.getByRole('button', { name: 'Salvar talento' }).click();
      await expect(m.getByText('Nada foi salvo; o que você digitou continua aqui.')).toBeVisible();
      await expect(m.getByText('Marque ao menos uma jogada.')).toBeVisible();
      await expect(m.getByRole('checkbox', { name: 'Jogada de ataque (o d20)' })).toBeFocused();
      await expect(m.getByLabel('Nome do talento')).toHaveValue('Sorte Vazia');
      await expectScreenPasses(m, `Editor de talento, "Rolar de novo" recusado nas jogadas e na face ${where}`);
      // With its resource: the pool the same feat defines is on the list, and its cost shows.
      await open(m, entryRoute(campaignId, reroll));
      await expect(m.getByLabel('Nome do talento')).toHaveValue('Sorte Teimosa');
      await expect(m.getByRole('checkbox', { name: 'Jogada de ataque (o d20)' })).toBeChecked();
      await expect(m.getByLabel('Rola de novo se tirar até', { exact: true })).toHaveValue('2');
      await expect(m.getByLabel('Gasta usos de', { exact: true })).toHaveValue('sorte_teimosa');
      await expect(m.getByLabel('Custo (usos)', { exact: true })).toHaveValue('1');
      await expect(m.getByText('Rolar de novo:').first()).toBeVisible();
      await expectScreenPasses(m, `Editor de talento, "Rolar de novo" com o recurso da entrada ${where}`);
      // The pool is taken out (the feat has a second effect) and the save is tried: the server refuses the resource the reroll spent.
      await m.getByRole('button', { name: /Remover o efeito 2/ }).click();
      await m.getByRole('button', { name: 'Salvar talento' }).click();
      await expect(m.getByText('Nada foi salvo; o que você digitou continua aqui.')).toBeVisible();
      await expect(m.getByText('Esta entrada não define mais este recurso. Escolha outro, ou deixe vazio.')).toBeVisible();
      await expect(m.getByLabel('Gasta usos de', { exact: true })).toBeFocused();
      await expectScreenPasses(m, `Editor de talento, o recurso que não existe mais, recusado ao salvar ${where}`);
      // The minimum: the damage type is there with damage alone and goes away when another roll is checked.
      await open(m, entryRoute(campaignId, minimum));
      await expect(m.getByLabel('Valor mínimo', { exact: true })).toHaveValue('2');
      await expect(m.getByLabel('Tipo de dano', { exact: true })).toBeVisible();
      await expectScreenPasses(m, `Editor de talento, "Valor mínimo no dado" com o tipo de dano ${where}`);
      await m.locator('app-check-row', { hasText: 'Jogada de ataque (o d20)' }).click();
      await expect(m.getByLabel('Tipo de dano', { exact: true })).toHaveCount(0);
      await expectScreenPasses(m, `Editor de talento, o tipo de dano some com outra jogada marcada ${where}`);
      // The critical range: "Como muda" locked on Definir, the value and the three scope cards.
      await open(m, entryRoute(campaignId, critical));
      await expect(m.getByLabel('Nome da característica')).toHaveValue('Olho Treinado');
      await expect(m.getByLabel('Como muda', { exact: true })).toBeDisabled();
      await expect(m.getByText('A margem de crítico só aceita Definir.')).toBeVisible();
      await expect(m.getByLabel('Crítico a partir do d20', { exact: true })).toHaveValue('19');
      await expect(m.getByRole('radio', { name: /Armas e magias/ })).toBeChecked();
      await expectScreenPasses(m, `Editor de característica de classe, a margem de crítico com o "Vale para" ${where}`);
    } else {
      await open(m, entryRoute(campaignId, reroll));
      await expect(m.getByText('Para criar ou editar, abra o conteúdo da mesa no notebook.')).toBeVisible();
      await expect(m.getByText('jogada de ataque e teste de resistência, com 2 ou menos; gasta 1 uso.')).toBeVisible();
      await expectScreenPasses(m, `Talento com "Rolar de novo", lido pelo mestre no celular ${where}`);
    }

    await open(p, entryRoute(campaignId, reroll));
    await expect(p.getByText('jogada de ataque e teste de resistência, com 2 ou menos; gasta 1 uso.')).toBeVisible();
    await expectScreenPasses(p, `Talento com "Rolar de novo", visto por um jogador ${where}`);
    await open(p, entryRoute(campaignId, minimum));
    await expect(p.getByText('dado de dano de fogo, no mínimo 2.')).toBeVisible();
    await expectScreenPasses(p, `Talento com valor mínimo, visto por um jogador ${where}`);
    await open(p, entryRoute(campaignId, critical));
    await expect(p.getByText('19 a 20, em armas e magias.')).toBeVisible();
    await expectScreenPasses(p, `Característica com margem de crítico, vista por um jogador ${where}`);
  } finally {
    await Promise.all([mContext.close(), pContext.close()]);
  }
}

/**
 * The master's effect editor for the power attack (#586, MR-025): the block of "Ataque poderoso" with its numbers, the three weapon cards, the
 * properties and the proficiency switch ("Golpe Pesado"), the reading line and the resource under "Mais opções" ("Disparo Firme"), the numbers
 * outside their ranges and a fifth property (refused by the editor, then by the server), and the second power attack dashed in the "Efeito" menu.
 * The editor is on the wider screens only: the phone reads and archives.
 */
async function scanPowerAttackEditor(browser: Browser, colorScheme: 'light' | 'dark', width: number): Promise<void> {
  test.setTimeout(240_000);
  const mContext = await browser.newContext({ storageState: authStatePath('Mestre Teste'), colorScheme, viewport: { width, height: 900 } });
  const pContext = await browser.newContext({ storageState: authStatePath('Jogador Teste'), colorScheme, viewport: { width, height: 900 } });
  try {
    const m = await mContext.newPage();
    const p = await pContext.newPage();
    await Promise.all([m.goto('/'), p.goto('/')]);
    const campaignId = await campaignWithEmptyPlayer(m, p, `Acessibilidade ataque poderoso ${Date.now()}`);
    const where = `(${colorScheme}, ${width}px)`;
    const heavy = await createEntryRPC(m, campaignId, 'tableFeat', heavyBlowFeatBody());
    const steady = await createEntryRPC(m, campaignId, 'tableFeat', steadyShotFeatBody());

    if (width >= 768) {
      // The stored feat in the block: the numbers, the kind, a property chip and the switch, read back in words.
      await open(m, entryRoute(campaignId, heavy));
      await expect(m.getByLabel('Nome do talento')).toHaveValue('Golpe Pesado');
      await expect(m.getByLabel('Tira do ataque', { exact: true })).toHaveValue('5');
      await expect(m.getByLabel('Soma no dano', { exact: true })).toHaveValue('10');
      await expect(m.getByRole('radio', { name: /Só corpo a corpo/ })).toBeChecked();
      await expect(m.getByRole('checkbox', { name: 'Só armas em que o personagem tem proficiência' })).toBeChecked();
      await expect(m.getByRole('list', { name: 'Escolhidas' }).getByText('Pesada')).toBeVisible();
      await expect(m.getByRole('status').filter({ hasText: 'Vale para:' })).toContainText('armas corpo a corpo, com a propriedade Pesada, em que o personagem tem proficiência.');
      await expect(m.getByRole('button', { name: /Mais opções/ })).toContainText('recurso, quando vale, texto do efeito');
      // "Como os jogadores veem": what the trade asks and does, as the board writes it.
      const seen = m.getByRole('complementary', { name: 'Como os jogadores veem' });
      await expect(seen.getByText('Pede', { exact: true })).toBeVisible();
      await expect(seen.getByText('Nada', { exact: true })).toBeVisible();
      await expect(seen.getByText('\u22125 no ataque, +10 no dano', { exact: true })).toBeVisible();
      await expectScreenPasses(m, `Editor de talento, "Ataque poderoso" com a propriedade e a proficiência ${where}`);
      // The second power attack is dashed in the menu of another effect, with the reason.
      await m.getByRole('button', { name: 'Adicionar um efeito' }).click();
      const other = m.getByLabel('Outro efeito', { exact: true });
      await expect(other.locator('option', { hasText: 'Ataque poderoso' })).toBeDisabled();
      await expect(other.locator('option[data-reason]')).toHaveAttribute('data-reason', 'Este talento já tem um ataque poderoso.');
      await expectScreenPasses(m, `Editor de talento, o segundo ataque poderoso tracejado no menu ${where}`);

      // The ranged kind with a resource: "Mais opções" open, the list of the entry's resources and the use said in the reading.
      await open(m, entryRoute(campaignId, steady));
      await expect(m.getByLabel('Nome do talento')).toHaveValue('Disparo Firme');
      await expect(m.getByRole('radio', { name: /Só à distância/ })).toBeChecked();
      await expect(m.getByRole('checkbox', { name: 'Só armas em que o personagem tem proficiência' })).not.toBeChecked();
      await expect(m.getByRole('status').filter({ hasText: 'Vale para:' })).toContainText('Cada troca gasta 1 uso de Disparo Firme.');
      await expect(m.getByLabel('Gasta um uso de', { exact: true })).toHaveValue('folego_do_atirador');
      await m.getByRole('button', { name: /Mais opções/ }).first().click();
      await expect(m.getByLabel('Quando vale', { exact: true })).toHaveAttribute('placeholder', 'Sempre');
      const steadySeen = m.getByRole('complementary', { name: 'Como os jogadores veem' });
      await expect(steadySeen.getByText('Usos', { exact: true })).toBeVisible();
      await expect(steadySeen.getByText('3 \u00b7 volta no descanso curto ou longo', { exact: true })).toBeVisible();
      await expectScreenPasses(m, `Editor de talento, "Ataque poderoso" à distância com o recurso do talento ${where}`);

      // The numbers outside their ranges and a fifth property: the editor says so on the fields, and so does the server on saving.
      await open(m, `/campaigns/${campaignId}/content/new/feat`);
      await m.getByLabel('Efeito', { exact: true }).selectOption({ label: 'Ataque poderoso' });
      await m.getByLabel('Nome do talento').fill('Golpe Exagerado');
      await m.getByLabel('Tira do ataque', { exact: true }).fill('12');
      await m.getByLabel('Soma no dano', { exact: true }).fill('0');
      const search = m.getByRole('combobox', { name: 'A arma precisa ter' });
      for (const name of ['Pesada', 'Leve', 'Alcance', 'Acuidade', 'Versátil']) {
        await search.fill(name);
        await m.getByRole('listbox', { name: 'A arma precisa ter' }).getByRole('option', { name, exact: true }).click();
      }
      await expect(m.getByLabel('Tira do ataque', { exact: true })).toHaveAttribute('aria-invalid', 'true');
      await expect(m.getByLabel('Soma no dano', { exact: true })).toHaveAttribute('aria-invalid', 'true');
      await expect(m.getByText('De 1 a 10.', { exact: true })).toBeVisible();
      await expect(m.getByText('De 1 a 20.', { exact: true })).toBeVisible();
      await expect(m.getByText('Até 4 propriedades.', { exact: true })).toBeVisible();
      await expectScreenPasses(m, `Editor de talento, "Ataque poderoso" com números fora da faixa e uma propriedade a mais ${where}`);
      await m.getByRole('button', { name: 'Salvar talento' }).click();
      await expect(m.getByText('Nada foi salvo; o que você digitou continua aqui.')).toBeVisible();
      await expect(m.getByLabel('Nome do talento')).toHaveValue('Golpe Exagerado');
      await expect(m.getByText('De 1 a 10.', { exact: true })).toHaveCount(1);
      await expectScreenPasses(m, `Editor de talento, "Ataque poderoso" recusado ao salvar ${where}`);

      // The server out of the air: both buttons are dashed and off while the save is on its way, then the notice says nothing changed.
      await open(m, `/campaigns/${campaignId}/content/new/feat`);
      await m.getByLabel('Efeito', { exact: true }).selectOption({ label: 'Ataque poderoso' });
      await m.getByLabel('Nome do talento').fill('Golpe Fora do Ar');
      await m.getByLabel('Tira do ataque', { exact: true }).fill('5');
      await m.getByLabel('Soma no dano', { exact: true }).fill('10');
      let release: () => void = () => undefined;
      const gate = new Promise<void>((resolve) => (release = resolve));
      await m.route(/TableContentService\/(Create|Update)TableEntry/, async (route) => {
        await gate;
        await route.fulfill({ status: 503, contentType: 'application/json', body: '{"code":"unavailable","message":"down"}' });
      });
      await m.getByRole('button', { name: 'Salvar talento' }).click();
      await expect(m.getByRole('button', { name: 'Salvando...' })).toHaveAttribute('aria-disabled', 'true');
      await expect(m.getByRole('button', { name: 'Cancelar' })).toHaveAttribute('aria-disabled', 'true');
      await expectScreenPasses(m, `Editor de talento, salvando ${where}`);
      release();
      await expect(m.getByText('Não deu para salvar o talento agora. Nada mudou. Tente de novo.')).toBeVisible();
      await expectScreenPasses(m, `Editor de talento, o servidor fora do ar ${where}`);
    } else {
      await open(m, entryRoute(campaignId, heavy));
      await expect(m.getByText('Para criar ou editar, abra o conteúdo da mesa no notebook.')).toBeVisible();
      await expectScreenPasses(m, `Talento com "Ataque poderoso", lido pelo mestre no celular ${where}`);
    }
  } finally {
    await Promise.all([mContext.close(), pContext.close()]);
  }
}

for (const [scheme, theme] of [['light', 'claro'], ['dark', 'escuro']] as const) {
  for (const width of [390, 768, 1280]) {
    test(`o editor do ataque poderoso passa no axe e nas conferências de layout no tema ${theme}, em ${width}px`, { tag: ['@a11y', '@586', '@MR-025'] }, async ({ browser }) => {
      await scanPowerAttackEditor(browser, scheme, width);
    });
  }
}

/**
 * The master's effect editor for where the options of a choice come from (#574, MR-025, RN-33): a choice of tools with its filter (the
 * kinds ticked and the count of what they offer today, the filter with no kind ticked, the list back), and a choice of features that offers
 * the options of another feature (the feature picked with the count of its options, and "Nenhuma"). The entries come through the API; the
 * phone only reads.
 */
async function scanChoiceSources(browser: Browser, colorScheme: 'light' | 'dark', width: number): Promise<void> {
  test.setTimeout(240_000);
  const mContext = await browser.newContext({ storageState: authStatePath('Mestre Teste'), colorScheme, viewport: { width, height: 900 } });
  try {
    const m = await mContext.newPage();
    await m.goto('/');
    const campaignId = await masterCampaign(m, `Acessibilidade origem das opções ${Date.now()}`);
    const where = `(${colorScheme}, ${width}px)`;
    const subclassBody = (name: string, feature: Record<string, unknown>) => ({
      namePt: name,
      classKey: 'class:fighter',
      descPt: ['Quem aprendeu a lâmina com os corvos.'],
      levels: [{ level: 3, features: [feature] }],
    });
    const source = await createSubclassRPC(m, campaignId, subclassBody('Guarda do Corvo', {
      namePt: 'Truques de lâmina',
      descPt: ['Escolha entre as opções da lista.'],
      effects: [{ type: 'choice', choice: 'feature', count: 1 }],
      options: ['Corte baixo', 'Finta', 'Recuo'].map((n) => ({ namePt: n, descPt: [`${n}: um golpe da lista.`] })),
    }));
    const sourceEntry = (await listEntries(m, campaignId)).find((e) => e.key === source)!;
    const sourceFeature = sourceEntry.tableSubclass.levels[0].features[0].key as string;
    const tools = await createSubclassRPC(m, campaignId, subclassBody('Guarda de Pedra', {
      namePt: 'Ofício de campanha',
      descPt: ['Você aprende um ofício com quem passa pela estrada.'],
      effects: [{ type: 'choice', choice: 'tool', count: 1, filter: { proficiencyKinds: ['weapon', 'tool'] } }],
    }));
    const more = await createSubclassRPC(m, campaignId, subclassBody('Guarda de Cinza', {
      namePt: 'Mais truques',
      descPt: ['Você aprende mais golpes dos corvos.'],
      effects: [{ type: 'choice', choice: 'feature', count: 1, fromFeature: sourceFeature }],
    }));

    if (width >= 768) {
      // The filter: the kinds ticked, the cards on "Toda proficiência de certos tipos" and the count of what they offer today.
      await open(m, entryRoute(campaignId, tools));
      await m.getByRole('button', { name: /Ofício de campanha/ }).first().click();
      const kinds = m.getByRole('group', { name: 'Tipos de proficiência' });
      await expect(kinds).toBeVisible();
      await expect(kinds.getByRole('checkbox', { name: 'Armas' })).toBeChecked();
      await expect(kinds.getByRole('checkbox', { name: 'Ferramentas' })).toBeChecked();
      await expect(kinds.getByRole('checkbox', { name: 'Veículos e kits' })).not.toBeChecked();
      await expect(m.getByRole('radio', { name: /Toda proficiência de certos tipos/ })).toBeChecked();
      await expect(m.getByText(/^Oferece \d+ proficiências hoje\.$/)).toBeVisible();
      await expectScreenPasses(m, `Editor de subclasse, a escolha de ferramentas com o filtro e a contagem ${where}`);
      // A third kind adds its proficiencies to the count.
      await kinds.locator('app-check-row', { hasText: 'Veículos e kits' }).click();
      await expect(m.getByText(/^Oferece \d+ proficiências hoje\.$/)).toBeVisible();
      await expectScreenPasses(m, `Editor de subclasse, o filtro com os três tipos ${where}`);
      // No kind ticked: the filter is still the source, and the line says what it needs.
      for (const kind of ['Armas', 'Ferramentas', 'Veículos e kits']) await kinds.locator('app-check-row', { hasText: kind }).click();
      await expect(m.getByText('Marque ao menos um tipo.')).toBeVisible();
      await expectScreenPasses(m, `Editor de subclasse, o filtro sem tipo marcado ${where}`);
      // Back to the list: the kinds go away and the list the master writes is there.
      await m.locator('app-radio-cards label', { hasText: 'Uma lista que eu escrevo' }).click();
      await expect(m.getByRole('group', { name: 'Tipos de proficiência' })).toHaveCount(0);
      await expectScreenPasses(m, `Editor de subclasse, a escolha de ferramentas de volta à lista ${where}`);

      // The options of another feature: the feature picked, with the count of its options today.
      await open(m, entryRoute(campaignId, more));
      await m.getByRole('button', { name: /Mais truques/ }).first().click();
      const from = m.getByLabel('Ou as opções de outra característica', { exact: true });
      await expect(from).toHaveValue(sourceFeature);
      await expect(m.getByText('Oferece 3 opções hoje.')).toBeVisible();
      await expectScreenPasses(m, `Editor de subclasse, a escolha com as opções de outra característica e a contagem ${where}`);
      await from.selectOption({ label: 'Nenhuma' });
      await expect(m.getByText('Vazio: a escolha usa a lista ou as opções desta característica.')).toBeVisible();
      await expectScreenPasses(m, `Editor de subclasse, a escolha de característica sem outra de origem ${where}`);
    } else {
      await open(m, entryRoute(campaignId, tools));
      await expect(m.getByText('Para criar ou editar, abra o conteúdo da mesa no notebook.')).toBeVisible();
      await expectScreenPasses(m, `Subclasse com a escolha de ferramentas por tipo, lida pelo mestre no celular ${where}`);
      await open(m, entryRoute(campaignId, more));
      await expectScreenPasses(m, `Subclasse com as opções de outra característica, lida pelo mestre no celular ${where}`);
    }
  } finally {
    await mContext.close();
  }
}

for (const [scheme, theme] of [['light', 'claro'], ['dark', 'escuro']] as const) {
  for (const width of [390, 768, 1280]) {
    test(`a origem das opções de uma escolha passa no axe e nas conferências de layout no tema ${theme}, em ${width}px`, { tag: ['@a11y', '@574', '@MR-025', '@RN-33'] }, async ({ browser }) => {
      await scanChoiceSources(browser, scheme, width);
    });
  }
}

/**
 * The notice of a stored entry that loads with a part left out (#574, MR-025, RN-33): the master opens a background whose tool list
 * cites a key that is not a tool, and the page says so as a warning, not as an entry that is out. The response is the real server's with
 * one issue set on the entry and the key put in its list: the Go tests (`internal/leaktest/loadedissues_test.go` and
 * `internal/characters/tablecontent_stored_test.go`) cover what the server sends, and this row covers what the page draws. The editor is
 * on the wider screens only: the phone reads.
 */
async function scanLoadedNotice(browser: Browser, colorScheme: 'light' | 'dark', width: number): Promise<void> {
  test.setTimeout(240_000);
  const mContext = await browser.newContext({ storageState: authStatePath('Mestre Teste'), colorScheme, viewport: { width, height: 900 } });
  try {
    const m = await mContext.newPage();
    await m.goto('/');
    const campaignId = await masterCampaign(m, `Acessibilidade aviso da entrada ${Date.now()}`);
    const where = `(${colorScheme}, ${width}px)`;
    const key = await createEntryRPC(m, campaignId, 'tableBackground', {
      namePt: 'Cais do Farol',
      skills: ['skill:investigation', 'skill:survival'],
      tools: ['proficiency:thieves-tools'],
      equipmentPt: 'Uma lanterna, uma corda e 10 PO',
      feature: {
        namePt: 'Rede do cais',
        descPt: ['Você escolhe uma ferramenta que os pescadores do cais usam.'],
        effects: [{ type: 'choice', choice: 'tool', count: 1, from: ['proficiency:smiths-tools', 'proficiency:thieves-tools'] }],
      },
    });
    await m.route('**/meurpg.rules.v1.TableContentService/ListTableEntries', async (route) => {
      const res = await route.fetch();
      const body = await res.json();
      for (const e of body.entries ?? []) {
        if (e.key === key) {
          e.tableBackground.feature.effects[0].from[1] = 'skill:athletics';
        }
      }
      body.loadedWithIssues = [{ key, field: 'table_background.feature.effects[0].from[1]', reason: 'bad_value', message: 'not a tool' }];
      await route.fulfill({ response: res, json: body });
    });
    await open(m, entryRoute(campaignId, key));
    const notice = m.locator('.mr-notice--warning');
    await expect(notice).toContainText('Esta entrada tem um aviso.');
    await expect(notice).toContainText('A lista de ferramentas cita «');
    await expect(m.locator('.mr-notice--danger')).toHaveCount(0);
    if (width >= 768) {
      await expect(m.getByLabel('Nome', { exact: true })).toHaveValue('Cais do Farol');
    }
    await expectScreenPasses(m, `Entrada com aviso de parte deixada de fora, lida pelo mestre ${where}`);
  } finally {
    await mContext.close();
  }
}

for (const [scheme, theme] of [['light', 'claro'], ['dark', 'escuro']] as const) {
  for (const width of [390, 768, 1280]) {
    test(`o aviso de uma entrada que carrega com uma parte de fora passa no axe e nas conferências de layout no tema ${theme}, em ${width}px`, { tag: ['@a11y', '@574', '@MR-025', '@RN-33'] }, async ({ browser }) => {
      await scanLoadedNotice(browser, scheme, width);
    });
  }
}

/**
 * The skill step with the lists of its sources (#574, part D): the wizard's step with the list cut to what the sheet's sources allow,
 * the server's refusal of a pick no source can hold with the others (a class that takes two of its list and a trait that takes one skill
 * only), and the sheet editor on a stored sheet that holds a skill no list allows any more (the master narrowed the lists after it was
 * saved): the skill stays on, with nothing to say of it, and can be taken off. Real server throughout.
 */
async function scanPickLists(browser: Browser, colorScheme: 'light' | 'dark', width: number): Promise<void> {
  test.setTimeout(240_000);
  const masterContext = await newSignedInContext(browser, 'Mestre Teste', { colorScheme, viewport: { width, height: 900 } });
  const context = await browser.newContext({ storageState: authStatePath('Jogador Teste'), colorScheme, viewport: { width, height: 900 } });
  const m = await masterContext.newPage();
  const page = await context.newPage();
  page.setDefaultTimeout(20_000);
  const where = `(${colorScheme}, ${width}px)`;
  try {
    await m.goto('/');
    await page.goto('/');
    const { campaignId } = await emptyTable(m, page, `Acessibilidade listas de perícias ${Date.now()}`);
    const guardian = await createGuardianRPC(m, campaignId);
    const raceKey = await createEntryRPC(m, campaignId, 'tableRace', skillTraitRaceBody(['skill:stealth']));
    const pick = async (label: string, option: string | RegExp) => {
      const control = page.getByRole('combobox', { name: label, exact: true });
      await control.focus();
      await control.press('Enter');
      await page.getByRole('option', { name: option }).click();
      // The select's panel closes with an animation: its backdrop would still take the next click until it is gone.
      await expect(page.locator('.cdk-overlay-backdrop')).toHaveCount(0);
    };
    const openSkills = async () => {
      await expect(async () => {
        await page.getByRole('tab', { name: 'Perícias' }).click();
        await expect(page.getByRole('tab', { name: 'Perícias' })).toHaveAttribute('aria-selected', 'true', { timeout: 2000 });
      }).toPass();
      return page.getByRole('group', { name: 'Perícias', exact: true });
    };

    // The wizard: the list is the guardian's six skills (the trait's one is among them), not the eighteen.
    await open(page, `/campaigns/${campaignId}/characters/new`);
    await page.getByLabel('Nome do personagem', { exact: true }).fill('Davi');
    await pick('Raça', /^Rastreador/);
    await pick('Classe', /^Guardião do Vale/);
    let skills = await openSkills();
    await expect(skills.getByRole('checkbox', { name: 'Acrobacia', exact: true })).toHaveCount(0);
    await expect(skills.getByRole('checkbox', { name: 'Furtividade', exact: true })).toHaveCount(1);
    await expect(skills.getByRole('checkbox', { name: 'Adestrar Animais', exact: true })).toHaveCount(1);
    await expectScreenPasses(page, `Editor, a etapa de perícias com a lista cortada pelas fontes ${where}`);

    // The sheet editor: the class takes athletics and nature, the trait takes stealth. Taking stealth off and picking animal handling
    // leaves a pick the sources cannot hold together: the server's sentence is the error of that skill's field.
    const characterId = await createSheetRPC(page, campaignId, icaroSheetWith(guardian, raceKey, ['skill:athletics', 'skill:nature', 'skill:stealth']));
    const edit = `/campaigns/${campaignId}/characters/${characterId}/edit`;
    await leaveAnyway(page, () => open(page, edit));
    skills = await openSkills();
    // The expertise list is cut too: only athletics and nature take it, and the skill taken on outside them has its box off.
    await expect(skills.getByRole('checkbox', { name: 'Especialização em Atletismo' })).toBeEnabled();
    await expect(skills.getByRole('checkbox', { name: 'Especialização em Furtividade' })).toBeDisabled();
    await expectScreenPasses(page, `Editor, a especialização cortada pela lista da fonte ${where}`);
    await skills.getByRole('checkbox', { name: 'Furtividade', exact: true }).uncheck();
    await skills.getByRole('checkbox', { name: 'Adestrar Animais', exact: true }).check();
    await page.getByRole('button', { name: 'Salvar ficha' }).click();
    // The field says it with the server's sentence, once; the notice above the buttons only points to the step.
    const sentence = 'Não há vaga para a perícia Adestrar Animais: as listas que a oferecem já estão preenchidas pelas outras perícias marcadas. Desmarque uma delas para marcar Adestrar Animais.';
    await expect(page.getByRole('alert').filter({ hasText: sentence })).toHaveCount(1);
    await expect(skills.locator('mat-error', { hasText: sentence })).toHaveCount(1);
    await expect(page.getByRole('alert').filter({ hasText: 'Veja o passo Perícias.' })).toHaveCount(1);
    await expect(page.getByRole('tab', { name: 'Perícias' })).toContainText('(com erro)');
    await expectScreenPasses(page, `Editor, a recusa de uma perícia sem vaga nas listas ${where}`);
    // Taking the pick back clears both.
    await skills.getByRole('checkbox', { name: 'Adestrar Animais', exact: true }).uncheck();
    await expect(skills.locator('mat-error')).toHaveCount(0);
    await expect(page.getByRole('alert').filter({ hasText: 'Veja o passo Perícias.' })).toHaveCount(0);

    // The master narrows the race's expertise list to nature while the editor is open: the expertise the player takes on athletics is
    // a new pick no list places, and the server refuses it at its own field, in the step of the skills.
    await updateEntryRPC(m, campaignId, raceKey, 'tableRace', skillTraitRaceBody(['skill:stealth'], ['skill:nature']));
    await skills.getByRole('checkbox', { name: 'Especialização em Atletismo' }).check();
    await page.getByRole('button', { name: 'Salvar ficha' }).click();
    const expertiseSentence = 'A especialização em Atletismo não está em nenhuma das listas de onde o personagem escolhe especializações.';
    await expect(skills.locator('mat-error', { hasText: expertiseSentence })).toHaveCount(1);
    await expect(page.getByRole('alert').filter({ hasText: 'Veja o passo Perícias.' })).toHaveCount(1);
    await expect(page.getByRole('tab', { name: 'Perícias' })).toContainText('(com erro)');
    await expectScreenPasses(page, `Editor, a recusa de uma especialização que nenhuma lista permite ${where}`);
    await skills.getByRole('checkbox', { name: 'Especialização em Atletismo' }).uncheck();
    await expect(skills.locator('mat-error')).toHaveCount(0);

    // A tool pick: the race gets a trait that lets the player choose one tool, the editor reads it, the player takes the smiths' tools, and the
    // master narrows the trait to the other two before the save. (The thieves' tools are on Ícaro's custom background: that option is off.)
    // The refusal is the error of that option in the marked "Escolhas" step. The section is named by the choice's own title, "Ferramenta";
    // the trait's name is on its origin line.
    await updateEntryRPC(m, campaignId, raceKey, 'tableRace', skillTraitRaceBody(['skill:stealth'], ['skill:nature'], ['proficiency:smiths-tools', 'proficiency:tinkers-tools', 'proficiency:thieves-tools']));
    await leaveAnyway(page, () => open(page, edit));
    await page.getByRole('tab', { name: /^Escolhas/ }).click();
    const toolCard = page.getByRole('region', { name: 'Ferramenta', exact: true });
    // After the master narrowed the trait, the editor asks the server again (PreviewCharacter and PreviewChoices, seen after the save).
    // That answer no longer offers the smiths' tools, so the editor takes the pick back, and the refusal with it.
    // The test holds every such request from the pick's own answer on.
    // It checks the refusal and scans the screen, then lets the requests through and checks what follows.
    // The wait is for the answer to the draft with the pick.
    // An answer to an earlier ask can still arrive, and the page drops it.
    // The notice needs the page to hold an answer with the pick before the master's change.
    const choicesRead = page.waitForResponse((res) => /PreviewChoices/.test(res.url()) && (res.request().postData() ?? '').includes('#tool=proficiency:smiths-tools"'));
    await toolCard.getByRole('radio', { name: /Ferramentas de ferreiro/ }).click();
    await choicesRead;
    let releaseReRead: () => void = () => undefined;
    const reReadReleased = new Promise<void>((resolve) => (releaseReRead = resolve));
    let reReadHeld = false;
    await page.route(/PreviewCharacter|PreviewChoices/, async (route) => {
      reReadHeld = true;
      await reReadReleased;
      await route.continue();
    });
    await updateEntryRPC(m, campaignId, raceKey, 'tableRace', skillTraitRaceBody(['skill:stealth'], ['skill:nature'], ['proficiency:tinkers-tools', 'proficiency:thieves-tools']));
    await page.getByRole('button', { name: 'Salvar ficha' }).click();
    const toolSentence = 'A ferramenta Ferramentas de ferreiro não está em nenhuma das escolhas de ferramenta do personagem.';
    await expect(toolCard.locator('mat-error', { hasText: toolSentence })).toHaveCount(1);
    await expect(page.getByRole('alert').filter({ hasText: 'Veja o passo Escolhas.' })).toHaveCount(1);
    await expect(page.getByRole('tab', { name: /^Escolhas/ })).toContainText('(com erro)');
    await expectScreenPasses(page, `Editor, a recusa de uma ferramenta que nenhuma escolha permite ${where}`);
    // The editor asked again and the request is held. Now it goes through.
    // The smiths' tools leave the pick, and the refusal with them. The step is pending, not in error. The page shows no alert.
    await expect.poll(() => reReadHeld, { message: 'the editor asks the server again after the refused save' }).toBe(true);
    releaseReRead();
    await expect(toolCard.getByRole('radio', { name: /Ferramentas de ferreiro/ })).toHaveCount(0);
    await expect(toolCard.getByText('Falta escolher')).toBeVisible();
    await expect(page.locator('mat-error', { hasText: toolSentence })).toHaveCount(0);
    await expect(page.getByRole('alert')).toHaveCount(0);
    await expect(page.getByRole('tab', { name: /^Escolhas/ })).not.toContainText('(com erro)');
    await expect(page.getByRole('tab', { name: /^Escolhas/ })).toContainText('Escolha pendente');
    // The pick went because the table's lists changed, so the page says so, and the notice passes the scan.
    const tableNote = page.locator('.mr-notice[role="status"]').filter({ hasText: 'O mestre mudou as opções da mesa. As listas foram atualizadas: confira o que você escolheu antes de salvar.' });
    await expect(tableNote).toBeVisible();
    await expectScreenPasses(page, `Editor, a escolha de ferramenta tirada com o aviso do mestre ${where}`);
    await page.unroute(/PreviewCharacter|PreviewChoices/);
    await toolCard.getByRole('radio', { name: /Ferramentas de funileiro/ }).click();
    await expect(page.locator('mat-error', { hasText: toolSentence })).toHaveCount(0);
    // The note stays until the page is left.
    await expect(tableNote).toBeVisible();

    // The master narrows the lists: stealth is in none, and the stored sheet still holds it.
    await changeGuardianSkillListRPC(m, campaignId, guardian, ['skill:athletics', 'skill:nature']);
    await updateEntryRPC(m, campaignId, raceKey, 'tableRace', skillTraitRaceBody(['skill:animal-handling']));
    await leaveAnyway(page, () => open(page, edit));
    skills = await openSkills();
    await expect(skills.getByRole('checkbox', { name: 'Acrobacia', exact: true })).toHaveCount(0);
    await expect(skills.getByRole('checkbox', { name: 'Furtividade', exact: true })).toBeChecked();
    await expect(skills.getByRole('checkbox', { name: 'Furtividade', exact: true })).toBeEnabled();
    // The row reads as the skill's name alone: nothing says the list no longer allows it.
    await expect(skills.locator('.skill__name').filter({ has: page.getByRole('checkbox', { name: 'Furtividade', exact: true }) })).toHaveText(/^\s*Furtividade\s*$/);
    await expectScreenPasses(page, `Editor, uma ficha guardada com uma perícia que nenhuma lista permite ${where}`);

    // The master reads the same sheet with the fit sentence told in the notice of each changed entry (the race and the class), not again
    // in "Pendências de regra"; the player is shown none.
    const fitSentence = 'A perícia Furtividade não cabe em nenhuma das listas de onde o personagem escolhe perícias.';
    const sheet = `/campaigns/${campaignId}/characters/${characterId}`;
    await open(m, sheet);
    await expect(m.getByText(fitSentence)).toHaveCount(2);
    await expect(m.getByRole('note', { name: 'Pendências de regra' }).getByText('Escolha fora das listas.')).toHaveCount(0);
    await expectScreenPasses(m, `Ficha, o aviso do mestre de uma escolha fora das listas ${where}`);
    await open(page, sheet);
    await expect(page.getByText(fitSentence)).toHaveCount(0);
    await expect(page.getByText('Escolha fora das listas.')).toHaveCount(0);

    // A sheet no entry changed since it was saved has no changed-entry notice to tell the sentence: the master is never refused a pick no list places, so it creates
    // an NPC with a skill in no list, and "Pendências de regra" carries "Escolha fora das listas." once.
    const npcBody = icaroSheetWith(guardian, raceKey, ['skill:athletics', 'skill:nature', 'skill:stealth']);
    const npcId = await createSheetRPC(m, campaignId, { ...npcBody, kind: 'CHARACTER_KIND_ENEMY', name: 'Capitão Fora da Lista' });
    const npcSheet = `/campaigns/${campaignId}/characters/${npcId}`;
    await open(m, npcSheet);
    await expect(m.getByRole('note', { name: 'Pendências de regra' }).getByText('Escolha fora das listas.')).toHaveCount(1);
    await expectScreenPasses(m, `Ficha de um NPC, a pendência de uma escolha fora das listas, lida pelo mestre ${where}`);
    // The player reads none of it on the player's own stored sheet, whose picks do not fit: no sentence about the pick left outside the lists.
    await open(page, sheet);
    await expect(page.getByText('Ícaro').first()).toBeVisible();
    await expect(page.getByText('Escolha fora das listas.')).toHaveCount(0);
    await expect(page.getByText(fitSentence)).toHaveCount(0);
    // The one note on the page is the sheet's own open expertise choice from the start (the saved sheet never picked the race trait's expertise):
    // it says that, and it names no pick left outside the lists.
    const ownNote = page.getByRole('note', { name: 'Pendências de regra' });
    await expect(ownNote).toHaveCount(1);
    await expect(ownNote).toContainText('Falta escolher 1 especialização.');
    await expect(ownNote).not.toContainText('Furtividade');
    await expect(ownNote).not.toContainText('lista');
  } finally {
    await masterContext.close();
    await context.close();
  }
}

for (const [scheme, theme] of [['light', 'claro'], ['dark', 'escuro']] as const) {
  for (const width of [390, 768, 1280]) {
    test(`a etapa de perícias com as listas das fontes passa no axe e nas conferências de layout no tema ${theme}, em ${width}px`, { tag: ['@a11y', '@574', '@MR-025', '@RN-23'] }, async ({ browser }) => {
      await scanPickLists(browser, scheme, width);
    });
  }
}

/**
 * A table feat raises a d20 of a check (#757, MR-025): the player types a 3 on a scene check and reads "3 → 12 (feat) + 6 = 18"
 * before sending, then "O d20 de 3 contou como 12: feat." in the result. The feat is on Pensantus's sheet through the API.
 */
async function scanRollMinimumSceneCheck(browser: Browser, colorScheme: 'light' | 'dark', width: number): Promise<void> {
  test.setTimeout(240_000);
  const viewport = { width, height: width >= 768 ? 900 : 844 };
  const master = await browser.newContext({ storageState: authStatePath('Mestre Teste'), colorScheme, viewport, ...featShotScale });
  const player = await browser.newContext({ storageState: authStatePath('Jogador Teste'), colorScheme, viewport });
  const m = await master.newPage();
  const p = await player.newPage();
  const where = `(${colorScheme}, ${width}px)`;
  let campaignId = '';
  try {
    await Promise.all([m.goto('/'), p.goto('/')]);
    const table = await tableForScenes(m, p, `Acessibilidade mínimo cena ${Date.now()}`);
    campaignId = table.campaignId;
    const feat = 'Pé de Vento';
    await giveFeatRPC(m, campaignId, table.characterId, await createEntryRPC(m, campaignId, 'tableFeat', checkMinimumFeatBody(feat)));
    await openSceneRPC(m, campaignId, table.cartId);
    await openSessionPage(p, campaignId);
    await p.getByRole('region', { name: 'Cena: A carroça tombada' }).getByRole('button', { name: 'Rolar Procurar pistas na carroça' }).click();
    const sheet = p.getByRole('dialog', { name: 'Rolar Procurar pistas na carroça' });
    await sheet.getByRole('button', { name: 'Digitar o resultado' }).click();
    await sheet.getByLabel(/Role 1d20 para Investigação/).fill('3');
    await expect(sheet.getByRole('status').filter({ hasText: `3 → 12 (${feat}) + 6 = 18` })).toBeVisible();
    await p.waitForFunction(() => document.getAnimations().every((a) => a.playState !== 'running'));
    await expectScreenPasses(p, `Cena, o d20 digitado com o mínimo da mesa, antes de enviar ${where}`);
    await sheet.getByRole('button', { name: 'Confirmar 3', exact: true }).click();
    await expect(sheet.getByText('Seu total em Investigação')).toBeVisible();
    await expect(sheet.getByText(`d20: 3 → 12 (${feat}) + 6 = 18`)).toBeVisible();
    await expect(sheet.getByText(`O d20 de 3 contou como 12: ${feat}.`)).toBeVisible();
    await expectScreenPasses(p, `Cena, o resultado com o d20 que contou como 12 ${where}`);
  } finally {
    if (campaignId) {
      await endOpenSessionRPC(m, campaignId);
    }
    await master.close();
    await player.close();
  }
}

/**
 * The same feat raises the initiative d20 (a Dexterity check): the master types Pensantus's 3 and reads the total
 * "1d20 (12) + 3 = 15" on the initiative row (Dexterity 16) with "d20: 3 → 12 (feat)" under it. The feat's name is
 * as long as a name may be in the long rows: neither line may run past its row or the screen, and the total stays visible.
 */
async function scanRollMinimumInitiative(browser: Browser, colorScheme: 'light' | 'dark', width: number, feat = 'Pé de Vento'): Promise<void> {
  test.setTimeout(240_000);
  const viewport = { width, height: 900 };
  const master = await browser.newContext({ storageState: authStatePath('Mestre Teste'), colorScheme, viewport, ...featShotScale });
  const player = await browser.newContext({ storageState: authStatePath('Jogador Teste'), colorScheme, viewport });
  const m = await master.newPage();
  const p = await player.newPage();
  const where = `(${colorScheme}, ${width}px)`;
  let campaignId = '';
  try {
    await Promise.all([m.goto('/'), p.goto('/')]);
    const table = await tableForCombat(m, p, `Acessibilidade mínimo iniciativa ${Date.now()}`, false);
    campaignId = table.campaignId;
    await giveFeatRPC(m, campaignId, table.characterId, await createEntryRPC(m, campaignId, 'tableFeat', checkMinimumFeatBody(feat)));
    await m.goto(`/campaigns/${campaignId}/session`);
    await expectStartCombatOffered(m);
    await clickStartCombat(m);
    await expect(m.getByRole('dialog', { name: 'Iniciar combate' })).toBeVisible();
    await m.getByRole('dialog').getByRole('button', { name: 'Iniciar combate' }).click();
    await expect(m.getByText('Os NPCs rolaram sozinhos.')).toBeVisible();
    await m.getByRole('button', { name: 'Digitar pelo jogador' }).click();
    await m.getByLabel(/Resultado do d20 de Pensantus/).fill('3');
    await m.getByRole('button', { name: 'Salvar', exact: true }).click();
    const row = m.locator('li.row', { has: m.locator('[data-testid="raised-note"]') });
    const total = row.getByText('1d20 (12) + 3 = 15', { exact: true });
    const note = row.locator('[data-testid="raised-note"]');
    await expect(total).toBeVisible();
    await expect(total).toContainText('= 15');
    await expect(note).toHaveText(`d20: 3 → 12 (${feat})`);
    // Neither line runs past its row or the screen (a long feature name wraps under the total; it never cuts the total).
    const rowBox = (await row.boundingBox())!;
    for (const [what, line] of [['o total', total], ['a nota', note]] as const) {
      const box = (await line.boundingBox())!;
      expect(box.x + box.width, `${what} passa da borda direita da linha ${where}`).toBeLessThanOrEqual(rowBox.x + rowBox.width + 0.5);
      expect(box.x + box.width, `${what} passa da borda da tela ${where}`).toBeLessThanOrEqual(width);
      expect(box.x, `${what} sai pela esquerda ${where}`).toBeGreaterThanOrEqual(0);
    }
    await expectScreenPasses(m, `Iniciativa do mestre, o d20 que contou como 12 ${where}`);
  } finally {
    if (campaignId) {
      await endOpenSessionRPC(m, campaignId);
    }
    await master.close();
    await player.close();
  }
}

for (const [scheme, width] of [['light', 390], ['dark', 768], ['light', 1280], ['dark', 1280], ['dark', 390], ['light', 768]] as const) {
  const theme = scheme === 'light' ? 'claro' : 'escuro';
  test(`o d20 de um teste que o mínimo da mesa levantou passa no axe e nas conferências de layout no tema ${theme}, em ${width}px`, { tag: ['@a11y', '@MR-025'] }, async ({ browser }) => {
    await scanRollMinimumSceneCheck(browser, scheme, width);
  });
  test(`a iniciativa que o mínimo da mesa levantou passa no axe e nas conferências de layout no tema ${theme}, em ${width}px`, { tag: ['@a11y', '@MR-025'] }, async ({ browser }) => {
    await scanRollMinimumInitiative(browser, scheme, width);
  });
  test(`a iniciativa que o mínimo da mesa levantou, com o nome da característica de 32 letras, cabe na linha no tema ${theme}, em ${width}px`, { tag: ['@a11y', '@MR-025'] }, async ({ browser }) => {
    await scanRollMinimumInitiative(browser, scheme, width, 'Pé de Vento Muito Mais Que Longo');
  });
}

/**
 * The option editor asks for the feature that offers the option (MR-025, RN-23): the set "opção de característica da mesa" with
 * no feature to choose from, the refusal before saving, the chosen feature, the saved option, the refusal of a feature that lost its
 * option list, and what a player reads (the feature named, or the set alone when the server did not send it). On a phone the master only
 * reads. The entries come through the API.
 */
async function scanOptionOfferedBy(browser: Browser, colorScheme: 'light' | 'dark', width: number): Promise<void> {
  test.setTimeout(240_000);
  const mContext = await browser.newContext({ storageState: authStatePath('Mestre Teste'), colorScheme, viewport: { width, height: 900 } });
  const pContext = await browser.newContext({ storageState: authStatePath('Jogador Teste'), colorScheme, viewport: { width, height: 900 } });
  try {
    const m = await mContext.newPage();
    const p = await pContext.newPage();
    await Promise.all([m.goto('/'), p.goto('/')]);
    const campaignId = await campaignWithEmptyPlayer(m, p, `Acessibilidade oferecida por ${Date.now()}`);
    const where = `(${colorScheme}, ${width}px)`;
    const withOptions = (name: string, names: string[]) => ({
      namePt: name,
      descPt: ['Escolha entre as opções da lista.'],
      effects: [{ type: 'choice', choice: 'feature', count: 1 }],
      options: names.map((n) => ({ namePt: n, descPt: [`${n}: um golpe da lista.`] })),
    });
    const subclassBody = (features: Record<string, unknown>[]) => ({
      namePt: 'Guarda do Corvo',
      classKey: 'class:fighter',
      descPt: ['Quem aprendeu a lâmina com os corvos.'],
      levels: [{ level: 3, features }],
    });
    const picking = async () => {
      await open(m, `/campaigns/${campaignId}/content/new/option`);
      await m.getByLabel('Conjunto', { exact: true }).selectOption({ label: 'Opção de característica da mesa' });
      return m.getByLabel('Característica que oferece');
    };

    if (width >= 768) {
      const empty = await picking();
      await expect(empty).toBeDisabled();
      await expect(m.getByRole('link', { name: 'Ver as subclasses da mesa' })).toBeVisible();
      await expectScreenPasses(m, `Editor de opção, nenhuma característica com lista de opções ${where}`);
      // A save with nothing to choose from is refused at the field, and the focus goes to the link (a disabled select takes none).
      await m.getByRole('button', { name: 'Salvar opção' }).click();
      await expect(m.getByText('Escolha a característica que oferece a opção.')).toBeVisible();
      await expect(m.getByRole('link', { name: 'Ver as subclasses da mesa' })).toBeFocused();
      // Another set has no such field.
      await m.getByLabel('Conjunto', { exact: true }).selectOption({ label: 'Invocação mística' });
      await expect(m.getByLabel('Característica que oferece')).toHaveCount(0);
    }

    const subclass = await createSubclassRPC(m, campaignId, subclassBody([withOptions('Truques de lâmina', ['Corte baixo', 'Finta', 'Recuo']), { namePt: 'Sem lista', descPt: ['Só texto.'] }]));
    const half = halfCasterBody();
    (half.levels as Record<string, unknown>[])[1].features = [withOptions('Votos do Vale', ['Voto da lua', 'Voto do rio'])];
    await createClassRPC(m, campaignId, half);
    const subclassEntry = (await listEntries(m, campaignId)).find((e) => e.key === subclass)!;
    const feature = subclassEntry.tableSubclass.levels[0].features[0].key as string;

    if (width >= 768) {
      const field = await picking();
      await m.getByRole('button', { name: 'Salvar opção' }).click();
      await expect(m.getByText('Escolha a característica que oferece a opção.')).toBeVisible();
      await expect(field).toBeFocused();
      await expectScreenPasses(m, `Editor de opção, a característica a escolher e a recusa antes de salvar ${where}`);
      await field.selectOption({ label: 'Truques de lâmina · nível 3 · 3 opções' });
      await m.getByLabel('Nome da opção').fill('Golpe do Corvo');
      await expect(m.getByText('Guarda do Corvo · subclasse de Guerreiro · nível 3')).toBeVisible();
      await expectScreenPasses(m, `Editor de opção, a característica escolhida ${where}`);
    }

    const option = await createEntryRPC(m, campaignId, 'tableOption', {
      namePt: 'Golpe do Corvo',
      descPt: ['Depois de acertar, você salta para trás 1,5 m sem provocar ataque de oportunidade.'],
      set: 'table_feature',
      offeredBy: feature,
    });
    await createEntryRPC(m, campaignId, 'tableOption', { namePt: 'Olhar de Brasa', descPt: ['Você enxerga no escuro.'], set: 'invocation' });

    if (width >= 768) {
      await open(m, entryRoute(campaignId, option));
      await expect(m.getByLabel('Característica que oferece')).toHaveValue(feature);
      await expect(m.getByRole('link', { name: 'Abrir Guarda do Corvo' })).toBeVisible();
      await expect(m.locator('.preview')).toContainText('Truques de lâmina (Guarda do Corvo, Guerreiro 3)');
      await expectScreenPasses(m, `Editor de opção, uma opção salva ${where}`);
      // A feature loses its option list while the form is open: the server refuses and the refusal lands at the field, with the choice kept.
      const ashes = await createSubclassRPC(m, campaignId, { ...subclassBody([withOptions('Brasas', ['Brasa viva', 'Cinza fria'])]), namePt: 'Guarda de Cinza' });
      const stale = await picking();
      await stale.selectOption({ label: 'Brasas · nível 3 · 2 opções' });
      await m.getByLabel('Nome da opção').fill('Golpe de Cinza');
      const current = (await listEntries(m, campaignId)).find((e) => e.key === ashes)!;
      const update = await callRPC(m, 'meurpg.rules.v1.TableContentService/UpdateTableEntry', {
        campaignId,
        key: ashes,
        expectedRevision: current.revision,
        tableSubclass: { ...subclassBody([{ namePt: 'Brasas', descPt: ['Agora sem lista.'] }]), namePt: 'Guarda de Cinza' },
      });
      expect(update.ok(), await update.text()).toBeTruthy();
      await m.getByRole('button', { name: 'Salvar opção' }).click();
      await expect(m.getByLabel('Característica que oferece')).toHaveAttribute('aria-invalid', 'true');
      await expect(m.getByText('Esta característica não existe mais ou não tem lista de opções. Escolha outra.')).toBeVisible();
      await expect(m.getByLabel('Característica que oferece')).toBeFocused();
      await expect(m.getByText('Entra na lista com')).toHaveCount(0);
      await expectScreenPasses(m, `Editor de opção, a recusa da característica que perdeu a lista ${where}`);
    } else {
      await open(m, entryRoute(campaignId, option));
      await expect(m.getByText('Para criar ou editar, abra o conteúdo da mesa no notebook.')).toBeVisible();
      await expectScreenPasses(m, `Opção lida pelo mestre no celular ${where}`);
    }

    // The player reads the feature that offers the option, and the set alone when the copy has no offering feature.
    await open(p, `/campaigns/${campaignId}/content?kind=options`);
    await expect(p.getByText('Golpe do Corvo').first()).toBeVisible();
    await expect(p.getByText('Opção de Truques de lâmina (Guarda do Corvo)')).toBeVisible();
    await expectScreenPasses(p, `Opções, vistas por um jogador ${where}`);
    // This rewrites the response: the server sends no `offeredBy` when the feature is hidden to the player, and a test world cannot
    // make a player read an option while its subclass is hidden (only a sheet holding the option does, and it holds the subclass too).
    // The Go tests cover the server; this screen covers what the page draws without the key.
    await p.route('**/meurpg.rules.v1.TableContentService/ListTableEntries', async (route) => {
      const res = await route.fetch();
      const body = await res.json();
      for (const e of body.entries ?? []) {
        if (e.tableOption) {
          e.tableOption.offeredBy = '';
        }
      }
      await route.fulfill({ response: res, json: body });
    });
    await open(p, `/campaigns/${campaignId}/content?kind=options`);
    await expect(p.getByText('Opção de característica da mesa').first()).toBeVisible();
    await expectScreenPasses(p, `Opções, vistas por um jogador, sem a característica que as oferece ${where}`);
  } finally {
    await Promise.all([mContext.close(), pContext.close()]);
  }
}

test('as rolagens no editor de efeitos passam no axe e nas conferências de layout no tema claro, no desktop', { tag: ['@a11y', '@MR-025', '@RN-23'] }, async ({ browser }) => {
  await scanRollEffects(browser, 'light', 1280);
});

test('as rolagens no editor de efeitos passam no axe e nas conferências de layout no tema escuro, no desktop de 1024', { tag: ['@a11y', '@MR-025'] }, async ({ browser }) => {
  await scanRollEffects(browser, 'dark', 1024);
});

test('as rolagens lidas pelo mestre e pelo jogador passam no axe e nas conferências de layout no tema claro, no celular', { tag: ['@a11y', '@MR-025', '@RN-23'] }, async ({ browser }) => {
  await scanRollEffects(browser, 'light', 390);
});

test('a opção que pede a característica passa no axe e nas conferências de layout no tema claro, no desktop', { tag: ['@a11y', '@MR-025', '@RN-23'] }, async ({ browser }) => {
  await scanOptionOfferedBy(browser, 'light', 1280);
});

test('a opção que pede a característica passa no axe e nas conferências de layout no tema escuro, no desktop de 1024', { tag: ['@a11y', '@MR-025'] }, async ({ browser }) => {
  await scanOptionOfferedBy(browser, 'dark', 1024);
});

test('a opção que pede a característica passa no axe e nas conferências de layout no tema escuro, no celular', { tag: ['@a11y', '@MR-025', '@RN-23'] }, async ({ browser }) => {
  await scanOptionOfferedBy(browser, 'dark', 390);
});

// The editor of what a creature commanded by its owner's bonus action brings (#874): a feat's spell change "Dano extra"
// with its dice filled, and a feature's summon with "Com o bônus do dono" that a spell slot also pays. A phone reads the
// entry; a tablet and a computer edit it.
async function scanOwnerBonusEditors(browser: Browser, colorScheme: 'light' | 'dark'): Promise<void> {
  const context = await browser.newContext({ storageState: authStatePath('Mestre Teste'), colorScheme, viewport: { width: 390, height: 844 } });
  const m = await context.newPage();
  const scanWidths = async (screen: string, route: string, edits: () => Locator) => {
    for (const width of [390, 768, 1280]) {
      await m.setViewportSize({ width, height: width < 768 ? 844 : 900 });
      await open(m, route);
      await expect(width < 768 ? m.getByText('Para criar ou editar, abra o conteúdo da mesa no notebook.') : edits()).toBeVisible();
      await expectScreenPasses(m, `${screen} (${colorScheme}, ${width}px)`);
    }
  };
  try {
    await m.goto('/');
    const campaignId = await masterCampaign(m, `Acessibilidade bônus do dono ${Date.now()}`);
    const feat = await createEntryRPC(m, campaignId, 'tableFeat', {
      namePt: 'Chama Teimosa',
      descPt: ['As suas magias de dano queimam um pouco mais.'],
      effects: [{ type: 'spell_modifier', appliesTo: 'damage_spell', spellChange: 'bonus_damage', dice: '2', diceSides: 6 }],
    });
    await scanWidths('Editor de talento, o dano extra de uma magia em dados', entryRoute(campaignId, feat), () => m.getByLabel('Lados do dado', { exact: true }));
    await expect(m.getByLabel('Dados (quantos)', { exact: true })).toHaveValue('2');
    await expect(m.getByLabel('Lados do dado', { exact: true })).toHaveValue('6');
    await expect(m.getByLabel('O que muda na magia').locator('option:checked')).toHaveText('Dano extra');

    const creature = await createEntryRPC(m, campaignId, 'tableCreature', creatureBody());
    const feature = await createEntryRPC(m, campaignId, 'tableClassFeature', {
      namePt: 'Canhão de Guarda',
      descPt: ['Um companheiro atende ao seu chamado.'],
      classKey: 'class:druid',
      level: 1,
      effects: [{ type: 'resource', resource: 'cargas', max: '1', recharge: 'long_rest' }],
      summon: {
        creatureKeys: [creature],
        count: '1',
        maxLive: 1,
        resourceKey: 'cargas',
        slotMinLevel: 2,
        commandRangeFt: 60,
        turnMode: 'TABLE_SUMMON_TURN_MODE_OWNER_BONUS_ACTION',
        replaces: 'TABLE_SUMMON_REPLACES_NONE',
      },
    });
    const bonus = () => m.locator('app-summon-block').getByRole('radio', { name: /Com o bônus do dono/ });
    await scanWidths('Editor de característica, a invocação comandada pela ação bônus', entryRoute(campaignId, feature), () => m.locator('app-summon-block label', { hasText: 'Com o bônus do dono' }));
    await expect(bonus()).toBeChecked();
  } finally {
    await context.close();
  }
}

for (const [colorScheme, theme] of [['light', 'claro'], ['dark', 'escuro']] as const) {
  test(`o dano extra em dados e a invocação comandada pela ação bônus no editor passam no axe e nas conferências de layout no tema ${theme}`, { tag: ['@a11y', '@MR-025', '@RN-23'] }, async ({ browser }) => {
    test.setTimeout(240_000);
    await scanOwnerBonusEditors(browser, colorScheme);
  });
}
