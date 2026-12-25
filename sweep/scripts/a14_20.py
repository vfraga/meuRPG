from fight import *
evidence('A14-chain-a-4')
f=F('b'); M,J=f.M,f.J
say('after the undo',f.hp('Rocha','Pavio'),f.cur())
# redo on the right target, two later actions, then the mistake is noticed late
f.put('Ogro',10,6); 
for i in range(12):
    x=f.att('Ogro','basic:0','Pavio')
    if 'ERR' in x or f.hp('Pavio')['Pavio'][0]<30: break
    f.undo()
say('Pavio hit',f.hp('Rocha','Pavio'))
f.win(); f.end(); say('turn of',f.cur())
f.f=0
say('later: undo?',R(M.e('UndoLastAction',expectedEventId=M.e('ListCombatLog',_k=False).get('undoableEventId',''))))
say('by hand: Pavio gets it back, Rocha takes it'); d=30-f.hp('Pavio')['Pavio'][0]
f.vit('Pavio',hitPointsCurrent=30); f.vit('Rocha',hitPointsCurrent=36-d); say(f.hp('Rocha','Pavio'))
log(J[1],M.enc,5)
