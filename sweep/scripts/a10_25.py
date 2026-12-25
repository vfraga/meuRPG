"""A10 extra batch 25: a poisoned character in a running fight, left open for the screens."""
from a10_14 import *
if __name__=='__main__':
    end_any(); rest('LONG',_quiet=True); f=Fight([R,D],[('monster:pseudodragon',1)],order=['Runa','Sálvia'],name='Veneno'); O='Pseudodragão'
    for n in range(9):
        f.to(O); f.hp('Sálvia',24); f.attack(M,O,'Sálvia','basic:1',19,confirmedRules=['MASTER_RULE_REACH'],_quiet=True); f.settle(); P=f.pend(O); f.dmg(M,P[0]['id'],typedSum=2,_quiet=True); f.do(M,'ApplyPendingDamage',pendingDamageId=P[0]['id'],_quiet=True); f.do(M,'UseHitRider',riderId=f.e()['hitRiders'][0]['id'],choice='HIT_RIDER_CHOICE_APPLY',_quiet=True); f.settle()
        if f.c('Sálvia').get('conditions'): break
        f.end(M)
    print(f.c('Sálvia').get('conditions'))
