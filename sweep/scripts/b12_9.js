const L = require('./br.js'); const { prep, pg, tab, D, py } = require('./prep.js'); const T = JSON.parse(require('fs').readFileSync(process.env.HOME + '/T1.json'));
(async () => { const { b, r } = await prep(`/campaigns/${T.c}/session`, [['MESTRE', 1280, 1000], ['Folha', 390, 844]]); const { MESTRE: m, Folha: f } = r; const w = (x, n = 500) => x.waitForTimeout(n);
  py('~/T1.json', 'a12-b9.txt', `t.e=t.enc()['id']; t.hp('Folha', hitPoints=9); t.end(); t.until('Goblin'); t.hp('Folha', hitPoints=0); print(t.until('Brasa'), len(t.enc().get('turnGroupIds',[]))); t.show('Folha','MESTRE')`); await w(f, 900);
  const see = async k => { const x = await L.text(f, 'main'); const i = x.indexOf('Folha está caída'); console.log(k, x.slice(i, i + 700)); console.log(' BTN', (await L.btns(f)).slice(0, 600)); };
  await see('LIVE'); await L.shot(f, 'a12-folha-joint-due', true); await L.shot(m, 'a12-m-joint-due', true); console.log('MBTN', (await L.btns(m)).match(/Turno, .*?|Rolar por[^·]*|Digitar[^·]*|Encerrar a parte[^·]*/g));
  const s = f.getByRole('button', { name: /Rolar teste contra a morte/ }); if (await s.count()) { await s.first().dblclick(); await w(f, 1000); await see('AFTER'); }
  else { await f.reload(); await w(f, 2000); await see('RELOADED'); }
  await b.close(); })();
