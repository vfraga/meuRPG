// The rig of the sweep: six signed-in pages, a party of five, presses at one instant, and the proof of it.
// Run a moment with: node sweep/at-once-again/m1-initiative.mjs [first] [last]
import { createRequire } from 'node:module';
import fs from 'node:fs';
import os from 'node:os';
import path from 'node:path';
const require = createRequire(new URL('../../e2e/package.json', import.meta.url));
const { chromium } = require('@playwright/test');

export const BASE = 'http://localhost:8080';
export const OUT = process.env.OUT ?? path.join(os.homedir(), 'at-once-again-notes', 'runs');
const AUTH = path.join(os.homedir(), 'at-once-again-notes', 'auth'); // never in the repository
fs.mkdirSync(OUT, { recursive: true });
fs.mkdirSync(AUTH, { recursive: true });
export const sleep = (ms) => new Promise((r) => setTimeout(r, ms));
export const uuid = () => crypto.randomUUID();
const COMBAT = 'meurpg.play.v1.CombatService/';

// ---- the party: a bard who heals, a wizard, a warlock (1280 px), a druid and a fighter (390 px)
const sheet = (b) => ({
  kind: 'CHARACTER_KIND_' + (b.kind ?? 'PLAYER'), name: b.name,
  sheet: { full: {
    baseScores: { strength: b.s[0], dexterity: b.s[1], constitution: b.s[2], intelligence: b.s[3], wisdom: b.s[4], charisma: b.s[5] },
    raceKey: b.race, subraceKey: b.subrace, classes: [{ classKey: b.cls, level: b.level, subclassKey: b.sub }],
    customBackground: { name: 'Aventureiro', skillKeys: b.bg ?? ['skill:insight', 'skill:animal-handling'] },
    skillProficiencyKeys: b.skills, hitPoints: { method: 'HIT_POINTS_METHOD_AVERAGE' },
    weaponKeys: b.weapons, armorKey: b.armor, shield: b.shield, cantripKeys: b.cantrips, knownSpellKeys: b.spells, preparedSpellKeys: b.spells,
    ...(b.more ?? {}),
  } },
});
export const PARTY = [
  { name: 'Brisa', user: 'Mesa 1', width: 1280, race: 'race:human', cls: 'class:bard', sub: 'subclass:lore', level: 5, s: [10, 14, 12, 12, 10, 16], bg: ['skill:acrobatics', 'skill:performance'],
    skills: ['skill:persuasion', 'skill:insight', 'skill:deception'], weapons: ['equipment:dagger'], cantrips: ['spell:vicious-mockery', 'spell:minor-illusion', 'spell:light'],
    spells: ['spell:healing-word', 'spell:cure-wounds', 'spell:thunderwave', 'spell:faerie-fire', 'spell:sleep', 'spell:charm-person', 'spell:shatter', 'spell:hold-person'] },
  { name: 'Pensa', user: 'Mesa 2', width: 1280, race: 'race:gnome', subrace: 'subrace:rock-gnome', cls: 'class:wizard', sub: 'subclass:evocation', level: 5, s: [8, 14, 14, 16, 12, 10],
    skills: ['skill:arcana', 'skill:history'], weapons: ['equipment:dagger'], cantrips: ['spell:fire-bolt', 'spell:ray-of-frost', 'spell:light', 'spell:mage-hand'],
    spells: ['spell:magic-missile', 'spell:burning-hands', 'spell:shield', 'spell:scorching-ray', 'spell:counterspell', 'spell:fireball'] },
  { name: 'Bruma', user: 'Mesa 3', width: 1280, race: 'race:tiefling', cls: 'class:warlock', sub: 'subclass:fiend', level: 5, s: [8, 14, 14, 12, 10, 16],
    skills: ['skill:arcana', 'skill:deception'], weapons: ['equipment:dagger'], armor: 'equipment:leather-armor', cantrips: ['spell:eldritch-blast', 'spell:chill-touch', 'spell:minor-illusion'],
    spells: ['spell:hellish-rebuke', 'spell:charm-person', 'spell:hold-person', 'spell:counterspell', 'spell:scorching-ray', 'spell:burning-hands'] },
  { name: 'Folha', user: 'Mesa 4', width: 390, race: 'race:human', cls: 'class:druid', sub: 'subclass:land', level: 4, s: [10, 13, 14, 10, 16, 12],
    skills: ['skill:nature', 'skill:perception'], weapons: ['equipment:quarterstaff'], cantrips: ['spell:produce-flame', 'spell:guidance', 'spell:druidcraft'],
    spells: ['spell:cure-wounds', 'spell:healing-word', 'spell:entangle', 'spell:moonbeam', 'spell:thunderwave'] },
  { name: 'Brasa', user: 'Mesa 5', width: 390, race: 'race:human', cls: 'class:fighter', sub: 'subclass:champion', level: 3, s: [16, 13, 15, 10, 12, 8],
    skills: ['skill:athletics', 'skill:perception'], weapons: ['equipment:longsword', 'equipment:handaxe'], armor: 'equipment:chain-mail', shield: true, more: { featureChoiceKeys: [] } },
];
export const NAMES = PARTY.map((b) => b.name);

