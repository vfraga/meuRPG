from fight import *
evidence('A14-chain-a')
f=F('b'); M,J=f.M,f.J; st=f.st
m=st['m1']=makemap(M,'Ponte velha',cols=20,rows=14); say(R(M.t('StartGameSession'))); say(R(M.t('SetCurrentMap',_k=False,mapId=m)))
for i,(c,r) in enumerate([(10,9),(9,9),(11,10),(10,8),(9,8)]): place(M,m,st['pcs'][i],c,r)
say(R(M.t('UpdateSessionSettings',_k=False))) if 0 else None
save(st,'b')
f.start('Ponte velha',[dict(creatureKey='monster:ogre',count=1,hidden=False),dict(creatureKey='monster:goblin',count=2,hidden=False),dict(creatureKey='monster:skeleton',count=1,hidden=True)])
f.begin([],Ogro=(10,6),Goblin_1=(8,8),Goblin_2=(8,10),Esqueleto=(12,8)); f.three(0,1)
