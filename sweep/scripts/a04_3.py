from party import *
evidence('A04-start-own-monster')
ps,st=table('a'); M,J=ps[0],ps[1:]; m1=st['m1']; bat=st['bat']
b=M.t('CreateTableEntry',tableCreature=dict(namePt='Zorvak das Cinzas',baseKey='monster:wyvern',hitPoints=80,armorClass=15,speeds=dict(flyFt=60,walkFt=20),attacks=[dict(namePt='Mordida de brasa',melee=True,reachFt=10,diceCount=2,diceSides=6,damageBonus='4',damageType='damage-type:fire',toHit='7')],textActions=[dict(namePt='Sopro de cinzas (Recarga 5–6)',textPt='Cone de 9 m, teste de Destreza CD 14, 6d6 fogo.')]))
say(b); k=st['beast']=b.get('entry',{}).get('key')
say('in a saved encounter:',M.t('SaveBattleEncounter',_k=False,mapPointId=bat,encounter=dict(monsters=[dict(creatureKey=k,count=1)])))
say('as NPC:',M.t('CreateNpcFromCreature',creatureKey=k,name='Zorvak',kind='CHARACTER_KIND_MINION'))
say('ListCreatures finds it:',[c['key'] for c in M('ListCreatures',query='Zorvak').get('creatures',[])])
say('## tokens and session')
for i,c in enumerate(st['pcs']): place(M,m1,c,9+i%2,10+i//2,show=False)
s=M.t('StartGameSession'); say(s); say(M.t('SetCurrentMap',_k=False,mapId=m1))
say('player map now:',J[0]('GetMap',mapId=m1))
r=M.t('StartEncounter',name='Covil do ogro',mapPointId=bat,mode='ENCOUNTER_MODE_GRID',participants=[dict(characterId=c) for c in st['pcs']]+[dict(characterId=st['npc'])],monsters=[dict(creatureKey='monster:ogre',count=1,hidden=False),dict(creatureKey='monster:goblin',count=4,hidden=True),dict(creatureKey=k,count=1,hidden=True)],monsterHitPoints='MONSTER_HIT_POINTS_AVERAGE')
say(r); st['enc']=r.get('encounter',{}).get('id'); save(st,'a')