// ---- calls
export async function rpc(page, method, body = {}, soft = false) {
  const res = await page.request.post(`${BASE}/${method}`, { data: body, headers: { 'Connect-Protocol-Version': '1' } });
  const json = await res.json().catch(() => ({}));
  if (!res.ok() && !soft) throw new Error(`${method}: ${res.status()} ${JSON.stringify(json).slice(0, 600)}`);
  return soft ? { ok: res.ok(), status: res.status(), json } : json;
}
export const combat = async (t, page, method, body, soft) => {
  const out = await rpc(page, COMBAT + method, { campaignId: t.id, idempotencyKey: uuid(), ...body }, soft);
  return soft ? out : out.encounter ?? out;
};
export const encounter = (t, page = t.m) => rpc(page, COMBAT + 'GetEncounter', { campaignId: t.id }).then((r) => r.encounter);
export const live = (t, page = t.m) => rpc(page, 'meurpg.play.v1.PlayService/GetLiveSession', { campaignId: t.id });
export const log = (t, page = t.m, encounterId) => rpc(page, COMBAT + 'ListCombatLog', { campaignId: t.id, encounterId });
export async function vitalsOf(t, name) { return (await live(t)).vitals?.find((v) => v.characterId === t.chars[name]); }
export async function adjust(t, name, change) {
  const v = await vitalsOf(t, name);
  return rpc(t.m, 'meurpg.play.v1.PlayService/AdjustCharacterVitals', { campaignId: t.id, characterId: t.chars[name], idempotencyKey: uuid(), expectedRevision: v?.revision ?? 0, ...change });
}
export const idOf = (enc, label) => {
  const c = enc.combatants.find((x) => x.label === label);
  if (!c) throw new Error(`no combatant ${label}: ${enc.combatants.map((x) => x.label)}`);
  return c.id;
};

// ---- people
async function signedIn(browser, user, width) {
  const file = path.join(AUTH, user.replace(/\W/g, '-') + '.json');
  const look = { baseURL: BASE, reducedMotion: 'reduce', colorScheme: 'light', viewport: { width, height: width > 500 ? 900 : 844 }, hasTouch: width < 500 };
  if (fs.existsSync(file)) {
    const ctx = await browser.newContext({ ...look, storageState: file });
    const page = await ctx.newPage();
    const me = await rpc(page, 'meurpg.identity.v1.IdentityService/GetMe', {}, true);
    if (me.ok && me.json.user) return page;
    await ctx.close();
  }
  const ctx = await browser.newContext(look);
  const page = await ctx.newPage();
  await page.goto('/auth/login?return_to=/');
  await page.getByRole('button', { name: user, exact: true }).click();
  await page.waitForURL(BASE + '/');
  await ctx.storageState({ path: file });
  return page;
}

export async function people() {
  const browser = await chromium.launch({ executablePath: '/opt/pw-browsers/chromium' });
  const m = await signedIn(browser, 'Mestre Teste', 1280);
  const p = {};
  for (const b of PARTY) p[b.name] = await signedIn(browser, b.user, b.width);
  return { browser, m, p };
}

