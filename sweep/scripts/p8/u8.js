const u = require('./ui'); const { table, open, shot, text, cast, dlg, dbtn, tap, tab, api, pick, logs, run, nt } = u;
run(async () => { const tb = table('u'); const [d, w, m] = await Promise.all([open(tb, 'D', 1), open(tb, 'W', 0), open(tb, 'M', 0)]);
 await cast(d, 'Esquentar Metal'); await pick(d, /Cavaleiro/); await shot(d, 'ui-D-heat-metal-dialog'); 
 await tap(d, /Conjurar Esquentar|Confirmar/, 1); await d.waitForTimeout(900); console.log('HM after', await dlg(d), JSON.stringify(await dbtn(d))); await shot(d, 'ui-D-heat-metal-after');
 const r = d.getByRole('button', { name: /Rolar/ }); if (await r.count()) { await r.last().click(); await d.waitForTimeout(1200); } console.log('HM rolled', await dlg(d)); await shot(d, 'ui-D-heat-metal-rolled');
 console.log('M sees', (await text(m, 'main')).split('Vez da Dara').pop().slice(0, 900)); await shot(m, 'ui-M-heat-metal');
 console.log(nt('u', 'D')); await d.waitForTimeout(1500); await d.keyboard.press('Escape');
 console.log('NEXT TURN D', (await text(d, 'main')).slice(0, 900)); await shot(d, 'ui-D-heat-metal-next-turn', 1); console.log('OTHERS', await tab(d, /^Outras/).then(() => u.btns(d, 'main'))); console.log('LOG W', await logs(w)); });
