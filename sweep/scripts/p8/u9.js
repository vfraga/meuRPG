const u = require('./ui'); const { table, open, shot, text, cast, dlg, dbtn, tap, tab, api, square, logs, run, nt } = u;
run(async () => { const tb = table('t'); const [d, w, m] = await Promise.all([open(tb, 'D', 1), open(tb, 'W', 1), open(tb, 'M', 0)]);
 await cast(d, 'Raio Lunar'); await square(d, 12, 9); console.log('PT', (await dlg(d)).split('Área da magia').pop());
 await tap(d, /Confirmar local/); console.log('CONF', (await dlg(d)).slice(-500)); await shot(d, 'ui-D-moonbeam-confirm'); await tap(d, /Conjurar Raio Lunar/, 1); await d.waitForTimeout(800); console.log('AFTER', await dlg(d)); await shot(d, 'ui-D-moonbeam-after');
 await d.keyboard.press('Escape'); await d.waitForTimeout(400); console.log('TURN', (await text(d, 'main')).slice(0, 700)); await shot(d, 'ui-D-moonbeam-turn', 1); await shot(w, 'ui-W-moonbeam', 1); await shot(m, 'ui-M-moonbeam');
 console.log(nt('t', 'D')); await d.waitForTimeout(1500); console.log('NEXT', (await text(d, 'main')).slice(0, 900)); await shot(d, 'ui-D-moonbeam-next', 1); console.log('LOG W', await logs(w, 900)); console.log('LOG M', await logs(m, 1200)); });
