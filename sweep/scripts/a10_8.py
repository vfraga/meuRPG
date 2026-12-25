from a10_7 import *
if __name__=='__main__':
    open_log('A10-11-crit-at-0'); end_any(); vitals(I,hitPointsCurrent=5,_quiet=True); rest('LONG',_quiet=True)
    f=Fight([R,B,D,I,N],[('monster:ogre',1)],order=['Bela','Sálvia','Ivo','Runa','Nilo'],name='Ogro'); O='Ogro'; f.hp('Ivo',0); f.to('Ivo')
    i.t('RollDeathSave',encounterId=f.id,combatantId=f.c('Ivo')['id'],d20Face=5); f.show('Ivo','typed 5',(M,i,b)); 
    log('the fight ends with Ivo at 0; a short rest, a long rest; a new fight'); f.close(); rest('SHORT',_quiet=True); rest('LONG',_quiet=True); V(I,i)
    f=Fight([R,B,D,I,N],[('monster:ogre',1)],order=['Bela','Sálvia','Ivo','Runa','Nilo'],name='Ogro'); f.show('Ivo','new fight',(M,i,b)); f.to('Ivo')
    i.t('RollDeathSave',encounterId=f.id,combatantId=f.c('Ivo')['id'],d20Face=6); f.show('Ivo','typed 6',(M,i,b)); 
    f.hp('Ivo',5); f.hp('Ivo',0); f.to(O)
    f.attack(M,O,'Ivo','basic:1',20); P=f.pend(O); f.dmg(M,P[0]['id'],typedSum=8); M.t('ApplyPendingDamage',encounterId=f.id,pendingDamageId=P[0]['id']); f.show('Ivo','critical at 0 applied',(M,i,b)); f.tail(2,b)
