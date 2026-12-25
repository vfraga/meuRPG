const u = require('./ui'); const { table, open, shot, text, cast, dlg, dbtn, tap, tab, api, square, logs, run, nt } = u;
// 14: how the master frees a fighter from a web by hand, and what the haste card says (second time)
run(async () => { console.log(api('u', `t.fight([('orc','O1',(16,9))], first=['W','B','D','K','O1'], pos={'W':(3,8),'D':(4,14),'K':(2,6),'B':(10,10)})
tr(t.cast,'W','web',lvl=2,at=(11,9))
for i in range(9):
    t.nt('B')
    if t.cb('B').get('conditions'): break
print(t.cur(), t.cb('B').get('conditions'))`));
 const tb = table('u'); const [m, w] = await Promise.all([open(tb, 'M', 0), open(tb, 'W', 1)]);
 await m.getByRole('button', { name: /Efeitos/ }).last().click(); await m.waitForTimeout(600); const z = await text(m, 'main'); console.log('EF', z.slice(z.lastIndexOf('Efeitos'), z.lastIndexOf('Efeitos') + 900)); await shot(m, 'ui-M-web-effects', 1); console.log(JSON.stringify((await u.btns(m)).slice(-14)));
 await m.getByRole('button', { name: /Encerrar.*(teia|Preso)|Preso numa teia/ }).first().click().catch(e => console.log(String(e).slice(0, 90))); await m.waitForTimeout(600); console.log('END', await dlg(m), JSON.stringify((await u.btns(m)).slice(-14))); await shot(m, 'ui-M-web-end', 1);
 console.log(nt('u', 'W')); await w.waitForTimeout(1200); await cast(w, 'Velocidade'); await u.pick(w, /Pensa/).catch(e => console.log(String(e).slice(0, 90))); console.log((await dlg(w)).slice(0, 700)); await tap(w, /Conjurar Velocidade/, 1).catch(e => console.log(String(e).slice(0, 90))); await w.waitForTimeout(900); console.log('HASTE', await dlg(w)); await shot(w, 'ui-W-haste-2'); await u.shut(w); console.log((await text(w, 'main')).slice(0, 400)); });
