from party import *
evidence('A04-prep-1')
ps,st=table('a'); M,J=ps[0],ps[1:]
say('## S9/S10 a floor with a wall, secret door, trap, chest')
walls=[(c,6) for c in range(20) if c!=10]
m1=makemap(M,'Andar 1',walls=walls); m2=makemap(M,'Andar 2',reveal=False)
st.update(m1=m1,m2=m2)
M('PaintMapCells',mapId=m1,layer='MAP_LAYER_DOORS',value=1,squares=[dict(col=10,row=6)])
for v in (3,4,5): say('door value',v,M.t('PaintMapCells',_k=False,mapId=m1,layer='MAP_LAYER_DOORS',value=v,squares=[dict(col=3,row=6)]))
pit=M.k('CreateMapPoint',mapId=m1,kind='MAP_POINT_KIND_TRAP',name='Fosso falso',description='O piso cede.',xBp=bp(10,20),yBp=bp(9,14),trap=dict(noticeDc=15,findDc=15,areaSize=2,trigger='TRAP_TRIGGER_ENTER',effect=dict(damage=[],targets='TRAP_TARGETS_AREA',save=dict(ability='ABILITY_DEXTERITY',dc=15,appliesTo='TRAP_SAVE_APPLIES_DAMAGE',onFail=dict(damage=[dict(dice='2d6',damageTypeKey='damage-type:bludgeoning')])))))if 0 else None
chest=M.k('CreateMapPoint',mapId=m1,kind='MAP_POINT_KIND_TREASURE',name='Baú trancado',description='120 po e uma poção; CD 15 para abrir',xBp=bp(4,20),yBp=bp(2,14),treasureValuePo=120)
say('player map with hidden chest:',[p.get('name') for p in J[0]('GetMap',mapId=m1)['map'].get('points',[])])
say('## S1/S2 encounter prepared')
bat=M.k('CreateMapPoint',mapId=m1,kind='MAP_POINT_KIND_BATTLE',name='Covil do ogro',description='Ogro com amigos',xBp=bp(5,20),yBp=bp(3,14))['point']['id']; st['bat']=bat
enc=dict(monsters=[dict(creatureKey='creature:ogre',count=1),dict(creatureKey='creature:goblin',count=4,hidden=True)],hitPoints='MONSTER_HIT_POINTS_ROLLED')
r=M.t('SaveBattleEncounter',_k=False,mapPointId=bat,encounter=enc); say(r)
say('player reads it:',J[0].t('GetBattleEncounter',_k=False,mapPointId=bat),J[0].t('ListBattleEncounters',_k=False))
say(M.t('EvaluateEncounter',_k=False,entries=enc['monsters']))
say('## S3 custom captain')
npc=M.k('CreateNpcFromCreature',creatureKey='creature:bandit-captain',name='Dona Ismália',kind='CHARACTER_KIND_BOSS')['character']; st['npc']=npc['id']
say(npc)
save(st,'a')
