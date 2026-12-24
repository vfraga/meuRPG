from base import *
A=[ids[w] for w in ('art1','art2','druida','bruxo','maga')]
r=M('StartGameSession',campaignId=C,idempotencyKey=key()); print('start',short(r,150))
L=lambda: {x['name']:(x['level'],x.get('canLevelUp')) for x in M('GetCampaignExperience',campaignId=C)['characters']}
m1=M('AddMilestone',campaignId=C,text='Chegar ao fundo da mina',idempotencyKey=key()); m2=M('AddMilestone',campaignId=C,text='O guardião secreto do poço',idempotencyKey=key()); print(short(m1,300)); i1=m1.get('milestone',m1)['id']; i2=m2.get('milestone',m2)['id']
print('player reads',short(P['maga']('ListMilestones',campaignId=C),500))
k=key(); 
for n in (1,2): print('reach twice same key',short(M('MarkMilestoneReached',campaignId=C,milestoneId=i1,characterIds=A[:4],idempotencyKey=k),350))
print('reach again new key',short(M('MarkMilestoneReached',campaignId=C,milestoneId=i1,characterIds=A[:4],idempotencyKey=key()),350)); print(L())
print('give to maga',short(M('GiveMilestoneTo',campaignId=C,milestoneId=i1,characterIds=[A[4]],idempotencyKey=key()),200)); print(L())
print('second milestone before leveling',short(M('MarkMilestoneReached',campaignId=C,milestoneId=i2,characterIds=A,idempotencyKey=key()),200)); print(L())
AV={'method':'LEVEL_UP_HIT_POINTS_METHOD_AVERAGE'}; eng='class:engenhoqueiro@mesa'
for n in (1,2,3):
    x=G('art1','art1'); r=P['art1']('LevelUpCharacter',campaignId=C,characterId=ids['art1'],revision=x['revision'],choices={'classKey':eng,'hitPoints':AV,**({'abilityIncrease':{'intelligence':2}} if n==1 else {})}); print('Ferro level',n,short(r,250) if err(r) else brief(r['character'])['lvl'])
print(L()); print('undo last',short(M('UndoLastXPAward',campaignId=C,idempotencyKey=key(),expectedAwardId=M('ListXPAwards',campaignId=C)['awards'][0]['id']),250)); print(L())
print('XP refused',short(M('AwardXP',campaignId=C,mode='XP_AWARD_MODE_MANUAL',reason='x',amount=100,characterIds=A,idempotencyKey=key()),200))
print('player reads',short(P['maga']('ListMilestones',campaignId=C),500))
