"""Chain C1: cast the table spell, hit with the table weapon, the master undoes two actions later, the fight ends, long rest, all is back."""
from a03_7 import *
if __name__=='__main__':
    open_log('A03-16-chain-c1'); end_any(); rest('LONG',_quiet=True)
    f=Fight([R,B],[('monster:ogre',1)],order=['Runa','Bela']); f.to('Ogro'); ru=f.c('Runa'); f.do(M,'MoveCombatant',combatantId=f.c('Ogro')['id'],col=ru['col']+2,row=ru['row'],forced=True); f.to('Runa')
    log('1 cast'); f.cast(r,'Runa',S['shard'],['Ogro'],1,d20Face=18); allp(f,'Runa',r,rollInApp=True); f.show('Ogro','',(M,r,b)); f.end(r); f.to('Runa')
    log('2 weapon with reach at 10 ft'); f.attack(r,'Runa','Ogro','weapon:martelo-corrente@mesa',18); allp(f,'Runa',r,typedSum=7); f.show('Ogro','',(M,))
    log('3 two later actions: a walk and a barrier'); f.do(r,'MoveCombatant',combatantId=f.c('Runa')['id'],col=ru['col']-1,row=ru['row']); use(f,r,'Runa','Barreira de Faíscas',['Bela']); f.show('Bela','',(M,))
    log('4 the master undoes three'); [f.undo() for _ in range(4)]; f.show('Ogro','',(M,r,b)); f.show('Bela','',(M,)); f.show('Runa','',(M,r)); V(R,r)
    log('5 end and long rest'); f.close(); rest('LONG'); V(R,r); V(R,M)
