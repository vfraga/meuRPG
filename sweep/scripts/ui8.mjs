// A01 13: one moment of failed requests while the live stream holds, just as the turn comes round.
import { open, shot, text, tap, browser } from './ui.mjs'; import { W, st, ids, npc, show, cid } from './st.mjs'; import * as F from './fight.mjs';
const M = W.mestre, B = W.druida; await F.session(); let e = await F.fight({ names: ['mago', 'druida', 'bruxo'], order: ['Folha', 'Orfeu', 'Goblin'] });
const a = await open(st.ck[1], { path: `/campaigns/${cid}/session`, phone: true }); let bad = true; const lost = new Set();
await a.route(/meurpg\./, r => { const n = r.request().url().split('/').pop().split('?')[0]; if (bad && n !== 'WatchGameSession') { lost.add(n); return r.abort('internetdisconnected'); } return r.continue(); });
await F.endTurn(B, e); await a.waitForTimeout(2500); bad = false; show('lost', [...lost]);
for (const s of [1, 10, 25]) { await a.waitForTimeout(s * 1000); const t = await text(a, 6000); show(`+${s}s`, { sua: /Sua vez/.test(t), nao: (t.match(/Não é a sua vez/g) ?? []).length, enc: /Encerrar turno/.test(t), ação: t.slice(t.indexOf('O que você pode'), t.indexOf('O que você pode') + 330) }); }
await shot(a, '42-a-blip', true); await a.reload(); await a.waitForTimeout(2500); const t = await text(a, 6000); show('reload', { nao: (t.match(/Não é a sua vez/g) ?? []).length }); await browser.close();
