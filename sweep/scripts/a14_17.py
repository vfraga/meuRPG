from fight import *
import threading
evidence('A14-both-act-at-once')
f=F('b'); M,J=f.M,f.J; S=J[0]; r=[0,0]; a=dict(attackerId=f.id('Sálvia'),attackKey='spell:fire-bolt',targetId=f.id('Goblin 2'),rollInApp=True)
def go(i): r[i]=(M,S)[i].e('RollAttack',**a)
T=[threading.Thread(target=go,args=(i,)) for i in(0,1)]; [t.start() for t in T]; [t.join() for t in T]; say('master and player attack at once',[R(x) for x in r]); say([ (e.get('actorLabel'),e.get('outcome'),e.get('byMaster')) for e in f.last() if e['kind'].endswith('ATTACK')][-2:])
w=[x for x in r if 'ERR' not in x][0].get('pendingDamage')
if w: say('the player rolls the damage of the attack',R(S.e('RollDamage',pendingDamageId=w['id'],rollInApp=True)),f.c('Goblin 2').get('state'))
log(J[1],M.enc,3)