async function withChoices(page, campaignId, body) {
  const full = body.sheet.full; let owed = Infinity;
  full.featureChoiceKeys ??= [];
  for (let i = 0; i < 14; i++) {
    const r = await rpc(page, 'meurpg.characters.v1.CharacterService/PreviewChoices', { campaignId, characterId: '', kind: body.kind, sheet: { full } });
    const choices = (r.groups ?? []).flatMap((g) => g.choices ?? []); let added = false; const taken = new Set();
    for (const c of choices) {
      let need = c.missing ?? 0;
      if (!need) continue;
      if (c.kind === 'CHOICE_KIND_ABILITY_SCORE_IMPROVEMENT') {
        if (need >= owed) continue; owed = need;
        const x = (full.extraAbilityBonuses ??= {});
        for (const a of ['strength', 'dexterity', 'constitution', 'intelligence', 'wisdom', 'charisma']) { const n = Math.min(need, full.baseScores[a] - 8); if (n > 0) { full.baseScores[a] -= n; x[a] = (x[a] ?? 0) + n; need -= n; added = true; } }
        continue;
      }
      const prefer = (o) => (/fighting-style-protection$|circle-of-the-land-forest/.test(o.key) ? -1 : 0);
      for (const o of [...(c.options ?? [])].sort((a, b) => prefer(a) - prefer(b))) {
        if (!need) break;
        if (o.reasonPt || o.needsText || c.picked?.includes(o.key) || full.featureChoiceKeys.includes(o.storedKey) || taken.has(o.key)) continue;
        if (/^(language|proficiency):/.test(o.key)) taken.add(o.key);
        full.featureChoiceKeys.push(o.storedKey); need--; added = true;
      }
    }
    if (!added) break;
  }
  return body;
}
export async function character(t, page, build) {
  const body = await withChoices(page, t.id, sheet(build));
  return (await rpc(page, 'meurpg.characters.v1.CharacterService/CreateCharacter', { campaignId: t.id, idempotencyKey: uuid(), ...body })).character.id;
}
export const minion = async (t, name, hp, ac = 12) => (await rpc(t.m, 'meurpg.characters.v1.CharacterService/CreateCharacter', { campaignId: t.id, idempotencyKey: uuid(), kind: 'CHARACTER_KIND_MINION', name,
  sheet: { basic: { hitPointsMax: hp, armorClass: ac, speedFt: 30, attackBonus: 4, damage: '1d6+2', description: '', attacks: [{ name: 'Cimitarra', attackBonus: 4, damageDiceCount: 1, damageDiceSides: 6, damageBonus: 2, damageType: 'DAMAGE_TYPE_SLASHING', rangeFt: 5 }] } } })).character.id;

async function picture(page) {
  const b64 = await page.evaluate(() => { const c = document.createElement('canvas'); c.width = 1000; c.height = 700; const x = c.getContext('2d'); x.fillStyle = '#e8ddc2'; x.fillRect(0, 0, 1000, 700); x.strokeStyle = '#5b4834'; x.lineWidth = 6; x.strokeRect(8, 8, 984, 684); return c.toDataURL('image/png').split(',')[1]; });
  return Buffer.from(b64, 'base64');
}
/** A campaign of its own with the five characters, an open session and a 20 x 14 map (no fog). */
export async function table(name, who) {
  who ??= await people();
  const { m, p } = who;
  const t = { ...who, chars: {}, name };
  t.id = (await rpc(m, 'meurpg.campaigns.v1.CampaignService/CreateCampaign', { name: `${name} ${new Date().toISOString().slice(11, 19)}`, xpMode: 'XP_MODE_ENEMIES', idempotencyKey: uuid() })).campaign.id;
  for (const b of PARTY) {
    const inv = await rpc(m, 'meurpg.campaigns.v1.CampaignService/CreateInvite', { campaignId: t.id, maxUses: 1, expiresIn: '3600s' });
    await rpc(p[b.name], 'meurpg.campaigns.v1.CampaignService/AcceptInvite', { token: inv.token });
    t.chars[b.name] = await character(t, p[b.name], b);
  }
  t.sessionId = (await rpc(m, 'meurpg.play.v1.PlayService/StartGameSession', { campaignId: t.id })).gameSession.id;
  if (!m.url().startsWith(BASE)) await m.goto('/');
  const up = await m.request.post(BASE + '/uploads/images', { multipart: { campaign_id: t.id, file: { name: 'campo.png', mimeType: 'image/png', buffer: await picture(m) } } });
  const imageId = (await up.json()).id;
  const M = 'meurpg.maps.v1.MapService/';
  t.mapId = (await rpc(m, M + 'CreateMap', { campaignId: t.id, name: 'Campo aberto', imageId })).map.id;
  await rpc(m, M + 'SetMapRevealed', { campaignId: t.id, mapId: t.mapId, revealed: true });
  await rpc(m, 'meurpg.play.v1.PlayService/SetCurrentMap', { campaignId: t.id, mapId: t.mapId });
  await rpc(m, M + 'SetMapGrid', { campaignId: t.id, mapId: t.mapId, columns: 20 });
  for (const [i, n] of NAMES.entries()) await token(t, n, 4 + i, 6);
  return t;
}
export const bp = (col, row, cols = 20, rows = 14) => ({ xBp: Math.round(((col + 0.5) / cols) * 10000), yBp: Math.round(((row + 0.5) / rows) * 10000) });
export const token = (t, n, col, row) => rpc(t.m, 'meurpg.maps.v1.MapService/PlaceMapToken', { campaignId: t.id, mapId: t.mapId, characterId: t.chars[n] ?? n, ...bp(col, row) });

