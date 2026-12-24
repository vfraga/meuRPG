"""A03 batch 3: features with uses, temp hit points, the area with an ally, concentration, immunity, the cannon."""
from a03_2 import *
fk=lambda f,x,n:[a['action']['key'] for a in f.opts(x)['options']['featureActions'] if a['action']['namePt']==n][0]
def use(f,who,x,name,ts,**k): return f.do(who,'UseFeature',combatantId=f.c(x)['id'],actionKey=fk(f,x,name),targetIds=[f.c(t)['id'] for t in ts],**k)
def allp(f,x,who,**k):
    for q in f.pend(x): f.dmg(who,q['id'],**k); 
if __name__=='__main__':
    open_log('A03-03-features'); end_any(); rest('LONG',_quiet=True)
    f=Fight([R,B,D,I,N],[('monster:goblin',2),(S['automaton'],1),('monster:zombie',1)],order=['Runa','Bela','Sálvia','Nilo','Ivo'])
    G=[c['label'] for c in f.e()['combatants'] if 'Goblin' in c['label']]; f.to('Runa')
    log('## 23 barrier: Bela already has 9 temporary, Ivo 2'); vitals(B,hitPointsTemporary=9,_quiet=True); vitals(I,hitPointsTemporary=2,_quiet=True)
    use(f,r,'Runa','Barreira de Faíscas',['Bela','Ivo','Nilo']); 
    for x in ('Bela','Ivo','Nilo'): f.show(x,'after the barrier',(M,b))
    f.tail(1,b)
    log('## 3 feature heals 1d8+INT'); f.hp('Nilo',10)
    use(f,r,'Runa','Remendo Rúnico',['Nilo'],rollInApp=True); log('pending',f.pend('Runa')); allp(f,'Runa',r,rollInApp=True); f.show('Nilo','',(M,n)); f.tail(1,b); V(R,r)
    log('## 13 the cannon (action used?)'); K='spell:feature-subclass-bombardeiro-67eae2--canhao-de-bolso@mesa'
    f.do(r,'CastSpell',casterId=f.c('Runa')['id'],spellKey=K,grantedBy='feature:subclass-bombardeiro-67eae2--canhao-de-bolso@mesa')
    f.to('Bela'); log('## 7 area with an ally in it, typed'); g=f.c(G[0]); 
    f.do(b,'MoveCombatant',combatantId=f.c('Bela')['id'],col=9,row=5)
    f.to('Ivo'); 
    f.to('Runa')
    x=f.do(r,'CastSpell',casterId=f.c('Runa')['id'],spellKey=S['burst'],slot={'level':2} if False else {'level':1},origin={'col':g['col'],'row':g['row']-1},rollInApp=True)
    if not isinstance(x,Err): log(json.dumps(x.get('cast'),ensure_ascii=False)[:1500])
    log('pend',f.pend('Runa')); allp(f,'Runa',r,rollInApp=True); 
    for l in G+['Bela']: f.show(l,'after the burst',(M,r))
    f.tail(1); f.tail(1,b)
