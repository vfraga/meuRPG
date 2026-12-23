// The sweep's own driver: the public API over HTTP, as several people. Cookies stay outside the repository.
import fs from 'node:fs';
import os from 'node:os';
import path from 'node:path';
import crypto from 'node:crypto';
import { fileURLToPath } from 'node:url';

export const BASE = process.env.BASE ?? 'http://localhost:8080';
const STATE = path.join(os.homedir(), 'sweep-state');
const EVIDENCE = path.join(path.dirname(fileURLToPath(import.meta.url)), '..', 'evidence');
export const key = () => crypto.randomUUID();
export const sleep = (ms) => new Promise((r) => setTimeout(r, ms));

const SECRET = /"(token|cookie|csrf\w*)":\s*"[^"]*"/gi;
const clean = (v) => JSON.parse(JSON.stringify(v ?? null).replace(SECRET, '"$1":"<cut>"'));

let log = null;
export function evidence(name) {
  fs.mkdirSync(EVIDENCE, { recursive: true });
  log = path.join(EVIDENCE, `${name}.jsonl`);
  fs.writeFileSync(log, '');
}
export function note(text) {
  console.log(`# ${text}`);
  if (log) fs.appendFileSync(log, JSON.stringify({ note: text }) + '\n');
}

function eat(jar, res) {
  for (const c of res.headers.getSetCookie()) {
    const [pair] = c.split(';');
    const i = pair.indexOf('=');
    const [k, v] = [pair.slice(0, i), pair.slice(i + 1)];
    if (v) jar[k] = v;
    else delete jar[k];
  }
}
const cookie = (jar) => Object.entries(jar).map(([k, v]) => `${k}=${v}`).join('; ');

