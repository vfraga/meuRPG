from party import *
evidence('A04-prep-2')
ps,st=table('a'); M,J=ps[0],ps[1:]
maps=M('ListMaps',quiet=True)['maps']; st['m1']=[m['id'] for m in maps if m['name']=='Andar 1'][-1]; st['m2']=[m['id'] for m in maps if m['name']=='Andar 2'][-1]
pts=M('GetMap',quiet=True,mapId=st['m1'])['points']; bat=st['bat']=[p['id'] for p in pts if p['kind'].endswith('BATTLE')][-1]
C='monster:'
enc=dict(monsters=[dict(creatureKey=C+'ogre',count=1),dict(creatureKey=C+'goblin',count=4,hidden=True)],hitPoints='MONSTER_HIT_POINTS_ROLLED')
r=M.t('SaveBattleEncounter',_k=False,mapPointId=bat,encounter=enc); say(r)
say('player reads it:',J[0].t('GetBattleEncounter',_k=False,mapPointId=bat),J[0].t('ListBattleEncounters',_k=False))
say('## S3 custom captain')
npc=M.k('CreateNpcFromCreature',creatureKey=C+'bandit-captain',name='Dona Ismália',kind='CHARACTER_KIND_STORY')['character']; st['npc']=npc['id']
say(npc)
say('player reads npc',J[0].t('GetCharacter',_k=False,characterId=npc['id']))
s=npc['sheet']['basic']; s['hitPointsMax']=90; s['armorClass']=17; s['attacks']=s['attacks'][:1]+[dict(name='Alabarda de gelo',attackBonus=7,damageDiceCount=2,damageDiceSides=8,damageBonus=4,damageType=s['attacks'][0]['damageType'],rangeFt=10)]
r=M.t('UpdateCharacter',_k=False,characterId=npc['id'],revision=npc.get('revision',0),name='Dona Ismália',sheet=dict(basic=s)); say(r)
say('## S5 innkeeper'); 
say('## S4 own beast: a table entry')
say(M('GetEffectMenu',quiet=True).keys())
trap=M.t('CreateMapPoint',mapId=st['m1'],kind='MAP_POINT_KIND_TRAP',name='Fosso falso',description='O piso cede.',xBp=bp(10,20),yBp=bp(9,14),trap=dict(noticeDc=15,findDc=15,areaSize=2,trigger='TRAP_TRIGGER_ENTER',effect=dict(targets='TRAP_TARGETS_AREA',save=dict(ability='ABILITY_DEXTERITY',dc=15,appliesTo='TRAP_SAVE_APPLIES_CAUGHT',onFail=dict(damage=[dict(dice='2d6',damageTypeKey='damage-type:bludgeoning')]),onPass='TRAP_PASS_OUTCOME_NONE'))))
say(trap); st['trap']=trap.get('point',{}).get('id')
save(st,'a')
