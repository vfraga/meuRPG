// Prepares the two campaigns: node setup.mjs <state file>. The state file holds cookies: keep it outside the repository.
import * as L from './lib.mjs'; import { writeFileSync } from 'node:fs';
const [,, out] = process.argv; const N = 24, R = 16;
const subs = [1,2,3,4,5,6,7].map(i => 'devidp-mesa-' + i); const ck = await Promise.all(subs.map(L.signIn));
const M = new L.P('mestre', ck[0]); const pl = ['mago','druida','bruxo','ladina','clerigo'].map((n, i) => [n, new L.P(n, ck[i + 1])]);
const cid = (await M.c('Campaign/CreateCampaign', { name: 'Torre Partida', xpMode: 'XP_MODE_ENEMIES', key: true })).campaign.id; M.cid = cid;
await L.invite(M, cid, pl.map(x => x[1]), { maxUses: 6 });
const ids = {}; for (const [n, p] of pl) ids[n] = (await L.makeChar(p, cid, L.PARTY[n], 4)).id;
// two floors: rooms joined by a corridor with a door, a pit, a chasm, a pool
export const wall = (x, y) => y === 0 || y === R - 1 || x === 0 || x === N - 1 || (x === 7 && y !== 5) || (x === 15 && y !== 5) || (x > 7 && x < 15 && (y < 4 || y > 6));
const pic = t => L.png(N * 40, R * 40, (px, py) => wall(px / 40 | 0, py / 40 | 0) ? [40, 36, 32] : (px % 40 === 0 || py % 40 === 0) ? [120, 108, 90] : t);
const maps = {};
for (const [n, t] of [['terreo', [168, 151, 122]], ['porao', [120, 140, 150]]]) {
  const img = await M.upload(cid, pic(t), n + '.png'); const m = (await M.c('Map/CreateMap', { name: n === 'terreo' ? 'Térreo' : 'Porão', imageId: img, key: true })).map; maps[n] = m.id;
  await M.c('Map/SetMapGrid', { mapId: m.id, columns: N });
  const sq = []; for (let y = 0; y < R; y++) for (let x = 0; x < N; x++) if (wall(x, y)) sq.push({ col: x, row: y });
  await M.c('Map/PaintMapCells', { mapId: m.id, layer: 'MAP_LAYER_WALL', value: 1, squares: sq });
}
const npc = {}; for (const [k, key] of [['goblin', 'monster:goblin'], ['ogro', 'monster:ogre'], ['lobo','monster:wolf']]) { const r = await M.c('Character/CreateNpcFromCreature', { creatureKey: key, name: { goblin: 'Goblin', ogro: 'Ogro', lobo: 'Lobo' }[k], kind: 'CHARACTER_KIND_MINION', key: true }); npc[k] = r.character?.id; }
writeFileSync(out, JSON.stringify({ cid, ids, maps, npc, N, R, ck, people: ['mestre', ...pl.map(x => x[0]), 'extra'] }));
console.log('ok', ids, maps, npc);
