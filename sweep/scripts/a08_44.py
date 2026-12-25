"""A08 batch 44: the dice kept back on the first hit and used on the second; then a gargoyle's 20 total on the smith (AC 19), the Shield spell from the phone."""
from a08_40 import *
import sys
def st(f,l): log('  ',l,{k:v for k,v in f.c('Nilo').items() if k in('armorClass','hitPointsCurrent','reactionUsed')},[p['status'][15:] for p in f.pend(G)],[(w['kind'][14:],w['status'][23:]) for w in f.e().get('reactionWindows',[])])
if __name__=='__main__':
    open_log('A08-44-kept-dice-shield'); end_any(); rest('LONG',_quiet=True); f=Fight([N],[('monster:gargoyle',1)],order=['Nilo',G],name='Escudo Arcano'); at(f,'Nilo',7,7); at(f,G,8,7); clear(f); f.to('Nilo'); hit(f,'Nilo',G,HX,18,typed=3,extras=[],show=False); x=f.attack(n,'Nilo',G,HX,18,_quiet=True); f.settle(); log('   second hit offers',[(z['labelPt'],z.get('available'),z.get('reasonPt')) for q in f.pend('Nilo') if q['status'].endswith('AWAITING_ROLL') for z in q.get('parts',[])]); [f.dmg(n,q['id'],typedSum=3,extrasChosen=True,_quiet=True) for q in f.pend('Nilo') if q['status'].endswith('AWAITING_ROLL')]
    f.end(n); f.to(G); x=f.attack(M,G,'Nilo','basic:0',16,_quiet=True); log('   20 against 19:',x['roll'].get('outcome') if not isinstance(x,Err) else str(x)); st(f,'window')
