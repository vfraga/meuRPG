// A06-1, 26: asking for a roll with no scene open, on the screen; a save asked of an unconscious character; A01-18: one slot, two tabs, one moment.
import { people, FOUR, key, evidence, note } from './lib.mjs';
import { open, read, shot, close } from './ui.mjs';
import { party } from './party.mjs';
const P = 'play.v1.PlayService/', F = 'play.v1.CombatService/', K = 'play.v1.ContestService/', Z = 'play.v1.CastingService/';
evidence('A06-no-scene-and-zero');
const ppl = await people(FOUR); const { M, P1, P2 } = ppl;
const { id, ch } = await party(ppl, 'A06 Sem cena'); const g = (o) => ({ campaignId: id, idempotencyKey: key(), ...o }), url = `/campaigns/${id}/session`;
const m = await open(M, { url }); await m.waitForTimeout(700);
for (const t of ['Cena', 'Grupo']) { await m.getByRole('tab', { name: new RegExp(t) }).or(m.getByRole('button', { name: new RegExp(`${t}$`) })).first().click(); await m.waitForTimeout(500); console.log(`[M, no scene, tab ${t}] asks for a roll: ${/Teste em grupo|Pedir um teste/.test(await read(m, 6000))} | ${(await read(m, 1100)).slice(200)}`); await shot(m, `no-scene-${t}`, { keep: t === 'Cena' }); }
const v = async (c) => (await M.must(P + 'GetLiveSession', { campaignId: id })).vitals.find((x) => x.characterId === ch[c]);
await M.must(P + 'AdjustCharacterVitals', g({ characterId: ch.P1, hitPointsCurrent: 0, expectedRevision: (await v('P1')).revision ?? 0 }));
const q = (await M.must(K + 'RequestGroupCheck', g({ skillKey: 'save:dex', dc: 5, characterIds: [ch.P1], group: false }))).groupCheck; const r = await P1.must(K + 'RollGroupCheck', g({ groupCheckId: q.id, roll: { d20Faces: { first: 20, d20Face: 20, faces: [20] } } })).catch(() => P1.must(K + 'RollGroupCheck', g({ groupCheckId: q.id, roll: { rollInApp: true } })));
const gc = (await M.must(K + 'GetGroupCheck', { campaignId: id })).groupCheck; note(`unconscious, a Dexterity save against DC 5: ${JSON.stringify(gc.members[0]).slice(0, 500)}`); await M.must(K + 'CloseGroupCheck', g({ groupCheckId: q.id }));
note('two tabs, the same slot at the same moment, outside a fight, three times');
await M.must(P + 'AdjustCharacterVitals', g({ characterId: ch.P1, hitPointsCurrent: 3, expectedRevision: (await v('P1')).revision ?? 0 }));
for (let i = 0; i < 3; i++) { const b = { campaignId: id, casterCharacterId: ch.P2, spellKey: 'spell:cure-wounds', slot: { level: 1 }, targetIds: [ch.P1], rollInApp: true }, k = key(); const two = await Promise.all([k, i === 2 ? key() : k].map((x) => P2.call(Z + 'CastSpellOutsideCombat', { ...b, idempotencyKey: x }))); const s = await v('P2'); note(`${i === 2 ? 'two keys' : 'one key'}: ${two.map((x) => `${x.status} ${x.why} rolled ${x.b.cast?.rollTotal}`).join(' | ')}; Pensantus ${(await v('P1')).hitPointsCurrent}; slots ${JSON.stringify(s.spellSlots ?? s.slots ?? s).slice(0, 200)}`); }
await close();
