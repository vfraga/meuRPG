from base import *
aw=lambda mode='XP_AWARD_MODE_MANUAL',**k: M('AwardXP',campaignId=C,mode=mode,idempotencyKey=k.pop('k',None) or key(),**k)
xp=lambda: {x['name']:(x.get('experiencePoints',0),x['level'],x.get('canLevelUp')) for x in M('GetCampaignExperience',campaignId=C)['characters']}
s=lambda r: short(r,350) if err(r) else (r['award'].get('totalXp'),[(x['characterName'],x.get('xp')) for x in r['award']['shares']])
print(xp())
allp=[ids[w] for w in ('art1','art2','druida','bruxo','maga')]
print('S2 four of five, 350',s(aw(reason='Armadilha vencida',amount=350,characterIds=allp[:4])))
k=key(); print('S1 same key twice',s(aw(reason='Bônus de cena',amount=50,characterIds=[ids['bruxo']],k=k)),s(aw(reason='Bônus de cena',amount=50,characterIds=[ids['bruxo']],k=k))); print(xp())
print('zero too many',s(aw(reason='Dragão adormecido',amount=13500,characterIds=allp))); print(xp())
print('player awards',s(P['maga']('AwardXP',campaignId=C,mode='XP_AWARD_MODE_MANUAL',reason='x',amount=9,characterIds=[ids['maga']],idempotencyKey=key())))
o=P['maga']('GetLevelUpOptions',campaignId=C,characterId=ids['maga'],classKey='class:wizard'); print(short(o,2500))
