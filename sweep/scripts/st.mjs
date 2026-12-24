// Loads the prepared table and offers short helpers.
import * as L from './lib.mjs'; import { readFileSync } from 'node:fs';
export * from './lib.mjs';
export const st = JSON.parse(readFileSync(process.env.ST ?? process.env.HOME + '/p1-notes/st.json'));
export const W = {}; st.people.forEach((n, i) => { W[n] = new L.P(n, st.ck[i], st.cid); });
export const { ids, maps, npc, cid, N, R } = st;
export const at = (c, r) => ({ xBp: L.mid(c, N), yBp: L.mid(r, R) });
export const sq = t => t && [Math.floor(t.xBp * N / 10000), Math.floor(t.yBp * R / 10000)].join(',');
export const show = (l, x) => console.log(l, typeof x === 'string' ? x : JSON.stringify(x));
export const tokens = async (p, map) => { const r = await p.c('Map/GetMap', { mapId: map }, { quiet: true }); return r.ERR ? r.ERR : (r.tokens ?? []).map(t => `${t.name}@${sq(t)}${t.hidden ? '(escondido)' : ''}`).join(' ') + ' | pts: ' + (r.points ?? []).map(q => q.name + (q.trap ? ':' + q.trap.state : '')).join(','); };
export const seen = async (p, map) => { const v = await p.c('Map/GetMapVision', { mapId: map }, { quiet: true }); if (v.ERR || !v.states) return v.ERR ?? 'sem estados'; const b = Buffer.from(v.states, 'base64'); const o = []; for (let y = 0; y < R; y++) { let s = ''; for (let x = 0; x < N; x++) s += '.oDB456789'[b[y * N + x]] ?? '?'; o.push(s); } return o.join('\n'); };
