const { T, L, go, py, w, top, D, tab, btns, click } = require('./bt.js');
const P = "from at import *\nt=open_tab('a11-20-phones-b.txt'); C=t.T['ch']\n";
const chip = async (p, n) => { const x = p.locator('button, [role=tab], [role=radio], a').filter({ hasText: new RegExp('^\\s*' + n) }); console.log(n, 'chips', await x.count()); if (await x.count()) { await x.last().click({ timeout: 3000 }).catch(e => console.log('no', String(e).slice(0, 90))); await w(p, 800); } };
go(['Tina', 'Sombra', 'Rocha'], async ({ Tina: a, Sombra: s, Rocha: o }) => {
  await chip(a, 'Lata'); await top(a, 900); await btns(a); await L.shot(a, 'a11-tina-lata', true);
  await click(a, /Atacar com Mordida/); await D(a, 'bite', 600); await a.keyboard.press('Escape'); await w(a, 400);
  py(P + "t.until('Sombra'); print('cur', t.cur())"); await w(s, 1500); await chip(s, 'Diabrete'); await top(s, 1000); await btns(s); await L.shot(s, 'a11-sombra-imp', true);
});
