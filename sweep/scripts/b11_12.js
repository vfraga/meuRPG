const { T, L, go, py, w, top, D, tab, btns, click } = require('./bt.js');
const P = "from at import *\nt=open_tab('a11-22-standard.txt'); C=t.T['ch']\n";
py(P + "t.heal_all(); t('MESTRE','PPlayService/LeaveWildShape',_q=True,characterId=C['Folha']); t.fight([('ogre',1)],chars=['Folha','Rocha'],inits=dict(Folha=20,Rocha=2)); t.until('Folha'); t.put('Folha',4,5); t.put('Ogro',12,8); r=t('Folha','PCombatService/CastSpell',encounterId=t.e,casterId=t.id('Folha'),spellKey='spell:conjure-animals',slot=dict(level=3),rollInApp=True,summon=dict(option=1,creatureKeys=['monster:dire-wolf','monster:dire-wolf'])); print('dire wolves', err(r) or 'ok'); print([x for x in order(t)]); t.end(); print(t.until(next(x[0] for x in order(t) if 'obo' in x[0])), t.cur())");
go(['Folha', 'MESTRE'], async ({ Folha: f, MESTRE: m }) => {
  await btns(f); await L.shot(f, 'a11-folha-dire-wolves', true); const s = await L.text(f, 'body'); console.log('standard actions on the phone:', s.match(/Disparada|Esquivar|Desengajar|Ajudar|Esconder/g));
  console.log('M', (await L.btns(m)).slice(0, 1100)); await L.shot(m, 'a11-m-dire-wolves', true);
});
