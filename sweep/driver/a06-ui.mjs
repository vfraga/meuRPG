// A06-1, 2, 12, 14, 15 on screens: the scene page for the master and two phones; a check asked of a poisoned character.
import { people, FOUR, key } from './lib.mjs';
import { open, read, shot, close, overflow } from './ui.mjs';
import { party } from './party.mjs';
const P = 'play.v1.PlayService/', K = 'play.v1.ContestService/', MP = 'maps.v1.MapService/', D = 'maps.v1.DungeonService/', L = 'play.v1.LastingEffectService/', V = 'play.v1.FavorService/';
const ppl = await people(FOUR); const { M, P1, P2 } = ppl;
const { id, ch } = await party(ppl, 'A06 Telas'); const g = (o) => ({ campaignId: id, idempotencyKey: key(), ...o }), url = `/campaigns/${id}/session`;
const map = (await M.must(D + 'CreateDungeonMap', g({ name: 'Cripta', seed: '7' }))).map;
const pt = (await M.must(MP + 'CreateMapPoint', g({ mapId: map.id, kind: 'MAP_POINT_KIND_SCENE', name: 'A porta de pedra', description: 'Uma porta com runas.', xBp: 5000, yBp: 5000 }))).point;
await M.must(MP + 'AddSceneAction', g({ mapId: map.id, pointId: pt.id, key: 'skill:perception', dc: 15 }));
const [m, p1, p2] = await Promise.all([open(M, { url }), open(P1, { phone: true, url }), open(P2, { phone: true, url })]);
console.log(`[M no scene] ${(await read(m, 2300)).slice(90)}`); console.log(`\n[P1 no scene] ${(await read(p1, 900)).slice(60)}`); await shot(m, 'scene-none-m');
await M.must(P + 'OpenScene', { campaignId: id, pointId: pt.id, audience: { everyone: true } });
await M.must(L + 'AddCharacterEffect', g({ characterIds: [ch.P1], catalogKey: 'condition:poisoned' })); await M.must(V + 'GrantFavor', g({ characterId: ch.P1 }));
await m.waitForTimeout(1500); console.log(`\n[M scene open] ${(await read(m, 2300)).slice(150)}`); console.log(`\n[P1 scene open] ${(await read(p1, 1500)).slice(60)}`); await shot(m, 'scene-m'); await shot(p1, 'scene-p1');
await M.must(K + 'RequestGroupCheck', g({ skillKey: 'skill:stealth', dc: 12, group: true })); await p1.waitForTimeout(1500);
console.log(`\n[P1 asked] ${(await read(p1, 1500)).slice(60)}`); console.log(`\n[M waits] ${(await read(m, 2600)).slice(150)}`); await shot(p1, 'asked-p1'); await shot(m, 'asked-m');
console.log('P1 buttons', (await p1.getByRole('button').allInnerTexts()).map((x) => x.replace(/\s+/g, ' ')).join(' ; ')); console.log('overflow', await overflow(p1), 'errors', m.errors, p1.errors); await close();
