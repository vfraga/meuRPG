"""A08 batch 42: after the master took the dice out, may the second hit of the turn have them?"""
from a08_40 import *
if __name__=='__main__':
    open_log('A08-42-dice-after-out'); f=F2(); x=f.attack(n,'Nilo',G,HX,None,d20Faces=[18,17],_quiet=True); log(str(x)[:200] if isinstance(x,Err) else x['roll'].get('outcome')); f.settle(); log('   the next hit offers',[(z['labelPt'],z.get('available'),z.get('reasonPt')) for q in f.pend('Nilo') for z in q.get('parts',[])]); [f.dmg(n,q['id'],typedSum=3,extrasChosen=True,_quiet=True) for q in f.pend('Nilo')]
