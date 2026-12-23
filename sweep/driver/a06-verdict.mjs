// A01-5: an expired invite, a person who is not a member. A06-3: the verdict before anybody rolled. A06-24: the scene is closed while a request is open. A06-26: who healed.
import { people, FOUR, key, state } from './lib.mjs';
import { open, read, shot, close } from './ui.mjs';
import { party } from './party.mjs';
const P = 'play.v1.PlayService/', K = 'play.v1.ContestService/', Z = 'play.v1.CastingService/', MP = 'maps.v1.MapService/', D = 'maps.v1.DungeonService/';
const ppl = await people({ ...FOUR, N: 'Mesa 7' }); const { M, P1, P2, N } = ppl;
const { id, ch } = await party(ppl, 'A06 Veredito'); const g = (o) => ({ campaignId: id, idempotencyKey: key(), ...o }), url = `/campaigns/${id}/session`;
const e = state.get().expiring, x = await open(N, { phone: true, url: `/invite#t=${typeof e === 'string' ? e : e.token}` }); await x.waitForTimeout(1000); console.log('[expired invite]', (await read(x, 600)).slice(40)); await shot(x, 'invite-expired', { keep: true });
const map = (await M.must(D + 'CreateDungeonMap', g({ name: 'Cripta', seed: '7' }))).map; const pt = (await M.must(MP + 'CreateMapPoint', g({ mapId: map.id, kind: 'MAP_POINT_KIND_SCENE', name: 'Cripta', xBp: 5000, yBp: 5000 }))).point.id;
await M.must(P + 'OpenScene', { campaignId: id, pointId: pt, audience: { everyone: true } });
const [m, p1] = await Promise.all([open(M, { url }), open(P1, { phone: true, url })]);
await M.must(K + 'RequestGroupCheck', g({ skillKey: 'skill:stealth', dc: 12, group: true })); await m.waitForTimeout(1200);
const card = async () => (await read(m, 6000)).match(/Teste em grupo: .*?Encerrar o teste/)?.[0]; console.log('[M nobody rolled]', await card()); await m.getByText(/O grupo falhou/).first().scrollIntoViewIfNeeded().catch(() => {}); await shot(m, 'group-failed-before-anybody-rolled', { keep: true });
await m.getByRole('button', { name: /Fechar cena/ }).click(); await m.waitForTimeout(1000); console.log('[M closed the scene]', await card()); await m.getByRole('tab', { name: /Cena/ }).or(m.getByRole('button', { name: /Cena$/ })).first().click(); await m.waitForTimeout(600); console.log('[M tab Cena]', await card()); console.log('[P1]', (await read(p1, 500)).slice(60));
const v = async (c) => (await M.must(P + 'GetLiveSession', { campaignId: id })).vitals.find((y) => y.characterId === ch[c]);
await M.must(P + 'AdjustCharacterVitals', g({ characterId: ch.P1, hitPointsCurrent: 2, expectedRevision: (await v('P1')).revision ?? 0 })); await p1.waitForTimeout(800);
await P2.must(Z + 'CastSpellOutsideCombat', g({ casterCharacterId: ch.P2, spellKey: 'spell:cure-wounds', slot: { level: 1 }, targetIds: [ch.P1], rollInApp: true })); await p1.waitForTimeout(1200);
console.log('[P1 healed by Sálvia]', (await read(p1, 6000)).match(/O mestre ajustou[^|]*/)?.[0]); if (await p1.getByRole('dialog').count()) await p1.keyboard.press('Escape'); await p1.getByRole('button', { name: /^Ficha/ }).or(p1.getByRole('tab', { name: /Ficha/ })).last().click(); await p1.waitForTimeout(500); await p1.getByText(/O mestre ajustou/).first().scrollIntoViewIfNeeded().catch(() => {}); console.log('[on Ficha]', (await read(p1, 6000)).match(/O mestre ajustou[^|]*/)?.[0]); await shot(p1, 'healed-by-druid-says-master', { keep: true });
await close();
