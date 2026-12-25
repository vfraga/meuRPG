"""A08 batch 6: undo of the critical inside the turn and the once-a-turn dice after it; the dice twice in a turn; two weapons."""
from a08_5 import *
if __name__=='__main__':
    open_log('A08-06-undo-crit-two-weapons'); end_any(); rest('LONG',_quiet=True)
    f=Fight([R,N],[('monster:gargoyle',1),('monster:goblin',1)],order=['Nilo','Runa'],name='Desfazer'); at(f,G,8,7); at(f,'Goblin',7,8); at(f,'Nilo',7,7); at(f,'Runa',5,4); f.to('Nilo'); f.hp('Goblin',7)
    st=lambda l: log('  ',l,{'goblin':f.c('Goblin').get('hitPointsCurrent'),'out':f.c('Goblin').get('defeated',False)},{q:v for q,v in f.c('Nilo').items() if 'ctionUsed' in q},'pending',len(f.pend('Nilo')))
    T=[{'partKey':'weapon','sum':5},{'partKey':GC,'sum':9}]
    hit(f,'Nilo','Goblin',HX,20,extras=[GC],parts=T,show=False); st('after the critical')
    for k in range(3):
        u=f.undo(_quiet=True) if 'kw' in f.undo.__code__.co_varnames or f.undo.__code__.co_flags&8 else f.undo(); st('undo %d %s'%(k+1,str(u)[:120] if isinstance(u,Err) else 'ok')); 
        if isinstance(u,Err): break
    log('## again, with the dice once more, and then the second attack of the turn'); [f.do(M,'DiscardPendingDamage',pendingDamageId=p['id'],_quiet=True) for p in f.pend('Nilo')]
    hit(f,'Nilo','Goblin',HX,18,extras=[GC],parts=[{'partKey':'weapon','sum':1},{'partKey':GC,'sum':1}],show=False); st('hit'); x=f.attack(n,'Nilo',G,HX,18,_quiet=True); f.settle(); 
    for p in f.pend('Nilo'): log('   second hit offers',[(q.get('labelPt'),q.get('available'),q.get('reason'),{a:b_ for a,b_ in q.items() if 'nav' in a or 'eason' in a}) for q in p.get('parts',[])]); y=f.do(n,'RollDamage',pendingDamageId=p['id'],selectedExtras=[{'key':GC}],extrasChosen=True,typedParts=T,_quiet=True); log('   the dice again:',str(y)[:300] if isinstance(y,Err) else 'ACCEPTED'); f.do(n,'RollDamage',pendingDamageId=p['id'],extrasChosen=True,typedSum=3,_quiet=True)
    st('end'); f.end(n); f.to('Runa'); f.do(M,'MoveCombatant',combatantId=f.c('Runa')['id'],col=9,row=8,_quiet=True)
    log('## 14 two weapons: Runa, shortsword then the handaxe with the bonus action'); eq(R,'equipment:crossbow-light',False,r)
    o=f.opts('Runa',r)['options']; log([(a['attack']['key'],a['attack'].get('labelPt') or a['attack'].get('namePt')) for a in o['attacks']]); hit(f,'Runa',G,'equipment:shortsword',18,typed=4); o=f.opts('Runa',r)['options']; log('   bonus',str([q for q in o.get('bonusActions',o.get('actions',[])) if 'wo' in str(q.get('key'))or 'off' in str(q)])[:700]); log(list(o)); log([(a['attack']['key'],a.get('availability')) for a in o['attacks']])
