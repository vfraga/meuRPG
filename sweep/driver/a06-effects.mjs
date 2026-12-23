// A06-12, 13, 26: does an effect on the character count the same on a check the master asks ("group check") and on a scene's check? Then 0 hit points outside a fight.
import { people, FOUR, key, evidence, note } from './lib.mjs';
import { party } from './party.mjs';
const P = 'play.v1.PlayService/', K = 'play.v1.ContestService/', MP = 'maps.v1.MapService/', D = 'maps.v1.DungeonService/', L = 'play.v1.LastingEffectService/', Z = 'play.v1.CastingService/';
evidence('A06-effects-on-asked-checks');
const ppl = await people(FOUR); const { M, P1, P2 } = ppl;
const { id, ch } = await party(ppl, 'A06 Efeitos'); const g = (o) => ({ campaignId: id, idempotencyKey: key(), ...o });
const map = (await M.must(D + 'CreateDungeonMap', g({ name: 'Cripta', seed: '7' }))).map;
const pt = (await M.must(MP + 'CreateMapPoint', g({ mapId: map.id, kind: 'MAP_POINT_KIND_SCENE', name: 'Sala', xBp: 5000, yBp: 5000 }))).point;
const inv = (await M.must(MP + 'AddSceneAction', g({ mapId: map.id, pointId: pt.id, key: 'skill:investigation', dc: 12, maxAttempts: 0 }))).action.id;
await M.must(P + 'OpenScene', { campaignId: id, pointId: pt.id, audience: { everyone: true } });
const effects = async () => ((await P1.must(L + 'ListCharacterEffects', { campaignId: id, characterId: ch.P1 })).effects ?? []).map((e) => `${e.titlePt} [${(e.tagsPt ?? []).join(', ')}]`);
const asked = async (roll) => {
  const q = (await M.must(K + 'RequestGroupCheck', g({ skillKey: 'skill:investigation', dc: 12, characterIds: [ch.P1], group: false }))).groupCheck.id;
  const o = (await P1.must(K + 'GetGroupCheck', { campaignId: id })).groupCheck.yourOption;
  const r = await P1.call(K + 'RollGroupCheck', g({ groupCheckId: q, roll }));
  const x = r.b.groupCheck?.members?.[0]?.roll; await M.must(K + 'CloseGroupCheck', g({ groupCheckId: q }));
  return `offered ${o.mode} ${JSON.stringify(o.notes ?? [])}; rolled ${r.ok ? `${x.faces} +${x.modifier} = ${x.total} ${x.mode} ${JSON.stringify(x.notes ?? [])} die ${x.bonusDieFace ?? '-'}` : r.why}`;
};
const scene = async () => { const r = await P1.call(P + 'RollSceneCheck', g({ actionId: inv, rollInApp: true })); const x = r.b.roll; return r.ok && x ? `${x.roll.faces} +${x.roll.modifier} = ${x.roll.total} ${x.mode} sources ${JSON.stringify(x.sources ?? [])} dice ${JSON.stringify(x.bonusDice ?? [])}` : r.why || JSON.stringify(r.b); };
const guidance = () => P2.must(Z + 'CastSpellOutsideCombat', g({ casterCharacterId: ch.P2, spellKey: 'spell:guidance', targetIds: [ch.P1], rollInApp: true }));
for (const n of [1, 2]) {
  note(`Guidance, try ${n}`); await guidance(); note(`before: ${await effects()}`);
  note(`asked check: ${await asked({ rollInApp: true })}`); note(`after the asked check: ${await effects()}`);
  note(`scene check: ${await scene()}`); note(`after the scene check: ${await effects()}`);
}
const cat = (await M.must(L + 'ListLastingEffects', { campaignId: id })).catalog ?? []; console.log('catalog', cat.length, cat.map((c) => c.key).filter((k) => /poison|enhance|bane|bless/.test(k)));
for (const [name, o] of [['poisoned', { catalogKey: cat.find((c) => /poisoned/.test(c.key))?.key }], ['Enhance Ability, intelligence', { catalogKey: cat.find((c) => /enhance/.test(c.key))?.key, abilityKey: 'int' }]]) {
  const r = await M.call(L + 'AddCharacterEffect', g({ characterIds: [ch.P1], ...o })); note(`${name}: ${r.status} ${r.why}; ${await effects()}`);
  note(`asked check: ${await asked({ rollInApp: true })}`); note(`scene check: ${await scene()}`);
}
note('26: 0 hit points in the scene'); const vit = async (p, k) => (await p.must(P + 'GetLiveSession', { campaignId: id })).vitals.find((v) => v.characterId === ch[k]);
const z = await M.call(P + 'AdjustCharacterVitals', g({ characterId: ch.P1, hitPointsCurrent: 0, expectedRevision: (await vit(M, 'P1')).revision ?? 0 })); note(`to 0: ${z.status} ${z.why}`);
note(`Pensantus at 0 rolls an asked check: ${await asked({ rollInApp: true })}`); note(`and a scene check: ${await scene()}`);
const h = await P2.call(Z + 'CastSpellOutsideCombat', g({ casterCharacterId: ch.P2, spellKey: 'spell:cure-wounds', slot: { level: 1 }, targetIds: [ch.P1], rollInApp: true })); note(`Sálvia heals: ${h.status} ${h.why} rolled ${h.b.cast?.rollTotal}; Pensantus reads ${(await vit(P1, 'P1')).hitPointsCurrent}, the master ${(await vit(M, 'P1')).hitPointsCurrent}`);
process.exit(0);
