const L = require('./br.js'); const { prep, pg, tab } = require('./prep.js'); const T = JSON.parse(require('fs').readFileSync(process.env.HOME + '/T1.json'));
(async () => { const { b, r } = await prep(`/campaigns/${T.c}/session`, [['MESTRE', 1280, 1400], ['Brasa', 390, 844], ['Pensa', 390, 844]]); const { MESTRE: m, Brasa: br, Pensa: pe } = r;
  await tab(m, /Cena/); await L.tap(m, /Pedir teste em grupo/);
  const f = m.locator('main'); await L.tap(m, 'Brasa'); const t = await L.text(m, 'main'); console.log('FORM', t.slice(t.indexOf('Pedir um teste'), t.indexOf('Conversa')).slice(0, 1800)); await L.shot(m, 'a06-m-form');
  console.log(await f.locator('mat-select, select, input, textarea, [role=combobox]').evaluateAll(x => x.map(e => `${e.tagName} ${e.type || ''} ${e.id} ${e.getAttribute('aria-label') || (e.labels && e.labels[0] && e.labels[0].innerText) || ''}`)));
  await b.close(); })();
