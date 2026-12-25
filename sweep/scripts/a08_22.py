"""A08 batch 22: Runa's hammer reaches 3 m; the gargoyle walks from 3 m away to farther; she answers with the handaxe, the short sword and her fist."""
from a08_9 import *
def setup():
    end_any(); eq(R,'equipment:crossbow-light',False,r); f=Fight([R,N],[('monster:gargoyle',1)],order=['Runa',G,'Nilo'],name='Alcance'); at(f,G,7,7); at(f,'Runa',5,7); at(f,'Nilo',1,1); f.to(G); f.do(M,'MoveCombatant',combatantId=f.c(G)['id'],col=9,row=7,_quiet=True); return f
if __name__=='__main__':
    open_log('A08-22-reach-offer')
    for k in ('equipment:shortsword','attack:unarmed-strike'):
        f=setup(); q=f.e()['opportunityOffers'][0]; log('   offered to',q['reactorLabel'],[(a['namePt']) for a in q['attacks']],'the gargoyle left the square',q.get('leftCol'),q.get('leftRow'),'Runa at',f.c('Runa').get('col'),f.c('Runa').get('row')); x=f.attack(r,'Runa',G,k,18,opportunityOfferId=q['id'],asReaction=True,_quiet=True); log('  ',k,str(x)[:260] if isinstance(x,Err) else x['roll'].get('outcome'))
    setup()