/** Starts a fight; `npcs` are {characterId,count}, `monsters` creature keys. Left in SETUP. */
export const startFight = (t, npcs = [], monsters = [], name = 'Emboscada') => combat(t, t.m, 'StartEncounter', { name, participants: npcs.map((n) => ({ count: 1, hidden: false, ...n })), monsters: monsters.map((creatureKey) => ({ creatureKey, count: 1 })), monstersHidden: false });
/** Types every total (`totals` by label), puts everybody on a square (`at` by label) and begins. */
export async function begin(t, enc, totals, at = {}) {
  for (const c of enc.combatants) {
    const face = Math.max(1, Math.min(20, (totals[c.label] ?? 2) - (c.initiativeBonus ?? 0)));
    enc = await combat(t, t.m, 'SubmitInitiative', { encounterId: enc.id, combatantId: c.id, d20Face: face });
  }
  for (const [label, [col, row]] of Object.entries(at)) enc = await combat(t, t.m, 'MoveCombatant', { encounterId: enc.id, combatantId: idOf(enc, label), col, row });
  return combat(t, t.m, 'BeginCombat', { encounterId: enc.id });
}
export async function endFight(t) { const e = await rpc(t.m, COMBAT + 'GetEncounter', { campaignId: t.id }, true); const id = e.json?.encounter?.id; if (id && !/ENDED/.test(e.json.encounter.status)) await combat(t, t.m, 'EndEncounter', { encounterId: id }, true); }
export async function finish(t) { await endFight(t).catch(() => {}); await rpc(t.m, 'meurpg.play.v1.PlayService/EndGameSession', { campaignId: t.id, gameSessionId: t.sessionId }, true); }

