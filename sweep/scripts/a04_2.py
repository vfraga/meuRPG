from party import *
evidence('A04-own-monster-treasure')
ps,st=table('a'); M,J=ps[0],ps[1:]; m1=st.setdefault('m1',[m['id'] for m in M('ListMaps')['maps'] if m['name']=='Andar 1'][-1]); st['m2']=[m['id'] for m in M('ListMaps')['maps'] if m['name']=='Andar 2'][-1]
pts=M('GetMap',mapId=m1)['points']; bat=st['bat']=[p['id'] for p in pts if p['kind'].endswith('BATTLE')][-1]
st['npc']=[c for c in M('ListCharacters',quiet=True)['characters'] if c['name']=='Dona Ismália'][-1]['id']
say('## S4 a beast of my own')
b=M.t('CreateTableEntry',tableCreature=dict(namePt='Zorvak das Cinzas',baseKey='monster:wyvern',hitPoints=80,armorClass=15,speeds=dict(flyFt=60,walkFt=20),attacks=[dict(namePt='Mordida de brasa',melee=True,reachFt=10,diceCount=2,diceSides=6,damageBonus='4',damageType='fire',toHit='7')],textActions=[dict(namePt='Sopro de cinzas (Recarga 5–6)',textPt='Cone de 9 m, teste de Destreza CD 14, 6d6 fogo.')]))
say(b); k=st['beast']=b.get('entry',{}).get('key')
say('in a saved encounter:',M.t('SaveBattleEncounter',_k=False,mapPointId=bat,encounter=dict(monsters=[dict(creatureKey=k,count=1)])))
say('evaluate:',M.t('EvaluateEncounter',_k=False,entries=[dict(creatureKey=k,count=1)]))
say('ListCreatures finds it:',[c['key'] for c in M('ListCreatures',query='Zorvak').get('creatures',[])])
say('as NPC:',M.t('CreateNpcFromCreature',creatureKey=k,name='Zorvak',kind='CHARACTER_KIND_MINION'))
say('named NPC in an encounter:',M.t('SaveBattleEncounter',_k=False,mapPointId=bat,encounter=dict(monsters=[dict(creatureKey=st['npc'],count=1)])))
say('## trap')
trap=M.t('CreateMapPoint',mapId=m1,kind='MAP_POINT_KIND_TRAP',name='Fosso falso',description='O piso cede.',xBp=bp(10,20),yBp=bp(9,14),trap=dict(noticeDc=15,findDc=15,areaSize=2,trigger='TRAP_TRIGGER_ENTER',effect=dict(targets='TRAP_TARGETS_AREA',save=dict(ability='ABILITY_DEXTERITY',dc=15,appliesTo='TRAP_SAVE_APPLIES_CAUGHT',onFail=dict(damage=[dict(dice='2d6',damageTypeKey='damage-type:bludgeoning')]),onPass='TRAP_PASS_OUTCOME_NONE'))))
say(trap); st['trap']=trap.get('point',{}).get('id')
say('player points:',[p.get('name') for p in J[0]('GetMap',mapId=m1).get('points',[])])
say('## S11 treasure')
T=M.t('GenerateTreasure',_k=False,mode='TREASURE_MODE_HOARD',partyLevel=4); say(T); t=T['treasure']
P0=M.t('PlaceTreasure',mapId=m1,mode=t['mode'],partyLevel=t['partyLevel'],seed=t['seed'],column=3,row=2,contentVersion=t['contentVersion']); say(P0); st['hoard']=P0.get('point',{}).get('id')
save(st,'a')
