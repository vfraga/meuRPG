"""A08 batch 12: the damage of the breath typed once for all three, halves, what each player reads, a second breath without the recharge."""
from a08_9 import *
if __name__=='__main__':
    open_log('A08-12-breath-damage'); f=F2(); D='Filhote de dragão branco'; HPs=lambda l: log('  ',l,[(q['label'],q.get('hitPointsCurrent')) for q in f.e()['combatants']])
    HPs('before'); P=[p for p in f.pend(D) if p['status'].endswith('AWAITING_ROLL')]; log(len(P)); y=f.do(M,'RollDamage',pendingDamageId=P[0]['id'],typedSum=23,_quiet=True); log(str(y)[:200] if isinstance(y,Err) else y.get('pendingDamage',{}).get('amount')); HPs('after one roll'); log('   left',[(p['status'],p.get('typedSum'),p.get('amount')) for p in f.pend(D)])
    for p in [p for p in f.pend(D) if p['status'].endswith('AWAITING_ROLL')]: y=f.do(M,'RollDamage',pendingDamageId=p['id'],rollInApp=True,_quiet=True); log(str(y)[:200] if isinstance(y,Err) else y.get('pendingDamage',{}).get('amount'))
    HPs('after all'); f.tail(4,M); log('  Runa reads'); f.tail(3,r)
    x=f.do(M,'UseCreatureAction',combatantId=f.c(D)['id'],actionKey='monster:white-dragon-wyrmling#cold-breath',direction={'dx':-1,'dy':0},_quiet=True); log('   again the same turn',str(x)[:240])
    f.end(M); f.to(D); x=f.do(M,'UseCreatureAction',combatantId=f.c(D)['id'],actionKey='monster:white-dragon-wyrmling#cold-breath',direction={'dx':-1,'dy':0},_quiet=True); log('   next round',str(x)[:240])
