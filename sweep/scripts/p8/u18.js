const u = require('./ui'); const { table, open, shot, text, cast, dlg, dbtn, tap, tab, api, square, logs, run, nt } = u;
// 14: a fighter in a web wants to break free, on a phone; the master for an ogre
run(async () => { console.log(api('u', `t.fight([('ogre','Og',(12,9)),('orc','O1',(9,9))], first=['W','B','Og','D','K','O1'], pos={'W':(3,8),'D':(4,14),'K':(2,6),'B':(10,10)})
tr(t.cast,'W','web',lvl=2,at=(11,9))
for i in range(9):
    t.nt('B'); 
    if t.cb('B').get('conditions'): break
    t.endturn()
t.settle(); print(t.cur(), [(k,t.cb(k).get('conditions')) for k in ('B','Og','O1')])`));
 const tb = table('u'); const [b, m] = await Promise.all([open(tb, 'B', 1), open(tb, 'M', 0)]);
 console.log('B', (await text(b, 'main')).slice(0, 2200)); console.log(JSON.stringify((await u.btns(b)).slice(0, 60))); await shot(b, 'ui-B-web', 1);
 const e = b.getByRole('button', { name: /Preso numa teia|Efeitos|Impedid/ }); console.log('n', await e.count()); if (await e.count()) { await e.first().click(); await b.waitForTimeout(600); console.log('EF', await dlg(b)); await shot(b, 'ui-B-web-effect'); await u.shut(b); }
 for (const r of [/^Ações/, /^Outras/, /^Mais/, /^Ação/]) { const x = b.getByRole('button', { name: r }).or(b.getByRole('tab', { name: r })); if (await x.count()) { await x.first().click().catch(() => 0); await b.waitForTimeout(500); console.log('TAB', String(r), (await text(b, 'main')).slice(0, 900), await dlg(b)); } } await shot(b, 'ui-B-web-actions', 1);
 console.log(api('u', "t.nt('Og'); t.settle(); print(t.cur(), t.cb('Og').get('conditions'))")); await m.waitForTimeout(1500); console.log('M', (await text(m, 'main')).slice(0, 2600)); await shot(m, 'ui-M-web', 1); });
