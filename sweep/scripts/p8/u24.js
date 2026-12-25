const u = require('./ui'); const { table, open, shot, text, cast, dlg, dbtn, tap, tab, api, square, logs, run, nt } = u;
// S47: the druid's wolves on her phone: their turn, a move and a bite; then she drops the spell
run(async () => { console.log(api('u', "t.fight([('ogre','Og',(12,9))], first=['D','W','K','B','Og'], pos={'W':(3,8),'D':(4,10),'K':(2,6),'B':(3,14)}); print(t.cur())"));
 const tb = table('u'); const [d, m] = await Promise.all([open(tb, 'D', 1), open(tb, 'M', 0)]);
 await cast(d, 'Conjurar Animais'); console.log('DLG', (await dlg(d)).slice(0, 1500)); console.log(JSON.stringify(await dbtn(d))); await shot(d, 'ui-D-conjure'); await tap(d, /Lobo/).catch(e => console.log(String(e).slice(0, 100))); console.log('PICK', (await dlg(d)).slice(-900)); await tap(d, /^Conjurar /, 1).catch(e => console.log(String(e).slice(0, 100))); await d.waitForTimeout(1200); console.log('AFTER', (await dlg(d)).slice(0, 1200)); await shot(d, 'ui-D-conjure-after'); await u.shut(d);
 console.log('M', (await text(m, 'main')).slice(0, 900)); console.log('D', (await text(d, 'main')).slice(0, 900)); });
