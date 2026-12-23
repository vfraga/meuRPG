// A06-6, 7, 8, 10, 11, 20, 25, 26 over the API: outside a fight.
import zlib from 'node:zlib';
import { people, FOUR, key, evidence, note, BASE } from './lib.mjs';
import { party } from './party.mjs';
const P = 'play.v1.PlayService/', F = 'play.v1.CombatService/', K = 'play.v1.ContestService/', MP = 'maps.v1.MapService/', D = 'maps.v1.DungeonService/', C = 'campaigns.v1.CampaignService/';
evidence('A06-more');
const ppl = await people(FOUR); const { M, P1, P2, P3 } = ppl; const who = { P1, P2, P3 };
const { id, ch } = await party(ppl, 'A06 Grupo'); const g = (o) => ({ campaignId: id, idempotencyKey: key(), ...o });
const me = {}; for (const k of ['P1', 'P2', 'P3']) { const u = await who[k].must('identity.v1.IdentityService/GetMe', {}, { quiet: true }); me[k] = u.user?.id ?? u.id ?? u.userId; }
const map = (await M.must(D + 'CreateDungeonMap', g({ name: 'Cripta', seed: '7' }))).map;
const point = async (name) => (await M.must(MP + 'CreateMapPoint', g({ mapId: map.id, kind: 'MAP_POINT_KIND_SCENE', name, xBp: 5000, yBp: 5000 }))).point.id;
const crypt = await point('Cripta'), inn = await point('Taverna');
const act = (await M.must(MP + 'AddSceneAction', g({ mapId: map.id, pointId: crypt, key: 'skill:athletics', dc: 10 }))).action.id;
note('6: Help outside a fight'); const h = await P2.call(K + 'Help', g({ combatantId: ch.P2, allyId: ch.P1, kind: 'HELP_KIND_CHECK', taskKey: 'skill:athletics' })); note(`Help with no encounter: ${h.status} ${h.why}`);
note('7: a contest with an NPC outside a fight'); const n = await M.call(P + 'RollNpcCheck', g({ monsterKey: 'monster:goblin', checkKey: 'skill:insight', rollInApp: true })); note(`RollNpcCheck: ${n.status} ${n.why} ${JSON.stringify(n.b).slice(0, 420)}`);
const st = await M.call(K + 'StartContest', g({ attackerId: ch.P1, targetId: ch.P2 })); note(`StartContest with no encounter: ${st.status} ${st.why}`);
note('8: one request for two characters, each judged against a DC only');
const q = (await M.must(K + 'RequestGroupCheck', g({ skillKey: 'skill:athletics', dc: 10, characterIds: [ch.P1, ch.P2], group: false }))).groupCheck; await Promise.all([P1, P2].map((p) => p.must(K + 'RollGroupCheck', g({ groupCheckId: q.id, roll: { rollInApp: true } })))); const mr = (await M.must(K + 'GetGroupCheck', { campaignId: id })).groupCheck; note(`master: ${JSON.stringify(mr.members.map((x) => [x.name ?? x.characterName, x.roll?.total, x.passed]))}`); await M.must(K + 'CloseGroupCheck', g({ groupCheckId: q.id }));
note('25: split: the scene of the crypt for P1 and P2 only'); await M.must(P + 'OpenScene', { campaignId: id, pointId: crypt, audience: { userIds: [me.P1, me.P2] } });
for (const k of ['P1', 'P2', 'P3']) { const r = await who[k].call(P + 'GetOpenScene', { campaignId: id }); note(`${k} reads the scene: ${r.status} ${JSON.stringify(r.b).slice(0, 160)}`); }
const asked = await P3.call(P + 'RollSceneCheck', g({ actionId: act, rollInApp: true })); note(`P3 rolls in the crypt: ${asked.status} ${asked.why}`);
await M.must(P + 'SendSessionMessage', g({ body: 'A tampa se move.', text: 'A tampa se move.' })).catch(async () => {}); for (const k of ['P1', 'P3']) note(`${k} conversation: ${JSON.stringify((await who[k].call(P + 'ListSessionMessages', { campaignId: id })).b).slice(0, 260)}`);
const r1 = await P1.must(P + 'RollSceneCheck', g({ actionId: act, rollInApp: true })); note(`P1 rolls in the crypt: ${r1.roll?.roll?.total}`);
await M.must(P + 'OpenScene', { campaignId: id, pointId: inn, audience: { userIds: [me.P3] } }); for (const k of ['P1', 'P3']) note(`after opening the inn for P3, ${k} reads: ${JSON.stringify((await who[k].call(P + 'GetOpenScene', { campaignId: id })).b).slice(0, 120)}`);
await M.must(P + 'OpenScene', { campaignId: id, pointId: crypt, audience: { userIds: [me.P1, me.P2] } }); const back = await P1.call(P + 'RollSceneCheck', g({ actionId: act, rollInApp: true })); note(`back in the crypt, P1 tries again: ${back.status} ${back.why}`); note(`master's crypt keeps the rolls: ${JSON.stringify((await M.must(P + 'GetOpenScene', { campaignId: id }))).match(/"rolls?":\[.{0,260}/)?.[0]}`);
note('20: an image for one, then for all');
const crc = (b) => { let c = ~0; for (const x of b) { c ^= x; for (let i = 0; i < 8; i++) c = (c >>> 1) ^ (0xedb88320 & -(c & 1)); } return ~c >>> 0; };
const chunk = (t, d) => { const b = Buffer.concat([Buffer.from(t), d]), l = Buffer.alloc(4), e = Buffer.alloc(4); l.writeUInt32BE(d.length); e.writeUInt32BE(crc(b)); return Buffer.concat([l, b, e]); };
const ih = Buffer.alloc(13); ih.writeUInt32BE(400, 0); ih.writeUInt32BE(300, 4); ih[8] = 8; ih[9] = 2; const raw = Buffer.concat(Array.from({ length: 300 }, (_, y) => Buffer.concat([Buffer.from([0]), Buffer.from(Array.from({ length: 1200 }, (_, x) => (x * y) % 251))])));
const png = Buffer.concat([Buffer.from([137, 80, 78, 71, 13, 10, 26, 10]), chunk('IHDR', ih), chunk('IDAT', zlib.deflateSync(raw)), chunk('IEND', Buffer.alloc(0))]);
const fd = new FormData(); fd.append('campaign_id', id); fd.append('file', new Blob([png], { type: 'image/png' }), 'carta.png'); const up = await fetch(BASE + '/uploads/images', { method: 'POST', body: fd, headers: { cookie: Object.entries(M.jar).map(([k, v]) => `${k}=${v}`).join('; ') } }); const img = await up.json().catch(() => ({})); note(`upload ${up.status} ${JSON.stringify(img).slice(0, 200)}`);
await M.must(P + 'CloseScene', { campaignId: id });
const shown = async (p) => { const s = await p.must(P + 'GetLiveSession', { campaignId: id }); return s.shownImage ? 'sees it' : 'nothing'; };
if (img.id) for (const [n2, audience] of [['P1 only', { kind: 'IMAGE_AUDIENCE_KIND_CHOSEN_PLAYERS', userIds: [me.P1] }], ['all', { kind: 'IMAGE_AUDIENCE_KIND_WHOLE_TABLE' }], ['taken away', null]]) { const r = await M.call(P + 'SetShownImage', { campaignId: id, imageId: audience ? img.id : '', ...(audience ? { audience } : {}) }); note(`${n2}: ${r.status} ${r.why}; P1 ${await shown(P1)}, P2 ${await shown(P2)}, P3 ${await shown(P3)}`); }
note('26: a trap outside a fight'); const tps = (await M.must('rules.v1.ContentService/ListTrapPresets', { campaignId: id }, { quiet: true })).presets; const tp = tps.find((t) => /pit|poison-darts|needle/.test(t.key)) ?? tps[0]; note(`the trap is ${tp.key}: ${tp.descriptionPt?.slice(0, 200)}`); const presets = await M.call('maps.v1.MapService/CreateMapPoint', g({ mapId: map.id, kind: 'MAP_POINT_KIND_TRAP', name: 'Fosso', xBp: 4000, yBp: 4000, trap: { presetKey: tp.key, noticeDc: tp.noticeDc, findDc: tp.findDc, areaSize: tp.areaSize, trigger: 'TRAP_TRIGGER_MANUAL', effect: tp.effect } })); note(`trap: ${presets.status} ${presets.why}`);
if (presets.ok) { await M.must(P + 'SetCurrentMap', { campaignId: id, mapId: map.id });
  const no = await M.call(MP + 'GetTrapNoticers', { campaignId: id, mapId: map.id, pointId: presets.b.point.id }); note(`10: who would notice: ${JSON.stringify(no.b).slice(0, 700)}`);
  const f = await M.call(P + 'FireTrap', g({ mapId: map.id, pointId: presets.b.point.id, targetIds: [ch.P1, ch.P2] })); note(`fire: ${f.status} ${f.why} ${JSON.stringify(f.b).slice(0, 900)}`);
  const dm = await M.call(P + 'ListTrapDamages', { campaignId: id }); note(`damages: ${JSON.stringify(dm.b).slice(0, 700)}`); note(`hit points: ${JSON.stringify((await M.must(P + 'GetLiveSession', { campaignId: id })).vitals.map((v) => [v.characterId === ch.P1 ? 'P1' : v.characterId === ch.P2 ? 'P2' : 'P3', v.hitPointsCurrent]))}`); }
note('11: hiding before the fight'); const gs = (await M.must(K + 'RequestGroupCheck', g({ skillKey: 'skill:stealth', dc: 9, group: true }))).groupCheck; for (const k of ['P1', 'P2', 'P3']) await who[k].must(K + 'RollGroupCheck', g({ groupCheckId: gs.id, roll: { d20Faces: { faces: [19], first: 19, d20Face: 19 } } })).catch(async () => who[k].must(K + 'RollGroupCheck', g({ groupCheckId: gs.id, roll: { rollInApp: true } })));
await M.must(K + 'CloseGroupCheck', g({ groupCheckId: gs.id })); const e = (await M.must(F + 'StartEncounter', g({ name: 'Ogro', participants: ['P1', 'P2', 'P3'].map((k) => ({ characterId: ch[k], count: 1 })), monsters: [{ creatureKey: 'monster:ogre', count: 1 }], monstersHidden: false, mode: 'ENCOUNTER_MODE_THEATRE' }))).encounter;
const s = await M.call(K + 'GetSurpriseSuggestion', { campaignId: id, encounterId: e.id }); note(`who is surprised, says the app, after three Stealth rolls: ${s.status} ${JSON.stringify(s.b).slice(0, 700)}`);
process.exit(0);
