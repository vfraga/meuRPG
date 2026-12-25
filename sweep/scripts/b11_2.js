const { T, L, go, py, w, top, D, btns, click } = require('./bt.js');
py("from at import *\nt=open_tab('a11-7-pack.txt'); t.put('Ogro',9,5); print('cur', t.cur(), [x for x in order(t) if x[0] in ('Ogro','Lobo 3','Lobo 5')])");
go(['Folha', 'MESTRE'], async ({ Folha: f, MESTRE: m }) => {
  let taps = 0; const tap = async (n, i = 0) => { taps++; return click(f, n, i); };
  await tap(/^Mover o Lobo 5$/); await btns(f); await L.shot(f, 'a11-folha-move-wolf'); await D(f, 'move', 700);
  const sq = f.getByRole('button', { name: /coluna 9, linha 7|coluna 9, linha 6/ }); console.log('squares by name', await sq.count());
  if (await sq.count()) { await sq.first().click(); await w(f); taps++; await btns(f); await click(f, /^Mover|Confirmar/, -1); }
  await L.shot(f, 'a11-folha-move-wolf2'); 
  await click(f, /Fechar|Cancelar/); 
  await tap(/Atacar com Mordida: Lobo 3/); await D(f, 'attack', 1500); await btns(f); await L.shot(f, 'a11-folha-wolf-attack');
  console.log('taps', taps);
});
