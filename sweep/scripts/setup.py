import mp, sys, artificer, copy
from lib import *
P=mp.people(); M=P['mestre']; st=mp.load()
mode=sys.argv[2] if len(sys.argv)>2 else 'XP_MODE_ENEMIES'; tag=sys.argv[1]
r=M('CreateCampaign',name='A Mina de '+tag,xpMode=mode,idempotencyKey=key())
if err(r): sys.exit(short(r))
C=r['campaign']['id']
for n in ['art1','art2','druida','bruxo','maga','tarde']:
    i=M('CreateInvite',campaignId=C,maxUses=1,expiresIn='3600s'); a=P[n]('AcceptInvite',token=i['token'])
    if err(a): print(n,short(a))
b=M('CreateTableEntry',campaignId=C,tableClass=artificer.cls(),idempotencyKey=key())
print('class',short(b,900) if err(b) else b['entry']['key']); ck=b['entry']['key']
s=M('CreateTableEntry',campaignId=C,tableSubclass=artificer.sub(ck),idempotencyKey=key())
print('sub',short(s,900) if err(s) else s['entry']['key']); sk=s['entry']['key']
st.setdefault('camps',{})[tag]={'id':C,'class':ck,'sub':sk,'chars':{}}; mp.save(st); print(C)
