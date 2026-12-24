"""A10 batch 1: rests and hit dice, outside a fight (situations 1, 2, 3, 6, 7b, 21, 23, 25)."""
from a10 import *
def main():
    p=S['p']; B,D,I=p['bela'],p['salvia'],p['ivo']; b,d,i=PL[1],PL[2],PL[3]
    open_log('A10-01-rests')
    log('## 1 short rest, hit dice, typed and in the app, a double tap, at full')
    vitals(B,hitPointsCurrent=5,spellSlotsUsed=[{'level':1,'used':3},{'level':2,'used':2},{'level':3,'used':1}]); vitals(I,hitPointsCurrent=9,pactSlotsUsed=2); vitals(D,hitPointsCurrent=1,spellSlotsUsed=[{'level':1,'used':4},{'level':2,'used':2}])
    log('before a rest:'); b.t('SpendHitDice',characterId=B,faces=6,rollInApp=True)
    log('player asks the rest:',str(rest('SHORT',b))[:300])
    log('preview',M('GetRestPreview',kind='REST_KIND_SHORT',_quiet=True))
    rest('SHORT'); V(I,label='warlock after'); V(B,b,'wizard')
    b.t('SpendHitDice',characterId=B,faces=6,typedFace=4); b.t('SpendHitDice',characterId=B,faces=6,typedFace=7)
    k=K(); both(lambda:b.t('SpendHitDice',characterId=B,faces=6,rollInApp=True,idempotencyKey=k),lambda:b.t('SpendHitDice',characterId=B,faces=6,rollInApp=True,idempotencyKey=k)); V(B,b,'after a double tap')
    log('another player spends for them:',str(d.t('SpendHitDice',characterId=B,faces=6,rollInApp=True))[:200])
    log('## 3 recoveries')
    b.t('UseArcaneRecovery',characterId=B,slots=[{'level':3,'count':1},{'level':1,'count':1}]); b.t('UseArcaneRecovery',characterId=B,slots=[{'level':2,'count':1},{'level':1,'count':1}]); b.t('UseArcaneRecovery',characterId=B,slots=[{'level':1,'count':1}]); V(B,b)
    d.t('UseNaturalRecovery',characterId=D,slots=[{'level':2,'count':1}]); V(D,d)
    log('## 6 healing outside a fight'); 
    d.t('CastSpellOutsideCombat',casterCharacterId=D,spellKey='spell:cure-wounds',slot={'level':1},targetIds=[D],rollInApp=True)
    vitals(I,hitPointsCurrent=0); V(I,i,'at 0'); 
    d.t('CastSpellOutsideCombat',casterCharacterId=D,spellKey='spell:healing-word',slot={'level':2},targetIds=[I],typedSum=5); V(I,i); V(D,d)
    log('## 2 long rest'); vitals(I,hitPointsCurrent=0); M.t('SetExhaustion',characterId=B,level=2); M.t('SetExhaustion',characterId=I,level=2)
    log('preview',M('GetRestPreview',kind='REST_KIND_LONG',_quiet=True))
    log('double tap by two tabs of the master:'); both(lambda:rest('LONG'),lambda:rest('LONG'))
    for c,w in((B,b),(D,d),(I,i)): V(c,w)
    log('## 21 by hand'); vitals(D,hitPointsCurrent=999); vitals(D,hitPointsCurrent=-5); vitals(D,hitPointsCurrent=3); V(D,d); log('J2 reads the druid:',vit(D,b))
if __name__=='__main__': main()
