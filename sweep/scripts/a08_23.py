"""A08 batch 23: a crocodile's bite that grapples and restrains; attacks while held; the escape from the phone against a fixed DC."""
from a08_9 import *
if __name__=='__main__':
    open_log('A08-23-bite-hold'); end_any(); rest('LONG',_quiet=True); f=Fight([N,I],[('monster:crocodile',1)],order=[2,'Nilo','Ivo'] if 0 else ['Nilo','Ivo'],name='Mordida'); K=[q['label'] for q in f.e()['combatants'] if q['label'] not in('Nilo','Ivo','Runa') and 'Canh' not in q['label']][-1]; at(f,'Ivo',4,11); at(f,'Nilo',6,7); at(f,K,7,7); f.to(K); o=f.opts(K)['options']['attacks']; log([(a['attack']['key'],a['attack'].get('attackBonus')) for a in o]); a=o[0]['attack']
    x=f.attack(M,K,'Nilo',a['key'],18,_quiet=True); log(str(x)[:200] if isinstance(x,Err) else x['roll'].get('outcome')); f.settle(); [f.dmg(M,p['id'],typedSum=6,_quiet=True) for p in f.pend(K)]; [f.do(M,'ApplyPendingDamage',pendingDamageId=p['id'],_quiet=True) for p in f.pend(K)]
    h=f.e().get('hitRiders',[]); log('   riders',str(h)[:700]); 
    for q in h: y=f.do(M,'UseHitRider',riderId=q['id'],choice='HIT_RIDER_CHOICE_APPLY',_quiet=True); log(str(y)[:200] if isinstance(y,Err) else 'applied')
    log('   Nilo',conds(f,'Nilo'),'| reads',conds(f,'Nilo',n),'| Ivo reads',conds(f,'Nilo',i)); f.end(M); f.to('Nilo'); mode(f,'Nilo',HX,K); y=f.do(n,'MoveCombatant',combatantId=f.c('Nilo')['id'],col=4,row=7,_quiet=True); log('   walks away',str(y)[:170]); print(K)
