"""Chain C1, after the ogre."""
import sys
from a10_7 import *
if sys.argv[1]=='1':
    open_log('A10-C1-after-the-ogre'); end_any(); vitals(I,hitPointsCurrent=9,_quiet=True); rest('LONG',_quiet=True)
    log('1 the ogre fight: Ivo falls and gets stable; Nilo poisoned for one hour; Bela keeps haste on Runa')
    f=Fight([R,B,D,I,N],[('monster:ogre',1)],order=['Bela','Sálvia','Ivo','Runa','Nilo'],name='O ogro'); f.to('Bela'); f.cast(b,'Bela','spell:haste',['Runa'],3)
    x=M.t('AddLastingEffect',encounterId=f.id,targetIds=[f.c('Nilo')['id']],catalogKey='condition:poisoned',duration={'kind':'EFFECT_DURATION_KIND_SECONDS','seconds':3600}); log(str(x)[:200])
    f.hp('Ivo',0)
    for face in (12,15,18): f.to('Ivo'); i.t('RollDeathSave',encounterId=f.id,combatantId=f.c('Ivo')['id'],d20Face=face,_quiet=True); f.end(i,_quiet=True)
    f.show('Ivo','three successes',(M,i,b)); f.hp('Nilo',20); f.hp('Runa',11); f.close(); E_('after the fight'); vitals(B,hitPointsCurrent=14,spellSlotsUsed=[{'level':1,'used':3},{'level':2,'used':1},{'level':3,'used':2}],_quiet=True)
    log('2 short rest'); rest('SHORT',_quiet=True); E_('after the hour'); [V(x,M) for x in (R,B,I,N)]
    log('Runa spends two dice, Nilo one'); 
    for fc in (8,3): r.t('SpendHitDice',characterId=R,faces=8,typedFace=fc,_quiet=True)
    n.t('SpendHitDice',characterId=N,faces=8,typedFace=6,_quiet=True); i.t('SpendHitDice',characterId=I,faces=8,typedFace=6); V(R,r); V(N,n)
else:
    open_log('A10-C1b-next-fight'); V(B,b); log('4 a forgotten potion for Ivo'); pot=[q['id'] for q in items_of(B) if 'healing' in q['key']]; b.t('UseConsumable',characterId=B,entryId=pot[0],targetCharacterId=I,typedFaces=[2,3]); V(I,i)
    log('5 the next fight'); f=Fight([R,B,D,I,N],[('monster:goblin',2)],order=['Bela','Sálvia','Ivo','Runa','Nilo'],name='Goblins')
    for x in ('Runa','Bela','Ivo','Nilo'): f.show(x,'',(M,))
    f.to('Sálvia'); io=f.c('Runa'); c=f.c('Sálvia'); f.cast(d,'Sálvia','spell:healing-word',['Runa'],1); P=f.pend('Sálvia'); log('pending',bool(P)); 
    if P: f.dmg(d,P[0]['id'],typedSum=4)
    f.show('Runa','healed by mistake',(M,r)); f.do(d,'MoveCombatant',combatantId=c['id'],col=c['col'],row=c['row']+1); f.undo(); f.undo(); f.show('Runa','undone',(M,r)); V(D,d); x=f.undo(); f.show('Runa','undone again',(M,r)); V(D,d)
