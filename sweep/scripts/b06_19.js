const L = require('./br.js'); const { prep, pg, tab, D, py } = require('./prep.js'); const T = JSON.parse(require('fs').readFileSync(process.env.HOME + '/T1.json'));
(async () => { const { b, r } = await prep(`/campaigns/${T.c}/session`, [['MESTRE', 1280, 1000], ['Pensa', 390, 844]]); const { MESTRE: m, Pensa: p } = r;
  await p.getByText('Ficha', { exact: true }).first().click(); await p.waitForTimeout(700); const t = await L.text(p, 'main'); console.log('FICHA', t.slice(0, 2500)); console.log('BTN', (await L.btns(p)).slice(0, 1200)); await L.shot(p, 'a06-pensa-ficha', true);
  py('~/T1.json', 'a06-19-two-of-six.txt', `t('MESTRE','PPlayService/CloseScene')\nr=t.ck('MESTRE','PContestService/RequestGroupCheck',skillKey='skill:stealth',dc=12,characterIds=[C['Pensa'],C['Folha']],group=True); print([x['name'] for x in r['groupCheck']['members']])`);
  await p.waitForTimeout(1000); await D(p, 'two of six'); await L.shot(p, 'a06-pensa-two-of-six');
  await b.close(); })();
