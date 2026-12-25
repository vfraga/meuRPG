from fight import *
evidence('A14-two-devices')
f=F('b'); M,J=f.M,f.J; S=J[0]; f.win(); f.to('Ogro'); f.put('Ogro',11,10); say(f.cur(),f.hp('Sálvia'))
for i in range(20):
    x=M.e('RollAttack',attackerId=f.id('Ogro'),attackKey='basic:0',targetId=f.id('Sálvia'),rollInApp=True); 
    if 'ERR' in x: say(R(x)); break
    w=[(w['kind'],w['reactorLabel']) for w in f.e().get('reactionWindows',[])]
    if w: say('prompt open',w); break
    f.undo()
