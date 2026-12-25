const u = require('./ui'); const { table, open, shot, text, cast, dlg, dbtn, tap, tab, api, square, logs, run, nt } = u;
// the master casts for a monster: args table, creature, spell name, how to aim (point | self | target name)
const [T, CR, SP, AIM] = process.argv.slice(2);
run(async () => { console.log(api(T, `t.fight([('${CR}','Pr',(8,9)),('ogre','Og',(24,14))], first=['Pr','W','D','K','B','Og'], pos={'W':(4,8),'D':(4,10),'K':(4,6),'B':(9,10)}); t.nt('Pr'); print(t.cur())`));
 const tb = table(T); const [m, b] = await Promise.all([open(tb, 'M', 0), open(tb, 'B', 1)]);
 m.on('response', async r => { if (/CastSpell/.test(r.url())) console.log('RES', r.url().split('/').pop(), r.status()); });
 await m.getByText(/^Magias$/).first().click(); await m.waitForTimeout(500); await m.getByRole('button', { name: new RegExp(SP) }).first().click(); await m.waitForTimeout(500); await m.getByRole('button', { name: new RegExp('^Conjurar\\s*' + SP) }).last().click(); await m.waitForTimeout(800);
 if (AIM === 'point') { await square(m, 9, 10).catch(e => console.log('sq', String(e).slice(0, 90))); await tap(m, /^Confirmar local/).catch(() => 0); } else if (AIM !== 'self') await tap(m, new RegExp(AIM)).catch(e => console.log(String(e).slice(0, 90)));
 console.log('DLG', (await dlg(m)).slice(-400)); await tap(m, new RegExp('onjurar ' + SP.slice(0, 5)), 1).catch(e => console.log(String(e).slice(0, 90))); await m.waitForTimeout(1500); console.log('SAYS', (await dlg(m)).slice(-400)); await shot(m, 'ui-M-npc-' + CR + '-' + AIM);
 await b.waitForTimeout(500); console.log('B', (await text(b, 'main')).slice(0, 250)); console.log(api(T, "print(t.enc, t.cb('Pr').get('concentrationSpell'), [z.get('spellNamePt') for z in t.E().get('zones',[])], t.cb('Pr').get('actionUsed')); print(t.M.raw(C,'GetEncounter',dict(campaignId=t.camp))[1]['encounter']['id'])")); console.log('M', (await logs(m, 300))); });
