const L = require('./br.js'); const { prep, pg, tab, D, py } = require('./prep.js'); const T = JSON.parse(require('fs').readFileSync(process.env.HOME + '/T2.json'));
(async () => { const { b, r } = await prep(`/campaigns/${T.c}/session`, [['MESTRE', 1280, 1000], ['Pensa', 390, 844], ['Brasa', 390, 844]]); const { MESTRE: m, Pensa: p, Brasa: br } = r;
  for (const x of [m, p, br]) await pg(x, 1400);
  await L.shot(p, 'a12-pensa-turn-down'); await L.shot(m, 'a12-m-pensa-down'); await L.shot(br, 'a12-brasa-pensa-down');
  await L.tap(p, /Rolar teste contra a morte/); await p.waitForTimeout(600); await D(p, 'roll death'); await L.shot(p, 'a12-pensa-save');
  await b.close(); })();
