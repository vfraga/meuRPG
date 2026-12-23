// A small client of the public API for the sweep: signs in at the local devidp, calls Connect RPCs with JSON, builds a table.
// Sign-in state stays in the home directory, never in the repository.
import { createRequire } from 'node:module';
import fs from 'node:fs';
import os from 'node:os';
import path from 'node:path';
import zlib from 'node:zlib';
export const { chromium, devices } = createRequire('/opt/node22/lib/node_modules/')('playwright');
export const BASE = process.env.BASE ?? 'http://localhost:8080';
const AUTH = path.join(os.homedir(), 'sweep-5-notes', 'auth'); fs.mkdirSync(AUTH, { recursive: true });
export const NAMES = { M: 'Mestre Teste', P1: 'Jogador Teste', P2: 'E-mail Não Verificado', P3: 'Sessões Teste', J1: 'Mesa 1', J2: 'Mesa 2', J3: 'Mesa 3', J4: 'Mesa 4', J5: 'Mesa 5', J6: 'Mesa 6', J7: 'Mesa 7' };
const SVC = { identity: ['Identity'], campaigns: ['Campaign', 'CampaignDocument'], characters: ['Character', 'Infusion'], maps: ['Map', 'Dungeon', 'Gallery', 'Treasure', 'ImageGeneration'], notes: ['Note', 'Notes'], rules: ['Content', 'TableContent'], campaignpackage: ['CampaignPackage'], progression: ['Progression'] };
const pkg = (s) => Object.entries(SVC).find(([, v]) => v.includes(s))?.[0] ?? 'play';
export const statePath = (w) => path.join(AUTH, w + '.json');
export async function signInAll(who = Object.keys(NAMES)) {
  const todo = who.filter((w) => !fs.existsSync(statePath(w)));
  if (!todo.length) return;
  const b = await chromium.launch();
  for (const w of todo) {
    const c = await b.newContext({ baseURL: BASE }); const p = await c.newPage();
    await p.goto('/auth/login?return_to=%2F');
    await p.getByRole('button', { name: NAMES[w], exact: true }).click();
    await p.waitForURL(BASE + '/**');
    await c.storageState({ path: statePath(w) }); await c.close();
  }
  await b.close();
}
export const log = []; // every call and its answer, for the evidence
let n = 0; export const key = () => crypto.randomUUID();
export class User {
  constructor(w) { this.w = w; const s = JSON.parse(fs.readFileSync(statePath(w))); this.cookie = s.cookies.filter((c) => c.domain.includes('localhost')).map((c) => `${c.name}=${c.value}`).join('; '); }
  async raw(method, body = {}) {
    const [s, m] = method.split('/'); const p = pkg(s);
    const r = await fetch(`${BASE}/meurpg.${p}.v1.${s}Service/${m}`, { method: 'POST', headers: { 'content-type': 'application/json', 'connect-protocol-version': '1', origin: BASE, cookie: this.cookie }, body: JSON.stringify(body) });
    const t = await r.text(); let j; try { j = JSON.parse(t); } catch { j = { text: t.slice(0, 300) }; }
    log.push({ n: ++n, who: this.w, method, body, status: r.status, answer: j });
    return { ok: r.ok, status: r.status, ...(r.ok ? { v: j } : { err: `${j.code}: ${j.message}`, reason: j.details?.map((d) => d.debug?.reason ?? d.type).join(','), j }) };
  }
  async do(method, body) { const r = await this.raw(method, body); if (!r.ok) throw new Error(`${this.w} ${method} ${r.status} ${r.err} ${r.reason} ${JSON.stringify(body).slice(0, 400)}`); return r.v; }
}
const crcT = [...Array(256)].map((_, k) => { let c = k; for (let i = 0; i < 8; i++) c = c & 1 ? 0xedb88320 ^ (c >>> 1) : c >>> 1; return c >>> 0; });
const crc = (b) => { let c = ~0; for (const x of b) c = crcT[(c ^ x) & 255] ^ (c >>> 8); return ~c >>> 0; };
export function png(w, h, rgb = [220, 205, 170]) {
  const row = Buffer.alloc(1 + w * 3); for (let i = 0; i < w; i++) row.set(rgb, 1 + i * 3);
  const chunk = (t, d) => { const x = Buffer.concat([Buffer.from(t), d]); const o = Buffer.alloc(x.length + 8); o.writeUInt32BE(d.length); x.copy(o, 4); o.writeUInt32BE(crc(x), x.length + 4); return o; };
  const ih = Buffer.alloc(13); ih.writeUInt32BE(w); ih.writeUInt32BE(h, 4); ih.set([8, 2, 0, 0, 0], 8);
  return Buffer.concat([Buffer.from([137, 80, 78, 71, 13, 10, 26, 10]), chunk('IHDR', ih), chunk('IDAT', zlib.deflateSync(Buffer.concat(Array(h).fill(row)))), chunk('IEND', Buffer.alloc(0))]);
}
export async function upload(u, cid, name = 'mapa.png', buf = png(1000, 1000), type = 'image/png') {
  const f = new FormData(); f.append('campaign_id', cid); f.append('file', new Blob([buf], { type }), name);
  const r = await fetch(BASE + '/uploads/images', { method: 'POST', headers: { 'connect-protocol-version': '1', origin: BASE, cookie: u.cookie }, body: f });
  const t = await r.text(); log.push({ n: ++n, who: u.w, method: 'POST /uploads/images', body: { name }, status: r.status, answer: t.slice(0, 500) });
  return { ok: r.ok, status: r.status, t, id: r.ok ? (JSON.parse(t).id ?? JSON.parse(t).image?.id) : undefined };
}
const ab = (s, d, c, i, w, h) => ({ strength: s, dexterity: d, constitution: c, intelligence: i, wisdom: w, charisma: h });
export const S = (xs) => xs.map((x) => 'spell:' + x);
const pc = (name, raceKey, classKey, level, subclassKey, scores, extra, subraceKey) => ({ kind: 'CHARACTER_KIND_PLAYER', name, sheet: { full: { baseScores: ab(...scores), raceKey: 'race:' + raceKey, ...(subraceKey ? { subraceKey: 'subrace:' + subraceKey } : {}), classes: [{ classKey: 'class:' + classKey, level, ...(subclassKey ? { subclassKey: 'subclass:' + subclassKey } : {}) }], customBackground: { name: 'Viajante', skillKeys: ['skill:insight', 'skill:religion'] }, skillProficiencyKeys: [], hitPoints: { method: 'HIT_POINTS_METHOD_AVERAGE' }, ...extra } } });
const wiz = S(['shield', 'magic-missile', 'mage-armor', 'detect-magic', 'sleep', 'counterspell', 'fireball', 'misty-step', 'false-life', 'web']);
export const CAST = {
  mago: (o = {}) => pc('Ilmar', 'human', 'wizard', 5, 'evocation', [8, 14, 14, 16, 12, 10], { skillProficiencyKeys: ['skill:arcana', 'skill:investigation'], cantripKeys: S(['fire-bolt', 'light', 'mage-hand', 'ray-of-frost']), knownSpellKeys: wiz, preparedSpellKeys: wiz.slice(0, 8), weaponKeys: ['equipment:dagger'], ...o }),
  bruxo: (o = {}) => pc('Nerissa', 'tiefling', 'warlock', 5, 'fiend', [8, 14, 14, 10, 12, 16], { skillProficiencyKeys: ['skill:arcana', 'skill:deception'], cantripKeys: S(['eldritch-blast', 'minor-illusion', 'chill-touch']), knownSpellKeys: S(['hellish-rebuke', 'charm-person', 'invisibility', 'darkness', 'counterspell', 'fear']), preparedSpellKeys: [], weaponKeys: ['equipment:dagger'], armorKey: 'equipment:leather-armor', featureChoiceKeys: ['pact-of-the-chain', 'eldritch-invocation-agonizing-blast', 'eldritch-invocation-devils-sight', 'eldritch-invocation-repelling-blast'].map((x) => 'feature:' + x), ...o }),
  druida: (o = {}) => pc('Salvia', 'elf', 'druid', 4, 'land', [10, 14, 14, 10, 16, 8], { skillProficiencyKeys: ['skill:perception', 'skill:nature'], cantripKeys: S(['druidcraft', 'produce-flame', 'guidance']), preparedSpellKeys: S(['cure-wounds', 'healing-word', 'goodberry', 'entangle', 'faerie-fire', 'moonbeam', 'lesser-restoration']), weaponKeys: ['equipment:quarterstaff'], armorKey: 'equipment:leather-armor', featureChoiceKeys: ['feature:circle-of-the-land-forest', 'trait:high-elf-cantrip=spell:ray-of-frost', 'feature:bonus-cantrip=spell:shillelagh'], ...o }, 'high-elf'),
};
CAST.barda = (o = {}) => pc('Orla', 'human', 'bard', 5, 'lore', [10, 14, 12, 12, 10, 16], { skillProficiencyKeys: ['skill:persuasion', 'skill:deception', 'skill:performance'], expertiseSkillKeys: ['skill:persuasion', 'skill:deception'], cantripKeys: S(['vicious-mockery', 'minor-illusion', 'light']), knownSpellKeys: S(['healing-word', 'thunderwave', 'faerie-fire', 'sleep', 'charm-person', 'hold-person', 'shatter', 'dispel-magic']), preparedSpellKeys: S(['healing-word', 'thunderwave', 'faerie-fire', 'sleep', 'charm-person', 'hold-person', 'shatter', 'dispel-magic']), weaponKeys: ['equipment:dagger'], ...o });
CAST.pequeno = (o = {}) => pc('Tico', 'halfling', 'fighter', 5, 'champion', [16, 14, 14, 10, 12, 8], { skillProficiencyKeys: ['skill:athletics', 'skill:perception'], weaponKeys: ['equipment:shortsword'], armorKey: 'equipment:chain-mail', featureChoiceKeys: ['feature:fighter-fighting-style-defense'], ...o }, 'lightfoot-halfling');
export async function table(name, who = { P1: CAST.mago(), P2: CAST.bruxo(), P3: CAST.druida() }, { session = true } = {}) {
  await signInAll(); const M = new User('M');
  const cid = (await M.do('Campaign/CreateCampaign', { name, xpMode: 'XP_MODE_ENEMIES', idempotencyKey: key() })).campaign.id;
  const token = (await M.do('Campaign/CreateInvite', { campaignId: cid, maxUses: 10, expiresIn: '86400s' })).token; log.pop();
  const t = { M, cid, ch: {} };
  for (const [w, body] of Object.entries(who)) {
    const u = (t[w] = new User(w)); await u.do('Campaign/AcceptInvite', { token }); log.pop();
    let r = await u.raw('Character/CreateCharacter', { campaignId: cid, ...body, idempotencyKey: key() });
    if (!r.ok) throw new Error(w + ' char ' + r.err + ' ' + JSON.stringify(r.j).slice(0, 1500));
    t.ch[w] = r.v.character.id;
    if (r.v.character.state !== 'CHARACTER_STATE_ACTIVE') await M.raw('Character/ApproveCharacter', { campaignId: cid, characterId: t.ch[w] });
  }
  if (session) t.session = await M.do('Play/StartGameSession', { campaignId: cid, idempotencyKey: key() });
  return t;
}
export async function map(t, { name = 'Salão', cols = 20, fog = false, light, current = true, playersMove = true } = {}) {
  const img = await upload(t.M, t.cid, name + '.png'); if (!img.ok) throw new Error('upload ' + img.t);
  const id = (await t.M.do('Map/CreateMap', { campaignId: t.cid, name, imageId: img.id, idempotencyKey: key() })).map.id;
  await t.M.do('Map/SetMapGrid', { campaignId: t.cid, mapId: id, columns: cols });
  if (fog) await t.M.do('Map/SetMapFog', { campaignId: t.cid, mapId: id, fogEnabled: true, baseLight: light ?? 'LIGHT_LEVEL_DARK' });
  if (current) await t.M.do('Play/SetCurrentMap', { campaignId: t.cid, mapId: id });
  if (playersMove) await t.M.do('Map/SetMapPlayersMove', { campaignId: t.cid, mapId: id, enabled: true });
  return id;
}
export const sq = (c, r, cols = 20) => ({ xBp: Math.round(((c + 0.5) / cols) * 10000), yBp: Math.round(((r + 0.5) / cols) * 10000) });
export const enc = async (t, w = 'M') => (await t[w].do('Combat/GetEncounter', { campaignId: t.cid })).encounter;
export async function fight(t, { monsters = [], participants, faces = { P1: 20, P2: 18, P3: 16 }, mode = 'ENCOUNTER_MODE_THEATRE', hidden = false, begin = true, extra = {} } = {}) {
  let e = (await t.M.do('Combat/StartEncounter', { campaignId: t.cid, idempotencyKey: key(), name: 'Luta', mode, monsters, monstersHidden: hidden, participants: participants ?? Object.values(t.ch).map((c) => ({ characterId: c, count: 1 })), ...extra })).encounter;
  e = await enc(t);
  for (const [w, id] of Object.entries(t.ch)) { const c = e.combatants.find((x) => x.characterId === id); if (c && c.initiative === undefined) await t[w].do('Combat/SubmitInitiative', { campaignId: t.cid, encounterId: e.id, combatantId: c.id, idempotencyKey: key(), d20Face: faces[w] }); }
  e = await enc(t);
  if (e.combatants.some((c) => c.tieUnresolved)) { await t.M.raw('Combat/SetInitiativeOrder', { campaignId: t.cid, encounterId: e.id, combatantIds: [...e.combatants].sort((a, b) => (b.initiative ?? 0) - (a.initiative ?? 0)).map((c) => c.id) }); }
  if (begin) await t.M.do('Combat/BeginCombat', { campaignId: t.cid, encounterId: e.id, idempotencyKey: key() });
  return enc(t);
}
export const by = (e, id) => e.combatants.find((c) => c.characterId === id || c.label === id || c.id === id);
export async function turnTo(t, id) { for (let i = 0; i < 14; i++) { const e = await enc(t); const c = by(e, id); if (e.currentCombatantId === c.id || e.turnGroupIds?.includes(c.id)) return e; await t.M.do('Combat/EndTurn', { campaignId: t.cid, encounterId: e.id, idempotencyKey: key(), discardPendingDamage: true, expectedCombatantId: e.currentCombatantId, expectedRound: e.round }); } throw new Error('turn never came to ' + id); }
export const live = async (t, w = 'M') => t[w].do('Play/GetLiveSession', { campaignId: t.cid });
export function save(name, note) { fs.writeFileSync(`${os.homedir()}/sweep-5-notes/${name}.json`, JSON.stringify({ note, calls: log.slice(-60) }, null, 1)); }
