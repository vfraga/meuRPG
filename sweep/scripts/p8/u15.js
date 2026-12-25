const u = require('./ui'); const { table, open, shot, text, cast, dlg, dbtn, tap, tab, api, logs, run, nt, pick } = u;
run(async () => { const tb = table('u'); const [d, w] = await Promise.all([open(tb, 'D', 1), open(tb, 'W', 1)]); console.log(api('u', "print(t.cur(), t.E().get('turnGroupIds'), t.line())"));
 console.log('D', (await text(d, 'main')).slice(0, 900), '| DLG', await dlg(d)); await shot(d, 'ui-D-joint'); console.log('W', (await text(w, 'main')).slice(0, 500)); });
