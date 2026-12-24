from base import *
AV={'method':'LEVEL_UP_HIT_POINTS_METHOD_AVERAGE'}; W='class:warlock'
for n in (1,2): print('roll',short(P['bruxo']('RollLevelUpHitPoints',campaignId=C,characterId=ids['bruxo'],classKey=W,idempotencyKey=key()),200))
x=G('bruxo','bruxo'); f=x['sheet']['full']
r=P['bruxo']('LevelUpCharacter',campaignId=C,characterId=ids['bruxo'],revision=x['revision'],choices={'classKey':W,'hitPoints':AV,'abilityIncrease':{'charisma':2},'cantripKeys':['spell:mage-hand'],'knownSpellKeys':['spell:darkness']}); print(short(r,300) if err(r) else brief(r['character'])['hp'])
print('master reads',short([ (l['characterName'],l['choices'].get('hitPoints')) for l in M('ListLevelUps',campaignId=C,characterId=ids['bruxo'])['levelUps']]))
