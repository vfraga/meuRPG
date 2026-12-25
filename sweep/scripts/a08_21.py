"""A08 batch 21: bolts to 0 and back; reach of 3 m and the walk away; one single shortsword as its own second weapon."""
from a08_9 import *
if __name__=='__main__':
    open_log('A08-21-ammo-reach-offhand'); end_any(); rest('LONG',_quiet=True); XB='equipment:crossbow-light'; eq(R,XB,True,r); M.t('SetAmmunition',characterId=R,ammoKey='equipment:crossbow-bolt',quantity=2,_quiet=True)
    f=Fight([R,N],[('monster:gargoyle',1)],order=['Runa',G,'Nilo'],name='Virotes'); at(f,G,12,7); at(f,'Runa',5,7); at(f,'Nilo',3,3)
    for k in range(3): f.to('Runa'); hit(f,'Runa',G,XB,5,show=False); f.end(r)
    log('## the reach'); eq(R,XB,False,M); f.to(G); at(f,G,7,7); w=f.do(M,'MoveCombatant',combatantId=f.c(G)['id'],col=6,row=9,_quiet=True); log('   inside the reach of 3 m:',[q['reactorLabel'] for q in f.e().get('opportunityOffers',[])]); w=f.do(M,'MoveCombatant',combatantId=f.c(G)['id'],col=8,row=9,_quiet=True); log('   out of it:',[(q['reactorLabel'],[a['namePt'] for a in q['attacks']]) for q in f.e().get('opportunityOffers',[])]); 
    [f.do(M,'DeclineOpportunity',opportunityOfferId=q['id'],_quiet=True) for q in f.e().get('opportunityOffers',[])]
    f.to('Runa'); at(f,G,6,7); log('## one shortsword'); log('   on the sheet',M('GetCharacter',characterId=R,_quiet=True)['character']['sheet']['full'].get('weaponKeys')); hit(f,'Runa',G,'equipment:shortsword',18,typed=4,show=False); hit(f,'Runa',G,'equipment:shortsword',18,typed=4,show=False)
    end_any(); y=r.t('RecoverAmmunition',characterId=R,encounterId=f.id); log(str(y)[:300])
