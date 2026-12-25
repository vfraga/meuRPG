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
const cells = (b64, bits) => { const b = Buffer.from(b64 ?? '', 'base64'); const per = 8 / bits; return (x, y) => { const k = y * N + x; return ((b[k / per | 0] ?? 0) >> ((k % per) * bits)) & ((1 << bits) - 1); }; };
// . never seen, # wall, g grey (darkvision), d dim, B bright, r remembered
export const seen = async (p, map, as) => { const v = await p.c('Map/GetMapVision', { mapId: map, asCharacterId: as }, { quiet: true }); if (v.ERR) return v.ERR; const g = cells(v.states, 4); return Array.from({ length: R }, (_, y) => Array.from({ length: N }, (_, x) => '.#gdBr'[g(x, y)]).join('')).join('\n'); };
export const doors = async (p, map) => { const l = await p.c('Map/GetMapLayers', { mapId: map }, { quiet: true }); if (l.ERR) return l.ERR; const g = cells(l.doors, 4), w = cells(l.wall, 1), o = []; for (let y = 0; y < R; y++) for (let x = 0; x < N; x++) if (g(x, y)) o.push(`${x},${y}:${['', 'open', 'closed', 'locked', 'barred', 'SECRET'][g(x, y)] ?? g(x, y)}`); return o.join(' '); };
