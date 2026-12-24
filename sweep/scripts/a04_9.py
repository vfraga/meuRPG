from show import *
import threading,hashlib,zipfile
evidence('A04-dungeon-tabs-package')
ps,st=table('a'); M,J=ps[0],ps[1:]; m1,m2=st['m1'],st['m2']
R=lambda x:{k:x[k] for k in x if k in('ERR','code','msg','details')} or 'ok'
say('## S19 two tabs paint and edit at once')
M2=P('M-tab2','devidp-mesa-1'); M2.camp=M.camp; out=[]
def paint(p,c): out.append((p.name,R(p.t('PaintMapCells',_k=False,mapId=m2,layer='MAP_LAYER_WALL',value=1,squares=[dict(col=c,row=r) for r in range(14)]))))
T=[threading.Thread(target=paint,args=(p,c)) for p,c in ((M,2),(M2,4),(M,6),(M2,8),(M,10))]; [t.start() for t in T]; [t.join() for t in T]; say(out)
l=M('GetMapLayers',mapId=m2); say({k:(str(v)[:160]) for k,v in l.items()})
sc=[p for p in M('GetMap',mapId=m2)['points']][0]
def upd(p,**k): out.append((p.name,R(p.t('UpdateMapPoint',_k=False,mapId=m2,pointId=sc['id'],**k))))
T=[threading.Thread(target=upd,args=(M,),kwargs=dict(name='Taverna A')),threading.Thread(target=upd,args=(M2,),kwargs=dict(description='Texto novo da aba 2'))]; [t.start() for t in T]; [t.join() for t in T]
say(out[-2:],[(p['name'],p['description']) for p in M('GetMap',mapId=m2)['points']])
d1=M.t('UpdateCampaignDocument',_k=False,body='# Capítulo 1\nTexto da aba 1',expectedRevision=0); d2=M2.t('UpdateCampaignDocument',_k=False,body='# outro',expectedRevision=0); say('doc',R(d1),R(d2)); say(M('GetCampaignDocument'))
say('## dungeon')
g=M.t('CreateDungeonMap',name='Cripta gerada',options={}); say(g); did=g.get('map',{}).get('id'); st['dun']=did
rr=M('GetDungeonRooms',mapId=did); say(str(rr)[:900])
say('player lists maps',[m['name'] for m in J[0]('ListMaps').get('maps',[])])
say('## S15 package'); say(M.t('StartCampaignExport',_k=False))
for _ in range(60):
    x=M('GetCampaignExport',quiet=True)['export']
    if x['state'].endswith(('READY','DONE','FAILED','FINISHED')): break
    time.sleep(.5)
say(x); z=M.req('GET',x['downloadPath']); say('download',z.status_code,len(z.content)); open(STATE+'/pkg.zip','wb').write(z.content)
say('player downloads',J[0].req('GET',x['downloadPath']).status_code)
zz=zipfile.ZipFile(io.BytesIO(z.content)); say([ (i.filename,i.file_size) for i in zz.infolist()])
save(st,'a')
