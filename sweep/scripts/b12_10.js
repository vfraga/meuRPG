const L = require('./br.js'); const { prep, pg, tab, D, py } = require('./prep.js'); const T = JSON.parse(require('fs').readFileSync(process.env.HOME + '/T1.json'));
(async () => { const { b, r } = await prep(`/campaigns/${T.c}/session`, [['Folha', 390, 844], ['Pensa', 390, 844]]); const { Folha: f, Pensa: p } = r; const w = (x, n = 500) => x.waitForTimeout(n);
  const see = async (x, k) => { const t = await L.text(x, 'main'); const i = t.indexOf('está caída |'); console.log(k, t.slice(i, i + 420)); console.log(' BTN', (await L.btns(x)).slice(0, 500)); };
  await see(f, 'JOINT, opened after the save'); await L.shot(f, 'a12-folha-after-reload', true);
  py('~/T1.json', 'a12-b10.txt', `t.e=t.enc()['id']; t.end(); t.until('Goblin'); t.hp('Pensa', hitPoints=5); t.hp('Pensa', hitPoints=0); print(t.until('Pensa')); print(err(t('Pensa','PCombatService/RollDeathSave',encounterId=t.e,combatantId=t.id('Pensa'),d20Face=12)))`); await w(p, 800);
  await see(p, 'ALONE, live'); await p.reload(); await w(p, 2500); await see(p, 'ALONE, reloaded'); await L.shot(p, 'a12-pensa-after-reload', true);
  await b.close(); })();
