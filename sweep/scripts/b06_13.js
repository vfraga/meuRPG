const L = require('./br.js'); const { prep, pg, tab } = require('./prep.js'); const T = JSON.parse(require('fs').readFileSync(process.env.HOME + '/T1.json'));
(async () => { const { b, r } = await prep(`/campaigns/${T.c}/session`, [['MESTRE', 1280, 1000], ['Pensa', 390, 844], ['Brasa', 390, 844]]); const { MESTRE: m, Pensa: p, Brasa: br } = r;
  await pg(m, 2600); await L.shot(m, 'a06-m-split-fight'); await pg(p, 2200); await L.shot(p, 'a06-pensa-split-fight', true); await pg(br, 700);
  await b.close(); })();
