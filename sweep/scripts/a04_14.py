from fight import *
evidence('A04-run-twice')
f=F('a'); M,J=f.M,f.J; m1=f.st['m1']
say('mage slots before end', [s.get('slots') for s in M('GetTurnOptions',quiet=True,encounterId=M.enc,combatantId=f.id('Mago')).get('spells',[]) if s['spell']['key']=='spell:fireball'])
say(R(M.e('EndEncounter')))
bat=M.k('CreateMapPoint',mapId=m1,kind='MAP_POINT_KIND_BATTLE',name='Corredor do ogro',description='O ogro guarda a passagem',xBp=bp(5,20),yBp=bp(3,14))['point']['id']; f.st['bat']=bat; save(f.st,'a')
enc=dict(monsters=[dict(creatureKey='monster:ogre',count=1),dict(creatureKey='monster:goblin',count=2,name='Batedor')],hitPoints='MONSTER_HIT_POINTS_AVERAGE',hidden=True)
say(R(M.t('SaveBattleEncounter',_k=False,mapPointId=bat,encounter=enc)))
say('## S16 the master edits it while they play: two more goblins'); enc['monsters'][1]['count']=4; say(R(M.t('SaveBattleEncounter',_k=False,mapPointId=bat,encounter=enc)))
say('J1 live',str(J[0]('GetLiveSession'))[:300]); say('J1 points',[p['name'] for p in J[0]('GetMap',quiet=True,mapId=m1).get('points',[])])
say(M('GetBattleEncounter',mapPointId=bat).get('encounter'))
