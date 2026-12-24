// Small client of the public API for the sweep. Sign-in cookies live in memory only.
import { randomUUID } from 'node:crypto';
import { readFileSync, writeFileSync, existsSync } from 'node:fs';
import zlib from 'node:zlib';
export const BASE = 'http://localhost:8080';
const PK = {Campaign:'campaigns',Character:'characters',Infusion:'characters',Map:'maps',Dungeon:'dungeons',Gallery:'gallery',Content:'rules',TableContent:'rules',Identity:'identity',Progression:'progression',Notes:'notes',Treasure:'maps'};
const cookieOf = (r, n) => { for (const c of r.headers.getSetCookie()) if (c.startsWith(n + '=')) return c.split(';')[0]; };
export async function signIn(sub) {
  let r = await fetch(BASE + '/auth/login?return_to=/', { redirect: 'manual' });
  const login = cookieOf(r, '__Host-meurpg_login'); const at = r.headers.get('location');
  r = await fetch(at); const html = await r.text();
  const act = html.match(/<form method="post" action="([^"]*)"/)[1].replaceAll('&amp;', '&');
  const f = new URLSearchParams({ user: sub });
  for (const m of html.matchAll(/<input type="hidden" name="([^"]*)" value="([^"]*)">/g)) f.set(m[1], m[2].replaceAll('&amp;', '&').replaceAll('&#43;', '+').replaceAll('&#34;', '"'));
  r = await fetch(new URL(act, at), { method: 'POST', body: f, redirect: 'manual' });
  r = await fetch(r.headers.get('location'), { redirect: 'manual', headers: { cookie: login } });
  const c = cookieOf(r, '__Host-meurpg_session'); if (!c) throw new Error('no session ' + r.status + await r.text());
  return c;
}
export class P {
  constructor(name, cookie, cid) { this.name = name; this.cookie = cookie; this.cid = cid; }
  async raw(path, body) {
    const [svc, m] = path.split('/'); const pk = PK[svc] ?? 'play';
    const r = await fetch(`${BASE}/meurpg.${pk}.v1.${svc}Service/${m}`, { method: 'POST', headers: { 'content-type': 'application/json', 'connect-protocol-version': '1', cookie: this.cookie, origin: BASE }, body: JSON.stringify(body) });
    const t = await r.text(); let j; try { j = JSON.parse(t); } catch { j = { text: t }; }
    return { s: r.status, j };
  }
  // c = call with campaign and key; returns json, or {ERR} when refused
  async c(path, body = {}, { quiet = false } = {}) {
    const b = { campaignId: this.cid, ...body }; if (b.key === true) { delete b.key; b.idempotencyKey = randomUUID(); }
    if (!b.campaignId) delete b.campaignId;
    const { s, j } = await this.raw(path, b);
    if (s !== 200) { const e = { ERR: j.code ?? s, msg: j.message ?? j.text, det: (j.details ?? []).map(d => d.debug ?? d.type) }; if (!quiet) console.log(`  !! ${this.name} ${path} ->`, JSON.stringify(e)); return e; }
    return j;
  }
  async upload(cid, png, name = 'm.png') {
    const f = new FormData(); f.append('campaign_id', cid); f.append('file', new Blob([png], { type: 'image/png' }), name);
    const r = await fetch(BASE + '/uploads/images', { method: 'POST', headers: { cookie: this.cookie, origin: BASE }, body: f });
    const t = await r.text(); if (r.status !== 201) throw new Error(t); return JSON.parse(t).id;
  }
  // Collects the live events until stop() is called.
  watch() {
    const ev = []; const ac = new AbortController(); const me = this;
    const msg = Buffer.from(JSON.stringify({ campaignId: this.cid })); const h = Buffer.alloc(5); h.writeUInt32BE(msg.length, 1);
    (async () => { try {
      const r = await fetch(`${BASE}/meurpg.play.v1.PlayService/WatchGameSession`, { method: 'POST', signal: ac.signal, headers: { 'content-type': 'application/connect+json', 'connect-protocol-version': '1', cookie: me.cookie, origin: BASE }, body: Buffer.concat([h, msg]) });
      let buf = Buffer.alloc(0); for await (const ch of r.body) { buf = Buffer.concat([buf, ch]); while (buf.length >= 5) { const n = buf.readUInt32BE(1); if (buf.length < 5 + n) break; const j = JSON.parse(buf.subarray(5, 5 + n)); buf = buf.subarray(5 + n); if (!j.heartbeat) ev.push(j); } }
    } catch (e) { if (!ac.signal.aborted) ev.push({ streamError: String(e) }); } })();
    return { ev, stop: () => ac.abort(), take: () => ev.splice(0).map(e => Object.keys(e).filter(k => k !== 'sessionSeq').join()).join(' ') };
  }
}
export function png(w, h, at) { // at(x,y) -> [r,g,b]
  const raw = Buffer.alloc((w * 3 + 1) * h); for (let y = 0; y < h; y++) for (let x = 0; x < w; x++) { const c = at(x, y); raw.set(c, y * (w * 3 + 1) + 1 + x * 3); }
  const crc = b => { let c = ~0; for (const v of b) { c ^= v; for (let k = 0; k < 8; k++) c = c & 1 ? (c >>> 1) ^ 0xedb88320 : c >>> 1; } return ~c >>> 0; };
  const ch = (t, d) => { const b = Buffer.concat([Buffer.from(t), d]); const o = Buffer.alloc(8 + b.length); o.writeUInt32BE(d.length); b.copy(o, 4); o.writeUInt32BE(crc(b), 4 + b.length); return o; };
  const ih = Buffer.alloc(13); ih.writeUInt32BE(w, 0); ih.writeUInt32BE(h, 4); ih[8] = 8; ih[9] = 2;
  return Buffer.concat([Buffer.from([137, 80, 78, 71, 13, 10, 26, 10]), ch('IHDR', ih), ch('IDAT', zlib.deflateSync(raw)), ch('IEND', Buffer.alloc(0))]);
}
export const sleep = ms => new Promise(r => setTimeout(r, ms));
export const key = () => randomUUID();
export const mid = (i, n) => Math.floor(((2 * i + 1) * 10000 + n) / (2 * n));
export const LEVELS = [[4], [4, 2], [4, 3], [4, 3], [4, 3, 2]];
const S = (a) => ({ strength: a[0], dexterity: a[1], constitution: a[2], intelligence: a[3], wisdom: a[4], charisma: a[5] });
export const PARTY = {
  mago: { name: 'Orfeu', raceKey: 'race:human', classKey: 'class:wizard', sub: 'subclass:evocation', sc: [8, 14, 14, 15, 12, 10], skills: ['skill:arcana', 'skill:investigation'], cantrips: ['spell:fire-bolt', 'spell:light', 'spell:mage-hand', 'spell:ray-of-frost'], spells: ['spell:mage-armor', 'spell:magic-missile', 'spell:shield', 'spell:fog-cloud', 'spell:misty-step', 'spell:darkness', 'spell:find-familiar', 'spell:burning-hands', 'spell:web', 'spell:sleep'], prep: ['spell:mage-armor', 'spell:magic-missile', 'spell:shield', 'spell:fog-cloud', 'spell:misty-step', 'spell:darkness'], weapons: ['equipment:dagger'] },
  druida: { name: 'Folha', raceKey: 'race:elf', subrace: 'subrace:high-elf', classKey: 'class:druid', sub: 'subclass:land', sc: [10, 14, 14, 12, 15, 8], skills: ['skill:perception', 'skill:nature'], cantrips: ['spell:produce-flame', 'spell:shillelagh', 'spell:druidcraft'], spells: ['spell:cure-wounds', 'spell:entangle', 'spell:faerie-fire', 'spell:pass-without-trace', 'spell:healing-word'], weapons: ['equipment:quarterstaff'], armor: 'equipment:leather-armor' },
  bruxo: { name: 'Zoraide', raceKey: 'race:tiefling', classKey: 'class:warlock', sub: 'subclass:fiend', sc: [8, 14, 14, 10, 12, 15], skills: ['skill:deception', 'skill:investigation'], cantrips: ['spell:eldritch-blast', 'spell:minor-illusion', 'spell:mage-hand'], spells: ['spell:charm-person', 'spell:expeditious-retreat', 'spell:hellish-rebuke', 'spell:darkness', 'spell:invisibility'], weapons: ['equipment:dagger'], armor: 'equipment:leather-armor' },
  ladina: { name: 'Pilar', raceKey: 'race:dwarf', subrace: 'subrace:hill-dwarf', classKey: 'class:rogue', sub: 'subclass:thief', sc: [12, 15, 14, 13, 10, 8], skills: ['skill:stealth', 'skill:perception', 'skill:investigation', 'skill:athletics'], cantrips: [], spells: [], weapons: ['equipment:shortsword', 'equipment:shortbow'], armor: 'equipment:leather-armor' },
  clerigo: { name: 'Bento', raceKey: 'race:human', classKey: 'class:cleric', sub: 'subclass:life', sc: [14, 10, 14, 8, 15, 12], skills: ['skill:medicine', 'skill:religion'], cantrips: ['spell:sacred-flame', 'spell:guidance', 'spell:light'], spells: ['spell:bless', 'spell:cure-wounds', 'spell:healing-word', 'spell:guiding-bolt'], weapons: ['equipment:mace'], armor: 'equipment:chain-mail', shield: true },
};
export function sheetOf(c, level = 4) {
  return { baseScores: S(c.sc), raceKey: c.raceKey, subraceKey: c.subrace, classes: [{ classKey: c.classKey, level, subclassKey: c.sub }],
    customBackground: { name: 'Aventureiro', skillKeys: ['skill:insight', 'skill:animal-handling'] }, skillProficiencyKeys: c.skills,
    hitPoints: { method: 'HIT_POINTS_METHOD_AVERAGE' }, armorKey: c.armor, shield: !!c.shield, weaponKeys: c.weapons, cantripKeys: c.cantrips, knownSpellKeys: c.spells, preparedSpellKeys: c.prep ?? c.spells, featureChoiceKeys: [] };
}
export async function choices(p, cid, sheet) {
  for (let i = 0; i < 12; i++) {
    const r = await p.c('Character/PreviewChoices', { campaignId: cid, kind: 'CHARACTER_KIND_PLAYER', sheet: { full: sheet } }); if (r.ERR) return;
    let ch = false; const taken = new Set();
    for (const g of r.groups ?? []) for (const o of g.choices ?? []) {
      let need = o.missing ?? 0; if (!need) continue;
      if (o.kind === 'CHOICE_KIND_ABILITY_SCORE_IMPROVEMENT') { sheet.extraAbilityBonuses ??= {}; const k = 'constitution'; const n = need; sheet.baseScores[k] -= n; sheet.extraAbilityBonuses[k] = (sheet.extraAbilityBonuses[k] ?? 0) + n; ch = true; continue; }
      for (const x of o.options ?? []) { if (need <= 0) break; if ((o.picked ?? []).includes(x.key) || sheet.featureChoiceKeys.includes(x.storedKey) || taken.has(x.key) || x.reasonPt || x.needsText) continue; if (/^(language|proficiency):/.test(x.key)) taken.add(x.key); sheet.featureChoiceKeys.push(x.storedKey); need--; ch = true; }
    }
    if (!ch) return;
  }
}
export async function makeChar(p, cid, c, level = 4, extra = {}) {
  const sheet = sheetOf(c, level); await choices(p, cid, sheet);
  const r = await p.c('Character/CreateCharacter', { campaignId: cid, kind: 'CHARACTER_KIND_PLAYER', name: c.name, sheet: { full: sheet }, key: true, ...extra });
  return r.character;
}
export async function invite(m, cid, who, o = {}) {
  const i = await m.c('Campaign/CreateInvite', { campaignId: cid, maxUses: 1, expiresIn: '3600s', ...o });
  for (const p of who) { await p.c('Campaign/AcceptInvite', { campaignId: undefined, token: i.token }); p.cid = cid; }
  return i;
}
