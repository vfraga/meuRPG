const L = require('./br.js'); const { prep, pg, tab, D, py } = require('./prep.js'); const T = JSON.parse(require('fs').readFileSync(process.env.HOME + '/T1.json'));
(async () => { const { b, r } = await prep(`/campaigns/${T.c}/session`, [['MESTRE', 1280, 1000], ['Pensa', 390, 844], ['Brasa', 390, 844]]); const { MESTRE: m, Pensa: p, Brasa: br } = r;
  await tab(m, /Cena/); await pg(m, 2600); await L.shot(m, 'a06-m-scene-open', true);
  await m.getByRole('button', { name: /^Todos/ }).last().click(); await m.waitForTimeout(500); await D(m, 'para'); await L.shot(m, 'a06-m-para'); await m.keyboard.press('Escape');
  py('~/T1.json', 'a06-15.txt', `t.ck('Pensa','PPlayService/RollFreeDice',sides=6,count=2)`); await br.waitForTimeout(500); await L.shot(br, 'a06-brasa-tray-other'); console.log('Brasa tray', await br.getByText('Som dos dados').isVisible());
  await pg(br, 500);
  await b.close(); })();
