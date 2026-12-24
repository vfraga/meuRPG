// A01 13-16 and chain C2: a fight; A on a phone that loses the network; the master plays for A; A comes back; undo; the master reloads.
import { open, shot, text, btns, tap, browser, settle } from './ui.mjs'; import { W, st, ids, maps, npc, at, show, cid, tokens } from './st.mjs'; import * as F from './fight.mjs';
const M = W.mestre, A = W.mago, B = W.druida; await F.session(); const T = maps.terreo; await M.c('Play/SetCurrentMap', { mapId: T });
let i = 2; for (const n of ['mago', 'druida', 'bruxo', 'ladina', 'clerigo']) await M.c('Map/PlaceMapToken', { mapId: T, characterId: ids[n], ...at(i++, 5) }); await M.c('Map/PlaceMapToken', { mapId: T, characterId: npc.goblin, ...at(9, 5) });
let e = await F.fight({ names: ['mago', 'druida', 'bruxo'], order: ['Folha', 'Orfeu', 'Goblin'] }); show('start', F.line(e));
const path = `/campaigns/${cid}/session`; const [m, a, a2, b] = await Promise.all([open(st.ck[0], { path }), open(st.ck[1], { path, phone: true }), open(st.ck[1], { path }), open(st.ck[2], { path, phone: true })]);
show('A phone', await text(a, 900)); await shot(a, '30-a-fight', true); show('B phone', await text(b, 1500)); await shot(b, '31-b-turn', true);
await a.context().setOffline(true); await a.waitForTimeout(500);
await F.endTurn(B, e); e = await F.enc(); show('turn', F.line(e)); await m.waitForTimeout(1500); show('M', await text(m, 1800)); await shot(m, '32-m-orfeu-turn');
show('A offline', await text(a, 700)); await shot(a, '33-a-offline');
await tap(m, /Agir por Orfeu/i); await settle(m); show('M acts for', await text(m, 2000)); await shot(m, '34-m-acts');
const mv = await M.c('Combat/MoveCombatant', { encounterId: e.id, combatantId: F.who(e, 'Orfeu').id, col: 2, row: 8, key: true }); show('M moves', mv.ERR ?? 'ok');
await a.context().setOffline(false); for (const s of [2, 4, 6]) { await a.waitForTimeout(2000); show(`A ${s}s after the network is back`, (await text(a, 500))); } await shot(a, '35-a-back', true);
const at1 = await A.c('Combat/CastSpell', { encounterId: e.id, casterId: F.who(e, 'Orfeu').id, spellKey: 'spell:fog-cloud', slot: { level: 1 }, origin: { col: 11, row: 5 }, key: true }); show('A casts', at1.ERR ?? 'ok');
await M.c('Combat/AdjustCombatantHitPoints', { encounterId: e.id, combatantId: F.who(e, 'Orfeu').id, damage: 5, key: true });
await a.waitForTimeout(1500); show('M/A/A2/B', [F.line(await F.enc()), F.line(await F.enc(A)), F.line(await F.enc(B))]);
await shot(a, '36-a-after', true); await shot(a2, '37-a2-after', true); show('A phone', await text(a, 1200)); show('A desk', await text(a2, 1200));
await tap(m, /Desfazer/i); await settle(m); show('M undo', (await text(m, 2500))); await shot(m, '38-m-undo'); show('after', [F.line(await F.enc()), F.line(await F.enc(A))]);
await m.reload(); await settle(m); show('M reload', await text(m, 1200)); show('errs', [a.errs.slice(-6), m.errs.slice(-6), b.errs.slice(-6)]); await browser.close();
