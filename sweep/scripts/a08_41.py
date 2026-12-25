"""A08 batch 41: the master takes the once-a-turn dice out of the damage; the target's points; the next hit of the turn."""
from a08_40 import *
if __name__=='__main__':
    open_log('A08-41-dice-out'); f=F2(); p=f.pend('Nilo')[0]['id']; y=f.do(M,'RemoveDamagePart',pendingDamageId=p,partKey=GC,reason='não valia',_quiet=True); log('   out:',str(y)[:300] if isinstance(y,Err) else 'ok',f.c(G)['hitPointsCurrent'],[(q['status'][15:],[(z['labelPt'],z.get('available')) for z in q.get('parts',[])]) for q in f.pend('Nilo')])
    for q in f.pend('Nilo'):
        if q['status'].endswith('AWAITING_ROLL'): y=f.do(n,'RollDamage',pendingDamageId=q['id'],typedSum=4,_quiet=True); log('   typed again',str(y)[:200] if isinstance(y,Err) else y['pendingDamage'].get('amount'),f.c(G)['hitPointsCurrent'])
    hit(f,'Nilo',G,HX,2,show=False); hit(f,'Nilo',G,'equipment:handaxe',18,show=False); log('   the next hit',[(z['labelPt'],z.get('available'),z.get('reasonPt')) for q in f.pend('Nilo') for z in q.get('parts',[])]); f.tail(2,M)
