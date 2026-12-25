const L = require('./br.js'); const { prep, pg, tab, D, py } = require('./prep.js'); const T = JSON.parse(require('fs').readFileSync(process.env.HOME + '/T1.json'));
(async () => {
  py('~/T1.json', 'a12-b19.txt', `t.e=t.enc()['id']; print(t.cur()); t.until('Vela'); c=t.cb('Vela'); print({k:c.get(k) for k in ('state','hitPointsCurrent','turnPartEnded','actionUsed')}); r=t('Vela','PCombatService/GetTurnOptions',encounterId=t.e,combatantId=t.id('Vela')); print(err(r), len(r.get('options',{}).get('spells',[])))`);
  const { b, r } = await prep(`/campaigns/${T.c}/session`, [['Vela', 390, 844]]); const v = r.Vela; const bad = []; v.on('response', x => { if (x.status() >= 400) bad.push(x.status() + ' ' + x.url().split('/').slice(-1)); });
  for (let k = 0; k < 4; k++) { const s = await L.btns(v); console.log(k, 'spells tab', /Magias|Ataques/.test(s), s.slice(0, 260)); await v.reload(); await v.waitForTimeout(2500); }
  console.log('failed', bad); await b.close(); })();
