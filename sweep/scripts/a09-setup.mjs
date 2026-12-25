// A table of its own for A09: node a09-setup.mjs <state file>. The state file holds cookies: keep it outside the repository.
import * as L from './lib.mjs'; import { writeFileSync } from 'node:fs';
const out = process.argv[2], N = 24, R = 16; const ck = await Promise.all([7, 2, 3, 4].map(i => L.signIn('devidp-mesa-' + i)));
const M = new L.P('mestre', ck[0]), Z = new L.P('mago', ck[1]), D = new L.P('druida', ck[2]), B = new L.P('bruxo', ck[3]);
const cid = (await M.c('Campaign/CreateCampaign', { name: 'A clareira', xpMode: 'XP_MODE_ENEMIES', key: true })).campaign.id; M.cid = cid; await L.invite(M, cid, [Z, D, B], { maxUses: 5 });
const s = l => l.map(x => 'spell:' + x); const zs = s(['magic-missile', 'shield', 'mage-armor', 'misty-step', 'web', 'fireball', 'counterspell', 'burning-hands']);
const mk = async (p, base, lv, o) => { const r = await L.makeChar(p, cid, { ...base, ...o }, lv); return r?.id ?? r; };
const ids = { mago: await mk(Z, L.PARTY.mago, 5, { spells: zs, prep: zs }), druida: await mk(D, L.PARTY.druida, 4, { spells: s(['moonbeam', 'entangle', 'faerie-fire', 'healing-word', 'barkskin', 'cure-wounds']) }), bruxo: await mk(B, L.PARTY.bruxo, 5, { spells: s(['hold-person', 'hellish-rebuke', 'invisibility', 'darkness', 'charm-person', 'fly']) }) };
const wall = (x, y) => y === 0 || y === R - 1 || x === 0 || x === N - 1 || (x === 17 && y > 9);
const img = await M.upload(cid, L.png(N * 40, R * 40, (px, py) => wall(px / 40 | 0, py / 40 | 0) ? [40, 36, 32] : (px % 40 === 0 || py % 40 === 0) ? [110, 122, 90] : [150, 168, 122]), 'clareira.png');
const map = (await M.c('Map/CreateMap', { name: 'Clareira', imageId: img, key: true })).map.id; await M.c('Map/SetMapGrid', { mapId: map, columns: N }); const sq = []; for (let y = 0; y < R; y++) for (let x = 0; x < N; x++) if (wall(x, y)) sq.push({ col: x, row: y }); await M.c('Map/PaintMapCells', { mapId: map, layer: 'MAP_LAYER_WALL', value: 1, squares: sq });
await M.c('Play/StartGameSession', { key: true }); await M.c('Play/SetCurrentMap', { mapId: map });
const at = (c, r) => ({ xBp: L.mid(c, N), yBp: L.mid(r, R) }); for (const [n, c, r] of [['druida', 3, 6], ['mago', 3, 8], ['bruxo', 3, 10]]) await M.c('Map/PlaceMapToken', { mapId: map, characterId: ids[n], ...at(c, r) });
writeFileSync(out, JSON.stringify({ cid, ids, map, N, R, ck })); console.log(JSON.stringify(ids), map);
