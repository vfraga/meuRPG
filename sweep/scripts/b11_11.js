const { T, L, go, py, w, top, D, tab, btns, click } = require('./bt.js');
const P = "from at import *\nt=open_tab('a11-21-imp.txt'); C=t.T['ch']\n";
py(P + "print('cur', t.cur())");
go(['Sombra', 'MESTRE'], async ({ Sombra: s, MESTRE: m }) => {
  await top(s, 900); await btns(s); await L.shot(s, 'a11-sombra-imp-own-turn', true); const x = await L.text(s, 'body'); console.log('invisible?', (x.match(/.{0,60}[Ii]nvis.{0,120}/g) || ['nothing']).slice(0, 3)); const y = await L.text(m, 'main'); console.log('M', (y.match(/.{0,120}(Ferroada|[Ii]nvis).{0,250}/g) || ['nothing']).slice(0, 3)); await L.shot(m, 'a11-m-imp');
});
