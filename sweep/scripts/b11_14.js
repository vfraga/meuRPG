const { T, L, go, py, w, top, D, tab, btns, click } = require('./bt.js');
const P = "from at import *\nC=None\n";
py(P + "t=open_tab('a11-26-chain1.txt'); print('after the failed save', [x[0] for x in order(t)]); last(t,2,'Rocha'); last(t,2); t.undo(); print([x[0] for x in order(t)])");
go(['Folha', 'Rocha', 'MESTRE', 'Sombra'], async ({ Folha: f, Rocha: o, MESTRE: m, Sombra: s }) => {
  for (const [n, p] of [['Folha', f], ['Rocha', o], ['M', m]]) { const x = await L.text(p, 'main'); console.log(n, (x.match(/.{0,120}(perdeu a concentração|sumi).{0,160}/gi) || ['nothing']).slice(0, 2)); }
  await L.shot(f, 'a11-folha-pack-gone', true);
  py(P + "t=open_tab('a11-22-standard.txt'); t.heal_all(); t.fight([('ogre',1)],chars=['Sombra','Rocha'],inits=dict(Sombra=20,Rocha=2)); t.until('Sombra'); t.put('Ogro',8,6); t.put('Diabrete',7,6); t.until('Diabrete'); print('cur',t.cur())");
  await w(m, 1800); await click(m, /Turno/); await w(m, 900); console.log('M on the imp turn:', (await L.btns(m)).slice(0, 900)); await L.shot(m, 'a11-m-imp-turn', true); const x = await L.text(m, 'main'); console.log('M words', x.match(/Disparada|Esquivar|Desengajar|Ajudar|Ações do NPC|Agir por/g));
  await w(s, 500); const y = await L.text(s, 'body'); console.log('Sombra words', y.match(/Disparada|Esquivar|Desengajar|Ajudar/g)); await L.shot(s, 'a11-sombra-imp-turn-2', true);
});
