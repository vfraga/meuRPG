// A table for the scripts: a master and three players at level 3 (wizard, druid, warlock), in a new campaign.
import { character, join, key } from './lib.mjs';
export const SHEETS = {
  P1: { name: 'Pensantus', race: 'race:gnome', subrace: 'subrace:rock-gnome', cls: 'class:wizard', sub: 'subclass:evocation', scores: [8, 14, 13, 15, 12, 10], skills: ['skill:investigation', 'skill:insight'],
    more: { cantripKeys: ['spell:fire-bolt', 'spell:light', 'spell:mage-hand'], knownSpellKeys: ['spell:magic-missile', 'spell:shield', 'spell:sleep', 'spell:detect-magic', 'spell:mage-armor', 'spell:burning-hands', 'spell:scorching-ray', 'spell:web', 'spell:misty-step', 'spell:invisibility'], preparedSpellKeys: ['spell:magic-missile', 'spell:shield', 'spell:sleep', 'spell:scorching-ray', 'spell:misty-step'], weaponKeys: ['equipment:dagger'] } },
  P2: { name: 'Sálvia', race: 'race:elf', subrace: 'subrace:high-elf', cls: 'class:druid', sub: 'subclass:land', scores: [10, 14, 13, 12, 15, 8], skills: ['skill:perception', 'skill:survival'], bg: ['skill:nature', 'skill:medicine'],
    more: { cantripKeys: ['spell:guidance', 'spell:produce-flame'], preparedSpellKeys: ['spell:entangle', 'spell:cure-wounds', 'spell:healing-word', 'spell:enhance-ability'], weaponKeys: ['equipment:scimitar'] } },
  P3: { name: 'Toren', race: 'race:human', cls: 'class:warlock', sub: 'subclass:fiend', scores: [8, 13, 14, 10, 12, 15], skills: ['skill:deception', 'skill:arcana'], bg: ['skill:persuasion', 'skill:intimidation'],
    more: { cantripKeys: ['spell:eldritch-blast', 'spell:chill-touch'], knownSpellKeys: ['spell:hellish-rebuke', 'spell:charm-person', 'spell:invisibility', 'spell:misty-step'], weaponKeys: ['equipment:dagger'], armorKey: 'equipment:leather-armor' } },
};
export async function party(ppl, name, { start = true, who = ['P1', 'P2', 'P3'], dice } = {}) {
  const { M } = ppl;
  const id = (await M.must('campaigns.v1.CampaignService/CreateCampaign', { name, xpMode: 'XP_MODE_ENEMIES', idempotencyKey: key() }, { quiet: true })).campaign.id;
  const ch = {};
  await Promise.all(who.map(async (w) => {
    await join(M, ppl[w], id);
    const r = await character(ppl[w], id, SHEETS[w]);
    if (!r.ok) throw new Error(`${w}: ${r.why}`);
    ch[w] = r.b.character.id;
  }));
  if (dice) await M.must('campaigns.v1.CampaignService/SetCampaignDiceMode', { campaignId: id, mode: dice });
  if (start) await M.must('play.v1.PlayService/StartGameSession', { campaignId: id, idempotencyKey: key() });
  return { id, ch };
}
