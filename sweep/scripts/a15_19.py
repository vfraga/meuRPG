from base import *
AV={'method':'LEVEL_UP_HIT_POINTS_METHOD_AVERAGE'}
W='class:wizard'
def up(w,k,**ch):
    x=G(w,w); r=P[w]('LevelUpCharacter',campaignId=C,characterId=ids[w],revision=x['revision'],choices={'classKey':k,**ch}); return short(r,400) if err(r) else brief(r['character'])['hp']
print('adj',adj('maga',hitPointsCurrent=5,spellSlotsUsed=[{'level':1,'used':2}]))
print('wrong choices: +2 CHA, two poor spells',up('maga',W,hitPoints=AV,abilityIncrease={'charisma':2},cantripKeys=['spell:message'],knownSpellKeys=['spell:jump','spell:alarm'],preparedSpellKeys=['spell:web']))
s=lambda t: print(t,hp()['Sálvia'],{a['namePt']:a['score'] for a in derived(G('mestre','maga'))['abilities']})
s('level 4 wrong')
x=G('maga','maga'); f=copy.deepcopy(x['sheet']['full']); print('stored asi',f.get('extraAbilityBonuses'),f.get('knownSpellKeys')[-3:],f.get('hitPoints'))
r=P['maga']('UpdateCharacter',campaignId=C,characterId=ids['maga'],revision=x['revision'],name=x['name'],sheet={'full':f}); print('player corrects',short(r,200))
g=copy.deepcopy(f); b=dict(g['extraAbilityBonuses']); b.pop('charisma'); b['intelligence']=b.get('intelligence',0)+2; g['extraAbilityBonuses']=b; g['knownSpellKeys']=[k for k in g['knownSpellKeys'] if k!='spell:jump']+['spell:invisibility']
r=M('UpdateCharacter',campaignId=C,characterId=ids['maga'],revision=x['revision'],name=x['name'],sheet={'full':g}); print('master corrects',short(r,120)); s('corrected')
# back to level 3
x=G('mestre','maga'); g=copy.deepcopy(x['sheet']['full']); g['classes'][0]['level']=3; b=g['extraAbilityBonuses']; g['extraAbilityBonuses']={}
r=M('UpdateCharacter',campaignId=C,characterId=ids['maga'],revision=x['revision'],name=x['name'],sheet={'full':g}); print('master takes the level back',short(r,500) if err(r) else [i['message'] for i in derived(r['character']).get('issues',[])]); s('back at 3')
print({y['name']:(y['level'],y.get('canLevelUp')) for y in M('GetCampaignExperience',campaignId=C)['characters']})
print('level again', short(P['maga']('RollLevelUpHitPoints',campaignId=C,characterId=ids['maga'],classKey=W,idempotencyKey=key()),150))
