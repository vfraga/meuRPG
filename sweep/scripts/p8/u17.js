const u = require('./ui'); const { table, open, shot, text, cast, dlg, dbtn, tap, tab, api, square, logs, run, nt } = u;
// 31: call lightning on the druid's phone, and her next turn
run(async () => { console.log(api('t', "t.fight([('ogre','Og',(12,9)),('orc','O1',(15,12))], first=['D','W','K','B','Og','O1'], pos={'W':(3,8),'D':(4,10),'K':(2,6),'B':(3,12)})"));
 const tb = table('t'); const [d, m] = await Promise.all([open(tb, 'D', 1), open(tb, 'M', 0)]);
 await cast(d, 'Convocar Relâmpagos').catch(async e => { console.log(String(e).slice(0, 200)); console.log((await u.btns(d)).filter(x => /^Conjurar/.test(x)).join(';')); });
 console.log('DLG', await dlg(d)); console.log(JSON.stringify(await dbtn(d))); await square(d, 12, 9).catch(e => console.log('sq', String(e).slice(0, 150))); await tap(d, /^Confirmar local/).catch(() => 0); await tap(d, /^Conjurar /, 1).catch(e => console.log(String(e).slice(0, 200))); await d.waitForTimeout(900);
 console.log('AFTER', await dlg(d)); await shot(d, 'ui-D-call-lightning-after'); await tap(d, /Rolar/).catch(() => 0); await u.shut(d);
 console.log(api('t', "t.settle(); t.dmg(); t.nt('D'); print(t.cur(), t.vit('D')['spellSlots'], t.cb('D').get('concentrationSpell'))")); await d.waitForTimeout(1500);
 console.log('NEXT', (await text(d, 'main')).slice(0, 1500)); await shot(d, 'ui-D-call-lightning-next', 1); await tab(d, /^Magias \d+/); console.log('SPELLS', (await u.btns(d)).filter(x => /elâmpago|Convocar|Mover|Repetir/.test(x)).join(' ; ')); await cast(d, 'Convocar Relâmpagos'); console.log('AGAIN', (await dlg(d)).slice(0, 900)); await shot(d, 'ui-D-call-lightning-again');
 console.log('M', (await text(m, 'main')).slice(0, 700)); });
