"""A08 batch 2: what M and the others read of the critical with a type the target is immune to; then the master takes it back two actions later."""
from a08_1 import *
if __name__=='__main__':
    open_log('A08-02-crit-read'); f=F2(); f.tail(1,M); f.show(C,'after the critical',(M,)); E=lambda l: log(l,[(q['label'],q.get('hitPointsCurrent')) for q in f.e()['combatants']])
