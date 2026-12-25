"""A08 batch 47: the gargoyle grapples the smith; he answers from the phone; what is left of the gargoyle's action; a shove off the hold by an ally."""
from a08_40 import *
if __name__=='__main__':
    open_log('A08-47-npc-grapple'); end_any(); rest('LONG',_quiet=True); f=Fight([N,R],[('monster:gargoyle',1)],order=[G,'Nilo','Runa'],name='Pedra'); at(f,'Nilo',7,7); at(f,'Runa',9,8); at(f,G,8,7); clear(f); f.to(G); x=f.do(M,'StartContest',initiatorId=f.c(G)['id'],targetId=f.c('Nilo')['id'],purpose='CONTEST_PURPOSE_GRAPPLE',kind='CONTEST_KIND_CONTEST',skill='CONTEST_SKILL_ATHLETICS',roll={'d20Faces':{'faces':[14]}},_quiet=True); log(str(x)[:300] if isinstance(x,Err) else 'waiting for Nilo'); log('   he reads',str(n('GetContestState',encounterId=f.id,_quiet=True))[:500])
