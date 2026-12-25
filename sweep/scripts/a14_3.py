from fight import *
evidence('A14-undo-round')
f=F('b'); M,J=f.M,f.J; S,U,B,Ro,Pa=J
def T(l): say('##',l,f.to(l))
say('### S4: a spell with concentration taken back')
T('Breu'); T('Sálvia'); f.put('Ogro',12,4); 
f.cast(S,'Sálvia','spell:web',2,origin=dict(col=13,row=5)); c=f.c('Sálvia'); say('conc',c.get('concentrationSpellNamePt'),'zones',len(f.e().get('zones',[])),'slots',[v.get('spellSlots') for v in M('GetLiveSession',quiet=True)['vitals'] if v['name']=='Sálvia'])
f.undo(S); f.undo(); c=f.c('Sálvia'); say('conc',c.get('concentrationSpellNamePt'),'A used',c.get('actionUsed'),'zones',len(f.e().get('zones',[])),'slots',[v.get('spellSlots') for v in M('GetLiveSession',quiet=True)['vitals'] if v['name']=='Sálvia']); log(J[1],M.enc,3)
f.cast(S,'Sálvia','spell:web',2,origin=dict(col=13,row=5)); say('conc',f.c('Sálvia').get('concentrationSpellNamePt'))
T('Ogro'); say('ogre labels',[x.get('textPt') for x in f.c('Ogro').get('effectLabels',[])],f.c('Ogro').get('conditionNamesPt'))
say('### S1/S3: Sálvia at 6 HP is dropped to 0 by the goblin, undone'); say(R(M.e('AdjustCombatantHitPoints',combatantId=f.id('Sálvia'),hitPoints=2)),f.hp('Sálvia')); say('windows',[w.get('kind') for w in f.e().get('reactionWindows',[])])
f.put('Goblin 1',11,8); T('Goblin 1')
for i in range(4):
    x=f.att('Goblin 1','basic:0','Sálvia',confirmedRules=['MASTER_RULE_ACTION_USED'] if 0 else [])
    if f.hp('Sálvia')['Sálvia'][0]==0 or 'ERR' in x: break
    f.undo()
def st_():
    c=f.c('Sálvia'); say('Sálvia',f.hp('Sálvia'),c.get('state'),c.get('conditionNamesPt'),'conc',c.get('concentrationSpellNamePt'),'zones',len(f.e().get('zones',[])),'ogre',f.c('Ogro').get('conditionNamesPt'),[x.get('textPt') for x in f.c('Ogro').get('effectLabels',[])])
st_(); f.undo(); st_(); f.undo(); st_(); log(M,M.enc,4); say('J2 log'); log(J[1],M.enc,4)
