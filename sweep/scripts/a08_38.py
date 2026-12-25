"""A08 batch 38: the gargoyle's routine (bite and claws): the bite twice; Dodge; the smith hit for half by the master's hand."""
from a08_9 import *
if __name__=='__main__':
    open_log('A08-38-routine-dodge'); f=F2(); end_any(); rest('LONG',_quiet=True); f=Fight([N],[('monster:gargoyle',1),('monster:goblin',1)],order=['Nilo',G],name='Rotina'); at(f,'Goblin',3,12); at(f,'Nilo',7,7); at(f,G,8,7); [f.do(M,'DeclineOpportunity',opportunityOfferId=q['id'],_quiet=True) for q in f.e().get('opportunityOffers',[])]
    f.to('Nilo'); x=f.do(n,'TakeAction',combatantId=f.c('Nilo')['id'],actionKey='standard:dodge',_quiet=True); log('   dodge',str(x)[:120] if isinstance(x,Err) else 'ok'); hit(f,'Nilo',G,HX,18); f.end(n); f.to(G); ts=[u for T in f.opts(G).get('attackTargets',[]) for u in T['targets'] if u.get('label')=='Nilo']; log('   on the dodging smith',str(ts[0])[:400]); A=[(a['attack']['key'],a['attack']['namePt'],a['attack']['damage']) for a in f.opts(G)['options']['attacks']]; log(A)
    for k,fc in ((A[0][0],[3,4]),(A[0][0],[5,4]),(A[1][0],[2,4]),(A[1][0],[2,4])):
        x=f.attack(M,G,'Nilo',k,None,d20Faces=fc,_quiet=True); f.settle(); log('  ',k,str(x)[:260] if isinstance(x,Err) else x['roll'].get('outcome'))
