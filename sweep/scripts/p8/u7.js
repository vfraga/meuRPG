const u = require('./ui'); const { table, open, shot, text, cast, dlg, dbtn, tap, tab, api, close } = u;
(async () => { const tb = table('u'); const [d] = await Promise.all([open(tb, 'D', 1)]);
 await cast(d, 'Esquentar Metal'); await d.waitForTimeout(1500); await shot(d, 'ui-D-hm-x'); console.log((await text(d)).slice(-1500), d.errs);
 close(); })().catch(e => { console.log(String(e).slice(0, 900)); close(); });
