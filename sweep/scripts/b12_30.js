const L = require('./br.js'); const { prep, pg, tab, D, py } = require('./prep.js'); const T = JSON.parse(require('fs').readFileSync(process.env.HOME + '/T3.json'));
(async () => {
  py('~/T3.json', 'a12-36-own-class-d.txt', `t.p['Tina'],t.p['Vela']=t.p['Vela'],t.p['Pensa']; t.heal_all(); print('rest', err(t('MESTRE','PCombatService/EndEncounter',encounterId=t.enc()['id'])), err(t('MESTRE','PResourceService/TakeRest',kind='REST_KIND_LONG'))); t.fight([('ogre',1)],inits=dict(Tina=20,Vela=15,Brasa=10)); t.until('Tina')`);
  const { b, r } = await prep(`/campaigns/${T.c}/session`, [['MESTRE', 1280, 1000], ['Vela', 390, 844], ['Brasa', 390, 844]]); const { MESTRE: m, Vela: v, Brasa: o } = r; const w = (x, n = 600) => x.waitForTimeout(n); await w(v, 2500);
  await pg(v, 1500); await L.shot(v, 'a12-tina-turn', true);
  await tab(v, /^Magias/); await w(v); await L.shot(v, 'a12-tina-spells', true); console.log(await L.btns(v));
  await v.getByRole('button', { name: /Lata/ }).first().click(); await w(v, 900); await D(v, 'lata', 1200); await L.shot(v, 'a12-tina-summon'); console.log(await L.btns(v));
  for (const n of [/Lobo/, /^Conjurar|Invocar|Chamar/, /Confirmar|Conjurar|Colocar/]) { const x = v.getByRole('button', { name: n }); if (await x.count() && await x.last().isEnabled()) { await x.last().click(); await w(v, 900); await D(v, String(n), 800); } }
  await L.shot(v, 'a12-tina-summoned', true); await pg(v, 700); await pg(m, 700); await pg(o, 400);
  await b.close(); })().catch(e => { console.log(String(e).split('\n')[0]); process.exit(1); });
