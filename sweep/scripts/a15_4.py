from base import *
aw=lambda **k: M('AwardXP',campaignId=C,mode='XP_AWARD_MODE_MANUAL',idempotencyKey=key(),**k)
s=lambda r: short(r,300) if err(r) else (r['award'].get('totalXp'),[(x['characterName'],x.get('xp')) for x in r['award']['shares']])
print(s(aw(reason='Arco da mina',amount=19000,characterIds=[ids[w] for w in ('art1','art2','druida','bruxo','maga')])))
def opts(w,k): 
    r=P[w]('GetLevelUpOptions',campaignId=C,characterId=ids[w],classKey=k); return r if err(r) else r['options']
def up(w,k,who=None,**ch):
    x=G(w,w); r=P[who or w]('LevelUpCharacter',campaignId=C,characterId=ids[w],revision=x['revision'],choices={'classKey':k,**ch}); return short(r,700) if err(r) else short(brief(r['character']),260)
AV={'method':'LEVEL_UP_HIT_POINTS_METHOD_AVERAGE'}
eng='class:engenhoqueiro@mesa'
print('at 0 HP',V('art2','art2').get('hitPointsCurrent'), {k:v for k,v in V('mestre','art2').items() if 'eath' in k or 'tate' in k or 'onsc' in k})
print('Latão 4 (0 PV)',up('art2',eng,hitPoints=AV,abilityIncrease={'intelligence':2})); print({k:v for k,v in V('mestre','art2').items() if k!='spellSlots'})
print('warlock opts',short({k:v for k,v in opts('bruxo','class:warlock').items() if k not in('classChoices','newFeatures')},900))
r=P['bruxo']('RollLevelUpHitPoints',campaignId=C,characterId=ids['bruxo'],classKey='class:warlock',idempotencyKey=key()); print('roll',short(r,200)); r=P['bruxo']('RollLevelUpHitPoints',campaignId=C,characterId=ids['bruxo'],classKey='class:warlock',idempotencyKey=key()); print('roll again, new key',short(r,200))
print('roll then average',up('bruxo','class:warlock',hitPoints=AV,abilityIncrease={'charisma':2},cantripKeys=['spell:minor-illusion'],knownSpellKeys=['spell:misty-step']))