// ---- pages
export const six = (t) => ({ Mestre: t.m, ...t.p });
export const sessionUrl = (t, tab = 'cena') => `${BASE}/campaigns/${t.id}/session?vista=${tab}`;
export async function openAll(t, tab = 'cena') {
  await Promise.all(Object.values(six(t)).map(async (page) => {
    await page.goto(sessionUrl(t, tab));
    await page.getByText('Ao vivo', { exact: true }).or(page.getByRole('heading', { level: 1, name: /^Sessão \d+$/ })).first().waitFor({ timeout: 30000 });
  }));
}
/** Waits until every page shows the fight at this revision. */
export async function shown(t, enc, names = Object.keys(six(t))) {
  await Promise.all(names.map((n) => six(t)[n].waitForFunction(([id, rev]) => { const el = document.querySelector('app-combat-view'); return el?.getAttribute('data-encounter-id') === id && Number(el.getAttribute('data-encounter-revision')) >= rev; }, [enc.id, enc.revision ?? 0], { timeout: 20000 })));
}
export async function shots(t, dir, tag) {
  fs.mkdirSync(dir, { recursive: true });
  await Promise.all(Object.entries(six(t)).map(([n, pg]) => pg.screenshot({ path: path.join(dir, `${tag}-${n}.png`) }).catch(() => {})));
}
/** The words of a page, a line each. Left out: what a screen reader heard, the sheets (compared apart), a notice to put away ("Entendi"): the person closes those. */
export const words = (page) => page.evaluate(() => {
  const off = [...document.querySelectorAll('.cdk-live-announcer-element, body > .cdk-visually-hidden, body > [aria-live], app-announcer')];
off.push(...document.querySelectorAll('[role=alertdialog], [role=dialog]')); // compared apart: see question() and asks()
  for (const e of document.querySelectorAll('[role=status], [role=alert], [aria-live], [class*=visually-hidden], [class*=sr-only]')) { const r = e.getBoundingClientRect(); if (r.width <= 1 || r.height <= 1) off.push(e); }
  for (const b of document.querySelectorAll('button')) if (b.innerText.trim() === 'Entendi') off.push(b.parentElement.closest('[class*=notice], [class*=banner], li, section') ?? b.parentElement);
  const was = off.map((e) => e.style.display); off.forEach((e) => { e.style.display = 'none'; });
  const s = document.body.innerText; off.forEach((e, k) => { e.style.display = was[k]; }); return s;
}).then((s) => s.split('\n').map((l) => l.trim()).filter((l) => l && !/^(sync|Combate atualizado agora\.|O mestre ajustou: .*temporários\.|expand_more|Mais \d+ (abaixo|acima)|Iniciativa: \d.*|Palavras de Interrupção: \d+\.)$/.test(l)));
/** Every token a page draws, with the place it draws it at. */
export const tokens = (page) => page.evaluate(() => [...new Set([...document.querySelectorAll('.tk__disc')].filter((e) => e.getBoundingClientRect().width > 0).map((e) => `token ${e.textContent.trim()} ${e.closest('[style]')?.getAttribute('style')}`))].sort());
/** Each hand puts away its own results and notices before the next repeat. */
export async function tidy(t) { for (const pg of Object.values(six(t))) for (const name of ['Fechar', 'Entendi']) for (let k = 0; k < 4; k++) { const b = pg.getByRole('button', { name, exact: true }).first(); if (!(await b.isVisible().catch(() => false))) break; await b.click({ timeout: 1500 }).catch(() => {}); await sleep(100); } }

