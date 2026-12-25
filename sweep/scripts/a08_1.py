"""A08 batch 1: magic and plain weapons against a resistance; the once-a-turn dice, an immune type, a critical, hits at the edge of the armor class."""
from a10_14 import *
from a08_0 import atk
n=PL[4]; G='Gárgula'; C='Couraça Vazia'; HM='weapon:martelo-corrente@mesa'
CL={'Runa':r,'Nilo':n,'Ivo':i}
def at(f,w,col,row):
    y=f.do(M,'MoveCombatant',combatantId=f.c(w)['id'],col=col,row=row,_quiet=True)
    if isinstance(y,Err): log('   move refused',w,col,row,str(y)[:160])
def pd(p): return {k:p.get(k) for k in('status','diceCount','diceSides','bonus','damageTypePt','amount','critical')}|{'parts':[{k:q.get(k) for k in('key','labelPt','diceCount','diceSides','bonus','damageTypePt')} for q in p.get('parts',[])],'extras':[{k:q.get(k) for k in q if k not in('descPt',)} for q in p.get('extras',p.get('availableExtras',[]))]}
def hit(f,w,t,key,face,typed=None,extras=None,parts=None,show=True,**k):
    """w attacks t from their own phone with a typed d20; the damage typed or by the app; what M, P and O read."""
    who=CL.get(w,M); x=f.attack(who,w,t,key,None if isinstance(face,list) else face,_quiet=True,**(k|({'d20Faces':face} if isinstance(face,list) else {})))
    if isinstance(x,Err): log(f'   {w} -> {t} {key} d20={face}: REFUSED',str(x)[:300]); return x
    ro=x.get('roll',{}); log(f'   {w} -> {t} {key} d20={face}:',{q:ro.get(q) for q in ('total','outcome','critical','modifier') if ro.get(q) is not None},str(ro)[:0]); f.settle()
    P=[p for p in f.pend(w)] 
    for p in P[-1:]:
        b_={}
        if extras is not None: b_=dict(selectedExtras=[{'key':e} for e in extras],extrasChosen=True)
        b_|= {'typedParts':parts} if parts else {'typedSum':typed} if typed is not None else {'rollInApp':True}
        y=f.do(who,'RollDamage',pendingDamageId=p['id'],_quiet=True,**b_)
        if isinstance(y,Err): log('   damage REFUSED',str(y)[:400]); return y
        z=y.get('pendingDamage',{}); log('   damage read by the attacker',{q:z.get(q) for q in('amount','status')},[(q.get('labelPt'),q.get('amount') or (q.get('roll') or {}).get('total')) for q in z.get('parts',[])])
    if show: f.tail(1,M)
    return x
def offer(f,w):
    for p in f.pend(w): log('   offered',str(p)[:1300])
if __name__=='__main__':
    open_log('A08-01-resist-crit-ac'); end_any(); rest('LONG',_quiet=True)
    f=Fight([R,N,I],[(S['shell'],1),('monster:gargoyle',1)],order=['Nilo','Runa','Ivo'],name='Forja'); at(f,C,11,7); at(f,G,11,5); at(f,'Nilo',10,6); at(f,'Runa',9,5); at(f,'Ivo',10,4)
    log([(c['label'],c.get('col'),c.get('row')) for c in f.e()['combatants']])
    log('## 1 magic handaxe on the gargoyle, plain mace on it'); f.to('Nilo'); hit(f,'Nilo',G,'equipment:handaxe',15,typed=5,extras=[]); hit(f,'Nilo',G,'equipment:mace',19,typed=5,extras=[]); f.show(G,'',(M,n,b))
    f.end(n); log('## Runa: the magic hammer with reach, from two squares'); f.to('Runa'); hit(f,'Runa',G,HM,16,typed=7); f.show(G,'',(M,)); f.end(r); f.to('Ivo'); log('## 2 the pact weapon'); hit(f,'Ivo',G,'equipment:longsword',19,typed=6); f.show(G,'',(M,))
    log('## 6 the edge of armor class 20'); f.to('Nilo'); f.end(); f.to('Nilo'); hit(f,'Nilo',C,'equipment:handaxe',17,typed=4,extras=[]); hit(f,'Nilo',C,'equipment:handaxe',16); f.end(); f.to('Nilo'); hit(f,'Nilo',C,'equipment:handaxe',1); x=f.attack(n,'Nilo',C,'equipment:handaxe',20,_quiet=True); f.settle(); log('## 5 a 20 and what is offered'); offer(f,'Nilo')
