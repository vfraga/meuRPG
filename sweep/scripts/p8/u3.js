const u = require('./ui'); const { table, open, shot, text, cast, dlg, dbtn, tap, tab, api, close } = u;
(async () => { const tb = table('t'); const [d, m] = await Promise.all([open(tb, 'D', 1), open(tb, 'M', 0)]);
 await cast(d, 'Bordão Místico'); await d.getByRole('button', { name: /Detalhes de Bordão/ }).click().catch(e => 0); await d.waitForTimeout(500); console.log('DETAILS', await dlg(d)); await shot(d, 'ui-D-shillelagh-details'); await d.keyboard.press('Escape'); await d.waitForTimeout(300);
 if (!/Conjurar Bordão/.test(await dlg(d))) await cast(d, 'Bordão Místico'); await tap(d, /Conjurar Bordão/, 1); await d.waitForTimeout(900); console.log('AFTER', await dlg(d)); await shot(d, 'ui-D-shillelagh-after');
 await d.keyboard.press('Escape'); await tab(d, /^Ataques/); console.log('ATTACKS', (await text(d, 'main')).slice(0, 700)); await shot(d, 'ui-D-shillelagh-club'); 
 await tab(m, /Registro/); console.log('MASTER LOG', (await text(m, 'main')).slice(-1500)); await tab(m, /Efeitos/).catch(e => 0); console.log('MASTER EFFECTS', (await text(m, 'main')).slice(-900));
 close(); })().catch(e => { console.log(String(e).slice(0, 900)); close(); });
