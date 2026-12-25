"""A08 batch 9: an unconscious target near and far, a hidden attacker, a hidden target, the loud invisible one."""
from a08_7 import *
def setc(f,w,*ks):
    x=f.do(M,'SetCombatantConditions',combatantId=f.c(w)['id'],conditions={'keys':['condition:'+k for k in ks]},_quiet=True); log(f'   conditions of {w}:',str(x)[:260] if isinstance(x,Err) else conds(f,w)); return x
if __name__=='__main__':
    open_log('A08-09-unconscious-unseen'); end_any(); rest('LONG',_quiet=True); None
    f=Fight([R,N,I],[('monster:gargoyle',2),('monster:goblin',1)],order=['Nilo','Runa','Ivo'],name='Sono'); L=[q['label'] for q in f.e()['combatants'] if 'rgula' in q['label']]; log(L); g1,g2=L; at(f,'Goblin',13,3); at(f,g1,8,7); at(f,g2,8,12); at(f,'Nilo',7,7); at(f,'Runa',7,12); at(f,'Ivo',3,7)
    log('## 11 unconscious: Nilo beside, Ivo far'); setc(f,g1,'unconscious'); f.to('Nilo'); mode(f,'Nilo',HX,g1); hit(f,'Nilo',g1,HX,[14,9],typed=8,extras=[]); hit(f,'Nilo',g1,HX,[3,2]); f.end(n); f.to('Ivo'); mode(f,'Ivo','spell:eldritch-blast',g1); mode(f,'Ivo','equipment:dagger',g1); hit(f,'Ivo',g1,'equipment:dagger',[14,13],typed=3); setc(f,g1)
    f.end(i); f.to('Runa'); log('## 18 blinded target, invisible target, invisible attacker'); HMk=HM; setc(f,g2,'invisible'); mode(f,'Runa',HM,g2); setc(f,g2,'blinded'); mode(f,'Runa',HM,g2); setc(f,'Runa','invisible'); mode(f,'Runa',HM,g2); setc(f,'Runa','blinded'); mode(f,'Runa',HM,g2); setc(f,'Runa')
    log('## 12 poison on the immune gargoyle'); setc(f,g2,'poisoned'); setc(f,g2,'grappled'); 
