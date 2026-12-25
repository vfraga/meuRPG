const L = require('./br.js'); const { prep } = require('./prep.js'); const T = JSON.parse(require('fs').readFileSync(process.env.HOME + '/T1.json'));
(async () => { const { b, r } = await prep(`/campaigns/${T.c}/session`, [['Folha', 390, 844]]); const f = r.Folha;
  for (let i = 0; i < 6; i++) { console.log(i, (await L.btns(f)).match(/Encerrar[^·]*/g), (await L.text(f, 'main')).includes('Testes contra a morte | Sucessos')); await f.waitForTimeout(1200); }
  await b.close(); })();
