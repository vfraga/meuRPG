from a09 import *
from pk import T0
import sys
t=T0(open('/tmp/o/last.c').read().strip()); t.nxt('Goblin 1'); 
r=t.atk('Goblin 1','basic:1','Musgo',17,t.M); d=pds(t); print(r['roll']['outcome'])
for x in d: print(r_(t.try_(t.M,'RollDamage',pendingDamageId=x['id'],typedSum=6),200)); print(r_(t.try_(t.M,'ApplyPendingDamage',pendingDamageId=x['id']),200))
wins(t)
