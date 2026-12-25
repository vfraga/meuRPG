const u = require('./ui'); const { table, open, shot, text, cast, dlg, dbtn, tap, tab, api, close } = u;
(async () => { console.log(api('u', "t.fight([('orc','O1',(12,9)),('goblin','G1',(19,3)),('knight','Kn',(6,11))], first=['D','W','K','B','O1','G1','Kn'], pos={'W':(3,8),'D':(4,10),'K':(2,6),'B':(5,11)})"));
 const tb = table('u'); const [d, w] = await Promise.all([open(tb, 'D', 1), open(tb, 'W', 0)]);
 await cast(d, 'Fogo das Fadas'); console.log('FF', await dlg(d), JSON.stringify(await dbtn(d))); await shot(d, 'ui-D-faerie-fire-dialog');
 await d.keyboard.press('Escape'); await d.waitForTimeout(400);
 await cast(d, 'Esquentar Metal'); console.log('HM', await dlg(d), JSON.stringify(await dbtn(d))); await shot(d, 'ui-D-heat-metal-dialog');
 close(); })().catch(e => { console.log(String(e).slice(0, 900)); close(); });
