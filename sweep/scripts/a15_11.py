from base import *
AV={'method':'LEVEL_UP_HIT_POINTS_METHOD_AVERAGE'}
x=G('druida','druida'); r=P['druida']('LevelUpCharacter',campaignId=C,characterId=ids['druida'],revision=x['revision'],choices={'classKey':'class:druid','hitPoints':AV,'abilityIncrease':{'constitution':1,'wisdom':1},'cantripKeys':['spell:guidance'],'preparedSpellKeys':['spell:barkskin']})
print(short(r,300) if err(r) else (brief(r['character'])['hp'],brief(r['character'])['ab'],derived(r['character']).get('preparedSpellsCounted'),[s.get('preparedMax') for s in derived(r['character']).get('spellcasting',[])]))
