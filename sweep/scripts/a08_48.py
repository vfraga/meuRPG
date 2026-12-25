"""A08 batch 48: held by the gargoyle: a second attack of its action, then Runa shoves the gargoyle away; the hold ends."""
from a08_40 import *
if __name__=='__main__':
    open_log('A08-48-shove-off'); f=F2(); log('   Nilo',conds(f,'Nilo')); x=f.attack(M,G,'Nilo','basic:0',3,_quiet=True); log('   the gargoyle also attacks:',str(x)[:200] if isinstance(x,Err) else x['roll'].get('outcome')); f.settle(); f.end(M); 
    if f.cur()['label']=='Nilo': mode(f,'Nilo',HX,G); f.end(n)
    f.to('Runa'); f.do(r,'MoveCombatant',combatantId=f.c('Runa')['id'],col=9,row=8,_quiet=True); c=con(f,'Runa',G,'SHOVE',19,1); y=f.do(r,'ResolveShove',contestId=c,outcome='SHOVE_OUTCOME_PUSH',_quiet=True); log('   pushed',str(y)[:200] if isinstance(y,Err) else 'ok',[(q['label'],q.get('col'),q.get('row')) for q in f.e()['combatants']],'Nilo',conds(f,'Nilo'),'offers',len(f.e().get('opportunityOffers',[]))); f.tail(2,n)
