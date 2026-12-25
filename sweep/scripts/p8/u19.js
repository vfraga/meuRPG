const u = require('./ui'); const { table, open, shot, text, dlg, dbtn, tap, tab, api, run } = u;
// the plants of a fight that is over, on the fighter's phone and on the master's laptop
run(async () => { console.log(api('y', `r=t.M.raw(C,'GetEncounter',dict(campaignId=t.camp))[1].get('encounter')
if r and not r.get('endedAt') and r.get('id'): t.end()
print([(x['characterName'],x['titlePt']) for x in t.M('play.v1.LastingEffectService','ListCharacterEffects',campaignId=t.camp).get('effects',[])])`));
 const tb = table('y'); const [b, m] = await Promise.all([open(tb, 'B', 1), open(tb, 'M', 0)]);
 console.log('B', (await text(b, 'main')).slice(0, 1500)); await shot(b, 'ui-B-plants-after', 1); console.log('M', (await text(m, 'main')).slice(0, 1800)); await shot(m, 'ui-M-plants-after', 1);
 console.log(api('y', `t.fight([('wolf','Wo',(15,3))], pos={'W':(4,8),'D':(4,10),'K':(5,10),'B':(5,8)}, first=['B','W','D','K','Wo'])`)); await b.waitForTimeout(2000); console.log('B FIGHT', (await text(b, 'main')).slice(0, 1200)); await shot(b, 'ui-B-plants-next-fight', 1); });
