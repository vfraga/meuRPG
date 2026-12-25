const L = require('./br.js'); const { prep, pg, tab, D, py } = require('./prep.js'); const T = JSON.parse(require('fs').readFileSync(process.env.HOME + '/T2.json'));
(async () => { const { b, r } = await prep(`/campaigns/${T.c}/session`, [['MESTRE', 1280, 1000], ['Brasa', 390, 844]]); const { MESTRE: m, Brasa: br } = r; const w = (x, n = 500) => x.waitForTimeout(n);
  const row = n => m.getByRole('button').filter({ hasText: n }).filter({ hasText: 'expand_more' }).first();
  py('~/T2.json', 'a12-b5.txt', `t.e=t.enc()['id']\nprint(err(t('MESTRE', 'PLastingEffectService/SetExhaustion', combatantId=t.id('Brasa'), encounterId=t.e, level=5, expectedLevel=0)))\nt.until('Goblin')`); await w(m, 700);
  await row('Brasa').click(); await m.getByRole('button', { name: /Mais ações para Brasa/ }).click(); await w(m); await D(m, 'mais'); await L.shot(m, 'a12-m-mais');
  const it = m.getByRole('menuitem', { name: /Exaust/ }); console.log('exh item', await it.count()); if (!await it.count()) { await m.keyboard.press('Escape'); await m.getByRole('button', { name: /Condições de Brasa/ }).click(); await w(m); await D(m, 'cond'); await L.shot(m, 'a12-m-cond'); console.log('BTN', (await L.btns(m)).slice(-900)); } else { await it.click(); await w(m); await D(m, 'exh'); await L.shot(m, 'a12-m-exh-dialog'); }
  await b.close(); })();
