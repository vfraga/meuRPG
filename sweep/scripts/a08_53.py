"""A08 batch 53: corners of the resistance: 1 point halved, two ways of resisting at once, temporary hit points, a raging smith's foe; and the blow that brings a player to 0 with more than the maximum."""
from a08_40 import *
from a08_0 import edit
if __name__=='__main__':
    for c,ks in ((N,['equipment:mace','equipment:crossbow-light','equipment:handaxe','equipment:javelin']),(R,['weapon:martelo-corrente@mesa','equipment:crossbow-light','equipment:handaxe','equipment:shortsword']),(B,['equipment:dagger','equipment:crossbow-light'])): edit(c,lambda s:s.update(weaponKeys=ks))
    open_log('A08-53-corners'); end_any(); f=Fight([N,R],[('monster:gargoyle',1)],order=['Nilo','Runa',G],name='Cantos'); at(f,'Nilo',7,7); at(f,G,8,7); at(f,'Runa',12,12); clear(f); f.to('Nilo')
    h=lambda w:f.c(w).get('hitPointsCurrent'); a=h(G); hit(f,'Nilo',G,'equipment:mace',18,typed=1,extras=[],show=False); log('   mace, 1 on the die (total 0 with -1): gargoyle',a,'->',h(G))
    f.hp('Nilo',10); f.to(G); hit(f,G,'Nilo','basic:0',19,who=M,typed=6,show=False) if 0 else None
    x=f.attack(M,G,'Nilo','basic:0',19,_quiet=True); log('   gargoyle hits',str(x)[:160] if isinstance(x,Err) else x['roll'].get('outcome')); f.settle(); P=f.pend(G); log(str(P)[:300])