// ---- the same instant
/** Records every write of a page: when it left, when its answer came, the answer. */
export function record(t) {
  const calls = [];
  const off = [];
  for (const [who, page] of Object.entries(six(t))) {
    const on = (req) => {
      const method = req.url().split('/').pop().split('?')[0];
      if (req.method() !== 'POST' || !/Service\//.test(req.url()) || /^(Get|List|Watch|Preview|Signal|MarkRead)/.test(method)) return;
      const c = { who, method, left: Date.now(), body: req.postData()?.slice(0, 500) };
      calls.push(c);
      req.response().then(async (res) => {
        c.status = res?.status();
        const tm = req.timing();
        await res?.finished().catch(() => {});
        c.came = Date.now();
        const end = req.timing();
        if (tm.startTime > 0) { c.left = Math.round(tm.startTime); if (end.responseEnd > 0) c.came = Math.round(tm.startTime + end.responseEnd); }
        const text = await res?.text().catch(() => '');
        if (c.status !== 200) { try { const j = JSON.parse(text); c.refused = { code: j.code, message: j.message, reason: j.details?.[0]?.debug }; } catch { c.refused = text; } }
        else c.answer = text;
      }).catch((e) => { c.lost = String(e).slice(0, 100); c.came = Date.now(); });
    };
    page.on('request', on);
    off.push(() => page.off('request', on));
  }
  return { calls, stop: () => off.forEach((f) => f()) };
}
/** Pairs of calls that were in the air together. */
export const together = (calls) => { const out = []; for (let i = 0; i < calls.length; i++) for (let j = i + 1; j < calls.length; j++) { const [a, b] = [calls[i], calls[j]]; if (a.who !== b.who && a.left < b.came && b.left < a.came) out.push([a.who, b.who]); } return out; };
/** Puts each hand over its button, then presses all at one instant, each with its own lag in ms. */
export async function press(list) {
  const ready = [];
  for (const { page, target, lag = 0 } of list) {
    await target.scrollIntoViewIfNeeded();
    await target.click({ trial: true });
    const b = await target.boundingBox();
    ready.push({ page, x: b.x + b.width / 2, y: b.y + b.height / 2, lag });
    await page.mouse.move(b.x + b.width / 2, b.y + b.height / 2);
  }
  await sleep(80);
  const at = Date.now() + 60;
  await Promise.all(ready.map(async (r) => { await sleep(at + r.lag - Date.now()); await Promise.all([r.page.mouse.down(), r.page.mouse.up()]); }));
  return at;
}
/** Waits until no recorded call is still out. */
export async function settled(rec, min = 1, ms = 20000) { const end = Date.now() + ms; while (Date.now() < end) { if (rec.calls.length >= min && rec.calls.every((c) => c.came)) { await sleep(300); if (rec.calls.every((c) => c.came)) return true; } await sleep(50); } return false; }

/** A count of seconds is a clock's: it is left out of the comparison. */
export const noClock = (l) => l.replace(/\b\d+ (s|min)\b/g, 'N $1');
/** 15 s after the last answer: each page's words against a fresh load of the same page. */
export async function compare(t, wait = 15000, clean = noClock) {
  await sleep(wait);
  const pages = six(t); const out = {};
  const stale = Object.fromEntries(await Promise.all(Object.entries(pages).map(async ([n, pg]) => [n, [...await words(pg), ...(t.tokens ? await tokens(pg) : [])]])));
  await Promise.all(Object.entries(pages).map(async ([n, pg]) => {
    const fresh = await pg.context().newPage();
    await fresh.setViewportSize(pg.viewportSize());
    try {
      await fresh.goto(pg.url());
      await fresh.getByText('Ao vivo', { exact: true }).or(fresh.getByRole('heading', { level: 1, name: /^Sessão \d+$/ })).first().waitFor({ timeout: 30000 });
      if (t.prep) await t.prep(fresh, n); // the same tab as the open page
      await sleep(2500);
      let f = await words(fresh); // read once it has loaded: the words stand still for a second and a half
      for (let k = 0; k < 10; k++) { await sleep(1500); const g = await words(fresh); const still = g.map(clean).join('\n') === f.map(clean).join('\n'); f = g; if (still) break; }
      if (t.tokens) f = [...f, ...await tokens(fresh)];
      out[n] = {}; const sheetOpen = await question(pg); const sheetFresh = await question(fresh);
      const s1 = asks(sheetOpen), s2 = asks(sheetFresh);
      const bag = (a) => { const m = new Map(); for (const l of a.map(clean).filter(Boolean)) m.set(l, (m.get(l) ?? 0) + 1); return m; };
      const [A, B] = [bag(stale[n]), bag(f)];
      const only = (X, Y) => [...X].filter(([l, c]) => (Y.get(l) ?? 0) < c).map(([l]) => l);
      out[n] = { onlyOpen: only(A, B), onlyFresh: only(B, A) }; if (s1 !== s2) { out[n].onlyOpen.push(...(s1 ? ['ASKS: ' + sheetOpen.join(' / ')] : [])); out[n].onlyFresh.push(...(s2 ? ['ASKS: ' + sheetFresh.join(' / ')] : [])); }
      out[n].words = stale[n];
    } finally { await fresh.close(); }
  }));
  return out;
}
export const differs = (cmp) => Object.fromEntries(Object.entries(cmp).filter(([, d]) => d.onlyOpen.length || d.onlyFresh.length).map(([n, d]) => [n, { onlyOpen: d.onlyOpen, onlyFresh: d.onlyFresh }]));
export function save(name, data) { fs.mkdirSync(path.dirname(path.join(OUT, name)), { recursive: true }); fs.writeFileSync(path.join(OUT, name), typeof data === 'string' ? data : JSON.stringify(data, null, 1)); }
/** Lags by repeat: who presses first changes, by tens of milliseconds. */
export const lags = (n, i, step = 12) => Array.from({ length: n }, (_, k) => ((k + i) % n) * step);

export const NOT_TOGETHER = new Error('the presses were not in the air together, seven times');
/** A repeat whose presses did not overlap does not count: it is played again. */
export const mustOverlap = (rec) => { if (!together(rec.calls).length) { rec.stop(); throw NOT_TOGETHER; } };
/** Runs the repeats of a moment: `once(i)` presses and returns {calls, checks, ...}; the row is kept in OUT/<moment>/<i>.json. */
export async function repeats(t, moment, once) {
  const [first = 1, last = 10] = process.argv.slice(2).map(Number);
  for (let i = first; i <= last; i++) {
    let row;
    let replayed = 0;
    const again = async () => { try { return await once(i); } catch (e) { if (e !== NOT_TOGETHER || replayed >= 6) throw e; replayed++; return again(); } };
    try { row = await again(); row.replayed = replayed; } catch (e) { row = { broke: String(e.stack ?? e).slice(0, 1500) }; await shots(t, path.join(OUT, moment), `${i}-broke`); }
    const calls = (row.calls ?? []).map(({ answer, body, ...c }) => c).sort((a, b) => a.left - b.left);
    const t0 = calls[0]?.left ?? 0;
    for (const c of calls) { c.leftMs = c.left - t0; c.cameMs = c.came - t0; }
    row.calls = calls; row.together = together(calls); row.overlapped = row.together.length > 0; row.order = [...new Set(calls.map((c) => c.who))].join('>');
    row.right = !row.broke && (row.checks ?? []).every((c) => c.ok) && !Object.keys(row.differs ?? {}).length;
    save(`${moment}/${i}.json`, row);
    console.log(`#${i} replayed=${row.replayed ?? '-'} overlapped=${row.overlapped} ${calls.map((c) => `${c.who}:${c.method}[${c.leftMs}-${c.cameMs}]${c.status}${c.refused ? ' ' + (c.refused.message ?? c.refused.code) + ' ' + JSON.stringify(c.refused.reason ?? '') : ''}`).join(' ')}`);
    for (const c of (row.checks ?? []).filter((x) => !x.ok)) console.log('   WRONG', c.what, JSON.stringify(c.got));
    if (row.broke) console.log('   BROKE', row.broke);
    if (Object.keys(row.differs ?? {}).length) console.log('   DIFFERS', JSON.stringify(row.differs).slice(0, 1200));
    if (row.note) console.log('   note', JSON.stringify(row.note).slice(0, 900));
  }
}
export const check = (what, ok, got) => ({ what, ok: !!ok, got });

export const rest = (t, kind = 'LONG') => rpc(t.m, 'meurpg.play.v1.ResourceService/TakeRest', { campaignId: t.id, kind: 'REST_KIND_' + kind, idempotencyKey: uuid() });
/** What each character has now: hit points, slots, uses, hit dice. */
export async function ledger(t) { const l = await live(t); return Object.fromEntries(NAMES.map((n) => { const { characterId, revision, updatedAt, ...v } = l.vitals.find((x) => x.characterId === t.chars[n]) ?? {}; return [n, v]; })); }
/** The log's lines as the master reads them, newest first. */
export async function lines(t, encounterId) { const r = await log(t, t.m, encounterId); return (r.rounds ?? []).flatMap((x) => x.entries ?? []); }
export const windows = (e) => (e.reactionWindows ?? []).map((x) => [x.kind.slice(14), x.reactorLabel, x.status.slice(23), x.answerNow ? 'now' : 'queued'].join(' '));
/** The words on a player's question, or null. */
export const question = async (page) => { const d = page.getByRole('alertdialog').or(page.getByRole('dialog')); return (await d.count()) ? (await d.first().innerText()).split('\n').filter(Boolean) : null; };
/** Whether a sheet on screen still asks: a page must not ask what the server no longer does. */
export const asks = (q) => !!q && q.some((l) => /^(Usar |Conjurar |Deixar passar|Rolar .*no app|Atacar com|Não atacar|Digitar o resultado|Confirmar)/.test(l)) && !q.some((l) => /^(Fechar|Voltar à sua vez)$/.test(l));
/** What each page still shows on top at the end. */
export const leftAsking = async (t) => Object.fromEntries((await Promise.all(Object.entries(six(t)).map(async ([n, pg]) => [n, await question(pg)]))).filter(([, q]) => q));
/** The player's "Ficha" in the session: a tab on the computer, a button of the bottom bar on the phone. */
export const toSheet = async (page, name) => { if (name === 'Mestre') return; await page.getByRole('tab', { name: /Ficha/ }).or(page.getByRole('button', { name: 'Ficha', exact: true })).first().click(); };
