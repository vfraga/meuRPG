from party import *
from fight import *
evidence('A07-setup')
ps,st=make('Estrada do Moinho','c'); M=ps[0]
m=st['m1']=makemap(M,'Moinho',cols=24,rows=16,walls=[(c,5) for c in range(24) if c not in(6,7,15)])
say(R(M.t('StartGameSession'))); say(R(M.t('SetCurrentMap',_k=False,mapId=m)))
for i,(c,r) in enumerate([(11,11),(10,12),(12,11),(11,10),(12,12)]): place(M,m,st['pcs'][i],c,r,24,16,True)
st['bat']=M.k('CreateMapPoint',mapId=m,kind='MAP_POINT_KIND_BATTLE',name='O moinho',description='',xBp=bp(11,24),yBp=bp(3,16))['point']['id']; save(st,'c'); say(st['camp'])
