// A01 13,14: the network of the phone dies while the turn comes round, a) dead silence b) reset; how the page comes back.
import { device, openIn, shot, text, btns, browser } from './ui.mjs'; import { W, st, ids, npc, at, show, cid } from './st.mjs'; import * as F from './fight.mjs';
const M = W.mestre, A = W.mago, B = W.druida; const mode = process.argv[2]; await F.session();
let e = await F.fight({ names: ['mago', 'druida', 'bruxo'], order: ['Folha', 'Orfeu', 'Goblin'] }); const d = await device(8090); const a = await openIn(d.br, st.ck[1], { path: `/campaigns/${cid}/session` });
const brief = async () => { const t = await text(a, 6000); return { sua: /Sua vez/.test(t), nao: (t.match(/Não é a sua vez/g) ?? []).length, rec: (t.match(/Reconectando[^¦]*/) ?? [''])[0], hp: (t.match(/PV \d+ de \d+/) ?? [''])[0], round: (t.match(/Rodada \d+/) ?? [''])[0], enc: /Encerrar turno/.test(t) }; };
show('before', await brief()); d[mode](); await a.waitForTimeout(800);
await F.endTurn(B, e); e = await F.enc(); show('now', F.line(e)); const rev = (await M.c('Play/GetLiveSession')).vitals.find(v => v.characterId === ids.mago).revision ?? 0;
await M.c('Play/AdjustCharacterVitals', { characterId: ids.mago, hitPointsCurrent: 9, expectedRevision: rev, key: true });
for (const s of [5, 10]) { await a.waitForTimeout(5000); show(`cut for ${s}s`, await brief()); } await shot(a, '40-' + mode + '-off');
d.on(); if (mode === 'dead') d.drop(); for (const s of [2, 5, 10, 20, 32]) { await a.waitForTimeout(s === 2 ? 2000 : s === 5 ? 3000 : s === 10 ? 5000 : s === 20 ? 10000 : 12000); const b = await brief(); show(`back for ${s}s`, b); if (b.sua && !b.nao && b.hp.startsWith('PV 9')) break; }
await shot(a, '41-' + mode + '-back', true); await browser.close(); await d.close();
