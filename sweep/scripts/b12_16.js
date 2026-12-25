const L = require('./br.js'); const { prep, pg, tab, D, py } = require('./prep.js'); const T = JSON.parse(require('fs').readFileSync(process.env.HOME + '/T1.json'));
(async () => {
  const { b, r } = await prep(`/campaigns/${T.c}/session`, [['MESTRE', 1280, 1000], ['Pensa', 390, 844], ['Vela', 390, 844]]); const { MESTRE: m, Pensa: p, Vela: v } = r; const w = (x, n = 500) => x.waitForTimeout(n);
  py('~/T1.json', 'a12-18-stale-revivify.txt', `t.setv('Pensa',hitPointsCurrent=20); print(t.v('Vela').get('spellSlots')); print(json.dumps(t('Vela','PRevivifyService/ListRevivifyRequests'),ensure_ascii=False)[:500])`); await w(m, 700);
  console.log('CARD with Pensa at 20', (await L.text(m, 'main')).includes('Vela quer conjurar Revivificar')); await L.shot(m, 'a12-m-stale-revivify'); console.log('VELA', (await L.text(v, 'main')).slice(0, 500));
  await m.getByRole('button', { name: /Faz menos de 1 minuto/ }).click(); await w(m, 1200); const t = await L.text(m, 'main'); console.log('AFTER', t.slice(0, 600)); await L.shot(m, 'a12-m-stale-answered');
  py('~/T1.json', 'a12-18-stale-revivify.txt', `print(t.v('Pensa').get('hitPointsCurrent'), t.v('Vela').get('spellSlots'))\nt.setv('Pensa',hitPointsCurrent=0)\nt.ck('Vela','PCastingService/CastSpellOutsideCombat',casterCharacterId=C['Vela'],spellKey='spell:spare-the-dying',targetIds=[C['Pensa']],rollInApp=True)`); await w(m, 700);
  await tab(m, /Grupo/); await w(m); let g = await L.text(m, 'main'); let i = g.indexOf('| Pensa |'); console.log('GRUPO', g.slice(i, i + 260)); await L.shot(m, 'a12-m-grupo-stable', true);
  await m.getByRole('button', { name: /Passar 8 horas/ }).click(); await w(m, 900); await D(m, '8h'); const q = m.getByRole('button', { name: /^(Passar|Confirmar|Sim)/ }); console.log('b', (await L.btns(m)).match(/[^·]*(Passar|Confirmar)[^·]*/g)); 
  await p.getByText('Ficha', { exact: true }).first().click(); await w(p); console.log('FICHA', (await L.text(p, 'main')).slice(0, 420)); py('~/T1.json', 'a12-18-stale-revivify.txt', `print('after 8h', t.v('Pensa').get('hitPointsCurrent'))`);
  await b.close(); })();
