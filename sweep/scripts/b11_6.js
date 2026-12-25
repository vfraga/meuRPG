const { T, L, go, py, w, top, D, btns, click } = require('./bt.js');
go(['Rocha', 'MESTRE'], async ({ Rocha: r, MESTRE: m }) => {
  await w(r, 5000); const s = await L.text(r, 'body'); console.log('question on the phone:', (s.match(/.{0,80}(Desmont|em pé|caiu ou morreu|sua montaria).{0,200}/g) || ['none']).slice(0, 3)); console.log(s.slice(0, 500));
  py("from at import *\nt=open_tab('a11-17-horse-again.txt')\nfor who in ('Rocha','MESTRE'): print(who, json.dumps([{k:v for k,v in x.items() if k in ('kind','status','forYou','answerNow','options','canUse','reactorId','unanswered')} for x in t.enc(who).get('reactionWindows',[])]), json.dumps(t.enc(who).get('reactionWait')))");
  await click(r, /swords Ações|Ações/); await w(r); await D(r, 'acoes', 700); await L.shot(r, 'a11-rocha-horse-dead2');
});
