const L = require('./br.js'); const { prep, pg, tab, D, py } = require('./prep.js'); const T = JSON.parse(require('fs').readFileSync(process.env.HOME + '/T3.json'));
const S = `t.p['Tina'],t.p['Vela']=t.p['Vela'],t.p['Pensa']; t.e=t.enc()['id']; `; const ev = 'a12-36-own-class-d.txt';
(async () => {
  const { b, r } = await prep(`/campaigns/${T.c}/session`, [['MESTRE', 1280, 1000], ['Vela', 390, 844]]); const { MESTRE: m, Vela: v } = r; const w = (x, n = 600) => x.waitForTimeout(n); await w(v, 2500);
  await tab(v, /^Magias/); await v.getByRole('button', { name: /Conjurar Lata/ }).first().click(); await w(v); await v.getByRole('radio', { name: /Lobo/ }).first().click({ force: true }); await w(v, 300);
  await L.shot(v, 'a12-tina-summon'); await v.getByRole('button', { name: /Conjurar Lata/ }).last().click(); await w(v, 1500); await D(v, 'after', 600);
  py('~/T3.json', ev, S + `print([(c['label'],c.get('kind'),c.get('initiative'),c.get('hitPointsCurrent'),c.get('col'),c.get('row')) for c in t.enc()['combatants']])`);
  await L.shot(v, 'a12-tina-summoned', true); const t1 = await L.text(v, 'main'); console.log((t1.match(/.{200}Lobo.{300}/g) || t1.match(/.{200}Lata.{300}/g) || [t1.slice(0, 700)])[0]);
  py('~/T3.json', ev, S + `say('== Tina at 0 with the companion on the field'); t.hp('Tina',hitPoints=0); t.end(); t.until('Tina'); t.show('Tina')`);
  await w(v, 1800); await pg(v, 1300); await L.shot(v, 'a12-tina-down-companion', true);
  await b.close(); })().catch(e => { console.log(String(e).split('\n').slice(0, 3).join(' ')); process.exit(1); });
