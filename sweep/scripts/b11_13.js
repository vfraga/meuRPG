const { T, L, go, py, w, top, D, tab, btns, click } = require('./bt.js');
go(['Pensa', 'Folha', 'MESTRE', 'Rocha'], async ({ Pensa: p, Folha: f, MESTRE: m, Rocha: o }) => {
  await btns(p); let s = await L.text(p, 'main'); console.log('P', (s.match(/.{0,200}(Rolar|dano).{0,300}/gi) || ['nothing']).slice(0, 3)); await L.shot(p, 'a11-pensa-fireball', true);
  const b = p.getByRole('button', { name: /Rolar.*(dano|8d6)|dano/i }); console.log('dmg buttons', await b.count()); if (await b.count()) { await b.first().click(); await w(p, 1200); await D(p, 'damage', 500); const c = p.locator('.cdk-overlay-pane').last().getByRole('button', { name: /Rolar/ }); if (await c.count()) { await c.first().click(); await w(p, 1500); await D(p, 'rolled', 500); } }
  py("from at import *\nt=open_tab('a11-23-fireball-pack.txt'); print([(x[0],x[3],x[4]) for x in order(t)])");
  await w(f, 900); await top(f, 700); await L.shot(f, 'a11-folha-pack-burnt', true); await top(o, 500);
});
