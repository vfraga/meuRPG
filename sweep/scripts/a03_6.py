"""A03 batch 6: a save spell with a condition (immune and not), healing two, a creature's own attack and its immunity to nothing; undo of a cast."""
from a03_4 import *
def saves(f,who=M,**k):
    for w in f.e().get('reactionWindows',[]):
        if 'effectSave' in w and not w.get('closedReason'): log('save window',{a:v for a,v in w.items() if a in('reactorLabel','effectSave','status')}); f.do(who,'RollEffectSave',windowId=w['id'],**(k or {'rollInApp':True}))
if __name__=='__main__':
    open_log('A03-06-saves'); end_any(); rest('LONG',_quiet=True)
    f=Fight([R,B,D,I,N],[('monster:zombie',1),('monster:commoner',1),(S['automaton'],1)],order=['Nilo','Runa','Bela','Sálvia','Ivo']); A='Autômato de Cobre'
    f.to('Nilo'); f.do(n,'MoveCombatant',combatantId=f.c('Nilo')['id'],col=6,row=4)
    f.cast(n,'Nilo',S['fumes'],['Zumbi'],1,rollInApp=True); f.show('Zumbi','immune',(M,n)); f.tail(1); f.tail(1,n)
    f.to('Runa'); f.to('Nilo')
    for _ in range(3):
        x=f.cast(n,'Nilo',S['fumes'],['Plebeu'],1,rollInApp=True)
        if f.c('Plebeu').get('conditions'): break
        f.undo()
    f.show('Plebeu','commoner',(M,n,b)); f.tail(1); f.tail(1,b)
    log('SRD: no repeat save is declared; next turn'); f.to('Plebeu'); f.end(); saves(f)
    log('## Solda Viva: two targets, typed'); f.to('Nilo'); f.hp('Bela',5); f.hp('Ivo',0); x=f.cast(n,'Nilo',S['mender'],['Bela','Ivo'],1); log('pend',f.pend('Nilo')); allp(f,'Nilo',n,typedSum=4); f.show('Bela','',(M,b)); f.show('Ivo','',(M,i,b)); f.tail(1); f.tail(1,b); V(N,n)
    log('## 12 automaton attacks Runa, 5 poison race'); f.to(A); o=f.opts(A); log([(a['attack']['key'],a['attack']['namePt'],a['attack'].get('damage')) for a in o['options']['attacks']],o['options']['economy'].get('attacksPerAction'),[a['action']['namePt'] for a in o['options'].get('standardActions',[])])
    rr=f.c('Runa'); f.do(M,'MoveCombatant',combatantId=f.c(A)['id'],col=rr['col']+1,row=rr['row']+1); 
    key=[a['attack']['key'] for a in o['options']['attacks'] if a['attack']['namePt']=='Pancada de Cobre'][0]
    f.attack(M,A,'Runa',key,19); log('pend',f.pend(A)); allp(f,A,M,rollInApp=True)
    q=f.pend(A); 
    for z in q: f.do(M,'ApplyPendingDamage',pendingDamageId=z['id'])
    f.show('Runa','hit',(M,r,b)); f.tail(1); f.tail(1,r); f.tail(1,b)
