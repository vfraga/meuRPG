const { T, L, go, py, w, top, D, btns, click } = require('./bt.js');
py("from at import *\nt=open_tab('a11-16-mounts.txt'); print([(x.get('kind'),x.get('reactorLabel')) for x in t.enc().get('reactionWindows',[])], [x for x in order(t) if x[0] in ('Rocha','Pingo','Ogro')])");
go(['Rocha', 'Lia', 'MESTRE'], async ({ Rocha: r, Lia: l, MESTRE: m }) => {
  await top(r, 900); await btns(r); await L.shot(r, 'a11-rocha-horse-dead', true); await click(r, /Cair em pé|reação|Usar/i); await w(r, 900); await top(r, 260);
  py("from at import *\nt=open_tab('a11-16-mounts.txt'); print({k:v for k,v in t.cb('Rocha').items() if k in ('col','row','conditions','mountedOnId')}, [x[0] for x in order(t)]); [t('MESTRE','PCombatService/AnswerReaction',encounterId=t.e,windowId=x['id'],answer='REACTION_CHOICE_PASS') for x in t.enc().get('reactionWindows',[])]; t.end(); print(t.until('Lia'))");
  await w(l, 1800); await top(l, 1200); await btns(l); await L.shot(l, 'a11-lia-horse', true);
});
