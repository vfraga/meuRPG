"""A08 batch 43: the dice taken out by the master, again in a new fight; as a control the same turn with an undo instead."""
from a08_40 import *
if __name__=='__main__':
    open_log('A08-43-dice-out-again')
    for how in ('undo','take out'):
        end_any(); rest('LONG',_quiet=True); eq(N,'equipment:crossbow-light',False,n); f=Fight([N],[('monster:gargoyle',1)],order=['Nilo',G],name='Tirar'); at(f,'Nilo',7,7); at(f,G,8,7); clear(f); f.to('Nilo'); hit(f,'Nilo',G,HX,18,extras=[GC],parts=[{'partKey':'weapon','sum':4},{'partKey':GC,'sum':5}],show=False); log('##',how,'gargoyle',f.c(G)['hitPointsCurrent'])
        if how=='undo': f.undo(); f.undo()
        else: y=f.do(M,'RemoveDamagePart',pendingDamageId=f.pend('Nilo')[0]['id'],partKey=GC,reason='não valia',_quiet=True); log(str(y)[:200] if isinstance(y,Err) else '   taken out')
        log('   gargoyle',f.c(G)['hitPointsCurrent']); x=f.attack(n,'Nilo',G,HX,18,_quiet=True); f.settle(); log('   the next hit offers',[(z['labelPt'],z.get('available'),z.get('reasonPt')) for q in f.pend('Nilo') if q['status'].endswith('AWAITING_ROLL') for z in q.get('parts',[])])
