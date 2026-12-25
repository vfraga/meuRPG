"""A08 batch 34: the quasit's claw on the smith: the save fails; is the 2d4 of poison asked?"""
from a08_33 import *
if __name__=='__main__':
    open_log('A08-34-quasit-venom'); f=F2(); 
    for h in f.e().get('hitRiders',[]): y=f.do(M,'UseHitRider',riderId=h['id'],choice='HIT_RIDER_CHOICE_APPLY',_quiet=True); log(str(y)[:300] if isinstance(y,Err) else str({k:v for k,v in y.items() if k!='encounter'})[:900])
    log('   windows',str([(w['kind'],w['status'],w.get('reactorLabel')) for w in f.e().get('reactionWindows',[])])[:300],'Nilo',conds(f,'Nilo'),f.c('Nilo')['hitPointsCurrent'],'pending',[(p['status'][15:],p.get('diceCount'),p.get('diceSides'),p.get('damageTypePt')) for p in f.pend('Quasit')]); f.tail(2,M)
