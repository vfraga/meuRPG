const { T, L, go, py, w, top, D, tab, btns, click } = require('./bt.js');
const P = "from at import *\nt=open_tab('a11-20-phones-b.txt'); C=t.T['ch']\n"; const pane = p => p.locator('.cdk-overlay-pane').last();
py(P + "t.fight([('ogre',1)],chars=['Sombra','Tina','Rocha'],inits=dict(Sombra=20,Tina=15,Rocha=2)); t.until('Sombra'); t.put('Ogro',8,6); t.put('Diabrete',7,6); t.put('Lata',10,6); t.put('Rocha',8,5); t.put('Sombra',3,6)");
go(['Sombra', 'Tina', 'MESTRE', 'Rocha'], async ({ Sombra: s, Tina: a, MESTRE: m, Rocha: o }) => {
  await top(s, 1100); await btns(s); await L.shot(s, 'a11-sombra-turn', true);
  const b = s.getByRole('button', { name: /Diabrete|familiar/i }); console.log('imp buttons', await b.count()); if (await b.count()) { await b.first().click(); await w(s); await D(s, 'imp', 700); await L.shot(s, 'a11-sombra-imp'); }
  py(P + "t.until('Tina'); print('cur', t.cur())"); await w(a, 1600); await top(a, 420); await btns(a); await L.shot(a, 'a11-tina-turn', true);
  await click(a, /^Lata/); await w(a); await top(a, 900); await btns(a); await L.shot(a, 'a11-tina-lata', true); await top(o, 300);
});
