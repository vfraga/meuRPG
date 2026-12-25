const { T, L, go, py, w, top, D, tab, btns, click } = require('./bt.js');
const P = "from at import *\nt=open_tab('a11-19-phones.txt'); C=t.T['ch']\n";
py(P + `for x in t.enc().get('reactionWindows',[]): t('MESTRE','PCombatService/AnswerReaction',encounterId=t.e,windowId=x['id'],answer='REACTION_CHOICE_PASS')
t.heal_all(); print('owl', err(t('Pensa','PPlayService/CastSummon',characterId=C['Pensa'],spellKey='spell:find-familiar',ritual=True,summon=dict(option=0,creatureKeys=['monster:owl'],names=['Coruja']))) or 'ok')
t.fight([('ogre',1)],chars=['Lia','Pensa','Rocha'],inits=dict(Lia=20,Pensa=3,Rocha=2)); t.until('Lia'); t.put('Ogro',8,6); t.put('Rocha',7,6); t.put('Lia',5,6)`);
go(['Lia', 'Rocha', 'Pensa'], async ({ Lia: l, Rocha: o, Pensa: p }) => {
  await tab(l, /^Druida/); await w(l); await btns(l); await click(l, /Transformar|Forma Selvagem/); await w(l, 900); await D(l, 'forms', 1200); await L.shot(l, 'a11-lia-forms');
  const pane = l.locator('.cdk-overlay-pane').last(); await pane.getByText('Lobo', { exact: true }).first().click({ timeout: 4000 }).catch(e => console.log('no Lobo', String(e).slice(0, 80))); await w(l); await D(l, 'picked', 500); const b = pane.getByRole('button', { name: /Transformar|Assumir|Virar/ }); if (await b.count()) await b.last().click(); await w(l, 1200); await top(l, 520); await L.shot(l, 'a11-lia-wolf', true); await top(o, 420);
  py(P + "t.until('Coruja'); print('cur', t.cur())"); await w(p, 1800); await top(p, 900); await btns(p); await L.shot(p, 'a11-pensa-owl', true);
});
