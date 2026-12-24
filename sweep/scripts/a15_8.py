from base import *
import json
A=[ids[w] for w in ('art1','art2','druida','bruxo','maga')]
M('StartGameSession',campaignId=C,idempotencyKey=key())
from fight import makemap
m=makemap(); st['camps'][TAG]['map']=m; mp.save(st)
print('party',short(M('GetTreasureParty',campaignId=C),500))
g=M('GenerateTreasure',campaignId=C,mode='TREASURE_MODE_HOARD'); print('gen',short(g,1800))
p=M('PlaceTreasure',campaignId=C,mapId=m,mode='TREASURE_MODE_HOARD',partyLevel=3,column=5,row=5,name='Baú do capataz',idempotencyKey=key(),**({'seed':g['treasure']['seed']} if not err(g) and 'seed' in g.get('treasure',{}) else {}),contentVersion=(g.get('contentVersion') or g.get('treasure',{}).get('contentVersion','')) if not err(g) else ''); print('place',short(p,1500))
