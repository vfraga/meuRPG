"""Chain C2, "the hold": grapple the armor class 20 one, drag it, shot over the shoulder, its escape, it walks away, the opportunity attack with the once-a-turn dice, typed."""
from a08_9 import *
if __name__=='__main__':
    open_log('A08-C2-the-hold'); end_any(); rest('LONG',_quiet=True); eq(R,'equipment:crossbow-light',True,r); eq(N,'equipment:crossbow-light',False,n)
    f=Fight([R,N],[(S['shell'],1),('monster:gargoyle',1)],order=['Nilo','Runa',C],name='Segura'); at(f,G,14,2); at(f,C,8,7); at(f,'Nilo',7,7); at(f,'Runa',3,7); f.to('Nilo'); P=lambda l: log('  ',l,[(q['label'],q.get('col'),q.get('row'),q.get('hitPointsCurrent')) for q in f.e()['combatants']],conds(f,C))
    con(f,'Nilo',C,'GRAPPLE',19,2); P('held'); hit(f,'Nilo',C,HX,18,typed=5,extras=[GC],parts=[{'partKey':'weapon','sum':5},{'partKey':GC,'sum':6}],show=False); P('own turn: dice spent')
    y=f.do(n,'MoveCombatant',combatantId=f.c('Nilo')['id'],col=5,row=7,_quiet=True); log(str(y)[:200] if isinstance(y,Err) else 'dragged'); P('dragged'); f.end(n)
    f.to('Runa'); mode(f,'Runa','equipment:crossbow-light',C); hit(f,'Runa',C,'equipment:crossbow-light',17,typed=5,show=False); hit(f,'Runa',C,'equipment:crossbow-light',18,typed=5,show=False) ; P('Runa shot'); f.end(r)
    f.to(C); con(f,C,'Nilo','ESCAPE',18,3,tskill='ATHLETICS',tw=n); P('escaped'); y=f.do(M,'MoveCombatant',combatantId=f.c(C)['id'],col=11,row=7,_quiet=True); log('   walks',str(y)[:200] if isinstance(y,Err) else 'ok'); P('walked'); e=f.e(); log('   offers',str([{k:v for k,v in q.items() if k in('moverLabel','reactorLabel','id','attacks')} for q in e.get('opportunityOffers',[])])[:900])
    print('OFFER',[q['id'] for q in e.get('opportunityOffers',[])])
