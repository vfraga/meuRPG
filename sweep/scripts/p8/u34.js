const u = require('./ui'); const { table, open, shot, text, cast, dlg, dbtn, tap, tab, api, square, logs, run, nt } = u;
// the mage's fireball by the master while the wizard has Counterspell: pass | counter; what the master's page does, and a second press
const [T, ANS] = process.argv.slice(2);
run(async () => { console.log(api(T, `t.fight([('mage','Pr',(8,9)),('ogre','Og',(24,16))], first=['Pr','W','D','K','B','Og'], pos={'W':(29,1),'D':(4,10),'K':(4,6),'B':(12,10)}); t.nt('Pr'); print(t.cur())`));
 const tb = table(T); const [m, w] = await Promise.all([open(tb, 'M', 0), open(tb, 'W', 1)]);
 m.on('response', async r => { if (/CastSpell/.test(r.url())) console.log('RES', r.status(), /"cast":/.test(await r.text().catch(() => '')) ? 'with the cast' : 'without a cast'); });
 await m.getByText(/^Magias$/).first().click(); await m.waitForTimeout(400); await m.getByRole('button', { name: /Bola de Fogo/ }).first().click(); await m.waitForTimeout(400); await m.getByRole('button', { name: /^Conjurar\s*Bola de Fogo/ }).last().click(); await m.waitForTimeout(700); await square(m, 13, 10); await tap(m, /^Confirmar local/).catch(() => 0);
 await tap(m, /onjurar Bola/, 1); await m.waitForTimeout(700); console.log('SAYS', (await dlg(m)).slice(-190)); console.log('W', (await dlg(w)).slice(0, 260)); await shot(m, 'ui-M-held-' + ANS);
 await tap(w, ANS === 'pass' ? /Deixar passar/ : /Conjurar Contra/, 1).catch(e => console.log(String(e).slice(0, 90))); await m.waitForTimeout(1800); console.log('W2', (await dlg(w)).slice(0, 260)); console.log('M2', (await dlg(m)).slice(-190)); await shot(m, 'ui-M-held-' + ANS + '-answered');
 if (/onjurar Bola/.test(await dlg(m))) { await tap(m, /onjurar Bola/, 1).catch(e => console.log(String(e).slice(0, 90))); await m.waitForTimeout(1200); console.log('M3', (await dlg(m)).slice(0, 300), '...', (await dlg(m)).slice(-190)); }
 console.log(api(T, "print(t.cb('Pr').get('actionUsed'), t.vit('W')['spellSlots'], [(x['label'],x.get('hitPointsCurrent')) for x in t.E()['combatants']], len(t.pend())); print([s['level'] for s in []], short(t.cb('Pr').get('spellSlots') or t.cb('Pr').get('npcSpellSlots'),300)); show(t,'log','')")); });
