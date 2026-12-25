const L = require('./br.js'); const { prep, pg, tab, D, py } = require('./prep.js'); const T = JSON.parse(require('fs').readFileSync(process.env.HOME + '/T1.json'));
(async () => { const { b, r } = await prep(`/campaigns/${T.c}/session`, [['MESTRE', 1280, 1000], ['Folha', 390, 844]]); const { MESTRE: m, Folha: f } = r; const w = (x, n = 500) => x.waitForTimeout(n);
  console.log('Confirmar a morte', await m.getByRole('button', { name: /Confirmar a morte/ }).count()); const t = await L.text(m, 'main'); console.log('ORDER', t.slice(t.indexOf('Ordem'), t.indexOf('Ordem') + 700)); const i = t.indexOf('Turno conjunto:'); console.log('TURNO', t.slice(i, i + 900)); await L.shot(m, 'a12-m-joint-three', true);
  const x = await L.text(f, 'main'); console.log('FOLHA', x.slice(0, 1600)); await L.shot(f, 'a12-folha-joint-three', true);
  await b.close(); })();
