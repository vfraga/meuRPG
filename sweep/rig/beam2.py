from a09 import *
from pk import T0
t=T0(open('/tmp/o/last.c').read().strip()); print(r_(t.tcast('Musgo','moonbeam',2,origin={'col':12,'row':9}),150)); t.nxt('Goblin 1'); r=t.atk('Goblin 1','basic:1','Musgo',17,t.M)
for x in pds(t): t.try_(t.M,'RollDamage',pendingDamageId=x['id'],typedSum=6); t.try_(t.M,'ApplyPendingDamage',pendingDamageId=x['id'])
print([r_(t.ans(w,d20Face=2,p=t.P['Musgo']),200) for w in t.wins()]); print('zones',len(t.enc().get('zones',[])))
