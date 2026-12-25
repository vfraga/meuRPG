const L = require('./br.js'); const { prep, pg, tab, D, py } = require('./prep.js'); const T = JSON.parse(require('fs').readFileSync(process.env.HOME + '/T1.json'));
(async () => { const { b, r } = await prep(`/campaigns/${T.c}/session`, [['Folha', 390, 844], ['MESTRE', 1280, 1000]]); const { Folha: f, MESTRE: m } = r; const w = (x, n = 500) => x.waitForTimeout(n);
  const see = async (x, k) => { const t = await L.text(x, 'main'); const i = t.search(/está (caída|estável)/i); console.log(k, t.slice(i, i + 260)); console.log(' END?', (await L.btns(x)).match(/Encerrar[^·]*/g)); };
  py('~/T1.json', 'a12-b11.txt', `t.e=t.enc()['id']\nt.until('Goblin'); t.hp('Folha', hitPoints=5); t.hp('Folha', hitPoints=0)\nfor i in range(3):\n    t.until('Brasa'); t('Folha','PCombatService/RollDeathSave',encounterId=t.e,combatantId=t.id('Folha'),d20Face=15)\n    if i<2: t.end()\nt.show('Folha')`); await w(f, 900);
  await see(f, 'STABLE live'); await f.reload(); await w(f, 2500); await see(f, 'STABLE reloaded');
  py('~/T1.json', 'a12-b11.txt', `t.e=t.enc()['id']; t.end(); t.until('Brasa'); print(len(t.enc()['turnGroupIds']))`); await w(f, 900); await see(f, 'STABLE next joint turn'); await f.reload(); await w(f, 2500); await see(f, 'same, reloaded'); await L.shot(f, 'a12-folha-stable-joint', true);
  await b.close(); })();
