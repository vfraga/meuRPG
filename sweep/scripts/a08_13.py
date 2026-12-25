"""A08 batch 13: the breath's damages applied, taken back and applied; the recharge."""
from a08_9 import *
if __name__=='__main__':
    open_log('A08-13-breath-applied'); f=F2(); D='Filhote de dragão branco'; HPs=lambda l: log('  ',l,'round',f.e().get('round'),f.cur()['label'],[(q['label'],q.get('hitPointsCurrent')) for q in f.e()['combatants']])
    HPs('now'); P=f.pend(D); log([(p['status'],p.get('amount')) for p in P])
    for p in P: y=f.do(M,'ApplyPendingDamage',pendingDamageId=p['id'],_quiet=True); log(str(y)[:200] if isinstance(y,Err) else 'applied')
    HPs('applied'); u=f.undo(); HPs('undo 1'); 
    for p in f.pend(D): y=f.do(M,'ApplyPendingDamage',pendingDamageId=p['id'],_quiet=True); log(str(y)[:200] if isinstance(y,Err) else 'applied again')
    HPs('again')
    for k in range(5):
        f.end(M); f.to(D); s=[{a:b_ for a,b_ in q.items() if 'echarg' in a} for q in [f.c(D)]]; x=f.do(M,'UseCreatureAction',combatantId=f.c(D)['id'],actionKey='monster:white-dragon-wyrmling#cold-breath',direction={'dx':-1,'dy':0},_quiet=True); log('   round',f.e().get('round'),'breath',str(x)[:130] if isinstance(x,Err) else 'used'); f.tail(2,M) if k==0 else None
        if not isinstance(x,Err): break
