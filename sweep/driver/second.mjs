// The second look: each script makes its own campaign, with the same table (own artificer, druid, warlock, wizard; a fighter and a cleric on request).
import { character, join, key, note } from './lib.mjs';
import { SHEETS } from './party.mjs';
import { table, P, F, S, C, TC, X, g as G, fight } from './evening.mjs';
process.on('uncaughtException', (e) => { console.log('STOP', (e.stack ?? e.message).split('\n').slice(0, 3).join(' | ').slice(0, 420)); process.exit(1); });
export const NAMES = { A: 'Dorn', B: 'Brena', D: 'Sálvia', W: 'Toren', Z: 'Pensantus', L: 'Ivo' };
const feat = (namePt, more = {}) => ({ namePt, descPt: [`${namePt}: texto da mesa.`], ...more });
export async function artificer(M, id) {
  const g = G(id); const rows = Array.from({ length: 20 }, (_, i) => ({ profBonus: 2 + Math.floor(i / 4), cantripsKnown: 2, features: [], slots: i < 2 ? [2, 0, 0, 0, 0, 0, 0, 0, 0] : i < 4 ? [3, 0, 0, 0, 0, 0, 0, 0, 0] : [4, 2, 0, 0, 0, 0, 0, 0, 0] }));
  const inf = (n, accepts) => feat(n, { infusion: { accepts, effect: 'INFUSION_EFFECT_ITEM_BONUS', bonusSteps: [{ classLevel: 2, bonus: 1 }] } });
  rows[0].features = [feat('Mãos de oficina')]; rows[1].features = [feat('Gravar um item', { effects: [{ type: 'choice', choice: 'feature', count: 2 }], infusionRule: { limitSteps: [{ classLevel: 2, active: 1 }, { classLevel: 5, active: 2 }] }, options: [inf('Lâmina gravada', 'INFUSION_ACCEPTS_WEAPON'), inf('Couro gravado', 'INFUSION_ACCEPTS_ARMOR'), inf('Broquel gravado', 'INFUSION_ACCEPTS_SHIELD')] })];
  rows[4].features = [feat('Golpes em série', { effects: [{ type: 'extra_attack', count: 2 }] })];
  const c = await M.call(TC + 'CreateTableEntry', g({ tableClass: { namePt: 'Engenhoqueiro', hitDie: 8, savingThrows: ['ABILITY_CONSTITUTION', 'ABILITY_INTELLIGENCE'], skillChoose: 2, skillFrom: ['skill:arcana', 'skill:history', 'skill:investigation', 'skill:medicine', 'skill:nature', 'skill:perception'], proficiencies: ['proficiency:light-armor', 'proficiency:medium-armor', 'proficiency:shields', 'proficiency:simple-weapons'], subclassLevel: 3, asiLevels: [4, 8, 12, 16, 19], levels: rows, casting: { kind: 'half', ability: 'ABILITY_INTELLIGENCE', preparation: 'prepared', listFrom: 'class:wizard', startLevel: 1 } } })); if (!c.ok) throw new Error('class ' + c.why);
  const s = await M.call(TC + 'CreateTableEntry', g({ tableSubclass: { namePt: 'Oficina de Bronze', classKey: c.b.entry.key, level: 3, descPt: ['Texto da mesa.'], levels: [{ level: 3, features: [feat('Golpe calibrado', { effects: [{ type: 'extra_damage', applies: 'any_target', dice: '1', diceSides: 6, damageType: 'damage-type:force', weapon: 'ranged', frequency: 'each_hit' }] })] }] } })); if (!s.ok) throw new Error('subclass ' + s.why);
  return { cls: c.b.entry.key, sub: s.b.entry.key };
}
const EXTRA = {
  A: (c) => ({ name: 'Dorn', race: 'race:human', cls: c.cls, sub: c.sub, scores: [10, 13, 14, 15, 12, 8], skills: ['skill:investigation', 'skill:perception'], more: { cantripKeys: ['spell:fire-bolt', 'spell:mending'], preparedSpellKeys: ['spell:magic-missile', 'spell:shield', 'spell:burning-hands'], weaponKeys: ['equipment:crossbow-light', 'equipment:dagger'], armorKey: 'equipment:leather-armor', shield: false } }),
  B: () => ({ name: 'Brena', race: 'race:human', cls: 'class:fighter', sub: 'subclass:champion', scores: [15, 13, 14, 8, 12, 10], skills: ['skill:athletics', 'skill:perception'], more: { weaponKeys: ['equipment:longsword', 'equipment:longbow'], armorKey: 'equipment:chain-mail', shield: true } }),
  L: () => ({ name: 'Ivo', race: 'race:human', cls: 'class:cleric', sub: 'subclass:life', scores: [13, 8, 14, 10, 15, 12], skills: ['skill:insight', 'skill:religion'], more: { cantripKeys: ['spell:guidance', 'spell:sacred-flame', 'spell:light'], preparedSpellKeys: ['spell:bless', 'spell:guiding-bolt', 'spell:healing-word'], weaponKeys: ['equipment:mace'], armorKey: 'equipment:scale-mail', shield: true } }),
  D: () => SHEETS.P2, W: () => SHEETS.P3, Z: () => SHEETS.P1,
};
/** A new campaign with the players named in who; lv gives a level per player; change edits a sheet's spec. */
export async function camp(name, { xp = 'XP_MODE_ENEMIES', who = ['A', 'D', 'W', 'Z'], lv = {}, change = {}, start = true } = {}) {
  const p = await table(), { M } = p; const id = (await M.must(C + 'CreateCampaign', { name, xpMode: xp, idempotencyKey: key() }, { quiet: true })).campaign.id; const c = who.includes('A') ? await artificer(M, id) : {}; const ch = {};
  for (const k of who) { await join(M, p[k], id); const s = structuredClone(EXTRA[k](c)); if (lv[k]) s.level = lv[k]; if (change[k]) change[k](s); const r = await character(p[k], id, s); if (!r.ok) throw new Error(`${k}: ${r.why}`); ch[k] = r.b.character.id; }
  if (start) await M.must(P + 'StartGameSession', { campaignId: id, idempotencyKey: key() });
  return { p, M, id, ch, c, g: G(id), url: `/campaigns/${id}/session`, home: `/campaigns/${id}`, sheet: (k) => `/campaigns/${id}/characters/${ch[k]}` };
}
export const got = async (T, w, k) => (await T.p[w].must(S + 'GetCharacter', { campaignId: T.id, characterId: T.ch[k] }, { quiet: true }));
/** One line of what a person reads of a sheet through the API. */
export async function sum(T, w, k) { const r = await got(T, w, k), c = r.character, d = c.derived ?? r.derived ?? {}; const f = c.sheet?.full ?? {}; return `${c.name} L${(f.classes ?? []).map((x) => x.level).join('+')} xp ${c.xp ?? c.experience?.xp ?? c.experiencePoints ?? 0} hp ${d.hitPointsMax ?? d.hitPoints?.max ?? '?'} ac ${d.armorClass?.total ?? d.armorClass ?? '?'} up ${c.canLevelUp ?? c.experience?.canLevelUp ?? false} rev ${c.revision ?? 0}`; }
export async function same(T, label, ks = Object.keys(T.ch)) { const out = []; for (const k of ks) { const l = await Promise.all(['M', k, `${k}2`].map((w) => sum(T, w, k))); out.push(new Set(l).size === 1 ? l[0] : `DIFFERENT ${l.join(' / ')}`); } note(`${label}: ${out.join('; ')}`); }
export const award = (T, amount, reason, ks = Object.keys(T.ch), w = 'M') => T.p[w].call(X + 'AwardXP', T.g({ mode: 'XP_AWARD_MODE_MANUAL', amount, reason, characterIds: ks.map((k) => T.ch[k]) }));
export const xp = async (T, w = 'M') => (await T.p[w].must(X + 'GetCampaignExperience', { campaignId: T.id }, { quiet: true }));
export const main = async (pg, n = 900) => (await pg.locator('main').innerText()).replace(/\s*\n\s*/g, ' | ').replace(/sensors \| A sessão \d+ de [^|]* começou\. \| Entrar[^|]*\| close \| /g, '').slice(0, n);
export const btns = async (pg, n = 700) => (await pg.getByRole('button').allInnerTexts()).map((x) => x.replace(/\s+/g, ' ')).filter(Boolean).join(' ; ').slice(0, n);
export { note, key, fight, P, F, S, C, X };
