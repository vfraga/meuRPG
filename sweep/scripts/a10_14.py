"""A10 batch 14: the long rest of a character with exhaustion 4: how many hit points in the morning, with and without Aid; and the resistance potion in a fight."""
from a10_7 import *
def EX(l):
    y=M.t('SetExhaustion',characterId=R,level=l,expectedLevel=(vit(R) or {}).get('exhaustionLevel',0),_quiet=True)
    if isinstance(y,Err): log('SetExhaustion',l,str(y))
if __name__=='__main__':
    open_log('A10-24-exhaustion4-rest'); end_any(); vitals(B,hitPointsCurrent=5,_quiet=True); EX(0); rest('LONG',_quiet=True); V(R,r)
    for name,aid,hurt in (('no Aid, full',0,None),('no Aid, at 10',0,10),('Aid, full',1,None),('Aid, no exhaustion',2,None)):
        log('##',name); EX(0 if aid==2 else 4); 
        if aid: n.t('CastSpellOutsideCombat',casterCharacterId=N,spellKey='spell:aid',slot={'level':2},targetIds=[R],_quiet=True)
        if hurt: vitals(R,hitPointsCurrent=hurt,_quiet=True)
        V(R,r,'before the long rest'); rest('LONG',_quiet=True); V(R,r,'in the morning'); V(R,M,'in the morning'); rest('LONG',_quiet=True); V(R,r,'after one more long rest'); EX(0); rest('LONG',_quiet=True)
    open_log('A10-25-resistance-in-a-fight'); end_any(); give(R,['item:potion-of-resistance-fire']); en=[q['id'] for q in items_of(R) if 'resistance' in q['key']]; r.t('UseConsumable',characterId=R,entryId=en[0],_quiet=True)
    f=Fight([R,D,I],[('monster:fire-elemental',1)],order=['Sálvia','Runa','Ivo'],name='Fogo'); O='Elemental do fogo'; f.to(O); 
    f.attack(M,O,'Runa','basic:0',18,confirmedRules=['MASTER_RULE_REACH']); f.settle(); P=f.pend(O); log('pending',str(P)[:700]); f.dmg(M,P[0]['id'],typedSum=12); log(str(f.pend(O))[-420:]); M.t('ApplyPendingDamage',encounterId=f.id,pendingDamageId=P[0]['id'],_quiet=True)
    f.show('Runa','hit by 15 of fire',(M,r,b)); f.tail(1,r); f.tail(1,b)
