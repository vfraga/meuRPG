const { table, open, shot, text, btns, close } = require('./ui');
(async () => { const tb = table('t'); const d = await open(tb, 'D', 1);
 await d.getByRole('button', { name: /^Magias 29/ }).or(d.getByRole('tab', { name: /^Magias/ })).first().click(); await d.waitForTimeout(500);
 await shot(d, 'ui-D-spells', 1); console.log(JSON.stringify(await btns(d, 'main')).slice(0, 4000)); console.log((await text(d, 'main')).slice(300, 3800));
 const b = d.getByRole('button', { name: /Bordão Místico/ }); console.log(await b.count()); await b.last().click(); await d.waitForTimeout(700); await shot(d, 'ui-D-shillelagh-dialog'); console.log('DIALOG', await text(d, '[role=dialog], mat-dialog-container, dialog'), JSON.stringify(await btns(d, '[role=dialog], dialog')));
 close(); })().catch(e => { console.log(String(e).slice(0, 600)); close(); });
