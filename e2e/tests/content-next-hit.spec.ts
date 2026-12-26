import { expect } from '@playwright/test';
import { test } from './diagnostics';

import { createEntryRPC, entryRoute, hitModifier, hitSpellBody, listEntriesJSON } from './content-support';
import { pickRadio } from './move-support';
import { campaignWithEmptyPlayer } from './table-rules-support';
import { newSignedInContext } from './support';

test.describe.configure({ timeout: 150_000 });

// #577: "Efeito no próximo golpe" of a table spell, through the editor and the read view. The spell is made on the screen; what the
// server kept is read back through the API, and a player reads it on the spell's page.

test(
  'o mestre cria uma magia com efeito no próximo golpe, recarrega e a lê como o jogador @MR-025',
  { tag: ['@MR-025', '@RN-23'] },
  async ({ browser }) => {
    const master = await newSignedInContext(browser, 'Mestre Teste');
    const player = await newSignedInContext(browser, 'Jogador Teste');
    try {
      const m = await master.newPage();
      const p = await player.newPage();
      await Promise.all([m.goto('/'), p.goto('/')]);
      const campaignId = await campaignWithEmptyPlayer(m, p, `Próximo golpe ${Date.now()}`);

      await m.goto(`/campaigns/${campaignId}/content/new/spell`);
      await m.getByLabel('Nome', { exact: true }).fill('Geada no Punho');
      await m.getByLabel('Nível da magia').selectOption({ label: '2º círculo' });
      await m.getByLabel('Tempo de conjuração').selectOption({ label: 'Ação bônus' });
      await m.getByLabel('Alcance', { exact: true }).selectOption({ label: 'Pessoal' });
      await m.getByLabel('Duração', { exact: true }).selectOption({ label: 'Por um tempo' });
      await m.getByRole('switch', { name: 'Concentração' }).click();
      await pickRadio(m, 'Só quem conjura');
      await m.getByLabel('Descrição').fill('O frio sobe pelo braço e fica preso no punho até o próximo golpe de perto.');

      // A spell that lasts keeps the effect: the switch is on offer, and the four triggers come with it.
      const block = m.locator('app-hit-effect-block');
      const toggle = block.getByRole('switch', { name: 'Efeito no próximo golpe' });
      await expect(toggle).toBeEnabled();
      await toggle.click();
      await expect(toggle).toHaveAttribute('aria-checked', 'true');
      await pickRadio(block, 'Próximo golpe corpo a corpo');
      // "Só quem conjura" is the target: the marked target needs one creature, so its card says so.
      await expect(block.getByRole('radio', { name: /^Cada golpe no alvo marcado/ })).toBeDisabled();
      await block.getByLabel('Dados', { exact: true }).fill('2');
      await block.getByLabel('Dado', { exact: true }).selectOption({ label: 'd8' });
      await block.getByLabel('A mais por nível').fill('1');
      await block.getByLabel('No máximo').fill('5');
      await block.getByLabel('Tipo de dano').selectOption({ label: 'Frio' });
      await block.getByLabel('Habilidade').selectOption({ label: 'Força' });
      await block.getByLabel('Se falhar, fica').selectOption({ label: 'Impedido' });
      await block.getByLabel('Por quanto tempo').selectOption({ label: 'Até o fim do próximo turno do alvo' });

      const preview = m.getByRole('complementary', { name: 'Como os jogadores veem' });
      await expect(preview).toContainText('No próximo golpe corpo a corpo: +2d8 frio, +1d8 por nível acima do 2º, até 5d8.');
      await expect(preview).toContainText('O alvo faz um teste de resistência de Força; se falhar, fica Impedido até o fim do próximo turno dele.');

      await m.getByRole('button', { name: 'Salvar magia' }).click();
      await expect(m.getByText('A magia Geada no Punho foi salva.')).toBeVisible();
      await expect(m).toHaveURL(/\/content\/entries\//);

      // What the server kept is what the form said.
      const stored = (await listEntriesJSON(m, campaignId)).entries!.find((e) => e.namePt === 'Geada no Punho')!;
      expect(stored.tableSpell.concentration).toBe(true);
      expect(stored.tableSpell.effect.modifiers).toHaveLength(1);
      expect(stored.tableSpell.effect.modifiers[0]).toMatchObject({
        kind: 'TABLE_EFFECT_MODIFIER_KIND_WEAPON_HIT_DAMAGE',
        trigger: 'TABLE_HIT_TRIGGER_NEXT_MELEE_HIT',
        die: 8,
        dice: 2,
        perSlotDice: 1,
        maxDice: 5,
        damageType: 'damage-type:cold',
        save: 'str',
        onFailConditions: ['condition:restrained'],
        conditionDuration: 'TABLE_HIT_CONDITION_DURATION_UNTIL_END_OF_NEXT_TURN',
      });

      // After a reload the block is on with the same values.
      await m.reload();
      await expect(m.getByLabel('Nome', { exact: true })).toHaveValue('Geada no Punho');
      await expect(block.getByRole('switch', { name: 'Efeito no próximo golpe' })).toHaveAttribute('aria-checked', 'true');
      await expect(block.getByRole('radio', { name: /^Próximo golpe corpo a corpo/ })).toBeChecked();
      await expect(block.getByLabel('Dados', { exact: true })).toHaveValue('2');
      await expect(block.getByLabel('Dado', { exact: true })).toHaveValue('8');
      await expect(block.getByLabel('A mais por nível')).toHaveValue('1');
      await expect(block.getByLabel('No máximo')).toHaveValue('5');
      await expect(block.getByLabel('Tipo de dano')).toHaveValue('damage-type:cold');
      await expect(block.getByLabel('Habilidade')).toHaveValue('str');
      await expect(block.getByLabel('Se falhar, fica')).toHaveValue('condition:restrained');
      await expect(block.getByLabel('Por quanto tempo')).toHaveValue('next_turn');

      // A player reads the section, the chips, the sentence and who sees the effect.
      await p.goto(m.url());
      await expect(p.getByRole('heading', { name: 'Efeito no próximo golpe' })).toBeVisible();
      await expect(p.getByText('Em quem conjura: o próximo golpe corpo a corpo, por até 1 minuto.')).toBeVisible();
      await expect(p.getByText('+2d8 frio', { exact: true })).toBeVisible();
      await expect(p.getByText('+1d8 por nível acima do 2º, até 5d8', { exact: true })).toBeVisible();
      await expect(p.getByText('O alvo faz um teste de resistência de Força; se falhar, fica Impedido até o fim do próximo turno dele.')).toBeVisible();
      await expect(p.getByText('Quem vê o efeito')).toBeVisible();
      await expect(p.getByText('Só quem conjura e você')).toBeVisible();
    } finally {
      await Promise.all([master.close(), player.close()]);
    }
  },
);

test('a recusa do efeito no próximo golpe volta no campo, e a magia só salva depois de corrigir @MR-025', { tag: ['@MR-025', '@RN-23'] }, async ({ browser }) => {
  const master = await newSignedInContext(browser, 'Mestre Teste');
  const player = await newSignedInContext(browser, 'Jogador Teste');
  try {
    const m = await master.newPage();
    const p = await player.newPage();
    await Promise.all([m.goto('/'), p.goto('/')]);
    const campaignId = await campaignWithEmptyPlayer(m, p, `Próximo golpe recusa ${Date.now()}`);
    const key = await createEntryRPC(m, campaignId, 'tableSpell', hitSpellBody('Geada no Punho'));

    await m.goto(entryRoute(campaignId, key));
    const block = m.locator('app-hit-effect-block');
    await expect(m.getByLabel('Nome', { exact: true })).toHaveValue('Geada no Punho');

    // An empty cap is no limit: the spell saves with it, and the field says so.
    await expect(block.getByText('1 a 20; vazio: sem limite')).toBeVisible();

    // Every number out of its range is the form's own refusal, all at once, at its field; none of them reaches the server, and what was typed stays.
    const dice = block.getByLabel('Dados', { exact: true });
    const fieldNote = (label: string, note: string) => block.getByLabel(label, { exact: true }).locator('xpath=ancestor::app-text-field').getByText(note, { exact: true });
    await dice.fill('0');
    await block.getByLabel('A mais por nível').fill('7');
    await block.getByLabel('No máximo').fill('30');
    await m.getByRole('button', { name: 'Salvar magia' }).click();
    await expect(dice).toHaveAttribute('aria-invalid', 'true');
    await expect(fieldNote('Dados', 'De 1 a 10 dados.')).toBeVisible();
    await expect(fieldNote('A mais por nível', 'De 0 a 5 por nível.')).toBeVisible();
    await expect(fieldNote('No máximo', 'De 1 a 20 dados.')).toBeVisible();
    await expect(m.getByRole('alert').filter({ hasText: 'Não foi possível salvar a magia.' })).toContainText('3 campos precisam de ajuste');
    await expect(dice).toHaveValue('0');

    // The saved spell still has the old dice.
    const stored = (await listEntriesJSON(m, campaignId)).entries!.find((e) => e.namePt === 'Geada no Punho')!;
    expect(stored.tableSpell.effect.modifiers[0].dice).toBe(2);

    // Fixed, with the cap left empty, it saves with no limit.
    await dice.fill('3');
    await block.getByLabel('A mais por nível').fill('1');
    await block.getByLabel('No máximo').fill('');
    await m.getByRole('button', { name: 'Salvar magia' }).click();
    await expect(m.getByText('A magia Geada no Punho foi salva.')).toBeVisible();
    await expect(dice).not.toHaveAttribute('aria-invalid', 'true');
    const saved = (await listEntriesJSON(m, campaignId)).entries!.find((e) => e.namePt === 'Geada no Punho')!;
    expect(saved.tableSpell.effect.modifiers[0].dice).toBe(3);
    expect(saved.tableSpell.effect.modifiers[0].maxDice ?? 0).toBe(0);
  } finally {
    await Promise.all([master.close(), player.close()]);
  }
});

test('o mestre escolhe quem vê o efeito do próximo golpe e o que os outros leem, e a magia volta como ele a salvou @MR-025', { tag: ['@MR-025', '@RN-23'] }, async ({ browser }) => {
  const master = await newSignedInContext(browser, 'Mestre Teste');
  const player = await newSignedInContext(browser, 'Jogador Teste');
  try {
    const m = await master.newPage();
    const p = await player.newPage();
    await Promise.all([m.goto('/'), p.goto('/')]);
    const campaignId = await campaignWithEmptyPlayer(m, p, `Próximo golpe quem vê ${Date.now()}`);
    const key = await createEntryRPC(
      m,
      campaignId,
      'tableSpell',
      hitSpellBody('Sinal da Presa', { trigger: 'TABLE_HIT_TRIGGER_MARKED_TARGET', die: 6, dice: 1, perSlotDice: 0, maxDice: 0, damageType: '', save: '', onFailConditions: [], conditionDuration: '' }, { target: { kind: 'TABLE_SPELL_TARGET_KIND_CREATURE' }, range: { kind: 'SPELL_RANGE_KIND_RANGED', distanceFt: 90 } }),
    );

    await m.goto(entryRoute(campaignId, key));
    const card = m.locator('app-hit-audience');
    await expect(card.getByRole('heading', { name: 'Quem vê o efeito' })).toBeVisible();
    // Stored with the audience unset: the caster alone.
    await expect(card.getByRole('radio', { name: /^Só quem conjura e você/ })).toBeChecked();
    await pickRadio(card, 'Todos na mesa');
    await expect(card.getByText('Os outros leem só o nome da marca no alvo.')).toBeVisible();
    await card.getByLabel('O que os outros jogadores leem').fill('Sinal da Presa');
    await expect(card.getByText('No alvo marcado, na ordem. Nunca os dados. 14 de 30')).toBeVisible();
    await m.getByRole('button', { name: 'Salvar magia' }).click();
    await expect(m.getByText('A magia Sinal da Presa foi salva.')).toBeVisible();

    const stored = (await listEntriesJSON(m, campaignId)).entries!.find((e) => e.namePt === 'Sinal da Presa')!;
    expect(stored.tableSpell.effect.visibility).toBe('TABLE_EFFECT_AUDIENCE_PUBLIC');
    expect(stored.tableSpell.effect.playerLabelPt).toBe('Sinal da Presa');

    await m.reload();
    await expect(card.getByRole('radio', { name: /^Todos na mesa/ })).toBeChecked();
    await expect(card.getByLabel('O que os outros jogadores leem')).toHaveValue('Sinal da Presa');

    // A player reads who sees the effect (the table), never the label the master wrote for the others.
    await p.goto(entryRoute(campaignId, key));
    await expect(p.getByText('Quem vê o efeito')).toBeVisible();
    await expect(p.getByText('Todos na mesa')).toBeVisible();
    await expect(p.getByText('Só quem conjura e você')).toHaveCount(0);
    await expect(p.getByText('Sinal da Presa', { exact: true })).toHaveCount(1); // the title only
  } finally {
    await Promise.all([master.close(), player.close()]);
  }
});

test('com os dois blocos ligados, cada cabeçalho se resume e uma concentração acaba os dois, e a leitura começa pelo nível @MR-025', { tag: ['@MR-025', '@RN-23'] }, async ({ browser }) => {
  const master = await newSignedInContext(browser, 'Mestre Teste');
  const player = await newSignedInContext(browser, 'Jogador Teste');
  try {
    const m = await master.newPage();
    const p = await player.newPage();
    await Promise.all([m.goto('/'), p.goto('/')]);
    const campaignId = await campaignWithEmptyPlayer(m, p, `Próximo golpe dois blocos ${Date.now()}`);
    const key = await createEntryRPC(
      m,
      campaignId,
      'tableSpell',
      hitSpellBody('Chama Gêmea', { save: '', onFailConditions: [], conditionDuration: '', damageType: 'damage-type:radiant', die: 6, dice: 1, maxDice: 6 }, { effect: { visibility: 'TABLE_EFFECT_AUDIENCE_OWNER', conditions: ['condition:blinded'], modifiers: [hitModifier({ save: '', onFailConditions: [], conditionDuration: '', damageType: 'damage-type:radiant', die: 6, dice: 1, maxDice: 6 })] } }),
    );
    await m.goto(entryRoute(campaignId, key));
    const block = m.locator('app-hit-effect-block');
    await expect(block.getByRole('switch', { name: 'Efeito no próximo golpe' })).toHaveAttribute('aria-checked', 'true');
    await expect(block.locator('.head .mr-tag')).toHaveText('+1d6 radiante no próximo golpe corpo a corpo');
    await expect(block.getByText('Uma concentração: quando acaba, os dois efeitos acabam juntos.')).toBeVisible();
    await expect(m.locator('app-spell-effect .summary')).toContainText('em quem conjura');
    // The audience is asked once, inside the targets' block: no second card beside the preview.
    await expect(m.locator('app-hit-audience')).toHaveCount(0);
    // What a player reads starts with the level and the school.
    const preview = m.getByRole('complementary', { name: 'Como os jogadores veem' });
    await expect(preview.getByText('Nível', { exact: true })).toBeVisible();
    await expect(preview.getByText('2º círculo, evocação')).toBeVisible();
    await p.goto(m.url());
    await expect(p.getByText('2º círculo, evocação')).toBeVisible();
  } finally {
    await Promise.all([master.close(), player.close()]);
  }
});

test('o mestre faz o efeito do alvo marcado valer também em ataque de magia, e o jogador lê @MR-025', { tag: ['@MR-025', '@RN-23'] }, async ({ browser }) => {
  const master = await newSignedInContext(browser, 'Mestre Teste');
  const player = await newSignedInContext(browser, 'Jogador Teste');
  try {
    const m = await master.newPage();
    const p = await player.newPage();
    await Promise.all([m.goto('/'), p.goto('/')]);
    const campaignId = await campaignWithEmptyPlayer(m, p, `Próximo golpe com magia ${Date.now()}`);
    const key = await createEntryRPC(
      m,
      campaignId,
      'tableSpell',
      hitSpellBody('Selo de Penumbra', { save: '', onFailConditions: [], conditionDuration: '' }, { target: { kind: 'TABLE_SPELL_TARGET_KIND_CREATURE' }, range: { kind: 'SPELL_RANGE_KIND_RANGED', distanceFt: 60 } }),
    );

    await m.goto(entryRoute(campaignId, key));
    await expect(m.getByLabel('Nome', { exact: true })).toHaveValue('Selo de Penumbra');
    const block = m.locator('app-hit-effect-block');
    const row = block.locator('app-check-row', { hasText: 'Vale também em ataque de magia' });
    const box = block.getByRole('checkbox', { name: /^Vale também em ataque de magia/ });
    await pickRadio(block, 'Cada golpe no alvo marcado');
    await expect(box).not.toBeChecked();
    await row.click();
    await expect(box).toBeChecked();
    const preview = m.getByRole('complementary', { name: 'Como os jogadores veem' });
    await expect(preview).toContainText('Em cada golpe com arma ou ataque de magia no alvo marcado:');

    await m.getByRole('button', { name: 'Salvar magia' }).click();
    await expect(m.getByText('A magia Selo de Penumbra foi salva.')).toBeVisible();
    const stored = (await listEntriesJSON(m, campaignId)).entries!.find((e) => e.namePt === 'Selo de Penumbra')!;
    expect(stored.tableSpell.effect.modifiers[0]).toMatchObject({ trigger: 'TABLE_HIT_TRIGGER_MARKED_TARGET', spellAttacks: true });

    await m.reload();
    await expect(m.getByLabel('Nome', { exact: true })).toHaveValue('Selo de Penumbra');
    await expect(box).toBeChecked();
    // The row belongs to the marked target alone.
    await pickRadio(block, 'Cada golpe enquanto durar');
    await expect(block.getByRole('radio', { name: /^Cada golpe enquanto durar/ })).toBeChecked();
    await expect(row).toHaveCount(0);

    await p.goto(entryRoute(campaignId, key));
    await expect(p.getByText('Em quem conjura: cada golpe com arma ou ataque de magia no alvo marcado, por até 1 minuto.')).toBeVisible();
  } finally {
    await Promise.all([master.close(), player.close()]);
  }
});
