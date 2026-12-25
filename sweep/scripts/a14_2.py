from fight import *
evidence('A14-chain-a-2')
f=F('b'); M,J=f.M,f.J; S,U,B,Ro,Pa=J
def T(l): say('##',l,f.to(l))
def cast(p,who,key,lv=None,targets=(),**kw):
    x=p.e('CastSpell',casterId=f.id(who),spellKey=key,**({'slot':dict(level=lv)} if lv else {}),targets=[dict(combatantId=f.id(t),**d) for t,d in targets],**({} if 'd20Face' in kw else {'rollInApp':True}),**kw)
    e=[z for z in f.last() if 'SPELL' in z['kind']]; say(who,'casts',key,R(x),json.dumps((e or [{}])[-1].get('spell'),ensure_ascii=False)[:700]); return x
T('Goblin 2'); f.att('Goblin 2','basic:0','Urze'); say(f.hp('Urze'))
T('Sálvia'); cast(S,'Sálvia','spell:magic-missile',1,[('Goblin 1',dict(darts=3))])
for d in [t for t in (f.last()[-1].get('spell') or {}).get('targets',[])]:
    p=(d.get('damage') or {}).get('id'); 
    if p: say('missile dmg',R(S.e('RollDamage',pendingDamageId=p,rollInApp=True)),R(M.e('ApplyPendingDamage',pendingDamageId=p)))
say(f.c('Goblin 1').get('state'),f.c('Goblin 1').get('hitPointsCurrent'))
T('Urze'); cast(U,'Urze','spell:faerie-fire',1,origin=dict(col=9,row=5)); say('conc',f.c('Urze').get('concentrationSpellNamePt'),[ (c['label'],[x.get('textPt') for x in c.get('effectLabels',[])]) for c in f.e()['combatants'] if c.get('effectLabels')])
T('Pavio'); say([a['attack']['key'] for a in Pa('GetTurnOptions',quiet=True,encounterId=M.enc,combatantId=f.id('Pavio'))['options']['attacks']])
T('Ogro'); f.att('Ogro','basic:0','Rocha'); say('ROCHA HIT (should have been Pavio)',f.hp('Rocha','Pavio'))
r=M.e('MoveCombatant',combatantId=f.id('Ogro'),col=12,row=5); say('ogre moves',R(r)); say(f.c('Ogro').get('col'),f.c('Ogro').get('row')); say('offers',[o.get('reactorId') for o in f.e().get('opportunityOffers',[])])
T('Breu'); say(f.cur()); o=[a['attack']['key'] for a in B('GetTurnOptions',quiet=True,encounterId=M.enc,combatantId=f.id('Breu'))['options']['attacks']]; say(o)
f.att('Breu',o[0],'Ogro',who=B); say('ogre',f.hp('Ogro'))
say('## now the master sees that the ogre hit the wrong one'); 
for i in range(6): 
    x=f.undo(); say(f.cur(),f.hp('Ogro','Rocha'),(f.c('Ogro')['col'],f.c('Ogro')['row']))
    if 'ERR' in x: break
f.three(0,1); log(M,M.enc,8)
