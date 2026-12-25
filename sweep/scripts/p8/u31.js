const u = require('./ui'); const { table, open, shot, text, cast, dlg, dbtn, tap, tab, api, square, logs, run, nt } = u;
// the master casts Spirit Guardians for a priest: what the call answers and what the page says; then "try again"
const T = process.argv[2] || 'v', NEAR = process.argv[3] !== 'far';
run(async () => { console.log(api(T, `t.fight([('priest','Pr',(8,9)),('ogre','Og',(24,14))], first=['Pr','W','D','K','B','Og'], pos={'W':(4,8),'D':(4,10),'K':(4,6),'B':${NEAR ? '(9,10)' : '(20,3)'}}); t.nt('Pr'); print(t.cur())`));
 const tb = table(T); const m = await open(tb, 'M', 0);
 m.on('request', r => /CastSpell/.test(r.url()) && console.log('REQ', Date.now() % 1e6, (r.postData() || '').slice(0, 500))); m.on('requestfailed', r => console.log('FAILED', r.url().split('/').pop(), r.failure().errorText)); m.on('response', async r => { if (/CastSpell/.test(r.url()) || r.status() >= 400) console.log('RES', Date.now() % 1e6, r.url().split('/').pop(), r.status(), (await r.text().catch(() => '')).slice(0, 300)); });
 await m.getByText(/^Magias$/).first().click(); await m.waitForTimeout(500); await m.getByRole('button', { name: /Guardi/ }).first().click(); await m.waitForTimeout(500); await m.getByRole('button', { name: /^Conjurar\s*Espíritos Guardiões/ }).last().click(); await m.waitForTimeout(800);
 await tap(m, /onjurar Esp/, 1); await m.waitForTimeout(1500); console.log('SAYS', (await dlg(m)).slice(-300)); await shot(m, 'ui-M-guardians-no-answer-' + T); await m.waitForTimeout(1500);
 if (/não respondeu/.test(await dlg(m))) { await tap(m, /onjurar Esp/, 1); await m.waitForTimeout(2000); console.log('AGAIN', (await dlg(m)).slice(-300)); }
 console.log('ERRS', JSON.stringify(m.errs)); console.log(api(T, "print([s for s in t.log() if s.get('spell')].__len__(), t.cb('Pr').get('concentrationSpell'), [z.get('spellNamePt') for z in t.E().get('zones',[])])")); });
