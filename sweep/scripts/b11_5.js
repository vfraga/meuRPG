const { T, L, go, py, w, top, D, btns, click } = require('./bt.js');
py("from at import *\nt=open_tab('a11-17-horse-again.txt'); t.until('Ogro'); t.put('Ogro',5,10); print(t.cur(), order(t))");
go(['Rocha', 'MESTRE', 'Lia'], async ({ Rocha: r, MESTRE: m, Lia: l }) => {
  py("from at import *\nt=open_tab('a11-17-horse-again.txt'); e=t.e\ntry: t.hit('Ogro','Pingo','basic:0',18)\nexcept SystemExit: pass\nif t.cb('Pingo').get('hitPointsCurrent'): t('MESTRE','PCombatService/AdjustCombatantHitPoints',encounterId=e,combatantId=t.id('Pingo'),hitPoints=0)\nprint([(x.get('kind'),x.get('reactorLabel'),x.get('status')) for x in t.enc().get('reactionWindows',[])], [x for x in order(t) if x[0]=='Pingo'])");
  await w(r, 1500); await D(r, 'question', 900); await L.shot(r, 'a11-rocha-horse-dead'); const s = await L.text(r, 'body'); console.log((s.match(/.{0,120}(montaria|em pé|Pingo caiu).{0,200}/gi) || ['no question']).slice(0, 3)); await btns(r); const ms = await L.text(m, 'body'); console.log('M:', (ms.match(/.{0,100}(em pé|desmont|cair da).{0,160}/gi) || ['nothing']).slice(0, 2)); await L.shot(m, 'a11-m-horse-dead');
});
