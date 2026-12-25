const { T, L, go, py, w, top, D, tab, btns, click } = require('./bt.js');
const P = "from at import *\nt=open_tab('a11-27-pack-leaves.txt'); C=t.T['ch']\n";
py(P + "t.heal_all(); t('MESTRE','HCharacterService/TakeLongRest',characterId=C['Folha']); t.fight([('ogre',1)],chars=['Folha','Rocha'],inits=dict(Folha=20,Rocha=2)); t.until('Folha'); t.put('Folha',5,6); print('wolves', err(t('Folha','PCombatService/CastSpell',encounterId=t.e,casterId=t.id('Folha'),spellKey='spell:conjure-animals',slot=dict(level=3),rollInApp=True,summon=dict(option=2,creatureKeys=['monster:wolf']*4))) or 'ok'); t.until('Ogro')");
go(['Folha', 'Rocha', 'MESTRE'], async ({ Folha: f, Rocha: o, MESTRE: m }) => {
  py(P + "t.put('Ogro',7,6); t.hit('Ogro','Folha','basic:0',18,20)"); await w(f, 1500); let s = await L.text(f, 'body'); console.log('Folha is asked:', (s.match(/.{0,150}oncentração.{0,250}/g) || ['nothing']).slice(0, 2)); await L.shot(f, 'a11-folha-conc-ask', true);
  py(P + "t.conc(1); print([x[0] for x in order(t)])"); await w(f, 1200);
  for (const [n, p] of [['Folha', f], ['Rocha', o], ['M', m]]) { const x = await L.text(p, 'body'); console.log(n, (x.match(/.{0,160}(perdeu|sumi|foram embora|perde a).{0,160}/gi) || ['nothing']).slice(0, 3)); }
  await L.shot(f, 'a11-folha-pack-gone', true); await L.shot(o, 'a11-rocha-pack-gone', true);
});
