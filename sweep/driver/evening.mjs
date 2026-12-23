// The evening's own helpers: seven people on two devices each, what they all read, and the state between the parts.
import fs from 'node:fs';
import os from 'node:os';
import path from 'node:path';
import { people, note, key } from './lib.mjs';
const FILE = path.join(os.homedir(), 'sweep-state', 'evening.json');
export const load = () => (fs.existsSync(FILE) ? JSON.parse(fs.readFileSync(FILE)) : {});
export const save = (o) => fs.writeFileSync(FILE, JSON.stringify({ ...load(), ...o }, null, 1), { mode: 0o600 });
const SPEC = Object.fromEntries(['M', 'A', 'B', 'D', 'W', 'Z', 'L'].flatMap((k, i) => [[k, `Mesa ${i + 1}`], [`${k}2`, `Mesa ${i + 1}`]]));
export const table = () => people(SPEC);
export const PLAYERS = ['A', 'B', 'D', 'W', 'Z'];
export const P = 'play.v1.PlayService/', F = 'play.v1.CombatService/', K = 'play.v1.ContestService/', R = 'play.v1.ResourceService/', Z = 'play.v1.CastingService/', S = 'characters.v1.CharacterService/', C = 'campaigns.v1.CampaignService/', X = 'progression.v1.ProgressionService/', MP = 'maps.v1.MapService/', TC = 'rules.v1.TableContentService/';
export const g = (id) => (o) => ({ campaignId: id, idempotencyKey: key(), ...o });
export const vitals = async (p, id) => (await p.must(P + 'GetLiveSession', { campaignId: id }, { quiet: true })).vitals ?? [];
const slots = (v) => (v.spellSlots ?? []).map((s) => `${s.total - (s.used ?? 0)}/${s.total}`).join(' ') + [v.pactSlots].flat().filter(Boolean).map((s) => ` pact ${s.total - (s.used ?? 0)}/${s.total}`).join('');
export const line = (v) => `${v.name} ${v.hitPointsCurrent ?? 0}/${v.hitPointsMax} [${slots(v)}]`;
/** Every device's own numbers against the master's; prints the master's and each difference. */
export async function agree(ppl, id, label) {
  const m = await vitals(ppl.M, id); const by = Object.fromEntries(m.map((v) => [v.characterId, line(v)]));
  const bad = [];
  await Promise.all(Object.entries(ppl).filter(([k]) => k !== 'M' && k[0] !== 'L').map(async ([k, p]) => { for (const v of await vitals(p, id)) if (by[v.characterId] !== line(v)) bad.push(`${k} reads ${line(v)}, the master ${by[v.characterId]}`); }));
  note(`${label}: ${m.map(line).join('; ')} | ${bad.length ? 'DIFFERENT: ' + bad.join(' / ') : 'all devices agree'}`);
}
export const fight = async (p, id) => (await p.must(F + 'GetEncounter', { campaignId: id }, { quiet: true })).encounter;
export const show = (e) => `round ${e.round} turn ${e.combatants.find((c) => c.id === e.currentCombatantId)?.label}: ${e.combatants.map((c) => `${c.label}${c.hidden ? '(hidden)' : ''} ${c.initiative ?? '?'} ${c.hitPointsCurrent ?? c.state ?? ''}${c.conditions?.length ? ` ${c.conditions}` : ''}${c.concentrationSpell ? ` conc ${c.concentrationSpell}` : ''}`).join(', ')}`;
/** One combatant's weapon attack to the end of its damage: rolled by p, applied by the master. */
export async function attack(ppl, id, e, k, who, target, { d20, name, asMaster } = {}) {
  const p = asMaster ? ppl.M : ppl[k], G = g(id), a = e.combatants.find((c) => c.label === who), t = e.combatants.find((c) => c.label === target);
  const o = await p.must(F + 'GetTurnOptions', { campaignId: id, encounterId: e.id, combatantId: a.id }, { quiet: true }); const list = (o.options?.attacks ?? []).map((x) => x.attack); const at = list.find((x) => (name ? new RegExp(name, 'i').test(x.namePt ?? x.name) : true));
  if (!at) return note(`${who}: no attack found in ${JSON.stringify(o).slice(0, 400)}`);
  const r = await p.call(F + 'RollAttack', G({ encounterId: e.id, attackerId: a.id, attackKey: at.key, targetId: t.id, ...(d20 ? { d20Face: d20 } : { rollInApp: true }) }));
  if (!r.ok) return note(`${who} attacks ${target} with ${at.namePt ?? at.key}: ${r.status} ${r.why}`), r;
  const text = `${who} attacks ${target} with ${at.namePt ?? at.key}: ${r.b.outcome ?? r.b.attack?.outcome ?? r.b.entry?.outcome ?? JSON.stringify(r.b).slice(0, 200)}`; await settle(ppl, id, p, text); return r;
}
export const entries = async (p, id, enc) => ((await p.must(F + 'ListCombatLog', { campaignId: id, encounterId: enc }, { quiet: true })).rounds ?? []).flatMap((r) => r.entries ?? []);
/** Rolls and applies every damage that waits. */
export async function settle(ppl, id, p, text = '') {
  const G = g(id); let done = '';
  for (let i = 0; i < 8; i++) { const e = await fight(ppl.M, id); const to = await ppl.M.must(F + 'GetTurnOptions', { campaignId: id, encounterId: e.id, combatantId: e.currentCombatantId }, { quiet: true }); const w = (to.pendingDamages ?? []).filter((d) => !/APPLIED|DISCARDED/.test(d.status ?? '')); if (!w.length) break; const d = w[0];
    if (!/ROLLED/.test(d.status ?? '')) { const r = await p.call(F + 'RollDamage', G({ encounterId: e.id, pendingDamageId: d.id, rollInApp: true })); if (!r.ok) done += ` roll ${r.why}`; }
    const x = await ppl.M.call(F + 'ApplyPendingDamage', G({ encounterId: e.id, pendingDamageId: d.id })); done += x.ok ? ' applied' : ` apply ${x.why.slice(0, 160)}`; if (!x.ok) break; }
  note(text + done);
}
export const cast = (ppl, id, e, k, who, spellKey, targets, o = {}) => ppl[k].call(F + 'CastSpell', g(id)({ encounterId: e.id, casterId: e.combatants.find((c) => c.label === who).id, spellKey, targets: targets.map(([l, darts]) => ({ combatantId: e.combatants.find((c) => c.label === l).id, ...(darts ? { darts } : {}) })), rollInApp: true, ...o }));
export async function end(ppl, id, k) { const e = await fight(ppl.M, id); return ppl[k].call(F + 'EndTurn', g(id)({ encounterId: e.id, expectedCombatantId: e.currentCombatantId, expectedRound: e.round })); }
/** Every device's fight against the master's: the turn, the round and what a player may read. */
export async function sameFight(ppl, id, label) {
  const m = await fight(ppl.M, id), bad = []; await Promise.all(Object.entries(ppl).filter(([k]) => !/^[ML]/.test(k)).map(async ([k, p]) => { const e = await fight(p, id); if (e.round !== m.round || e.currentCombatantId !== m.currentCombatantId) bad.push(`${k}: round ${e.round}, turn ${e.currentCombatantId}`); if (/Goblin 4/.test(JSON.stringify(e)) && m.combatants.some((c) => c.label === 'Goblin 4' && c.hidden)) bad.push(`${k} reads the hidden one`); }));
  note(`${label}: ${show(m)} | ${bad.length ? 'DIFFERENT ' + bad.join('; ') : 'all devices agree'}`); return m;
}
