const { T, L, go, py, w, top, D, tab, btns, click } = require('./bt.js');
const P = "from at import *\nt=open_tab('a11-19-phones.txt'); C=t.T['ch']\n"; const pane = p => p.locator('.cdk-overlay-pane').last();
go(['Pensa', 'Lia', 'Rocha'], async ({ Pensa: p, Lia: l, Rocha: o }) => {
  await click(p, /^Ajudar: Coruja/); await D(p, 'help', 900); await L.shot(p, 'a11-pensa-owl-help'); for (const n of [/Ataque|atacar/i, 'Rocha', 'Ogro']) { const x = pane(p).getByText(n).first(); if (await x.count()) { await x.click({ timeout: 2500 }).catch(() => console.log('cannot', String(n))); await w(p, 500); } } await D(p, 'help 2', 700); const b = pane(p).getByRole('button', { name: /^Ajudar|Confirmar/ }); if (await b.count()) await b.last().click({ timeout: 2500 }).catch(() => console.log('help off')); await w(p); 
  await top(p, 300); await top(o, 500);
  py(P + "t.until('Lia'); print('cur', t.cur())"); await w(l, 1500); await tab(l, /^Druida/); await click(l, 'Voltar à forma normal'); await D(l, 'back', 400); const c = pane(l).getByRole('button', { name: /Voltar/ }); if (await c.count()) await c.last().click({ timeout: 2500 }).catch(() => 0); await w(l, 1000); await top(l, 330); await tab(l, /^Druida/); await btns(l); await click(l, /Transformar|Forma Selvagem/); await w(l); await D(l, 'forms', 1100); await L.shot(l, 'a11-lia-forms');
});
