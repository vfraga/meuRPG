const { T, L, go, py, w, top, D, btns, click } = require('./bt.js');
py("from at import *\nt=open_tab('a11-7-pack.txt'); t.until('Lobo 1') if t.cur()!='Lobo 1' else None; print('cur', t.cur(), t.enc().get('turnGroupIds') and len(t.enc()['turnGroupIds']))");
go(['Folha', 'MESTRE', 'Rocha'], async ({ Folha: f, MESTRE: m, Rocha: o }) => {
  await top(f, 1500); await btns(f); await L.shot(f, 'a11-folha-pack', true); await top(m, 900); await L.shot(m, 'a11-m-pack'); await top(o, 700); await L.shot(o, 'a11-rocha-pack', true);
});
