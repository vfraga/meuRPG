const L = require('./br.js'); const { prep, pg, tab, D, py } = require('./prep.js'); const T = JSON.parse(require('fs').readFileSync(process.env.HOME + '/T2.json'));
(async () => { const { b, r } = await prep(`/campaigns/${T.c}/session`, [['MESTRE', 1280, 1000], ['Brasa', 390, 844]]); const { MESTRE: m, Brasa: br } = r; const w = (x, n = 500) => x.waitForTimeout(n);
  await L.tap(m, /^hourglass_empty Efeitos|Efeitos/); await w(m, 700); const t = await L.text(m, 'main'); const i = t.lastIndexOf('Efeitos'); console.log('EF', t.slice(i, i + 900)); console.log('BTN', (await L.btns(m)).slice(-900)); await L.shot(m, 'a12-m-efeitos', true);
  const x = m.getByRole('button', { name: /[Ee]xaust/ }); console.log('exh btns', await x.count()); if (await x.count()) { await x.last().click(); await w(m); await D(m, 'exh'); }
  await b.close(); })();