/** Signs in through the provider's page, one device. */
async function signIn(name, tries = 0) {
  const jar = {};
  let res = await fetch(`${BASE}/auth/login?return_to=/`, { redirect: 'manual' });
  for (let i = 0; res.status === 429 && i < 12; i++) { await sleep(3200); res = await fetch(`${BASE}/auth/login?return_to=/`, { redirect: 'manual' }); }
  eat(jar, res);
  const authorize = res.headers.get('location');
  const idpJar = {};
  res = await fetch(authorize, { redirect: 'manual' });
  eat(idpJar, res);
  const html = await res.text();
  const form = html.split('<form').slice(1).find((f) => f.includes(`>${name}<`));
  if (!form) throw new Error(`no test user ${name} on the provider's page`);
  const un = (s) => s.replace(/&amp;/g, '&').replace(/&#43;/g, '+').replace(/&#34;|&quot;/g, '"');
  const fields = new URLSearchParams();
  const button = form.match(new RegExp(`<button[^>]*>${name}<`))[0];
  for (const m of [...form.matchAll(/<input[^>]*>/g), [button]]) {
    const n = m[0].match(/name="([^"]*)"/)?.[1];
    if (n) fields.append(n, un(m[0].match(/value="([^"]*)"/)?.[1] ?? ''));
  }
  const action = new URL(un(form.match(/action="([^"]*)"/)?.[1] ?? authorize), authorize);
  const post = /method="post"/i.test(form);
  if (!post) action.search = fields.toString();
  res = await fetch(action, { method: post ? 'POST' : 'GET', body: post ? fields : undefined, redirect: 'manual', headers: { cookie: cookie(idpJar) } });
  const back = res.headers.get('location');
  if (!back) throw new Error(`sign-in of ${name}: ${res.status}`);
  res = await fetch(back, { redirect: 'manual', headers: { cookie: cookie(jar) } });
  eat(jar, res);
  if (!Object.keys(jar).some((k) => k.includes('session'))) { if (tries > 8) throw new Error(`${name}: the callback answered ${res.status}`); await sleep(5000); return signIn(name, tries + 1); }
  return jar;
}

export class Person {
  constructor(who, name, jar) { Object.assign(this, { who, name, jar }); }
  /** One call; never throws on a refusal. quiet leaves it out of the evidence. */
  async call(method, body = {}, { quiet = false } = {}) {
    const t = performance.now();
    const res = await fetch(`${BASE}/meurpg.${method}`, {
      method: 'POST',
      headers: { 'content-type': 'application/json', 'connect-protocol-version': '1', cookie: cookie(this.jar) },
      body: JSON.stringify(body),
    });
    const text = await res.text();
    let answer;
    try { answer = JSON.parse(text); } catch { answer = { raw: text.slice(0, 300) }; }
    const ms = Math.round(performance.now() - t);
    if (log && !quiet) fs.appendFileSync(log, JSON.stringify({ who: this.who, call: method, body: clean(body), status: res.status, ms, answer: clean(answer) }) + '\n');
    return { ok: res.ok, status: res.status, ms, b: answer, why: res.ok ? '' : `${answer.code}: ${answer.message} ${(answer.details ?? []).map((d) => JSON.stringify(d.debug)).join(' ')}` };
  }
  /** A call that must work for the run to go on. */
  async must(method, body, o) {
    const r = await this.call(method, body, o);
    if (!r.ok) throw new Error(`${this.who} ${method}: ${r.status} ${r.why}`);
    return r.b;
  }
  /** The live stream: events are pushed to .events until stop(). */
  watch(campaignId) {
    const events = [];
    const ac = new AbortController();
    const json = Buffer.from(JSON.stringify({ campaignId }));
    const head = Buffer.alloc(5);
    head.writeUInt32BE(json.length, 1);
    const done = (async () => {
      const res = await fetch(`${BASE}/meurpg.play.v1.PlayService/WatchGameSession`, {
        method: 'POST', signal: ac.signal, body: Buffer.concat([head, json]),
        headers: { 'content-type': 'application/connect+json', 'connect-protocol-version': '1', cookie: cookie(this.jar) },
      });
      let buf = Buffer.alloc(0);
      for await (const chunk of res.body) {
        buf = Buffer.concat([buf, chunk]);
        while (buf.length >= 5 && buf.length >= 5 + buf.readUInt32BE(1)) {
          const n = buf.readUInt32BE(1);
          events.push({ at: Date.now(), flag: buf[0], ...JSON.parse(buf.subarray(5, 5 + n).toString() || '{}') });
          buf = buf.subarray(5 + n);
        }
      }
    })().catch((e) => { if (e.name !== 'AbortError') events.push({ at: Date.now(), error: String(e) }); });
    return { events, stop: () => ac.abort(), done, kinds: () => events.map((e) => Object.keys(e).find((k) => !['at', 'flag', 'sessionSeq'].includes(k))) };
  }
}

/** The people by their short name; the sign-in is kept between scripts. device gives a second session. */
export async function people(spec) {
  const file = path.join(STATE, 'cookies.json');
  const kept = fs.existsSync(file) ? JSON.parse(fs.readFileSync(file)) : {};
  const out = {}; const was = JSON.stringify(kept);
  // Written beside and renamed, and only when a sign-in changed: scripts run at the same time.
  const keep = () => { const t = JSON.stringify(kept); if (t === was) return; fs.writeFileSync(`${file}.${process.pid}`, t, { mode: 0o600 }); fs.renameSync(`${file}.${process.pid}`, file); };
  for (const [who, name] of Object.entries(spec)) {
    let p = kept[`${who}:${name}`] && new Person(who, name, kept[`${who}:${name}`]);
    if (!p || !(await p.call('identity.v1.IdentityService/GetMe', {}, { quiet: true })).ok) p = new Person(who, name, await signIn(name));
    kept[`${who}:${name}`] = p.jar;
    keep();
    out[who] = p;
  }
  return out;
}
export const FOUR = { M: 'Mestre Teste', P1: 'Jogador Teste', P2: 'E-mail Não Verificado', P3: 'Sessões Teste' };

export const state = {
  file: path.join(STATE, 'state.json'),
  get() { return fs.existsSync(this.file) ? JSON.parse(fs.readFileSync(this.file)) : {}; },
  set(o) { fs.writeFileSync(this.file, JSON.stringify({ ...this.get(), ...o }, null, 1)); },
};

const S = 'characters.v1.CharacterService/';
/** A player's sheet of one class; the open choices are filled from what the server offers. */
export async function character(p, campaignId, o) {
  const [strength, dexterity, constitution, intelligence, wisdom, charisma] = o.scores;
  const full = {
    baseScores: { strength, dexterity, constitution, intelligence, wisdom, charisma },
    raceKey: o.race, subraceKey: o.subrace, classes: [{ classKey: o.cls, level: o.level ?? 3, subclassKey: o.sub }],
    customBackground: { name: 'Viajante', skillKeys: o.bg ?? ['skill:arcana', 'skill:history'] },
    skillProficiencyKeys: o.skills, hitPoints: { method: 'HIT_POINTS_METHOD_AVERAGE' }, featureChoiceKeys: [], ...o.more,
  };
  const kind = o.kind ?? 'CHARACTER_KIND_PLAYER';
  for (let round = 0; round < 12; round++) {
    const r = await p.call(S + 'PreviewChoices', { campaignId, kind, sheet: { full }, forPlayer: o.forPlayer }, { quiet: true });
    if (!r.ok) break;
    let added = false;
    const now = new Set();
    for (const c of (r.b.groups ?? []).flatMap((g) => g.choices ?? [])) {
      let need = c.missing ?? 0;
      for (const x of c.options ?? []) {
        if (!need) break;
        if (x.reasonPt || x.needsText || c.picked?.includes(x.key) || full.featureChoiceKeys.includes(x.storedKey) || now.has(x.key)) continue;
        now.add(x.key); full.featureChoiceKeys.push(x.storedKey); need--; added = true;
      }
    }
    if (!added) break;
  }
  return p.call(S + 'CreateCharacter', { campaignId, kind, name: o.name, sheet: { full }, forPlayer: o.forPlayer, abilityMethod: o.method ?? 'ABILITY_METHOD_STANDARD_ARRAY', idempotencyKey: key() });
}
/** Invites one person in, with no approval. */
export async function join(m, p, campaignId, approval = false) {
  const { token } = await m.must('campaigns.v1.CampaignService/CreateInvite', { campaignId, maxUses: 1, expiresIn: '604800s', requiresApproval: approval });
  return p.must('campaigns.v1.CampaignService/AcceptInvite', { token });
}
