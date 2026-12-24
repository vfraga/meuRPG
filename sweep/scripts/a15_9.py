from base import *
from concurrent.futures import ThreadPoolExecutor as T
A=[ids[w] for w in ('art1','art2','druida','bruxo','maga')]; m=st['camps'][TAG]['map']
pts=M('GetMap',campaignId=C,mapId=m); pt=[x for x in (pts.get('points') or pts['map'].get('points',[])) if 'capataz' in x['name']][0]; print({k:v for k,v in pt.items() if k not in('description',)})
pl=lambda w: [ (x['name'],x.get('treasureValuePo'),x.get('treasureFound'),x.get('foundAt')) for x in (lambda g:(g.get('points') or g.get('map',{}).get('points',[])))(P[w]('GetMap',campaignId=C,mapId=m))]
print('maga reads',pl('maga'))
mk=lambda ids_: M('MarkTreasureFound',campaignId=C,mapId=m,pointId=pt['id'],characterIds=ids_)
with T(2) as t: print('two at once',[short(x,400) for x in t.map(mk,[[A[0]],[A[1]]])])
print('third time',short(mk(A[:2]),250)); print('maga reads',pl('maga'))
tc=M('ListTreasuresToConvert',campaignId=C); print('to convert',short(tc,600))
xp=lambda: {x['name']:(x.get('experiencePoints',0),x.get('canLevelUp')) for x in M('GetCampaignExperience',campaignId=C)['characters']}
k=key(); aw=lambda k,**z: M('AwardXP',campaignId=C,mode='XP_AWARD_MODE_GOLD',reason='Voltar à cidade',characterIds=A,idempotencyKey=k,treasurePointIds=[pt['id']],**z)
r=aw(k,); print('town',short(r,300)); print('again other key',short(aw(key(),),300)); print(xp())
print('unmark after conversion',short(M('UnmarkTreasureFound',campaignId=C,mapId=m,pointId=pt['id']),250))
print('undo',short(M('UndoLastXPAward',campaignId=C,idempotencyKey=key(),expectedAwardId=M('ListXPAwards',campaignId=C)['awards'][0]['id']),100)); print(xp(),short(M('ListTreasuresToConvert',campaignId=C),200))
print('again',short(aw(key(),),100)); print(xp())
for w in ('art1','maga'): f=G(w,w)['sheet']['full']; print(w,'coins',f.get('coins'),'items',f.get('magicItems'))
