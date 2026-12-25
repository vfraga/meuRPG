"""A10 batch 12: a wolf at 3 of 11 is healed, then hit for 16: the rest passes to the druid. Two phones look."""
from a10_7 import *
if __name__=='__main__':
    open_log('A10-19-beast-to-0'); end_any(); vitals(D,hitPointsCurrent=5,_quiet=True); rest('LONG',_quiet=True)
    f=Fight([D,B],[('monster:ogre',1)],order=['Sálvia','Bela'],name='Lobo'); o=f.opts('Sálvia',d)['options']; ws=[q for q in o['featureActions'] if 'Selvagem' in str(q)]; log(str(ws)[:300]); 
    x=d.t('AssumeWildShape',characterId=D,beastKey='monster:wolf',_quiet=True); log(str(x)[:120]); f.show('Sálvia','wolf',(M,d,b)); f.to('Ogro')
    def hit(n,face=19):
        f.attack(M,'Ogro','Sálvia','basic:1',face,_quiet=True); P=f.pend('Ogro'); f.dmg(M,P[0]['id'],typedSum=n,_quiet=True); M.t('ApplyPendingDamage',encounterId=f.id,pendingDamageId=P[0]['id'],_quiet=True); f.show('Sálvia',f'hit for {n+4}',(M,d,b)); f.tail(1,b)
    hit(4); f.to('Bela'); pot=[q['id'] for q in items_of(B) if 'healing' in q['key']]; bc,sc=f.c('Bela'),f.c('Sálvia'); M.t('MoveCombatant',encounterId=f.id,combatantId=bc['id'],col=sc['col'],row=sc['row']-1)
    b.t('UseConsumable',characterId=B,entryId=pot[0],targetCharacterId=D,typedFaces=[1,1]); f.show('Sálvia','after a potion of 4',(M,d,b)); f.to('Ogro'); hit(12); f.tail(3,d); V(D,d)
