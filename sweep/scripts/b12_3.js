const L = require('./br.js'); const { prep, pg, tab, D, py } = require('./prep.js'); const T = JSON.parse(require('fs').readFileSync(process.env.HOME + '/T2.json'));
(async () => { const { b, r, page } = await prep(`/campaigns/${T.c}/session`, [['MESTRE', 1280, 1000], ['Pensa', 390, 844]]); const { MESTRE: m, Pensa: p } = r; const w = (x, n = 500) => x.waitForTimeout(n);
  await m.getByRole('button', { name: /Pensa.*Morta/ }).first().click(); await w(m); const t = await L.text(m, 'main'); const i = t.indexOf('Morta ·'); console.log('ROW', t.slice(i, i + 700)); await L.shot(m, 'a12-m-dead-row'); console.log('Reviver btn', await m.getByRole('button', { name: /Reviver/ }).count());
  await p.getByText('Ficha', { exact: true }).first().click(); await w(p); console.log('FICHA', (await L.text(p, 'main')).slice(0, 900)); await L.shot(p, 'a12-pensa-dead-ficha', true);
  const h = await page('Pensa', 390, 844, `/campaigns/${T.c}`); console.log('CAMP', (await L.text(h, 'main')).slice(0, 1200)); console.log('BTN', await L.btns(h)); await L.shot(h, 'a12-pensa-dead-camp', true);
  const g = await page('MESTRE', 1280, 1000, `/campaigns/${T.c}`); const u = await L.text(g, 'main'); const j = u.indexOf('Pensa'); console.log('MCAMP', u.slice(Math.max(0, j - 100), j + 300)); console.log('BTN', (await L.btns(g)).slice(0, 900));
  await b.close(); })();
