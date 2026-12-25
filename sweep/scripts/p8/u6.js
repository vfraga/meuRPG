const u = require('./ui'); const { table, open, shot, text, cast, dlg, dbtn, tap, tab, api, close } = u;
(async () => { const tb = table('u'); const [d, w, m] = await Promise.all([open(tb, 'D', 1), open(tb, 'W', 0), open(tb, 'M', 0)]);
 await cast(d, 'Esquentar Metal'); console.log('HM', await dlg(d)); await tap(d, /Cavaleiro/); await shot(d, 'ui-D-heat-metal-dialog'); await tap(d, /Conjurar Esquentar/, 1); await d.waitForTimeout(900); console.log('HM after', await dlg(d), JSON.stringify(await dbtn(d))); await shot(d, 'ui-D-heat-metal-after');
 console.log('W sees', (await text(w, 'main')).slice(0, 900)); console.log('M sees', (await text(m, 'main')).match(/Vez da Dara.{0,1600}/s)?.[0].slice(-1200));
 close(); })().catch(e => { console.log(String(e).slice(0, 900)); close(); });
