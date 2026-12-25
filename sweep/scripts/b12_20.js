const L = require('./br.js'); const { prep, pg, tab, D, py } = require('./prep.js'); const T = JSON.parse(require('fs').readFileSync(process.env.HOME + '/T1.json'));
(async () => {
  const { b, r } = await prep(`/campaigns/${T.c}/session`, [['Vela', 390, 844], ['Pensa', 390, 844], ['MESTRE', 1280, 1000]]); const { Vela: v, Pensa: p, MESTRE: m } = r; const w = (x, n = 500) => x.waitForTimeout(n); await w(v, 1500);
  await v.getByRole('tab', { name: /Magias/ }).first().click(); await w(v); console.log('SP', (await L.btns(v)).match(/[^·]*Conjurar[^·]*/g)); await v.getByRole('button', { name: /Conjurar Palavra Curativa/ }).first().click(); await w(v, 700); const t = await L.text(v); const i = t.indexOf('Palavra Curativa'); console.log('CAST', t.slice(-1200)); await L.shot(v, 'a12-vela-healing-target');
  const s = v.getByRole('button', { name: /Pensa/ }); const rd = v.getByRole('radio', { name: /Pensa/ }), ck = v.getByRole('checkbox', { name: /Pensa/ }); console.log(await s.count(), await rd.count(), await ck.count());
  if (await ck.count()) await ck.first().check({ force: true }); else if (await rd.count()) await rd.first().check({ force: true }); else await s.last().click(); await w(v); console.log('B', (await L.btns(v)).slice(-500)); await L.shot(v, 'a12-vela-healing-picked');
  await v.getByRole('button', { name: 'Confirmar' }).last().click(); await w(v, 1000); console.log('B', (await L.btns(v)).slice(0, 500)); await L.shot(v, 'a12-vela-healed'); const h = v.getByRole('button', { name: /Rolar/ }); if (await h.count()) { await h.first().click(); await w(v, 1200); }
  console.log('PENSA', (await L.text(p, 'main')).slice(0, 900)); await L.shot(p, 'a12-pensa-healed'); await pg(m, 100);
  await b.close(); })();
