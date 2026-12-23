// Players wait on the session's page before the master starts it: how long until it opens by itself?
import * as L from './lib.mjs'; import * as U from './ui.mjs';
const b = await L.chromium.launch();
await Promise.all([1, 2].map(async (n) => { const t = await L.table('A16 espera ' + n, undefined, { session: false }); const ps = await Promise.all(['P1', 'P2', 'P3'].map(async (w) => (await U.open(w, `/campaigns/${t.cid}/session`, { browser: b, phone: w === 'P1' })).p)); await U.sleep(n * 6000); const t0 = Date.now(); await t.M.do('Play/StartGameSession', { campaignId: t.cid, idempotencyKey: L.key() }); const r = await Promise.all(ps.map(async (p) => { try { await p.waitForFunction(() => /Ao vivo/.test(document.body.innerText), null, { timeout: 40000, polling: 100 }); return Date.now() - t0; } catch { return 'NEVER in 40 s'; } })); console.log('run', n, 'opened after ms', r); }));
await b.close();
