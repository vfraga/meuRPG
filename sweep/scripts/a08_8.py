"""A08 batch 8: grapple and shove with the two attacks, drag, the prone target near and far, escape."""
from a08_7 import *
if __name__=='__main__':
    open_log('A08-08-grapple-shove'); end_any(); rest('LONG',_quiet=True)
    f=Fight([R,N,I],[('monster:gargoyle',1),('monster:goblin',1)],order=['Nilo','Runa','Ivo','Goblin'],name='Agarrar'); at(f,G,13,3); at(f,'Goblin',7,8); at(f,'Nilo',7,7); at(f,'Runa',8,10); at(f,'Ivo',2,8); f.to('Nilo')
    log('## 9 grapple'); con(f,'Nilo','Goblin','GRAPPLE',15,3); log('   goblin',conds(f,'Goblin'),'| Nilo reads',conds(f,'Goblin',n),'| Bela reads',conds(f,'Goblin',r)); log('## 10 shove prone with the second attack'); c=con(f,'Nilo','Goblin','SHOVE',15,3)
    x=n.t('ResolveShove',encounterId=f.id,contestId=c,outcome='SHOVE_OUTCOME_PRONE',_quiet=True); log('   prone',str(x)[:160] if isinstance(x,Err) else 'ok',conds(f,'Goblin')); log('   a third'); con(f,'Nilo','Goblin','SHOVE',15,3)
    log('## drag'); y=f.do(n,'MoveCombatant',combatantId=f.c('Nilo')['id'],col=7,row=5,_quiet=True); log(str(y)[:200] if isinstance(y,Err) else 'moved',[(q['label'],q.get('col'),q.get('row'),q.get('movementLeftFt')) for q in f.e()['combatants'] if q['label'] in('Nilo','Goblin')]); f.end(n)
    f.to('Runa'); y=f.do(r,'MoveCombatant',combatantId=f.c('Runa')['id'],col=8,row=7,_quiet=True); log('## on the prone and held goblin: near, and far'); mode(f,'Runa','weapon:martelo-corrente@mesa','Goblin'); mode(f,'Runa','equipment:crossbow-light','Goblin'); f.end(r); f.to('Ivo'); mode(f,'Ivo','spell:eldritch-blast','Goblin'); f.end(i)
    f.to('Goblin'); log('## the goblin turn: stand up, escape',f.cur()['label']); x=f.do(M,'StandUp',combatantId=f.c('Goblin')['id'],_quiet=True); log('   stand up',str(x)[:260]if isinstance(x,Err) else 'ok',conds(f,'Goblin')); con(f,'Goblin','Nilo','ESCAPE',17,4,skill='ACROBATICS',tskill='ATHLETICS',tw=n); log('   after escape',conds(f,'Goblin')); x=f.do(M,'StandUp',combatantId=f.c('Goblin')['id'],_quiet=True); log('   stand up',str(x)[:200]if isinstance(x,Err) else 'ok',conds(f,'Goblin'))
    f.logs((M,n,r)) if hasattr(f,'logs') else f.tail(6,n)
