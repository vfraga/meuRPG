const u = require('./ui'); const { table, open, shot, text, cast, dlg, dbtn, tap, tab, api, square, logs, run, nt, pick } = u;
run(async () => { console.log(api('t', "t.fight([('orc','O1',(3,7)),('mage','Ma',(12,10)),('goblin','G1',(9,3))], first=['O1','Ma','W','K','D','B','G1'], pos={'W':(3,8),'D':(4,10),'K':(2,6),'B':(5,11)})"));
 const tb = table('t'); const [w, k, m] = await Promise.all([open(tb, 'W', 1), open(tb, 'K', 1), open(tb, 'M', 0)]);
 console.log(api('t', "t.to('Ma'); r=tr(t.cast,'Ma','fireball',lvl=3,at=(3,9),by='M',pact=False); win(t,'W')").slice(0, 700)); await w.waitForTimeout(1500);
 console.log('COUNTER', await dlg(w), JSON.stringify(await dbtn(w))); await shot(w, 'ui-W-counterspell'); await shot(m, 'ui-M-counterspell'); 
 await w.reload(); await w.waitForTimeout(2500); console.log('AFTER RELOAD', (await dlg(w)).slice(0, 300)); const w2 = await open(tb, 'W', 0);
 await Promise.all([tap(w, /Usar Contra/), w2.waitForTimeout(100)]).catch(e => console.log(String(e).slice(0, 200))); await w.waitForTimeout(1200); console.log('W phone', await dlg(w), '|| W laptop', await dlg(w2)); await shot(w, 'ui-W-counter-after'); console.log('LOG K', await logs(k, 700)); });
