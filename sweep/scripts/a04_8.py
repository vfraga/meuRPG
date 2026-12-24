from show import *
evidence('A04-treasure-scene')
ps,st=table('a'); M,J=ps[0],ps[1:]; m1,m2=st['m1'],st['m2']
R=lambda x:{k:x[k] for k in x if k in('ERR','code','msg','details')} or 'ok'
me=[p('GetMe',quiet=True) for p in ps]; uid=[ (x.get('user') or x)['id'] for x in me]
say('## end the fight in the middle so the evening goes on'); say(R(M.e('EndEncounter')))
say('## S12 hoard found'); h=st['hoard']
say(M.t('SetMapPointRevealed',_k=False,mapId=m1,pointId=h,revealed=True))
say('J1 sees',[ (p['name'],p.get('description'),p.get('treasureValuePo')) for p in J[0]('GetMap',mapId=m1).get('points',[])])
say(M.t('MarkTreasureFound',_k=False,mapId=m1,pointId=h,characterIds=st['pcs']))
say('J1 sees',[ (p['name'],p.get('description'),p.get('treasureValuePo')) for p in J[0]('GetMap',mapId=m1).get('points',[])])
c=J[0]('GetCharacter',characterId=st['pcs'][0])['character']; f=c['sheet']['full']; say('coins after found',f.get('coins'),f.get('magicItems'))
f['coins']={'gold':110}
say('J1 adds coins, in session',J[0].t('UpdateCharacter',_k=False,characterId=c['id'],revision=c['revision'],name=c['name'],sheet=c['sheet']).get('msg','ok'))
say('## S13/14 scene, clue, hooks')
sc=M.k('CreateMapPoint',mapId=m2,kind='MAP_POINT_KIND_SCENE',name='Taverna do Corvo',description='A taverneira limpa um copo.',hooks='GANCHO-SECRETO Qwyz: a taverneira serve ao culto',xBp=5000,yBp=5000)['point']; st['scene']=sc['id']
a=M.k('AddSceneAction',mapId=m2,pointId=sc['id'],key='skill:insight',name='Ler a taverneira',dc=13); say(a)
cl=M.k('AddSceneClue',mapId=m2,pointId=sc['id'],text='O anel dela tem o símbolo do culto.'); say(cl)
say(R(M.t('OpenScene',_k=False,pointId=sc['id'],audience=dict(userIds=uid[1:3]))))
aid=[x for x in cl.get('point',a.get('point',{})).get('sceneActions',[])] ; cid_=(cl.get('clue') or cl.get('point',{}).get('clues',[{}])[0])['id']
for p in (M,J[0],J[2]): say(p.name,p.t('GetOpenScene',_k=False))
g=M('GetOpenScene'); 
say(R(M.t('PutOnStage',_k=False,characterId=st['npc'],hidden=False))); say(J[0]('GetOpenScene')); 
say('clue to J1',R(M.t('RevealSceneClue',_k=False,clueId=cid_,characterIds=st['pcs'][:1])))
for i in (0,1,2): say(J[i].name,'notes',J[i]('ListNotes').get('notes',[]))
say('J3 out of scene rolls',J[2].t('RollSceneCheck',actionId=json.loads(json.dumps(a)).get('action',{}).get('id') or '00000000-0000-4000-8000-000000000000',rollInApp=True))
save(st,'a')
