from show import *
evidence('A04-split-party')
ps,st=table('a'); M,J=ps[0],ps[1:]; m1,m2=st['m1'],st['m2']
R=lambda x:{k:x[k] for k in x if k in('ERR','code','msg','details')} or 'ok'
say('## S8 half goes down: Rocha and Pavio to Andar 2')
say(M.t('PutPartyOnMap',_k=False,mapId=m2,characterIds=st['pcs'][3:],formation='MAP_FORMATION_LINE',xBp=bp(14,20),yBp=bp(5,14)))
for m in (m1,m2): say(m==m1 and 'Andar 1' or 'Andar 2',[t['name'] for t in M('GetMap',mapId=m).get('tokens',[])])
for i in (0,3): say(J[i].name,[(m['name'],m.get('current')) for m in J[i]('ListMaps').get('maps',[])],J[i].t('GetMap',_k=False,mapId=m2).get('msg','reads Andar 2'))
say('reveal Andar 2',R(M.t('SetMapRevealed',_k=False,mapId=m2,revealed=True)))
for i in (0,3): 
    g=J[i].t('GetMap',_k=False,mapId=m2); say(J[i].name,'Andar 2:',[t['name'] for t in g.get('tokens',[])],g.get('msg')); v=J[i].t('GetMapVision',_k=False,mapId=m2); say({k:str(x)[:120] for k,x in v.items()})
    g=J[i].t('GetMap',_k=False,mapId=m1); say(J[i].name,'Andar 1:',[t['name'] for t in g.get('tokens',[])])
    say(J[i].name,'live current',J[i]('GetLiveSession').get('currentMapId')==m1)
say('## a fight upstairs only with 3, while the others are below')
r=M.t('StartEncounter',name='Luta de cima',mode='ENCOUNTER_MODE_GRID',participants=[dict(characterId=c) for c in st['pcs'][:3]],monsters=[dict(creatureKey='monster:goblin',count=2,hidden=False)]); st['enc']=M.enc=r['encounter']['id']; 
for p in J: p.enc=M.enc
say('Rocha below reads',str(J[3].t('GetEncounter',encounterId=M.enc,_k=False))[:400])
say('second fight below',R(M.t('StartEncounter',name='Luta de baixo',mapPointId=None,mode='ENCOUNTER_MODE_THEATRE',participants=[dict(characterId=c) for c in st['pcs'][3:]],monsters=[dict(creatureKey='monster:skeleton',count=1)])))
say('move Rocha below by J4 while the fight runs',R(J[3].t('MoveMapTokens',_k=False,mapId=m2,characterIds=[st['pcs'][3]],xBp=bp(16,20),yBp=bp(6,14))))
say('master moves Rocha below while the fight runs',R(M.t('MoveMapTokens',_k=False,mapId=m2,characterIds=[st['pcs'][3]],xBp=bp(16,20),yBp=bp(6,14))))
say('join the running fight from another floor'); say(R(M.t('AddCombatants',encounterId=M.enc,participants=[dict(characterId=st['pcs'][3])]))); short(M.en(),'M')
save(st,'a')
