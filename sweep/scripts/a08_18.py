"""A08 batch 18: Nilo's opportunity attack on the gargoyle, set up for the phone (once in one go, once with a reload before the damage)."""
from a08_9 import *
def setup():
    end_any(); f=Fight([R,N],[('monster:gargoyle',1)],order=['Nilo','Runa',G],name='Saída'); at(f,G,8,7); at(f,'Nilo',7,7); at(f,'Runa',3,3); f.to('Nilo'); f.end(n); f.to(G); y=f.do(M,'MoveCombatant',combatantId=f.c(G)['id'],col=11,row=7,_quiet=True); print(str(y)[:60],len(f.e().get('opportunityOffers',[]))); return f
if __name__=='__main__': open_log('A08-18-opportunity'); setup()
