const L = require('./br.js'); const { prep, pg, tab, D, py } = require('./prep.js'); const T = JSON.parse(require('fs').readFileSync(process.env.HOME + '/T1.json'));
(async () => { const { b, r } = await prep(`/campaigns/${T.c}/session`, [['Folha', 390, 844]]); const f = r.Folha; const w = (n) => f.waitForTimeout(n);
  const see = async k => { const t = await L.text(f, 'main'); const i = t.search(/está caída/i); console.log(k, t.slice(i, i + 230)); console.log(' END?', (await L.btns(f)).match(/Encerrar[^·]*/g)); };
  for (const face of [5, 15]) {
    py('~/T1.json', 'a12-b12.txt', `t.e=t.enc()['id']\nt.end(); t.until('Goblin'); t.hp('Folha', hitPoints=5); t.hp('Folha', hitPoints=0); t.until('Brasa'); r=t('Folha','PCombatService/RollDeathSave',encounterId=t.e,combatantId=t.id('Folha'),d20Face=${face}); c=t.cb('Folha','Folha'); print({k:c.get(k) for k in ('deathSaveDue','deathSuccesses','deathFailures','turnPartEnded','actionUsed')})`); await w(900);
    await see(face + ' live'); await f.reload(); await w(2500); await see(face + ' reloaded 1'); await f.reload(); await w(2500); await see(face + ' reloaded 2');
  }
  await b.close(); })();
