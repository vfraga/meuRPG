"""A08 batch 54: the last blow: temporary hit points first, 0 on the smith, a blow above his maximum; the same on the gargoyle by the warlock and the undo."""
from a08_40 import *
if __name__=='__main__':
    open_log('A08-54-last-blow'); end_any(); rest('LONG',_quiet=True); f=Fight([N,R],[('monster:gargoyle',1)],order=[G,'Nilo','Runa'],name='Ultimo'); at(f,'Nilo',7,7); at(f,G,8,7); at(f,'Runa',12,12); clear(f)
    def st(t): c=f.c('Nilo'); log('  ',t,{k:c.get(k) for k in('hitPointsCurrent','hitPointsTemporary','temporaryHitPoints','state','deathSaves','defeated','dead') if c.get(k) is not None},conds(f,'Nilo'))
    f.hp('Nilo',10); f.to(G); x=f.attack(M,G,'Nilo','basic:0',19,_quiet=True); f.settle(); P=f.pend(G)[0]; f.do(M,'RollDamage',pendingDamageId=P['id'],typedSum=6,_quiet=True); [f.do(M,'ApplyPendingDamage',pendingDamageId=p['id'],_quiet=True) for p in f.pend(G)]; f.settle(); st('after 8 on 10')
    x=f.attack(M,G,'Nilo','basic:0',19,_quiet=True); f.settle(); P=f.pend(G)[0]; f.do(M,'RollDamage',pendingDamageId=P['id'],typedSum=6,_quiet=True); [f.do(M,'ApplyPendingDamage',pendingDamageId=p['id'],_quiet=True) for p in f.pend(G)]; f.settle(); st('after 8 more on 2'); f.tail(2,n)
