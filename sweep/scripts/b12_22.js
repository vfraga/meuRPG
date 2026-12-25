const L = require('./br.js'); const { prep, pg, tab, D, py } = require('./prep.js'); const T = JSON.parse(require('fs').readFileSync(process.env.HOME + '/T1.json'));
(async () => {
  py('~/T1.json', 'a12-b22.txt', `t.e=t.enc()['id']; print(t.cur(), t.v('Vela').get('spellSlots')); t.show('Pensa')`);
  const { b, r } = await prep(`/campaigns/${T.c}/session`, [['Vela', 390, 844], ['Pensa', 390, 844]]); const { Vela: v, Pensa: p } = r; const w = (x, n = 500) => x.waitForTimeout(n); await w(v, 1500);
  await v.getByRole('tab', { name: /Magias/ }).first().click(); await w(v); await v.getByRole('button', { name: /Conjurar Palavra Curativa/ }).first().click(); await w(v, 700); await v.getByRole('button', { name: /Escolher na lista/ }).click(); await w(v); const lt = await L.text(v); console.log('LIST', lt.slice(-500)); await L.shot(v, 'a12-vela-healing-list');
  await v.getByRole('button', { name: /Pensa/ }).last().click().catch(async () => { await v.getByText('Pensa').last().click(); }); await w(v); console.log('PICK', (await L.text(v)).slice(-400));
  await v.getByRole('button', { name: /Conjurar Palavra Curativa/ }).last().click(); await w(v, 1200); console.log('B2', (await L.text(v)).slice(-700)); await L.shot(v, 'a12-vela-after-cast');
  const c = v.getByRole('button', { name: /Rolar no app|Rolar a cura|Rolar cura/ }); console.log(await c.allInnerTexts()); if (await c.count()) { await c.last().click(); await w(v, 1200); }
  console.log('PENSA', (await L.text(p, 'main')).slice(0, 420)); await L.shot(p, 'a12-pensa-healed'); py('~/T1.json', 'a12-b22.txt', `t.e=t.enc()['id']; t.show('Pensa','MESTRE'); print(t.v('Vela').get('spellSlots'))`);
  await b.close(); })();
