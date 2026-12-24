import { expect, type Locator, type Page } from '@playwright/test';

import { callRPC, type CharacterBuild } from './support';

// Setup for "Preparar magias" (#1125): a druid of the Circle of the Land, the master's long rest and the list's RPCs.

/** A human Druid 3 of the Circle of the Land: Wisdom 16, so 6 prepared spells, and 2 the circle always prepares. */
export const folhaverde: CharacterBuild = {
  name: 'Folhaverde',
  raceKey: 'race:human',
  race: 'Humano',
  classKey: 'class:druid',
  class: 'Druida',
  subclassKey: 'subclass:land',
  subclass: 'Círculo da Terra',
  level: 3,
  backgroundKey: 'background:acolyte',
  backgroundSkillKeys: [],
  backgroundSkills: [],
  extraSkillKeys: ['skill:nature', 'skill:perception'],
  extraSkills: ['Natureza', 'Percepção'],
  scores: { for: 10, des: 14, con: 13, int: 12, sab: 15, car: 8 },
};
export const folhaverdeSheet = {
  featureChoiceKeys: ['feature:circle-of-the-land-forest', 'feature:bonus-cantrip=spell:mending'],
  preparedSpellKeys: ['spell:entangle', 'spell:goodberry'],
};

export async function takeLongRestRPC(master: Page, campaignId: string): Promise<void> {
  const res = await callRPC(master, 'meurpg.play.v1.ResourceService/TakeRest', {
    campaignId,
    kind: 'REST_KIND_LONG',
    idempotencyKey: crypto.randomUUID(),
  });
  expect(res.ok(), await res.text()).toBeTruthy();
}

export async function preparedOfRPC(page: Page, campaignId: string, characterId: string): Promise<{ revision: number; keys: string[] }> {
  const res = await callRPC(page, 'meurpg.characters.v1.CharacterService/GetCharacter', { campaignId, characterId });
  expect(res.ok(), await res.text()).toBeTruthy();
  const { character } = await res.json();
  return { revision: character.revision, keys: character.sheet.full.preparedSpellKeys ?? [] };
}

export function setPreparedRPC(page: Page, campaignId: string, characterId: string, revision: number, keys: string[]) {
  return callRPC(page, 'meurpg.characters.v1.CharacterService/SetPreparedSpells', {
    campaignId,
    characterId,
    revision,
    preparedSpellKeys: keys,
  });
}

/** The row of a spell in the sheet "Preparar magias". */
export const spellRow = (sheet: Locator, name: string): Locator => sheet.locator('label.row__main').filter({ hasText: name });

/** Finds a spell with the one search over every level, marks or unmarks it, and clears the search. */
export async function toggleSpell(sheet: Locator, name: string): Promise<void> {
  const search = sheet.getByLabel('Buscar magia');
  await search.fill(name);
  await spellRow(sheet, name).click();
  await search.fill('');
}
