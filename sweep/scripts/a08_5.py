"""A08 batch 5: the shield in the fight, two weapons, the undo of a critical that dropped the target, the once-a-turn dice after a miss."""
from a08_3 import *
HX='equipment:handaxe'; GC='feature:subclass-bombardeiro-67eae2--golpe-carregado@mesa'
if __name__=='__main__':
    open_log('A08-05-shield-two-weapons-undo'); end_any(); rest('LONG',_quiet=True)
    f=Fight([R,N],[('monster:gargoyle',1),('monster:goblin',1)],order=['Nilo','Runa'],name='Escudo'); at(f,G,8,7); at(f,'Goblin',7,8); at(f,'Nilo',7,7); at(f,'Runa',5,4); f.to('Nilo')
    log('## 8 the crossbow away: the shield counts'); eq(N,'equipment:crossbow-light',False,n); f.show('Nilo','',(M,n)); log('   AC',f.c('Nilo')['armorClass'],{k:v for k,v in f.c('Nilo',n).items() if 'ction' in k}); eq(N,'equipment:shield',False,n); log('   AC',f.c('Nilo')['armorClass'],{k:v for k,v in f.c('Nilo',n).items() if 'ction' in k}); 
    hit(f,'Nilo','Goblin',HX,15,typed=2,extras=[]); f.end(n); f.to(G); log('   an attack of 18'); o=f.opts(G)['options']['attacks'][0]['attack']; x=f.attack(M,G,'Nilo',o['key'],18-o['attackBonus'],_quiet=True); f.settle(); log('   total 18 against',f.c('Nilo')['armorClass'],x['roll'].get('outcome') if not isinstance(x,Err) else str(x)); [f.do(M,'DiscardPendingDamage',pendingDamageId=p['id'],_quiet=True) for p in f.pend(G)]
    f.to('Nilo'); eq(N,'equipment:shield',True,n); log('   AC',f.c('Nilo')['armorClass'],{k:v for k,v in f.c('Nilo',n).items() if 'ction' in k}); x=f.attack(M,G,'Nilo',o['key'],18-o['attackBonus'],_quiet=True) if False else None
    log('## 7 and 13 miss, then a critical with the dice that drops the goblin; the master takes it back'); f.end(n); f.to('Nilo'); f.hp('Goblin',7); hit(f,'Nilo','Goblin',HX,2); hit(f,'Nilo','Goblin',HX,20,extras=[GC],parts=[{'partKey':'weapon','sum':5},{'partKey':GC,'sum':9}]); f.show('Goblin','',(M,n)); log([(q['label'],q.get('defeated')) for q in f.e()['combatants']]); f.end(n); f.to('Runa') if f.cur()['label']!='Runa' else None
    f.do(r,'MoveCombatant',combatantId=f.c('Runa')['id'],col=5,row=5,_quiet=True)
    for k in range(4):
        u=f.undo(); f.tail(1,M) if False else None; log('   undo',k+1,str(u)[:160] if isinstance(u,Err) else 'ok','turn',f.cur()['label'],'goblin',f.c('Goblin').get('hitPointsCurrent'),f.c('Goblin').get('defeated'),'Nilo acted',{q:v for q,v in f.c('Nilo').items() if 'ctionUsed' in q or 'ttack' in q})
        if isinstance(u,Err): break
    offer(f,'Nilo')
