// A16-21, 23, part two: next week a new session: what is where it stood; the last session looked up by a player and by the master.
import { evidence, note, sleep } from './lib.mjs';
import { open, read, shot, close } from './ui.mjs';
import { table, load, save, F, P, g as G, fight, agree, sameFight, entries, vitals } from './evening.mjs';
process.on('uncaughtException', (e) => { console.log('STOP', e.message.split('\n')[0]); process.exit(1); });
evidence('A16-23-next-week'); const p = await table(); const { M } = p; const st = load(); const { id, enc, ch } = st; const g = G(id), url = `/campaigns/${id}/session`; 
const s2 = (await M.call(P + 'ListGameSessions', { campaignId: id })).b; console.log('sessions', JSON.stringify(s2).slice(0, 500)); const last = (s2.gameSessions ?? s2.sessions)[0]; for (const k of ['M', 'D']) { const r = await p[k].call(P + 'GetSessionSummary', { campaignId: id, gameSessionId: last.id }); console.log(`summary for ${k}`, r.status, r.why, JSON.stringify(r.b).length, 'names Goblin 4:', /Goblin 4/.test(JSON.stringify(r.b)), JSON.stringify(r.b).slice(0, 900)); }
const n = await M.call(P + 'StartGameSession', g({})); note(`next week: ${n.status} ${n.why}`); await sleep(1500); const f = await fight(M, id); note(`the fight in the new session: ${f ? f.name + ' ' + f.status : 'none'}`); await agree(p, id, 'next week'); for (const k of ['A', 'B', 'D', 'W', 'Z']) { const r = await p[k].call(P + 'GetLiveSession', { campaignId: id }); if (!r.ok) note(`${k}: ${r.why}`); }
const d = await open(p.D, { phone: true, url }); console.log('[D next week]', (await read(d, 900)).slice(60)); await close();
