from fight import *
evidence('A14-by-hand')
f=F('b'); M,J=f.M,f.J; S,U,B,Ro,Pa=J
ue=lambda: M('ListCombatLog',quiet=True,encounterId=M.enc).get('undoableEventId') and 'undo offered' or 'NO undo'
say('### S5 HP and temporary HP'); 
say(R(f.vit('Breu',hitPointsCurrent=12)),R(f.vit('Breu',hitPointsTemporary=8)),f.hp('Breu')); say('5 temp over 8:',R(f.vit('Breu',hitPointsTemporary=5)),f.hp('Breu'),ue())
say('J3 own',[(v.get('hitPointsCurrent'),v.get('hitPointsTemporary')) for v in B('GetLiveSession',quiet=True)['vitals'] if v['name']=='Breu'],'J1 about Breu',[{k:x for k,x in v.items() if 'hit' in k} for v in S('GetLiveSession',quiet=True)['vitals'] if v['name']=='Breu'])
say('over the maximum:',R(f.vit('Breu',hitPointsCurrent=99)),f.hp('Breu')); f.vit('Breu',hitPointsCurrent=38,hitPointsTemporary=0)
say('### S6 frightened by hand'); x=M.e('SetCombatantConditions',combatantId=f.id('Sálvia'),conditions=dict(keys=['condition:frightened'])); say(R(x)); 
for p in (M,J[0],J[1]): c=next(c for c in p.en()['combatants'] if c['label']=='Sálvia'); say(p.name,c.get('conditionNamesPt'),c.get('conditionKeys'))
say(ue()); f.undo(); say(f.c('Sálvia').get('conditionNamesPt'))
say('### S9 hidden skeleton moves'); f.put('Esqueleto',13,9)
n=len(json.dumps(S('ListCombatLog',quiet=True,encounterId=M.enc))); say('J1 sees',[c['label'] for c in S.en()['combatants']]); log(S,M.enc,2)
say('### S20 master puts Sálvia elsewhere by hand (concentrating, near goblin)'); mv=f.c('Sálvia').get('movementLeftFt'); f.put('Sálvia',5,9); c=f.c('Sálvia'); say((c['col'],c['row']),mv,c.get('movementLeftFt'),c.get('concentrationSpellNamePt'),'offers',f.e().get('opportunityOffers')); log(U,M.enc,1); say(ue()); f.undo(); say(f.c('Sálvia')['col'])
say('### S22 reveal and hide again'); e=f.id('Esqueleto'); say(R(M.e('SetCombatantHidden',combatantId=e,hidden=False))); say('J1',[c['label'] for c in S.en()['combatants'] if c['label']=='Esqueleto'],ue()); say(R(M.e('SetCombatantHidden',combatantId=e,hidden=True))); say('J1',[c['label'] for c in S.en()['combatants'] if c['label']=='Esqueleto']); log(S,M.enc,3)
