const u = require('./ui'); const { table, open, shot, text, cast, dlg, dbtn, tap, tab, api, close } = u;
(async () => { console.log(api('t', "t.fight([('orc','O1',(12,9)),('goblin','G1',(13,10)),('knight','Kn',(6,11))], first=['D','W','K','B','O1','G1','Kn'], pos={'W':(3,8),'D':(4,10),'K':(2,6),'B':(5,11)})"));
 const tb = table('t'); const [d, w, m] = await Promise.all([open(tb, 'D', 1), open(tb, 'W', 1), open(tb, 'M', 0)]);
 await cast(d, 'Raio Lunar'); console.log('MB1', await dlg(d), JSON.stringify(await dbtn(d))); await shot(d, 'ui-D-moonbeam-1');
 const go = d.locator('[role=dialog], dialog[open]').last().getByRole('button', { name: /mapa|ponto|Escolher/i }); console.log('go', await go.count()); if (await go.count()) { await go.first().click(); await d.waitForTimeout(900); }
 console.log('MB2', await dlg(d), JSON.stringify(await u.btns(d)).slice(0, 1500)); await shot(d, 'ui-D-moonbeam-2');
 close(); })().catch(e => { console.log(String(e).slice(0, 900)); close(); });
