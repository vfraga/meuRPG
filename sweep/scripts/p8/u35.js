const u = require('./ui'); const { table, open, shot, text, cast, dlg, dbtn, tap, tab, api, square, logs, run, nt } = u;
// a player's fireball on the phone beside an enemy mage, who can counterspell: what the player reads while the master decides, and after
run(async () => { console.log(api('t', "t.fight([('mage','Ma',(12,9)),('orc','O1',(14,10))], first=['W','D','K','B','Ma','O1'], pos={'W':(4,8),'D':(4,10),'K':(4,6),'B':(3,14)}); print(t.cur())"));
 const tb = table('t'); const [m, w] = await Promise.all([open(tb, 'M', 0), open(tb, 'W', 1)]);
 await cast(w, 'Bola de Fogo'); await square(w, 13, 9); await tap(w, /^Confirmar local/); await tap(w, /Conjurar Bola/, 1); await w.waitForTimeout(1000); console.log('W', (await dlg(w)).slice(0, 200), '...', (await dlg(w)).slice(-300)); await shot(w, 'ui-W-held');
 const z = await text(m, 'main'); console.log('M', z.slice(0, 500), '...', (z.match(/.{0,200}Contram.{0,500}/) || [''])[0]); await shot(m, 'ui-M-npc-counter', 1);
 const b = m.getByRole('button', { name: /Deixar passar|Não usar|Passar/ }); console.log(await b.count()); await b.first().click().catch(e => console.log(String(e).slice(0, 90))); await w.waitForTimeout(1500); console.log('W2', (await dlg(w)).slice(0, 500)); await shot(w, 'ui-W-held-after'); console.log(api('t', "print(t.vit('W')['spellSlots'], len(t.pend()), len(t.windows('M')))")); 
 await u.shut(w); await w.waitForTimeout(500); console.log('CLOSED', await dlg(w), (await text(w, 'main')).slice(0, 700)); await shot(w, 'ui-W-held-closed', 1); });
