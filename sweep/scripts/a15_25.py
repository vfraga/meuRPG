from fight import *
e=enc()
if e: print('end',short(M('EndEncounter',campaignId=C,encounterId=e['id'],idempotencyKey=key()),60))
for k in ids:
    c=G('mestre',k); print(k,c['name'],c.get('level') or c['sheet'].get('full',{}).get('level'),hp().get(c['name']))
